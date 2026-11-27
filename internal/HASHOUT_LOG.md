# HASHOUT_LOG · backend · formledger/internal (core skeleton packages)

Living log of comment content, rationale and removed code for the core skeleton packages under `internal/`. Source files stay comment-free; what they would have said lives here, indexed. Read it first, then edit code surgically. Covers the packages ported in the core slice only; `internal/server`, `internal/static` and `internal/startup` are logged by their own slice.

Current build version: v0.1.0
Last updated: 2026-11-26 (US Eastern) · core skeleton ported from form.md

---

## Org-navi-map

```
go.mod                       module github.com/nodemode-ai/formledger, go 1.26.9
go.sum                       checksums for the modules below
internal/
├── app/
│   ├── acme.go              autocert manager and the plain HTTP challenge listener
│   ├── app.go               Deps, Module interfaces, Run: listen, serve, graceful shutdown
│   ├── health.go            health module
│   ├── notices.go           GET /notices and /licenses
│   ├── update.go            daily release check, LatestRelease, Newer
│   └── version.go           Version v0.1.0, Product FormLedger
├── config/
│   └── config.go            FORMLEDGER_ env vars, defaults, Load, WindowKeyLine
├── httpx/
│   ├── cursor.go            opaque page cursors
│   ├── middleware.go        request id, recover, access log, security headers
│   ├── ratelimit.go         token-bucket limiter
│   ├── request.go           JSON decode, client IP helpers
│   ├── respond.go           JSON and error responses, gzip
│   └── router.go            Router over http.ServeMux
├── i18n/
│   ├── de.go                German catalog
│   └── i18n.go              T, Resolve, Base, LoadFS, UserLang
├── ids/
│   └── ids.go               random base32 ids
├── netguard/
│   └── netguard.go          outbound HTTP client that refuses private addresses
├── nowindow/
│   ├── nowindow.go          Command, CommandContext, Env switch
│   ├── nowindow_other.go    no-ops outside Windows
│   └── nowindow_windows.go  CREATE_NO_WINDOW and the tester console
├── secrets/
│   └── secrets.go           AES-GCM Box keyed by DATA/secret.key, Token, Hash, Equal
├── settings/
│   └── settings.go          Defs, Service over the settings table, secret sealing
└── store/
    ├── instance.go          Bootstrap: instance id and app version rows
    ├── migrate.go           embedded NNNN_name.sql migration runner
    ├── store.go             SQLite open (writer plus reader pools), FileName formledger.db
    ├── tx.go                Tx helper, Querier, ErrNotFound
    └── migrations/
        ├── 0001_instance.sql    instance table
        └── 0002_settings.sql    settings table
```

---

## Table of contents

