package cli

import (
	"encoding/json"
	"net/url"
)

func salesFlowVerbs() []verb {
	return []verb{
		{"confirm", "ID", "confirm a draft quote or order; the server gives it its SQ or SO number", func(e *env, a []string) error { return salesAction(e, a, "confirm") }},
		{"cancel", "ID", "cancel a confirmed quote or order (refused while an order or invoice depends on it)", func(e *env, a []string) error { return salesAction(e, a, "cancel") }},
		{"make-order", "QUOTE_ID [--date YYYY-MM-DD] [--again]", "make a draft order from a confirmed quote (default date: today, US Eastern)", salesMakeOrder},
		{"amend", "ID [--date YYYY-MM-DD]", "make a draft amendment of a confirmed or cancelled quote or order", salesAmend},
		{"chain", "ID", "the documents before and after a sales document", salesChain},
	}
}

func salesAction(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("sales "+action), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/docs/"+url.PathEscape(pos[0])+"/"+action, nil, map[string]any{}, e.salesDocTable)
}

func salesMakeOrder(e *env, args []string) error {
	fs := e.flags("sales make-order")
	date := fs.String("date", "", "date of the order, YYYY-MM-DD")
	again := fs.Bool("again", false, "make another order even when the quote already has one")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	var q url.Values
	if *again {
		q = url.Values{"again": {"1"}}
	}
	return e.call("POST", "/api/sales/docs/"+url.PathEscape(pos[0])+"/make-order", q, dateBody(*date), e.salesDocTable)
}

func salesAmend(e *env, args []string) error {
	fs := e.flags("sales amend")
	date := fs.String("date", "", "date of the amendment, YYYY-MM-DD (default: the original's)")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/docs/"+url.PathEscape(pos[0])+"/amend", nil, dateBody(*date), e.salesDocTable)
}

func dateBody(date string) map[string]any {
	if date == "" {
		return map[string]any{}
	}
	return map[string]any{"date": date}
}

func salesDocRow(d map[string]any, relation string) []string {
	number := str(d, "number")
	if number == "" {
		number = "(draft)"
	}
	return []string{relation, str(d, "kind"), number, str(d, "status"), str(d, "date"), str(d, "total"), str(d, "currency"), str(d, "id")}
}

var salesDocHead = []string{"RELATION", "KIND", "NUMBER", "STATUS", "DATE", "TOTAL", "CURRENCY", "ID"}

func (e *env) salesDocTable(raw json.RawMessage) error {
	var d map[string]any
	if err := decode(raw, &d); err != nil {
		return err
	}
	return printTable(e.out, salesDocHead, [][]string{salesDocRow(d, "")})
}

func salesChain(e *env, args []string) error {
	pos, err := e.parse(e.flags("sales chain"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/sales/docs/"+url.PathEscape(pos[0])+"/chain", nil, nil, func(raw json.RawMessage) error {
		var c struct {
			Doc    map[string]any   `json:"doc"`
			Before []map[string]any `json:"before"`
			After  []map[string]any `json:"after"`
		}
		if err := decode(raw, &c); err != nil {
			return err
		}
		var rows [][]string
		for i := len(c.Before) - 1; i >= 0; i-- {
			rows = append(rows, salesDocRow(c.Before[i], str(c.Before[i], "relation")))
		}
		rows = append(rows, salesDocRow(c.Doc, "this"))
		for _, d := range c.After {
			rows = append(rows, salesDocRow(d, str(d, "relation")))
		}
		return printTable(e.out, salesDocHead, rows)
	})
}
