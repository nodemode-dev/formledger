package cli

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func payVerbs() []verb {
	return []verb{
		{"new", "--supplier CODE --date D --amount A [--from CODE] [--memo M]", "create a draft payment made; the account paid from defaults to 1120", payNew},
		{"post", "ID [INVOICE:AMOUNT ...]", "post a draft payment made, allocating it to purchase invoices by id or number", payPost},
		{"allocate", "ID INVOICE:AMOUNT...", "allocate more of a posted payment made to purchase invoices", payAllocate},
		{"cancel", "ID [--date D] [--memo M]", "cancel a posted payment made; its ledger entry is reversed", payCancel},
		{"list", "[--status S] [--supplier CODE] [--limit N] [--cursor C]", "list payments made", payList},
		{"show", "ID", "show one payment made with its allocations", payShow},
	}
}

func (e *env) supplierCurrency(code string) string {
	c, err := e.api()
	if err != nil {
		return money.DefaultCurrency
	}
	raw, err := c.Do("GET", "/api/suppliers", nil, nil)
	if err != nil {
		return money.DefaultCurrency
	}
	for _, m := range listOf(raw, "suppliers", "items") {
		if str(m, "code") == code {
			return orText(str(m, "currency"), money.DefaultCurrency)
		}
	}
	return money.DefaultCurrency
}

func payNew(e *env, args []string) error {
	fs := e.flags("pay new")
	supplier := fs.String("supplier", "", "supplier code")
	date := fs.String("date", "", "payment date, YYYY-MM-DD")
	amt := fs.String("amount", "", "amount paid, a decimal such as 400.00")
	from := fs.String("from", "", "code of the account paid from (default 1120)")
	memo := fs.String("memo", "", "memo")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	if *supplier == "" || *date == "" || *amt == "" {
		return badUsage("--supplier, --date and --amount are required")
	}
	n, err := money.Parse(*amt, e.supplierCurrency(*supplier))
	if err != nil {
		return badUsage("--amount: %v", err)
	}
	body := map[string]any{"supplier": *supplier, "date": *date, "amount": n, "memo": *memo}
	if *from != "" {
		body["paidFrom"] = *from
	}
	return e.call("POST", "/api/purchase/payments", nil, body, e.payTable)
}

func (e *env) payCurrency(id string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/purchase/payments/"+url.PathEscape(id), nil, nil)
	if err != nil {
		return "", err
	}
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return "", err
	}
	return orText(str(m, "currency"), money.DefaultCurrency), nil
}

func (e *env) payAllocations(id string, pos []string) ([]allocIn, error) {
	out := []allocIn{}
	if len(pos) == 0 {
		return out, nil
	}
	cur, err := e.payCurrency(id)
	if err != nil {
		return nil, err
	}
	for _, s := range pos {
		i := strings.LastIndex(s, ":")
		if i <= 0 {
			return nil, badUsage("allocation %q is not INVOICE:AMOUNT", s)
		}
		n, err := money.Parse(s[i+1:], cur)
		if err != nil {
			return nil, badUsage("allocation %q: %v", s, err)
		}
		out = append(out, allocIn{Invoice: s[:i], Amount: n})
	}
	return out, nil
}

func payPost(e *env, args []string) error {
	pos, err := e.parse(e.flags("pay post"), args, 1, -1)
	if err != nil {
		return err
	}
	list, err := e.payAllocations(pos[0], pos[1:])
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/payments/"+url.PathEscape(pos[0])+"/post", nil, map[string]any{"allocations": list}, e.payTable)
}

func payAllocate(e *env, args []string) error {
	pos, err := e.parse(e.flags("pay allocate"), args, 2, -1)
	if err != nil {
		return err
	}
	list, err := e.payAllocations(pos[0], pos[1:])
	if err != nil {
		return err
	}
	return e.call("POST", "/api/purchase/payments/"+url.PathEscape(pos[0])+"/allocate", nil, map[string]any{"allocations": list}, e.payTable)
}

func payCancel(e *env, args []string) error {
	fs := e.flags("pay cancel")
	date := fs.String("date", "", "date of the reversal, YYYY-MM-DD")
	memo := fs.String("memo", "", "memo of the reversal")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if *date != "" {
		body["date"] = *date
	}
	if *memo != "" {
		body["memo"] = *memo
	}
	return e.call("POST", "/api/purchase/payments/"+url.PathEscape(pos[0])+"/cancel", nil, body, func(raw json.RawMessage) error {
		var m map[string]json.RawMessage
		if err := decode(raw, &m); err != nil {
			return err
		}
		if err := e.payTable(m["payment"]); err != nil {
			return err
		}
		return e.entryTable(m["reversal"])
	})
}

func payList(e *env, args []string) error {
	fs := e.flags("pay list")
	status := fs.String("status", "", "draft, posted or cancelled")
	supplier := fs.String("supplier", "", "supplier code")
	limit := fs.String("limit", "", "1 to 200")
	cursor := fs.String("cursor", "", "nextCursor from the last page")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	for k, v := range map[string]string{"status": *status, "supplier": *supplier, "limit": *limit, "cursor": *cursor} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return e.call("GET", "/api/purchase/payments", q, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, m := range listOf(raw, "payments") {
			cur := orText(str(m, "currency"), money.DefaultCurrency)
			rows = append(rows, []string{orText(str(m, "number"), "(draft)"), str(m, "date"), str(m, "supplier"), str(m, "status"),
				money.Format(minor(m, "amount"), cur), money.Format(minor(m, "unallocated"), cur), str(m, "id")})
		}
		return printTable(e.out, []string{"NUMBER", "DATE", "SUPPLIER", "STATUS", "AMOUNT", "UNALLOCATED", "ID"}, rows)
	})
}

func payShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("pay show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/purchase/payments/"+url.PathEscape(pos[0]), nil, nil, e.payTable)
}

func (e *env) payTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	cur := orText(str(m, "currency"), money.DefaultCurrency)
	head := strings.Join([]string{orText(str(m, "number"), "(draft)"), str(m, "date"), str(m, "supplier"), str(m, "status"),
		money.Format(minor(m, "amount"), cur), "unallocated " + money.Format(minor(m, "unallocated"), cur), str(m, "id")}, "  ")
	if b, ok := m["paidFromBalance"].(float64); ok {
		head += "  " + str(m, "paidFrom") + " balance after " + money.Format(int64(b), cur)
		if m["overdrawn"] == true {
			head += " (overdrawn)"
		}
	}
	if _, err := e.out.Write([]byte(head + "\n")); err != nil {
		return err
	}
	var rows [][]string
	if ls, ok := m["allocations"].([]any); ok {
		for _, x := range ls {
			a, _ := x.(map[string]any)
			rows = append(rows, []string{orText(str(a, "invoiceNumber"), str(a, "invoiceId")), money.Format(minor(a, "amount"), cur)})
		}
	}
	return printTable(e.out, []string{"INVOICE", "ALLOCATED"}, rows)
}
