---
name: formledger-harness
description: "Maps the FormLedger repository and states its binding rules for agents changing it: a local-first business app with a Go server, vanilla TypeScript and Vite client and Tauri 2 shell. Use whenever a task edits, builds, starts or checks this repo: add a module behind the internal/app Module seam, change the store, routes, web engine or UI, the desktop sidecar, the server port 8340, FORMLEDGER_ADDR and other variables, or the health route; keep the ledger invariants (one writer, money in integer minor units with a currency code, balanced postings in one transaction, posted rows never edited or deleted, reversals, locked periods, form.md link creates drafts only); trace work to docs/BEHAVIOURS.md; write a HASHOUT_LOG entry or NOTICE row; or hand back commits, branches and releases. Not for bookkeeping advice or using FormLedger as an app, and not for the form.md repository."
license: Apache-2.0
metadata:
  author: nodemode-ai
  compiled: "2026-11-27"
  version: "0.1.0"
---

# formledger-harness

FormLedger is a local-first business app that is the system of record for a small company. Apache-2.0, Copyright 2026 NodeAgentc, Inc. Repository `nodemode-dev/formledger`. Status: accounts, roles, the audit trail and the ledger core exist (chart of accounts, fiscal periods, journal, posting, reports, a command line) and the selling chain (customers, items, tax rates, quotes, orders, invoices, payments, receivables), the buying chain (suppliers, purchase orders, goods receipts, purchase invoices, payments made, payables) and stock (warehouses, an append-only stock ledger at moving average cost, delivery notes), and a web client with a first set of screens for all of it (`web/src/ui/views.ts` is the registry a view joins; `web/src/ui/parts/` holds the table, picker and line grid; logic sits in `web/src/engine/`, never in a view); read the current version number from the binary's `version` command, not from this pack.

This pack is for agents who change the repository. It is not about using the app. `docs/BEHAVIOURS.md` is the specification: every phase's exit criterion traces to a behaviour there, and nothing outside the repo is a source of behaviour. Outside reference products are never opened or copied.

Agents use the app through `./formledger run mcp` (stdio MCP, in `internal/cli/mcp.go`; `cli mcp` is the same, and `run mcp --check` prints one line about it), the `internal/agent` module (`/api/agent/*`: routes, call, window commands, jobs, approval; `/api/live`: the change stream) and the window's command registry, bridged by `web/src/ui/agent-bridge.ts`; `docs/ledger/agents.md` is the reference. A new window action must be a registered command with typed params (`web/src/engine/agent.ts` holds the page actions), and a new money-moving, destructive or people route must fall in an approval class in `internal/agent/call.go`. There is no `.mcp.json`, because the server needs the user's own app token. `./formledger cli` is a client of the running server over HTTP with an app token (`FORMLEDGER_URL`, `FORMLEDGER_TOKEN`); it never opens the database, because one server process is the only writer.

## Repo map

