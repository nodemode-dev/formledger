package cli

import (
	"encoding/json"
	"net/url"
)

func purchaseFlowVerbs() []verb {
	return []verb{
		{"confirm", "ID", "confirm a draft purchase order; the server gives it its PO number", func(e *env, a []string) error { return pfOrderAction(e, a, "confirm") }},
		{"cancel", "ID", "cancel a confirmed purchase order (refused while a receipt or invoice made from it is not cancelled)", func(e *env, a []string) error { return pfOrderAction(e, a, "cancel") }},
		{"amend", "ID [--date YYYY-MM-DD]", "make a draft amendment of a confirmed or cancelled purchase order", pfAmend},
		{"make-receipt", "ORDER_ID --warehouse CODE [--date YYYY-MM-DD]", "make a draft goods receipt for the whole of a confirmed order (default date: today, US Eastern)", pfMakeReceipt},
		{"chain", "ID", "the documents before and after a purchase document", pfChain},
	}
}

func receiptVerbs() []verb {
	return []verb{
		{"post", "ID", "post a draft goods receipt: GR number, stock in, inventory debit and goods received not invoiced credit", pfReceiptPost},
		{"cancel", "ID [--date YYYY-MM-DD] [--memo TEXT]", "cancel a posted goods receipt: stock out and a reversal of its entry", pfReceiptCancel},
	}
}

func pfOrderAction(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("purchase "+action), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/docs/"+url.PathEscape(pos[0])+"/"+action, nil, map[string]any{}, e.pfDocTable)
}

func pfAmend(e *env, args []string) error {
	fs := e.flags("purchase amend")
	date := fs.String("date", "", "date of the amendment, YYYY-MM-DD (default: the original's)")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/docs/"+url.PathEscape(pos[0])+"/amend", nil, dateBody(*date), e.pfDocTable)
}

func pfMakeReceipt(e *env, args []string) error {
	fs := e.flags("purchase make-receipt")
	date := fs.String("date", "", "date of the receipt, YYYY-MM-DD")
	warehouse := fs.String("warehouse", "", "code of the warehouse the goods arrive in")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := dateBody(*date)
	body["warehouse"] = *warehouse
	return e.call("POST", "/api/purchase/docs/"+url.PathEscape(pos[0])+"/make-receipt", nil, body, e.pfDocTable)
}

func pfReceiptPost(e *env, args []string) error {
	pos, err := e.parse(e.flags("receipt post"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/receipts/"+url.PathEscape(pos[0])+"/post", nil, map[string]any{}, e.pfDocTable)
}

func pfReceiptCancel(e *env, args []string) error {
	fs := e.flags("receipt cancel")
	date := fs.String("date", "", "date of the reversal, YYYY-MM-DD (default: today)")
	memo := fs.String("memo", "", "memo of the reversal")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := dateBody(*date)
	if *memo != "" {
		body["memo"] = *memo
	}
	return e.call("POST", "/api/purchase/receipts/"+url.PathEscape(pos[0])+"/cancel", nil, body, e.pfDocTable)
}

var pfDocHead = []string{"RELATION", "KIND", "NUMBER", "STATUS", "DATE", "TOTAL", "CURRENCY", "ENTRY", "ID"}

func pfDocRow(d map[string]any, relation string) []string {
	number := str(d, "number")
	if number == "" {
		number = "(draft)"
	}
	return []string{relation, str(d, "kind"), number, str(d, "status"), str(d, "date"), str(d, "total"), str(d, "currency"),
		str(d, "journalEntryId"), str(d, "id")}
}

func (e *env) pfDocTable(raw json.RawMessage) error {
	var d map[string]any
	if err := decode(raw, &d); err != nil {
		return err
	}
	return printTable(e.out, pfDocHead, [][]string{pfDocRow(d, "")})
}

func pfChain(e *env, args []string) error {
	pos, err := e.parse(e.flags("purchase chain"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/purchase/docs/"+url.PathEscape(pos[0])+"/chain", nil, nil, func(raw json.RawMessage) error {
		var c struct {
			Doc    map[string]any   `json:"doc"`
			Before []map[string]any `json:"before"`
			After  []map[string]any `json:"after"`
		}
		if err := decode(raw, &c); err != nil {
			return err
		}
		var rows [][]string
		for _, d := range c.Before {
			rows = append(rows, pfDocRow(d, str(d, "relation")))
		}
		rows = append(rows, pfDocRow(c.Doc, "this"))
		for _, d := range c.After {
			rows = append(rows, pfDocRow(d, str(d, "relation")))
		}
		return printTable(e.out, pfDocHead, rows)
	})
}
