package cli

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func accountVerbs() []verb {
	return []verb{
		{"list", "[--tree]", "list the accounts, or as a tree with --tree", accountsList},
		{"add", "CODE NAME TYPE [--parent CODE] [--group] [--currency XXX]", "add an account; TYPE is asset, liability, equity, income or expense", accountsAdd},
		{"starter", "[--currency XXX]", "load the starter chart into a company with no accounts; the currency defaults to USD", accountsStarter},
		{"rename", "CODE NAME", "give an account a new name", accountsRename},
		{"deactivate", "CODE", "mark an account inactive so nothing new posts to it", accountsDeactivate},
	}
}

func accountsList(e *env, args []string) error {
	fs := e.flags("accounts list")
	tree := fs.Bool("tree", false, "nest accounts under their parents")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	c, err := e.api()
	if err != nil {
		return err
	}
	q := url.Values{}
	if *tree {
		q.Set("tree", "1")
	}
	raw, err := c.Do("GET", "/api/accounts", q, nil)
	if err != nil {
		return err
	}
	return e.show(raw, func() error {
		var rows [][]string
		var walk func(list []map[string]any, depth int)
		walk = func(list []map[string]any, depth int) {
			for _, a := range list {
				rows = append(rows, []string{strings.Repeat("  ", depth) + str(a, "code"), str(a, "name"), str(a, "type"), str(a, "isGroup"), str(a, "currency"), str(a, "active")})
				if kids, ok := a["children"].([]any); ok {
					var sub []map[string]any
					for _, k := range kids {
						if m, ok := k.(map[string]any); ok {
							sub = append(sub, m)
						}
					}
					walk(sub, depth+1)
				}
			}
		}
		walk(listOf(raw, "accounts", "items", "tree"), 0)
		return printTable(e.out, []string{"CODE", "NAME", "TYPE", "GROUP", "CURRENCY", "ACTIVE"}, rows)
	})
}

func accountsAdd(e *env, args []string) error {
	fs := e.flags("accounts add")
	parent := fs.String("parent", "", "code of the parent group account")
	isGroup := fs.Bool("group", false, "make a group account that holds other accounts")
	currency := fs.String("currency", "", "ISO 4217 code (default: the server's)")
	pos, err := e.parse(fs, args, 3, 3)
	if err != nil {
		return err
	}
	body := map[string]any{"code": pos[0], "name": pos[1], "type": strings.ToLower(pos[2]), "isGroup": *isGroup}
	if *parent != "" {
		body["parent"] = *parent
	}
	if *currency != "" {
		body["currency"] = strings.ToUpper(*currency)
	}
	return e.call("POST", "/api/accounts", nil, body, nil)
}

func accountsStarter(e *env, args []string) error {
	fs := e.flags("accounts starter")
	currency := fs.String("currency", money.DefaultCurrency, "ISO 4217 code of every account in the chart")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	return e.call("POST", "/api/accounts/starter", nil, map[string]any{"currency": *currency}, nil)
}

func accountsRename(e *env, args []string) error {
	pos, err := e.parse(e.flags("accounts rename"), args, 2, 2)
	if err != nil {
		return err
	}
	id, err := e.accountID(pos[0])
	if err != nil {
		return err
	}
	return e.call("PATCH", "/api/accounts/"+url.PathEscape(id), nil, map[string]any{"name": pos[1]}, nil)
}

func accountsDeactivate(e *env, args []string) error {
	pos, err := e.parse(e.flags("accounts deactivate"), args, 1, 1)
	if err != nil {
		return err
	}
	id, err := e.accountID(pos[0])
	if err != nil {
		return err
	}
	return e.call("PATCH", "/api/accounts/"+url.PathEscape(id), nil, map[string]any{"active": false}, nil)
}

func (e *env) accountID(code string) (string, error) {
	c, err := e.api()
	if err != nil {
		return "", err
	}
	raw, err := c.Do("GET", "/api/accounts", nil, nil)
	if err != nil {
		return "", err
	}
	for _, a := range listOf(raw, "accounts", "items") {
		if str(a, "code") == code || str(a, "id") == code {
			return str(a, "id"), nil
		}
	}
	return "", plain("no account with the code %s", code)
}

func (e *env) call(method, path string, q url.Values, body any, table func(json.RawMessage) error) error {
	c, err := e.api()
	if err != nil {
		return err
	}
	raw, err := c.Do(method, path, q, body)
	if err != nil {
		return err
	}
	if table == nil {
		return e.show(raw, nil)
	}
	return e.show(raw, func() error { return table(raw) })
}
