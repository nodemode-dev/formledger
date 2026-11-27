package cli

import (
	"encoding/json"
	"net/url"
	"strconv"
)

func invoiceVerbs() []verb {
	return []verb{
		{"make", "ORDER_ID [--date YYYY-MM-DD]", "make a draft invoice from a confirmed order", invoiceMake},
		{"post", "ID", "post a draft invoice to the ledger", func(e *env, a []string) error { return invoiceAction(e, a, "post") }},
		{"cancel", "ID [--date YYYY-MM-DD] [--memo TEXT]", "cancel a posted invoice with a reversal", invoiceCancel},
		{"show", "ID", "show an invoice with what is outstanding", invoiceShow},
	}
}

func invoiceMake(e *env, args []string) error {
	fs := e.flags("invoice make")
	date := fs.String("date", "", "invoice date, YYYY-MM-DD; default today")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if *date != "" {
		body["date"] = *date
	}
	return e.call("POST", "/api/sales/docs/"+url.PathEscape(pos[0])+"/make-invoice", nil, body, e.invoiceTable)
}

func invoiceAction(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("invoice "+action), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/invoices/"+url.PathEscape(pos[0])+"/"+action, nil, map[string]any{}, e.invoiceTable)
}

func invoiceCancel(e *env, args []string) error {
	fs := e.flags("invoice cancel")
	date := fs.String("date", "", "reversal date, YYYY-MM-DD; default today")
	memo := fs.String("memo", "", "reversal memo")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/invoices/"+url.PathEscape(pos[0])+"/cancel", nil, map[string]any{"date": *date, "memo": *memo}, e.invoiceTable)
}

func invoiceShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("invoice show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/sales/invoices/"+url.PathEscape(pos[0]), nil, nil, e.invoiceTable)
}

func (e *env) invoiceTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	if inner, ok := m["invoice"].(map[string]any); ok {
		m = inner
	}
	out := ""
	if _, ok := m["outstanding"]; ok {
		out = strconv.FormatInt(minor(m, "outstanding"), 10)
	}
	return printTable(e.out, []string{"NUMBER", "STATUS", "DATE", "DUE", "TOTAL", "OUTSTANDING", "CURRENCY", "ENTRY", "ID"}, [][]string{{
		str(m, "number"), str(m, "status"), str(m, "date"), str(m, "dueDate"), strconv.FormatInt(minor(m, "total"), 10),
		out, str(m, "currency"), str(m, "journalEntryNumber"), str(m, "id"),
	}})
}
