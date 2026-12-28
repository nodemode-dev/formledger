package reports

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type seriesPoint struct {
	Period string `json:"period"`
	Value  int64  `json:"value"`
}

type seriesSpan struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Total int64  `json:"total"`
}

type series struct {
	Metric   string        `json:"metric"`
	Currency string        `json:"currency"`
	LeftOut  []string      `json:"leftOut"`
	By       string        `json:"by"`
	From     string        `json:"from"`
	To       string        `json:"to"`
	Points   []seriesPoint `json:"points"`
	Total    int64         `json:"total"`
	Previous seriesSpan    `json:"previous"`
}

type month struct {
	period string
	from   string
	to     string
}

var seriesMetrics = []string{"revenue", "expenses", "profit", "cash", "receivables", "payables"}

func flowMetric(metric string) bool {
	return metric == "revenue" || metric == "expenses" || metric == "profit"
}

func months(from, to string) []month {
	f, _ := time.Parse(dateLayout, from)
	t, _ := time.Parse(dateLayout, to)
	out := []month{}
	for c := time.Date(f.Year(), f.Month(), 1, 0, 0, 0, 0, time.UTC); !c.After(t); c = c.AddDate(0, 1, 0) {
		m := month{period: c.Format("2006-01"), from: c.Format(dateLayout), to: c.AddDate(0, 1, -1).Format(dateLayout)}
		if m.from < from {
			m.from = from
		}
		if m.to > to {
			m.to = to
		}
		out = append(out, m)
	}
	return out
}

func previousSpan(from, to string) (string, string) {
	f, _ := time.Parse(dateLayout, from)
	t, _ := time.Parse(dateLayout, to)
	days := int(t.Sub(f).Hours()/24) + 1
	pt := f.AddDate(0, 0, -1)
	return pt.AddDate(0, 0, 1-days).Format(dateLayout), pt.Format(dateLayout)
}

const flowSQL = `
SELECT a.type, SUM(l.debit) - SUM(l.credit)
FROM journal_lines l
JOIN journal_entries e ON e.id = l.entry_id
JOIN accounts a ON a.id = l.account_id
WHERE ` + counted + ` AND e.entry_date >= ? AND e.entry_date <= ? AND a.currency = ? AND a.type IN ('income', 'expense')
GROUP BY a.type`

