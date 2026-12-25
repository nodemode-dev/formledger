package cli

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func salesVerbs() []verb {
	return []verb{
		{"new", "KIND --customer CODE --date D [--due D] [--memo M] [--currency XXX] LINE...", "create a draft quote, order or invoice; a LINE is ITEMCODE:QTY or ITEMCODE:QTY:PRICE, QTY with up to three decimals, PRICE in the customer's currency; --currency only checks that it is the one you mean", salesNew},
		{"list", "[--kind K] [--status S] [--customer CODE] [--limit N] [--cursor C]", "list sales documents", salesList},
		{"show", "ID", "show one sales document with its lines and totals", salesShow},
		{"delete", "ID", "delete a draft sales document", salesDelete},
	}
}

type salesLineIn struct {
	Item          string `json:"item"`
	QuantityMilli int64  `json:"quantityMilli"`
	UnitPrice     *int64 `json:"unitPrice,omitempty"`
}

func parseQuantity(s string) (int64, error) {
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 3 || !digits(whole) || (frac != "" && !digits(frac)) || len(whole) > 15 {
		return 0, badUsage("quantity %q must be a positive number with at most three decimals", s)
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, badUsage("quantity %q is too large", s)
	}
	f := int64(0)
	if frac != "" {
		f, _ = strconv.ParseInt(frac+strings.Repeat("0", 3-len(frac)), 10, 64)
	}
	q := w*1000 + f
	if q <= 0 {
		return 0, badUsage("quantity %q must be more than zero", s)
	}
	return q, nil
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func parseSalesLine(s, currency string) (salesLineIn, error) {
	parts := strings.Split(s, ":")
	if (len(parts) != 2 && len(parts) != 3) || parts[0] == "" {
		return salesLineIn{}, badUsage("line %q is not ITEMCODE:QTY or ITEMCODE:QTY:PRICE", s)
	}
	q, err := parseQuantity(parts[1])
	if err != nil {
		return salesLineIn{}, err
	}
	l := salesLineIn{Item: parts[0], QuantityMilli: q}
	if len(parts) == 3 {
		p, err := money.Parse(parts[2], currency)
		if err != nil {
			return salesLineIn{}, badUsage("line %q: %v", s, err)
		}
		if p < 0 {
			return salesLineIn{}, badUsage("line %q: the price must not be negative", s)
		}
		l.UnitPrice = &p
	}
	return l, nil
}

func salesNew(e *env, args []string) error {
	fs := e.flags("sales new")
	customer := fs.String("customer", "", "customer code")
	date := fs.String("date", "", "document date, YYYY-MM-DD")
	due := fs.String("due", "", "due date, YYYY-MM-DD")
	memo := fs.String("memo", "", "memo")
	currency := fs.String("currency", "", "ISO 4217 code that PRICE is written in (default: the customer's)")
	pos, err := e.parse(fs, args, 2, -1)
	if err != nil {
		return err
	}
	if *customer == "" || *date == "" {
		return badUsage("--customer and --date are required")
	}
	cur, err := e.priceCurrency("customer", *customer, *currency, pos[1:])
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
	body := map[string]any{"kind": pos[0], "customer": *customer, "date": *date, "memo": *memo, "lines": lines}
	if *due != "" {
		body["dueDate"] = *due
	}
	return e.call("POST", "/api/sales/docs", nil, body, e.salesTable)
}

func salesList(e *env, args []string) error {
	fs := e.flags("sales list")
	q := url.Values{}
	vals := map[string]*string{}
	for _, k := range []string{"kind", "status", "customer", "limit", "cursor"} {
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
	return e.call("GET", "/api/sales/docs", q, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, d := range listOf(raw, "docs") {
			cur := orText(str(d, "currency"), money.DefaultCurrency)
			rows = append(rows, []string{str(d, "kind"), orText(str(d, "number"), "(draft)"), str(d, "date"), str(d, "status"),
				str(d, "customer"), money.Format(minor(d, "total"), cur), str(d, "id")})
		}
		return printTable(e.out, []string{"KIND", "NUMBER", "DATE", "STATUS", "CUSTOMER", "TOTAL", "ID"}, rows)
	})
}

func salesShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("sales show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/sales/docs/"+url.PathEscape(pos[0]), nil, nil, e.salesTable)
}

func salesDelete(e *env, args []string) error {
	pos, err := e.parse(e.flags("sales delete"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("DELETE", "/api/sales/docs/"+url.PathEscape(pos[0]), nil, nil, nil)
}

func milliText(q int64) string {
	s := strconv.FormatInt(q/1000, 10)
	if f := q % 1000; f != 0 {
		s += strings.TrimRight("."+strconv.FormatInt(1000+f, 10)[1:], "0")
	}
	return s
}

func (e *env) salesTable(raw json.RawMessage) error {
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
				money.Format(minor(l, "unitPrice"), cur), str(l, "taxRate"), str(l, "incomeAccount"),
				money.Format(minor(l, "lineSubtotal"), cur), money.Format(minor(l, "lineTax"), cur), money.Format(minor(l, "lineTotal"), cur)})
		}
	}
	rows = append(rows, []string{"", "TOTALS", "", "", "", "", money.Format(minor(m, "subtotal"), cur),
		money.Format(minor(m, "taxTotal"), cur), money.Format(minor(m, "total"), cur)})
	head := strings.Join([]string{str(m, "kind"), orText(str(m, "number"), "(draft)"), str(m, "date"), "due " + orText(str(m, "dueDate"), "-"),
		str(m, "status"), str(m, "customer"), cur, str(m, "id")}, "  ")
	if _, err := e.out.Write([]byte(head + "\n")); err != nil {
		return err
	}
	return printTable(e.out, []string{"ITEM", "DESCRIPTION", "QTY", "PRICE", "TAX", "INCOME", "SUBTOTAL", "TAX", "TOTAL"}, rows)
}
