package salesflow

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
	LineSubtotal    int64   `json:"lineSubtotal"`
	LineTax         int64   `json:"lineTax"`
	LineTotal       int64   `json:"lineTotal"`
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
	AmendsID       *string `json:"amendsId"`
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

const docColumns = `id, kind, number, doc_date, due_date, customer_id, currency, status, source_id, amends_id,
	subtotal, tax_total, total, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at`

func scanDoc(row interface{ Scan(...any) error }, d *Doc) error {
	return row.Scan(&d.ID, &d.Kind, &d.Number, &d.Date, &d.DueDate, &d.CustomerID, &d.Currency, &d.Status, &d.SourceID, &d.AmendsID,
		&d.Subtotal, &d.TaxTotal, &d.Total, &d.JournalEntryID, &d.Memo, &d.CreatedBy, &d.CreatedAt, &d.PostedBy, &d.PostedAt,
		&d.CancelledBy, &d.CancelledAt)
}

func loadHead(ctx context.Context, q store.Querier, id string) (*Doc, error) {
	d := &Doc{}
	err := scanDoc(q.QueryRowContext(ctx, `SELECT `+docColumns+` FROM sales_docs WHERE id = ?`, id), d)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "doc_not_found", "no sales document with id "+id)
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func loadDoc(ctx context.Context, q store.Querier, id string) (*Doc, error) {
	d, err := loadHead(ctx, q, id)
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
			&l.IncomeAccountID, &l.LineSubtotal, &l.LineTax, &l.LineTotal); err != nil {
			return nil, err
		}
		d.Lines = append(d.Lines, l)
	}
	return d, rows.Err()
}

func label(d *Doc) string {
	if d.Number != nil {
		return *d.Number
	}
	return d.Kind + " " + d.ID
}
