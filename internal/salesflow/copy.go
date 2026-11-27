package salesflow

import (
	"context"
	"database/sql"

	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

type link struct {
	kind     string
	date     string
	sourceID *string
	amendsID *string
}

func copyDoc(ctx context.Context, tx *sql.Tx, from *Doc, to link, a Actor) (string, error) {
	id := ids.New()
	if _, err := tx.ExecContext(ctx, `INSERT INTO sales_docs (id, kind, doc_date, due_date, customer_id, currency, status, source_id, amends_id,
		subtotal, tax_total, total, memo, created_by, created_at) VALUES (?, ?, ?, NULL, ?, ?, 'draft', ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, to.kind, to.date, from.CustomerID, from.Currency, to.sourceID, to.amendsID,
		from.Subtotal, from.TaxTotal, from.Total, from.Memo, a.Who.ID, store.NowMS()); err != nil {
		return "", err
	}
	for _, l := range from.Lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sales_lines (id, doc_id, line_no, item_id, description, quantity_milli, unit_price,
			tax_rate_id, income_account_id, line_subtotal, line_tax, line_total) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			ids.New(), id, l.LineNo, l.ItemID, l.Description, l.QuantityMilli, l.UnitPrice, l.TaxRateID,
			l.IncomeAccountID, l.LineSubtotal, l.LineTax, l.LineTotal); err != nil {
			return "", err
		}
	}
	return id, nil
}
