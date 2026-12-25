# Agents and MCP

Agents use FormLedger as a client of the running server with an app token, so one process stays the only writer and the token's role and scope decide what an agent may do. There are four ways in: the MCP server on stdio (`formledger run mcp`; `mcp`, `--mcp` and `cli mcp` start the same one, and `formledger run mcp --check` prints its name, version and tool count as one JSON line), the command line, the engine's agent routes with the live stream, and the window's command registry. The agent dock runs agent programs beside the books, and the Assistant answers with an AI provider. The user's view is [[Manual-Agents-and-Assistant]]; the full reference is `docs/ledger/agents.md`.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/cli/mcp.go` | The MCP server on stdio: `ledger_overview`, `ledger_routes`, `ledger_get`, `ledger_call`, `ledger_cli`, `ledger_export`, `ledger_print`, `app_commands`, `app_command`, `app_run`, `job_status` |
| `internal/cli/` | `formledger cli`: one file per area (accounts, journal, sales, invoices, payments, stock, report, statements and more) |
| `internal/agent/` | `/api/agent/*`: overview, routes with approval classes, calls, the window's command catalogue, jobs, consent; `GET /api/live` |
| `internal/dock/` | The dock's server side: terminals (ConPTY on Windows), the programs and their install lines (`programs.go`), launching with a tab token (`launch.go`), OpenCode's `opencode.json` (`opencode.go`), Grok Build's `.mcp.json` (`grok.go`) |
| `internal/providers/` | The family's language model provider setting for the Assistant |
| `internal/auth/tabtokens.go` | A write-scoped app token per dock tab |
| `web/src/dock/`, `web/src/dock-adapter.ts`, `web/src/ui/dock-tabs.ts` | The family's shared dock and FormLedger's own tabs (Assistant, Ollama, Termux agents) |
| `web/src/engine/commands.ts` | The window's commands, which `app_commands` and `app_run` reach |
| `.claude/skills/formledger-harness/` | The skill for agents changing this repository |

## Transports

Only stdio MCP: there is no HTTP MCP endpoint and no `.mcp.json` in the repository, because the server needs the user's own app token. The MCP process is itself a client of the HTTP server (`FORMLEDGER_URL`, default `http://127.0.0.1:8340`).

## Connecting agent programs

| Program | How |
| --- | --- |
| Claude Code | In the dock: starts with the `formledger` server in its `--mcp-config` and a note. Outside: `claude mcp add formledger -e FORMLEDGER_TOKEN=fl_... -- /path/to/formledger cli mcp` |
| Grok Build | In the dock: starts in `agent-tabs/grok/` under the data folder, whose `.mcp.json` (user-only) holds the server with the tab's token; removed when the tab closes |
| OpenCode | In the dock: starts in `agent-tabs/opencode/` with an `opencode.json` holding the server; removed when the tab closes |
| Codex, Cursor, Antigravity | In the dock: `FORMLEDGER_TOKEN`, `FORMLEDGER_URL` and `FORMLEDGER_AGENT` are in the tab's environment, so `formledger cli` works at once. For MCP, add a stdio server with command `formledger` and arguments `cli mcp` and the token in `FORMLEDGER_TOKEN`, in that program's own MCP settings |
| Ollama | In the dock: `ollama run` with the first model the local server lists |

On Android there are no terminals: the dock has the Assistant, Ollama by its address, and Claude Code, Codex, OpenCode and Grok Build inside Termux through the shared `Termux.kt`.

## Approval

Posting, cancelling, allocating, amending, confirming, deleting, period locks, invitations, the app lock, signing out, and closing or reloading the window wait for the owner in the window's Consent dialog (Deny, Allow once, Always allow until restart), whichever path they come by. With no window open they are refused (`consent_needs_window`). A read-only token stays read-only on every path.

The engine enforces it, not only the bridge: `gate` in `internal/agent/module.go` answers 403 `consent_required` when an agent's token (`api_tokens.agent`: dock tabs, tokens made for an agent, any write token once it has been used over `/api/agent/*`) calls such a route directly. `formledger cli` then goes through the bridge by itself. A write token no agent has used posts at once, for the owner's own scripts.

## The contract

1. Every new user action is a window command with typed parameters and the right approval class; agents then reach it through `app_run` without new MCP code.
2. A new engine route that changes money, people or deletes must be in the approval list the agent module enforces (`routeClass` in `internal/agent/call.go`, which reads the decoded path).
3. Never expose sign-in, set-up, unlock, invitations, the claim, app tokens or terminals to agents.
4. Binary output is written to files (`ledger_export`, `ledger_print`), never sent through MCP.
5. Long calls answer a job id within their wait (default 15 s, at most 60) and are polled with `job_status`; `ledger_cli` waits 50 s, `formledger cli` in a terminal up to two and a half minutes.

## Gotchas

- The dock's tab token is write-scoped; approval still applies to it.
- On Windows the terminals need ConPTY (Windows 10 version 1809 or newer).
- No live provider call was run for the Assistant in the build environment.

## Related

[[Architecture]] · [[Web-Client]] · [[Security-and-Encryption]] · [[Manual-Agents-and-Assistant]]
