package cli

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func purchaseVerbs() []verb {
	return []verb{
		{"new", "KIND --supplier CODE --date D [--due D] [--warehouse CODE] [--ref R] [--memo M] [--currency XXX] LINE...", "create a draft purchase order, receipt or invoice; a LINE is ITEMCODE:QTY or ITEMCODE:QTY:PRICE, QTY with up to three decimals, PRICE in the supplier's currency; --currency only checks that it is the one you mean", purchaseNew},
		{"list", "[--kind K] [--status S] [--supplier CODE] [--limit N] [--cursor C]", "list purchase documents", purchaseList},
		{"show", "ID", "show one purchase document with its lines and totals", purchaseShow},
		{"delete", "ID", "delete a draft purchase document", purchaseDelete},
	}
}

func purchaseNew(e *env, args []string) error {
	fs := e.flags("purchase new")
	supplier := fs.String("supplier", "", "supplier code")
	date := fs.String("date", "", "document date, YYYY-MM-DD")
	due := fs.String("due", "", "due date, YYYY-MM-DD")
	warehouse := fs.String("warehouse", "", "warehouse code")
	ref := fs.String("ref", "", "the supplier's own reference")
	memo := fs.String("memo", "", "memo")
	currency := fs.String("currency", "", "ISO 4217 code that PRICE is written in (default: the supplier's)")
	pos, err := e.parse(fs, args, 2, -1)
	if err != nil {
		return err
	}
	if *supplier == "" || *date == "" {
		return badUsage("--supplier and --date are required")
	}
	cur, err := e.priceCurrency("supplier", *supplier, *currency, pos[1:])
	if err != nil {
		return err
	}
	lines := make([]salesLineIn, 0, len(pos)-1)
	for _, s := range pos[1:] {
		l, err := parseSalesLine(s, cur)
		if err != nil {
			return err
		}
		lines = append(lines, l)
	}
	body := map[string]any{"kind": pos[0], "supplier": *supplier, "date": *date, "memo": *memo, "supplierRef": *ref, "lines": lines}
	if *due != "" {
		body["dueDate"] = *due
	}
	if *warehouse != "" {
		body["warehouse"] = *warehouse
	}
	return e.call("POST", "/api/purchase/docs", nil, body, e.purchaseTable)
}

func purchaseList(e *env, args []string) error {
	fs := e.flags("purchase list")
	q := url.Values{}
	vals := map[string]*string{}
	for _, k := range []string{"kind", "status", "supplier", "limit", "cursor"} {
		vals[k] = fs.String(k, "", k)
	}
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	for k, v := range vals {
		if *v != "" {
			q.Set(k, *v)
		}
	}
	return e.call("GET", "/api/purchase/docs", q, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, d := range listOf(raw, "docs") {
			cur := orText(str(d, "currency"), money.DefaultCurrency)
			rows = append(rows, []string{str(d, "kind"), orText(str(d, "number"), "(draft)"), str(d, "date"), str(d, "status"),
				str(d, "supplier"), money.Format(minor(d, "total"), cur), str(d, "id")})
		}
		return printTable(e.out, []string{"KIND", "NUMBER", "DATE", "STATUS", "SUPPLIER", "TOTAL", "ID"}, rows)
	})
}

func purchaseShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("purchase show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/purchase/docs/"+url.PathEscape(pos[0]), nil, nil, e.purchaseTable)
}

func purchaseDelete(e *env, args []string) error {
	pos, err := e.parse(e.flags("purchase delete"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("DELETE", "/api/purchase/docs/"+url.PathEscape(pos[0]), nil, nil, nil)
}

func (e *env) purchaseTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	cur := orText(str(m, "currency"), money.DefaultCurrency)
	var rows [][]string
	if ls, ok := m["lines"].([]any); ok {
		for _, x := range ls {
			l, _ := x.(map[string]any)
			rows = append(rows, []string{str(l, "item"), str(l, "description"), milliText(minor(l, "quantityMilli")),
				money.Format(minor(l, "unitPrice"), cur), str(l, "taxRate"), str(l, "expenseAccount"),
				money.Format(minor(l, "lineSubtotal"), cur), money.Format(minor(l, "lineTax"), cur), money.Format(minor(l, "lineTotal"), cur)})
		}
	}
	rows = append(rows, []string{"", "TOTALS", "", "", "", "", money.Format(minor(m, "subtotal"), cur),
		money.Format(minor(m, "taxTotal"), cur), money.Format(minor(m, "total"), cur)})
	head := strings.Join([]string{str(m, "kind"), orText(str(m, "number"), "(draft)"), str(m, "date"), "due " + orText(str(m, "dueDate"), "-"),
		str(m, "status"), str(m, "supplier"), "warehouse " + orText(str(m, "warehouse"), "-"), cur, str(m, "id")}, "  ")
	if _, err := e.out.Write([]byte(head + "\n")); err != nil {
		return err
	}
	return printTable(e.out, []string{"ITEM", "DESCRIPTION", "QTY", "PRICE", "TAX", "EXPENSE", "SUBTOTAL", "TAX", "TOTAL"}, rows)
}
