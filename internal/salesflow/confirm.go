package salesflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/series"
	"github.com/nodemode-ai/formledger/internal/store"
)

var prefixes = map[string]string{"quote": series.Quote, "order": series.Order}

func checkDraft(d *Doc) error {
	if d.Status != "draft" {
		return refuse(CodeNotDraft, fmt.Sprintf("%s is %s; only a draft can be confirmed", label(d), d.Status))
	}
	return nil
}

func checkLines(d *Doc) error {
	if len(d.Lines) == 0 {
		return refuse(CodeNoLines, fmt.Sprintf("%s has no lines", label(d)))
	}
	return nil
}

func checkTotals(d *Doc) error {
	var sub, tax, total int64
	for _, l := range d.Lines {
		if l.LineSubtotal+l.LineTax != l.LineTotal {
			return refuse(CodeTotalsMismatch, fmt.Sprintf("line %d of %s: subtotal plus tax is not its total", l.LineNo, label(d)))
		}
		sub += l.LineSubtotal
		tax += l.LineTax
		total += l.LineTotal
	}
	if sub != d.Subtotal || tax != d.TaxTotal || total != d.Total {
		return refuse(CodeTotalsMismatch, fmt.Sprintf("%s: the stored totals do not equal the sum of its lines", label(d)))
	}
	return nil
}

func checkCustomer(ctx context.Context, q store.Querier, d *Doc) error {
	var active int64
	var currency string
	err := q.QueryRowContext(ctx, `SELECT active, currency FROM customers WHERE id = ?`, d.CustomerID).Scan(&active, &currency)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse(CodeCustomerInactive, fmt.Sprintf("customer %s of %s does not exist", d.CustomerID, label(d)))
	}
	if err != nil {
		return err
	}
	if active == 0 {
		return refuse(CodeCustomerInactive, fmt.Sprintf("customer %s of %s is inactive", d.CustomerID, label(d)))
	}
	if currency != d.Currency {
		return refuse(CodeCurrencyMismatch, fmt.Sprintf("%s is in %s but its customer is in %s", label(d), d.Currency, currency))
	}
	return nil
}

func checkFiscalYear(ctx context.Context, q store.Querier, d *Doc) error {
	var id string
	err := q.QueryRowContext(ctx, `SELECT id FROM fiscal_years WHERE start_date <= ? AND end_date >= ? LIMIT 1`, d.Date, d.Date).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse(CodeNoFiscalYear, fmt.Sprintf("%s is dated %s, which falls in no fiscal year; add the year under Setup, Fiscal Years and Periods", label(d), d.Date))
	}
	return err
}

func confirmInTx(ctx context.Context, tx *sql.Tx, d *Doc, a Actor) (string, error) {
	if err := checkKind(d); err != nil {
		return "", err
	}
	for _, c := range []func(*Doc) error{checkDraft, checkLines, checkTotals} {
		if err := c(d); err != nil {
			return "", err
		}
	}
	if err := checkCustomer(ctx, tx, d); err != nil {
		return "", err
	}
	if err := checkFiscalYear(ctx, tx, d); err != nil {
		return "", err
	}
	number, err := series.Next(ctx, tx, prefixes[d.Kind], "", d.Date)
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `UPDATE sales_docs SET status = 'posted', number = ?, posted_by = ?, posted_at = ?
		WHERE id = ? AND status = 'draft'`, number, a.Who.ID, store.NowMS(), d.ID)
	return number, err
}

func (s *Service) Confirm(ctx context.Context, id string, a Actor) (*Doc, error) {
	return s.run(ctx, a, "sales.confirm", id, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		d, err := loadDoc(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		var replaced *Doc
		if d.AmendsID != nil {
			if replaced, err = amendedToReplace(ctx, tx, d); err != nil {
				return nil, nil, err
			}
		}
		number, err := confirmInTx(ctx, tx, d, a)
		if err != nil {
			return nil, nil, err
		}
		detail := map[string]any{"kind": d.Kind, "number": number}
		if replaced != nil {
			if err := cancelInTx(ctx, tx, replaced, a); err != nil {
				return nil, nil, err
			}
			detail["cancelled"] = replaced.ID
		}
		out, err := loadDoc(ctx, tx, id)
		return out, detail, err
	})
}
