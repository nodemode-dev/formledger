package journal

import (
	"context"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Filter struct {
	Status string
	From   string
	To     string
	Limit  int
	After  httpx.Cursor
}

func ParseFilter(get func(string) string) (Filter, error) {
	f := Filter{Status: get("status"), From: get("from"), To: get("to"), Limit: 50}
	switch f.Status {
	case "", Draft, Posted, Cancelled:
	default:
		return f, bad("bad_status", "status must be draft, posted or cancelled")
	}
	if f.From != "" && !ValidDate(f.From) {
		return f, bad("bad_from", "from must be a calendar date written YYYY-MM-DD")
	}
	if f.To != "" && !ValidDate(f.To) {
		return f, bad("bad_to", "to must be a calendar date written YYYY-MM-DD")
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

func List(ctx context.Context, q store.Querier, f Filter) ([]Entry, string, error) {
	where := []string{"1 = 1"}
	var args []any
	if f.Status != "" {
		where = append(where, "e.status = ?")
		args = append(args, f.Status)
	}
	if f.From != "" {
		where = append(where, "e.entry_date >= ?")
		args = append(args, f.From)
	}
	if f.To != "" {
		where = append(where, "e.entry_date <= ?")
		args = append(args, f.To)
	}
	if f.After.ID != "" {
		d, id, _ := strings.Cut(f.After.ID, "|")
		where = append(where, "(e.entry_date, e.created_at, e.id) < (?, ?, ?)")
		args = append(args, d, f.After.At, id)
	}
	args = append(args, f.Limit+1)
	rows, err := q.QueryContext(ctx, "SELECT "+entryCols+" FROM journal_entries e WHERE "+strings.Join(where, " AND ")+
		" ORDER BY e.entry_date DESC, e.created_at DESC, e.id DESC LIMIT ?", args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, e)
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
