package billing

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Line struct {
	ID               string  `json:"id"`
	LineNo           int64   `json:"lineNo"`
	ItemID           *string `json:"itemId"`
	Description      string  `json:"description"`
	QuantityMilli    int64   `json:"quantityMilli"`
	UnitPrice        int64   `json:"unitPrice"`
	TaxRateID        *string `json:"taxRateId"`
	ExpenseAccountID string  `json:"expenseAccountId"`
	Subtotal         int64   `json:"lineSubtotal"`
	Tax              int64   `json:"lineTax"`
	Total            int64   `json:"lineTotal"`
}

type Doc struct {
	ID             string  `json:"id"`
	Kind           string  `json:"kind"`
	Number         *string `json:"number"`
	Date           string  `json:"date"`
	DueDate        *string `json:"dueDate"`
	SupplierID     string  `json:"supplierId"`
	Currency       string  `json:"currency"`
	Status         string  `json:"status"`
	SourceID       *string `json:"sourceId"`
	WarehouseID    *string `json:"warehouseId"`
	SupplierRef    string  `json:"supplierRef"`
	Subtotal       int64   `json:"subtotal"`
	TaxTotal       int64   `json:"taxTotal"`
	Total          int64   `json:"total"`
	JournalEntryID *string `json:"journalEntryId"`
	Memo           string  `json:"memo"`
	CreatedBy      string  `json:"createdBy"`
	CreatedAt      int64   `json:"createdAt"`
	PostedBy       *string `json:"postedBy"`
	PostedAt       *int64  `json:"postedAt"`
	CancelledBy    *string `json:"cancelledBy"`
	CancelledAt    *int64  `json:"cancelledAt"`
	Lines          []Line  `json:"lines"`
}

func loadDoc(ctx context.Context, q store.Querier, id string) (*Doc, error) {
	d := &Doc{}
	err := q.QueryRowContext(ctx, `SELECT id, kind, number, doc_date, due_date, supplier_id, currency, status, source_id,
		warehouse_id, supplier_ref, subtotal, tax_total, total, journal_entry_id, memo, created_by, created_at,
		posted_by, posted_at, cancelled_by, cancelled_at
		FROM purchase_docs WHERE id = ?`, id).Scan(&d.ID, &d.Kind, &d.Number, &d.Date, &d.DueDate, &d.SupplierID, &d.Currency,
		&d.Status, &d.SourceID, &d.WarehouseID, &d.SupplierRef, &d.Subtotal, &d.TaxTotal, &d.Total, &d.JournalEntryID, &d.Memo,
		&d.CreatedBy, &d.CreatedAt, &d.PostedBy, &d.PostedAt, &d.CancelledBy, &d.CancelledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "doc_not_found", "no purchase document with id "+id)
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, line_no, item_id, description, quantity_milli, unit_price, tax_rate_id,
		expense_account_id, line_subtotal, line_tax, line_total FROM purchase_lines WHERE doc_id = ? ORDER BY line_no`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	d.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.ItemID, &l.Description, &l.QuantityMilli, &l.UnitPrice, &l.TaxRateID,
			&l.ExpenseAccountID, &l.Subtotal, &l.Tax, &l.Total); err != nil {
			return nil, err
		}
		d.Lines = append(d.Lines, l)
	}
	return d, rows.Err()
}

func loadInvoice(ctx context.Context, q store.Querier, id string) (*Doc, error) {
	d, err := loadDoc(ctx, q, id)
	if err != nil {
		return nil, err
	}
	if d.Kind != "invoice" {
		return nil, httpx.Fail(http.StatusNotFound, "invoice_not_found", "purchase document "+id+" is a "+d.Kind+", not an invoice")
	}
	return d, nil
}
