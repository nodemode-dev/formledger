package receivables

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

type ageingRow struct {
	CustomerID  string `json:"customerId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Currency    string `json:"currency"`
	Current     int64  `json:"current"`
	Days1to30   int64  `json:"days1to30"`
	Days31to60  int64  `json:"days31to60"`
	Days61to90  int64  `json:"days61to90"`
	Over90      int64  `json:"over90"`
	Unallocated int64  `json:"unallocated"`
	Total       int64  `json:"total"`
}

type ageingTotals struct {
	Currency    string `json:"currency"`
	Current     int64  `json:"current"`
	Days1to30   int64  `json:"days1to30"`
	Days31to60  int64  `json:"days31to60"`
	Days61to90  int64  `json:"days61to90"`
	Over90      int64  `json:"over90"`
	Unallocated int64  `json:"unallocated"`
	Total       int64  `json:"total"`
}

type ageing struct {
	AsOf   string         `json:"asOf"`
	By     string         `json:"by"`
	Rows   []ageingRow    `json:"rows"`
	Totals []ageingTotals `json:"totals"`
}

const ageingSQL = `WITH ` + liveCTE + `,
aged AS (
	SELECT customer_id, outstanding, CAST(julianday(?1) - julianday(CASE WHEN ?3 = 'date' THEN doc_date ELSE due_date END) AS INTEGER) AS days
	FROM open_inv WHERE outstanding <> 0
), un AS (
	SELECT customer_id, SUM(unallocated) AS u FROM open_pay WHERE unallocated <> 0 GROUP BY customer_id
), per AS (
	SELECT c.id, c.code, c.name, c.currency,
		COALESCE(SUM(CASE WHEN aged.days <= 0 THEN aged.outstanding END), 0) AS b0,
		COALESCE(SUM(CASE WHEN aged.days BETWEEN 1 AND 30 THEN aged.outstanding END), 0) AS b1,
		COALESCE(SUM(CASE WHEN aged.days BETWEEN 31 AND 60 THEN aged.outstanding END), 0) AS b2,
		COALESCE(SUM(CASE WHEN aged.days BETWEEN 61 AND 90 THEN aged.outstanding END), 0) AS b3,
		COALESCE(SUM(CASE WHEN aged.days > 90 THEN aged.outstanding END), 0) AS b4,
		COALESCE(SUM(aged.outstanding), 0) AS outstanding,
		-COALESCE((SELECT u FROM un WHERE un.customer_id = c.id), 0) AS ua
	FROM customers c LEFT JOIN aged ON aged.customer_id = c.id
	WHERE ?4 = '' OR c.id = ?4
	GROUP BY c.id
)
SELECT id, code, name, currency, b0, b1, b2, b3, b4, ua, outstanding + ua,
	SUM(b0) OVER w, SUM(b1) OVER w, SUM(b2) OVER w, SUM(b3) OVER w, SUM(b4) OVER w, SUM(ua) OVER w, SUM(outstanding + ua) OVER w
FROM per WHERE outstanding <> 0 OR ua <> 0
WINDOW w AS (PARTITION BY currency)
ORDER BY code`

func receivablesAgeing(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	by := r.URL.Query().Get("by")
	switch by {
	case "":
		by = "due"
	case "due", "date":
	default:
		return nil, httpx.Fail(http.StatusBadRequest, "bad_by", "by must be due (age from the due date) or date (age from the invoice date)")
	}
	only := ""
	if key := r.URL.Query().Get("customer"); key != "" {
		c, err := findCustomer(ctx, db, key)
		if err != nil {
			return nil, err
		}
		only = c.ID
	}
	rows, err := db.QueryContext(ctx, ageingSQL, asOf, endOfDayMS(asOf), by, only)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &ageing{AsOf: asOf, By: by, Rows: []ageingRow{}, Totals: []ageingTotals{}}
	seen := map[string]bool{}
	for rows.Next() {
		var a ageingRow
		var t ageingTotals
		if err := rows.Scan(&a.CustomerID, &a.Code, &a.Name, &a.Currency, &a.Current, &a.Days1to30, &a.Days31to60, &a.Days61to90, &a.Over90, &a.Unallocated, &a.Total,
			&t.Current, &t.Days1to30, &t.Days31to60, &t.Days61to90, &t.Over90, &t.Unallocated, &t.Total); err != nil {
			return nil, err
		}
		out.Rows = append(out.Rows, a)
		if !seen[a.Currency] {
			seen[a.Currency] = true
			t.Currency = a.Currency
			out.Totals = append(out.Totals, t)
		}
	}
	return out, rows.Err()
}