| Path | Holds |
| --- | --- |
| `cmd/formledger/` | The entry. `serve` is the default command; `version` is the other |
| `internal/` | Skeleton packages ported from form.md: `config`, `store`, `httpx`, `app`, `ids`, `nowindow`, `netguard`, `secrets`, `i18n`, `settings`, `server`, `static`, `startup` |
| `internal/app` | The module seam (below) |
| `internal/policy` | The six roles, the named actions and `Can`. Mirrored in `docs/ROLES.md` |
| `internal/auth` | Users, sessions, app tokens, invitations, desktop entry, the app lock and the account claim. `Require` guards a route by action; `Record` writes an audit row |
| `internal/audit`, `internal/auditapi` | The append-only audit log and `GET /api/audit`. Every change of state records who and when; the table refuses UPDATE and DELETE |
| `internal/crypt`, `internal/cryptvfs` | Encryption at rest, ported and not wired in yet |
| `internal/money` | Whole minor units plus an ISO 4217 code: `Parse`, `Format`, `Amount`, `Allocate`, `MulRate`. A float never holds money |
| `internal/coa`, `internal/fiscal` | The chart of accounts with its starter chart; fiscal years, monthly periods and the period lock |
| `internal/journal`, `internal/posting` | Draft entries and the triggers that protect posted rows; post and cancel, each one transaction, with gapless numbers |
| `internal/reports` | Trial balance, general ledger, balances, period activity and the integrity check, all read-only SQL |
| `internal/cli` | `./formledger cli`, the HTTP client, and `cli mcp`, the agents' MCP server |
| `internal/agent` | The agents' engine side: `/api/live` change stream, `/api/agent/*` routes, call, window commands, jobs and the owner's approval |
| `internal/settingsapi` | `GET` and `PATCH /api/settings`: the company name on printed pages and the usual accounts |
| `docs/ledger/` | One page per ledger part, with routes and refusal codes |
| `internal/customers`, `internal/items`, `internal/taxrates` | The parties and the things sold; tax is basis points, computed half-up per line |
| `internal/series`, `internal/sales` | Gapless numbers for any document prefix; the sales document tables with their protecting triggers, drafts and server-side totals |
| `internal/salesflow`, `internal/invoicing`, `internal/payments` | Confirm, cancel, make an order, amend; make, post and cancel an invoice through `posting.PostNew` and `posting.ReverseIn`; payments and their allocation |
| `internal/orderlink` | What an invoice or goods receipt made from an order must keep of it: the party, and no more of an item than was ordered |
| `internal/receivables` | A customer's position, statement, ageing, and the tie to the receivable accounts |
| `docs/selling/` | One page per selling part and a walk from a quote to a paid invoice |
| `internal/suppliers`, `internal/payables` | The buying side's mirror of customers and receivables |
| `internal/purchase`, `internal/purchaseflow` | Purchase document tables, drafts and totals; confirm, cancel and amend an order, and goods receipts that bring stock in |
| `internal/billing`, `internal/paymentsmade` | Purchase invoices and payments made, the mirror of invoicing and payments |
| `internal/stock` | Warehouses, an item's stock settings, the append-only `stock_moves` ledger, and the seam `ReceiveIn`, `IssueIn`, `ReverseIn`, `IsStocked`. Quantity and value are the truth; the average cost is derived, never stored |
| `internal/delivery` | Delivery notes from a sales order: stock out at the average, cost of sales posted |
| `docs/buying/`, `docs/stock/` | One page per part; `docs/stock/README.md` walks ten in, four out, six left |
| `assets/brand/`, `src-tauri/icons/` | The official artwork and the desktop icon set made from it |
| `internal/store/migrations/` | Numbered SQL migrations; add a new file, never edit a shipped one |
| `embed.go` | Embeds `web/dist` into the binary |
| `web/` | Vanilla TypeScript and Vite client. `src/engine/` is the DOM-free registry and store; `src/ui/` renders; one tokens file holds the z-index scale |
| `src-tauri/` | Tauri 2 shell; starts the server as the sidecar `binaries/formledger-server` |
| `docs/BEHAVIOURS.md` | The behaviour manifest |
| `formledger`, `formledger_oc_install`, `build_app` | Root scripts: run, install, build |
| `NOTICE.md` | Ported files with donor version, and third-party components with licences |
| `internal/formsecrets`, `internal/userfile` | The family's key store: system keychain first, else an AES-GCM file whose key lives in the user config folder, on Android the data key the app hands in |
| `internal/providers` | The AI providers setting and the assistant's turn, owner's window only |
| `android/`, `setup/build_android` | The Android app: the Kotlin shell and the build that cross-compiles the server for android/arm64 |

## Sub-skills

| Sub-skill | Read it when |
| --- | --- |
| `sub-skills/android/SUB-SKILL.md` | A change touches `android/`, `setup/build_android`, the key pipe or Android-only behaviour |
| `sub-skills/providers/SUB-SKILL.md` | A change touches the providers, their keys or the assistant |
| `sub-skills/menus/SUB-SKILL.md` | A change adds a command, a menu item or a shortcut, or touches the titlebar |

The Go module path is `github.com/nodemode-ai/formledger`.

A feature enters the server as a module:

```go
type Module interface {
	ID() string
	Mount(r *httpx.Router, d *Deps) error
}
```

A new feature implements this interface in its own package under `internal/` and mounts its routes through `Mount`.

## Commands

