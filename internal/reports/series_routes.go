package reports

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

func (m module) mountSeries(rt *httpx.Router, db *sql.DB) {
	m.route(rt, db, "GET /api/reports/series", seriesRoute)
	m.route(rt, db, "GET /api/reports/top", topRoute)
}

func span(r *http.Request) (string, string, error) {
	to, err := date(r, "to", today())
	if err != nil {
		return "", "", err
	}
	t, _ := time.Parse(dateLayout, to)
	from, err := date(r, "from", time.Date(t.Year(), t.Month()-11, 1, 0, 0, 0, 0, time.UTC).Format(dateLayout))
	if err != nil {
		return "", "", err
	}
	if from > to {
		return "", "", httpx.Fail(http.StatusBadRequest, "bad_range", "from must not be later than to")
	}
	if len(months(from, to)) > 120 {
		return "", "", httpx.Fail(http.StatusBadRequest, "bad_range", "a series covers at most 120 months")
	}
	return from, to, nil
}

func seriesRoute(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	q := r.URL.Query()
	metric := q.Get("metric")
	ok := false
	for _, x := range seriesMetrics {
		ok = ok || x == metric
	}
	if !ok {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_metric", "metric must be one of revenue, expenses, profit, cash, receivables, payables")
	}
	if by := q.Get("by"); by != "" && by != "month" {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_by", "by must be month")
	}
	from, to, err := span(r)
	if err != nil {
		return nil, err
	}
	return buildSeries(ctx, db, metric, from, to)
}

func topRoute(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	q := r.URL.Query()
	what := q.Get("what")
	if _, ok := topSQL[what]; !ok {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_what", "what must be one of customers, items, suppliers")
	}
	limit := 5
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 50 {
			return nil, httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be a whole number from 1 to 50")
		}
		limit = n
	}
	from, to, err := span(r)
	if err != nil {
		return nil, err
	}
	base, err := baseCurrency(ctx, db)
	if err != nil {
		return nil, err
	}
	rows, err := buildTop(ctx, db, what, from, to, base, limit)
	if err != nil {
		return nil, err
	}
	others, err := leftOut(ctx, db, base, to)
	if err != nil {
		return nil, err
	}
	return map[string]any{"what": what, "from": from, "to": to, "currency": base, "leftOut": others, "rows": rows}, nil
}
