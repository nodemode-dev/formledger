# Agents: MCP, the window bridge and the live stream

Claude Code, Codex, Cursor and other agents can do in FormLedger what a person can do at the window. They work as a client of the running server with an app token, so one server process stays the only writer and the token's role and scope decide what they may do. Money-moving, destructive and people actions wait for the owner's yes in the open window.

## Connect an agent

In the agent dock nothing needs setting up. Each agent tab (Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity, Ollama) gets its own write-scoped app token when it starts, named for example `Claude Code tab, FormLedger dock`, with `FORMLEDGER_TOKEN`, `FORMLEDGER_URL` and `FORMLEDGER_AGENT` in its environment, so `formledger cli` works in it at once. Claude Code also starts with the `formledger` MCP server in its `--mcp-config` and a short note saying it is there. Grok Build starts in a folder of its own under the data folder (`agent-tabs/grok/`), whose `.mcp.json` (readable by your user only) holds the same `formledger` server with the tab's token, and OpenCode likewise in `agent-tabs/opencode/` with an `opencode.json`; the entry and the folder go when the tab closes. Ollama starts with the first model the local Ollama server lists, or its model list when there is none. The token is stored hashed, is listed under Account, App tokens, where the owner can revoke it, and is withdrawn when the tab closes; tokens left by a run that ended without closing its tabs are withdrawn when FormLedger next starts. Both show in the audit log as the FormLedger dock.

Outside the dock:

1. Under Account, App tokens, make an app token (read, or write, for an agent). It is shown once.
2. Add the MCP server to the agent. For Claude Code:

```
claude mcp add formledger -e FORMLEDGER_TOKEN=fl_... -- /path/to/formledger cli mcp
```

`FORMLEDGER_URL` points it at a server other than `http://127.0.0.1:8340`. Inside the agent dock's terminals the server's own address is already set (`FORMLEDGER_ENGINE_URL`), so only the token is needed. `FORMLEDGER_AGENT` names the agent in the approval dialog (default `MCP agent`).

## Tools

| Tool | Does |
| --- | --- |
| `ledger_overview` | The user and role behind the token, read-only or not, open windows, window commands |
| `ledger_routes` | Every engine route an agent may call, with the approval class of those that wait for the owner |
| `ledger_get` | GET one engine route, compact JSON |
| `ledger_call` | POST, PATCH, PUT or DELETE one engine route |
| `ledger_cli` | Any `formledger cli` command, for example `["invoice","post","SINV-0001"]`; its writes go through the same approval |
| `ledger_export` | One CSV export to a file on this computer, the same bytes as File, Export CSV |
| `ledger_print` | A document or statement as a PDF file on this computer, the same as Print |
| `app_commands` | The open window's commands: menus, buttons, page actions and Preferences, with argument names and approval class |
| `app_command` | One window command with its typed arguments |
| `app_run` | Run one window command, as if the person clicked it |
| `job_status` | Poll a job id answered by a slow call |

## The window's commands

Every action of the window is a command in one registry (`web/src/engine/commands.ts`) with typed parameters (type, required, enum, min, max). The palette, the menus, the keyboard and agents all run the same commands. Groups: Navigation (`view.open`, `view.current`, `go.*`, `nav.*`), File and New (`new.*`, `file.*`), View, Window and Edit (the menus), Preferences (`prefs.get`, `prefs.set`, `app.preferences`), Account and People (`account.lock`, `invites.*`, `session.logout`), Documents (`doc.*`), Payments (`payment.*`), Stock (`stockdoc.*`), Setup (`master.*`, `item.stock`, `cash.*`, `books.setup`, `fiscal.*`, `period.*`, `company.get`, `company.set`), Reports (`report.*`, `dashboard.*`) and Templates (`template.*`).

`view.open { view, id, kind, status, template, from, to, asOf }` opens any page or one document, so an agent can show the person what it did.

## Approval

These wait for the owner in the window's Consent dialog (Deny, Allow once, Always allow), whether they come as an engine call, a cli command or a window command:

- posting, cancelling, allocating, amending, confirming, deleting;
- locking and unlocking periods;
- inviting people and withdrawing invitations, the app lock, signing out, closing or reloading the window.

Always allow covers that kind of action from that credential until FormLedger restarts. With no window open these are refused with `consent_needs_window`. Nothing in FormLedger sends mail or anything else off this computer.

The engine itself holds to this for every token that belongs to an agent. That is the token of a dock tab, a token made with the scope "write, for an agent" (`"scope":"agent"` over the API), and any write token from the moment it is used over MCP or `/api/agent/*`; Account, App tokens says "for an agent" beside it. Sent straight to an engine route, one of the actions above answers 403 `consent_required` to such a token and changes nothing. `formledger cli` then asks in the window by itself, in a dock tab and anywhere else, and waits up to two and a half minutes for the answer. A request that carries the `X-FormLedger-Agent` header is held to the same rule, whatever its token.

A write token that no agent has used posts at once, so scripts of your own keep working. Give a script and an agent a token each: a script that shares an agent's token has to wait for a yes as well.

Never reachable by agents: sign-in, set-up, unlock, invitation acceptance, claiming the books, app tokens and the dock's terminals. A read-only token stays read-only on every path: it may GET engine routes and run only the window's read commands (`view.current`, `prefs.get`, `cash.get`, `template.use`, the `*.get` and `*.list` commands, `payment.openInvoices`, `report.*` and `dashboard.*`). Every other window command is refused to it, including those that change only the window, such as `prefs.set`, the theme toggle and navigation (`view.open`, `go.*`, `nav.*`), because they change what the owner sees.

## Compact results and jobs

Lists longer than the limit (default 50, at most 500) are cut and their full length is reported under `truncated`. Binary output is not sent; `ledger_export` and `ledger_print` write files instead. A call that takes longer than its wait (default 15 s, at most 60) answers `{ job, state }`; poll it with `job_status`. `ledger_cli` waits 50 s for the owner's yes and then answers with the job id in the same way; the action is still carried out when the yes comes later, so poll the job and do not send the command again. States: `running`, `waiting_consent`, `done`, `failed` (with the engine's answer under `result`), `denied`.

## Live

`GET /api/live` is a server-sent event stream for the signed-in window. Every successful write publishes a `change` event (method, path, area, by `window`, `token` or `agent`, and the window id that made it). The open page refreshes in place; a document or payment with unsaved edits keeps them and says it changed. The same stream carries `consent` and `command` events to the window.

## Engine routes

| Route | Who | Does |
| --- | --- | --- |
| `GET /api/agent` | token or session | Overview |
| `GET /api/agent/routes` | token or session | Callable routes with approval classes |
| `POST /api/agent/call` | token or session | Run one route with the caller's credential, approval and compact answer |
| `GET /api/agent/commands`, `GET /api/agent/commands/{id}` | token or session | The window's catalogue |
| `POST /api/agent/commands/{id}` | token or session | Run a window command |
| `GET /api/agent/jobs/{id}` | token or session | Poll a job |
| `GET /api/live` | window session | The live stream |
| `POST /api/agent/window/catalogue`, `POST /api/agent/window/result`, `POST /api/agent/consent/{id}` | window session | The window's side of the bridge |
