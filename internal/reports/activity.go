package reports

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

type period struct {
	ID           string `json:"id"`
	FiscalYearID string `json:"fiscalYearId"`
	Name         string `json:"name"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	Status       string `json:"status"`
}

type activityRow struct {
	AccountID string `json:"accountId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Currency  string `json:"currency"`
	Debit     int64  `json:"debit"`
	Credit    int64  `json:"credit"`
	Net       int64  `json:"net"`
}

const activitySQL = `
SELECT a.id, a.code, a.name, a.type, a.currency, SUM(l.debit), SUM(l.credit), SUM(l.debit) - SUM(l.credit),
	SUM(SUM(l.debit)) OVER (PARTITION BY a.currency), SUM(SUM(l.credit)) OVER (PARTITION BY a.currency)
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id JOIN accounts a ON a.id = l.account_id
WHERE ` + counted + ` AND e.period_id = ?
GROUP BY a.id
ORDER BY a.code`

func activity(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	id := r.URL.Query().Get("period")
	if id == "" {
		return nil, httpx.Fail(http.StatusBadRequest, "missing_period", "period must name a period id")
	}
	var p period
	err := db.QueryRowContext(ctx, `SELECT id, fiscal_year_id, name, start_date, end_date, status FROM periods WHERE id = ?`, id).
		Scan(&p.ID, &p.FiscalYearID, &p.Name, &p.StartDate, &p.EndDate, &p.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "unknown_period", "there is no period with id "+id)
	}
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, activitySQL, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []activityRow{}
	totals := []sideTotals{}
	for rows.Next() {
		var a activityRow
		var debit, credit int64
		if err := rows.Scan(&a.AccountID, &a.Code, &a.Name, &a.Type, &a.Currency, &a.Debit, &a.Credit, &a.Net, &debit, &credit); err != nil {
			return nil, err
		}
		totals = addSides(totals, a.Currency, debit, credit)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	answer := map[string]any{"period": p, "rows": out, "totals": totals}
	if debit, credit := oneCurrency(totals); debit != nil {
		answer["totalDebit"], answer["totalCredit"] = debit, credit
	}
	return answer, nil
}