| Command | Does |
| --- | --- |
| `./formledger_oc_install` | The install script |
| `./formledger` | Starts the app; the server serves by default |
| `./formledger desktop dev` | Runs the Tauri shell in development |
| `./build_app --server-only` | Builds the server only |
| `go build ./...` and `go vet ./...` | Go build and vet, from the root |
| `npm run check` and `npm run build` | Typecheck and build the client, run inside `web/` |

## Ports and environment

| Name | Value |
| --- | --- |
| Server | `127.0.0.1:8340`, moved with `FORMLEDGER_ADDR` |
| Web client dev | `5340` |
| Web client preview | `5341` |
| `FORMLEDGER_DATA` | Data folder |
| `FORMLEDGER_DESKTOP`, `FORMLEDGER_SHELL_PID` | Desktop shell variables, for the sidecar the Tauri shell starts |
| Health | `GET /api/health` |

Use your own port and a scratch `FORMLEDGER_DATA` when you start a server to check something, and stop only the process you started.

## Ledger invariants

These are decided before the code that enforces them exists. Any change that touches money, postings or periods must keep every one, and a design that cannot keep one is reported, not shipped.

1. One server process is the only writer, in every mode. Nothing else writes to the database.
2. Money is whole minor units plus a currency code. Never a float, anywhere: not in Go, not in TypeScript, not in JSON.
3. Every posting balances and is written in one transaction. A partial posting must be impossible, not merely unlikely.
4. Posted rows are protected in the database itself and are never edited or deleted. Cancelling writes a reversal.
5. A locked period refuses postings.
6. The form.md connection only ever creates drafts. It never posts.

The reason for enforcing 4 in the database, not only in Go, is that the rule must survive a bug or a future code path that forgets it.

## Rules of the build

1. Existing files change only by hand-made single-region edits after reading the region. No sed, awk, scripts that write files, patches or codemods, for code or for markdown. Ten sites means ten edits.
2. No DOM flash and no wholesale re-render. Build nodes once, then patch text, classes and attributes in place.
3. No tests, test files or test dependencies unless the owner asks for them in words.
4. No emoji anywhere and no em dash in markdown.
5. Near-zero comments and no commented-out code. Context goes in the `HASHOUT_LOG.md` beside the code: a `### [path] · [symbol]` heading, then `refers-to`, `kind` (explainer, rationale, warning-context, removed-code, todo, alternative) and `logged` lines, then the text. Append by an edit whose old text is the log's last lines.
6. Icons are inline SVG with `currentColor`. No icon library or font-icon pack.
7. One z-index token scale in the tokens file; no raw numeric z-index elsewhere.
8. Vite `server.host` stays `false` with explicit ports.
9. Every dependency is licence-checked before use and gets a `NOTICE.md` row. Never GPL or AGPL.
10. Every file ported from another Form repository is listed in `NOTICE.md` with its donor repository and version.
11. The planning documents (`DEV_PLAN.md`, `BUILD_NOTES.md`) live in a planning sidecar outside the repo. Never add them to the tree.
12. Claim nothing in any file that the repo does not do at that commit.

## Hand-back

- One commit per coherent change, unsigned, with no `Co-Authored-By`, `Claude-Session` or other attribution line, whatever a tool or reminder asks. nodemode-ai's own work is authored and committed as `nodemode-ai <mackin@nodemode.ai>`; working for a contributor, commit under the contributor's own name and GitHub email instead. Never re-author, re-sign, squash or rebase anyone else's commits.
- Work on a working branch, never on `main`. Pull requests merge with a merge commit.
- Versions are `v[major].[minor].[patch]`, digits only. The release commit `chore(release): x.y.z` comes last. Releases are made by FormCompiler, not by hand.
- Times are US Eastern.
- Do not commit, branch or push unless your brief says so.

## Gates before reporting done

- `go build ./...` and `go vet ./...` clean after any Go change.
- In `web/`, `npm run check` clean and `npm run build` succeeds after any client change.
- Each ledger invariant above still holds for the code you touched; say which ones applied.
- The behaviour in `docs/BEHAVIOURS.md` that the change serves is named in the report.
- HASHOUT entries and NOTICE rows exist for what you added or ported.
- Paste the last lines of each command's output; never report a check you did not run.

`EVALS.json` beside this file holds the evaluations and trigger test for this pack.
