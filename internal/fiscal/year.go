package fiscal

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

func invalid(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, msg)
}

func CreateYear(ctx context.Context, q store.Querier, name, startDate, endDate string) (Year, []Period, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return Year{}, nil, invalid("bad_name", "name must be 1 to 64 characters")
	}
	start, err := ParseDate(startDate, "startDate")
	if err != nil {
		return Year{}, nil, err
	}
	end, err := ParseDate(endDate, "endDate")
	if err != nil {
		return Year{}, nil, err
	}
	if !end.After(start) {
		return Year{}, nil, invalid("bad_range", "endDate must be after startDate")
	}
	if end.After(start.AddDate(0, MaxMonths, -1)) {
		return Year{}, nil, invalid("too_long", "a fiscal year is at most 18 months")
	}
	var other string
	err = q.QueryRowContext(ctx, "SELECT name FROM fiscal_years WHERE name = ?", name).Scan(&other)
	if err == nil {
		return Year{}, nil, httpx.Fail(http.StatusConflict, "name_taken", "a fiscal year named "+name+" exists")
	} else if err != sql.ErrNoRows {
		return Year{}, nil, err
	}
	err = q.QueryRowContext(ctx, "SELECT name FROM fiscal_years WHERE start_date <= ? AND end_date >= ? ORDER BY start_date LIMIT 1",
		endDate, startDate).Scan(&other)
	if err == nil {
		return Year{}, nil, httpx.Fail(http.StatusConflict, "year_overlap", "the dates overlap fiscal year "+other).With("year", other)
	} else if err != sql.ErrNoRows {
		return Year{}, nil, err
	}
	y := Year{ID: ids.New(), Name: name, StartDate: startDate, EndDate: endDate, CreatedAt: store.NowMS()}
	if _, err := q.ExecContext(ctx, "INSERT INTO fiscal_years (id, name, start_date, end_date, created_at) VALUES (?, ?, ?, ?, ?)",
		y.ID, y.Name, y.StartDate, y.EndDate, y.CreatedAt); err != nil {
		return Year{}, nil, err
	}
	var ps []Period
	for _, m := range months(start, end) {
		p := Period{ID: ids.New(), FiscalYearID: y.ID, Name: m.name, StartDate: m.start.Format(DateLayout),
			EndDate: m.end.Format(DateLayout), Status: StatusOpen}
		if _, err := q.ExecContext(ctx, "INSERT INTO periods (id, fiscal_year_id, name, start_date, end_date, status) VALUES (?, ?, ?, ?, ?, ?)",
			p.ID, p.FiscalYearID, p.Name, p.StartDate, p.EndDate, p.Status); err != nil {
			return Year{}, nil, err
		}
		ps = append(ps, p)
	}
	return y, ps, nil
}

func Years(ctx context.Context, q store.Querier) ([]Year, error) {
	rows, err := q.QueryContext(ctx, "SELECT id, name, start_date, end_date, created_at FROM fiscal_years ORDER BY start_date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Year{}
	for rows.Next() {
		var y Year
		if err := rows.Scan(&y.ID, &y.Name, &y.StartDate, &y.EndDate, &y.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, y)
	}
	return out, rows.Err()
}

func YearByID(ctx context.Context, q store.Querier, id string) (Year, error) {
	var y Year
	err := q.QueryRowContext(ctx, "SELECT id, name, start_date, end_date, created_at FROM fiscal_years WHERE id = ?", id).
		Scan(&y.ID, &y.Name, &y.StartDate, &y.EndDate, &y.CreatedAt)
	if err == sql.ErrNoRows {
		return y, httpx.Fail(http.StatusNotFound, "not_found", "no such fiscal year")
	}
	return y, err
}
