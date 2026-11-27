package invoicing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Service struct {
	st  *store.Store
	log *audit.Log
}

func New(st *store.Store, log *audit.Log) *Service {
	return &Service{st: st, log: log}
}

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func (s *Service) record(ctx context.Context, q store.Querier, a posting.Actor, action, docID, outcome string, detail map[string]any) error {
	return s.log.Record(ctx, q, audit.Entry{
		Actor: a.Who, Action: action, ObjectKind: "sales_doc", ObjectID: docID,
		Outcome: outcome, Peer: a.Peer, Detail: detail,
	})
}

func (s *Service) refused(ctx context.Context, a posting.Actor, action, docID string, err error) error {
	r, ok := posting.IsRefusal(err)
	if !ok {
		var api *httpx.APIError
		if !errors.As(err, &api) || api.Status != http.StatusConflict {
			return err
		}
		r = api
	}
	if rerr := s.record(ctx, nil, a, action, docID, audit.Refused, map[string]any{"code": r.Code, "message": r.Message}); rerr != nil {
		return rerr
	}
	return err
}

func addDays(date string, days int64) (string, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, int(days)).Format("2006-01-02"), nil
}

func (s *Service) Make(ctx context.Context, orderID, date string, a posting.Actor) (*Doc, error) {
	if date == "" {
		date = posting.Today()
	}
	if !posting.ValidDate(date) {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	var out *Doc
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		o, err := loadDoc(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if o.Kind != "order" || o.Status != "posted" {
			return refuse("not_confirmed_order", fmt.Sprintf("document %s is a %s %s; an invoice is made from a confirmed order", o.ID, o.Status, o.Kind))
		}
		var existing string
		err = tx.QueryRowContext(ctx, `SELECT id FROM sales_docs WHERE kind = 'invoice' AND source_id = ? AND status <> 'cancelled' LIMIT 1`, o.ID).Scan(&existing)
		if err == nil {
			return refuse("already_invoiced", fmt.Sprintf("order %s already has invoice %s; cancel it before making another", o.ID, existing))
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var terms int64
		if err := tx.QueryRowContext(ctx, `SELECT payment_terms_days FROM customers WHERE id = ?`, o.CustomerID).Scan(&terms); err != nil {
			return fmt.Errorf("customer %s: %w", o.CustomerID, err)
		}
		due, err := addDays(date, terms)
		if err != nil {
			return err
		}
		id := ids.New()
		if _, err := tx.ExecContext(ctx, `INSERT INTO sales_docs (id, kind, doc_date, due_date, customer_id, currency, status, source_id,
			subtotal, tax_total, total, memo, created_by, created_at)
			VALUES (?, 'invoice', ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?)`, id, date, due, o.CustomerID, o.Currency, o.ID,
			o.Subtotal, o.TaxTotal, o.Total, o.Memo, a.Who.ID, store.NowMS()); err != nil {
			return err
		}
		for _, l := range o.Lines {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sales_lines (id, doc_id, line_no, item_id, description, quantity_milli, unit_price,
				tax_rate_id, income_account_id, line_subtotal, line_tax, line_total) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				ids.New(), id, l.LineNo, l.ItemID, l.Description, l.QuantityMilli, l.UnitPrice, l.TaxRateID, l.IncomeAccountID,
				l.Subtotal, l.Tax, l.Total); err != nil {
				return err
			}
		}
		if out, err = loadDoc(ctx, tx, id); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "invoice.make", id, audit.OK, map[string]any{"orderId": o.ID, "orderNumber": o.Number})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "invoice.make", orderID, err)
	}
	return out, nil
}
