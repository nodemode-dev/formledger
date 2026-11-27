package cli

import (
	"encoding/json"
	"net/url"
	"strconv"
)

func deliveryVerbs() []verb {
	return []verb{
		{"make", "ORDER_ID --warehouse CODE [--date YYYY-MM-DD]", "make a draft delivery note from a confirmed sales order", deliveryMake},
		{"post", "ID", "post a draft delivery note: stock out, cost of sales in", func(e *env, a []string) error { return deliveryAction(e, a, "post") }},
		{"cancel", "ID [--date YYYY-MM-DD] [--memo TEXT]", "cancel a posted delivery note with reversals", deliveryCancel},
		{"list", "[--status S] [--order ID]", "list delivery notes", deliveryList},
		{"show", "ID", "show a delivery note with its lines", deliveryShow},
	}
}

func deliveryMake(e *env, args []string) error {
	fs := e.flags("delivery make")
	wh := fs.String("warehouse", "", "warehouse code the goods leave from")
	date := fs.String("date", "", "note date, YYYY-MM-DD; default today")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := map[string]any{"warehouse": *wh}
	if *date != "" {
		body["date"] = *date
	}
	return e.call("POST", "/api/sales/docs/"+url.PathEscape(pos[0])+"/make-delivery", nil, body, e.deliveryTable)
}

func deliveryAction(e *env, args []string, action string) error {
	pos, err := e.parse(e.flags("delivery "+action), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/delivery/notes/"+url.PathEscape(pos[0])+"/"+action, nil, map[string]any{}, e.deliveryTable)
}

func deliveryCancel(e *env, args []string) error {
	fs := e.flags("delivery cancel")
	date := fs.String("date", "", "reversal date, YYYY-MM-DD; default today")
	memo := fs.String("memo", "", "reversal memo")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/delivery/notes/"+url.PathEscape(pos[0])+"/cancel", nil, map[string]any{"date": *date, "memo": *memo}, e.deliveryTable)
}

func deliveryList(e *env, args []string) error {
	fs := e.flags("delivery list")
	status := fs.String("status", "", "draft, posted or cancelled")
	order := fs.String("order", "", "sales order id")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	if *status != "" {
		q.Set("status", *status)
	}
	if *order != "" {
		q.Set("order", *order)
	}
	return e.call("GET", "/api/delivery/notes", q, nil, e.deliveryTable)
}

func deliveryShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("delivery show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/delivery/notes/"+url.PathEscape(pos[0]), nil, nil, e.deliveryTable)
}

func (e *env) deliveryTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	if inner, ok := m["note"].(map[string]any); ok {
		m = inner
	}
	notes := []map[string]any{m}
	if list, ok := m["notes"].([]any); ok {
		notes = notes[:0]
		for _, n := range list {
			if nm, ok := n.(map[string]any); ok {
				notes = append(notes, nm)
			}
		}
	}
	rows := [][]string{}
	for _, n := range notes {
		rows = append(rows, []string{str(n, "number"), str(n, "status"), str(n, "date"), str(n, "warehouseId"),
			strconv.FormatInt(minor(n, "value"), 10), str(n, "salesOrderId"), str(n, "id")})
	}
	return printTable(e.out, []string{"NUMBER", "STATUS", "DATE", "WAREHOUSE", "VALUE", "ORDER", "ID"}, rows)
}
