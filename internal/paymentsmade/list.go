package paymentsmade

import (
	"context"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/journal"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Filter struct {
	Status   string
	Supplier string
	Limit    int
	After    httpx.Cursor
}

func ParseFilter(get func(string) string) (Filter, error) {
	f := Filter{Status: get("status"), Supplier: strings.TrimSpace(get("supplier")), Limit: 50}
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
		if d, _, ok := strings.Cut(c.ID, "|"); !ok || !journal.ValidDate(d) {
			return f, bad("bad_cursor", "the cursor is not one this server gave out")
		}
	}
	f.After = c
	return f, nil
}

func List(ctx context.Context, q store.Querier, f Filter) ([]Payment, string, error) {
	where := []string{"1 = 1"}
	var args []any
	if f.Status != "" {
		where = append(where, "p.status = ?")
		args = append(args, f.Status)
	}
	if f.Supplier != "" {
		where = append(where, "s.code = ?")
		args = append(args, f.Supplier)
	}
	if f.After.ID != "" {
		d, id, _ := strings.Cut(f.After.ID, "|")
		where = append(where, "(p.pay_date, p.created_at, p.id) < (?, ?, ?)")
		args = append(args, d, f.After.At, id)
	}
	args = append(args, f.Limit+1)
	rows, err := q.QueryContext(ctx, "SELECT "+paymentCols+paymentFrom+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY p.pay_date DESC, p.created_at DESC, p.id DESC LIMIT ?", args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Payment{}
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, p)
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
