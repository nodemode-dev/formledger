package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/nodemode-ai/formledger/internal/money"
)

func receivablesVerbs() []verb {
	return []verb{
		{"customer", "CODE [--as-of D]", "a customer's balance, open invoices and unallocated payments", receivablesCustomer},
		{"statement", "CODE [--from D] [--to D]", "a customer's statement with a running balance", receivablesStatement},
		{"ageing", "[--as-of D] [--by due|date] [--customer CODE]", "open amounts per customer by days past due", receivablesAgeing},
		{"reconcile", "[--as-of D]", "customer balances against the receivable accounts", receivablesReconcile},
	}
}

func objectOf(raw json.RawMessage, key string) map[string]any {
	var m map[string]any
	if decode(raw, &m) != nil {
		return nil
	}
	o, _ := m[key].(map[string]any)
	return o
}

func receivablesCustomer(e *env, args []string) error {
	fs := e.flags("receivables customer")
	asOf := fs.String("as-of", "", "date, YYYY-MM-DD (default: every posted document, days past due to today)")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	q := url.Values{}
	if *asOf != "" {
		q.Set("asOf", *asOf)
	}
	return e.call("GET", "/api/receivables/customers/"+url.PathEscape(pos[0]), q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		c := objectOf(raw, "customer")
		cur := str(m, "currency")
		fmt.Fprintf(e.out, "%s %s · balance %s as of %s\n\n", str(c, "code"), str(c, "name"), money.Format(minor(m, "balance"), cur), str(m, "asOf"))
		var rows [][]string
		for _, i := range listOf(raw, "invoices") {
			rows = append(rows, []string{str(i, "number"), str(i, "date"), str(i, "dueDate"), money.Format(minor(i, "total"), cur),
				money.Format(minor(i, "allocated"), cur), money.Format(minor(i, "outstanding"), cur), str(i, "daysPastDue")})
		}
		rows = append(rows, []string{"", "", "", "", "Outstanding", money.Format(minor(m, "outstanding"), cur), ""})
		if err := printTable(e.out, []string{"INVOICE", "DATE", "DUE", "TOTAL", "ALLOCATED", "OUTSTANDING", "DAYS PAST DUE"}, rows); err != nil {
			return err
		}
		pays := listOf(raw, "payments")
		if len(pays) == 0 {
			return nil
		}
		fmt.Fprintln(e.out)
		rows = nil
		for _, p := range pays {
			rows = append(rows, []string{str(p, "number"), str(p, "date"), money.Format(minor(p, "amount"), cur),
				money.Format(minor(p, "allocated"), cur), money.Format(minor(p, "unallocated"), cur)})
		}
		rows = append(rows, []string{"", "", "", "Unallocated", money.Format(minor(m, "unallocated"), cur)})
		return printTable(e.out, []string{"PAYMENT", "DATE", "AMOUNT", "ALLOCATED", "UNALLOCATED"}, rows)
	})
}

func receivablesStatement(e *env, args []string) error {
	fs := e.flags("receivables statement")
	from := fs.String("from", "", "first date, YYYY-MM-DD")
	to := fs.String("to", "", "last date, YYYY-MM-DD (default: today on the server)")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	q := url.Values{"customer": {pos[0]}}
	if *from != "" {
		q.Set("from", *from)
	}
	if *to != "" {
		q.Set("to", *to)
	}
	return e.call("GET", "/api/receivables/statement", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		c := objectOf(raw, "customer")
		cur := str(m, "currency")
		fmt.Fprintf(e.out, "Statement for %s %s to %s\n\n", str(c, "code"), str(c, "name"), str(m, "to"))
		rows := [][]string{{"", "", "Opening", "", "", money.Format(minor(m, "opening"), cur)}}
		for _, l := range listOf(raw, "lines") {
			rows = append(rows, []string{str(l, "date"), str(l, "number"), str(l, "kind"), amount(minor(l, "debit"), cur), amount(minor(l, "credit"), cur), money.Format(minor(l, "balance"), cur)})
		}
		rows = append(rows, []string{"", "", "Closing", "", "", money.Format(minor(m, "closing"), cur)})
		return printTable(e.out, []string{"DATE", "NUMBER", "KIND", "DEBIT", "CREDIT", "BALANCE"}, rows)
	})
}

func receivablesAgeing(e *env, args []string) error {
	fs := e.flags("receivables ageing")
	asOf := fs.String("as-of", "", "date, YYYY-MM-DD (default: today on the server)")
	by := fs.String("by", "", "due (default) or date: age from the due date or from the invoice date")
	only := fs.String("customer", "", "one customer, by code or id")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *only != "" {
		q.Set("customer", *only)
	}
	if *asOf != "" {
		q.Set("asOf", *asOf)
	}
	if *by != "" {
		q.Set("by", *by)
	}
	return e.call("GET", "/api/receivables/ageing", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		fmt.Fprintf(e.out, "Receivables ageing as of %s, by %s date\n\n", str(m, "asOf"), str(m, "by"))
		cols := []string{"current", "days1to30", "days31to60", "days61to90", "over90", "unallocated", "total"}
		line := func(head []string, r map[string]any, cur string) []string {
			for _, k := range cols {
				head = append(head, money.Format(minor(r, k), cur))
			}
			return head
		}
		var rows [][]string
		for _, r := range listOf(raw, "rows") {
			rows = append(rows, line([]string{str(r, "code"), str(r, "name"), str(r, "currency")}, r, str(r, "currency")))
		}
		for _, t := range listOf(raw, "totals") {
			rows = append(rows, line([]string{"", "Total", str(t, "currency")}, t, str(t, "currency")))
		}
		return printTable(e.out, []string{"CODE", "NAME", "CUR", "CURRENT", "1-30", "31-60", "61-90", "OVER 90", "UNALLOCATED", "TOTAL"}, rows)
	})
}

func receivablesReconcile(e *env, args []string) error {
	fs := e.flags("receivables reconcile")
	asOf := fs.String("as-of", "", "date, YYYY-MM-DD (default: today on the server)")
	cur := fs.String("currency", money.DefaultCurrency, "currency used to show the totals in a table")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *asOf != "" {
		q.Set("asOf", *asOf)
	}
	return e.call("GET", "/api/receivables/reconcile", q, nil, func(raw json.RawMessage) error {
		var m map[string]any
		if err := decode(raw, &m); err != nil {
			return err
		}
		var agrees bool
		if v, ok := m["agrees"].(bool); ok {
			agrees = v
		}
		fmt.Fprintf(e.out, "Receivables against the ledger as of %s · agrees: %s\n\n", str(m, "asOf"), strconv.FormatBool(agrees))
		var rows [][]string
		for _, a := range listOf(raw, "accounts") {
			c := str(a, "currency")
			rows = append(rows, []string{str(a, "code"), str(a, "name"), money.Format(minor(a, "customers"), c), money.Format(minor(a, "ledger"), c), money.Format(minor(a, "difference"), c)})
		}
		totals := totalsOf(raw, *cur)
		for _, t := range totals {
			c := str(t, "currency")
			rows = append(rows, []string{"", totalLabel("Total", t, len(totals)), money.Format(minor(t, "customers"), c), money.Format(minor(t, "ledger"), c), money.Format(minor(t, "difference"), c)})
		}
		return printTable(e.out, []string{"ACCOUNT", "NAME", "CUSTOMERS", "LEDGER", "DIFFERENCE"}, rows)
	})
}
