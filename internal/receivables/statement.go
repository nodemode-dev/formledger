package receivables

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

type statementLine struct {
	Date    string `json:"date"`
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Number  string `json:"number"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
	Balance int64  `json:"balance"`
}

type statement struct {
	Customer customer        `json:"customer"`
	Currency string          `json:"currency"`
	From     string          `json:"from"`
	To       string          `json:"to"`
	Opening  int64           `json:"opening"`
	Lines    []statementLine `json:"lines"`
	Closing  int64           `json:"closing"`
}

const eventsCTE = `WITH ` + baseCTE + `, ev AS (
	SELECT doc_date AS d, posted_key AS t, 1 AS ord, 'invoice' AS kind, id, number, total AS debit, 0 AS credit FROM inv WHERE customer_id = ?1
	UNION ALL
	SELECT pay_date, posted_key, 2, 'payment', id, number, 0, amount FROM pay WHERE customer_id = ?1
	UNION ALL
	SELECT cancel_date, cancel_key, 3, 'invoice_cancelled', id, number, 0, total FROM inv WHERE customer_id = ?1 AND cancel_date IS NOT NULL
	UNION ALL
	SELECT cancel_date, cancel_key, 4, 'payment_cancelled', id, number, amount, 0 FROM pay WHERE customer_id = ?1 AND cancel_date IS NOT NULL
)`

const statementTotalsSQL = eventsCTE + `
SELECT COALESCE(SUM(CASE WHEN d < ?2 THEN debit - credit END), 0), COALESCE(SUM(debit - credit), 0)
FROM ev WHERE d <= ?3`

const statementLinesSQL = eventsCTE + `
SELECT d, kind, id, number, debit, credit,
	?4 + SUM(debit - credit) OVER (ORDER BY d, t, ord, number, id ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
FROM ev WHERE d >= ?2 AND d <= ?3
ORDER BY d, t, ord, number, id`

func customerStatement(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	c, err := findCustomer(ctx, db, r.URL.Query().Get("customer"))
	if err != nil {
		return nil, err
	}
	from, err := date(r, "from", "0000-01-01")
	if err != nil {
		return nil, err
	}
	to, err := date(r, "to", today())
	if err != nil {
		return nil, err
	}
	if from > to {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_range", "from must not be after to")
	}
	s := &statement{Customer: c, Currency: c.Currency, From: r.URL.Query().Get("from"), To: to, Lines: []statementLine{}}
	if err := db.QueryRowContext(ctx, statementTotalsSQL, c.ID, from, to).Scan(&s.Opening, &s.Closing); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, statementLinesSQL, c.ID, from, to, s.Opening)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l statementLine
		if err := rows.Scan(&l.Date, &l.Kind, &l.ID, &l.Number, &l.Debit, &l.Credit, &l.Balance); err != nil {
			return nil, err
		}
		s.Lines = append(s.Lines, l)
	}
	return s, rows.Err()
}
