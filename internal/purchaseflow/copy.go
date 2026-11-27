package purchaseflow

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

type link struct {
	kind        string
	date        string
	sourceID    *string
	amendsID    *string
	warehouseID *string
}

func pickDate(date string) (string, error) {
	if date == "" {
		return posting.Today(), nil
	}
	if !posting.ValidDate(date) {
		return "", httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	return date, nil
}

func copyDoc(ctx context.Context, tx *sql.Tx, from *Doc, to link, a Actor) (string, error) {
	id := ids.New()
	if _, err := tx.ExecContext(ctx, `INSERT INTO purchase_docs (id, kind, doc_date, due_date, supplier_id, currency, status, source_id,
		amends_id, warehouse_id, supplier_ref, subtotal, tax_total, total, memo, created_by, created_at)
		VALUES (?, ?, ?, NULL, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, to.kind, to.date, from.SupplierID, from.Currency, to.sourceID, to.amendsID, to.warehouseID, from.SupplierRef,
		from.Subtotal, from.TaxTotal, from.Total, from.Memo, a.Who.ID, store.NowMS()); err != nil {
		return "", err
	}
	for _, l := range from.Lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO purchase_lines (id, doc_id, line_no, item_id, description, quantity_milli, unit_price,
			tax_rate_id, expense_account_id, line_subtotal, line_tax, line_total) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ids.New(), id, l.LineNo, l.ItemID, l.Description, l.QuantityMilli, l.UnitPrice, l.TaxRateID,
			l.ExpenseAccountID, l.LineSubtotal, l.LineTax, l.LineTotal); err != nil {
			return "", err
		}
	}
	return id, nil
}
