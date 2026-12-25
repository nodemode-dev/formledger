# HASHOUT_LOG · backend · formledger/internal (core skeleton packages)

Living log of comment content, rationale and removed code for the core skeleton packages under `internal/`. Source files stay comment-free; what they would have said lives here, indexed. Read it first, then edit code surgically. Covers the packages ported in the core slice only; `internal/server`, `internal/static` and `internal/startup` are logged by their own slice.

Current build version: v0.18.0
Last updated: 2026-11-27 (US Eastern) · profit and loss and the balance sheet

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
├── crypt/
│   ├── key.go               at-rest Key: Generate, Parse, KeyPath, Load, WriteMeta, Sub (not wired yet)
│   └── stream.go            sealed file format, AES-GCM in 64 KiB chunks (not wired yet)
├── cryptvfs/
│   └── vfs.go               SQLite VFS with XTS-AES-256 per page (not wired yet)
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
        ├── 0002_settings.sql    settings table
        ├── 0003_accounts.sql    users, sessions, api_tokens, invites
        └── 0004_audit.sql       audit_log, append-only by trigger (v0.3.0)
internal/auth/                   (v0.3.0)
├── service.go                   Service, sessions by cookie, bearer app tokens, Middleware, Public/Signed/Session/Require
├── users.go                     setup, sign-in, sign-out, /api/me, claim, app lock, app tokens
├── invites.go                   invitations with a role, owner only
├── desktop.go                   desktop key entry, silent owner owner@localhost, unlock
├── password.go                  argon2id hashing (donor verbatim but one string)
└── module.go                    route table
internal/policy/                 (v0.3.0)
└── policy.go                    roles, actions, Principal, Can
internal/audit/                  (v0.3.0)
├── audit.go                     Actor, Entry, Log.Record (in the caller's tx when given)
└── query.go                     Row, Filter, Log.Query newest first
internal/auditapi/               (v0.3.0)
└── auditapi.go                  GET /api/audit behind audit.read
internal/reports/                (v0.4.0)
├── activity.go                  GET /api/reports/period-activity, per account inside one period
├── reports.go                   module, reports.read guard, date and account-code parameters
├── balances.go                  GET /api/reports/balances, every account in one query
├── ledger.go                    GET /api/reports/general-ledger, paged with a running balance
├── trial.go                     GET /api/reports/trial-balance
└── verify.go                    GET /api/reports/verify, ledger integrity checks
internal/receivables/            (v0.5.0) read-only receivables over the selling tables
├── sql.go                       baseCTE and liveCTE: which invoices, payments and allocations count as of a day
├── module.go                    module, reports.read guard, dates in US Eastern, findCustomer
├── position.go                  GET /api/receivables/customers/{id}: balance, open invoices, unallocated payments
├── statement.go                 GET /api/receivables/statement: opening, dated movements with a running balance, closing
├── ageing.go                    GET /api/receivables/ageing: five buckets, unallocated column, totals per currency
└── reconcile.go                 GET /api/receivables/reconcile: customer balances against the receivable accounts
internal/store/migrations/0007_journal.sql     journal_entries, journal_lines, six refusing triggers (v0.4.0)
internal/journal/                (v0.4.0)
├── entry.go                     Entry, Line, DraftInput, Amount (integers only), ValidDate, Currency
├── read.go                      Get: one entry with lines and totals
├── draft.go                     Create, Update, Delete of drafts; 409 not_draft otherwise
├── list.go                      ParseFilter, List: newest first, keyset cursor
└── module.go                    GET/POST /api/journal, GET/PATCH/DELETE /api/journal/{id}
internal/store/migrations/0008_numbering.sql   number_series, forward-by-one and no-delete triggers (v0.4.0)
internal/posting/                (v0.4.0)
├── refusal.go                   refuse (422 with a code), IsRefusal
├── number.go                    nextNumber: JE-YYYY-000001 per fiscal year, inside the posting tx
├── load.go                      Entry, Line, Period, loadEntry, periodFor, periodByID
├── checks.go                    entry-shape checks: draft, line count, sides, balance, zero total
├── accounts.go                  account checks: exists, active, not a group, currency
├── periods.go                   period checks and checkEntry, which runs every check in order
├── post.go                      Service, Actor, Post, postInTx, audit journal.post and refusals
├── cancel.go                    Cancel: reversal written as a draft, posted, original marked cancelled
├── compose.go                   PostNew, ReverseIn: post or reverse inside the caller's tx (v0.5.0)
└── module.go                    POST /api/journal/{id}/post and /cancel behind ledger.post
internal/money/                  (v0.4.0)
├── currency.go                  ISO 4217 table, DefaultCurrency, Exponent, Known, Lookup, Codes
├── parse.go                     Parse: decimal string to minor units, no floats
├── format.go                    Format and FormatGrouped: minor units to text
├── amount.go                    Amount, New, Add, Sub, Neg, Cmp, IsZero, Sum, AddMinor, SubMinor
├── allocate.go                  Allocate and Amount.Allocate: split by weights, largest remainder
├── json.go                      Amount JSON {"minor","currency"}, MinorFromJSON refuses non-integers
└── rate.go                      MulRate and Amount.MulRate with HalfEven or HalfUp rounding, integers only
internal/cli/                    (v0.4.0) formledger cli: an HTTP client of the running server
├── accounts.go                  accounts list, add, starter, rename, deactivate; env.call
├── cli.go                       Run: groups, verbs, help at every level, mixed flag parsing
├── fiscal.go                    year add, year list, period list, lock, unlock
├── journal.go                   journal new (--post), list, show, delete; post; cancel
├── report.go                    report tb, report gl; money.Format in table mode
├── receivables.go               receivables customer, statement, ageing, reconcile (v0.5.0)
├── whoami.go                    whoami (GET /api/me); token explains how to make a token
├── client.go                    base address, app token, Do, plain error sentences
└── output.go                    JSON and table printing, loose decoding of answers
internal/store/migrations/0005_accounts.sql   accounts: the chart of accounts (v0.4.0)
internal/coa/                    (v0.4.0) chart of accounts
├── account.go                   Account, Types, Service, code, name and currency checks
├── read.go                      Get, ByCode, Resolve, List by code, Tree
├── create.go                    NewAccount, Create: unique code, parent a group of the same type
├── update.go                    Patch, Update: name and active only, no delete
├── starter.go                   StarterChart, LoadStarter only into an empty table
├── starter.json                 the embedded starter chart, 33 accounts
└── module.go                    /api/accounts routes, guards, audit rows
internal/store/migrations/0006_fiscal.sql     fiscal_years, periods, overlap triggers (v0.4.0)
internal/fiscal/                 (v0.4.0) fiscal years, periods and the period lock
├── fiscal.go                    Year, Period, ParseDate, the monthly split
├── year.go                      CreateYear, Years, YearByID
├── period.go                    Periods, PeriodByID, PeriodFor, RequireOpen, ErrNoPeriod
├── lock.go                      Lock (through earlier periods), Unlock (from the latest back)
└── module.go                    /api/fiscal-years and /api/periods routes, guards, audit rows
internal/store/migrations/0009_customers.sql  customers, receivable-account triggers (v0.5.0)
internal/customers/              (v0.5.0) customers and their receivable accounts
├── customer.go                  Customer, Service, field checks
├── read.go                      Get, ByCode, Resolve, ParseFilter, List with search and cursor
├── receivable.go                receivable account check and default by name
├── create.go                    NewCustomer, Create
├── documents.go                 HasDocuments over sales_docs and payments when they exist
├── update.go                    Patch, Update (deactivate is active false), Changes
└── module.go                    /api/customers routes, guards, audit rows
internal/cli/customers.go        (v0.5.0) customers list, add, show, update, deactivate
```

---

## Table of contents

- [internal/app](#app)
- [internal/config](#config)
- [internal/crypt](#crypt)
- [internal/cryptvfs](#cryptvfs)
- [internal/events](#events)
- [internal/httpx](#httpx)
- [internal/i18n](#i18n)
- [internal/ids](#ids)
- [internal/netguard](#netguard)
- [internal/nowindow](#nowindow)
- [internal/secrets](#secrets)
- [internal/settings](#settings)
- [internal/store](#store)
- [internal/auth](#auth)
- [internal/policy](#policy)
- [internal/audit and internal/auditapi](#audit)
- [internal/reports](#reports)
- [internal/money](#money)
- [internal/cli](#cli)
- [internal/posting](#posting)
- [internal/journal](#journal)
- [internal/coa](#coa)
- [internal/fiscal](#fiscal)
- [internal/customers](#customers)
- [internal/receivables](#receivables)
- [internal/series and internal/sales](#sales)
- [internal/purchase](#purchase)
- [internal/stock](#stock)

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

### internal/config/config.go · Vars and Config trimmed to what is read
- refers-to: internal/config/config.go :: Config, Vars, Load
- kind: removed-code
- logged: v0.3.0 · 2026-11-26

Kept: ADDR, DATA, TLS_CERT, TLS_KEY, ACME_DOMAINS, ACME_EMAIL, ACME_DIRECTORY, HTTP_ADDR, DESKTOP (read by cmd/formledger, internal/app and src-tauri/src/main.rs). FORMLEDGER_SHELL_PID (internal/startup) and FORMLEDGER_ENGINE_WINDOWED (internal/nowindow) are read where they live and were never in Vars. Removed, nothing reads them:

```go
	KeyFile   string
	UpdateURL string
	FetchPrivate bool
	Family string

	{"TERMINAL", "", "on or off: the in-app terminal and Claude Code for the owner; unset means on only when ADDR is a loopback address"},
	{"CLAUDE_BIN", "", "path to the claude executable when it is not on the PATH or in the usual install folders"},
	{"CODEX_BIN", "", "the same for the codex executable"},
	{"CURSOR_BIN", "", "the same for Cursor's cursor-agent executable"},
	{"ANTIGRAVITY_BIN", "", "the same for Antigravity's agy executable"},
	{"AGENT_DIR", "", "folder Claude Code starts in; unset means DATA/agent"},
	{"MCP_AUTOSTART", "", "0 stops formledger mcp from starting a local server that is not running"},
	{"KEY_FILE", "", "path to the at-rest encryption key (formledger keygen makes one); keep it outside the data directory. A systemd credential named formledger.key is used when this is unset"},
	{"CLOUDFLARED", "", "path to cloudflared for the public tunnel (looked up on PATH when unset)"},
	{"UPDATE_URL", "", "where the daily update check reads the latest release (GitHub's API when unset); point it at a mirror on a closed network"},
	{"FAMILY", "", "where the other form family apps run on this computer, as product=url pairs separated by commas (formlit=http://127.0.0.1:8390,formvis=http://127.0.0.1:8190 are assumed); loopback addresses only; off stops the lookups"},
	{"FETCH_PRIVATE", "", "set to 1 to let link previews and media imports reach private network addresses such as intranet sites; off by default"},

		KeyFile:   get("KEY_FILE"),
		UpdateURL: get("UPDATE_URL"),
		FetchPrivate: get("FETCH_PRIVATE") == "1" || get("FETCH_PRIVATE") == "true",
		Family: get("FAMILY"),
```

KEY_FILE and the KeyFile field come back with the change that wires internal/crypt into store, secrets and cmd. UpdateURL comes back if app.CheckUpdates is ever called. DATA's purpose text no longer says "and uploads": there are none.

---

## internal/crypt {#crypt}

### internal/crypt · port
- refers-to: internal/crypt/key.go, internal/crypt/stream.go
- kind: explainer
- logged: v0.3.0 · 2026-11-26

From form.md internal/crypt, standard library only. Changed: CredentialName formledger.key; messages name FormLedger, FORMLEDGER_KEY_FILE and `formledger keygen`; the file magic is `FLDENC1\n`; the HKDF info prefix is `formledger/` and the check string `formledger key check`, so a form.md key file or sealed file does not open here. The donor messages that pointed at `form-md encrypt` and `form-md doctor` no longer name a command: neither exists in FormLedger. `formledger keygen` does not exist yet either; it comes with the wiring change (donor cmd/form-md/tool.go `if cmd == "keygen" { fmt.Println(crypt.Generate()) }`). Nothing imports the package yet.

---

## internal/cryptvfs {#cryptvfs}

### internal/cryptvfs/vfs.go · port
- refers-to: internal/cryptvfs/vfs.go :: Register, Keys, PageSize
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Verbatim from form.md. Imports golang.org/x/crypto/xts, modernc.org/libc and modernc.org/sqlite/lib, all already in go.mod; libc stays marked indirect until a `go mod tidy`. Nothing imports the package yet; donor store.Register named the VFS `formmd-crypt` (see the store entry below).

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

### internal/settings/settings.go · Defs trimmed to instance.name
- refers-to: internal/settings/settings.go :: Defs, normalize
- kind: removed-code
- logged: v0.3.0 · 2026-11-26

Only instance.name is kept. Nothing in cmd, internal or web/src read any other key, so the FORMLEDGER_TRUST_PROXY, FORMLEDGER_TRASH_DAYS and FORMLEDGER_UPDATE_CHECK overrides are gone too. A key the donor's auth and server read (net.trust_proxy, auth.session_days, auth.signup, auth.signup_domains, auth.saml_only, instance.public_url, workspaces.member_create, update.check) must come back as its Def in the same change as its reader: Get on an unknown key returns "" and Int returns 0, silently. Removed:

```go
	{Key: "instance.public_url", Kind: Text},
	{Key: "net.trust_proxy", Kind: Bool, Default: "false", Env: "FORMLEDGER_TRUST_PROXY"},
	{Key: "auth.session_days", Kind: Int, Default: "90", Min: 1, Max: 365},
	{Key: "auth.signup", Kind: Enum, Default: "invite", Options: []string{"invite", "domain", "open"}},
	{Key: "auth.signup_domains", Kind: Text},
	{Key: "workspaces.member_create", Kind: Bool, Default: "true"},
	{Key: "auth.saml_only", Kind: Bool, Default: "false"},
	{Key: "trash.days", Kind: Int, Default: "30", Env: "FORMLEDGER_TRASH_DAYS", Min: 0, Max: 3650},
	{Key: "files.max_upload_mb", Kind: Int, Default: "50", Min: 1, Max: 2048},
	{Key: "audit.retention_days", Kind: Int, Default: "0", Min: 0, Max: 36500},
	{Key: "update.check", Kind: Bool, Default: "true", Env: "FORMLEDGER_UPDATE_CHECK"},
	{Key: "docs.print_page_size", Kind: Enum, Default: "a4", Options: []string{"a4", "letter"}},
	{Key: "https.auto", Kind: Bool, Default: "false"},
	{Key: "https.domain", Kind: Text},
	{Key: "history.days", Kind: Int, Default: "30", Min: 0, Max: 3650},
	{Key: "notify.email_delay_minutes", Kind: Int, Default: "10", Min: 1, Max: 1440},

	if d.Key == "instance.public_url" && v != "" {
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return "", &FieldError{d.Key, "expected an absolute http or https address"}
		}
		return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/"), nil
	}
```

Also removed, as definitions only: sso.google.*, sso.microsoft.*, sso.oidc.*, sso.saml.*, mail.*, tunnel.*, push.vapid_private, sites.key, ai.*; their text is in form.md internal/settings/settings.go. The `net/url` import went with the public_url branch.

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

### internal/store/migrations/0003_accounts.sql · accounts tables
- refers-to: internal/store/migrations/0003_accounts.sql
- kind: rationale
- logged: v0.3.0 · 2026-11-26

Cut from donor form.md 0002_accounts.sql. Kept `users`, `sessions`, `api_tokens`, `invites`. Users lose color, avatar, email_verified, totp_*, lang, region, time_zone, hour_cycle, week_start, notes_mode, system_font; role is one of the six FormLedger roles; `app_lock` is new. `api_tokens` loses all_workspaces and last_used_ip; `invites` loses workspace_id and its role list is the five non-owner roles. Left out: settings (already 0002), sso_identities, recovery_codes, workspaces, workspace_members, api_token_workspaces, break_glass, audit_log. A password_hash starting with `!` means no password (the donor convention); the silent desktop owner has one.

---

## internal/auth {#auth}

### internal/auth · port and cuts
- refers-to: internal/auth/*.go
- kind: removed-code
- logged: v0.3.0 · 2026-11-26

From form.md internal/auth. password.go verbatim but the timing-guard string. desktop.go copied, then: import paths, createUser call, redirect target `/` instead of `/home?start=1`, product name in the second-claim message, the lock branch and `handleDesktopUnlock` added, `loopbackHost` and `viaSocket` removed (unused here). service.go, users.go, invites.go and module.go were written new on the donor's shapes (StartSession, EndSession, cookie, createUser, NormalizeEmail, cleanName, invite token hashing and TTL are the donor's code). apptoken.go not ported: it minted the donor's built-in assistant token; user-made app tokens live in users.go. Cut ties: workspaces (gate, workspace_members, invite workspace, Provision/JoinInvite hooks, personal spaces), pages (page invites, guest accept), mail (Mailer, invite email, i18n mail text), events and revoke hooks (OnRevoke, OnCredentialRevoke, CredentialRevoked, CredentialLive), single sign-on (sso and saml routes, sso_identities), signup, TOTP and recovery codes, OAuth principals, resolvers, settings service (session days, trust proxy), avatars and colors, meExtras, API rate limiter.

### internal/auth/service.go · trust proxy and session length
- refers-to: internal/auth/service.go :: Service.trustProxy, sessionTTL
- kind: todo
- logged: v0.3.0 · 2026-11-26

The donor read `net.trust_proxy` and `auth.session_days` from settings. FormLedger has neither setting, so trustProxy is always false (client IP is the socket peer) and sessions last 30 days. Wire both when settings grows them.

### internal/auth/service.go · Middleware
- refers-to: internal/auth/service.go :: Middleware
- kind: warning-context
- logged: v0.3.0 · 2026-11-26

Runs on every request through `Deps.Middleware`. No credential: passes through with no principal, so open routes such as `/api/health` stay open. A bearer that is not a live token answers 401 on any route, health included.

### internal/auth/desktop.go · app lock and claim
- refers-to: internal/auth/desktop.go :: handleDesktopEnter, handleDesktopUnlock; users.go :: claimRequired, SilentOwnerOnly, errClaim
- kind: explainer
- logged: v0.3.0 · 2026-11-26

The key is accepted once per start. With the owner's lock on (users.app_lock = 1 and a real password) the key does not sign in: it marks an unlock as pending and redirects to `/?unlock=1`; `POST /api/desktop/unlock` with the owner password, from a loopback peer, then starts the session once. While the owner is still `owner@localhost` with no password, inviting and turning the lock on answer 409 `claim_required`, and `cmd/formledger` refuses to serve that data folder without the desktop flag. `POST /api/account/claim` sets the real email, name and password.

---

## internal/policy {#policy}

### internal/policy/policy.go · grants
- refers-to: internal/policy/policy.go :: grants, reads, Can
- kind: rationale
- logged: v0.3.0 · 2026-11-26

New design, not ported (the donor's page access levels do not apply). One role per user. A read-only principal may only use the actions in `reads`. The table in plain words, tied to behaviour ids, is docs/ROLES.md; change both together.

---

## internal/audit and internal/auditapi {#audit}

### internal/store/migrations/0004_audit.sql · append-only audit_log
- refers-to: internal/store/migrations/0004_audit.sql :: audit_log, audit_log_no_update, audit_log_no_delete
- kind: rationale
- logged: v0.3.0 · 2026-11-27

B-AUDIT-01: records cannot be edited or deleted, so two BEFORE UPDATE / BEFORE DELETE triggers RAISE(ABORT). `at` is Unix milliseconds (UTC); the API adds an RFC 3339 UTC `time`. actor_kind is user, app_token or anonymous; actor_id and actor_name are the user id and email, or the token id and name; a failed sign-in is anonymous with the typed email as name. detail is JSON, checked valid and at most 4096 bytes. The triggers do not stop DROP TABLE or a file-level edit; nothing in the app does either.

### internal/audit · port and cuts
- refers-to: internal/audit/audit.go, internal/audit/query.go
- kind: removed-code
- logged: v0.3.0 · 2026-11-27

Copied from form.md internal/audit, then edited. Cut: workspace_id and page_id columns and filters, the pages join and page_title, agent_name and agent_run, Change lists (old and new values), Facets (distinct actions and actors per workspace) and Purge (retention delete, which B-AUDIT forbids; audit.retention_days is not a setting here). Added: Actor, outcome, object kind and id, peer, JSON detail, action prefix matching `auth` as well as `auth.`, actor match on id or email. Record logs at error level and returns the error on a failed write; every caller in internal/auth fails its request on that error, so no state change commits without its row.

### internal/auditapi · port and cuts
- refers-to: internal/auditapi/auditapi.go :: Module, filter, when
- kind: removed-code
- logged: v0.3.0 · 2026-11-27

Copied from form.md internal/auditapi, then edited. Cut: the workspace path and admin gate (policy.Gate), the settings service and retention_days, facets, the `before` and `page` parameters and the CSV export route `GET /api/workspaces/{id}/audit.csv` with its formula-escaping `safe`. Route is now `GET /api/audit` behind `Require(audit.read)`; from and to take Unix milliseconds or RFC 3339; a bad limit, time or cursor answers 400.

### internal/auth · audit recording sites
- refers-to: internal/auth/service.go :: Require, Actor, Record, tokenRef; users.go; invites.go; desktop.go
- kind: explainer
- logged: v0.3.0 · 2026-11-27

Require no longer wraps Signed: it decides 401, 403 read_only and 403 forbidden itself and writes `access.refused` with the asked action before answering. Signed and Session refusals and a bad bearer token (401 in Middleware) are not recorded. Rows written inside the state change's transaction: account.setup (web and silent desktop owner), account.claim, account.lock, invite.create, invite.accept, invite.revoke, token.create, token.revoke. Written just before the session starts, so a failed write refuses the sign-in: auth.signin, desktop.unlock, desktop.enter. auth.signin_failed (also for a wrong unlock password, detail.path tells them apart) and auth.signout are written on the writer pool. The password is never written. The app token id and name reach the audit row through a context value set in Middleware.

## internal/reports {#reports}

### internal/reports/reports.go · module, route, date, findAccount
- refers-to: internal/reports/reports.go :: Module, route, counted, date, findAccount
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Read-only module in the shape of internal/auditapi. Every route goes through `route`, which wraps `auth.Require(reports.read)` and runs on the reader pool `Store.R` (query_only). The ledger tables (0005, 0006, 0007) are read with SQL in this package against the Phase 4 contract; no other ledger package is imported. `counted` is the one place that says which entries count: posted and cancelled (a cancelled entry and its posted reversal net to zero); drafts never count (B-DOC-02). A date parameter must be a real calendar date written YYYY-MM-DD, compared as text against `entry_date`; a missing date falls back to today in US Eastern (America/New_York, the server's local zone if tzdata is missing), the same day the posting slice stamps on a reversal, so a reversal made today is inside a default report. An account is named by its code; an unknown code answers 404 unknown_account.

### internal/reports/trial.go · trialLeafSQL
- refers-to: internal/reports/trial.go :: trialLeafSQL, trial
- kind: rationale
- logged: v0.4.0 · 2026-11-27

B-LEDGER-03. One row per account that has any counted line dated on or before asOf, including an account whose movements net to zero (shown 0 and 0). The net (debit minus credit) is placed on the debit side when positive, on the credit side when negative, and the column totals come from a window SUM over the same query, so every sum is SQL on INTEGER columns. `balanced` compares the two totals. Rows carry each account's currency; a mixed-currency ledger still sums minor units across codes, which only means something while every account shares one currency (the contract default USD).

## internal/cli {#cli}

### internal/cli/whoami.go · tokenVerb
- refers-to: internal/cli/whoami.go :: tokenVerb, tokenHelp
- kind: rationale
- logged: v0.4.0 · 2026-11-27

`POST /api/me/tokens` is guarded by `Session`, so an app token cannot make another token and the command line has no session. `cli token ...` therefore makes nothing: it prints how to make the first token (the Account view, or curl with a session cookie) and exits 1. No back door was added to the server.

### internal/cli/journal.go · parseLine, journalNew
- refers-to: internal/cli/journal.go :: parseLine, journalNew
- kind: rationale
- logged: v0.4.0 · 2026-11-27

A line is `CODE:debit:AMOUNT` or `CODE:credit:AMOUNT` (`dr`, `cr`, `d`, `c` also read). The amount goes through `money.Parse` with the entry's currency (default `money.DefaultCurrency`) and is sent as a JSON integer of minor units; a float never appears. Balance is not checked here: the server's posting step is the one judge, so an unbalanced draft is saved and its post is refused by the server. `--post` creates the draft and then posts it; if posting is refused the draft id is named so the person can fix or delete it.

### internal/cli/accounts.go · accountID
- refers-to: internal/cli/accounts.go :: env.accountID
- kind: rationale
- logged: v0.4.0 · 2026-11-27

`PATCH /api/accounts/{id}` takes the table id, but a person knows the code, so rename and deactivate read `GET /api/accounts` and match the code (or an id given as is). Fiscal years and periods are found by name the same way.

### internal/cli/cli.go · Run, env.parse
- refers-to: internal/cli/cli.go :: Run, env.exec, env.parse
- kind: explainer
- logged: v0.4.0 · 2026-11-27

`groups()` is the one table of commands; a group with a single verb named like the group (post, cancel, whoami, token) runs it directly. `--help`, `-h` or `help` prints usage at the top, group and verb level. The standard flag package stops at the first positional argument, so env.parse splits flags from positionals first (a value flag takes the next word) and then parses only the flags; this lets `accounts add 1000 Cash asset --parent 1` work. Exit codes: 0 done, 1 the server or token refused, 2 wrong usage.

### internal/cli/client.go · NewClient, Do
- refers-to: internal/cli/client.go :: NewClient, Client.Do, apiFailure
- kind: rationale
- logged: v0.4.0 · 2026-11-27

One server process is the only writer in every mode, so the command line never opens the database: it speaks HTTP to `FORMLEDGER_URL` (default `http://127.0.0.1:8340`) with `Authorization: Bearer fl_...` from `FORMLEDGER_TOKEN` or `--token-file` (the file wins). A missing token, a 401, a connection that fails and a 404 or 405 without the JSON error body each become one plain sentence (userError) on stderr with exit 1. A 404 that carries `{"error":...}` is a real not-found from a route that exists, so its message is shown as is. A route that is not mounted answers 404 `not_found` with the message `no such endpoint` from the router, or a bare 404 or 405, and those print "the server does not know this command yet". A 2xx that is not JSON is the web client's page served for an unknown path (a wrong `FORMLEDGER_URL` prefix) and prints the same sentence instead of the HTML.

