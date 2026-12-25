package cli

import (
	"encoding/json"
	"net/url"

	"github.com/nodemode-ai/formledger/internal/money"
)

func reportVerbs() []verb {
	return []verb{
		{"tb", "[--as-of D] [--currency XXX]", "trial balance of posted and cancelled entries up to D", reportTB},
		{"gl", "ACCOUNT [--from D] [--to D] [--currency XXX]", "general ledger of one account by code", reportGL},
	}
}

func reportTB(e *env, args []string) error {
	fs := e.flags("report tb")
	asOf := fs.String("as-of", "", "date, YYYY-MM-DD (default: today on the server)")
	cur := fs.String("currency", money.DefaultCurrency, "currency of the total when there are no rows; amounts are shown in their own")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *asOf != "" {
		q.Set("asOf", *asOf)
	}
	return e.call("GET", "/api/reports/trial-balance", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		var rows [][]string
		for _, r := range listOf(raw, "rows") {
			c := str(r, "currency")
			rows = append(rows, []string{str(r, "code"), str(r, "name"), str(r, "type"), amount(minor(r, "debit"), c), amount(minor(r, "credit"), c)})
		}
		totals := totalsOf(raw, *cur)
		for _, t := range totals {
			c := str(t, "currency")
			rows = append(rows, []string{"", totalLabel("Total", t, len(totals)), "", money.Format(minor(t, "debit"), c), money.Format(minor(t, "credit"), c)})
		}
		e.out.Write([]byte("Trial balance as of " + str(m, "asOf") + "\n"))
		return printTable(e.out, []string{"CODE", "NAME", "TYPE", "DEBIT", "CREDIT"}, rows)
	})
}

func reportGL(e *env, args []string) error {
	fs := e.flags("report gl")
	from := fs.String("from", "", "first date, YYYY-MM-DD")
	to := fs.String("to", "", "last date, YYYY-MM-DD")
	cur := fs.String("currency", money.DefaultCurrency, "currency used to show amounts in a table")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	q := url.Values{"account": {pos[0]}}
	if *from != "" {
		q.Set("from", *from)
	}
	if *to != "" {
		q.Set("to", *to)
	}
	return e.call("GET", "/api/reports/general-ledger", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		c := *cur
		if acc, ok := m["account"].(map[string]any); ok && str(acc, "currency") != "" {
			c = str(acc, "currency")
		}
		rows := [][]string{{"", "", "Opening", "", "", money.Format(minor(m, "opening"), c)}}
		for _, l := range listOf(raw, "lines") {
			rows = append(rows, []string{str(l, "date"), str(l, "number"), str(l, "memo"), amount(minor(l, "debit"), c), amount(minor(l, "credit"), c), money.Format(minor(l, "balance"), c)})
		}
		rows = append(rows, []string{"", "", "Closing", "", "", money.Format(minor(m, "closing"), c)})
		return printTable(e.out, []string{"DATE", "NUMBER", "MEMO", "DEBIT", "CREDIT", "BALANCE"}, rows)
	})
}
