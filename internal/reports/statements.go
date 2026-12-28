package reports

import (
	"context"
	"database/sql"
	"strings"
)

type statementLine struct {
	AccountID string `json:"accountId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	Amount    int64  `json:"amount"`
}

type statementSection struct {
	Type  string          `json:"type"`
	Title string          `json:"title"`
	Lines []statementLine `json:"lines"`
	Total *int64          `json:"total,omitempty"`
	by    perCurrency
}

type resultTotals struct {
	Currency  string `json:"currency"`
	Income    int64  `json:"income"`
	Expenses  int64  `json:"expenses"`
	NetProfit int64  `json:"netProfit"`
}

type profitAndLoss struct {
	From      string           `json:"from"`
	To        string           `json:"to"`
	Income    statementSection `json:"income"`
	Expenses  statementSection `json:"expenses"`
	NetProfit *int64           `json:"netProfit,omitempty"`
	Totals    []resultTotals   `json:"totals"`
}

type positionTotals struct {
	Currency               string `json:"currency"`
	Assets                 int64  `json:"assets"`
	Liabilities            int64  `json:"liabilities"`
	Equity                 int64  `json:"equity"`
	UnclosedResult         int64  `json:"unclosedResult"`
	TotalEquity            int64  `json:"totalEquity"`
	TotalLiabilitiesEquity int64  `json:"totalLiabilitiesAndEquity"`
	Balanced               bool   `json:"balanced"`
}

type balanceSheet struct {
	AsOf                   string           `json:"asOf"`
	Assets                 statementSection `json:"assets"`
	Liabilities            statementSection `json:"liabilities"`
	Equity                 statementSection `json:"equity"`
	UnclosedResult         *int64           `json:"unclosedResult,omitempty"`
	TotalEquity            *int64           `json:"totalEquity,omitempty"`
	TotalLiabilitiesEquity *int64           `json:"totalLiabilitiesAndEquity,omitempty"`
	Balanced               bool             `json:"balanced"`
	Totals                 []positionTotals `json:"totals"`
}

const statementSQL = `
SELECT a.id, a.code, a.name, a.type, a.currency, SUM(l.debit) - SUM(l.credit)
FROM journal_lines l
JOIN journal_entries e ON e.id = l.entry_id
JOIN accounts a ON a.id = l.account_id
WHERE ` + counted + ` AND e.entry_date >= ? AND e.entry_date <= ? AND a.type IN (%s)
GROUP BY a.id
HAVING SUM(l.debit) - SUM(l.credit) <> 0
ORDER BY a.code`

var sectionTitles = map[string]string{
	"income":    "Income",
	"expense":   "Expenses",
	"asset":     "Assets",
	"liability": "Liabilities",
	"equity":    "Equity",
}

func newSection(kind string) statementSection {
	return statementSection{Type: kind, Title: sectionTitles[kind], Lines: []statementLine{}, by: perCurrency{}}
}

func creditNormal(kind string) bool {
	return kind == "income" || kind == "liability" || kind == "equity"
}

func movements(ctx context.Context, db *sql.DB, from, to string, kinds []string, sections map[string]*statementSection) error {
	q, args := statementQuery(from, to, kinds)
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var l statementLine
		var kind string
		var net int64
		if err := rows.Scan(&l.AccountID, &l.Code, &l.Name, &kind, &l.Currency, &net); err != nil {
			return err
		}
		s := sections[kind]
		if s == nil {
			continue
		}
		l.Amount = net
		if creditNormal(kind) {
			l.Amount = -net
		}
		s.Lines = append(s.Lines, l)
		s.by[l.Currency] += l.Amount
	}
	return rows.Err()
}

func statementQuery(from, to string, kinds []string) (string, []any) {
	marks := ""
	args := []any{from, to}
	for i, k := range kinds {
		if i > 0 {
			marks += ", "
		}
		marks += "?"
		args = append(args, k)
	}
	return strings.Replace(statementSQL, "%s", marks, 1), args
}

func buildProfitAndLoss(ctx context.Context, db *sql.DB, from, to string) (*profitAndLoss, error) {
	p := &profitAndLoss{From: from, To: to, Income: newSection("income"), Expenses: newSection("expense"), Totals: []resultTotals{}}
	err := movements(ctx, db, from, to, []string{"income", "expense"}, map[string]*statementSection{"income": &p.Income, "expense": &p.Expenses})
	if err != nil {
		return nil, err
	}
	var one resultTotals
	for _, c := range currencies(p.Income.by, p.Expenses.by) {
		one = resultTotals{Currency: c, Income: p.Income.by[c], Expenses: p.Expenses.by[c], NetProfit: p.Income.by[c] - p.Expenses.by[c]}
		p.Totals = append(p.Totals, one)
	}
	if len(p.Totals) < 2 {
		p.Income.Total, p.Expenses.Total, p.NetProfit = &one.Income, &one.Expenses, &one.NetProfit
	}
	return p, nil
}

const beginning = "0000-01-01"

func buildBalanceSheet(ctx context.Context, db *sql.DB, asOf string) (*balanceSheet, error) {
	b := &balanceSheet{AsOf: asOf, Assets: newSection("asset"), Liabilities: newSection("liability"), Equity: newSection("equity"),
		Balanced: true, Totals: []positionTotals{}}
	err := movements(ctx, db, beginning, asOf, []string{"asset", "liability", "equity"},
		map[string]*statementSection{"asset": &b.Assets, "liability": &b.Liabilities, "equity": &b.Equity})
	if err != nil {
		return nil, err
	}
	pl, err := buildProfitAndLoss(ctx, db, beginning, asOf)
	if err != nil {
		return nil, err
	}
	result := perCurrency{}
	for _, t := range pl.Totals {
		result[t.Currency] = t.NetProfit
	}
	var one positionTotals
	for _, c := range currencies(b.Assets.by, b.Liabilities.by, b.Equity.by, result) {
		one = positionTotals{Currency: c, Assets: b.Assets.by[c], Liabilities: b.Liabilities.by[c], Equity: b.Equity.by[c], UnclosedResult: result[c]}
		one.TotalEquity = one.Equity + one.UnclosedResult
		one.TotalLiabilitiesEquity = one.Liabilities + one.TotalEquity
		one.Balanced = one.Assets == one.TotalLiabilitiesEquity
		b.Balanced = b.Balanced && one.Balanced
		b.Totals = append(b.Totals, one)
	}
	if len(b.Totals) < 2 {
		b.Assets.Total, b.Liabilities.Total, b.Equity.Total = &one.Assets, &one.Liabilities, &one.Equity
		b.UnclosedResult, b.TotalEquity, b.TotalLiabilitiesEquity = &one.UnclosedResult, &one.TotalEquity, &one.TotalLiabilitiesEquity
	}
	return b, nil
}
