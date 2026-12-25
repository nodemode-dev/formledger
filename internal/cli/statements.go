package cli

import (
	"encoding/json"
	"net/url"

	"github.com/nodemode-ai/formledger/internal/money"
)

func statementVerbs() []verb {
	return []verb{
		{"pl", "[--from D] [--to D] [--currency XXX]", "profit and loss of posted and cancelled entries between two dates", statementPL},
		{"bs", "[--as-of D] [--currency XXX]", "balance sheet as of a day, with the unclosed result inside equity", statementBS},
	}
}

func totalRows(label, key string, totals []map[string]any) [][]string {
	var rows [][]string
	for _, t := range totals {
		rows = append(rows, []string{"", totalLabel(label, t, len(totals)), money.Format(minor(t, key), str(t, "currency"))})
	}
	return rows
}

func sectionRows(sec map[string]any, key string, totals []map[string]any) [][]string {
	var rows [][]string
	lines, _ := sec["lines"].([]any)
	for _, x := range lines {
		if l, ok := x.(map[string]any); ok {
			rows = append(rows, []string{str(l, "code"), str(l, "name"), money.Format(minor(l, "amount"), str(l, "currency"))})
		}
	}
	return append(rows, totalRows("Total "+str(sec, "title"), key, totals)...)
}

func statementPL(e *env, args []string) error {
	fs := e.flags("statement pl")
	from := fs.String("from", "", "first date, YYYY-MM-DD (default: the first of January of --to)")
	to := fs.String("to", "", "last date, YYYY-MM-DD (default: today on the server)")
	cur := fs.String("currency", money.DefaultCurrency, "currency of the total when there are no rows; amounts are shown in their own")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *from != "" {
		q.Set("from", *from)
	}
	if *to != "" {
		q.Set("to", *to)
	}
	return e.call("GET", "/api/reports/profit-and-loss", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		inc, _ := m["income"].(map[string]any)
		exp, _ := m["expenses"].(map[string]any)
		totals := totalsOf(raw, *cur)
		rows := append(sectionRows(inc, "income", totals), sectionRows(exp, "expenses", totals)...)
		rows = append(rows, totalRows("Net profit", "netProfit", totals)...)
		e.out.Write([]byte("Profit and loss from " + str(m, "from") + " to " + str(m, "to") + "\n"))
		return printTable(e.out, []string{"CODE", "NAME", "AMOUNT"}, rows)
	})
}

func statementBS(e *env, args []string) error {
	fs := e.flags("statement bs")
	asOf := fs.String("as-of", "", "date, YYYY-MM-DD (default: today on the server)")
	cur := fs.String("currency", money.DefaultCurrency, "currency of the total when there are no rows; amounts are shown in their own")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *asOf != "" {
		q.Set("as_of", *asOf)
	}
	return e.call("GET", "/api/reports/balance-sheet", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		var rows [][]string
		totals := totalsOf(raw, *cur)
		for _, k := range []string{"assets", "liabilities", "equity"} {
			sec, _ := m[k].(map[string]any)
			rows = append(rows, sectionRows(sec, k, totals)...)
		}
		rows = append(rows, totalRows("Unclosed result", "unclosedResult", totals)...)
		rows = append(rows, totalRows("Total liabilities and equity", "totalLiabilitiesAndEquity", totals)...)
		rows = append(rows, []string{"", "Balanced", str(m, "balanced")})
		e.out.Write([]byte("Balance sheet as of " + str(m, "asOf") + "\n"))
		return printTable(e.out, []string{"CODE", "NAME", "AMOUNT"}, rows)
	})
}
