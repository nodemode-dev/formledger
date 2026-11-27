package invoicing

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Line struct {
	ID              string  `json:"id"`
	LineNo          int64   `json:"lineNo"`
	ItemID          *string `json:"itemId"`
	Description     string  `json:"description"`
	QuantityMilli   int64   `json:"quantityMilli"`
	UnitPrice       int64   `json:"unitPrice"`
	TaxRateID       *string `json:"taxRateId"`
	IncomeAccountID string  `json:"incomeAccountId"`
	Subtotal        int64   `json:"lineSubtotal"`
	Tax             int64   `json:"lineTax"`
	Total           int64   `json:"lineTotal"`
}

type Doc struct {
	ID             string  `json:"id"`
	Kind           string  `json:"kind"`
	Number         *string `json:"number"`
	Date           string  `json:"date"`
	DueDate        *string `json:"dueDate"`
	CustomerID     string  `json:"customerId"`
	Currency       string  `json:"currency"`
	Status         string  `json:"status"`
	SourceID       *string `json:"sourceId"`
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
	err := q.QueryRowContext(ctx, `SELECT id, kind, number, doc_date, due_date, customer_id, currency, status, source_id,
		subtotal, tax_total, total, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at
		FROM sales_docs WHERE id = ?`, id).Scan(&d.ID, &d.Kind, &d.Number, &d.Date, &d.DueDate, &d.CustomerID, &d.Currency,
		&d.Status, &d.SourceID, &d.Subtotal, &d.TaxTotal, &d.Total, &d.JournalEntryID, &d.Memo, &d.CreatedBy, &d.CreatedAt,
		&d.PostedBy, &d.PostedAt, &d.CancelledBy, &d.CancelledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "doc_not_found", "no sales document with id "+id)
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, line_no, item_id, description, quantity_milli, unit_price, tax_rate_id,
		income_account_id, line_subtotal, line_tax, line_total FROM sales_lines WHERE doc_id = ? ORDER BY line_no`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	d.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.ItemID, &l.Description, &l.QuantityMilli, &l.UnitPrice, &l.TaxRateID,
			&l.IncomeAccountID, &l.Subtotal, &l.Tax, &l.Total); err != nil {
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
		return nil, httpx.Fail(http.StatusNotFound, "invoice_not_found", "sales document "+id+" is a "+d.Kind+", not an invoice")
	}
	return d, nil
}

func hasTable(ctx context.Context, q store.Querier, name string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n)
	return n > 0, err
}

func allocated(ctx context.Context, q store.Querier, invoiceID string) (int64, error) {
	ok, err := hasTable(ctx, q, "payment_allocations")
	if err != nil || !ok {
		return 0, err
	}
	if ok, err = hasTable(ctx, q, "payments"); err != nil || !ok {
		return 0, err
	}
	var sum int64
	err = q.QueryRowContext(ctx, `SELECT coalesce(sum(pa.amount), 0) FROM payment_allocations pa
		JOIN payments p ON p.id = pa.payment_id WHERE pa.invoice_id = ? AND p.status = 'posted'`, invoiceID).Scan(&sum)
	return sum, err
}

func Outstanding(ctx context.Context, q store.Querier, invoiceID string) (int64, error) {
	var status string
	var total int64
	err := q.QueryRowContext(ctx, `SELECT status, total FROM sales_docs WHERE id = ? AND kind = 'invoice'`, invoiceID).Scan(&status, &total)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, httpx.Fail(http.StatusNotFound, "invoice_not_found", "no invoice with id "+invoiceID)
	}
	if err != nil || status == "cancelled" {
		return 0, err
	}
	a, err := allocated(ctx, q, invoiceID)
	if err != nil {
		return 0, err
	}
	return total - a, nil
}