- [internal/app](#app)
- [internal/config](#config)
- [internal/events](#events)
- [internal/httpx](#httpx)
- [internal/i18n](#i18n)
- [internal/ids](#ids)
- [internal/netguard](#netguard)
- [internal/nowindow](#nowindow)
- [internal/secrets](#secrets)
- [internal/settings](#settings)
- [internal/store](#store)

---

## internal/app {#app}

### internal/app/acme.go · sealedCache
- refers-to: internal/app/acme.go :: acmeManager (top of file)
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
type sealedCache struct {
	dir autocert.DirCache
	key *crypt.Key
}

func (c sealedCache) Get(ctx context.Context, name string) ([]byte, error) {
	raw, err := c.dir.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	out, err := c.key.Unseal(raw)
	if err != nil {
		return nil, autocert.ErrCacheMiss
	}
	return out, nil
}

func (c sealedCache) Put(ctx context.Context, name string, data []byte) error {
	return c.dir.Put(ctx, name, c.key.Seal(data))
}

func (c sealedCache) Delete(ctx context.Context, name string) error {
	return c.dir.Delete(ctx, name)
}
```

It sealed ACME certificates at rest with the store's encryption key. The donor `crypt` package is not ported, so the manager now uses a plain `autocert.DirCache` under DATA/acme.

### internal/app/version.go · Version
- refers-to: internal/app/version.go :: Version, Product
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Version starts at v0.1.0; the orchestrator bumps it. Product is FormLedger and prefixes the "listening" log line.

### internal/app/update.go · releasesURL
- refers-to: internal/app/update.go :: releasesURL
- kind: todo
- logged: v0.1.0 · 2026-11-26

Points at dl.formai.studio/formledger/updates/latest.json by analogy with the donor. No such feed is known to exist yet; the owner decides the real URL.

---

## internal/config {#config}

### internal/config/config.go · Vars
- refers-to: internal/config/config.go :: EnvPrefix, Vars, WindowKeyLine
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Prefix FORMLEDGER_, default ADDR 127.0.0.1:8340. The donor's whole variable set is kept with the new prefix, including ones whose features are not in this scaffold (TERMINAL, CLAUDE_BIN and the other agent binaries, AGENT_DIR, MCP_AUTOSTART, KEY_FILE, CLOUDFLARED). WindowKeyLine is `formledger-window-key: `; the desktop shell must read that exact prefix.

---

## internal/events {#events}

### internal/events/events.go · whole file
- refers-to: internal/events/events.go :: Hub, Module, Handler
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Not ported. Every subscriber is a `*policy.Principal`, `Module` takes an `*auth.Service`, `Handler` is an auth.Require handler, and the audience query reads the workspaces, workspace_members, break_glass, teamspaces and teamspace_members tables. None of those exist here, so the file is unusable without the donor's auth, policy and workspace packages. Source: form.md `internal/events/events.go`.

---

## internal/httpx {#httpx}

### internal/httpx · port
- refers-to: internal/httpx/*.go
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from form.md; standard library only.

---

## internal/i18n {#i18n}

### internal/i18n/i18n.go · UserLang
- refers-to: internal/i18n/i18n.go :: UserLang
- kind: warning-context
- logged: v0.1.0 · 2026-11-26

Verbatim. UserLang reads `users.lang`; there is no users table here, so it returns "en" until an accounts migration exists. de.go keeps the donor's catalog, whose strings name features this scaffold lacks.

---

## internal/ids {#ids}

### internal/ids/ids.go · port
- refers-to: internal/ids/ids.go :: New
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from form.md.

---

## internal/netguard {#netguard}

### internal/netguard/netguard.go · port
- refers-to: internal/netguard/netguard.go
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from form.md.

---

## internal/nowindow {#nowindow}

### internal/nowindow/nowindow.go · package doc and Env
- refers-to: internal/nowindow/nowindow.go :: package, Env, Shown, Command, CommandContext
- kind: explainer
- logged: v0.1.0 · 2026-11-26

nowindow starts every program the server starts. On Windows a program started through it opens no console window, so the desktop app, which starts the server with no window, shows none for what the server starts either. FORMLEDGER_ENGINE_WINDOWED=0 turns that off for one start, and a server started by the desktop app then opens a console window of its own with a copy of its output, so a tester can watch it. On macOS and Linux nothing changes. Env is the switch: windowless unless it is 0. Shown reports whether this start asked for the console. Command and CommandContext are the exec equivalents with no console window on Windows.

### internal/nowindow/nowindow_windows.go · createNoWindow, OpenConsole, both
- refers-to: internal/nowindow/nowindow_windows.go :: createNoWindow, OpenConsole, both
- kind: explainer
- logged: v0.1.0 · 2026-11-26

createNoWindow is CREATE_NO_WINDOW, the same flag tauri-plugin-shell gives the server itself. OpenConsole is called first at server start: with Env at 0 and no console (the desktop app started it with none) it opens one and copies stdout and stderr there as well as to where they went, so the desktop app still reads both pipes. From a terminal nothing changes. `both` gives a file whose writes reach first and con; a write first cannot take still reaches con.

### internal/nowindow/nowindow_other.go · OpenConsole
- refers-to: internal/nowindow/nowindow_other.go :: OpenConsole
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Does nothing outside Windows: output stays where it was.

---

## internal/secrets {#secrets}

### internal/secrets/secrets.go · Open
- refers-to: internal/secrets/secrets.go :: Open
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
func Open(dataDir string, sealer *crypt.Key) (*Box, error) {
	path := filepath.Join(dataDir, keyFile)
	raw, err := sealer.ReadFile(path)
	...
		if err := sealer.WriteFile(path, []byte(hex.EncodeToString(key)+"\n"), 0o600); err != nil {
```

The key file was sealed with the at-rest key from the donor `crypt` package, which is not ported. Open now takes only dataDir and uses os.ReadFile and os.WriteFile (0o600), so DATA/secret.key is plain hex on disk.

---

## internal/settings {#settings}

### internal/settings/settings.go · Defs
- refers-to: internal/settings/settings.go :: Defs
- kind: explainer
- logged: v0.1.0 · 2026-11-26

instance.name defaults to FormLedger; env overrides use FORMLEDGER_TRUST_PROXY, FORMLEDGER_TRASH_DAYS, FORMLEDGER_UPDATE_CHECK. The donor's keys for sso, mail, tunnel, ai, sites and the rest are kept as definitions only; no feature here reads them yet.

---

## internal/store {#store}

### internal/store/store.go · encrypted VFS
- refers-to: internal/store/store.go :: Store, Register, Open, dsn, VFS
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```go
	Key  *crypt.Key
	vfs  string
}

const VFSName = "formmd-crypt"

var registered sync.Once

func Register(key *crypt.Key) error {
	var err error
	registered.Do(func() {
		err = cryptvfs.Register(VFSName, cryptvfs.Keys{DB: key.Sub("db", 64), WAL: key.Sub("wal", 64), Journal: key.Sub("journal", 64)})
	})
	return err
}

	if key != nil {
		if err := Register(key); err != nil {
			return nil, err
		}
		s.vfs = VFSName
	}

	if s.vfs != "" {
		var size int
		if err := w.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size); err != nil || size != cryptvfs.PageSize {
			w.Close()
			return nil, fmt.Errorf("an encrypted database must use %d-byte pages (found %d): %v", cryptvfs.PageSize, size, err)
		}
	}

	if s.vfs != "" {
		q.Set("vfs", s.vfs)
		q.Add("_pragma", "temp_store(MEMORY)")
	}

func (s *Store) VFS() string {
	return s.vfs
}
```

At-rest database encryption through the donor `crypt` and `cryptvfs` packages, not ported. Open is now `Open(ctx, dataDir)` and the database is plain SQLite at DATA/formledger.db.

### internal/store/migrations · feature tables left out
- refers-to: internal/store/migrations/
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Kept: 0001_instance (verbatim) and 0002_settings (the settings table only, cut from donor 0002_accounts.sql). Left out: the rest of 0002_accounts (users and the other account tables) and 0003_pages through 0031_form_responses (pages, docs, collections, search, sharing, comments, suggestions, inbox, versions, sites, analytics, webhooks, scim, agent_runs, oauth, ai, agents, automations, page_reactions, templates, calendar_feeds, view_types, knowledge, page_style, fonts, style_presets, retire_sparkle, appearance, form_responses). Feature slices add their own migrations from 0003 on.
