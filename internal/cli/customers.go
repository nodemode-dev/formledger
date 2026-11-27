package cli

import (
	"encoding/json"
	"flag"
	"net/url"
	"strconv"
	"strings"
)

func customerVerbs() []verb {
	return []verb{
		{"list", "[--q TEXT] [--active yes|no] [--limit N] [--cursor C]", "list customers, searching code and name with --q", customersList},
		{"add", "CODE NAME [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--receivable CODE] [--currency C]", "add a customer", customersAdd},
		{"show", "CODE", "show one customer", customersShow},
		{"update", "CODE [--name N] [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--receivable CODE] [--currency C] [--activate]", "change a customer", customersUpdate},
		{"deactivate", "CODE", "mark a customer inactive; customers are never deleted", customersDeactivate},
	}
}

var customerHead = []string{"CODE", "NAME", "EMAIL", "CURRENCY", "RECEIVABLE", "TERMS", "ACTIVE"}

func customerRow(c map[string]any) []string {
	return []string{str(c, "code"), str(c, "name"), str(c, "email"), str(c, "currency"), str(c, "receivableAccount"), str(c, "paymentTermsDays"), str(c, "active")}
}

func (e *env) showCustomer(raw json.RawMessage) error {
	return e.show(raw, func() error {
		var c map[string]any
		if err := decode(raw, &c); err != nil {
			return err
		}
		return printTable(e.out, customerHead, [][]string{customerRow(c)})
	})
}

func customersList(e *env, args []string) error {
	fs := e.flags("customers list")
	q := fs.String("q", "", "text to find in the code or name")
	active := fs.String("active", "", "yes for active customers only, no for inactive only")
	limit := fs.Int("limit", 0, "at most this many customers (1 to 200)")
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
	return e.call("GET", "/api/customers", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, c := range listOf(raw, "customers") {
			rows = append(rows, customerRow(c))
		}
		return printTable(e.out, customerHead, rows)
	})
}

type customerFlags struct {
	fs                                                       *flag.FlagSet
	name, email, phone, address, taxID, receivable, currency *string
	terms                                                    *int
}

func (e *env) customerFlags(name string, withName bool) customerFlags {
	fs := e.flags(name)
	f := customerFlags{fs: fs}
	if withName {
		f.name = fs.String("name", "", "the customer's name")
	}
	f.email = fs.String("email", "", "email address")
	f.phone = fs.String("phone", "", "phone number")
	f.address = fs.String("address", "", "postal address")
	f.taxID = fs.String("tax-id", "", "tax registration number")
	f.terms = fs.Int("terms", 30, "payment terms in days, 0 to 365")
	f.receivable = fs.String("receivable", "", "code of the receivable account")
	f.currency = fs.String("currency", "", "ISO 4217 code")
	return f
}

func (f customerFlags) body() map[string]any {
	body := map[string]any{}
	keys := map[string]string{"name": "name", "email": "email", "phone": "phone", "address": "address", "tax-id": "taxId", "receivable": "receivableAccount"}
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

func customersAdd(e *env, args []string) error {
	f := e.customerFlags("customers add", false)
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
	raw, err := c.Do("POST", "/api/customers", nil, body)
	if err != nil {
		return err
	}
	return e.showCustomer(raw)
}

func (e *env) customerID(code string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/customers", url.Values{"q": {code}, "limit": {"200"}}, nil)
	if err != nil {
		return "", err
	}
	for _, m := range listOf(raw, "customers") {
		if str(m, "code") == code || str(m, "id") == code {
			return str(m, "id"), nil
		}
	}
	return "", plain("no customer with the code %s", code)
}

func (e *env) patchCustomer(code string, body map[string]any) error {
	id, err := e.customerID(code)
	if err != nil {
		return err
	}
	raw, err := e.client.Do("PATCH", "/api/customers/"+url.PathEscape(id), nil, body)
	if err != nil {
		return err
	}
	return e.showCustomer(raw)
}

func customersShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("customers show"), args, 1, 1)
	if err != nil {
		return err
	}
	id, err := e.customerID(pos[0])
	if err != nil {
		return err
	}
	raw, err := e.client.Do("GET", "/api/customers/"+url.PathEscape(id), nil, nil)
	if err != nil {
		return err
	}
	return e.showCustomer(raw)
}

func customersUpdate(e *env, args []string) error {
	f := e.customerFlags("customers update", true)
	activate := f.fs.Bool("activate", false, "mark an inactive customer active again")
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
	return e.patchCustomer(pos[0], body)
}

func customersDeactivate(e *env, args []string) error {
	pos, err := e.parse(e.flags("customers deactivate"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.patchCustomer(pos[0], map[string]any{"active": false})
}
