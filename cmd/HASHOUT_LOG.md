# HASHOUT_LOG · backend · formledger (entry point and server assembly)

Living log of all comment content, explainers, rationale, TODOs, & removed (hashed-out) code for the entry point, `embed.go`, `internal/server`, `internal/static` and `internal/startup`. Source files stay comment-free per dev-rules `sub-skills/hashout-log/SUB-SKILL.md`; everything they would have said lives here, indexed. Read it first, then edit code surgically.

Current build version: v0.18.0
Last updated: 2026-11-26 (US Eastern) · skeleton port from form.md

---

## Org-navi-map

```
formledger/
├── embed.go                    embeds web/dist, exposes Dist()
├── cmd/
│   ├── HASHOUT_LOG.md          this log
│   └── formledger/
│       └── main.go             entry point: serve (default), cli, version, help
└── internal/
    ├── server/
    │   ├── server.go           Build: Deps + module list; Run: hands off to app.Run
    │   └── health.go           health module, GET /api/health
    ├── static/
    │   ├── static.go           serves the embedded web client, CSP, gzip, ETag
    │   └── offline.go          /offline.json asset manifest for the service worker
    └── startup/
        ├── startup.go          engine.lock claim, desktop shell PID watch
        ├── proc_unix.go        process alive and start time on unix
        ├── proc_windows.go     the same on Windows
        └── proc_other.go       stubs for other platforms
```

---

## Table of contents

