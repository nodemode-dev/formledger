package cli

import (
	"encoding/json"
	"flag"
	"net/url"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func itemVerbs() []verb {
	return []verb{
		{"list", "[--q TEXT] [--active 1|0] [--limit N] [--cursor C]", "list items, searching code and name", itemsList},
		{"add", "CODE NAME PRICE [--currency XXX] [--unit U] [--income CODE] [--tax CODE] [--description TEXT]", "add an item; PRICE is a decimal such as 19.99", itemsAdd},
		{"show", "CODE", "show one item", itemsShow},
		{"update", "CODE [--name N] [--description D] [--unit U] [--price P] [--income CODE] [--tax CODE|none] [--active true|false]", "change an item", itemsUpdate},
		{"deactivate", "CODE", "mark an item inactive so new lines cannot use it", itemsDeactivate},
	}
}

func taxVerbs() []verb {
	return []verb{
		{"list", "", "list the tax rates", taxList},
		{"add", "CODE NAME RATE PAYABLE", "add a tax rate; RATE is basis points (725) or a percent with at most two decimals (7.25%); PAYABLE is a liability account code", taxAdd},
		{"update", "CODE [--name N] [--rate RATE] [--active true|false]", "change a tax rate; a rate already used on a document line cannot change", taxUpdate},
	}
}

func itemsList(e *env, args []string) error {
	fs := e.flags("items list")
	q := fs.String("q", "", "text to find in code or name")
	active := fs.String("active", "", "1 for active items, 0 for inactive")
	limit := fs.String("limit", "", "items per page")
	cursor := fs.String("cursor", "", "the nextCursor of the page before")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	v := url.Values{}
	for k, s := range map[string]string{"q": *q, "active": *active, "limit": *limit, "cursor": *cursor} {
		if s != "" {
			v.Set(k, s)
		}
	}
	return e.call("GET", "/api/items", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, it := range listOf(raw, "items") {
			n, _ := strconv.ParseInt(str(it, "salePrice"), 10, 64)
			rows = append(rows, []string{str(it, "code"), str(it, "name"), str(it, "unit"),
				money.Format(n, str(it, "currency")), str(it, "incomeAccount"), str(it, "taxRate"), str(it, "active")})
		}
		return printTable(e.out, []string{"CODE", "NAME", "UNIT", "PRICE", "INCOME", "TAX", "ACTIVE"}, rows)
	})
}

func itemsAdd(e *env, args []string) error {
	fs := e.flags("items add")
	currency := fs.String("currency", money.DefaultCurrency, "ISO 4217 code")
	unit := fs.String("unit", "", "unit of sale (default each)")
	income := fs.String("income", "", "income account code (default: the lowest-code income account)")
	tax := fs.String("tax", "", "default tax rate code")
	desc := fs.String("description", "", "longer description")
	pos, err := e.parse(fs, args, 3, 3)
	if err != nil {
		return err
	}
	cur := strings.ToUpper(*currency)
	price, err := money.Parse(pos[2], cur)
	if err != nil {
		return plain("price %s: %v", pos[2], err)
	}
	body := map[string]any{"code": pos[0], "name": pos[1], "salePrice": price, "currency": cur}
	for k, s := range map[string]string{"unit": *unit, "incomeAccount": *income, "taxRate": *tax, "description": *desc} {
		if s != "" {
			body[k] = s
		}
	}
	return e.call("POST", "/api/items", nil, body, nil)
}

func (e *env) item(code string) (map[string]any, error) {
	c, err := e.api()
	if err != nil {
		return nil, err
	}
	raw, err := c.Do("GET", "/api/items", url.Values{"q": {code}, "limit": {"200"}}, nil)
	if err != nil {
		return nil, err
	}
	for _, it := range listOf(raw, "items") {
		if str(it, "code") == code {
			return it, nil
		}
	}
	return nil, plain("no item with the code %s", code)
}

func itemsShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("items show"), args, 1, 1)
	if err != nil {
		return err
	}
	it, err := e.item(pos[0])
	if err != nil {
		return err
	}
	return e.call("GET", "/api/items/"+url.PathEscape(str(it, "id")), nil, nil, nil)
}

func setFlags(fs *flag.FlagSet) map[string]string {
	out := map[string]string{}
	fs.Visit(func(f *flag.Flag) { out[f.Name] = f.Value.String() })
	return out
}

func parseActive(s string) (bool, error) {
	b, err := strconv.ParseBool(s)
	if err != nil {
		return false, badUsage("--active takes true or false")
	}
	return b, nil
}