### internal/cli/invoices.go · invoiceVerbs
- refers-to: internal/cli/invoices.go :: invoiceVerbs, invoiceMake, invoiceAction, invoiceCancel, invoiceShow, env.invoiceTable
- kind: explainer
- logged: v0.5.0 · 2026-11-27

`formledger cli invoice make ORDER_ID [--date]`, `post ID`, `cancel ID [--date] [--memo]`, `show ID`: thin calls to the internal/invoicing routes. The table is one row; it reads the invoice from `invoice` when the answer is cancel's {invoice, reversal}, and OUTSTANDING and ENTRY are filled only by show. Hooked into groups() in cli.go by one line.

### internal/cli/bills.go · billVerbs
- refers-to: internal/cli/bills.go :: billVerbs, billMake, billAction, billCancel, billShow, env.billTable
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied with cp from internal/cli/invoices.go and edited by hand. `formledger cli bill make ORDER_ID [--ref R] [--date]`, `bill post ID`, `bill cancel ID [--date] [--memo]`, `bill show ID`: thin calls to the internal/billing routes under /api/purchase. The table adds a REF column for the supplier's own invoice number. Hooked into groups() in cli.go by one line.

### internal/cli/output.go · listOf, str, minor
- refers-to: internal/cli/output.go :: listOf, str, minor
- kind: rationale
- logged: v0.4.0 · 2026-11-27

The ledger routes were written in parallel with this client, so table mode reads answers loosely: a list may be a bare array or sit under one of a few keys, and a field may be named one of a few ways. Numbers are decoded with UseNumber so amounts stay int64 minor units and never pass through float64. JSON mode prints the server's answer unchanged (indented).

## internal/money {#money}

### internal/money/currency.go · currencies
- refers-to: internal/money/currency.go :: currencies (the table)
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Copied from ISO 4217 List One as published by SIX Group (the maintenance agency), file `list-one.xml`, published 2026-09-17, fetched 2026-11-27. One row per alphabetic code with a numeric minor unit; codes whose minor unit is N.A. (gold, silver, test and no-currency codes such as XAU, XTS, XXX) are left out because they have no minor unit to count in. Names are the list's currency names, with KMF's trailing space trimmed and the accents of TOP and VED/VES written in plain ASCII. The second source for zero and three decimals is Unicode CLDR `supplementalData.xml` (fractions). CLDR agrees on every three-decimal code except IQD (CLDR 0, ISO 3) and on every zero-decimal code; it also lists display digits of 0 for several codes ISO keeps at 2 (for example HUF, IDR, COP). The table follows ISO, because stored amounts must match the standard's minor unit, not a display preference. See docs/ledger/money.md.

### internal/money/parse.go · Parse
- refers-to: internal/money/parse.go :: Parse
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Text to integer with no float step: one optional sign, digits, one optional point, at most the currency's digits after it, then right-pad the fraction with zeros and accumulate into a uint64 checked against MaxInt64 (MaxInt64 plus one for a negative, so MinInt64 parses). Spaces around the value are trimmed; grouping commas, spaces inside, exponents and a trailing point are refused rather than guessed. Errors wrap sentinel values so callers can test with errors.Is.

### internal/money/format.go · format, group
- refers-to: internal/money/format.go :: format (negative branch)
- kind: warning-context
- logged: v0.4.0 · 2026-11-27

The magnitude of a negative is taken by `magnitude` (rate.go) as `uint64(-(minor+1)) + 1` so MinInt64 does not overflow; format, Allocate and MulRate share it. Format of an unknown code uses 0 digits (Exponent returns 0, false); callers validate the code first. FormatGrouped puts the separator every three digits from the right of the whole part only.

### internal/money/amount.go · Amount, AddMinor, SubMinor
- refers-to: internal/money/amount.go :: Amount methods and the checked helpers
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Every method that combines two amounts checks the code first and answers ErrCurrencyMismatch, never a converted or mixed sum. Overflow is detected by the sign of the result (Go integers wrap silently) and answers ErrOverflow instead of a wrong number; Neg refuses MinInt64 for the same reason. Cmp returns an error with the order so a mismatched comparison cannot be read as equal. AddMinor and SubMinor are exported for ledgers that sum bare INTEGER columns. Sum takes the expected code first, so an empty list still answers a zero in that currency and any stray code is refused.

### internal/money/allocate.go · Allocate
- refers-to: internal/money/allocate.go :: Allocate
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Largest remainder (Hamilton). Each share is floor(|total| x w / sum), computed with a 128-bit product (math/bits Mul64 and Div64) so no step overflows or uses a float; the units left over go one each to the largest remainders, ties to the earlier index (stable sort). A negative total is split by magnitude and every share negated, so shares of a refund mirror the sale. Zero weights are allowed and get zero; all-zero, negative or overflowing weights are errors. The shares always sum to the total exactly. Amount.Allocate wraps it and keeps the code on every share.

### internal/money/json.go · UnmarshalJSON, MinorFromJSON
- refers-to: internal/money/json.go :: UnmarshalJSON, MinorFromJSON
- kind: rationale
- logged: v0.4.0 · 2026-11-27

`minor` is decoded as a raw JSON token, never through float64, and must be an optional minus followed by digits only: 1050.5, 1050.0, 1e3, "1050" and null are refused with ErrNotInteger; a value past int64 is ErrOverflow. Both keys are required and the code must be in the table. MarshalJSON writes the integer with strconv and does not check the code, so a zero Amount in a response still encodes; validation happens on the way in. Handlers that take a bare integer amount field can call MinorFromJSON on a json.RawMessage.

### internal/money/rate.go · MulRate
- refers-to: internal/money/rate.go :: MulRate
- kind: rationale
- logged: v0.4.0 · 2026-11-27

minor x numerator / denominator, for a tax rate such as 825/10000 (8.25 percent). Works on magnitudes with a 128-bit product (math/bits), so the intermediate never overflows; only a final result outside int64 is ErrOverflow. Rounding looks at twice the remainder against the denominator: HalfUp rounds a half away from zero (a negative half goes down, mirroring the positive), HalfEven rounds a half to the even neighbour. The sign is applied after rounding, so -x rounds to exactly -(x rounded). The denominator must be positive; a negative rate goes in the numerator. Amount.MulRate wraps it and keeps the code; `magnitude` lives in this file and is shared by format and Allocate.

### internal/reports/trial.go · trialGroupSQL, groupRows
- refers-to: internal/reports/trial.go :: trialGroupSQL, groupRows, trial (the groups branch)
- kind: rationale
- logged: v0.4.0 · 2026-11-27

`?groups=1` adds one row per ancestor account, carrying the net of every descendant leaf with movement, found by a recursive CTE over parent_id (UNION, so a parent cycle cannot loop forever). Group rows are marked isGroup and are left out of totalDebit and totalCredit, which stay the leaf totals. Rows are then ordered by code in Go; that is an ordering, not a sum.

### internal/reports/ledger.go · ledgerTotalsSQL, ledgerLinesSQL, pageSize
- refers-to: internal/reports/ledger.go :: ledger, ledgerTotalsSQL, ledgerLinesSQL, pageSize
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Balances are debit minus credit (debit-positive) for every account type; a credit-normal account shows a negative balance. One totals query gives the opening (counted lines before from), the closing (all counted lines up to to) and the line count in range. The lines query computes the running balance with a window SUM over the whole range in a subquery, then applies LIMIT and OFFSET outside it, so a later page continues the balance exactly. Order: entry_date, posted_at, entry id, line_no; the same order in the window and the page. The cursor is the opaque httpx cursor holding the offset; nextCursor is empty on the last page. A line's own memo wins over its entry's memo. from absent means from the beginning; to absent means today; from after to is 400 bad_range; limit 1 to 1000, default 200.

### internal/reports/balances.go · balancesSQL
- refers-to: internal/reports/balances.go :: balancesSQL, balances
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Every account, groups and inactive ones included, LEFT JOINed to one grouped sum of counted lines on or before asOf, in a single query for later screens. Group accounts show only lines posted to them directly (normally none); the trial balance with groups=1 is the rolled-up view.

### internal/reports/activity.go · activitySQL
- refers-to: internal/reports/activity.go :: activitySQL, activity
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Lines are selected by the entry's period_id, the period the posting step stamped, not by re-testing the date against start_date and end_date, so the report agrees with what was posted into the period. A reversal is stamped with the period of its own date, so a cancellation in a later period shows there. Totals are window sums over the grouped rows. An unknown period id is 404 unknown_period.

### internal/reports/verify.go · entryChecks, runCheck
- refers-to: internal/reports/verify.go :: entryChecks, runCheck, verify
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Each check is one SQL query that returns the ids of the entries that fail it; an empty list is a pass, and the answer's ok is the AND of all checks. lines_have_accounts looks at every line, drafts included, because a dangling account id is wrong in any state; foreign keys normally prevent it, so the check catches a database edited outside the app or opened with foreign_keys off.

### internal/reports/verify.go · posting-state checks and grandTotalsSQL
- refers-to: internal/reports/verify.go :: entryChecks (posted_have_number_and_period, cancelled_have_reversal), grandTotalsSQL
- kind: rationale
- logged: v0.4.0 · 2026-11-27

A cancelled entry was posted first, so the number-and-period check covers posted and cancelled alike, and a period_id that names no period fails it. A cancelled entry passes only when reversed_by_id names an entry that is posted and whose reverses_id names it back. grand_totals_agree has no entry ids: it compares the SQL totals of every counted line, which also come back as totalDebit and totalCredit.

## internal/coa {#coa}

### internal/store/migrations/0005_accounts.sql · accounts
- refers-to: internal/store/migrations/0005_accounts.sql :: accounts
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Columns exactly as the Phase 4 contract gives them, because the journal, posting and reports slices read this table. The only addition is `accounts_parent` on parent_id for the tree and the parent checks. There is no ON DELETE: accounts are never deleted.

### internal/coa/account.go · cleanCode, cleanCurrency
- refers-to: internal/coa/account.go :: cleanCode, cleanCurrency
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Codes are 1 to 20 of letters, digits, dots and hyphens so they read safely in a URL query (`account=CODE`) and in a CSV. A blank currency becomes money.DefaultCurrency (the slice brief allowed a local "USD" constant until the money package landed; it had landed, so none was needed). Errors a person caused are 422 with a code; a taken code is 409 code_taken.

### internal/coa/read.go · Resolve, Tree
- refers-to: internal/coa/read.go :: Resolve, Tree, reader
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Every read takes a store.Querier so callers can read inside their own transaction; nil means the reader pool. Resolve is ByCode with a missing code turned into 422 unknown_account, for packages that take a code in a request body; it does not judge active or group, which is the posting checks' job. Tree keeps the List order (by code) at every level; an account whose parent is missing from the list becomes a root.

### internal/coa/update.go · Update
- refers-to: internal/coa/update.go :: Update
- kind: rationale
- logged: v0.4.0 · 2026-11-27

There is no delete at all: an account with posted lines must stay, and refusing delete only when lines exist would make the answer depend on history. Deactivating is the way out; posting refuses an inactive account. Type, parent, group flag and currency do not change after create, so balances already posted never change meaning.

### internal/coa/starter.json · the starter chart
- refers-to: internal/coa/starter.json :: whole file
- kind: warning-context
- logged: v0.4.0 · 2026-11-27

Written for this slice as a generic chart for a small trading company, parents before children. A default the owner has not yet reviewed. Accumulated depreciation sits as an asset (a contra account with a credit balance) because the type list has no contra type.

### internal/coa/module.go · routes
- refers-to: internal/coa/module.go :: Mount, create, update, starter
- kind: explainer
- logged: v0.4.0 · 2026-11-27

GET needs reports.read; every change needs ledger.post. Each change runs in one transaction on the writer with its audit row: account.create, account.update (detail holds name and active as [before, after]), account.starter (only when something was created). A second starter call answers `{"created":0}` with 200 and writes no audit row. Mounted by one hand-edited line in internal/server/server.go, committed by the orchestrator.

## internal/receivables {#receivables}

### internal/receivables/sql.go · baseCTE, liveCTE
- refers-to: internal/receivables/sql.go :: baseCTE (inv, pay), liveCTE (live_inv, live_pay, alloc, open_inv, open_pay)
- kind: rationale
- logged: v0.5.0 · 2026-11-27

The selling tables (0009 customers, 0011 sales_docs, 0012 payments and payment_allocations) are read with SQL here against the Phase 5 contract; no selling package is imported. An invoice is a sales_docs row of kind invoice; a document or payment counts as of day D when it was posted or later cancelled, its own date is on or before D, and it was not yet cancelled on D. The cancel day is the entry_date of the reversal of its journal entry (the same day the ledger sees), and only when no journal entry is linked, the UTC day of cancelled_at. So a cancelled invoice still counts in an ageing as of a day before its cancellation, and the customer side ties to the receivable accounts on every day, not only today. An allocation counts when both its payment and its invoice count on D and it was made by the end of D in US Eastern (created_at is Unix milliseconds); an allocation to a cancelled invoice therefore drops out and the payment's remainder grows back, which keeps balance = outstanding - unallocated = invoice totals - payment amounts whatever the invoice cancel step does with allocations. ?1 is the day, ?2 the allocation cut-off; every query binds both.

### internal/receivables/module.go · route, date, findCustomer
- refers-to: internal/receivables/module.go :: Module, route, date, today, endOfDayMS, findCustomer
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Same shape as internal/reports: every route is wrapped in auth.Require(reports.read) and runs on the reader pool Store.R. A date must be a real day written YYYY-MM-DD (400 bad_<key>); no date means today in US Eastern. A customer is named by its id or its code (the id wins if both match), 400 missing_customer when empty, 404 unknown_customer when unknown. allTime (9999-12-31) means every posted document whatever its date.

### internal/receivables/position.go · position
- refers-to: internal/receivables/position.go :: positionTotalsSQL, positionInvoicesSQL, positionPaymentsSQL, position
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Without asOf the position takes every posted document (allTime) and counts days past due against today in US Eastern; with asOf it is the position as of that day (liveCTE with ?1 = asOf) and days are counted to asOf: MAX(0, julianday(today) - julianday(due date)), a whole number of days. An invoice without a due date is due on its own date. Outstanding, unallocated and the balance are summed in SQL; Go only scans.

### internal/receivables/statement.go · eventsCTE, customerStatement
- refers-to: internal/receivables/statement.go :: eventsCTE, statementTotalsSQL, statementLinesSQL, customerStatement
- kind: explainer
- logged: v0.5.0 · 2026-11-27

One event stream per customer over all time: invoice (debit its total, on its date), payment (credit its amount), invoice_cancelled (credit, on the reversal date), payment_cancelled (debit, on the reversal date). Opening is the sum of events before from, closing the sum up to to, both in one query; the running balance is a window sum seeded with opening, in the order date, then the moment it happened (posted_at for an invoice or payment, cancelled_at for a cancellation), then kind, number, id. Without the moment, a payment and its invoice cancelled on the same day showed the invoice cancel first and a running balance of minus the total in between. Allocations move nothing on a statement, since they do not change what the customer owes. from defaults to the start of time, to to today in US Eastern; from after to is 400 bad_range.

### internal/receivables/ageing.go · ageingSQL, receivablesAgeing
- refers-to: internal/receivables/ageing.go :: ageingSQL, receivablesAgeing
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Days = julianday(asOf) - julianday(due date, or invoice date with by=date, B-SELL-11), whole days. Buckets: current (0 or less, not yet due), 1-30, 31-60, 61-90, over 90. Unallocated payments are their own negative column and are not netted into any bucket: a payment allocated to nothing has no due date, and putting it against the oldest bucket would hide an overdue invoice the customer has not settled. The row total is outstanding plus that negative column, the customer's balance. Column totals are window sums partitioned by currency, so two currencies are never added; Go keeps the first totals row it sees per currency. Only customers with something outstanding or unallocated appear; ?4 narrows the rows to one customer id (customer= is resolved by id or code first, so an unknown one is 404, not an empty ageing). Everything is the position as of asOf (liveCTE with ?1 = asOf).

### internal/receivables/reconcile.go · reconcileSQL, reconcile
- refers-to: internal/receivables/reconcile.go :: reconcileSQL, reconcile
- kind: explainer
- logged: v0.5.0 · 2026-11-27

B-LEDGER-05. The receivable accounts are the distinct receivable_account_id of customers. Customer side per account: invoice totals minus payment amounts that count as of asOf (equal to outstanding minus unallocated, without the allocations). Ledger side: debit minus credit of lines on that account in entries posted or cancelled with entry_date on or before asOf, exactly as internal/reports counts them. One row per account plus totals as window sums; agrees only when every row and the total differ by zero. A manual journal entry on a receivable account shows up as a difference, by design.

### internal/cli/receivables.go · receivablesVerbs
- refers-to: internal/cli/receivables.go :: receivablesVerbs, objectOf, receivablesCustomer, receivablesStatement, receivablesAgeing, receivablesReconcile
- refers-to: internal/cli/cli.go :: groups (the receivables line)
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Four read-only verbs over the four routes; CODE may be a customer code or id, the server resolves it. Table mode formats every amount with money.Format in the customer's currency (ageing rows and totals in their own currency); reconcile's grand total uses --currency, default USD, since the accounts could differ. JSON mode prints the answer unchanged.

## internal/posting {#posting}

### internal/store/migrations/0008_numbering.sql · number_series
- refers-to: internal/store/migrations/0008_numbering.sql :: number_series, number_series_step, number_series_no_delete
- kind: rationale
- logged: v0.4.0 · 2026-11-27

B-DOC-07, B-DOC-08, B-DOC-10. One row per (prefix, fiscal year); `last_value` is the last number given. The step trigger lets an UPDATE only add exactly one and change nothing else, the no-delete trigger keeps a series forever, so a number is never skipped or reused. Gapless because the number is taken inside the posting transaction on the single writer connection (`_txlock=immediate`): a refused or failed posting rolls the step back with everything else. `label` is the first four characters of the fiscal year's start_date; UNIQUE (prefix, label) means two fiscal years that start in the same calendar year cannot both get a series (the second posting fails with a constraint error). Accepted for now: a fiscal year is normally twelve months.

## internal/journal {#journal}

### internal/store/migrations/0007_journal.sql · tables and refusing triggers
- refers-to: internal/store/migrations/0007_journal.sql :: journal_entries, journal_lines, journal_lines_no_update, journal_lines_no_delete, journal_lines_no_insert, journal_entries_no_delete, journal_entries_posted_frozen, journal_entries_cancelled_frozen
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Columns exactly as the Phase 4 contract, plus indexes: (entry_date, id), (status, entry_date, id), UNIQUE (entry_id, line_no), (account_id). B-DOC-03 and B-DOC-04 are enforced by the database, in the style of 0004_audit.sql (`RAISE(ABORT, ...)`), so a bug in any Go package cannot edit the books. A draft is free. A line can be inserted only while its entry is a draft; the reversal a cancel writes is inserted as a draft with its lines and then posted, so it needs no exception. The posting UPDATE (draft to posted) is not restricted by a trigger. The only UPDATE a posted entry takes is `status = 'cancelled'` together with a non-null `reversed_by_id` (previously null), every other column unchanged (compared with `IS` so NULLs match). A cancelled entry takes no UPDATE at all.

