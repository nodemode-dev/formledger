package purchase

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

var errNoDoc = httpx.Fail(http.StatusNotFound, "not_found", "no purchase document has that id")

const docCols = `d.id, d.kind, COALESCE(d.number, ''), d.doc_date, COALESCE(d.due_date, ''), d.supplier_id, c.code, c.name,
	d.currency, d.status, COALESCE(d.source_id, ''), COALESCE(d.amends_id, ''),
	COALESCE(d.warehouse_id, ''), COALESCE((SELECT code FROM warehouses WHERE id = d.warehouse_id), ''), d.supplier_ref,
	d.subtotal, d.tax_total, d.total,
	COALESCE(d.journal_entry_id, ''), d.memo, d.created_by, d.created_at, COALESCE(d.posted_by, ''), COALESCE(d.posted_at, 0),
	COALESCE(d.cancelled_by, ''), COALESCE(d.cancelled_at, 0),
	(SELECT COUNT(*) FROM purchase_lines WHERE doc_id = d.id)`

const docFrom = " FROM purchase_docs d JOIN suppliers c ON c.id = d.supplier_id"

type scanner interface{ Scan(dest ...any) error }

func scanDoc(row scanner) (Doc, error) {
	var d Doc
	err := row.Scan(&d.ID, &d.Kind, &d.Number, &d.Date, &d.DueDate, &d.SupplierID, &d.Supplier, &d.SupplierName,
		&d.Currency, &d.Status, &d.SourceID, &d.AmendsID, &d.WarehouseID, &d.Warehouse, &d.SupplierRef,
		&d.Subtotal, &d.TaxTotal, &d.Total,
		&d.JournalEntryID, &d.Memo, &d.CreatedBy, &d.CreatedAt, &d.PostedBy, &d.PostedAt,
		&d.CancelledBy, &d.CancelledAt, &d.LineCount)
	return d, err
}

func Get(ctx context.Context, q store.Querier, id string) (Doc, error) {
	d, err := scanDoc(q.QueryRowContext(ctx, "SELECT "+docCols+docFrom+" WHERE d.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return d, errNoDoc
	}
	if err != nil {
		return d, err
	}
	rows, err := q.QueryContext(ctx, `SELECT l.id, l.line_no, COALESCE(l.item_id, ''), COALESCE(i.code, ''), l.description,
		l.quantity_milli, l.unit_price, COALESCE(l.tax_rate_id, ''), COALESCE(t.code, ''), COALESCE(t.rate_bp, 0),
		l.expense_account_id, a.code, l.line_subtotal, l.line_tax, l.line_total
		FROM purchase_lines l JOIN accounts a ON a.id = l.expense_account_id
		LEFT JOIN items i ON i.id = l.item_id LEFT JOIN tax_rates t ON t.id = l.tax_rate_id
		WHERE l.doc_id = ? ORDER BY l.line_no`, id)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	d.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.ItemID, &l.Item, &l.Description, &l.QuantityMilli, &l.UnitPrice,
			&l.TaxRateID, &l.TaxRate, &l.RateBP, &l.ExpenseAccountID, &l.ExpenseAccount,
			&l.LineSubtotal, &l.LineTax, &l.LineTotal); err != nil {
			return d, err
		}
		d.Lines = append(d.Lines, l)
	}
	return d, rows.Err()
}

type Filter struct {
	Kind     string
	Status   string
	Supplier string
	Limit    int
	After    httpx.Cursor
}

func ParseFilter(get func(string) string) (Filter, error) {
	f := Filter{Kind: get("kind"), Status: get("status"), Supplier: strings.TrimSpace(get("supplier")), Limit: 50}
	if f.Kind != "" && !ValidKind(f.Kind) {
		return f, bad("bad_kind", "kind must be order, receipt or invoice")
	}
	switch f.Status {
	case "", Draft, Posted, Cancelled:
	default:
		return f, bad("bad_status", "status must be draft, posted or cancelled")
	}
	if v := get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			return f, bad("bad_limit", "limit must be 1 to 200")
		}
		f.Limit = n
	}
	c, err := httpx.DecodeCursor(get("cursor"))
	if err != nil {
		return f, err
	}
	if c.ID != "" {
		if d, _, ok := strings.Cut(c.ID, "|"); !ok || !ValidDate(d) {
			return f, bad("bad_cursor", "the cursor is not one this server gave out")
		}
	}
	f.After = c
	return f, nil
}

func List(ctx context.Context, q store.Querier, f Filter) ([]Doc, string, error) {
	where := []string{"1 = 1"}
	var args []any
	if f.Kind != "" {
		where = append(where, "d.kind = ?")
		args = append(args, f.Kind)
	}
	if f.Status != "" {
		where = append(where, "d.status = ?")
		args = append(args, f.Status)
	}
	if f.Supplier != "" {
		where = append(where, "(c.code = ? OR c.id = ?)")
		args = append(args, f.Supplier, f.Supplier)
	}
	if f.After.ID != "" {
		dt, id, _ := strings.Cut(f.After.ID, "|")
		where = append(where, "(d.doc_date, d.created_at, d.id) < (?, ?, ?)")
		args = append(args, dt, f.After.At, id)
	}
	args = append(args, f.Limit+1)
	rows, err := q.QueryContext(ctx, "SELECT "+docCols+docFrom+" WHERE "+
		strings.Join(where, " AND ")+" ORDER BY d.doc_date DESC, d.created_at DESC, d.id DESC LIMIT ?", args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Doc{}
	for rows.Next() {
		d, err := scanDoc(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > f.Limit {
		out = out[:f.Limit]
		last := out[len(out)-1]
		next = httpx.EncodeCursor(httpx.Cursor{At: last.CreatedAt, ID: last.Date + "|" + last.ID})
	}
	return out, next, nil
}
