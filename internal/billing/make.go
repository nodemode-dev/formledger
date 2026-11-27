package billing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

func (s *Service) Make(ctx context.Context, orderID, supplierRef, date string, a posting.Actor) (*Doc, error) {
	if date == "" {
		date = posting.Today()
	}
	if !posting.ValidDate(date) {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	supplierRef = strings.TrimSpace(supplierRef)
	var out *Doc
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		o, err := loadDoc(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if o.Kind != "order" || o.Status != "posted" {
			return refuse("not_confirmed_order", fmt.Sprintf("document %s is a %s %s; a purchase invoice is made from a confirmed purchase order", o.ID, o.Status, o.Kind))
		}
		var existing string
		err = tx.QueryRowContext(ctx, `SELECT id FROM purchase_docs WHERE kind = 'invoice' AND source_id = ? AND status <> 'cancelled' LIMIT 1`, o.ID).Scan(&existing)
		if err == nil {
			return refuse("already_invoiced", fmt.Sprintf("purchase order %s already has invoice %s; there is no part-invoicing, so cancel that invoice before making another", o.ID, existing))
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err := checkSupplierRef(ctx, tx, o.SupplierID, supplierRef, ""); err != nil {
			return err
		}
		var terms int64
		if err := tx.QueryRowContext(ctx, `SELECT payment_terms_days FROM suppliers WHERE id = ?`, o.SupplierID).Scan(&terms); err != nil {
			return fmt.Errorf("supplier %s: %w", o.SupplierID, err)
		}
		due, err := addDays(date, terms)
		if err != nil {
			return err
		}
		id := ids.New()
		if _, err := tx.ExecContext(ctx, `INSERT INTO purchase_docs (id, kind, doc_date, due_date, supplier_id, currency, status, source_id,
			warehouse_id, supplier_ref, subtotal, tax_total, total, memo, created_by, created_at)
			VALUES (?, 'invoice', ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, date, due, o.SupplierID, o.Currency, o.ID,
			o.WarehouseID, supplierRef, o.Subtotal, o.TaxTotal, o.Total, o.Memo, a.Who.ID, store.NowMS()); err != nil {
			return err
		}
		for _, l := range o.Lines {
			if _, err := tx.ExecContext(ctx, `INSERT INTO purchase_lines (id, doc_id, line_no, item_id, description, quantity_milli, unit_price,
				tax_rate_id, expense_account_id, line_subtotal, line_tax, line_total) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				ids.New(), id, l.LineNo, l.ItemID, l.Description, l.QuantityMilli, l.UnitPrice, l.TaxRateID, l.ExpenseAccountID,
				l.Subtotal, l.Tax, l.Total); err != nil {
				return err
			}
		}
		if out, err = loadDoc(ctx, tx, id); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "bill.make", id, audit.OK, map[string]any{"orderId": o.ID, "orderNumber": o.Number, "supplierRef": supplierRef})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "bill.make", orderID, err)
	}
	return out, nil
}
