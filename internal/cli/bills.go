package cli

import (
	"encoding/json"
	"net/url"
	"strconv"
)

func billVerbs() []verb {
	return []verb{
		{"make", "ORDER_ID [--ref R] [--date YYYY-MM-DD]", "make a draft purchase invoice from a confirmed purchase order", billMake},
		{"post", "ID", "post a draft purchase invoice to the ledger", func(e *env, a []string) error { return billAction(e, a, "post") }},
		{"cancel", "ID [--date YYYY-MM-DD] [--memo TEXT]", "cancel a posted purchase invoice with a reversal", billCancel},
		{"show", "ID", "show a purchase invoice with what is outstanding", billShow},
	}
}

func billMake(e *env, args []string) error {
	fs := e.flags("bill make")
	ref := fs.String("ref", "", "the supplier's own invoice number")
	date := fs.String("date", "", "invoice date, YYYY-MM-DD; default today")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if *ref != "" {
		body["supplierRef"] = *ref
	}
	if *date != "" {
		body["date"] = *date
	}
	return e.call("POST", "/api/purchase/docs/"+url.PathEscape(pos[0])+"/make-invoice", nil, body, e.billTable)
}

func billAction(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("bill "+action), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/invoices/"+url.PathEscape(pos[0])+"/"+action, nil, map[string]any{}, e.billTable)
}

func billCancel(e *env, args []string) error {
	fs := e.flags("bill cancel")
	date := fs.String("date", "", "reversal date, YYYY-MM-DD; default today")
	memo := fs.String("memo", "", "reversal memo")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/invoices/"+url.PathEscape(pos[0])+"/cancel", nil, map[string]any{"date": *date, "memo": *memo}, e.billTable)
}

func billShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("bill show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/purchase/invoices/"+url.PathEscape(pos[0]), nil, nil, e.billTable)
}

func (e *env) billTable(raw json.RawMessage) error {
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
	return printTable(e.out, []string{"NUMBER", "REF", "STATUS", "DATE", "DUE", "TOTAL", "OUTSTANDING", "CURRENCY", "ENTRY", "ID"}, [][]string{{
		str(m, "number"), str(m, "supplierRef"), str(m, "status"), str(m, "date"), str(m, "dueDate"), strconv.FormatInt(minor(m, "total"), 10),
		out, str(m, "currency"), str(m, "journalEntryNumber"), str(m, "id"),
	}})
}
