package cli

import (
	"encoding/json"
	"fmt"
	"strings"
)

func whoamiVerb() verb {
	return verb{"whoami", "", "show the user, role and allowed actions of the app token", func(e *env, args []string) error {
		if _, err := e.parse(e.flags("whoami"), args, 0, 0); err != nil {
			return err
		}
		return e.call("GET", "/api/me", nil, nil, func(raw json.RawMessage) error {
			var m map[string]any
			if err := decode(raw, &m); err != nil {
				return err
			}
			u, _ := m["user"].(map[string]any)
			var can []string
			if xs, ok := m["can"].([]any); ok {
				for _, x := range xs {
					can = append(can, fmt.Sprint(x))
				}
			}
			return printTable(e.out, []string{"EMAIL", "NAME", "ROLE", "READ-ONLY", "CAN"},
				[][]string{{str(u, "email"), str(u, "name"), str(u, "role"), str(u, "readOnly"), strings.Join(can, ",")}})
		})
	}}
}

const tokenHelp = `An app token cannot be made from the command line: POST /api/me/tokens needs a
signed-in browser session, and an app token may not make another one.

Make the first token in one of two ways:
  1. In the web app, open Account, add an app token, choose read and write
     (or read only), and copy the fl_... value it shows once.
  2. With curl and a session cookie:
       curl -c jar -H 'Content-Type: application/json' \
         -d '{"email":"you@example.com","password":"..."}' $FORMLEDGER_URL/api/auth/login
       curl -b jar -H 'Content-Type: application/json' \
         -d '{"name":"cli","scope":"write"}' $FORMLEDGER_URL/api/me/tokens
     Use "scope":"read" for a read-only token.

Then: export FORMLEDGER_TOKEN=fl_...   (or save it to a file and pass --token-file)
See docs/ledger/cli.md.
`

func tokenVerb() verb {
	return verb{"token", "new NAME [--read-only]", "explain how to make an app token (needs a browser session)", func(e *env, args []string) error {
		fmt.Fprint(e.errw, tokenHelp)
		return plain("no token was made")
	}}
}