- [embed.go](#embed-go)
- [cmd/formledger/main.go](#cmd-formledger-main-go)
- [internal/server/server.go](#internal-server-server-go)
- [internal/server/health.go](#internal-server-health-go)
- [internal/static/static.go](#internal-static-static-go)
- [internal/static/offline.go](#internal-static-offline-go)
- [internal/startup/startup.go](#internal-startup-startup-go)
- [internal/startup/proc_unix.go](#internal-startup-proc-unix-go)
- [internal/startup/proc_windows.go](#internal-startup-proc-windows-go)
- [internal/startup/proc_other.go](#internal-startup-proc-other-go)

---

## embed.go {#embed-go}

### embed.go · dist
- refers-to: embed.go :: `//go:embed all:web/dist`
- kind: warning-context
- logged: v0.1.0 · 2026-11-26

`all:` includes dot files, so a `web/dist` holding only `.gitkeep` satisfies the embed when the client is not built. The static handler skips dot files, sees no `index.html`, and answers 503 with a plain-text hint for non-API paths.

### embed.go · removed embeds
- refers-to: embed.go :: package-level embeds
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
//go:embed NOTICES.md
var notices string

//go:embed web/src/i18n
var catalogs embed.FS

//go:embed all:.claude/skills/contextual-compression
var contextSkill embed.FS
```

Donor embeds with `ContextSkill()`, `Catalogs()` and `Notices()` accessors. Removed: FormLedger has no NOTICES.md served route, no i18n catalog folder and no context skill yet. Package renamed `formmd` to `formledger`.

---

## cmd/formledger/main.go {#cmd-formledger-main-go}

### cmd/formledger/main.go · run
- refers-to: cmd/formledger/main.go :: run (command switch)
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
case "keygen", "encrypt", "backup", "restore", "doctor", "admin":
	return tool(cmd, args[1:])
case "mcp":
	return bridge(args[1:])
case "cli":
	return cli(args[1:])
case "where":
	return where(args[1:])
```

Donor files not brought over: `cli.go`, `bridge.go`, `tool.go`, `where.go`, `detach_unix.go`, `detach_other.go`. They need crypt, ops, mcp, agentlookup and claudecode, none of which are ported. `where` was asked for but its donor needs `internal/agentlookup` and `internal/claudecode`; it returns when those are ported.

### cmd/formledger/main.go · serve
- refers-to: cmd/formledger/main.go :: serve
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
if err := i18n.LoadFS(formmd.Catalogs()); err != nil { ... }
if limit := ops.SizeMemory(); limit > 0 { ... }
key, err := crypt.Load(cfg.DataDir, crypt.KeyPath(cfg.KeyFile), store.HasData(cfg.DataDir))
unlock, err := ops.Lock(cfg.DataDir)
ops.OnFlushRequest(ctx, cfg.DataDir, srv.Docs.FlushAll)
```

Catalog loading, container memory sizing, at-rest encryption, the ops lock and the doc flush hook are gone. `startup.Claim` still guards the data directory with `engine.lock`. `store.Open` takes no key.

### cmd/formledger/main.go · serve · unclaimed desktop folder
- refers-to: cmd/formledger/main.go :: serve, the `auth.SilentOwnerOnly` check after Bootstrap
- kind: rationale
- logged: v0.3.0 · 2026-11-26

Without FORMLEDGER_DESKTOP=1, a data folder whose only user is the silent desktop owner `owner@localhost` with no password is refused (exit 2, one plain log line), because anyone reaching the served copy could not sign in as anyone. The owner claims it first from the desktop window (`POST /api/account/claim`). The window key itself is made by `config.Load` and printed by `app.Run` before the ready line; main.go does not touch it.

### cmd/formledger/main.go · usage
- refers-to: cmd/formledger/main.go :: usage
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Help lines for backup, restore, doctor, admin, keygen, encrypt, mcp, cli and where, the `form-md mcp` env block and the `settings.Defs` env listing were removed. The environment list still prints every entry of `config.Vars`.

### cmd/formledger/main.go · run · cli
- refers-to: cmd/formledger/main.go :: run, case "cli"
- kind: explainer
- logged: v0.4.0 · 2026-11-27

`formledger cli ...` hands the rest of the arguments to `internal/cli.Run`. It does not load config, claim `engine.lock` or open the store: the command line is an HTTP client of the running server (`FORMLEDGER_URL`, `FORMLEDGER_TOKEN`), because one server process is the only writer in every mode. Its usage line returns to the help text as `cli <command>`.

---

## internal/server/server.go {#internal-server-server-go}

### internal/server/server.go · Build
- refers-to: internal/server/server.go :: Build
- kind: rationale
- logged: v0.1.0 · 2026-11-26

The HTTP server, the middleware chain (router defaults RequestID, Recover, AccessLog, SecurityHeaders plus `Deps.Middleware`), the module mount loop and the graceful stop all live in `app.Run`. Build only fills `app.Deps` and the module list: `health{}`, the auth module (v0.3.0), then `static.Module(nil)`. Static mounts `/` last as the catch-all. `Deps.Middleware` holds the auth middleware (v0.3.0), which puts the signed-in principal on the request; `auth.New` gets the desktop key from `cfg.DesktopKey`.

### internal/server/server.go · removed wiring
- refers-to: internal/server/server.go :: Server, Build, Run, renderDocument and helpers
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Donor Build wired contextpack, secrets, settings, policy, audit, mail, auth, workspace, admin, events, page, files, netguard, unfurl, doc, collection, comment, inbox, search, site, analytics, webhook, scim, agentrun, oauth, ai, aifill, family, claudecode, mcp, agent, automation, tunnel, auditapi, formext, feed, templates, transfer, apidoc, graph, answer and ops into about forty modules plus `app.Health()` and `app.Notices()`. Run started housekeeping, session sweep, doc recovery, update checks, inbox, webhooks, agent and automation loops and the tunnel. `renderDocument`, `bootCollection`, `landing`, `currentWorkspace`, `preferredLang`, `authAttrs`, `Initials`, `firstInitial`, `TileColor`, `WorkspaceCookie` and `consent.go` built the signed-in first paint. All removed; full text is in the donor at `form.md/internal/server/server.go`.

---

## internal/server/health.go {#internal-server-health-go}

### internal/server/health.go · health
- refers-to: internal/server/health.go :: health.Mount
- kind: explainer
- logged: v0.1.0 · 2026-11-26

`GET /api/health` answers 200 `{"status":"ok","app":"formledger","version":app.Version}`. The donor's own health route is `app.Health()` at `GET /healthz` with `{status, product, version, storage, latest}`, which pings storage and answers 503 `degraded` on failure. It is not mounted here.

---

## internal/static/static.go {#internal-static-static-go}

### internal/static/static.go · serveDocument
- refers-to: internal/static/static.go :: serveDocument
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
body, err := RenderIndex(localize(h.index.body, doc.Lang), doc)
```

`localize.go` (server-side translation of index.html text through i18n catalogs) was not ported; the index body is rendered as is. With `static.Module(nil)` the renderer is nil and `index.html` is served directly.

### internal/static/static.go · not-built message
- refers-to: internal/static/static.go :: Module.Mount and ServeHTTP
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Donor hints pointed at `make build` and a Vite dev server on 5750. Replaced with a plain "build it into web/dist" hint because neither is confirmed for FormLedger.

---

## internal/static/offline.go {#internal-static-offline-go}

Verbatim from the donor. No entries.

---

## internal/startup/startup.go {#internal-startup-startup-go}

### internal/startup/startup.go · ShellEnv
- refers-to: internal/startup/startup.go :: const ShellEnv
- kind: explainer
- logged: v0.1.0 · 2026-11-26

`FORMLEDGER_SHELL_PID` is set by the desktop shell; the engine stops when that process is gone and records it in `engine.lock` so a later start can stop a leftover engine.

---

## internal/startup/proc_unix.go {#internal-startup-proc-unix-go}

Import path changed to `formledger/internal/nowindow`. No entries.

---

## internal/startup/proc_windows.go {#internal-startup-proc-windows-go}

Import path changed to `formledger/internal/nowindow`. No entries.

---

## internal/startup/proc_other.go {#internal-startup-proc-other-go}

Verbatim from the donor. No entries.

---

### cmd/formledger/main.go · formtxt-template
- refers-to: cmd/formledger/main.go :: run (case "formtxt-template"), usage; internal/printout/template.go :: TemplateCommand
- kind: rationale
- logged: v0.13.0 · 2026-11-27

A top-level command rather than `cli`, because it needs no server and no token: it only writes the embedded template as a `.ftxt` file (`--out FILE`, `-` for standard output, default `formledger-invoice.ftxt` in the current folder) and says to open it in FormTxt with File > Open or import file. Errors exit 2 like an unknown command.

### cmd/formledger/keys.go · openKeys, androidLedgerKey

- refers-to: cmd/formledger/keys.go :: openKeys, androidLedgerKey; cmd/formledger/main.go :: serve; internal/config/config.go :: KeyPipe; internal/crypt/key.go :: Use
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

The key store opens before anything reads a key. On the desktop it is `formsecrets.New("formledger", data, nil, "")`; when it cannot open the server still runs and says provider keys cannot be used this run. `FORMLEDGER_KEY_PIPE=1`, which only the Android app sets and only with `FORMLEDGER_DESKTOP=1`, means the first line of standard input is the 32-byte data key in hex that `SecretKey.kt` unwrapped with the Android Keystore key; a missing or malformed line stops the start with exit 2 and a plain sentence, and no key is ever made in its place. The rest of standard input stays the lifeline the desktop app already uses: when the app closes it, the server stops. On Android the ledger's at-rest key does not live in a file at all: it is the key store entry `ledger-database-key`, sealed with that data key, made once while the data folder holds no ledger. A ledger that exists without that entry, or a sealed file that does not open with the key handed in, stops the start; nothing is replaced. `crypt.Load` now reads the key file and hands it to `crypt.Use`, which holds the old check against `encryption.json`, so both paths keep the same wrong-key and plain-ledger refusals.

### cmd/formledger/main.go · run mcp

- refers-to: cmd/formledger/main.go :: run; internal/cli/mcp.go :: mcpVerb; formledger; formledger.bat
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

`formledger run mcp` is the family's one command for an app's MCP server; `mcp`, `--mcp` and the older `cli mcp` start the same one. It stays a `cli` group underneath, since it is a client of the running server and shares its token handling. It already answered `initialize` and `tools/list` with no server and no token, so only the spelling and `--check` are new. The family registry goes on saying FormLedger offers no MCP server of its own, because a tool call needs the person's token; no manifest is added.