### internal/journal/entry.go · Entry, Line, DraftInput, Amount
- refers-to: internal/journal/entry.go :: Amount, ValidDate, Currency
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Amounts arrive as `json.RawMessage` so a float (`1.5`, `1e2`) or a string (`"100"`) is refused with 400 bad_amount naming the line, instead of being silently truncated or failing inside the generic decoder. null or absent reads as 0. Nullable columns (number, period_id, reverses_id, reversed_by_id, posted_by, posted_at) read as "" or 0 in JSON. Currency is upper-cased, defaults to money.DefaultCurrency and must be one money.Exponent knows. DraftInput fields are pointers so PATCH can tell absent from empty.

### internal/journal/draft.go and read.go · Create, Update, Delete, Get
- refers-to: internal/journal/draft.go :: resolveLines, draftStatus, Create, Update, Delete; internal/journal/read.go :: Get, entryCols
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Functions take a store.Querier so the module runs them inside one `Store.Tx` on the writer together with the audit row. A draft may hold one line and may hold zero-amount lines or inactive or group accounts; posting refuses those (contract). An unknown account code answers 422 unknown_account. A non-draft answers 409 not_draft before any SQL touches it, so the triggers are a backstop and not the normal path. Update with `lines` deletes and reinserts every line, numbered 1..n. period_id and number stay NULL in a draft; posting sets them.

### internal/journal/list.go · ParseFilter, List
- refers-to: internal/journal/list.go :: ParseFilter, List
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Newest first by (entry_date, created_at, id) descending, keyset paging with a row-value comparison. The cursor reuses httpx.Cursor: `At` is created_at, `ID` is `date|id`. One extra row is read to know whether a next page exists. Lines are not returned in the list; totals and lineCount are.

### internal/journal/module.go · Mount
- refers-to: internal/journal/module.go :: Module, Mount
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Mounted in internal/server/server.go as `journal.Module(accounts)`. Reads (`GET /api/journal`, `GET /api/journal/{id}`) need reports.read and run on `Store.R`. Writes (`POST /api/journal`, `PATCH` and `DELETE /api/journal/{id}`) need ledger.draft and run in one `Store.Tx` that also writes the audit row (journal.draft_create, journal.draft_update, journal.draft_delete), so a failed audit write undoes the change. DELETE answers 204. `/post` and `/cancel` under the same prefix belong to internal/posting.

### internal/posting/refusal.go · refuse, IsRefusal
- refers-to: internal/posting/refusal.go :: refuse, IsRefusal
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Every check refusal is an `httpx.APIError` with status 422 and a plain code, so the route answers `{"error":{"code","message"}}` with no mapping table. IsRefusal is how the route tells a check refusal (recorded as an audit `refused` row) from a 404, 400 or an internal error.

### internal/posting/number.go · nextNumber
- refers-to: internal/posting/number.go :: nextNumber, JournalPrefix
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Takes the tx, never the pool, so it can only run inside the posting transaction. One upsert with RETURNING: the first posting of a year creates the series at 1, later ones step it by one (the 0008 trigger allows exactly that). The fiscal year comes from the period the entry falls in, so the reversal of a cancelled entry takes its number from its own date's year. Format `JE-<label>-<6 digits>`; past 999999 the counter just gets wider.

### internal/posting/load.go · loadEntry, periodFor
- refers-to: internal/posting/load.go :: Entry, loadEntry, periodFor, periodByID
- kind: rationale
- logged: v0.4.0 · 2026-11-27

The journal, fiscal and accounts packages are written in parallel, so this package reads `journal_entries`, `journal_lines`, `periods`, `fiscal_years` and `accounts` with its own SQL against the Phase 4 contract and imports none of them. Entry is this package's JSON for the answer of post and cancel; nullable columns are pointers so JSON shows null. periodFor compares `YYYY-MM-DD` text, which orders like dates; periods of a year do not overlap, and a date in no period returns nil (no error) for checkInPeriod to refuse.

### internal/posting/checks.go · entry-shape checks
- refers-to: internal/posting/checks.go :: checkDraft, checkLineCount, checkSides, totals, checkBalanced, checkNonZero
- kind: explainer
- logged: v0.4.0 · 2026-11-27

