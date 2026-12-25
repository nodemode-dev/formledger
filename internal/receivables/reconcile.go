package receivables

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
)

type reconcileRow struct {
	AccountID  string `json:"accountId"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Customers  int64  `json:"customers"`
	Ledger     int64  `json:"ledger"`
	Difference int64  `json:"difference"`
}

type reconcileTotal struct {
	Currency   string `json:"currency"`
	Customers  int64  `json:"customers"`
	Ledger     int64  `json:"ledger"`
	Difference int64  `json:"difference"`
}

type reconciliation struct {
	AsOf       string           `json:"asOf"`
	Accounts   []reconcileRow   `json:"accounts"`
	Customers  *int64           `json:"customers,omitempty"`
	Ledger     *int64           `json:"ledger,omitempty"`
	Difference *int64           `json:"difference,omitempty"`
	Totals     []reconcileTotal `json:"totals"`
	Agrees     bool             `json:"agrees"`
}

func (r *reconciliation) add(a reconcileRow) {
	r.Accounts = append(r.Accounts, a)
	r.Agrees = r.Agrees && a.Difference == 0
	if a.Customers == 0 && a.Ledger == 0 {
		return
	}
	at := -1
	for i, t := range r.Totals {
		if t.Currency == a.Currency {
			at = i
		}
	}
	if at < 0 {
		at = len(r.Totals)
		r.Totals = append(r.Totals, reconcileTotal{Currency: a.Currency})
	}
	t := &r.Totals[at]
	t.Customers, t.Ledger, t.Difference = t.Customers+a.Customers, t.Ledger+a.Ledger, t.Difference+a.Difference
}

const reconcileSQL = `WITH ` + liveCTE + `,
ar AS (SELECT DISTINCT receivable_account_id AS id FROM customers),
sub AS (
	SELECT c.receivable_account_id AS acc, SUM(x.amt) AS amt
	FROM customers c JOIN (
		SELECT customer_id, total AS amt FROM live_inv
		UNION ALL
		SELECT customer_id, -amount FROM live_pay
	) x ON x.customer_id = c.id
	GROUP BY c.receivable_account_id
), gl AS (
	SELECT l.account_id AS acc, SUM(l.debit) - SUM(l.credit) AS amt
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE e.status IN ('posted', 'cancelled') AND e.entry_date <= ?1 AND l.account_id IN (SELECT id FROM ar)
	GROUP BY l.account_id
), cmp AS (
	SELECT a.id, a.code, a.name, a.currency, COALESCE(sub.amt, 0) AS s, COALESCE(gl.amt, 0) AS g
	FROM accounts a JOIN ar ON ar.id = a.id LEFT JOIN sub ON sub.acc = a.id LEFT JOIN gl ON gl.acc = a.id
)
SELECT id, code, name, currency, s, g, s - g FROM cmp ORDER BY code`

func reconcile(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, reconcileSQL, asOf, endOfDayMS(asOf))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &reconciliation{AsOf: asOf, Accounts: []reconcileRow{}, Totals: []reconcileTotal{}, Agrees: true}
	for rows.Next() {
		var a reconcileRow
		if err := rows.Scan(&a.AccountID, &a.Code, &a.Name, &a.Currency, &a.Customers, &a.Ledger, &a.Difference); err != nil {
			return nil, err
		}
		out.add(a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out.Totals, func(i, j int) bool { return out.Totals[i].Currency < out.Totals[j].Currency })
	if len(out.Totals) < 2 {
		one := reconcileTotal{}
		if len(out.Totals) == 1 {
			one = out.Totals[0]
		}
		out.Customers, out.Ledger, out.Difference = &one.Customers, &one.Ledger, &one.Difference
	}
	return out, nil
}
