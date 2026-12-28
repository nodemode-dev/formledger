# Server and modules

The Go server under `cmd/formledger/` and `internal/` is the system of record. It is built around one seam: every feature is a module with `ID()` and `Mount(r *httpx.Router, d *Deps)`, and `internal/server/server.go` lists the modules that one process mounts on one router. The store opens SQLite with one writer and a pool of readers, runs the embedded migrations, and is never opened by any other process while the server holds the data folder.

## Layout

| Path | What lives there |
| --- | --- |
| `cmd/formledger/main.go` | Subcommands: `serve` (default), `cli`, `report`, `keygen`, `encrypt`, `formtxt-template`, `version` |
| `internal/app/app.go` | `Deps`, the `Module` interface, `Run` (listen, serve, graceful shutdown) |
| `internal/server/server.go` | Builds `Deps` and the module list, then calls `app.Run` |
| `internal/config/config.go` | The `FORMLEDGER_` environment variables and their defaults |
| `internal/httpx/` | Router, middleware (request id, recover, access log, security headers), JSON helpers, cursors, a token-bucket limiter |
| `internal/store/` | SQLite open (`formledger.db`), migrations, transactions, encryption wiring |
| `internal/auth/` | Users, sessions, passwords, invitations, app tokens, dock tab tokens, the desktop claim, the key notice |
| `internal/policy/policy.go` | The one table of roles and actions; `Can` |
| `internal/audit/`, `internal/auditapi/` | The append-only audit trail and its read route |
| `internal/money/` | Amounts as whole minor units, currencies, parsing, formatting, allocation |
| `internal/series/` | Document number series per fiscal year |
| `internal/settings/`, `internal/settingsapi/` | The settings table; the route for the company name and the usual accounts (`/api/settings`) |
| `internal/coa/`, `internal/fiscal/`, `internal/journal/`, `internal/posting/`, `internal/reports/` | The ledger core; see [[Ledger-and-Posting]] |
| `internal/customers/`, `internal/items/`, `internal/taxrates/`, `internal/sales/`, `internal/salesflow/`, `internal/invoicing/`, `internal/payments/`, `internal/receivables/` | Selling; see [[Documents-and-Flows]] |
| `internal/suppliers/`, `internal/purchase/`, `internal/purchaseflow/`, `internal/billing/`, `internal/paymentsmade/`, `internal/payables/` | Buying |
| `internal/stock/`, `internal/delivery/` | Warehouses, the stock ledger, delivery notes |
| `internal/export/`, `internal/printout/`, `internal/snapshot/` | CSV, PDF and the SQLite snapshot |
| `internal/templates/` | Document templates (`/api/templates`) |
| `internal/agent/`, `internal/dock/`, `internal/providers/`, `internal/cli/` | Agents, the dock, AI providers, the command line and MCP; see [[Agents-and-MCP]] |
| `internal/crypt/`, `internal/cryptvfs/`, `internal/formsecrets/`, `internal/secrets/`, `internal/userfile/` | Keys and encryption; see [[Security-and-Encryption]] |
| `internal/static/` | Serves the embedded window |
| `internal/HASHOUT_LOG.md`, `cmd/HASHOUT_LOG.md` | Why the code is the way it is |

## How it works

1. `serve` loads the config, opens the store (encrypted when a key is given), runs migrations and builds the modules in `internal/server/server.go`.
2. Each module mounts its routes, each wrapped by `auth.Require(policy.X, ...)` or `auth.Session(...)`.
3. Writes run in one transaction through the store's writer; reads use the reader pool.
4. Every successful write is published on the live stream for open windows.

## The contract

1. A new feature is a new module in `internal/server/server.go`, never a handler added elsewhere.
2. Every route names its policy action; a new action is a new row in `internal/policy/policy.go` and in `docs/ROLES.md`.
3. Money is `internal/money` minor units with a currency code. Never a float.
4. A new table is a new numbered migration in `internal/store/migrations/`; never edit a migration that has shipped.
5. One process is the only writer. Anything that opens the database itself (`report snapshot`, `keygen`, `encrypt`) must take the data folder's lock and refuse while a server holds it.
6. Errors use the house shape with a stable code (`not_draft`, `has_allocations` and so on); the window shows the server's own sentence.

## Gotchas

- The window is embedded at build time from `web/dist`: build the web client before `go build`, as `./build_app --server-only` and CI do.
- No comments in Go code; context goes in the HASHOUT logs.
- There are no tests by the owner's decision; CI runs `go build`, `go vet` and a health smoke check.

## Related

[[Architecture]] · [[Ledger-and-Posting]] · [[Security-and-Encryption]]