One function per check, one code each: not_draft, too_few_lines, line_sides (a line with both sides or neither), unbalanced (B-LEDGER-02: the message states both totals and the difference in minor units, since internal/money is another slice's half-written package), zero_total. `totals` refuses total_too_large before an int64 sum could wrap. The journal table's CHECK already forbids a line with both sides; checkSides also catches a line of zero on both.

### internal/posting/accounts.go · account checks
- refers-to: internal/posting/accounts.go :: loadAccount, checkAccountExists, checkAccountActive, checkAccountNotGroup, checkAccountCurrency, checkAccounts
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Codes account_missing, account_inactive, account_is_group, currency_mismatch (the owner decision: one currency per entry, every line's account must carry it). Messages name the line number and the account code. Run line by line in that order, so the first failing line decides the refusal.

### internal/posting/periods.go · period checks, checkEntry
- refers-to: internal/posting/periods.go :: checkInPeriod, checkPeriodOpen, checkEntry
- kind: explainer
- logged: v0.4.0 · 2026-11-27

no_period (B-PERIOD-01: a date outside every fiscal year has no period) and period_locked (B-PERIOD-02, the message names the period). checkEntry is the single order every posting uses: shape checks, then accounts, then period; it returns the period so the caller can store `period_id` and take the number from that period's fiscal year.

### internal/posting/post.go · Post, postInTx, refused
- refers-to: internal/posting/post.go :: Service, Actor, record, refused, postInTx, Post
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Post is one `store.Tx` on the writer connection (`_txlock=immediate`, one open connection): load, checkEntry, nextNumber, one UPDATE (status, number, period_id, posted_by, posted_at), reload, audit row `journal.post` written in the same tx through `audit.Log.Record(ctx, tx, ...)`. Any error rolls all of it back, the series step included. A check refusal is recorded only after the rollback, on the writer pool (the tx is closed by then, so there is no wait on the one connection), as `journal.post` with outcome refused and detail {code, message}; that row is the only thing a refusal leaves. Actor carries the audit actor and the peer address so Post can be called without an http.Request; `posted_by` is the actor id (the user id, or the app token id). The UPDATE is the draft-to-posted step that 0007's triggers leave free.

### internal/posting/cancel.go · Cancel, writeReversal
- refers-to: internal/posting/cancel.go :: Today, ValidDate, checkCancellable, checkOriginalPeriodOpen, writeReversal, Cancel
- kind: rationale
- logged: v0.4.0 · 2026-11-27

B-DOC-05 and B-PERIOD-03. One tx: checkCancellable (already_cancelled, not_posted, is_reversal), checkOriginalPeriodOpen (period_locked when the original's period has been locked since), then the reversal is inserted as a draft with `reverses_id`, its lines copied with debit and credit swapped (0007 only lets lines into a draft), then postInTx runs every posting check on it and gives it its own number from its own date's fiscal year, then the original gets the one UPDATE 0007 allows on a posted entry: status cancelled with reversed_by_id. Audit `journal.cancel` on the original, in the same tx, with both numbers. The date defaults to today in US Eastern (tzdata is embedded by cmd/formledger); a bad date is 400 bad_date before any tx. Because the reversal passes every posting check, an account deactivated or made a group since the original posted blocks the cancel until it is reactivated. B-DOC-09 (dependent documents) has nothing to check yet: no document links to a journal entry in this phase.

### internal/posting/compose.go · PostNew, ReverseIn
- refers-to: internal/posting/compose.go :: NewEntry, NewLine, PostNew, ReverseIn
- kind: rationale
- logged: v0.5.0 · 2026-11-27

The two seams the selling chain posts through, both inside the caller's `*sql.Tx` so a document's own UPDATE, its number and its audit row commit or roll back with the journal entry. PostNew inserts a draft (created_by is the actor id), its lines numbered 1..n in the order given, then runs the same postInTx a hand-made entry goes through, so it passes exactly the same checks and takes the next JE number; it answers the posted entry. A bad date is 400 bad_date; an empty currency means money.DefaultCurrency. ReverseIn is Cancel's body without the tx and without the audit row: checkCancellable, checkOriginalPeriodOpen, writeReversal, postInTx, the cancel UPDATE; it answers the posted reversal. Neither writes a journal audit row: the calling document writes its own (invoice.post, invoice.cancel). Refusals come back as the ledger's own 422 or 409 error so the caller can pass the code on unchanged. Since v0.5.0 Cancel is a Store.Tx around ReverseIn plus the reload of the original and the `journal.cancel` audit row, so the hand-made and the document paths share one body.

### internal/posting/module.go · Mount
- refers-to: internal/posting/module.go :: Module, actor, cancelBody, Mount
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Shape of internal/auditapi. Both routes go through `auth.Require(ledger.post)`, so a missing right is a 401 or 403 with an `access.refused` row written by auth. Post answers the posted entry, cancel answers {entry, reversal}; both use this package's Entry JSON, which the journal slice's `GET /api/journal/{id}` may shape differently (to align). The cancel body is optional: an empty body means today and the default memo. Mounted by one line in internal/server/server.go (plus its import), left for the orchestrator to commit.

---

## internal/fiscal {#fiscal}

### internal/store/migrations/0006_fiscal.sql · tables and triggers
- refers-to: internal/store/migrations/0006_fiscal.sql :: fiscal_years, periods, fiscal_years_no_overlap, periods_inside_year, periods_no_overlap, *_no_date_change
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Columns exactly as the Phase 4 contract. SQLite can express the overlap rule, so the database enforces it: BEFORE INSERT triggers RAISE(ABORT) on a year overlapping another year, a period outside its year, or a period overlapping another of its year. Text comparison of `YYYY-MM-DD` is date order, which the GLOB checks protect. Date changes after insert are refused so the triggers need no UPDATE twins. The status CHECK ties locked_by and locked_at to `locked`. The GLOB does not catch 2026-02-30; the service's ParseDate does.

### internal/fiscal/year.go · CreateYear
- refers-to: internal/fiscal/year.go :: CreateYear
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Checks run in the service first so a person gets a named error (bad_date, bad_range, too_long, name_taken, year_overlap naming the other year); the triggers are the backstop. "At most 18 months" means end <= start + 18 months - 1 day. Periods are cut by `months` in fiscal.go: one per calendar month touched, first and last clipped, named by the start's YYYY-MM. Two years that share a month (one ends mid-month) both get a period of that name; periods are addressed by id.

### internal/fiscal/period.go · PeriodFor, RequireOpen
- refers-to: internal/fiscal/period.go :: ErrNoPeriod, PeriodFor, RequireOpen
- kind: explainer
- logged: v0.4.0 · 2026-11-27

For the posting package. Both take a store.Querier so they run inside the posting transaction. ErrNoPeriod is a single *httpx.APIError (422 no_period), so errors.Is works; a locked period answers 409 period_locked with data {period, periodId}.

### internal/fiscal/lock.go · Lock, Unlock
- refers-to: internal/fiscal/lock.go :: Lock, Unlock
- kind: rationale
- logged: v0.4.0 · 2026-11-27

Decision (to confirm with the owner): the lock runs through a year in order. Lock refuses while an earlier period of the same year is open (earlier_open, lists them); Unlock refuses while a later period of the same year is locked (later_locked, lists them). The locked periods of a year are therefore always an unbroken run from its first period. Years do not chain. Unlock returns the period as it was so the audit row keeps the removed lock.

### internal/fiscal/module.go · routes
- refers-to: internal/fiscal/module.go :: Module, Mount, createYear, lock, unlock
- kind: explainer
- logged: v0.4.0 · 2026-11-27

Reads behind reports.read on Store.R; create, lock and unlock behind ledger.post (owner, accountant). Each change and its audit row (fiscal.year_create, period.lock, period.unlock) share one store.Tx on the writer. Mounted by one line in internal/server/server.go: `fiscal.Module(accounts)`.

## internal/invoicing {#invoicing}

### internal/invoicing/load.go · Doc, loadDoc, Outstanding
- refers-to: internal/invoicing/load.go :: Doc, Line, loadDoc, loadInvoice, hasTable, allocated, Outstanding
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Reads sales_docs and sales_lines with SQL against the Phase 5 contract; the sales documents package is not imported. Outstanding is the one definition the payments and receivables slices mirror in SQL: a cancelled invoice owes 0, any other invoice owes total minus the sum of payment_allocations whose payment is posted. payments and payment_allocations belong to another slice, so allocated asks sqlite_master first and counts nothing when either table is missing. A document that is not an invoice answers 404 invoice_not_found.

### internal/invoicing/make.go · Service, Make
- refers-to: internal/invoicing/make.go :: Service, refuse, record, refused, addDays, Make
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Make is one Store.Tx: the source must be an order with status posted (a confirmed order, 422 not_confirmed_order); an order that already has an invoice that is not cancelled is refused with 422 already_invoiced, because this phase has no part-invoicing. The invoice is a draft with source_id, the order's currency, customer, memo and stored totals, and its lines copied row for row (amounts are not recomputed, so the invoice says exactly what the order said). The date defaults to today in US Eastern; due_date is the date plus the customer's payment_terms_days. Audit `invoice.make` on the new invoice in the same tx; a refusal (422 or 409) is recorded after the rollback on the order id, the way internal/posting records its own.

### internal/invoicing/post.go · Post, ledgerLines, checkPostable
- refers-to: internal/invoicing/post.go :: loadCustomer, sums, ledgerLines, checkPostable, Post
- kind: rationale
- logged: v0.5.0 · 2026-11-27

One Store.Tx: checkPostable (409 not_draft; 422 no_lines, not_positive, customer_inactive, currency_mismatch), then series.Next(SI, the invoice date), then the journal entry through posting.PostNew, then the one UPDATE the 0011 triggers allow (status posted, number, journal_entry_id, posted_by, posted_at), then audit `invoice.post`. The number is taken before the entry so the entry memo can name it; because both run in the same tx, any ledger refusal (period_locked, no_period, inactive_account and the rest) rolls back the SI step too and comes back with the ledger's own code. Lines: one debit of the stored total to the customer's receivable account, then one credit per income account (sum of line subtotals) and one per tax payable account (sum of line tax), each in the order first seen on the lines, zero sums left out. The stored total is not recomputed: if it disagrees with the lines the entry does not balance and the ledger refuses it as unbalanced. A line with tax and no tax rate is 422 tax_without_rate.

### internal/invoicing/cancel.go · Cancel
- refers-to: internal/invoicing/cancel.go :: checkCancellable, Cancel
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Decision for the owner, to confirm: an invoice with allocations from posted payments is refused with 422 has_allocations; it is never cancelled around them, so no payment is left pointing at a cancelled invoice. The path that restores every balance is cancel the payment (its reversal takes the receivable back up), then cancel the invoice. One Store.Tx: 409 already_cancelled or not_posted, the allocation check, posting.ReverseIn on journal_entry_id (memo "Cancellation of invoice SI-..." unless one is given, date default today), then the one UPDATE 0011 allows (status cancelled, cancelled_by, cancelled_at), then audit `invoice.cancel` with both entry numbers. A locked period refuses with the ledger's own period_locked and leaves the invoice posted.

### internal/invoicing/module.go · Mount, Get
- refers-to: internal/invoicing/module.go :: Module, actor, optional, View, Get, Mount
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Shape of internal/posting/module.go. `GET /api/sales/invoices/{id}` needs reports.read and reads on Store.R: the invoice, `outstanding` and `journalEntryNumber`. `POST /api/sales/docs/{id}/make-invoice` needs sales.draft (body optional {date}) and answers 201. `POST /api/sales/invoices/{id}/post` and `/cancel` (body optional {date, memo}) need sales.post; cancel answers {invoice, reversal}. Mounted by one line in internal/server/server.go, left for the orchestrator to commit.

## internal/billing {#billing}

Purchase invoices, the mirror of internal/invoicing on purchase_docs (kind invoice). Reaches suppliers, purchase_docs, purchase_lines, payments_made and payment_made_allocations by SQL only; the one new package it imports is internal/stock (IsStocked).

### internal/billing/load.go · Doc, loadDoc, loadInvoice
- refers-to: internal/billing/load.go :: Line, Doc, loadDoc, loadInvoice
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Written after internal/invoicing/load.go: customer becomes supplier, income_account_id becomes expense_account_id, and the purchase columns warehouse_id and supplier_ref are read. A missing id is 404 doc_not_found; a purchase document that is not an invoice is 404 invoice_not_found.

### internal/billing/outstanding.go · Outstanding, allocated
- refers-to: internal/billing/outstanding.go :: hasTable, allocated, Outstanding
- kind: rationale
- logged: v0.6.0 · 2026-11-27

A cancelled purchase invoice owes zero; any other owes its total minus payment_made_allocations joined to payments_made with status posted. The payments-made tables are asked for in sqlite_master first, so the package works on a database where 0016 has not run.

### internal/billing/service.go · Service, refuse, record, refused
- refers-to: internal/billing/service.go :: Service, New, refuse, record, refused, addDays
- kind: explainer
- logged: v0.6.0 · 2026-11-27

The helpers of internal/invoicing/make.go, split into their own file. Audit rows use object kind purchase_doc and actions bill.make, bill.post, bill.cancel. A refusal (422, or a 409 state conflict) is recorded with outcome refused after the rollback, so a refused post leaves only that row.

### internal/billing/dupref.go · checkSupplierRef
- refers-to: internal/billing/dupref.go :: checkSupplierRef
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Paying one bill twice is the commonest mistake on the buying side, so the same supplier and the same non-empty supplier_ref on two purchase invoices that are not cancelled is refused with 422 duplicate_supplier_ref. Checked when an invoice is made and again when it is posted (a draft's reference may be changed by the drafts route in between); an empty reference is never compared. The check is in code, not a unique index, because the migration belongs to the purchase documents slice and a cancelled invoice must free its reference.

### internal/billing/make.go · Make
- refers-to: internal/billing/make.go :: Make
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Written after internal/invoicing/make.go. One Store.Tx: the source must be a purchase order with status posted (422 not_confirmed_order); an order that already has an invoice that is not cancelled is refused with 422 already_invoiced (no part-invoicing in this phase). The draft invoice carries source_id, the order's supplier, currency, warehouse, memo and stored totals, the trimmed supplier reference, and the order's lines copied row for row with their stored amounts. Date defaults to today in US Eastern; due_date is the date plus the supplier's payment_terms_days.

### internal/billing/grni.go · grniCode, grniAccount
- refers-to: internal/billing/grni.go :: GRNISetting, GRNIDefault, grniCode, grniAccount
- kind: rationale
- logged: v0.6.0 · 2026-11-27

The goods received not invoiced account is found by code from the setting purchasing.grni_account, default 2140, read through internal/settings (a fresh settings.New per post, since no settings service is wired into the server yet, and the key is not secret so no box is needed). The same key and default as the goods receipt slice, without importing it. A code missing from the chart is refused with 422 grni_account_missing before anything is written.

### internal/billing/post.go · Post, ledgerLines, checkPostable
- refers-to: internal/billing/post.go :: InvoicePrefix, loadSupplier, sums, ledgerLines, checkPostable, Post
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Written after internal/invoicing/post.go with the sides swapped. Checks: draft (409 not_draft), at least one line (no_lines), total above zero (not_positive), active supplier (supplier_inactive), supplier's currency (currency_mismatch), and the supplier reference again. Number from series.Next with prefix PI. Lines: for a line whose item stock.IsStocked says is stocked, debit goods received not invoiced with its subtotal; for any other line, debit its expense_account_id with its subtotal; debit each tax rate's account (tax_rates.payable_account_id, the only account a tax rate has) with its summed tax; credit the supplier's payable_account_id with the total; sums of zero dropped. Memo names the number, the supplier and their reference. posting.PostNew runs every ledger check in the same tx, so a ledger refusal rolls back the PI number too. The status step is the one the purchase_docs_draft_step trigger allows: status, number, journal_entry_id, posted_by, posted_at.

### internal/billing/cancel.go · Cancel
- refers-to: internal/billing/cancel.go :: checkCancellable, Cancel
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied with cp from internal/invoicing/cancel.go and edited by hand: package name, messages, table purchase_docs, audit action bill.cancel. Refused with 422 has_allocations while posted payments made are allocated to it (allocated reads payment_made_allocations joined to payments_made only when sqlite_master has both). Otherwise posting.ReverseIn and the posted-to-cancelled step that purchase_docs_posted_frozen allows (status, cancelled_by, cancelled_at).

### internal/billing/view.go · View, Get
- refers-to: internal/billing/view.go :: View, Get
- kind: explainer
- logged: v0.6.0 · 2026-11-27

The read behind GET /api/purchase/invoices/{id}, on Store.R: the invoice with its lines, `outstanding`, and `journalEntryNumber` once posted. Moved out of the donor's module.go into its own file.

### internal/billing/module.go · Module, Mount
- refers-to: internal/billing/module.go :: Module, actor, dateBody, optional, Mount
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied with cp from internal/invoicing/module.go and edited by hand. `GET /api/purchase/invoices/{id}` needs reports.read. `POST /api/purchase/docs/{id}/make-invoice` (body optional {supplierRef, date}) needs purchase.draft and answers 201. `POST /api/purchase/invoices/{id}/post` and `/cancel` (body optional {date, memo}) need purchase.post; cancel answers {invoice, reversal}. Mounted by one line in internal/server/server.go, left for the orchestrator to commit.

## internal/customers {#customers}

### internal/store/migrations/0009_customers.sql · customers
- refers-to: internal/store/migrations/0009_customers.sql :: customers, customers_receivable_insert, customers_receivable_update
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Columns exactly as the Phase 5 contract; five other slices read this table by SQL. SQLite can express the receivable rule at insert time, so the database enforces it: a BEFORE INSERT trigger and a BEFORE UPDATE OF receivable_account_id twin RAISE(ABORT) unless the account exists, is type asset and is_group 0. The service checks the same first so a person gets a named 422; the triggers are the backstop. Indexes: name for the search, (active, code) for the filtered list, receivable_account_id for later ledger joins.

### internal/customers/customer.go · Customer, field checks
- refers-to: internal/customers/customer.go :: Customer, Service, cleanCode, cleanName, cleanCurrency, cleanTerms, cleanText, cleanEmail
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Code and name rules copied from internal/coa/account.go so customers and accounts read alike (1 to 20 letters, digits, dots, hyphens; name 1 to 120). Currency must satisfy money.Known; empty means money.DefaultCurrency. Terms 0 to 365 days, default 30 as in the table. Email, phone, address and tax id are free text up to 500 characters; an email, when given, must parse as one bare address (net/mail) so later mail features do not meet display names.

### internal/customers/read.go · Get, ByCode, Resolve, List
- refers-to: internal/customers/read.go :: Get, ByCode, Resolve, ParseFilter, List
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Resolve(ctx, q, codeOrID) is the seam for the later selling slices: code first, then id; an unknown one is 422 unknown_customer (a bad reference in a body), while Get and ByCode answer 404 customer_not_found. q nil reads from Store.R; pass the tx to read inside a transaction. List orders by code, which is unique, so the keyset cursor is just the last code (httpx.Cursor.ID). `q` matches code or name with LIKE, % and _ escaped; SQLite LIKE is case-insensitive for ASCII only.

### internal/customers/receivable.go · receivable, checkReceivable
- refers-to: internal/customers/receivable.go :: accountByCode, checkReceivable, receivable
- kind: rationale
- logged: v0.5.0 · 2026-11-27

A receivable account must be asset, not a group, active, and in the customer's currency (posting refuses a line whose account has another currency, so a mismatch would only fail later at invoice time). The default, when no code is given: the active, non-group asset account in the customer's currency whose name contains "receivable" (case-insensitive), lowest code first. In the starter chart that is 1200 Accounts receivable. None found is 422 receivable_required. The account is read by SQL rather than through coa so the check can run inside the caller's tx with the currency rule in one place.

### internal/customers/create.go · Create
- refers-to: internal/customers/create.go :: NewCustomer, Create
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Order of checks: fields, then 409 code_taken, then the receivable account (which needs the currency). PaymentTermsDays is a pointer so an explicit 0 (due on receipt) differs from absent (30). The insert trigger is the backstop for the asset and group rule.

### internal/customers/documents.go · HasDocuments
- refers-to: internal/customers/documents.go :: documentTables, HasDocuments
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Customers land before the document slices (sales_docs in 0011, payments in 0012), so each table is first looked up in sqlite_master and skipped while it does not exist; no import of those packages. The table names come from a fixed list, never from input, so the string concatenation is safe. Any row counts, whatever its status: a cancelled invoice still posted to the old receivable account.

### internal/customers/update.go · Update, Changes
- refers-to: internal/customers/update.go :: Patch, Update, Changes
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Every field is a pointer; absent means unchanged. No delete: active false is the deactivation, and reactivation is active true. A currency or receivable change runs HasDocuments first and answers 422 customer_has_documents; re-sending the current values is not a change. A new currency without a new account re-checks the current account against it. Changes returns only fields that moved, each as [before, after], for the customer.update audit row.

### internal/customers/module.go · routes
- refers-to: internal/customers/module.go :: Module, Mount, list, get, create, update
- kind: explainer
- logged: v0.5.0 · 2026-11-27

GET /api/customers and /api/customers/{id} behind reports.read on Store.R; POST and PATCH behind sales.draft (owner, accountant, sales). Each change and its audit row (customer.create with the stored fields, customer.update with Changes) share one store.Tx on the writer. The list answers {customers, next}; next is empty on the last page. Mounted by one line in internal/server/server.go: `customers.Module(st, accounts)`.

### internal/cli/customers.go · customers verbs
- refers-to: internal/cli/customers.go :: customerVerbs, customerFlags.body, customerID, patchCustomer
- kind: explainer
- logged: v0.5.0 · 2026-11-27

`formledger cli customers list|add|show|update|deactivate`, hooked by one line in groups() in cli.go. A verb sends only the flags a person typed (flag.Visit), so `update --terms 0` sends 0 and an absent flag leaves the field alone. CODE is turned into an id by GET /api/customers?q=CODE and an exact code match, since the routes take ids. `update --activate` is the only way back from deactivate; there is no delete.

## internal/salesflow {#salesflow}

### internal/salesflow/doc.go · Doc, Line, loadDoc, loadHead
- refers-to: internal/salesflow/doc.go :: loadDoc
- kind: rationale
- logged: v0.5.0 · 2026-11-27

The life of quotes and orders (L4). `sales_docs` and `sales_lines` belong to internal/sales (L3); this package reads and writes them by SQL against the Phase 5 contract and never imports internal/sales, so the two slices could be built at once. The JSON shape follows the contract's column names in camelCase. `loadHead` reads only the header row, for chain walks and dependency checks.

### internal/salesflow/refusal.go · codes, refuse
- refers-to: internal/salesflow/refusal.go :: Code* constants
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Every business refusal is a 422 with its own code, listed as constants so the doc page and the command line read one list. IsRefusal is the same test internal/posting uses: only a 422 earns a refused audit row.

### internal/salesflow/service.go · Service.run
- refers-to: internal/salesflow/service.go :: run, refused
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Each action is one `store.Tx` on the single writer connection; the success audit row is written inside it, so a failed audit write undoes the action. A refusal rolls everything back and then writes a `refused` audit row outside the transaction, as internal/posting does. Audit object kind is `sales_doc`.

### internal/salesflow/depend.go · liveMadeFrom, checkNoLiveDependent
- refers-to: internal/salesflow/depend.go :: liveMadeFrom
- kind: rationale
- logged: v0.5.0 · 2026-11-27

B-DOC-09. What depends on a quote is an order whose source_id is the quote; on an order, an invoice whose source_id is the order. A dependent counts while it is not cancelled, drafts included, so a draft invoice also blocks cancelling its order: delete the draft or cancel it first. The message names the dependent.

### internal/salesflow/cancel.go · Cancel, cancelInTx
- refers-to: internal/salesflow/cancel.go :: cancelInTx
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Only a confirmed (posted) quote or order; the UPDATE is the one the 0011 triggers allow (status to cancelled with cancelled_by and cancelled_at). Quotes and orders carry no ledger lines, so nothing is reversed. cancelInTx is shared with confirming an amendment.

### internal/salesflow/copy.go · copyDoc
- refers-to: internal/salesflow/copy.go :: copyDoc
- kind: rationale
- logged: v0.5.0 · 2026-11-27

A made order and an amendment copy the lines with their stored unit prices, tax rate ids, income accounts and computed amounts, and the header totals, never re-reading today's item prices: the customer was quoted those figures. The copy is a draft with no number and no due date; L3's PATCH can still change it.

### internal/salesflow/make.go · MakeOrder, pickDate
- refers-to: internal/salesflow/make.go :: MakeOrder
- kind: rationale
- logged: v0.5.0 · 2026-11-27

From a confirmed quote only. Dated today in US Eastern (`posting.Today`) or the date asked. A quote with an order that is not cancelled is refused `has_order` unless the caller passes `again`, so a double click or a retried request does not make two orders by accident, while a deliberate second order (a repeat delivery at the quoted price) stays possible.

### internal/salesflow/amend.go · Amend, checkAmendable, amendedToReplace
- refers-to: internal/salesflow/amend.go :: checkAmendable
- kind: rationale
- logged: v0.5.0 · 2026-11-27

B-DOC-06. A confirmed or cancelled quote or order can be amended into a new draft of the same kind with amends_id, the same source_id and the same date unless another is asked. Refused: a draft (`is_draft`), a document that already has an amendment that is not cancelled (`already_amended`), and a confirmed document something depends on (`has_order`, `has_invoice`). The owner's decision for an order that already has an invoice: amending it is refused; cancel the invoice first (L5 reverses its ledger entry), then amend. The same check runs again when the amendment is confirmed (`amended_has_dependent`), because an invoice can be made from the order in between. Unlike B-DOC-06's wording the amendment gets its number when it is confirmed, from the contract's SQ or SO series, so drafts never use a number.

### internal/salesflow/confirm.go · Confirm, confirmInTx
- refers-to: internal/salesflow/confirm.go :: confirmInTx
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Checks in order: quote or order (`wrong_kind`), a draft (`not_draft`), at least one line (`no_lines`), each line's subtotal plus tax equals its total and the header totals equal the sums (`totals_mismatch`), the customer exists and is active (`customer_inactive`) with the document's currency (`currency_mismatch`), the date in a fiscal year (`no_fiscal_year`, checked here so the message names the document; series.Next refuses the same). The number comes from `series.Next` (SQ or SO, label empty so the series takes the fiscal year's first four characters) inside the same transaction, so a refusal never uses a number. Confirming an amendment cancels the amended document in the same transaction when that one is still confirmed; nothing is written to the ledger.

### internal/salesflow/chain.go · Chain, walkBefore, walkAfter
- refers-to: internal/salesflow/chain.go :: Chain
- kind: explainer
- logged: v0.5.0 · 2026-11-27

B-SELL-01 (the source shows what was made from it). Read on `Store.R`. `before` walks up source_id (`source`) and amends_id (`amended`) transitively; `after` walks down every document whose source_id (`made`) or amends_id (`amendment`) is a document already reached, so a quote's chain holds its orders, their amendments and the invoices made from any of them. `of` names the document each row hangs from. Invoices are included, so the chain works for any sales document; payments are not, since they live in L6's tables. A `seen` set and a 200-row cap stop any cycle or runaway.

### internal/salesflow/module.go · Module, Mount, act
- refers-to: internal/salesflow/module.go :: Mount
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Routes under `/api/sales/docs/{id}/`: `confirm`, `cancel`, `make-order` (`{date?}`, `?again=1`), `amend` (`{date?}`) behind sales.draft, since quotes and orders carry no ledger lines; `chain` behind reports.read on the reader pool. Each answers the document it changed or made, with lines. Refusals are 422 with their code. Mounted by one line in internal/server/server.go: `salesflow.Module(st, accounts)`.

### internal/cli/salesflow.go · salesFlowVerbs
- refers-to: internal/cli/salesflow.go :: salesFlowVerbs, salesChain
- kind: explainer
- logged: v0.5.0 · 2026-11-27

`sales confirm|cancel|make-order|amend|chain ID`. The `sales` group belongs to the sales documents slice (internal/cli/sales.go); Run takes the first group of a name, so these verbs join it in cli.go as `append(salesVerbs(), salesFlowVerbs()...)` instead of a second `sales` group. `--again` sends `?again=1`. The chain table prints the documents before, then this one, then those after, each list oldest first as the server sorts it by createdAt.

---

## internal/payments {#payments}

### internal/store/migrations/0012_payments.sql · tables
- refers-to: internal/store/migrations/0012_payments.sql :: payments, payment_allocations
- kind: explainer
- logged: v0.5.0 · 2026-11-27

The two tables exactly as the Phase 5 contract gives them, plus indexes by customer, by status and by invoice. An invoice's outstanding amount is its total minus the allocations whose payment is posted; allocations of a cancelled payment stay as history and stop counting.

Triggers: an allocation is inserted into a draft, or into a posted payment while the sum of its allocations stays within its amount (the post and allocate steps check first and name the refusal; the trigger is the backstop). Allocations change or go only while the payment is a draft. Decision (to confirm with the owner): a posted payment's allocations are never removed and there is no unallocate action; a wrong allocation is corrected by cancelling the payment and entering it again. A draft leaves draft only as posted with number, journal entry, poster and time; a posted payment changes only to cancelled with cancelled_by and cancelled_at; a cancelled one never changes.

### internal/payments/payment.go · Payment, Allocation, Get
- refers-to: internal/payments/payment.go :: Payment, Allocation, scanPayment, Get
- kind: explainer
- logged: v0.5.0 · 2026-11-27

A payment joins its customer code and deposit account code; allocated is the sum of all its allocations and unallocated is amount minus that. Refusals by a business rule are 422 with their code (refuse); malformed input is 400 (bad).

### internal/payments/reads.go · PaymentAllocations, InvoiceAllocations, Unallocated, Outstanding
- refers-to: internal/payments/reads.go :: queryAllocations, PaymentAllocations, InvoiceAllocations, Unallocated, Outstanding
- kind: explainer
- logged: v0.5.0 · 2026-11-27

The reads the receivables slice mirrors in its own SQL. Outstanding is the invoice total minus allocations whose payment is posted; InvoiceAllocations lists every allocation with its payment's status so a cancelled one is visible but marked.

### internal/payments/draft.go · Create, Replace, Delete
- refers-to: internal/payments/draft.go :: DraftInput, checkDraft, depositAccount, Create, Replace, Delete
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Customer by code (unknown_customer, inactive_customer); the payment's currency is always the customer's. Amount goes through journal.Amount so only a JSON integer is taken, then must be positive. Deposit account rule: the code given, else DefaultDepositCode 1120 (the starter chart's "Bank account"); it must exist, be an asset, not a group, active, and in the payment's currency (bad_deposit_account, inactive_account, currency_mismatch, deposit_required when 1120 is missing). PATCH replaces the whole draft. Delete answers the payment as it was so the audit row keeps it.

### internal/payments/list.go · ParseFilter, List
- refers-to: internal/payments/list.go :: Filter, ParseFilter, List
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Same shape as journal.List: newest first by (pay_date, created_at, id), keyset cursor with ID "date|id" and At created_at, limit 1 to 200 (default 50), filters status and customer code.

### internal/payments/allocate.go · checkAllocations
- refers-to: internal/payments/allocate.go :: AllocationInput, findInvoice, checkAllocations, insertAllocations
- kind: rationale
- logged: v0.5.0 · 2026-11-27

An allocation names the invoice by id or number. Order of checks, first refusal wins: invoice_required (400), bad_amount (400, not an integer), bad_allocation_amount, unknown_invoice, not_an_invoice, invoice_not_posted, other_customer, currency_mismatch, duplicate_invoice (UNIQUE (payment_id, invoice_id) means one allocation per invoice per payment), over_outstanding, over_payment (running total including the payment's existing allocations). sales_docs is read with SQL against the contract; the sales packages are not imported.

### internal/payments/post.go · Post, Allocate, Cancel
- refers-to: internal/payments/post.go :: Post, Allocate, Cancel
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Each runs inside the caller's transaction. Post: draft only (not_draft), allocations checked, then series.Next("PR") so a refused check spends no number, then posting.PostNew (debit deposit, credit the customer's receivable account, memo "Payment PR-... from CODE"), then allocations are inserted while the payment is still a draft, then the posting step. Allocate: posted only (not_posted), same checks against the existing allocations. Cancel: posting.ReverseIn on the payment's entry (default date today US Eastern), then status cancelled; the allocations stay and stop counting because Outstanding reads posted payments only. A draft is deleted, not cancelled.

### internal/payments/module.go · routes
- refers-to: internal/payments/module.go :: Module, Mount, change, refused
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Reads behind reports.read on Store.R; drafts behind sales.draft; post, allocate and cancel behind sales.post. Each change and its audit row (payment.draft_create, payment.draft_update, payment.draft_delete, payment.post, payment.allocate, payment.cancel) share one store.Tx on the writer; a 422 refusal of post, allocate or cancel writes a refused audit row outside the rolled-back transaction, as posting does. GET /api/sales/invoices/{id}/allocations is an addition to the contract: outstanding and every allocation of one invoice. Mounted by one line in internal/server/server.go: `payments.Module(accounts)`.

### internal/cli/payments.go · payment verbs
- refers-to: internal/cli/payments.go :: paymentVerbs, paymentNew, paymentPost, paymentAllocate, paymentCancel, paymentList, paymentShow
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Amounts are decimal strings through money.Parse in the right currency: `payment new` reads the customer's currency from GET /api/customers (USD if not found), `post` and `allocate` read the payment's currency first. INVOICE:AMOUNT splits at the last colon; INVOICE is the invoice id or its number. Hooked into groups() in internal/cli/cli.go as `payment`.

---

## internal/taxrates and internal/items {#items}

### internal/store/migrations/0010_items.sql · tables
- refers-to: internal/store/migrations/0010_items.sql :: tax_rates, items
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Both tables exactly as the Phase 5 contract gives them; four other slices read them by SQL. Indexes on each foreign key, tax_rates.active, and items (active, code) for the filtered list. The 10000 ceiling on rate_bp is the service's rule, not a CHECK, so the contract's columns stay as given.

### internal/taxrates/compute.go · Compute
- refers-to: internal/taxrates/compute.go :: Compute
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Tax on one line is subtotal times rate_bp over 10000 through money.MulRate with HalfUp, per the contract default. No float anywhere: MulRate works in a 128-bit product. A rate outside 0 to 10000 answers ErrRateRange so a later package cannot pass a stray value through.

### internal/taxrates/service.go · Create, Update, Resolve
- refers-to: internal/taxrates/service.go :: parseRate, payable, inUse, Update
- kind: rationale
- logged: v0.5.0 · 2026-11-27

rateBp arrives as json.RawMessage and goes through money.MinorFromJSON, so 7.25 or "7.25" is refused with bad_rate instead of a decode error. The payable account must be a liability that is not a group (coa.Resolve, then type and is_group). A rate already on a sales line never changes (rate_in_use): a posted line keeps its tax amount, but a changed rate would make the line disagree with its tax rate row; a new rate is a new row. inUse looks for sales_lines in sqlite_master first because that table belongs to another slice and may not exist yet. Resolve refuses an inactive rate so new lines cannot pick it.

### internal/taxrates/module.go · routes
- refers-to: internal/taxrates/module.go :: Module, Mount
- kind: explainer
- logged: v0.5.0 · 2026-11-27

GET /api/tax-rates behind reports.read on Store.R; POST and PATCH behind sales.post, each change and its audit row (taxrate.create, taxrate.update with before and after) in one store.Tx. Mounted by one line in internal/server/server.go: `taxrates.Module(accounts)`.

### internal/items/item.go · income, DefaultIncome, parsePrice
- refers-to: internal/items/item.go :: income, DefaultIncome, parsePrice, taxRate
- kind: rationale
- logged: v0.5.0 · 2026-11-27

salePrice arrives as json.RawMessage through money.MinorFromJSON so 19.99 answers bad_price. The income account must be an active income account, not a group, in the item's currency. Left out, it defaults to the active non-group income account with the lowest code (4100 Sales in the starter chart): one rule a person can predict, with no special code baked in. The tax rate is resolved through taxrates.Resolve, the merged-in-this-slice package, so an inactive rate is refused.

### internal/items/read.go · List
- refers-to: internal/items/read.go :: List, Resolve
- kind: explainer
- logged: v0.5.0 · 2026-11-27

q matches lower(code) or lower(name) with LIKE, escaping % and _ so they match literally. The cursor is httpx.Cursor with an offset, as the journal list uses; one extra row is read to know whether a next page exists. Resolve is the seam for later packages and refuses inactive items.

### internal/items/write.go · Create, Update
- refers-to: internal/items/write.go :: Create, Update
- kind: rationale
- logged: v0.5.0 · 2026-11-27

No delete: an item named by a sales line must stay readable, so active false retires it. Changing the income account or price affects only lines written afterwards, because a sales line copies unit_price, tax_rate_id and income_account_id when it is written. taxRate "" in a patch clears the default. Currency is fixed at create.

### internal/items/module.go · routes
- refers-to: internal/items/module.go :: Module, Mount
- kind: explainer
- logged: v0.5.0 · 2026-11-27

Reads behind reports.read, so the sales role can list; create and update behind sales.post (owner, accountant), audit item.create and item.update in the same store.Tx. Mounted by one line in internal/server/server.go: `items.Module(accounts)`.

### internal/cli/items.go · parseRateBP
- refers-to: internal/cli/items.go :: parseRateBP, itemsAdd, itemsUpdate
- kind: rationale
- logged: v0.5.0 · 2026-11-27

A rate ending in % is split at the dot with strings.Cut; the fraction is padded to two digits, so 7.25% is 7*100+25 = 725 and 8.5% is 850, with no float. More than two decimals is a usage error. Without %, the value is whole basis points. Prices go through money.Parse with the item's currency. The helper is rateDigits because the sales verbs already declare digits in the same package. Update flags are read with flag.Visit so an empty value (for example --description "") still counts as given.

## internal/series and internal/sales {#sales}

```
internal/series/series.go        Next: PREFIX-LABEL-000001 per prefix and fiscal year, inside the caller's tx (v0.5.0)
internal/store/migrations/0011_sales_docs.sql   sales_docs, sales_lines and their protecting triggers (v0.5.0)
internal/sales/                  (v0.5.0)
├── doc.go                       Doc, Line, DraftInput, LineInput, wholeNumber (integers only)
├── totals.go                    LineAmounts, ApplyTotals: half-up through money.MulRate, overflow refused
├── resolve.go                   findCustomer, findAccount, findTaxRate, resolveLines (item defaults or free line)
├── draft.go                     Create, Update, Delete of drafts; 409 not_draft otherwise
├── read.go                      Get with lines; ParseFilter, List with keyset cursor
└── module.go                    GET/POST /api/sales/docs, GET/PATCH/DELETE /api/sales/docs/{id}
internal/cli/sales.go            sales new, list, show, delete
docs/selling/documents.md        tables, refusals, allowed updates, totals
```

### internal/series/series.go · Next
- refers-to: internal/series/series.go :: Next
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Same upsert as posting's nextNumber on the same number_series table, so the 0008 triggers keep each series gapless; JE numbering is untouched because posting still calls its own nextNumber. The fiscal year is the one whose start_date to end_date holds the date (not the period), so a date in a year with no periods still numbers. An empty label takes the first four characters of start_date; a non-empty label is used only when the series row is first made, after that the stored label wins (RETURNING label). A date in no fiscal year is 422 no_fiscal_year.

### internal/store/migrations/0011_sales_docs.sql · triggers
- refers-to: internal/store/migrations/0011_sales_docs.sql :: sales_lines_no_*, sales_docs_no_delete, sales_docs_draft_step, sales_docs_posted_frozen, sales_docs_cancelled_frozen
- kind: rationale
- logged: v0.5.0 · 2026-11-27

Modelled on 0007. draft_step goes further than the contract wording: a draft must keep number, posted_by, posted_at, journal_entry_id and the cancel stamps NULL, and may leave draft only to posted (never straight to cancelled: a draft is deleted instead). The posting step must leave every content column as it was, so the posted totals are the ones the draft stored; an invoice must carry journal_entry_id and a quote or order must not. posted_frozen compares every column with IS so NULLs compare. The exact UPDATE statements the other slices use are in docs/selling/documents.md.

### internal/sales/totals.go · LineAmounts, ApplyTotals
- refers-to: internal/sales/totals.go :: LineAmounts
- kind: explainer
- logged: v0.5.0 · 2026-11-27

subtotal = MulRate(unit_price, quantity_milli, 1000, HalfUp); tax = MulRate(subtotal, rate_bp, 10000, HalfUp); total = subtotal + tax through AddMinor. MulRate works in 128 bits, so only a result past int64 overflows; that and any sum past int64 is 422 overflow. Tax is rounded per line, not on the document, as the contract says.

### internal/sales/resolve.go · resolveLines
- refers-to: internal/sales/resolve.go :: resolveLines
- kind: rationale
- logged: v0.5.0 · 2026-11-27

The contract's line shape has no income account, but a free line needs one, so LineInput adds incomeAccount (an account code), which an item line may also use as an override. Customer, item and tax rate accept a code or an id; a code match wins when both could match. Item description defaults to the item name when its description is empty. taxRate absent takes the item default; taxRate "" means no tax. An item priced in another currency than the customer's is refused unless the line gives unitPrice. The income account must be active and not a group; its type is not checked.

### internal/sales/draft.go · Update
- refers-to: internal/sales/draft.go :: Update
- kind: rationale
- logged: v0.5.0 · 2026-11-27

A patch is a merge onto the stored header; lines are replaced whole or kept. A customer change with another currency needs the lines again. The stored due date is kept unless date, customer or dueDate is patched; then an invoice's due date is recomputed from payment terms and a quote's or order's is dropped unless given. Totals are rewritten only with new lines, since nothing else changes them.

### internal/cli/sales.go · parseQuantity
- refers-to: internal/cli/sales.go :: parseQuantity, parseSalesLine
- kind: rationale
- logged: v0.5.0 · 2026-11-27

QTY is split at the dot, the fraction right-padded to three digits, so 2.5 is 2500 and 0.25 is 250, with no float. PRICE goes through money.Parse in --currency (default USD) because the CLI does not know the customer's currency before the request; the server refuses nothing on that, so a wrong --currency only changes how the decimal is read. The group hook in cli.go is committed separately from this file because cli.go carried other slices' uncommitted hook lines at the time.

## internal/purchaseflow {#purchaseflow}

### internal/purchaseflow/doc.go · Doc, Line, loadDoc, loadHead
- refers-to: internal/purchaseflow/doc.go :: loadDoc
- kind: rationale
- logged: v0.6.0 · 2026-11-27

The life of purchase orders and goods receipts (Phase 6, L4). `purchase_docs` and `purchase_lines` belong to the purchase drafts slice; this package reaches them by SQL against the Phase 6 contract and imports no other new package except internal/stock. The shape mirrors internal/salesflow with supplier, warehouse and supplier reference added.

### internal/purchaseflow/refusal.go · codes, prefixes, setting keys
- refers-to: internal/purchaseflow/refusal.go :: Code*, Prefix*, GRNISetting
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Every business refusal is a 422 with its own code. `PO` and `GR` are kept here as constants because internal/series holds only the selling prefixes and is not this slice's file. Moves written by a receipt carry source kind `goods_receipt` and the receipt's id, which is how cancelling finds them again.

### internal/purchaseflow/service.go · Service.run
- refers-to: internal/purchaseflow/service.go :: run, refused
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Same shape as internal/salesflow: one `store.Tx` on the single writer, the success audit row inside it, a refused audit row written after the rollback for a 422. Actor is posting.Actor so the same value goes to posting.PostNew and posting.ReverseIn. Audit object kind is `purchase_doc`.

### internal/purchaseflow/grni.go · grniAccount, setting
- refers-to: internal/purchaseflow/grni.go :: grniAccount
- kind: rationale
- logged: v0.6.0 · 2026-11-27

The goods-received-not-invoiced account is the account whose code is in setting `purchasing.grni_account`, default `2140`. The value is read from the `settings` table inside the caller's transaction rather than from the cached settings.Service, because modules are not handed that service and the key is not yet declared in settings.Defs (that file is not this slice's; the orchestrator may add `{Key: "purchasing.grni_account", Kind: Text, Default: "2140"}`). The same reader answers `stock.allow_negative` for the receipt cancel check. A missing account, or one that is a group or not a liability, is refused with `no_grni_account` naming what to create.

### internal/purchaseflow/depend.go, confirm.go, cancel.go, copy.go, amend.go · the order's life
- refers-to: internal/purchaseflow/depend.go :: liveMadeFrom; amend.go :: checkAmendable
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Mirrors of internal/salesflow on `purchase_docs`, with kind `order` the only kind these actions take. An order's dependents are receipts and invoices made from it (`source_id`); either one not cancelled blocks cancel and amend. `liveMadeFrom` takes an optional kind list so make-receipt can ask about receipts alone (an invoice made straight from the order does not block a receipt). The confirm step leaves `journal_entry_id` empty, which the 0015 trigger requires for an order.

### internal/purchaseflow/receipt.go · MakeReceipt, warehouseByCode
- refers-to: internal/purchaseflow/receipt.go :: MakeReceipt
- kind: rationale
- logged: v0.6.0 · 2026-11-27

No part receipts in this phase: one live receipt per order, all lines copied. The warehouse is looked up by code, or by id as a convenience.

### internal/purchaseflow/post.go · PostReceipt, receiveLines, receiptEntry
- refers-to: internal/purchaseflow/post.go :: PostReceipt
- kind: warning-context
- logged: v0.6.0 · 2026-11-27

Order inside the transaction: checks, `series.Next` for GR, stock moves, ledger entry, status step. The number is taken before the moves so the moves and entry memo can carry it; a refusal at any later step rolls the number back with the rest, so the series stays gapless. The entry is written only when the moved value is not zero, because posting refuses a zero total; the GRNI account is looked up only then, so a receipt of unstocked lines needs no 2140.

### internal/purchaseflow/rcancel.go · CancelReceipt, checkStockStays
- refers-to: internal/purchaseflow/rcancel.go :: checkStockStays
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Moves are found by `source_kind = 'goods_receipt'` and the receipt id, skipping ones already reversed. The negative-stock check is made here against the last `warehouse_qty_after` before any reversal, so the refusal is `negative_stock` with this slice's message whatever the seam's ReverseIn does; with `stock.allow_negative` on, the check is skipped and the seam decides.

### internal/purchaseflow/chain.go, module.go · chain and routes
- refers-to: internal/purchaseflow/module.go :: Mount
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Guards from the Phase 6 contract: order actions and make-receipt `purchase.draft`, receipt post and cancel `stock.post`, chain `reports.read`. The mount line in internal/server/server.go is left for the orchestrator. CLI verbs are in internal/cli/purchaseflow.go: `purchaseFlowVerbs()` appended to the purchase group as `salesFlowVerbs()` is to sales, and a new `receipt` group. Those two cli.go lines were committed by another slice's hook commit, after internal/cli/purchaseflow.go was committed.

## internal/suppliers {#suppliers}

### internal/suppliers/supplier.go, read.go, payable.go · Supplier, List, payable
- refers-to: internal/suppliers/supplier.go :: Supplier, Service, clean*; read.go :: Get, ByCode, Resolve, List; payable.go :: checkPayable, payable
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Kitbashed from internal/customers (cp, then hand edits): same field checks, same code-ordered cursor and LIKE search over code and name. The default payable account rule: among active liability accounts that are not groups and share the supplier's currency, the one with code `2110` (the starter chart's accounts payable) wins; failing that, the lowest code whose name contains "accounts payable"; failing that, `payable_required`. Migration 0013 repeats the liability, not-a-group rule as triggers so a direct SQL write is refused too.

## internal/paymentsmade {#paymentsmade}

### internal/store/migrations/0016_payments_made.sql · tables and triggers
- refers-to: internal/store/migrations/0016_payments_made.sql :: payments_made, payment_made_allocations
- kind: explainer
- logged: v0.6.0 · 2026-11-27

The exact mirror of 0012_payments.sql: supplier_id for customer_id, paid_from_account_id for deposit_account_id, invoice_id referencing purchase_docs. Same seven triggers, rule for rule: allocations inserted into a draft or a posted payment within its remainder; allocations change or go only while the payment is a draft; a payment that is not a draft is never deleted; draft to posted only with number, journal entry and poster; posted only to cancelled; cancelled never changes. Same decision as the selling side: no unallocate on a posted payment; a wrong allocation is corrected by cancelling the payment and entering it again.

### internal/paymentsmade/payment.go · Payment, Allocation, Get
- refers-to: internal/paymentsmade/payment.go :: Payment, Allocation, scanPayment, Get, Prefix
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/payment.go and hand edited. Joins the supplier code and the paid-from account code. Prefix "PM" is local because internal/series names only the selling prefixes and is not this slice's file. PaidFromBalance and Overdrawn are filled only on the post answer.

### internal/paymentsmade/reads.go · allocations, Outstanding, AccountBalance
- refers-to: internal/paymentsmade/reads.go :: PaymentAllocations, InvoiceAllocations, Unallocated, Outstanding, AccountBalance
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/reads.go. Outstanding is a purchase invoice's total minus allocations whose payment made is posted, read from purchase_docs with SQL (kind invoice only). AccountBalance is debit minus credit over entries posted or cancelled, the trial balance's rule, used for the paid-from balance after a payment.

## internal/stock {#stock}

Map: `internal/store/migrations/0014_stock.sql` (warehouses, item_stock, stock_moves, append-only triggers); `internal/stock/seam.go` (Move, Moved, ReceiveIn, IssueIn, ReverseIn, IsStocked); `internal/stock/ledger.go` (checks, running state, the allow-negative setting, the one INSERT).

### internal/store/migrations/0014_stock.sql · stock_moves triggers
- refers-to: internal/store/migrations/0014_stock.sql :: stock_moves_no_update, stock_moves_no_delete, stock_moves_reverses
- kind: rationale
- logged: v0.6.0 · 2026-11-27

stock_moves refuses every UPDATE and DELETE, like audit_log. A correction is a reversing move. The partial unique index on reverses_id makes "a move is reversed at most once" hold even for a direct SQL write.

### internal/stock/ledger.go · write, itemState, warehouseQty
- refers-to: internal/stock/ledger.go :: write
- kind: explainer
- logged: v0.6.0 · 2026-11-27

The truth is two running integers per item, item_qty_after and item_value_after on the move with the highest seq, and one per item and warehouse, warehouse_qty_after. The average cost is never stored; it is value over quantity whenever it is shown. seq is MAX(seq)+1 read inside the caller's transaction on the single writer connection, so it is gapless and in order. Moved answers magnitudes (quantity and value above zero) for every kind of move; the row keeps the sign (an issue or a reversal of a receipt is negative in both qty_milli and value). unit_cost on an issue or reversal is |value| times 1000 over |qty|, half-up, for display only.

### internal/stock/ledger.go · AllowNegative, SetAllowNegative
- refers-to: internal/stock/ledger.go :: AllowNegativeKey
- kind: rationale
- logged: v0.6.0 · 2026-11-27

`stock.allow_negative` is a row in the `settings` table, read inside the caller's transaction, default false when absent, value written as strconv.FormatBool (the form settings.Service normalizes a Bool to). It is read from the table rather than through settings.Service because modules are not handed that service and the key is not declared in settings.Defs (not this slice's file; the orchestrator may add `{Key: "stock.allow_negative", Kind: Bool, Default: "false"}`).

### internal/stock/seam.go · IssueIn, issueValue
- refers-to: internal/stock/seam.go :: issueValue
- kind: rationale
- logged: v0.6.0 · 2026-11-27

When the item's quantity on hand covers the issue, the value is quantity issued times value over quantity on hand, half-up, so issuing the whole quantity takes exactly the whole value. With negative stock allowed and the issue larger than the quantity on hand: the part on hand takes all of the item's value, and the excess is valued at the last average the item had while its quantity was above zero and its value not negative (that move's value over its quantity); an item that never had stock uses item_stock.purchase_price. The negative check is per warehouse, as the contract says; the valuation is per item for the whole company. m.UnitCost is ignored on the way in.

### internal/stock/seam.go · ReverseIn, IsStocked
- refers-to: internal/stock/seam.go :: ReverseIn
- kind: rationale
- logged: v0.6.0 · 2026-11-27

A reversal writes the opposite quantity and the opposite value of the original move, not a recomputed value, so a document and its cancel net to zero on the item. It keeps the original's source kind and id, links by reverses_id, and is refused for a move already reversed (`already_reversed`) or a move that is itself a reversal (`is_reversal`). Reversing a receipt takes stock out, so it runs the same per-warehouse negative check (B-STOCK-08). An empty date keeps the original's date. It still reverses when the item has since been marked not stocked or the warehouse deactivated, since the goal is to undo. IsStocked answers false with no error for an item that has no item_stock row.

### internal/stock/warehouses.go · CreateWarehouse, UpdateWarehouse
- refers-to: internal/stock/warehouses.go :: warehouseHolds
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Code rules copied from internal/items cleanCode. There is no delete: deactivate is `active false`, refused with `warehouse_holds_stock` while any item's summed quantity in the warehouse is not zero (negative counts as holding, so a short warehouse is settled first). A duplicate code is 409 `code_taken`. ResolveWarehouse takes a code or an id, so routes and the CLI accept either.

### internal/stock/itemstock.go · pickAccount, PutItemStock
- refers-to: internal/stock/itemstock.go :: inventoryRule, cogsRule, pickAccount
- kind: rationale
- logged: v0.6.0 · 2026-11-27

The account rule, in order: the code given in the body (checked: right type, not a group, active, the item's currency); else the account the item already has; else the account with code 1300 (inventory, asset) or 5100 (cost of sales, expense) when it passes the same checks; else the lowest code among active, non-group accounts of the right type and currency whose name contains "inventory" or "cost of"; else 422 `no_inventory_account` or `no_cost_of_sales_account`. A wrong type is `bad_inventory_account` or `bad_cogs_account`. A new row is stocked unless the body says otherwise; turning stocked off is refused with `item_holds_stock` while the item's summed quantity is not zero. findItem accepts an id or an item code.

### internal/stock/queries.go · Balances, Moves, Value, ReconcileAt
- refers-to: internal/stock/queries.go :: all four
- kind: explainer
- logged: v0.6.0 · 2026-11-27

As-of figures are sums of qty_milli and value over moves dated on or before the day, not the *_after columns, because a back-dated move has a higher seq than a later-dated one; the sums are right in any order. Moves pages in seq order with the cursor's At holding the last seq. Valuation's averageCost is value times 1000 over quantity, half-up, in minor units per one whole unit, shown only when quantity is above zero and value not negative. `totals` is per currency; `total` adds every currency and is meaningful for a one-currency company. Reconcile reads the balance (debit minus credit) of every account named as an inventory account in item_stock, over entries posted or cancelled dated on or before the day, the rule of internal/reports `counted`, and answers the difference ledger minus stock.

### internal/stock/module.go · Mount
- refers-to: internal/stock/module.go :: Module, Mount
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Guards per the phase contract: every GET needs reports.read; warehouses, an item's stock settings and the stock settings need stock.post. Audit actions: warehouse.create, warehouse.update, item.stock (before and after of stocked, both accounts and the price), stock.settings. asOf defaults to today in US Eastern, the reports module's rule. `warehouse` and `item` query parameters and the `{id}` path values take a code or an id. Mounted with `stock.Module(st, accounts)` in internal/server/server.go.

### internal/cli/stock.go · stockVerbs
- refers-to: internal/cli/stock.go :: stockVerbs, stockItemSet; internal/cli/cli.go :: groups (one line)
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Kitbashed from internal/cli/items.go and report.go. `item-set` reads the item's stock row first only when `--price` is given, to parse the decimal in the item's currency; a flag left out is left out of the body, so the server keeps the current value. Quantities print from thousandths with trailing zeros trimmed; values in table mode use money.Format with the row's currency (valuation) or `--currency` (moves, reconcile).

### internal/paymentsmade/draft.go · Create, Replace, Delete
- refers-to: internal/paymentsmade/draft.go :: DraftInput, supplierByCode, paidFromAccount, checkDraft, Create, Replace, Delete
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/draft.go. Supplier by code (unknown_supplier, inactive_supplier), read from the suppliers table with SQL against the contract; the currency is always the supplier's. Paid-from account: the code given (`paidFrom`), else DefaultPaidFromCode 1120; an active asset account, not a group, in the payment's currency (bad_paid_from_account, inactive_account, currency_mismatch, paid_from_required when 1120 is missing).

### internal/paymentsmade/list.go · ParseFilter, List
- refers-to: internal/paymentsmade/list.go :: Filter, ParseFilter, List
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/list.go: newest first, keyset cursor "date|id", limit 1 to 200, filters status and supplier code.

### internal/paymentsmade/allocate.go · checkAllocations
- refers-to: internal/paymentsmade/allocate.go :: AllocationInput, findInvoice, checkAllocations, insertAllocations
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/allocate.go. The invoice is a purchase_docs row found by id or number with SQL against the contract. Same order of checks as the selling side, with other_supplier in place of other_customer: invoice_required, bad_amount, bad_allocation_amount, unknown_invoice, not_an_invoice, invoice_not_posted, other_supplier, currency_mismatch, duplicate_invoice, over_outstanding, over_payment.

### internal/paymentsmade/post.go · Post, Allocate, Cancel
- refers-to: internal/paymentsmade/post.go :: Post, Allocate, Cancel
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/post.go. Post: draft only, allocations checked, then series.Next with the local prefix PM, then posting.PostNew (debit the supplier's payable account, credit the paid-from account, memo "Payment PM-... to CODE"), allocations inserted, then the posting step. The post answer carries paidFromBalance (the account's ledger balance after the payment) and overdrawn when it is below zero: the ledger does not know a bank's limit, so an overdraft is shown, never refused. Allocate and Cancel as on the selling side; a cancelled payment's allocations stay and stop counting.

### internal/paymentsmade/module.go · routes
- refers-to: internal/paymentsmade/module.go :: Module, Mount, change, refused, target
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/payments/module.go. Reads behind reports.read; drafts behind purchase.draft; post, allocate and cancel behind purchase.post. Audit actions payment_made.draft_create, .draft_update, .draft_delete, .post, .allocate, .cancel on target payment_made, each in the same store.Tx as its change; a 422 refusal writes a refused audit row as the selling side does. GET /api/purchase/invoices/{id}/allocations answers outstanding and every allocation of one purchase invoice. Mounted by one line in internal/server/server.go: `paymentsmade.Module(accounts)`.

### internal/cli/paymentsmade.go · pay verbs
- refers-to: internal/cli/paymentsmade.go :: payVerbs, payNew, payPost, payAllocate, payCancel, payList, payShow, payTable
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/cli/payments.go; reuses its allocIn type. `pay new` reads the supplier's currency from GET /api/suppliers (USD when that route is not there or the code is not found); `--from` sends `paidFrom`. payTable adds the paid-from balance after posting and marks an overdraft. Hooked into groups() in internal/cli/cli.go as `pay`.

## internal/delivery {#delivery}

Map: `internal/delivery/` · `load.go` note shape and loader, `service.go` audit and refusals, `make.go` make from an order, `post.go` post, `cancel.go` cancel and delete, `module.go` routes and list; `internal/cli/delivery.go` the verbs; `internal/store/migrations/0017_delivery.sql` the tables and triggers.

### internal/store/migrations/0017_delivery.sql · triggers
- refers-to: internal/store/migrations/0017_delivery.sql :: delivery_lines_no_*, delivery_notes_no_delete, delivery_notes_draft_step, delivery_notes_posted_frozen, delivery_notes_cancelled_frozen
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Modelled on 0011. A draft leaves draft only to posted, and then must carry number, posted_by, posted_at and journal_entry_id with every content column unchanged; a draft is deleted, never cancelled. The tables reference warehouses (0014) by name only; SQLite resolves the reference when a row is written.

### internal/delivery/post.go · Post, issue
- refers-to: internal/delivery/post.go :: issue, Post
- kind: rationale
- logged: v0.6.0 · 2026-11-27

One Store.Tx in this order: series.Next with the local prefix DN (series has no constant for it), then per line stock.IssueIn with source kind delivery_note and a positive QtyMilli, then the line's unit_cost and value are written while the note is still a draft (so the line triggers allow it, no trigger exception needed), then posting.PostNew (debit each cost of sales account, credit each inventory account, summed per account pair), then the status step. Any refusal (negative_stock from the seam, any ledger refusal) rolls back everything, the number included. The value is taken as a magnitude because the seam may answer an issue's value signed. The entry's currency is the first inventory account's currency, since stock is valued in the company currency, not the order's.

### internal/delivery/make.go · Make
- refers-to: internal/delivery/make.go :: Make, findWarehouse, orderLines
- kind: rationale
- logged: v0.6.0 · 2026-11-27

From a sales_docs row of kind order with status posted only. No invoice is required first: that is the owner's question. Lines are the order lines with an item that stock.IsStocked answers stocked; none gives 422 nothing_to_deliver. A note that is not cancelled on the same order gives 422 already_delivered, because there are no part deliveries in this phase. The warehouse is found by code or id with SQL on warehouses.

### internal/delivery/cancel.go · Cancel
- refers-to: internal/delivery/cancel.go :: noteMoves, Cancel, Delete
- kind: explainer
- logged: v0.6.0 · 2026-11-27

The note's moves are found by SQL on stock_moves (source_kind delivery_note, source_id the note, not a reversal and not yet reversed), each reversed through stock.ReverseIn, then posting.ReverseIn on the entry, then the step to cancelled, in one Store.Tx. Audit delivery.cancel.

### internal/cli/delivery.go · deliveryVerbs
- refers-to: internal/cli/delivery.go :: deliveryVerbs, deliveryTable
- kind: explainer
- logged: v0.6.0 · 2026-11-27

`formledger cli delivery make ORDER_ID --warehouse CODE [--date]`, `post ID`, `cancel ID [--date] [--memo]`, `list [--status] [--order]`, `show ID`. The table reads a single note, cancel's {note, reversal}, or list's {notes}. Hooked into groups() in cli.go by one line.

## internal/payables {#payables}

### internal/payables/sql.go · guarded, baseCTE, liveCTE
- refers-to: internal/payables/sql.go :: emptyTables, guarded, baseCTE, liveCTE
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Kitbashed from internal/receivables/sql.go with purchase_docs (kind invoice), payments_made and payment_made_allocations. A cancellation is dated exactly as receivables dates one: the entry date of the reversal, else the UTC day of cancelled_at. `guarded` asks sqlite_master for each of the three tables before every query; a missing one is stood in for by an empty CTE of the same name and columns, placed in the query's own WITH, so every route answers zeros and empty lists while the buying tables do not exist yet instead of failing.

### internal/payables/module.go, position.go, statement.go, ageing.go, reconcile.go · the four routes
- refers-to: module.go :: Mount, findSupplier, query, queryRow; position.go :: position; statement.go :: supplierStatement; ageing.go :: payablesAgeing; reconcile.go :: reconcile
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Mirrors of the receivables routes with the sign turned for a liability: balance is outstanding invoices minus unallocated payments made (what is owed); a statement line credits an invoice and debits a payment, its running balance is credit minus debit; ageing buckets outstanding by days past the due date (`by=date` for the invoice date) with unallocated payments as a negative column; reconcile compares, per payable account, invoice totals minus payments as of the day with credit minus debit of that account in posted or cancelled journal entries.

### internal/cli/suppliers.go, payables.go · supplierVerbs, payablesVerbs
- refers-to: internal/cli/suppliers.go :: supplierVerbs and its verbs; internal/cli/payables.go :: payablesVerbs and its verbs; internal/cli/cli.go :: groups (the suppliers and payables lines)
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Kitbashed from internal/cli/customers.go and receivables.go. `suppliers list|add|show|update|deactivate` (`--payable CODE` in place of `--receivable`); `payables supplier CODE`, `statement CODE`, `ageing [--as-of D] [--by] [--supplier]`, `reconcile [--as-of D]`. payables.go reuses objectOf from receivables.go rather than declaring it twice.

## internal/purchase {#purchase}

### internal/store/migrations/0015_purchase_docs.sql · purchase_docs, purchase_lines and their triggers
- refers-to: 0015_purchase_docs.sql :: every trigger
- kind: rationale
- logged: v0.6.0 · 2026-11-27

Copied from 0011_sales_docs.sql and edited by hand. The draft step differs from sales in one place: an order must post with no journal entry, while a receipt or an invoice may post with or without one, because a receipt of items that are not stocked writes no ledger lines. `warehouse_id` and `supplier_ref` are frozen with the other columns once a document leaves draft. `purchase_docs_receipt_warehouse` is its own trigger so its message names the missing warehouse rather than the general draft-step message.

### internal/purchase/doc.go, totals.go, read.go, draft.go, module.go · the sales mirror
- refers-to: the whole package
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Each file was copied with cp from internal/sales and edited by hand: customer became supplier, income account became expense account, the kinds are order, receipt and invoice, and the header carries `warehouse` and `supplierRef` (at most 200 characters). Totals are the sales rule unchanged. Audit actions are `purchase.draft_create`, `purchase.draft_update` and `purchase.draft_delete` on object kind `purchase_doc`. Mounted by one line in internal/server/server.go, left for the orchestrator to commit.

### internal/purchase/resolve.go · expenseSetting, purchasePrice, findWarehouse
- refers-to: resolve.go :: expenseSetting, purchasePrice, resolveLines (the item branch)
- kind: rationale
- logged: v0.6.0 · 2026-11-27

An item line's expense account is the code in the setting `purchase.expense_account`, else `5100` from the starter chart. Its default price comes from `item_stock.purchase_price`; the table is looked up in sqlite_master first because the stock slice (L3) writes it at the same time and this package must not import internal/stock. An item with no `item_stock` row defaults to price 0, which the line may override. The currency check only applies when that stock price is used.

### internal/cli/purchase.go · purchaseVerbs
- refers-to: internal/cli/purchase.go :: purchaseVerbs; internal/cli/cli.go :: groups (the purchase line)
- kind: explainer
- logged: v0.6.0 · 2026-11-27

Copied from internal/cli/sales.go. It reuses salesLineIn, parseSalesLine, parseQuantity and milliText from sales.go rather than declaring them twice; `purchase new` adds `--warehouse` and `--ref`.

### internal/reports/statements.go · buildBalanceSheet
- refers-to: internal/reports/statements.go :: buildBalanceSheet, movements, statementSQL
- kind: rationale
- logged: v0.7.0 · 2026-11-27

There is no closing entry yet, so the balance sheet adds income minus expenses of every counted line up to `as_of` as `unclosedResult` inside equity; with balanced entries that makes assets equal liabilities plus equity by construction. The query takes the same `counted` filter as the trial balance, so a cancelled entry and its reversal both count and net to zero. The type list is spliced into the SQL as `?` placeholders, never as values. Accounts netting to zero in the range are dropped by `HAVING`. `beginning` (`0000-01-01`) stands for "from the first entry".

### internal/reports/statements_routes.go · profitAndLossRoute
- refers-to: internal/reports/statements_routes.go :: profitAndLossRoute, balanceSheetRoute; internal/reports/reports.go :: Mount (the mountStatements line)
- kind: explainer
- logged: v0.7.0 · 2026-11-27

`from` defaults to the first of January of `to`, not the fiscal year start, to keep the route free of the fiscal tables. The balance sheet query key is `as_of` as the brief names it, unlike the trial balance's `asOf`.

### internal/snapshot/snapshot.go · Write
- refers-to: internal/snapshot/snapshot.go :: Write, writeMeta, writeCurrencies, copyRows; internal/snapshot/queries.go :: copies, docRefsSQL; internal/snapshot/command.go :: Main; cmd/formledger/main.go :: run (the report line)
- kind: rationale
- logged: v0.9.0 · 2026-11-27

The live side is one `ReadOnly` transaction on a single connection of the store's reader pool, so every table comes from the same WAL snapshot; rows are copied in Go into a second database opened on a hidden `.NAME.partPID` file with `journal_mode(DELETE)`, because the reader pool is `query_only` and cannot write an attached file. Each copy query returns exactly the listed columns in order and `copyRows` checks the count. Major-unit REAL columns are filled after the copy from `X_minor` and the snapshot's own `currencies.scale`, and quantities from `_milli`, so the SQL stays integer-only. Ledger lines take the same `posted, cancelled` filter as the trial balance and find their document through `COALESCE(reverses_id, id)`, so a reversal carries the cancelled document's number and party. Base currency is the currency most accounts use, since there is no setting for it; the time zone is the same fixed `America/New_York` that internal/reports uses. The command claims the data folder lock (`startup.Claim` with no shell) and refuses while a server holds it, because `store.Open` migrates and opens a writer; it sits at the top level as `report` because `cli` talks to a running server over HTTP. `user_version`, `ANALYZE` and `VACUUM` run after the copy commits and before the rename; the existence check runs twice so a file that appears meanwhile is not replaced without `--force`.

### internal/export/module.go · build
- refers-to: internal/export/module.go :: specs, build, fetch, Mount; internal/export/writer.go :: table.add, safe, snake, isMoney; internal/export/command.go :: Command; internal/server/server.go :: Build (the export line); internal/cli/cli.go :: groups (the export line)
- kind: rationale
- logged: v0.9.0 · 2026-11-27

Most list and report functions are unexported, so the export does not call them directly: it runs the JSON route itself through `rt.Handler()` with a clone of the caller's request (cookies or bearer token kept, `Accept-Encoding` dropped) into an `httptest.ResponseRecorder`. That keeps the parameters, the permission and the SQL exactly the route's, and a refusal passes through with the route's own status and body. The JSON is read with a token decoder so columns keep the struct's field order; the header is the union of fields in first-seen order. Money is found by field name (`isMoney`) because the JSON carries plain integers; a new money field with another name must be added to `moneyKeys`. Delivery notes have no cursor, so that export asks for the route's maximum `limit` of 500. No byte order mark: spreadsheets that need one to read UTF-8 are a window concern, and a BOM breaks `cut`, `csvkit` and most CSV parsers' first header. The CLI verb writes the HTTP body unchanged, so its bytes equal the route's.

### internal/reports/cash.go · cashOf
- refers-to: internal/reports/cash.go :: cashPreference, cashOf, namedCash, mountCash; internal/reports/balances.go :: balances; internal/coa/account.go :: checkCash; internal/store/migrations/0018_account_cash.sql
- kind: rationale
- logged: v0.9.0 · 2026-11-27

The preference `cash.accounts` lives in the `settings` table but is not a `settings.Defs` entry, because internal/settings was outside this slice and there is no general settings route; reports reads and writes the row directly, so the settings service's in-memory cache never sees it. If `cash.accounts` is later added to `Defs` as an Enum, the cash-rule route should move to the settings service so both agree. An unknown stored value reads as `auto`. The named rule skips group accounts, matching the flag's own limit. The migration marks nothing on an existing company: `auto` then resolves to the name rule, so an upgraded company's figure is unchanged until someone flags an account.

### internal/export/module.go · specs
- refers-to: internal/export/module.go :: specs, build; internal/export/writer.go :: declare, kind, table.add; internal/delivery/module.go :: Service.List, parseCursor
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Supersedes the note on `build` about `isMoney`, `moneyKeys` and the header taken from first-seen fields. Each export now declares its columns as a string of names with a one-character kind suffix (`*` money, `@` date or time stamp, `#` integer or flag, `%` quantity, none text), parsed by `declare`. A JSON field that is not declared is dropped, so a new money field has to be added to the string with `*` or it never reaches the file, and it can never be written as a raw integer by name accident. The formula guard runs on text columns only. A `currency` column that the row lacks is filled from the route's currency. Delivery notes now page like the sales documents, ordered by date, created time and id descending, with the cursor holding the last row's created time and `date|id`; the export keeps asking for 500 per page and follows `nextCursor`.

### internal/printout/plain.go · plain.Render
- refers-to: internal/printout/document.go :: Renderer, Render, renderers, Document.Stamp; internal/printout/plain.go :: plain.Render, PageSize; internal/printout/text.go :: printable, wrap; internal/printout/module.go :: Mount, fetch; internal/printout/command.go :: Command; internal/server/server.go :: Build (the printout line); internal/cli/cli.go :: groups (the print line)
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported in approach from form.md internal/transfer/pdf.go (fpdf setup, margins, `AliasNbPages`, footer page counter). form.md embeds the Go fonts from golang.org/x/image as UTF-8 fonts; that module is not a FormLedger dependency, so this uses core Helvetica through fpdf's cp1252 translator and `printable` writes any rune outside cp1252 as `[U+XXXX]`. fpdf's `SplitText` reads the translated bytes as runes and index past the 256-entry width table (a panic on the first non-ASCII byte), so every wrapped text goes through `wrap`, which splits bytes and measures with `GetStringWidth`, and is drawn one `CellFormat` per line. Auto page break is off; the table breaks itself so the header repeats. The route finds the id by number with a direct query, then reads the document through its JSON route with `rt.Handler()` as internal/export does, so the permission and any refusal are that route's. Creation and modification dates are `Stamp` (latest of created, posted, cancelled, in milliseconds), which with `SetCatalogSort` makes reruns byte-identical. A FormTxt renderer goes first in `renderers` and returns `ErrUnavailable` when it cannot run.

### internal/printout/formtxt.go · formtxt.run
- refers-to: internal/printout/formtxt.go :: formtxt, formtxtBase, formtxtTemplate, formtxt.run; internal/printout/document.go :: Renderer, pick, Render, RenderStatement; internal/printout/module.go :: Mount (X-FormLedger-Renderer, renderer=plain); internal/printout/command.go :: Command (--plain)
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Nothing is ported from FormTxt; the renderer calls it. It follows FormTxt's `setup/report.py`: `POST http://127.0.0.1:$FORMTXT_ENGINE_PORT/api/reports/run` (8210 by default), but sends `data.records` instead of `path` and `sql`, which `backend/app/routers/reports.py` `_records` accepts, so FormLedger never writes a database for FormTxt to read. Record values are strings because FormTxt turns every value to text. `out` must be absolute and end in `.pdf` (`_target`), so the file goes to a new `os.MkdirTemp` folder that is removed after. FormTxt asks the person before it writes (`mcp.consent`, up to 180 seconds when a window is open); the 45 second client timeout ends that wait and the plain renderer answers. A template is a document in FormTxt's store, which only the FormTxt window can create, so templates are named by environment per kind rather than shipped. With the engine up and no window, FormTxt answered 403 to a well-formed body (its 422 validation passed), and the plain renderer drew the page. Statement now goes through the interface as a second method rather than a document union, because its fields share nothing with `Document`.

### internal/store/encrypt.go · Encrypt
- refers-to: internal/store/store.go :: Register, VFSName, Open, dsn, VFS; internal/store/encrypt.go :: Encrypt, sqlString; internal/crypt/key.go :: Load, KeyPath; internal/config/config.go :: KeyFile; cmd/formledger/main.go :: serve, encrypt (keygen, encrypt cases); internal/snapshot/command.go :: Main
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md internal/store/store.go (Register, the vfs DSN, the 4096-byte page check), internal/ops/encrypt.go (Encrypt without `sealAll` and `matchOwner`, since FormLedger keeps no uploaded files and no root-run service yet) and cmd/form-md/main.go, tool.go (the `crypt.Load` before the store opens, exit status 2, `keygen`). Encryption is on only when a key is found, as in form.md; nothing makes a desktop key. The snapshot command loads the key the same way and writes its destination with the default VFS, so the file it writes is plain. `secrets.Open` was not given form.md's sealer argument because nothing in FormLedger calls it. XTS is deterministic per page offset, so two databases under one key share the first 16 bytes of ciphertext (the same plain header); that is form.md's design and was ported as is.

### internal/reports/series.go · buildSeries, buildTop
- refers-to: internal/reports/series.go :: buildSeries, flowValue, stockValue, controlAccounts, baseCurrency, previousSpan, months, buildTop, topSQL; internal/reports/series_routes.go :: mountSeries, seriesRoute, topRoute, span; internal/reports/reports.go :: Mount
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Revenue, expenses and profit use the statements' filter (`counted`) per month, so their totals equal `buildProfitAndLoss` for the same range. Cash, receivables and payables are balances at each month end through `balancesSQL`, with cash chosen by `cashOf` and the company's preference; receivables and payables are the accounts customers and suppliers name as their control accounts. `previous` is the same number of days just before `from`; for a balance metric its total is the balance at its last day. There is no stored base currency yet, so the series names the currency most accounts are kept in. Top rows sum posted invoices before tax by `doc_date`; cancelled invoices are left out and amounts are not converted between currencies. Checked on a year of seeded data: revenue, expenses and profit equal the profit and loss route, and the last cash point equals the balances route.

### templates/template.go, templates/module.go · Document templates
- refers-to: internal/templates/template.go :: builtins, Service.List, Service.Use, clean; internal/templates/module.go :: canWrite, Mount; internal/store/migrations/0019_templates.sql :: doc_templates
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Built-in templates live in Go, not in the table, so an upgraded database gets them without a data migration and they can never be changed; their ids start with `builtin-` and change or delete answers 409. Every route is behind `reports.read`; writing and `use` then check `sales.draft` or `purchase.draft` for the template's kind (and, on change, for the stored kind too). Lines are a JSON column because a template is read and written whole. Built-in free lines name 4100, 4900, 5100 and 5200: the starter chart's 4000 and 6000 are groups and a line cannot post to a group. `use` never writes; `currentPrice` takes the item's sale price for purchase templates too, since items carry no purchase price.

### templates/template.go · Account names on template lines
- refers-to: internal/templates/template.go :: Line.AccountName, Service.accountNames, nameLines, Service.Get, Service.List, Service.Use, clean
- kind: rationale
- logged: v0.12.0 · 2026-11-27

`accountName` is read from `accounts` by code on every `Get`, `List` and `use`, never stored: `clean` blanks it before a write, so a renamed chart account shows its new name at once and no template carries a stale one. `nameLines` copies the line slice so the shared built-in list is never changed. A code the chart does not hold gets no name and the screen shows the bare code. With the starter chart the four codes read 4100 Sales, 4900 Other income, 5100 Purchases and cost of sales, 5200 Freight in.

### internal/crypt/home.go, internal/store/encrypt.go · desktop key and the kept plain copy
- refers-to: internal/crypt/home.go :: EnsureHome, HomeKeyName, LossWarning; internal/store/encrypt.go :: Encrypt, PlainCopyNote, plainCopyName; internal/config/config.go :: KeyHome, Vars (KEY_HOME); cmd/formledger/main.go :: serve, encrypt; src-tauri/src/engine_start.rs :: KEY_HOME_ENV, key_home
- kind: rationale
- logged: v0.12.0 · 2026-11-27

The owner said yes to both: the desktop app makes and keeps its own key, and `formledger encrypt` keeps a plain copy (a break from form.md, which keeps none). The seam is `FORMLEDGER_KEY_HOME`, set only by the shell: with no key file and no systemd credential, `serve` calls `EnsureHome`, which makes `formledger.key` once with `O_EXCL` and mode 0600 (a lost race reads the winner's file), then, if the data folder holds a plain ledger, runs `Encrypt` before `crypt.Load`, inside the data-folder claim. A configured key always wins and the home is then ignored. The copy is `VACUUM INTO` with the default VFS after the WAL checkpoint, so it is a whole plain database, mode 0600, named `formledger-plain-copy-YYYY-MM-DD.db` in local time with `-2`, `-3` when taken; it is removed again if any later step fails. `Encrypt` returns an empty path when the folder was already encrypted with the same key. On Windows the 0600 mode only clears write bits for others; the protection there is the user profile folder's own access list. Proven by starting the binary as main.rs would, twice, on a fresh folder and on a plain one with a planted copy name.

### internal/snapshot/route.go · Write Snapshot from the window
- refers-to: internal/snapshot/route.go :: Module, Mount, written; internal/server/server.go :: Build (snapshot.Module); internal/snapshot/snapshot.go :: Write
- kind: rationale
- logged: v0.12.0 · 2026-11-27

`POST /api/snapshot` is behind `settings.manage`, so only the owner can take a whole copy of the books; an app token is refused by `Require` like any other session-only write would be. The server never takes a path from the request: it writes `formledger-snapshot-YYYY-MM-DD-HHMMSS.sqlite` (Eastern time, to the second) into a `snapshots` folder it makes inside the data folder with mode 0700, so no caller can aim it at another file, and the second-level name plus a `TryLock` (409 `snapshot_busy`) keep two clicks from meeting on one file. Writing to the data folder rather than streaming a download fits the CLI's `Write` as is and keeps the file on the machine that holds the ledger; netguard is not involved because nothing is fetched. The answer is 201 with `file`, `folder`, the absolute `path`, `tables` (name and rows, sorted) and the summed `rows`. On the seeded ledger it wrote 13 tables and 90 rows; Python's sqlite3 read the same counts, plus `sqlite_stat1` and `sqlite_stat4` left by ANALYZE, which are not counted.

### internal/printout/formtxt.go · FormTxt really drew an invoice
- refers-to: internal/printout/formtxt.go :: run, refused; internal/printout/document.go :: pick, Render, RenderStatement; internal/printout/module.go :: Mount, setNote; internal/printout/command.go :: Command
- kind: rationale
- logged: v0.12.0 · 2026-11-27

Run against a copy of FormTxt 0.38.0 (engine on 8504, its window built from its own frontend and opened in headless Chrome). The route, the `records` payload, `mode list`, `format pdf` and the fresh `out` path were right as written; FormTxt answered 200 and the page came out with every merge field filled. What was wrong was the silence: a template id FormTxt does not hold came back 404 and FormLedger printed plain with no word why, and a 403 did the same. `refused` carries a sentence and still `Is` `ErrUnavailable`, so the chain falls through unchanged; `pick` keeps the first such sentence and the route sends it path-escaped in `X-FormLedger-Renderer-Note`, because a header cannot hold every character a FormTxt detail may contain. The wait went from 45 to 100 seconds: the first print blocks on FormTxt's Allow question (FormTxt waits up to 180 seconds and withdraws the question when the caller hangs up), and 100 stays inside `cli print`'s two minute client. Always allow all outside agents saved `agentsAllowed: true` in FormTxt's data-folder `settings.json`; no system password store is involved, so the sandbox had nothing to refuse.

### internal/printout/template.go · shipped FormTxt invoice template, found by name
- refers-to: internal/printout/template.go :: invoiceTemplate, InvoiceTemplateTitle, shipped, InvoiceTemplate, TemplateCommand, findShipped; internal/printout/formtxt.go :: run (http.Client Timeout, findShipped); internal/printout/formtxt_invoice.json
- kind: rationale
- logged: v0.13.0 · 2026-11-27

The owner chose a 13 second wait (down from 100) and a shipped template. The template is FormLedger's own data in FormTxt's `.ftxt` format (docs/FORMAT.md in FormTxt): `document.json` is embedded and packed on demand with `mimetype` stored first, as the format requires, with zip times fixed at 1970 so the file is the same bytes every run. FormTxt gives outside programs no create route: every write but `/mcp` and `/api/reports/run` needs the window's per-launch key, and none of the window commands `/mcp` runs types text or opens a path. So FormLedger never creates the document; the person opens the file once with File > Open or import file, and `findShipped` matches the exact title on FormTxt's open `GET /api/documents` (newest `modified` wins, so a re-import replaces an older copy without clearing it). A set `FORMLEDGER_FORMTXT_TEMPLATE_*` id still wins, and only `invoice` has a shipped title; the list read shares the 13 second limit. Ids in the JSON are FormTxt-style prefixes with 4 or more letters because the format says so, though the merge re-ids every block. Proven on 2026-11-27 against FormTxt 0.38.0 on port 8701: plain with the missing-template note before import, FormTxt-drawn after import and Always allow (2.87 s), plain after 13.13 s with the question unanswered, plain in 0.35 s with the engine stopped.

### internal/printout/template.go · a FormTxt template per kind, sized by currency
- refers-to: internal/printout/template.go :: shipped, shippedOrder, templateTitle, sized, Template, TemplateCommand, writeTemplate, findShipped; internal/printout/formtxt.go :: Render, Statement, run; internal/printout/formtxt_quote.json, formtxt_order.json, formtxt_purchase_order.json, formtxt_purchase_invoice.json, formtxt_goods_receipt.json
- kind: rationale
- logged: v0.13.9 · 2026-11-27

FormTxt 0.38.0's `/api/reports/run` has no page size field, so the size lives in the template's section. One data file per kind holds the Letter page; `sized` makes the A4 twin at write time (page 595.28 by 841.89, side margins 51.64 so the 492 point tables still fit, title plus ` (A4)`, id plus `a4`), which keeps seven data files instead of fourteen. `run` takes `PageSize(currency)` from plain.go and `findShipped` asks only for the title of that size, never the other, so FormTxt cannot draw a page of a different size than the plain renderer; a missing size falls to plain with a note naming `--a4`. The purchase receipt used to look up `purchase-receipt`, which matched neither the print kind nor the documented `FORMLEDGER_FORMTXT_TEMPLATE_GOODS_RECEIPT`; it is now `goods-receipt`. Records carry `supplierRef` for the purchase invoice and goods receipt. Proven on 2026-11-27 against FormTxt 0.38.0 on 8901 with all eight prints drawn by FormTxt: USD pages 612 by 792, the EUR invoice 595.28 by 841.89.

### internal/crypt/home.go, internal/auth/keynotice.go, internal/auth/users.go · the owner learns where the made key is
- refers-to: internal/crypt/home.go :: HomeState, HomeStatus, ConfirmHomeBackup, HomeBackedUpName; internal/auth/keynotice.go :: keyState, handleKeyBackedUp; internal/auth/users.go :: meBody.Key, me
- kind: rationale
- logged: v0.13.9 · 2026-11-27

The lost-key warning was only in the log. `/api/me` now carries `key` for the owner role only: encrypted, `madeHere` (the key is the one `EnsureHome` made in `FORMLEDGER_KEY_HOME` and no `FORMLEDGER_KEY_FILE` or credential overrides it), the path, and `backedUp`. The key itself never leaves the server. The confirmation is a file beside the key, `formledger.key.backed-up`, not a row in the database: it belongs to that key on that computer, survives a fresh data folder that reuses the key, and is gone if the key folder is replaced. `keyState` reads `config.Load` rather than threading the config through `Service`, because `server.go` builds the service and is not this slice's file; in desktop mode that also mints an unused window key per call, which is harmless. The route `POST /api/me/key-backed-up` (Session, owner checked in the handler) needs one line in `internal/auth/module.go`, with its owner. Run in a private copy with that line, started as the desktop shell does (`FORMLEDGER_DESKTOP=1 FORMLEDGER_KEY_HOME=/tmp/P3/appdata`, signed in through `/desktop/enter`): `key` read encrypted, madeHere, the path, not backed up; the confirm answered 200 and wrote the marker; a reload read backed up. With no key home, `key` read not encrypted and no path.

### internal/printout/formtxt.go, internal/printout/template.go · proven with posted documents
- refers-to: internal/printout/formtxt.go :: formtxt.Render; internal/printout/template.go :: TemplateCommand, sized, findShipped
- kind: rationale
- logged: v0.14.0 · 2026-11-27

The earlier proof printed drafts, so no heading had a number and the statement had no rows. On 2026-11-27 against FormTxt 0.38.0 on 8951 (its own data folder, window from its own build), with all 14 files from `--all` opened and Always allow clicked once, ten posted documents were drawn by FormTxt in 0.27 to 0.69 seconds: the seven kinds from the Letter files at 612 by 792 with numbered headings (SQ, SO, SI, PO, PI, GR), and an EUR invoice, quote and order from the A4 files at 595.28 by 841.89; the ACME statement showed two invoices of 73.58 and a payment of 50.00, closing 97.16. No template or code needed a change. An EUR invoice on the seeded USD items is refused at posting (`currency_mismatch`, income account 4100 is USD), so the EUR invoice used EUR items on an EUR income account.

### internal/purchase/resolve.go, internal/sales/resolve.go · a free line posts to the default account
- refers-to: internal/purchase/resolve.go :: expenseSetting, defaultExpenseCode; internal/sales/resolve.go :: incomeSetting, defaultIncomeCode
- kind: rationale
- logged: v0.14.0 · 2026-11-27

A line with no item and no account was refused (`no_expense_account`, `no_income_account`), and the form had no way to name one. The chart marks no default account, so the rule is the smallest honest one already used for item lines on buying: the setting `purchase.expense_account`, else 5100; selling gets the same shape, `sales.income_account`, else 4100. When that account is missing, inactive or a group, the refusal keeps its code and says in words to add the account to the chart or pick an item. Against a seeded copy, a free line "Courier fee" at 42.50 posted PI-2026-000001 as 5100 debit, 2110 credit, and SI-2026-000001 as 1200 debit, 4100 credit.

---

## internal/dock · the agent dock's terminals and agent programs (v0.15.0)

Map: `internal/dock/` · `guard.go` who may call, `session.go` the PTY sessions and their registry, `console.go` the terminal a session drives, `console_unix.go` creack/pty on macOS and Linux, `console_windows.go` ConPTY on Windows (from v0.18.0), `programs.go` finding Claude Code, Codex and Cursor and their status, `ws.go` the WebSocket, `module.go` the routes. Registered by one line in `internal/server/server.go` (`dock.Module(accounts)`, beside `delivery`). `go.mod` gains `github.com/creack/pty v1.1.24` (MIT, in `NOTICE.md`).

### internal/dock/guard.go · only the owner, only this computer, never an agent credential
- refers-to: internal/dock/guard.go :: local, loopbackName, guard
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Every route goes through `auth.Service.Session`, so a request with no session is 401 and an API token is 403 `session_only` (clause 1 of the dock contract: the dock is the person's, an agent's credential is never accepted). Then `local`: the peer address is loopback, no proxy header is present (a reverse proxy on the same machine would otherwise make every visitor look local), the `Host` names loopback (a page that rebinds its own domain to 127.0.0.1 is refused), an `Origin`, when sent, is the request's own scheme and host (another local site on another port shares the cookie's site but not this origin), and `Sec-Fetch-Site` is not cross-site. Then the role is `owner`; other roles get 403 `dock_owner_only`. `internal/netguard` is the guard for addresses FormLedger fetches, not for callers, so the peer test is written here with `netip` and does not reuse it. The stream additionally requires an `Origin`, which every browser sends on a WebSocket.

### internal/dock/session.go · PTY sessions, as FormVis's services/terminal.py keeps them
- refers-to: internal/dock/session.go :: session, registry, pump, cut, attach, restart, close
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

A session holds its launch (argv, environment, folder), 256 KiB of scrollback, a generation counter and its subscribers. `pump` reads the PTY and holds back a trailing partial UTF-8 sequence until the next read, then sends valid UTF-8 (a WebSocket text frame must be), with invalid bytes as U+FFFD. A subscriber's queue holds 1024 frames; when it is full output is dropped, and an exit that cannot be queued ends that stream (clause 9: never block the program). `restart` raises the generation so the old pump's last output and its exit are ignored, clears the scrollback, starts the same launch again and sends `ESC c` to attached windows. `close` is safe to repeat. Tabs belong to the user who opened them and lists, streams and changes are refused (404) for anyone else's. At most 16 sessions and 24 streams at once. The child is killed and its PTY closed on close, restart and engine shutdown (`Stop`). Until v0.17.0 Windows had no PTY (`creack/pty` has none there) and opening answered 501 `pty_unsupported`; from v0.18.0 Windows opens a ConPTY console, see the console entry below.

### internal/dock/programs.go · Claude Code, Codex and Cursor
- refers-to: internal/dock/programs.go :: programs, locate, childEnv, signedIn, statusCache
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

A program is looked for on `PATH` and then where installers put it when an app started from the Finder has a short `PATH` (`~/.local/bin`, `~/.claude/local`, `~/.npm-global/bin`, `~/.bun/bin`, `~/.volta/bin`, `~/.cursor/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, `%APPDATA%\npm`). Found and `--version` answering means installed; the version is cached per path, modification time and size. Signed in: Claude Code is yes with `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN`, else `claude auth status` (`loggedIn`), as FormVis does; Codex reads `codex login status`; Cursor reads `cursor-agent status`; anything unclear is null, which the module words as "cannot tell". Each check has five seconds and the whole answer is kept 30 seconds (`?fresh=1` asks again). The child's environment drops every `FORMLEDGER_` variable (the key file, key home and desktop key live there), puts the program's own folder and the folders above on `PATH`, and sets `TERM`, `COLORTERM`, `FORMLEDGER_TERMINAL=1` and `FORMLEDGER_ENGINE_URL`. FormLedger has no MCP server, so no tab gets a token or an MCP entry (clause 11 does not arise) and there are no consent questions. A Claude Code prompt is an argument after `--`; a resume id must match `[A-Za-z0-9_-]{1,200}`. A live Claude Code tab is reused unless a resume is asked for, and a prompt is typed into it.

### internal/dock/ws.go · a WebSocket without a dependency
- refers-to: internal/dock/ws.go :: upgradeCheck, upgrade, wsConn.read, wsConn.write
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

RFC 6455 server side only: the handshake through `http.ResponseController.Hijack` (it unwraps the access-log recorder), masked client frames up to 1 MiB with continuation, ping answered, close echoed, unmasked server frames with a ten second write deadline. Output goes as text frames and the exit as a binary frame `{"type":"exit"}`, so shell output is never read as a control message (FormVis's framing). Every attach first sends the scrollback, even when empty, so the window knows the engine answered (clause 7). The window sends `{"type":"input","data"}` and `{"type":"resize","cols","rows"}`; anything else is ignored.

### internal/dock/module.go · the routes
- refers-to: internal/dock/module.go :: Mount
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`GET /api/terminal` (`{terminals: [{id,title,cwd,alive,kind}]}`), `POST /api/terminal` (shell, `{cols,rows}`), `POST /api/terminal/claude` (`{cols,rows,prompt?,resume?}`), `POST /api/terminal/agent` (`{kind: codex|cursor, cols, rows}`), `POST /api/terminal/{id}/resize`, `POST /api/terminal/{id}/restart`, `DELETE /api/terminal/{id}`, `GET /api/terminal/{id}/stream` (WebSocket), `GET /api/agent/status` (`{claude,codex,cursor}` each `{installed,version,install,signedIn,said?,title}`, FormDeck's shape). A missing program answers 409 `program_missing`, which the adapter maps to `notInstalled`. Shells and programs start in the user's home folder (the data folder if there is none), never in the data folder's books.

### internal/dock/programs.go, internal/dock/module.go · Antigravity as the fourth agent program
- refers-to: internal/dock/programs.go :: programs; internal/dock/module.go :: openAgent
- kind: rationale, removed-code
- logged: v0.15.1 · 2026-12-01 (EST)

The Form shell standard, line 3, lists Claude Code, Codex, Cursor and Antigravity tabs when installed. FormLedger 0.15.0 had the first three only. Antigravity is FormVis's fourth program (`backend/app/services/agent_lookup.py`): the executable `agy`, the install line `curl -fsSL https://antigravity.google/cli/install.sh | bash`. It joins `programs`, so `/api/agent/status` now answers `{claude,codex,cursor,antigravity}` and `POST /api/terminal/agent` takes `kind: antigravity`. It is looked for on `PATH` and the same install folders as the others and has no sign-in probe, so `signedIn` is null ("cannot tell"). FormVis writes an MCP entry into Antigravity's own folder for its tab; FormLedger has no MCP server, so nothing is written, as for the other programs. Removed: the refusal text `"the agent program must be codex or cursor"`, now `"the agent program must be codex, cursor or antigravity"`.

### internal/agent · agents do what the person at the window can do
- refers-to: internal/agent/module.go :: Mount, changes, live, ask; internal/agent/call.go :: call, routeClass, commandClass, blocked, compactResponse; internal/agent/jobs.go :: jobs, consents
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

The owner's rule (2 Dec): Claude Code and the other agents must be able to do everything a user can in FormLedger. Before this, agents had only `formledger cli` with a hand-made app token; the window's command registry was unreachable, nothing told the window about changes made elsewhere (views cache their data on first show), and the dock's shared Consent dialog was never wired. Design, the general one rather than a tool per screen: one module that (a) streams a `change` event after every successful unsafe `/api/` request (a middleware added from `Mount`, inside the auth middleware so the principal is known; quiet for the stream, the bridge, terminals and sign-in), (b) relays the window's command registry to agents (the window posts its catalogue; a run is pushed to the newest window of the same user over the same stream and its answer posted back), (c) runs any engine route for an agent through the full router (`router.Handler()` built once on first use, so every middleware, the auth middleware and each route's own `Require` see the caller's own `Authorization` header and cookies; no scope is widened), and (d) holds approval-class actions until the owner answers in the window.

Approval classes are decided on the server, not trusted from the window: any DELETE, a last path segment of post, cancel, allocate, amend, confirm, lock or unlock, `POST /api/invites`, `/api/account/lock`; for window commands the same words in the id after the first segment plus `invites.*`, `account.lock`, `session.logout`, `app.quit`, `window.close`, `app.reload`, or the window's own `risky` flag. Blocked outright: sign-in, set-up, unlock, invitation accept, claim, app tokens, key backup, terminals, the agent routes themselves and the stream (`blockedPrefixes`), and the window commands `session.setup`, `session.login`, `session.unlock`, `invite.accept`, `account.claim`. With no window open an approval-class call is refused with `consent_needs_window`. "Always allow" is kept in memory per credential (token id, or the session's user) and class, until restart, never on disk. FormLedger sends no mail and makes no outbound request, so there is no external class.

Every call or command is a job; the handler waits up to `wait` (default 15 s, at most 60) and otherwise answers the job id for `GET /api/agent/jobs/{id}`. Finished jobs are dropped after ten minutes. Answers are compacted on the server: any JSON array longer than the limit (default 50, at most 500) is cut and its full length reported under `truncated` with its JSON path, strings cut at 4000 characters, text at the limit's lines, and binary bodies replaced by their type and size. The stream sends a comment every 20 s and ends on shutdown through `Stop`, so `srv.Shutdown` does not wait on it.

The direct `formledger cli` with a token is unchanged: it is the owner's own scripted path and keeps its existing role and scope checks. Writes made through `formledger cli mcp` (including its `ledger_cli` tool) go through `/api/agent/call` and so through approval, because the MCP client sets `Client.Agent`.

### internal/cli/mcp.go · formledger cli mcp
- refers-to: internal/cli/mcp.go :: mcpTools, mcpServer, viaAgent; internal/cli/cli.go :: run; internal/cli/client.go :: Do, NewClient, apiFailure
- kind: rationale, alternative
- logged: v0.15.2 · 2026-12-03 (EST)

The MCP server is a `cli` group, not a top-level command, so it lives with the HTTP client that already holds the token handling and the one-writer rule, and `cmd/formledger/main.go` (ledger-startup's file this release) is untouched. It speaks newline-delimited JSON-RPC 2.0 on stdio, answers `initialize` (echoing the client's protocol version, with instructions), `tools/list`, `tools/call`, `ping` and empty resource and prompt lists, and runs calls concurrently so a call waiting for approval does not block a read. Tool text is cut at 24000 characters. `Run` became `(*env).run` so `ledger_cli` can run any cli command into a buffer with the agent client. Alternative not taken: a streamable HTTP `/mcp` on the server, which would need its own token handling inside the engine and would be reachable from any process on the machine without the user adding it to their agent. `NewClient` now falls back to `FORMLEDGER_ENGINE_URL`, which the dock sets in its terminals, because the desktop app may move to a free port.

### internal/auth/tabtokens.go, internal/dock/module.go · a token per agent tab
- refers-to: internal/auth/tabtokens.go :: MintTabToken, RevokeTabToken, SweepTabTokens; internal/dock/module.go :: openProgram, claudeMCP, Mount
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

The orchestrator's decision, on FormCite's precedent (its dock issues a write token per agent tab, host "FormCite dock", hashed, revocable, listed under the owner's tokens): Claude Code in the dock must work with no setup. `api_tokens` has no host column and no migration is added for one, so a tab token is marked by its name suffix `" tab, FormLedger dock"`; only tokens with that suffix can be revoked by `RevokeTabToken`, so a token the owner made by hand is never touched. The token belongs to the owner who opened the tab (the dock is owner-only and loopback-only), scope write; role checks and the approval classes still apply to everything it does. It is created and revoked in one transaction with an audit row whose actor is `FormLedger dock`. Revocation runs from the session's `onClose`, so closing the tab, closing all tabs on shutdown, or the dock's own close all withdraw it; if the server dies without closing, `SweepTabTokens` at the dock's `Mount` withdraws what is left ("left from an earlier run"). Restarting a tab keeps its token. Claude Code gets `--mcp-config` with a stdio server whose command is `os.Executable()` (the desktop sidecar is the same binary, so `cli mcp` exists there) and the token as `${FORMLEDGER_TOKEN}`, expanded by Claude Code from the tab's environment, so the secret is not in any process's argv. Codex, Cursor and Antigravity get the same environment (so `formledger cli` works) but no MCP entry yet: their config overrides were not checked against their current versions here.

### internal/dock/programs.go, internal/dock/winstart.go · the family finder 1.2.0, ported
- refers-to: internal/dock/programs.go :: programs, program.line, program.installArgv, program.dirs, locate, run; internal/dock/winstart.go :: startArgv, startWords, shimTarget, cmdSafe; internal/dock/shortname_windows.go :: shortName
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

FormLedger has no copy of the family's `agent_lookup.py`; its finder is this Go code, so finder 1.2.0 (SHA-256 `83cce4f6826747d70ade7f0340e69602187ca27b8e386e0f913ac06b5bfd911b`) is followed by hand. The table gains Grok (`grok`, `curl -fsSL https://x.ai/cli/install.sh | bash`, Windows `irm https://x.ai/cli/install.ps1 | iex`, folders `~/.grok/bin`, `%USERPROFILE%\.grok\bin` and `%LOCALAPPDATA%\Programs\grok`), each maker's Windows install line (Cursor's is `irm 'https://cursor.com/install?win32=true' | iex`) and the per-program install folders of 1.2.0 (`home` for macOS and Linux, `win` as `home:`, `local:` or `roaming:` plus a path). Claude Code's install line is now Anthropic's own installer, as in 1.2.0, not npm. `program.line` is the line for this system and is what the status route reports; `installArgv` is the words that run it in a terminal tab: PowerShell with `-Command` on Windows (an .exe, so no cmd.exe reads the line), the login shell with `-l -c` elsewhere.

Windows starts a `.cmd` or `.bat` through cmd.exe, which acts on `& | < > ^ ( ) ! % "` and drops the quotes of a spaced program path when another word is quoted. `startArgv` is the 1.2.0 `start_argv` for Windows: an npm, pnpm or bun shim is started as the node or bun script (or the .exe) it names, as an argv list; any other batch file goes through `COMSPEC /c` only with words `cmdSafe` passes, and when a spaced program path meets another spaced or empty word, every spaced word is first given by its short (8.3) name and checked again. On macOS and Linux the words are returned unchanged (FormLedger starts programs directly with the PATH `childEnv` builds, not through a login shell). The `--version`, `auth status` and `login status` checks go through it now; a refusal there reads as "found but does not start". The regular expressions are the ones in `agent_lookup.py` 1.2.0, translated to Go's syntax; `progValue` is anchored because Go has no `fullmatch`.

### internal/dock/grok.go, internal/dock/module.go, web/src/dock-adapter.ts · Grok as the fifth agent program
- refers-to: internal/dock/grok.go :: grokConfig, grokForget, sweepTabFiles, writePrivate; internal/dock/module.go :: openProgram, openAgent, Mount; web/src/dock-adapter.ts :: Extra, PROGRAMS, KINDS, tabs
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

Grok Build (`grok`) reads its MCP servers from a project `.mcp.json`, in Claude Code's format, so a Grok tab gets what a Claude Code tab gets without a command-line flag: its own folder `<data>/agent-tabs/grok/<random>` (0700) as the working folder, holding `.mcp.json` (0600) with the `formledger` stdio server (`<this binary> cli mcp`) and the tab's token, URL and agent name in its `env`. The token is literal there because nothing says Grok expands `${VAR}` in that file; the file is readable by the user only and the token dies with the tab. On close the entry is taken out only if it still holds this tab's token, other entries are kept, and the file and folder go when nothing else is in them. `Mount` removes `<data>/agent-tabs` after `SweepTabTokens`, so files left by a crash (whose tokens that sweep has just withdrawn) do not stay. `signedIn` is null: Grok has no status command that says so. The window lists `grok` in `tabs().builtin`, its kind union and `agentStatus()`; `POST /api/terminal/agent` takes `kind: grok`. Removed refusal text: `"the agent program must be codex, cursor or antigravity"`.

### internal/dock/launch.go, internal/dock/module.go · every program the dock starts has a Windows route
- refers-to: internal/dock/launch.go :: claudeConfig, claudeWords, startClaude, privateFile, forgetFiles, session.typeWhenReady; internal/dock/module.go :: openProgram, openClaude; internal/dock/session.go :: session.total
- kind: rationale, removed-code
- logged: v0.17.0 · 2026-12-11 (EST)

Before: Claude Code was found as `claude.cmd` on a Windows npm install and started with `--mcp-config <inline JSON>` and `--append-system-prompt <tabNote>`, and a first prompt as `-- <prompt>`, with no check; Windows runs a `.cmd` through cmd.exe, which strips and acts on the quotes and `%`, `&`, `(` in such words. Now, following formpdf's `claude_code.py` (`note_file`, `beside`, `plain`, `windows_words`, `launch`, `type_when_ready`):

- The connection settings always go in a private file, `<data>/agent-tabs/claude/mcp-<id>.json` (0600, folder 0700), whose path is passed; the token stays `${FORMLEDGER_TOKEN}` from the environment. It goes when the tab closes, and `Mount` sweeps the folder after a crash.
- Every start goes through `startArgv` (an npm shim becomes `node cli.js`, so most installs never meet cmd.exe at all).
- If the words are still refused on Windows: the note goes in `note-<id>.txt` beside the settings with `--append-system-prompt-file`; the program, settings and note paths take their short names; if a path still has a space, the two files are copied privately into `.formledger-tab` inside the tab's working folder and passed by relative path; and if only the first prompt is refused, the tab starts without it and the prompt is typed in as one bracketed paste once the screen has been still for 1.5 s (`total` counts every byte the tab printed, so a scrollback at its cap still shows movement). A refusal is shown only when no route is left.
- Codex, Cursor, Antigravity and Grok start with their path alone, which `startArgv` covers (shim, or short name for a spaced path).

On macOS and Linux the first route is the one taken; the only change there is the settings file in place of inline JSON. Removed: `claudeMCP(url) []string`, which returned `[]string{"--mcp-config", string(cfg), "--append-system-prompt", tabNote}`, and the `args` parameter of `openProgram`. The embedded terminal still needs a PTY, and `creack/pty` 1.1.24 has none on Windows, so on Windows the tabs answer `pty_unsupported` today; these routes are ready for when it does (logged in the sprint's bug list).

### internal/dock/module.go · the shell tab on Windows
- refers-to: internal/dock/module.go :: loginShell, openShell
- kind: fix
- logged: v0.17.0 · 2026-12-11 (EST)

Read through for the suite: a shell tab is the person's shell started alone as an argv list, with the home folder given as the process's working folder (`cmd.Dir`), so a folder with spaces is never a word cmd.exe reads and no app-made word reaches cmd.exe. Fixed: a `COMSPEC` that was quoted, padded or named no file was started as it was and the tab failed; now it is trimmed and checked, and otherwise the shell is `cmd.exe` on PATH, then PowerShell. Removed: `if c := os.Getenv("COMSPEC"); c != "" { return []string{c} }`.

### internal/dock/module.go · messages from the window never ride the command line
- refers-to: internal/dock/module.go :: openClaude; internal/dock/launch.go :: pasteOn, pasteOff
- kind: fix, rationale
- logged: v0.17.0 · 2026-12-11 (EST)

FormLedger has no Chat pane (the adapter gives no `chat`), so the family's "Chat on standard input" has nothing to move here; the one place a person's words reach Claude Code is the dock's ask line, through `POST /api/terminal/claude` with `prompt`. A new tab takes it as its first prompt (the Windows route above types it in when cmd.exe would refuse it). A tab that is already running had it written as typed keys with each line break turned into `\n` and a final `\r`, so a message of several lines could be sent at its first line break by Claude Code's input box. It is now one bracketed paste (`ESC [200~` ... `ESC [201~`) and then `\r`, with any end-of-paste marker inside the text dropped so the text cannot close the paste early. Removed: `live.write(strings.ReplaceAll(strings.ReplaceAll(b.Prompt, "\r\n", "\n"), "\r", "\n") + "\r")`.

### internal/dock/module.go, internal/dock/session.go · Install buttons
- refers-to: internal/dock/module.go :: install, forgetStatus, Mount; internal/dock/session.go :: launch.shown, launch.exit, registry.live, session.restart; internal/dock/programs.go :: program.installArgv
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

`POST /api/terminal/install` `{kind, cols, rows}` opens a terminal tab titled "Install <Program>" that runs `program.installArgv()` (PowerShell `-Command <line>` on Windows, the login shell `-l -c <line>` elsewhere), the way formpdf's `agent_programs.py` `install_tab` does. It sits under `/api/terminal`, so the dock's guard applies (owner, this computer, never an agent credential), and the agent module's block on terminal routes covers it too. A kind the table does not know is refused (`bad_kind`), and one with no line for this system answers `no_install`. The command is shown at the top of the tab as `$ <line>` (`launch.shown`, kept in the scrollback before the program prints and again after a restart), because `-c` and `-Command` do not echo it. The tab's engine kind is `install`, which the adapter shows as a shell tab and which keeps it out of the shell numbering; while one install tab is alive a second request returns it (one install at a time, as the dock also enforces). When the program ends, `launch.exit` drops the cached program status before the exit frame goes out, so the dock's next status call, which it makes on that frame, looks for the program again and the dock opens it if it is there now.

### internal/dock/console.go, console_unix.go, console_windows.go · terminals on Windows through ConPTY
- refers-to: internal/dock/console.go :: console; internal/dock/console_unix.go :: startConsole, ptyConsole; internal/dock/console_windows.go :: startConsole, spawnAttached, envBlock, conPTY; internal/dock/session.go :: session.tty, spawn, pump, stop, write, resize
- kind: rationale
- logged: v0.18.0 · 2026-12-11 (EST)

A session no longer holds an `*os.File` and an `*exec.Cmd`; it holds a `console` (read, write, resize, wait, kill, close), started by `startConsole`. On macOS and Linux (`!windows`) that is creack/pty exactly as before: `exec.Command` with the launch's folder and environment, `pty.StartWithSize`, `pty.Setsize`, `cmd.Wait`, `Process.Kill`, and `pty.ErrUnsupported` still answers 501 `pty_unsupported`. On Windows it is the pseudo console (ConPTY, Windows 10 1809 and newer) through golang.org/x/sys/windows (BSD-3-Clause), adapted from form.md 0.66.0 `internal/claudecode/console_windows.go` and formsocial's `internal/agentrun/console_windows.go`: two anonymous pipes, `CreatePseudoConsole` at the tab's size, then `CreateProcess` with `EXTENDED_STARTUPINFO_PRESENT` and `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`. `STARTF_USESTDHANDLES` with no handles is set on purpose, so a server started with redirected output (the desktop app's windowless engine) does not hand its own standard handles to the child instead of the console's. The command line is `windows.ComposeCommandLine(argv)`, the same per-word quoting `os/exec` uses, so the Windows start routes from 0.17.0 (`startArgv`, the `cmd.exe /c` form for batch files, the shim targets) reach the program word for word as they were written for. An empty folder passes no folder (CreateProcess refuses an empty string); the environment block is UTF-16, `CREATE_UNICODE_ENVIRONMENT`, with SYSTEMROOT added from the server's own when the launch has none (Windows programs fail without it). A watcher waits on the process, keeps its exit code and closes the pseudo console, which ends the output pipe so `pump` sees the end and calls `Wait`; `Close` closes both pipe ends and the console, `Kill` terminates the process only while it has not exited, under the same lock the watcher takes. An older Windows without `CreatePseudoConsole` answers 501 `pty_unsupported` with a message naming Windows 10 1809. `stop` keeps its order: close the terminal, then kill the child. `errNoPTY` stays in session.go for the unix side.

### internal/formsecrets/formsecrets.go · Store

- refers-to: internal/formsecrets/formsecrets.go :: New, Store.Get, Set, Delete, Names, MigratePlain, Where; internal/userfile/userfile.go :: Write; internal/secrets/secrets.go; internal/settings/settings.go :: Service
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

CONTRACTS.md C5, the key storage rule, follows `/home/claude/sprint/shared/form_secrets.py` call for call; the Go text is FormNET 0.13.0's reviewed port, unchanged but for its import path. Order: the system keychain through go-keyring (service `formledger`, a `.names` entry with names only); only when the keychain does not answer, `<data>/secrets.sealed` (AES-256-GCM, magic `FSS1`, 12-byte nonce, the app id as associated data, mode 0600 through `userfile`), its 32-byte key in `secrets.key` under the user config folder (`$XDG_CONFIG_HOME/formledger`, `~/Library/Application Support/formledger-keys`, `%APPDATA%\formledger-keys`), never the data folder: `New` refuses when the two are the same. On Android the app hands in the data key it unwrapped with its Keystore key and no key file exists. A missing key file beside an existing sealed file, a file that does not open, or a keychain that refuses is an `*Error` whose text never holds a value, never "no key"; nothing is rewritten after a failed read, so a later write cannot drop other names. A value found in the file once a keychain answers moves into the keychain on first read. The old `secrets.Box` (`secret.key` written in hex beside the database it sealed) and the settings' `Secret` kind were never wired to a caller; both are gone so nothing can store a key that way again. `secrets` keeps only the token helpers.

### internal/providers · Service, Module

- refers-to: internal/providers/providers.go :: Presets, Service.Setting, Save, SetKey, Models, wire; internal/providers/chat.go :: Turn; internal/providers/routes.go :: Module; internal/settings/providers.go :: ProviderSetting, SetProviders; internal/agent/call.go :: blockedPrefixes
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

CONTRACTS.md C2. FormLedger had no language model feature, so it gains the setting and the assistant's one call; `providers.go` and `chat.go` are FormNET 0.13.0's reviewed package with the setting read from FormLedger's settings table (`providers` and `assistant`, JSON text, listed in `settings.Defs`) instead of a settings file, and FormLedger's own instructions. Every preset in the table's order (OpenCode at `https://opencode.ai/inference/openai/v1`, a stored `https://opencode.ai/zen/v1` kept working; OpenCode Go; Anthropic on Messages; OpenAI; xAI; Google; OpenRouter; Ollama and LM Studio with editable addresses) plus up to 20 of the owner's own. OpenCode's wire per model: `gpt-` on `/responses`, a model list entry that says Anthropic on `https://opencode.ai/inference/anthropic/v1/messages`, the rest chat completions. Keys only in the key store under `provider:<id>`, sent only to that entry's base URL; the key route answers with a fixed sentence on a bad body so a decoder error can never quote a key. Routes need the owner's signed-in session (`auth.Session` refuses app tokens), and `/api/agent/call` refuses `/api/providers` and `/api/assistant`, so no agent can read or change a key or spend the owner's provider. `assistant.enabled` is false until the owner turns it on.

### internal/formsecrets/known.go · Known

- refers-to: internal/formsecrets/known.go :: Known, noteLocked, dropLocked, adoptLocked; internal/formsecrets/formsecrets.go :: Get, Set, Delete, MigratePlain; internal/providers/providers.go :: HasKey
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

`keys.json` in the data folder (0600) lists which keys are saved and the last four characters of a provider key, never a key, so Preferences answers without the system keychain. Only names that start with `provider:` get their last four written: the ledger's own at-rest key goes through the same store on Android and nothing of it may be on disk in the clear. A key read once is held for the session. The first start after the update fills the list from the store's own names; a key the store no longer has leaves the list at its next use. This file differs from FormSocial's in that name test only.

### internal/posting/owner.go · checkNoOwner, ReversalOf, ReverseForDocument

- refers-to: internal/posting/owner.go; internal/posting/cancel.go :: Service.Cancel; internal/{invoicing,billing,delivery}/cancel.go, internal/{payments,paymentsmade}/post.go, internal/purchaseflow/rcancel.go; internal/reports/verify.go :: documents_have_live_entries
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

A document's entry could be cancelled on its own, which left the document posted and owed with nothing in the ledger, and no way back. The guard sits in `Service.Cancel` and not in `ReverseIn`, which the documents themselves call. The tables are named in SQL here because the document packages import posting, not the other way round; a new document table with a `journal_entry_id` joins `ownerSQL` and the check in verify.go. Books already hurt: the documents call `ReverseForDocument`, which takes a reversal that is already there in place of failing, and a receipt or delivery note then dates its stock moves with that reversal, so stock and ledger agree on every day.

### internal/reports/statements_routes.go · balanceSheetRoute

- refers-to: internal/reports/statements_routes.go :: balanceSheetRoute; web/src/ui/views/statements.ts :: mountExport params; internal/cli/statements.go :: statementBS
- kind: warning-context
- logged: v0.20.2 · 2026-12-25 (EST)

Supersedes the last sentence of the note on `profitAndLossRoute`. The route read only `as_of` while the window's export and docs/EXPORT.md say `asOf`, and an unknown parameter is ignored, so the balance sheet CSV was always today's. `asOf` is the name now, as on every other report; `as_of` is still read because the window's statement call, the command line and people's scripts send it.

### internal/salesflow/depend.go · checkNoLiveDelivery

- refers-to: internal/salesflow/depend.go :: checkNoLiveDependent, checkNoLiveDelivery; internal/salesflow/amend.go :: checkAmendable; internal/delivery/post.go :: checkOrderStands
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

B-DOC-09. Delivery notes came after the selling chain and live in their own table, so cancelling or amending a delivered order was not refused and the goods could leave twice. The invoice check stays first so its messages do not change. `checkAmendable` now asks for a cancelled order too: only books from before this version hold a cancelled order whose note is still posted, and amending one would deliver it again. `checkOrderStands` is the mirror of the goods receipt's own `not_confirmed` check, for a draft note such books may hold.

### internal/orderlink/orderlink.go · Side.CheckParty, Side.CheckWithinOrder

- refers-to: internal/orderlink/orderlink.go; internal/{sales,purchase}/draft.go :: Update; internal/invoicing/post.go, internal/billing/post.go :: Post; internal/purchaseflow/post.go :: PostReceipt
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

B-SELL-05. A draft made from an order kept its link whatever was typed into it, so an order counted as invoiced by a bill for someone else or for far more. Only documents made from an order are held to it (`d.kind <> 'order'` leaves an order made from a quote, and an amendment, free). The party is refused when it is changed; the quantity only at posting, summed per item over all lines, because a draft is allowed to be unfinished. A line without an item cannot be compared with the order and stays free, so freight and fees can still be added. The five callers share one package because the sales and purchase tables differ in names only.

### internal/posting/cancel.go · ReversalDate

- refers-to: internal/posting/cancel.go :: ReversalDate, Today; internal/posting/compose.go :: ReverseIn; internal/delivery/cancel.go; internal/purchaseflow/rcancel.go; internal/templates/module.go :: use; web/src/engine/format.ts :: cancelDay
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The server's default day stays US Eastern: a hosted server's own zone is often UTC, so `time.Local` would be wrong there, and a company time zone is the owner's to add. The window knows the person's day and now sends it. A reversal before its entry left the ledger negative for the days between, so an earlier date is refused; with no date given the later of today and the entry's own day is taken, which also keeps a document dated ahead cancellable.

### internal/stock/ledger.go · refuseShortDay, refuseStrandedValue

- refers-to: internal/stock/ledger.go :: refuseShortDay, refuseStrandedValue; internal/stock/seam.go :: IssueIn, ReverseIn; internal/stock/itemstock.go :: PutItemStock
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

`refuseNegative` reads the quantity after the last move whatever its date, so a delivery dated before its receipt passed and the days between went negative. `refuseShortDay` runs after it and sums the moves by date from the document's day on; the value rule (the average at the moment of posting) is unchanged. `refuseStrandedValue` guards the other half of the mirror rule: a receipt goes back at its own cost, so after a sale at the average it could leave 0 units worth -5.00 and the next sale took the error. Posting the difference to cost of sales would keep the cancel possible but adds a ledger line nobody asked for; refusing loses nothing. The comparison with the state before the original move lets a receipt be undone on an item that already carried such a remainder. Both stay silent with negative stock allowed. `PutItemStock` refuses another inventory account under stock for the same reason: nothing moves the value along.

### internal/delivery/load.go · noteColumns currency

- refers-to: internal/delivery/load.go :: Note.Currency, noteColumns; internal/export/module.go :: delivery-notes; internal/snapshot/queries.go :: documents, document_lines
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

A note keeps no currency of its own. Its value is stock value, so the currency is the journal entry's, not the order's, which may differ. Without the field the CSV fell back to `money.DefaultCurrency` and wrote 500 yen as 5.00 USD; the snapshot took the order's currency for the same figure and does not any more.

### internal/reports/totals.go · sideTotals, oneCurrency, perCurrency

- refers-to: internal/reports/totals.go; internal/reports/{trial,activity,statements,cash,series,series_routes}.go; internal/{receivables,payables}/reconcile.go; internal/stock/queries.go :: Value, ReconcileAt; internal/cli/output.go :: totalsOf
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Rule 4 of docs/ledger/money.md. Every report total was a sum over all accounts, so yen were added to cents. Each now answers `totals`, one row per currency. The old single fields stay as they were for books in one currency and are omitted, not zero or null, when a second currency has a figure, so a script that reads them fails instead of getting a wrong number. A currency counts only once an account in it has a figure: an unused yen account changes nothing. Roll-up rows split by the children's currency, not the group's own label. The dashboards keep to one currency and name the others (`leftOut`); `baseCurrency` now asks first which currency most posted-to accounts have, because the starter chart is in USD and a company that posts only in yen would otherwise see zeros.

### internal/cli/payments.go · partyCurrency, priceCurrency

- refers-to: internal/cli/payments.go :: partyCurrency, priceCurrency, paymentNew; internal/cli/paymentsmade.go :: payNew; internal/cli/sales.go :: salesNew; internal/cli/purchase.go :: purchaseNew
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

`payment new` and `pay new` looked for the party on the first page of 50 and read the amount as US dollars when it was not there or the call failed, and `sales new` and `purchase new` read prices as US dollars unless told otherwise, so 5000 for a yen party became 500000. The party is now searched by code through every page and then by id, and no answer is an error: a figure is never read in a guessed currency. A `--currency` that is not the party's stops the command. The party is only asked for when a line has a price.

### internal/coa/starter.go · LoadStarter

- refers-to: internal/coa/starter.go :: LoadStarter; internal/coa/module.go :: starter; internal/cli/accounts.go :: accountsStarter; web/src/engine/fiscal.ts :: setUpBooks
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The starter chart was always in US dollars, and the currency of an account can never change, so a company that keeps its books in another currency could not use it. The route takes an optional `currency` for every account of the chart; a call without a body or without the field gets US dollars as before. A code that is not in the ISO table is refused by `Create` and the transaction leaves no account behind.

### internal/series/series.go, internal/posting/number.go · InYear, freeLabel

- refers-to: internal/series/series.go :: Next, InYear, freeLabel; internal/posting/number.go :: nextNumber; internal/store/migrations/0008_numbering.sql :: UNIQUE (prefix, label)
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Two fiscal years that start in one calendar year both wanted the label `2026`, and the second unique key made every first posting of the later one an internal error. The label is now chosen only when the year has no series row yet: the year, else year and month, else the start date, which no two years share. A label also counts as taken when an earlier fiscal year starts in that same year or month, so every prefix of the later year reads alike even when the first year never used that prefix. Rows and numbers that exist keep their label. Journal entries and documents take numbers from the same function, so it steps the row with an UPDATE first and inserts only when there is none.

### internal/agent/module.go, internal/agent/call.go, internal/auth/tabtokens.go, internal/store/migrations/0020_agent_tokens.sql · gate, routePath, KeepForAgents

- refers-to: internal/agent/module.go :: gate, approvedKey, signed; internal/agent/call.go :: routePath, call; internal/auth/service.go :: AgentToken; internal/auth/tabtokens.go :: MintTabToken, KeepForAgents; internal/auth/users.go :: handleCreateToken; internal/cli/client.go :: NewClient, Do; internal/cli/mcp.go :: announce
- kind: rationale, alternative
- logged: v0.20.2 · 2026-12-25 (EST)

The owner's decision: posting, cancelling and deleting need a person's yes on every path an agent can take. The bridge alone cannot promise that, so the engine holds to it: `gate` refuses an approval-class route to an agent's token unless the request is the bridge's own inner call, which carries the class the owner allowed in its context. A context value cannot come from outside the process, and the class has to match the route's own. `api_tokens.agent` says whose token it is: dock tabs, tokens made with the scope `agent`, and any write token from its first use on `/api/agent/*`. The MCP server reads `/api/agent` as soon as it is initialized, so the mark is there before the first tool call; without a server or a token that read fails in silence, as before. The class comes from the decoded path, segment by segment, as the mux matches it, and the target is written again from it, so the dialog shows the route that runs. `formledger cli` names itself from `FORMLEDGER_AGENT` and sends a refused `consent_required` through the bridge, so one command works in a dock tab and in a terminal.

Alternatives not taken: a dialog for every app token, which would stop the owner's own scripts and the command line walk-through with no window open; and only the dock's tokens, which would leave out agents connected over MCP outside it. This replaces the sentence of v0.15.2 that the direct `formledger cli` with a token is unchanged: it is, for a token no agent has used.

### internal/cli/mcp.go, internal/cli/client.go · viaAgent, direct, Wait

- refers-to: internal/cli/mcp.go :: viaAgent; internal/cli/client.go :: direct, pollWait, mcpWait, shellWait, agentLimit; internal/agent/module.go :: reply
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The client hung up after 30 seconds while the server held the answer for up to 60, so a slow yes read as "does not answer" and the action still ran. `viaAgent` now asks in steps of 25 seconds: 50 in all over MCP, under the 60 seconds many MCP clients allow a call, then the job id; 150 in a terminal, longer than the two minutes a question stays open, since a shell has no `job_status`. Requests to `/api/agent/*` may take 75 seconds, the longest wait plus slack. A request that does run out of time says that it may still be carried out. A failed job keeps the engine's answer in `job_status` too; before, only the first answer had it.

### internal/httpx/origin.go · SameOrigin, LoopbackHost

- refers-to: internal/httpx/origin.go; internal/server/server.go :: Build; internal/auth/users.go :: handleSetup; internal/auth/service.go :: SetLocalOnly; internal/dock/guard.go :: local
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The session cookie is the same for every port of 127.0.0.1 and the set-up route needs no cookie at all, so the request itself has to show that it comes from FormLedger's own page. The check is Go's `http.CrossOriginProtection`: a changing request passes when `Sec-Fetch-Site` says `same-origin` or `none`; without that header its `Origin` must name the request's host; without either header it is no browser (command line, MCP, another program) and passes. `Sec-Fetch-Site` decides first, so a reverse proxy that rewrites `Host` goes on working. It runs before the sign-in middleware; the bridge's inner calls carry neither header. The Vite proxy sets `Origin` to the server's address and passes `Sec-Fetch-Site` on. Set-up asks for one thing more, because it needs neither cookie nor password: while the server listens on loopback, the `Host` must be a loopback name. `LoopbackHost` is the dock guard's own test, moved here so that there is one.

### internal/store/encrypt.go, internal/crypt/key.go, internal/crypt/home.go, cmd/formledger/main.go · Sealed, Remark, EnsureHome

- refers-to: internal/store/encrypt.go :: Encrypt, Sealed, Remark, firstPage, syncFile, sealedURI; internal/cryptvfs/page.go :: Plain, Opens; internal/crypt/key.go :: readMeta, Encrypted, Use, WriteMeta; internal/crypt/home.go :: EnsureHome, ErrKeyMissing; cmd/formledger/main.go :: serve, keyExit; cmd/formledger/keys.go :: androidLedgerKey; src-tauri/src/engine_start.rs :: KEY_CODE
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

`encryption.json` was the only sign that a ledger is encrypted, and it is written after the database is swapped. A stop between the two left books that were taken for plain and never opened again. The first page of the file now decides: a plain SQLite file starts with its known 16 bytes, an encrypted one does not. When the mark is missing or cut off, `Remark` decrypts that one page with the key, looks for the same 16 bytes and only then writes the mark. SQLite is not used for the test, because opening a database with the wrong key could touch its journal. The mark goes through a temporary file that is synced and renamed; `userfile.Write` is not used, since its Windows access list would lock the mark when the books move to another account. The key, the plain copy and the encrypted file are synced before the swap.

`EnsureHome` made a key whenever none was there, also for books that already had one, and the person was told to back up the useless one. With books that are encrypted it now stops with `ErrKeyMissing` and makes nothing. Key trouble ends with exit code 3, not 2: the desktop shell reads 2 as "another copy holds the data folder". The temporary file's address is escaped, because a `%` or `#` in the folder's name made the first encryption fail.

### internal/store/migrate.go · migrate, newer books

- refers-to: internal/store/migrate.go :: migrate
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Migrations only ever looked for versions that were missing, so an older FormLedger opened books of a newer one and wrote into tables whose rules it does not know. A version above the newest known one now stops the start before anything is applied. Versions up to 0.20.1 have no such check.

### internal/settingsapi/settingsapi.go, internal/settings/settings.go, internal/printout/module.go · company settings

- refers-to: internal/settingsapi/settingsapi.go :: Mount, change, checkAccount, checkCleared; internal/settings/settings.go :: Defs, Default; internal/printout/module.go :: companyName; internal/printout/plain.go :: companyLine; internal/cli/settings.go
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The settings had readers and no way to set them, so every page named "FormLedger" as the seller and the advice to set `purchasing.grni_account` could not be followed. `/api/settings` opens four keys and no other: the provider keys and the assistant stay behind their own routes. It writes the table itself, in one transaction with its audit row; readers take the value from the table inside their own transaction, so no cache has to follow. An empty value means the usual one. `instance.name` has no default any more: a page without a name leaves the place empty and says so in a header, which the window and `cli print` turn into a sentence. The snapshot keeps its "FormLedger", since other programs read that file.

`checkCleared` is there because a purchase invoice debits the account the setting names on that day, while its receipt credited the one named earlier: a change in between would leave the amount on the old account for good.
