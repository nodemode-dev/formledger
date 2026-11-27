package cli

import (
	"encoding/json"
	"flag"
	"net/url"
	"strconv"
	"strings"
)

func supplierVerbs() []verb {
	return []verb{
		{"list", "[--q TEXT] [--active yes|no] [--limit N] [--cursor C]", "list suppliers, searching code and name with --q", suppliersList},
		{"add", "CODE NAME [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--payable CODE] [--currency C]", "add a supplier", suppliersAdd},
		{"show", "CODE", "show one supplier", suppliersShow},
		{"update", "CODE [--name N] [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--payable CODE] [--currency C] [--activate]", "change a supplier", suppliersUpdate},
		{"deactivate", "CODE", "mark a supplier inactive; suppliers are never deleted", suppliersDeactivate},
	}
}

var supplierHead = []string{"CODE", "NAME", "EMAIL", "CURRENCY", "PAYABLE", "TERMS", "ACTIVE"}

func supplierRow(c map[string]any) []string {
	return []string{str(c, "code"), str(c, "name"), str(c, "email"), str(c, "currency"), str(c, "payableAccount"), str(c, "paymentTermsDays"), str(c, "active")}
}

func (e *env) showSupplier(raw json.RawMessage) error {
	return e.show(raw, func() error {
		var c map[string]any
		if err := decode(raw, &c); err != nil {
			return err
		}
		return printTable(e.out, supplierHead, [][]string{supplierRow(c)})
	})
}

func suppliersList(e *env, args []string) error {
	fs := e.flags("suppliers list")
	q := fs.String("q", "", "text to find in the code or name")
	active := fs.String("active", "", "yes for active suppliers only, no for inactive only")
	limit := fs.Int("limit", 0, "at most this many suppliers (1 to 200)")
	cursor := fs.String("cursor", "", "the next value of an earlier page")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	v := url.Values{}
	if *q != "" {
		v.Set("q", *q)
	}
	switch strings.ToLower(*active) {
	case "":
	case "yes", "true", "1":
		v.Set("active", "1")
	case "no", "false", "0":
		v.Set("active", "0")
	default:
		return badUsage("--active must be yes or no")
	}
	if *limit > 0 {
		v.Set("limit", strconv.Itoa(*limit))
	}
	if *cursor != "" {
		v.Set("cursor", *cursor)
	}
	return e.call("GET", "/api/suppliers", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, c := range listOf(raw, "suppliers") {
			rows = append(rows, supplierRow(c))
		}
		return printTable(e.out, supplierHead, rows)
	})
}

type supplierFlags struct {
	fs                                                    *flag.FlagSet
	name, email, phone, address, taxID, payable, currency *string
	terms                                                 *int
}

func (e *env) supplierFlags(name string, withName bool) supplierFlags {
	fs := e.flags(name)
	f := supplierFlags{fs: fs}
	if withName {
		f.name = fs.String("name", "", "the supplier's name")
	}
	f.email = fs.String("email", "", "email address")
	f.phone = fs.String("phone", "", "phone number")
	f.address = fs.String("address", "", "postal address")
	f.taxID = fs.String("tax-id", "", "tax registration number")
	f.terms = fs.Int("terms", 30, "payment terms in days, 0 to 365")
	f.payable = fs.String("payable", "", "code of the payable account (default 2110)")
	f.currency = fs.String("currency", "", "ISO 4217 code")
	return f
}

func (f supplierFlags) body() map[string]any {
	body := map[string]any{}
	keys := map[string]string{"name": "name", "email": "email", "phone": "phone", "address": "address", "tax-id": "taxId", "payable": "payableAccount"}
	f.fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "terms":
			body["paymentTermsDays"] = *f.terms
		case "currency":
			body["currency"] = strings.ToUpper(*f.currency)
		default:
			if k, ok := keys[fl.Name]; ok {
				body[k] = fl.Value.String()
			}
		}
	})
	return body
}

func suppliersAdd(e *env, args []string) error {
	f := e.supplierFlags("suppliers add", false)
	pos, err := e.parse(f.fs, args, 2, 2)
	if err != nil {
		return err
	}
	body := f.body()
	body["code"], body["name"] = pos[0], pos[1]
	c, err := e.api()
	if err != nil {
		return err
	}
	raw, err := c.Do("POST", "/api/suppliers", nil, body)
	if err != nil {
		return err
	}
	return e.showSupplier(raw)
}

func (e *env) supplierID(code string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/suppliers", url.Values{"q": {code}, "limit": {"200"}}, nil)
	if err != nil {
		return "", err
	}
	for _, m := range listOf(raw, "suppliers") {
		if str(m, "code") == code || str(m, "id") == code {
			return str(m, "id"), nil
		}
	}
	return "", plain("no supplier with the code %s", code)
}

func (e *env) patchSupplier(code string, body map[string]any) error {
	id, err := e.supplierID(code)
	if err != nil {
		return err
	}
	raw, err := e.client.Do("PATCH", "/api/suppliers/"+url.PathEscape(id), nil, body)
	if err != nil {
		return err
	}
	return e.showSupplier(raw)
}

func suppliersShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("suppliers show"), args, 1, 1)
	if err != nil {
		return err
	}
	id, err := e.supplierID(pos[0])
	if err != nil {
		return err
	}
	raw, err := e.client.Do("GET", "/api/suppliers/"+url.PathEscape(id), nil, nil)
	if err != nil {
		return err
	}
	return e.showSupplier(raw)
}

func suppliersUpdate(e *env, args []string) error {
	f := e.supplierFlags("suppliers update", true)
	activate := f.fs.Bool("activate", false, "mark an inactive supplier active again")
	pos, err := e.parse(f.fs, args, 1, 1)
	if err != nil {
		return err
	}
	body := f.body()
	if *activate {
		body["active"] = true
	}
	if len(body) == 0 {
		return badUsage("give at least one field to change")
	}
	return e.patchSupplier(pos[0], body)
}

func suppliersDeactivate(e *env, args []string) error {
	pos, err := e.parse(e.flags("suppliers deactivate"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.patchSupplier(pos[0], map[string]any{"active": false})
}