func flowValue(ctx context.Context, db *sql.DB, metric, from, to, currency string) (int64, error) {
	rows, err := db.QueryContext(ctx, flowSQL, from, to, currency)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var income, expense int64
	for rows.Next() {
		var kind string
		var net int64
		if err := rows.Scan(&kind, &net); err != nil {
			return 0, err
		}
		if kind == "income" {
			income = -net
		} else {
			expense = net
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	switch metric {
	case "revenue":
		return income, nil
	case "expenses":
		return expense, nil
	}
	return income - expense, nil
}

const controlSQL = `
SELECT receivable_account_id, 'receivables' FROM customers
UNION SELECT payable_account_id, 'payables' FROM suppliers`

func controlAccounts(ctx context.Context, db *sql.DB, metric string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, controlSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id, kind string
		if err := rows.Scan(&id, &kind); err != nil {
			return nil, err
		}
		if kind == metric {
			out[id] = true
		}
	}
	return out, rows.Err()
}

func balanceRows(ctx context.Context, db *sql.DB, asOf string) ([]balanceRow, error) {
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
	return out, rows.Err()
}

func stockValue(ctx context.Context, db *sql.DB, metric, asOf, pref, currency string, control map[string]bool) (int64, error) {
	rows, err := balanceRows(ctx, db, asOf)
	if err != nil {
		return 0, err
	}
	if metric == "cash" {
		return cashOf(pref, rows).by[currency], nil
	}
	var sum int64
	for _, b := range rows {
		if control[b.AccountID] && b.Currency == currency {
			sum += b.Balance
		}
	}
	if metric == "payables" {
		return -sum, nil
	}
	return sum, nil
}

const baseSQL = `
SELECT a.currency FROM accounts a WHERE a.is_group = 0 GROUP BY a.currency
ORDER BY SUM(EXISTS (SELECT 1 FROM journal_lines l WHERE l.account_id = a.id)) DESC, COUNT(*) DESC, a.currency LIMIT 1`

const leftOutSQL = `
SELECT DISTINCT a.currency FROM accounts a WHERE a.currency <> ? AND EXISTS (
	SELECT 1 FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE l.account_id = a.id AND ` + counted + ` AND e.entry_date <= ?)
ORDER BY a.currency`

func baseCurrency(ctx context.Context, db *sql.DB) (string, error) {
	var c string
	err := db.QueryRowContext(ctx, baseSQL).Scan(&c)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return c, err
}

func leftOut(ctx context.Context, db *sql.DB, base, to string) ([]string, error) {
	rows, err := db.QueryContext(ctx, leftOutSQL, base, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func buildSeries(ctx context.Context, db *sql.DB, metric, from, to string) (*series, error) {
	base, err := baseCurrency(ctx, db)
	if err != nil {
		return nil, err
	}
	s := &series{Metric: metric, Currency: base, By: "month", From: from, To: to, Points: []seriesPoint{}}
	if s.LeftOut, err = leftOut(ctx, db, base, to); err != nil {
		return nil, err
	}
	pf, pt := previousSpan(from, to)
	s.Previous = seriesSpan{From: pf, To: pt}
	if flowMetric(metric) {
		for _, m := range months(from, to) {
			v, err := flowValue(ctx, db, metric, m.from, m.to, base)
			if err != nil {
				return nil, err
			}
			s.Points = append(s.Points, seriesPoint{m.period, v})
			s.Total += v
		}
		v, err := flowValue(ctx, db, metric, pf, pt, base)
		if err != nil {
			return nil, err
		}
		s.Previous.Total = v
		return s, nil
	}
	pref, err := cashPreference(ctx, db)
	if err != nil {
		return nil, err
	}
	control, err := controlAccounts(ctx, db, metric)
	if err != nil {
		return nil, err
	}
	for _, m := range months(from, to) {
		v, err := stockValue(ctx, db, metric, m.to, pref, base, control)
		if err != nil {
			return nil, err
		}
		s.Points = append(s.Points, seriesPoint{m.period, v})
		s.Total = v
	}
	v, err := stockValue(ctx, db, metric, pt, pref, base, control)
	if err != nil {
		return nil, err
	}
	s.Previous.Total = v
	return s, nil
}

type topRow struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

var topSQL = map[string]string{
	"customers": `
SELECT c.code, c.name, SUM(d.subtotal) FROM sales_docs d JOIN customers c ON c.id = d.customer_id
WHERE d.kind = 'invoice' AND d.status = 'posted' AND d.doc_date >= ? AND d.doc_date <= ? AND d.currency = ?
GROUP BY c.id ORDER BY 3 DESC, c.code LIMIT ?`,
	"items": `
SELECT i.code, i.name, SUM(l.line_subtotal) FROM sales_lines l JOIN sales_docs d ON d.id = l.doc_id JOIN items i ON i.id = l.item_id
WHERE d.kind = 'invoice' AND d.status = 'posted' AND d.doc_date >= ? AND d.doc_date <= ? AND d.currency = ?
GROUP BY i.id ORDER BY 3 DESC, i.code LIMIT ?`,
	"suppliers": `
SELECT s.code, s.name, SUM(d.subtotal) FROM purchase_docs d JOIN suppliers s ON s.id = d.supplier_id
WHERE d.kind = 'invoice' AND d.status = 'posted' AND d.doc_date >= ? AND d.doc_date <= ? AND d.currency = ?
GROUP BY s.id ORDER BY 3 DESC, s.code LIMIT ?`,
}

func buildTop(ctx context.Context, db *sql.DB, what, from, to, currency string, limit int) ([]topRow, error) {
	rows, err := db.QueryContext(ctx, topSQL[what], from, to, currency, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []topRow{}
	for rows.Next() {
		var t topRow
		if err := rows.Scan(&t.Code, &t.Name, &t.Value); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
