package reports

import (
	"context"
	"database/sql"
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
	Total int64           `json:"total"`
}

type profitAndLoss struct {
	From      string           `json:"from"`
	To        string           `json:"to"`
	Income    statementSection `json:"income"`
	Expenses  statementSection `json:"expenses"`
	NetProfit int64            `json:"netProfit"`
}

type balanceSheet struct {
	AsOf                   string           `json:"asOf"`
	Assets                 statementSection `json:"assets"`
	Liabilities            statementSection `json:"liabilities"`
	Equity                 statementSection `json:"equity"`
	UnclosedResult         int64            `json:"unclosedResult"`
	TotalEquity            int64            `json:"totalEquity"`
	TotalLiabilitiesEquity int64            `json:"totalLiabilitiesAndEquity"`
	Balanced               bool             `json:"balanced"`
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
	return statementSection{Type: kind, Title: sectionTitles[kind], Lines: []statementLine{}}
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
		s.Total += l.Amount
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
	return replaceOnce(statementSQL, "%s", marks), args
}

func replaceOnce(s, old, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + new + s[i+len(old):]
		}
	}
	return s
}

func buildProfitAndLoss(ctx context.Context, db *sql.DB, from, to string) (*profitAndLoss, error) {
	p := &profitAndLoss{From: from, To: to, Income: newSection("income"), Expenses: newSection("expense")}
	err := movements(ctx, db, from, to, []string{"income", "expense"}, map[string]*statementSection{"income": &p.Income, "expense": &p.Expenses})
	if err != nil {
		return nil, err
	}
	p.NetProfit = p.Income.Total - p.Expenses.Total
	return p, nil
}

const beginning = "0000-01-01"

func buildBalanceSheet(ctx context.Context, db *sql.DB, asOf string) (*balanceSheet, error) {
	b := &balanceSheet{AsOf: asOf, Assets: newSection("asset"), Liabilities: newSection("liability"), Equity: newSection("equity")}
	err := movements(ctx, db, beginning, asOf, []string{"asset", "liability", "equity"},
		map[string]*statementSection{"asset": &b.Assets, "liability": &b.Liabilities, "equity": &b.Equity})
	if err != nil {
		return nil, err
	}
	pl, err := buildProfitAndLoss(ctx, db, beginning, asOf)
	if err != nil {
		return nil, err
	}
	b.UnclosedResult = pl.NetProfit
	b.TotalEquity = b.Equity.Total + b.UnclosedResult
	b.TotalLiabilitiesEquity = b.Liabilities.Total + b.TotalEquity
	b.Balanced = b.Assets.Total == b.TotalLiabilitiesEquity
	return b, nil
}
