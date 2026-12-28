# Architecture

FormLedger is one Go server that owns the books, and several clients of it. The server is the only writer to an SQLite database in the data folder; every client (the window, the command line, agents over MCP, the Assistant) goes through its HTTP routes with a session or an app token, and the same permission table (`internal/policy/policy.go`) guards every route. The window is a vanilla TypeScript client embedded in the server binary. The desktop shell and the Android shell each start their own copy of the server on a loopback address and show the window.

## Top-level folders

| Path | What lives there |
| --- | --- |
| `cmd/formledger/` | The binary's entry point: `serve` (default), `cli`, `report`, `keygen`, `encrypt`, `formtxt-template`, `version` |
| `internal/` | The Go server: one package per area, each a module mounted on one router; see [[Server-and-Modules]] |
| `internal/store/migrations/` | The numbered SQL migrations (`0001_instance.sql` to `0020_agent_tokens.sql`), embedded and run at start |
| `embed.go` | Embeds `web/dist` into the binary |
| `web/` | The TypeScript and Vite window; see [[Web-Client]] |
| `src-tauri/` | The Tauri 2 desktop shell, which runs the server as the sidecar `binaries/formledger-server`; see [[Desktop-Shell]] |
| `android/` | The Kotlin Android shell; see [[Android]] |
| `setup/build_android` | Builds the APK |
| `docs/` | The specification (`docs/BEHAVIOURS.md`) and the notes per area |
| `demos/`, `templates/` | Three demo companies and 48 document templates |
| `.claude/skills/formledger-harness/` | The repository's working skill for agents changing the code |
| `formledger`, `formledger.bat`, `build_app`, `build_app.bat`, `formledger_oc_install`, `Makefile` | The launcher, the build script, the first install and `make` targets |

## How a request flows

1. A client calls a route, for example `POST /api/sales/invoices/{id}/post`, with a window session cookie or `Authorization: Bearer fl_...`.
2. `internal/httpx` adds the request id, recovery, logging and security headers.
3. The route is mounted with `auth.Require(policy.SalesPost, ...)`: `internal/auth` finds the user or token and its role, and `policy.Can` decides; then the area's module validates the request.
4. Posting goes through `internal/posting`: one transaction checks the period, the accounts and the balance, takes the next number from the series, writes the journal entry and its lines, marks the document posted and writes the audit row. Any refusal rolls back everything and answers the house error shape with a code.
5. The write publishes a `change` event on `GET /api/live`, so open windows refresh in place.

## Clients

| Client | Path | How it reaches the server |
| --- | --- | --- |
| Window | `web/src/` | Same-origin session; the command registry in `web/src/engine/commands.ts` drives menus, palette, keys and agents |
| Command line | `internal/cli/` | `formledger cli`, an app token in `FORMLEDGER_TOKEN`, the server at `FORMLEDGER_URL` |
| MCP | `internal/cli/mcp.go` | `formledger cli mcp` on stdio, a client of the server with an app token |
| Agent bridge | `internal/agent/` | `/api/agent/*` routes and the live stream, approvals through the window |
| Dock | `internal/dock/`, `web/src/dock/` | Terminals and agent programs on this computer, each with its own token |

## Ports and data

| Port or path | What |
| --- | --- |
| 127.0.0.1:8340 | The server (`FORMLEDGER_ADDR`) |
| 127.0.0.1:5340, 5341 | The window's Vite dev and preview servers |
| `FORMLEDGER_DATA` (default `./data`) | `formledger.db`, its WAL, `encryption.json`, the lock file |

## Gotchas

- `internal/app/update.go` holds a daily release check (`CheckUpdates`), but nothing starts it in this version, so the server makes no outbound request of its own (apart from ACME when `FORMLEDGER_ACME_DOMAINS` is set).
- The CLI never opens the database; `report snapshot`, `keygen` and `encrypt` do, and refuse while a server holds the data folder.

## Related

[[Home]] · [[Server-and-Modules]] · [[Ledger-and-Posting]] · [[Agents-and-MCP]]
