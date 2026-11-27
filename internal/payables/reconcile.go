package payables

import (
	"context"
	"database/sql"
	"net/http"
)

type reconcileRow struct {
	AccountID  string `json:"accountId"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Suppliers  int64  `json:"suppliers"`
	Ledger     int64  `json:"ledger"`
	Difference int64  `json:"difference"`
}

type reconciliation struct {
	AsOf       string         `json:"asOf"`
	Accounts   []reconcileRow `json:"accounts"`
	Suppliers  int64          `json:"suppliers"`
	Ledger     int64          `json:"ledger"`
	Difference int64          `json:"difference"`
	Agrees     bool           `json:"agrees"`
}

const reconcileSQL = `WITH ` + liveCTE + `,
ar AS (SELECT DISTINCT payable_account_id AS id FROM suppliers),
sub AS (
	SELECT c.payable_account_id AS acc, SUM(x.amt) AS amt
	FROM suppliers c JOIN (
		SELECT supplier_id, total AS amt FROM live_inv
		UNION ALL
		SELECT supplier_id, -amount FROM live_pay
	) x ON x.supplier_id = c.id
	GROUP BY c.payable_account_id
), gl AS (
	SELECT l.account_id AS acc, SUM(l.credit) - SUM(l.debit) AS amt
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE e.status IN ('posted', 'cancelled') AND e.entry_date <= ?1 AND l.account_id IN (SELECT id FROM ar)
	GROUP BY l.account_id
), cmp AS (
	SELECT a.id, a.code, a.name, a.currency, COALESCE(sub.amt, 0) AS s, COALESCE(gl.amt, 0) AS g
	FROM accounts a JOIN ar ON ar.id = a.id LEFT JOIN sub ON sub.acc = a.id LEFT JOIN gl ON gl.acc = a.id
)
SELECT id, code, name, currency, s, g, s - g, SUM(s) OVER (), SUM(g) OVER (), SUM(s - g) OVER ()
FROM cmp ORDER BY code`

func reconcile(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	rows, err := query(ctx, db, reconcileSQL, asOf, endOfDayMS(asOf))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &reconciliation{AsOf: asOf, Accounts: []reconcileRow{}}
	for rows.Next() {
		var a reconcileRow
		if err := rows.Scan(&a.AccountID, &a.Code, &a.Name, &a.Currency, &a.Suppliers, &a.Ledger, &a.Difference,
			&out.Suppliers, &out.Ledger, &out.Difference); err != nil {
			return nil, err
		}
		out.Accounts = append(out.Accounts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out.Agrees = out.Difference == 0
	for _, a := range out.Accounts {
		out.Agrees = out.Agrees && a.Difference == 0
	}
	return out, nil
}
