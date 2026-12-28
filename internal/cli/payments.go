package cli

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func paymentVerbs() []verb {
	return []verb{
		{"new", "--customer CODE --date D --amount A [--deposit CODE] [--memo M]", "create a draft payment received; the deposit defaults to account 1120", paymentNew},
		{"post", "ID [INVOICE:AMOUNT ...]", "post a draft payment, allocating it to invoices by id or number", paymentPost},
		{"allocate", "ID INVOICE:AMOUNT...", "allocate more of a posted payment to invoices", paymentAllocate},
		{"cancel", "ID [--date D] [--memo M]", "cancel a posted payment; its ledger entry is reversed", paymentCancel},
		{"list", "[--status S] [--customer CODE] [--limit N] [--cursor C]", "list payments received", paymentList},
		{"show", "ID", "show one payment with its allocations", paymentShow},
	}
}

func (e *env) partyCurrency(kind, ref string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	list := kind + "s"
	for cursor := ""; ; {
		q := url.Values{"q": {ref}, "limit": {"200"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		raw, err := c.Do("GET", "/api/"+list, q, nil)
		if err != nil {
			return "", err
		}
		for _, m := range listOf(raw, list) {
			if cur := str(m, "currency"); str(m, "code") == ref && cur != "" {
				return cur, nil
			}
		}
		var page map[string]any
		if err := decode(raw, &page); err != nil {
			return "", err
		}
		if cursor = str(page, "next"); cursor == "" {
			break
		}
	}
	raw, err := c.Do("GET", "/api/"+list+"/"+url.PathEscape(ref), nil, nil)
	if err != nil {
		return "", plain("no %s with the code %s: %v", kind, ref, err)
	}
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return "", err
	}
	cur := str(m, "currency")
	if cur == "" {
		return "", plain("the server did not say the currency of %s %s", kind, ref)
	}
	return cur, nil
}

func (e *env) priceCurrency(kind, ref, given string, lines []string) (string, error) {
	given = strings.ToUpper(strings.TrimSpace(given))
	if !slices.ContainsFunc(lines, func(s string) bool { return strings.Count(s, ":") > 1 }) {
		return orText(given, money.DefaultCurrency), nil
	}
	cur, err := e.partyCurrency(kind, ref)
	if err != nil {
		return "", err
	}
	if given != "" && given != cur {
		return "", badUsage("--currency %s: %s %s uses %s; write the prices in %s", given, kind, ref, cur, cur)
	}
	return cur, nil
}

func paymentNew(e *env, args []string) error {
	fs := e.flags("payment new")
	customer := fs.String("customer", "", "customer code")
	date := fs.String("date", "", "payment date, YYYY-MM-DD")
	amt := fs.String("amount", "", "amount received, a decimal such as 400.00")
	deposit := fs.String("deposit", "", "deposit account code (default 1120)")
	memo := fs.String("memo", "", "memo")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	if *customer == "" || *date == "" || *amt == "" {
		return badUsage("--customer, --date and --amount are required")
	}
	cur, err := e.partyCurrency("customer", *customer)
	if err != nil {
		return err
	}
	n, err := money.Parse(*amt, cur)
	if err != nil {
		return badUsage("--amount: %v", err)
	}
	body := map[string]any{"customer": *customer, "date": *date, "amount": n, "memo": *memo}
	if *deposit != "" {
		body["deposit"] = *deposit
	}
	return e.call("POST", "/api/sales/payments", nil, body, e.paymentTable)
}

func (e *env) paymentCurrency(id string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/sales/payments/"+url.PathEscape(id), nil, nil)
	if err != nil {
		return "", err
	}
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return "", err
	}
	return orText(str(m, "currency"), money.DefaultCurrency), nil
}

type allocIn struct {
	Invoice string `json:"invoice"`
	Amount  int64  `json:"amount"`
}

func (e *env) allocations(id string, pos []string) ([]allocIn, error) {
	out := []allocIn{}
	if len(pos) == 0 {
		return out, nil
	}
	cur, err := e.paymentCurrency(id)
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

func paymentPost(e *env, args []string) error {
	pos, err := e.parse(e.flags("payment post"), args, 1, -1)
	if err != nil {
		return err
	}
	list, err := e.allocations(pos[0], pos[1:])
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/payments/"+url.PathEscape(pos[0])+"/post", nil, map[string]any{"allocations": list}, e.paymentTable)
}

func paymentAllocate(e *env, args []string) error {
	pos, err := e.parse(e.flags("payment allocate"), args, 2, -1)
	if err != nil {
		return err
	}
	list, err := e.allocations(pos[0], pos[1:])
	if err != nil {
		return err
	}
	return e.call("POST", "/api/sales/payments/"+url.PathEscape(pos[0])+"/allocate", nil, map[string]any{"allocations": list}, e.paymentTable)
}

func paymentCancel(e *env, args []string) error {
	fs := e.flags("payment cancel")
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
	return e.call("POST", "/api/sales/payments/"+url.PathEscape(pos[0])+"/cancel", nil, body, func(raw json.RawMessage) error {
		var m map[string]json.RawMessage
		if err := decode(raw, &m); err != nil {
			return err
		}
		if err := e.paymentTable(m["payment"]); err != nil {
			return err
		}
		return e.entryTable(m["reversal"])
	})
}

func paymentList(e *env, args []string) error {
	fs := e.flags("payment list")
	status := fs.String("status", "", "draft, posted or cancelled")
	customer := fs.String("customer", "", "customer code")
	limit := fs.String("limit", "", "1 to 200")
	cursor := fs.String("cursor", "", "nextCursor from the last page")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	q := url.Values{}
	for k, v := range map[string]string{"status": *status, "customer": *customer, "limit": *limit, "cursor": *cursor} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return e.call("GET", "/api/sales/payments", q, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, m := range listOf(raw, "payments") {
			cur := orText(str(m, "currency"), money.DefaultCurrency)
			rows = append(rows, []string{orText(str(m, "number"), "(draft)"), str(m, "date"), str(m, "customer"), str(m, "status"),
				money.Format(minor(m, "amount"), cur), money.Format(minor(m, "unallocated"), cur), str(m, "id")})
		}
		return printTable(e.out, []string{"NUMBER", "DATE", "CUSTOMER", "STATUS", "AMOUNT", "UNALLOCATED", "ID"}, rows)
	})
}

func paymentShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("payment show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/sales/payments/"+url.PathEscape(pos[0]), nil, nil, e.paymentTable)
}

func (e *env) paymentTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	cur := orText(str(m, "currency"), money.DefaultCurrency)
	head := strings.Join([]string{orText(str(m, "number"), "(draft)"), str(m, "date"), str(m, "customer"), str(m, "status"),
		money.Format(minor(m, "amount"), cur), "unallocated " + money.Format(minor(m, "unallocated"), cur), str(m, "id")}, "  ")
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