func itemsUpdate(e *env, args []string) error {
	fs := e.flags("items update")
	fs.String("name", "", "new name")
	fs.String("description", "", "new description")
	fs.String("unit", "", "new unit")
	fs.String("price", "", "new price as a decimal")
	fs.String("income", "", "new income account code")
	fs.String("tax", "", "new default tax rate code, or none")
	fs.String("active", "", "true or false")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	set := setFlags(fs)
	delete(set, "table")
	delete(set, "token-file")
	if len(set) == 0 {
		return badUsage("give at least one change")
	}
	it, err := e.item(pos[0])
	if err != nil {
		return err
	}
	body := map[string]any{}
	for flagName, key := range map[string]string{"name": "name", "description": "description", "unit": "unit", "income": "incomeAccount"} {
		if v, ok := set[flagName]; ok {
			body[key] = v
		}
	}
	if v, ok := set["tax"]; ok {
		if strings.EqualFold(v, "none") {
			v = ""
		}
		body["taxRate"] = v
	}
	if v, ok := set["price"]; ok {
		price, err := money.Parse(v, str(it, "currency"))
		if err != nil {
			return plain("price %s: %v", v, err)
		}
		body["salePrice"] = price
	}
	if v, ok := set["active"]; ok {
		b, err := parseActive(v)
		if err != nil {
			return err
		}
		body["active"] = b
	}
	return e.call("PATCH", "/api/items/"+url.PathEscape(str(it, "id")), nil, body, nil)
}

func itemsDeactivate(e *env, args []string) error {
	pos, err := e.parse(e.flags("items deactivate"), args, 1, 1)
	if err != nil {
		return err
	}
	it, err := e.item(pos[0])
	if err != nil {
		return err
	}
	return e.call("PATCH", "/api/items/"+url.PathEscape(str(it, "id")), nil, map[string]any{"active": false}, nil)
}

func parseRateBP(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "%") {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 0 || n > 10000 {
			return 0, badUsage("rate %q: give whole basis points 0 to 10000, or a percent such as 7.25%%", s)
		}
		return n, nil
	}
	whole, frac, _ := strings.Cut(strings.TrimSuffix(s, "%"), ".")
	if whole == "" || len(frac) > 2 || !rateDigits(whole) || !rateDigits(frac) {
		return 0, badUsage("rate %q: a percent takes at most two decimals, such as 7.25%%", s)
	}
	frac = (frac + "00")[:2]
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w > 100 {
		return 0, badUsage("rate %q: at most 100%%", s)
	}
	f, _ := strconv.ParseInt(frac, 10, 64)
	n := w*100 + f
	if n > 10000 {
		return 0, badUsage("rate %q: at most 100%%", s)
	}
	return n, nil
}

func rateDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func taxList(e *env, args []string) error {
	if _, err := e.parse(e.flags("tax list"), args, 0, 0); err != nil {
		return err
	}
	return e.call("GET", "/api/tax-rates", nil, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, t := range listOf(raw, "taxRates") {
			n, _ := strconv.ParseInt(str(t, "rateBp"), 10, 64)
			pct := strconv.FormatInt(n/100, 10) + "." + strconv.FormatInt(100+n%100, 10)[1:] + "%"
			rows = append(rows, []string{str(t, "code"), str(t, "name"), str(t, "rateBp"), pct, str(t, "payableAccount"), str(t, "active")})
		}
		return printTable(e.out, []string{"CODE", "NAME", "BP", "PERCENT", "PAYABLE", "ACTIVE"}, rows)
	})
}

func taxAdd(e *env, args []string) error {
	pos, err := e.parse(e.flags("tax add"), args, 4, 4)
	if err != nil {
		return err
	}
	bp, err := parseRateBP(pos[2])
	if err != nil {
		return err
	}
	return e.call("POST", "/api/tax-rates", nil, map[string]any{"code": pos[0], "name": pos[1], "rateBp": bp, "payableAccount": pos[3]}, nil)
}

func taxUpdate(e *env, args []string) error {
	fs := e.flags("tax update")
	fs.String("name", "", "new name")
	fs.String("rate", "", "new rate in basis points or percent")
	fs.String("active", "", "true or false")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	set := setFlags(fs)
	body := map[string]any{}
	if v, ok := set["name"]; ok {
		body["name"] = v
	}
	if v, ok := set["rate"]; ok {
		bp, err := parseRateBP(v)
		if err != nil {
			return err
		}
		body["rateBp"] = bp
	}
	if v, ok := set["active"]; ok {
		b, err := parseActive(v)
		if err != nil {
			return err
		}
		body["active"] = b
	}
	if len(body) == 0 {
		return badUsage("give at least one change")
	}
	c, err := e.api()
	if err != nil {
		return err
	}
	raw, err := c.Do("GET", "/api/tax-rates", nil, nil)
	if err != nil {
		return err
	}
	for _, t := range listOf(raw, "taxRates") {
		if str(t, "code") == pos[0] {
			return e.call("PATCH", "/api/tax-rates/"+url.PathEscape(str(t, "id")), nil, body, nil)
		}
	}
	return plain("no tax rate with the code %s", pos[0])
}
