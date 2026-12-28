package reports

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
)

type trialRow struct {
	AccountID string `json:"accountId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Currency  string `json:"currency"`
	IsGroup   bool   `json:"isGroup"`
	ParentID  string `json:"parentId,omitempty"`
	Debit     int64  `json:"debit"`
	Credit    int64  `json:"credit"`
}

type trialBalance struct {
	AsOf        string       `json:"asOf"`
	Groups      bool         `json:"groups"`
	Rows        []trialRow   `json:"rows"`
	TotalDebit  *int64       `json:"totalDebit,omitempty"`
	TotalCredit *int64       `json:"totalCredit,omitempty"`
	Totals      []sideTotals `json:"totals"`
	Balanced    bool         `json:"balanced"`
}

const trialLeafSQL = `
WITH mv AS (
	SELECT l.account_id AS account_id, SUM(l.debit) - SUM(l.credit) AS net
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE ` + counted + ` AND e.entry_date <= ?
	GROUP BY l.account_id
)
SELECT a.id, a.code, a.name, a.type, a.currency, a.is_group, COALESCE(a.parent_id, ''),
	CASE WHEN mv.net > 0 THEN mv.net ELSE 0 END AS debit,
	CASE WHEN mv.net < 0 THEN -mv.net ELSE 0 END AS credit,
	SUM(CASE WHEN mv.net > 0 THEN mv.net ELSE 0 END) OVER (PARTITION BY a.currency) AS total_debit,
	SUM(CASE WHEN mv.net < 0 THEN -mv.net ELSE 0 END) OVER (PARTITION BY a.currency) AS total_credit
FROM mv JOIN accounts a ON a.id = mv.account_id
WHERE mv.net <> 0
ORDER BY a.code`

const trialGroupSQL = `
WITH RECURSIVE mv AS (
	SELECT l.account_id AS account_id, SUM(l.debit) - SUM(l.credit) AS net
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE ` + counted + ` AND e.entry_date <= ?
	GROUP BY l.account_id
), up(account_id, anc) AS (
	SELECT a.id, a.parent_id FROM accounts a WHERE a.parent_id IS NOT NULL
	UNION
	SELECT up.account_id, p.parent_id FROM up JOIN accounts p ON p.id = up.anc WHERE p.parent_id IS NOT NULL
), roll AS (
	SELECT up.anc AS id, a.currency AS currency, SUM(mv.net) AS net
	FROM up JOIN mv ON mv.account_id = up.account_id JOIN accounts a ON a.id = mv.account_id GROUP BY up.anc, a.currency
)
SELECT g.id, g.code, g.name, g.type, roll.currency, g.is_group, COALESCE(g.parent_id, ''),
	CASE WHEN roll.net > 0 THEN roll.net ELSE 0 END,
	CASE WHEN roll.net < 0 THEN -roll.net ELSE 0 END
FROM roll JOIN accounts g ON g.id = roll.id
WHERE roll.net <> 0
ORDER BY g.code, roll.currency`

func groupRows(ctx context.Context, db *sql.DB, asOf string) ([]trialRow, error) {
	rows, err := db.QueryContext(ctx, trialGroupSQL, asOf)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []trialRow
	for rows.Next() {
		var t trialRow
		if err := rows.Scan(&t.AccountID, &t.Code, &t.Name, &t.Type, &t.Currency, &t.IsGroup, &t.ParentID, &t.Debit, &t.Credit); err != nil {
			return nil, err
		}
		t.IsGroup = true
		out = append(out, t)
	}
	return out, rows.Err()
}

func scanTrial(rows *sql.Rows, tb *trialBalance) error {
	defer rows.Close()
	for rows.Next() {
		var t trialRow
		var debit, credit int64
		if err := rows.Scan(&t.AccountID, &t.Code, &t.Name, &t.Type, &t.Currency, &t.IsGroup, &t.ParentID,
			&t.Debit, &t.Credit, &debit, &credit); err != nil {
			return err
		}
		tb.Totals = addSides(tb.Totals, t.Currency, debit, credit)
		tb.Rows = append(tb.Rows, t)
	}
	return rows.Err()
}

func trial(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	tb := &trialBalance{AsOf: asOf, Rows: []trialRow{}, Totals: []sideTotals{}, Groups: r.URL.Query().Get("groups") == "1"}
	rows, err := db.QueryContext(ctx, trialLeafSQL, asOf)
	if err != nil {
		return nil, err
	}
	if err := scanTrial(rows, tb); err != nil {
		return nil, err
	}
	tb.TotalDebit, tb.TotalCredit = oneCurrency(tb.Totals)
	tb.Balanced = allBalanced(tb.Totals)
	if tb.Groups {
		g, err := groupRows(ctx, db, asOf)
		if err != nil {
			return nil, err
		}
		tb.Rows = append(tb.Rows, g...)
		sort.SliceStable(tb.Rows, func(i, j int) bool { return tb.Rows[i].Code < tb.Rows[j].Code })
	}
	return tb, nil
}
