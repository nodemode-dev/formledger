package fiscal

import (
	"context"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

func names(ctx context.Context, q store.Querier, query string, args ...any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func Lock(ctx context.Context, q store.Querier, id, by string) (Period, error) {
	p, err := PeriodByID(ctx, q, id)
	if err != nil {
		return p, err
	}
	if p.Status == StatusLocked {
		return p, httpx.Fail(http.StatusConflict, "already_locked", "period "+p.Name+" is already locked")
	}
	open, err := names(ctx, q, "SELECT name FROM periods WHERE fiscal_year_id = ? AND start_date < ? AND status = 'open' ORDER BY start_date",
		p.FiscalYearID, p.StartDate)
	if err != nil {
		return p, err
	}
	if len(open) > 0 {
		return p, httpx.Fail(http.StatusConflict, "earlier_open", "lock the earlier periods first: "+strings.Join(open, ", ")+" still open").With("open", open)
	}
	at := store.NowMS()
	if _, err := q.ExecContext(ctx, "UPDATE periods SET status = 'locked', locked_by = ?, locked_at = ? WHERE id = ? AND status = 'open'",
		by, at, id); err != nil {
		return p, err
	}
	p.Status, p.LockedBy, p.LockedAt = StatusLocked, by, at
	return p, nil
}

func Unlock(ctx context.Context, q store.Querier, id string) (Period, Period, error) {
	p, err := PeriodByID(ctx, q, id)
	if err != nil {
		return p, p, err
	}
	before := p
	if p.Status == StatusOpen {
		return p, before, httpx.Fail(http.StatusConflict, "already_open", "period "+p.Name+" is already open")
	}
	later, err := names(ctx, q, "SELECT name FROM periods WHERE fiscal_year_id = ? AND start_date > ? AND status = 'locked' ORDER BY start_date",
		p.FiscalYearID, p.StartDate)
	if err != nil {
		return p, before, err
	}
	if len(later) > 0 {
		return p, before, httpx.Fail(http.StatusConflict, "later_locked", "unlock the later periods first: "+strings.Join(later, ", ")+" still locked").With("locked", later)
	}
	if _, err := q.ExecContext(ctx, "UPDATE periods SET status = 'open', locked_by = NULL, locked_at = NULL WHERE id = ? AND status = 'locked'", id); err != nil {
		return p, before, err
	}
	p.Status, p.LockedBy, p.LockedAt = StatusOpen, "", 0
	return p, before, nil
}
