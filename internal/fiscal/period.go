package fiscal

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	CodeNoPeriod     = "no_period"
	CodePeriodLocked = "period_locked"
)

var ErrNoPeriod = httpx.Fail(http.StatusUnprocessableEntity, CodeNoPeriod, "no period holds this date")

const periodCols = "id, fiscal_year_id, name, start_date, end_date, status, COALESCE(locked_by, ''), COALESCE(locked_at, 0)"

type scanner interface{ Scan(dest ...any) error }

func scanPeriod(s scanner) (Period, error) {
	var p Period
	err := s.Scan(&p.ID, &p.FiscalYearID, &p.Name, &p.StartDate, &p.EndDate, &p.Status, &p.LockedBy, &p.LockedAt)
	return p, err
}

func Periods(ctx context.Context, q store.Querier, yearID string) ([]Period, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+periodCols+" FROM periods WHERE fiscal_year_id = ? ORDER BY start_date", yearID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Period{}
	for rows.Next() {
		p, err := scanPeriod(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func PeriodByID(ctx context.Context, q store.Querier, id string) (Period, error) {
	p, err := scanPeriod(q.QueryRowContext(ctx, "SELECT "+periodCols+" FROM periods WHERE id = ?", id))
	if err == sql.ErrNoRows {
		return p, httpx.Fail(http.StatusNotFound, "not_found", "no such period")
	}
	return p, err
}

func PeriodFor(ctx context.Context, q store.Querier, date string) (Period, error) {
	if _, err := ParseDate(date, "date"); err != nil {
		return Period{}, err
	}
	p, err := scanPeriod(q.QueryRowContext(ctx,
		"SELECT "+periodCols+" FROM periods WHERE start_date <= ? AND end_date >= ? ORDER BY start_date LIMIT 1", date, date))
	if err == sql.ErrNoRows {
		return p, ErrNoPeriod
	}
	return p, err
}

func RequireOpen(ctx context.Context, q store.Querier, date string) error {
	p, err := PeriodFor(ctx, q, date)
	if err != nil {
		return err
	}
	if p.Status != StatusOpen {
		return httpx.Fail(http.StatusConflict, CodePeriodLocked, "period "+p.Name+" is locked").With("period", p.Name).With("periodId", p.ID)
	}
	return nil
}
