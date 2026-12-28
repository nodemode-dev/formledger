package delivery

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Line struct {
	ID            string  `json:"id"`
	LineNo        int64   `json:"lineNo"`
	SalesLineID   *string `json:"salesLineId"`
	ItemID        string  `json:"itemId"`
	Description   string  `json:"description"`
	QuantityMilli int64   `json:"quantityMilli"`
	UnitCost      int64   `json:"unitCost"`
	Value         int64   `json:"value"`
}

type Note struct {
	ID             string  `json:"id"`
	Number         *string `json:"number"`
	Date           string  `json:"date"`
	SalesOrderID   string  `json:"salesOrderId"`
	CustomerID     string  `json:"customerId"`
	WarehouseID    string  `json:"warehouseId"`
	Status         string  `json:"status"`
	JournalEntryID *string `json:"journalEntryId"`
	Memo           string  `json:"memo"`
	CreatedBy      string  `json:"createdBy"`
	CreatedAt      int64   `json:"createdAt"`
	PostedBy       *string `json:"postedBy"`
	PostedAt       *int64  `json:"postedAt"`
	CancelledBy    *string `json:"cancelledBy"`
	CancelledAt    *int64  `json:"cancelledAt"`
	Value          int64   `json:"value"`
	Currency       string  `json:"currency"`
	Lines          []Line  `json:"lines,omitempty"`
}

const noteColumns = `id, number, doc_date, sales_order_id, customer_id, warehouse_id, status, journal_entry_id, memo,
	created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at,
	(SELECT COALESCE(SUM(value), 0) FROM delivery_lines WHERE note_id = delivery_notes.id),
	COALESCE((SELECT currency FROM journal_entries WHERE id = delivery_notes.journal_entry_id),
		(SELECT currency FROM sales_docs WHERE id = delivery_notes.sales_order_id), '')`

type scanner interface{ Scan(dest ...any) error }

func scanNote(s scanner, n *Note) error {
	return s.Scan(&n.ID, &n.Number, &n.Date, &n.SalesOrderID, &n.CustomerID, &n.WarehouseID, &n.Status, &n.JournalEntryID,
		&n.Memo, &n.CreatedBy, &n.CreatedAt, &n.PostedBy, &n.PostedAt, &n.CancelledBy, &n.CancelledAt, &n.Value, &n.Currency)
}

func loadNote(ctx context.Context, q store.Querier, id string) (*Note, error) {
	n := &Note{}
	err := scanNote(q.QueryRowContext(ctx, `SELECT `+noteColumns+` FROM delivery_notes WHERE id = ?`, id), n)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "note_not_found", "no delivery note with id "+id)
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, line_no, sales_line_id, item_id, description, quantity_milli, unit_cost, value
		FROM delivery_lines WHERE note_id = ? ORDER BY line_no`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	n.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.SalesLineID, &l.ItemID, &l.Description, &l.QuantityMilli, &l.UnitCost, &l.Value); err != nil {
			return nil, err
		}
		n.Lines = append(n.Lines, l)
	}
	return n, rows.Err()
}
