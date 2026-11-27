package reports

import (
	"context"
	"database/sql"
	"net/http"
)

type balanceRow struct {
	AccountID string `json:"accountId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Currency  string `json:"currency"`
	IsGroup   bool   `json:"isGroup"`
	IsCash    bool   `json:"isCash"`
	Active    bool   `json:"active"`
	Debit     int64  `json:"debit"`
	Credit    int64  `json:"credit"`
	Balance   int64  `json:"balance"`
}

const balancesSQL = `
SELECT a.id, a.code, a.name, a.type, a.currency, a.is_group, a.is_cash, a.active,
	COALESCE(mv.debit, 0), COALESCE(mv.credit, 0), COALESCE(mv.debit - mv.credit, 0)
FROM accounts a LEFT JOIN (
	SELECT l.account_id, SUM(l.debit) AS debit, SUM(l.credit) AS credit
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE ` + counted + ` AND e.entry_date <= ?
	GROUP BY l.account_id
) mv ON mv.account_id = a.id
ORDER BY a.code`

func balances(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, balancesSQL, asOf)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []balanceRow{}
	for rows.Next() {
		var b balanceRow
		if err := rows.Scan(&b.AccountID, &b.Code, &b.Name, &b.Type, &b.Currency, &b.IsGroup, &b.IsCash, &b.Active, &b.Debit, &b.Credit, &b.Balance); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	pref, err := cashPreference(ctx, db)
	if err != nil {
		return nil, err
	}
	return map[string]any{"asOf": asOf, "accounts": out, "cash": cashOf(pref, out)}, nil
}
