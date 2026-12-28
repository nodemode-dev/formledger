package sales

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/orderlink"
	"github.com/nodemode-ai/formledger/internal/store"
)

func ValidDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Format(time.DateOnly) == s
}

func checkMemo(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxMemo {
		return "", bad("bad_memo", fmt.Sprintf("a memo is at most %d characters", maxMemo))
	}
	return s, nil
}

func dueDate(kind, date string, given *string, c customer) (sql.NullString, error) {
	if given != nil && strings.TrimSpace(*given) != "" {
		d := strings.TrimSpace(*given)
		if !ValidDate(d) {
			return sql.NullString{}, bad("bad_due_date", "dueDate must be a calendar date written YYYY-MM-DD")
		}
		if d < date {
			return sql.NullString{}, refuse("due_before_date", "dueDate "+d+" is before the document date "+date)
		}
		return sql.NullString{String: d, Valid: true}, nil
	}
	if kind != Invoice {
		return sql.NullString{}, nil
	}
	t, _ := time.Parse(time.DateOnly, date)
	return sql.NullString{String: t.AddDate(0, 0, int(c.terms)).Format(time.DateOnly), Valid: true}, nil
}

func writeLines(ctx context.Context, q store.Querier, docID string, ls []Line) error {
	for i, l := range ls {
		if _, err := q.ExecContext(ctx, `INSERT INTO sales_lines (id, doc_id, line_no, item_id, description, quantity_milli, unit_price,
			tax_rate_id, income_account_id, line_subtotal, line_tax, line_total)
			VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?)`,
			ids.New(), docID, i+1, l.ItemID, l.Description, l.QuantityMilli, l.UnitPrice,
			l.TaxRateID, l.IncomeAccountID, l.LineSubtotal, l.LineTax, l.LineTotal); err != nil {
			return err
		}
	}
	return nil
}

func Create(ctx context.Context, q store.Querier, in DraftInput, by string) (string, error) {
	if in.Kind == nil || !ValidKind(*in.Kind) {
		return "", bad("bad_kind", "kind must be quote, order or invoice")
	}
	if in.Date == nil || !ValidDate(*in.Date) {
		return "", bad("bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	ref := ""
	if in.Customer != nil {
		ref = *in.Customer
	}
	c, err := findCustomer(ctx, q, ref)
	if err != nil {
		return "", err
	}
	due, err := dueDate(*in.Kind, *in.Date, in.DueDate, c)
	if err != nil {
		return "", err
	}
	memo := ""
	if in.Memo != nil {
		if memo, err = checkMemo(*in.Memo); err != nil {
			return "", err
		}
	}
	var lin []LineInput
	if in.Lines != nil {
		lin = *in.Lines
	}
	lines, err := resolveLines(ctx, q, lin, c.currency)
	if err != nil {
		return "", err
	}
	t, err := ApplyTotals(lines)
	if err != nil {
		return "", err
	}
	id := ids.New()
	if _, err := q.ExecContext(ctx, `INSERT INTO sales_docs (id, kind, doc_date, due_date, customer_id, currency, status,
		subtotal, tax_total, total, memo, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?)`,
		id, *in.Kind, *in.Date, due, c.id, c.currency, t.Subtotal, t.Tax, t.Total, memo, by, store.NowMS()); err != nil {
		return "", err
	}
	return id, writeLines(ctx, q, id, lines)
}

type draftRow struct {
	kind, date, customerID, currency, status, memo string
	due                                            sql.NullString
}

func loadDraft(ctx context.Context, q store.Querier, id string) (draftRow, error) {
	var d draftRow
	err := q.QueryRowContext(ctx, `SELECT kind, doc_date, due_date, customer_id, currency, status, memo FROM sales_docs WHERE id = ?`, id).Scan(
		&d.kind, &d.date, &d.due, &d.customerID, &d.currency, &d.status, &d.memo)
	if errors.Is(err, sql.ErrNoRows) {
		return d, errNoDoc
	}
	if err != nil {
		return d, err
	}
	if d.status != Draft {
		return d, httpx.Fail(http.StatusConflict, "not_draft", "this document is "+d.status+"; only a draft can be changed or deleted")
	}
	return d, nil
}

func Update(ctx context.Context, q store.Querier, id string, in DraftInput) error {
	d, err := loadDraft(ctx, q, id)
	if err != nil {
		return err
	}
	if in.Kind != nil && *in.Kind != d.kind {
		return refuse("kind_fixed", "a draft keeps its kind; make a new document instead")
	}
	date := d.date
	if in.Date != nil {
		if !ValidDate(*in.Date) {
			return bad("bad_date", "date must be a calendar date written YYYY-MM-DD")
		}
		date = *in.Date
	}
	ref := d.customerID
	if in.Customer != nil {
		ref = *in.Customer
	}
	c, err := findCustomer(ctx, q, ref)
	if err != nil {
		return err
	}
	if in.Customer != nil {
		if err := orderlink.Sales.CheckParty(ctx, q, id, c.id); err != nil {
			return err
		}
	}
	if in.Lines == nil && c.currency != d.currency {
		return refuse("currency_mismatch", "customer "+c.code+" uses "+c.currency+"; give the lines again in that currency")
	}
	dueIn := in.DueDate
	if dueIn == nil && d.due.Valid && in.Date == nil && in.Customer == nil {
		dueIn = &d.due.String
	}
	due, err := dueDate(d.kind, date, dueIn, c)
	if err != nil {
		return err
	}
	memo := d.memo
	if in.Memo != nil {
		if memo, err = checkMemo(*in.Memo); err != nil {
			return err
		}
	}
	if in.Lines != nil {
		lines, err := resolveLines(ctx, q, *in.Lines, c.currency)
		if err != nil {
			return err
		}
		t, err := ApplyTotals(lines)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `DELETE FROM sales_lines WHERE doc_id = ?`, id); err != nil {
			return err
		}
		if err := writeLines(ctx, q, id, lines); err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `UPDATE sales_docs SET subtotal = ?, tax_total = ?, total = ? WHERE id = ?`,
			t.Subtotal, t.Tax, t.Total, id); err != nil {
			return err
		}
	}
	_, err = q.ExecContext(ctx, `UPDATE sales_docs SET doc_date = ?, due_date = ?, customer_id = ?, currency = ?, memo = ? WHERE id = ?`,
		date, due, c.id, c.currency, memo, id)
	return err
}

func Delete(ctx context.Context, q store.Querier, id string) error {
	if _, err := loadDraft(ctx, q, id); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM sales_lines WHERE doc_id = ?`, id); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, `DELETE FROM sales_docs WHERE id = ?`, id)
	return err
}
