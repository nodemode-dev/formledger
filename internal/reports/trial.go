package reports

import (
	"context"
	"database/sql"
	"net/http"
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
	AsOf        string     `json:"asOf"`
	Groups      bool       `json:"groups"`
	Rows        []trialRow `json:"rows"`
	TotalDebit  int64      `json:"totalDebit"`
	TotalCredit int64      `json:"totalCredit"`
	Balanced    bool       `json:"balanced"`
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
	SUM(CASE WHEN mv.net > 0 THEN mv.net ELSE 0 END) OVER () AS total_debit,
	SUM(CASE WHEN mv.net < 0 THEN -mv.net ELSE 0 END) OVER () AS total_credit
FROM mv JOIN accounts a ON a.id = mv.account_id
ORDER BY a.code`

func scanTrial(rows *sql.Rows, tb *trialBalance) error {
	defer rows.Close()
	for rows.Next() {
		var t trialRow
		if err := rows.Scan(&t.AccountID, &t.Code, &t.Name, &t.Type, &t.Currency, &t.IsGroup, &t.ParentID,
			&t.Debit, &t.Credit, &tb.TotalDebit, &tb.TotalCredit); err != nil {
			return err
		}
		tb.Rows = append(tb.Rows, t)
	}
	return rows.Err()
}

func trial(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	asOf, err := date(r, "asOf", today())
	if err != nil {
		return nil, err
	}
	tb := &trialBalance{AsOf: asOf, Rows: []trialRow{}, Groups: r.URL.Query().Get("groups") == "1"}
	rows, err := db.QueryContext(ctx, trialLeafSQL, asOf)
	if err != nil {
		return nil, err
	}
	if err := scanTrial(rows, tb); err != nil {
		return nil, err
	}
	tb.Balanced = tb.TotalDebit == tb.TotalCredit
	return tb, nil
}
