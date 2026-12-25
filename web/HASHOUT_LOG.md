# HASHOUT_LOG · frontend · formledger

Living log of all comment content, explainers, rationale, TODOs, & removed (hashed-out) code for the web client. Source files stay comment-free per dev-rules `sub-skills/hashout-log/SUB-SKILL.md`; everything they would have said lives here, indexed. This file is also the compressed contextual map of the web side: read it first, then edit code surgically.

Current build version: v0.20.1
Last updated: 2026-12-17 (US Eastern) · v0.19.1 no web change (a release so the Android app is built again, now that formcompiler 0.35.2 reaches Maven Central through Google's mirror); 2026-11-26 · account screens, and the fixes from the throttled browser check

---

## Org-navi-map

```
web/
├── HASHOUT_LOG.md                      this log
├── package.json                        name formledger, scripts dev/build/preview/check
├── package-lock.json                   pinned dev toolchain
├── tsconfig.json                       strict TS for src/
├── tsconfig.node.json                  TS for vite.config.ts
├── vite.config.ts                      ports 5340/5341, host false, /api proxy, icon inlining
├── index.html                          app frame markup, pre-paint theme script
├── oc_install / oc_install.bat         npm ci or npm install
├── boot_frontend / boot_frontend.bat   npm run dev
├── public/
│   └── favicon.png                     the official icon, 64 px
├── dist/
│   └── .gitkeep                        only tracked file of the build output
└── src/
    ├── main.ts                         entry: create engine, mount UI, start
    ├── engine/
    │   ├── index.ts                    createEngine: state, commands, health
    │   ├── state.ts                    keyed state store with per-key watchers
    │   ├── commands.ts                 command registry
    │   └── health.ts                   GET /api/health poller
    ├── ui/
    │   ├── app.ts                      binds nav and status line to the engine
    │   ├── browser-menu.ts             the family's rule for the browser's right-click menu
    │   ├── dom.ts                      ref, setText, setAttr, h, delayedIndicator
    │   ├── icons.ts                    inline currentColor SVG paths
    │   ├── toast.ts                    toast stack
    │   └── theme/
    │       └── tokens.css              z-index layer scale and design tokens
    ├── styles/
    │   ├── main.css                    import order
    │   ├── fonts.css                   Inter faces and metric fallback
    │   ├── base.css                    reset and globals
    │   ├── shell.css                   app frame, sidebar, Home view, status line
    │   └── overlays.css                toast root, toast, icon button
    └── fonts/
        ├── inter-latin-wght-normal.woff2
        ├── inter-latin-ext-wght-normal.woff2
        └── Inter-OFL.txt               font licence
```

---

## Table of contents

- [package.json](#package-json)
- [tsconfig.json and tsconfig.node.json](#tsconfig)
- [vite.config.ts](#vite-config)
- [index.html](#index-html)
- [oc_install, boot_frontend](#scripts)
- [public/favicon.png](#public-favicon)
- [dist/.gitkeep](#dist-gitkeep)
- [src/main.ts](#src-main)
- [src/engine/index.ts](#src-engine-index)
- [src/engine/state.ts](#src-engine-state)
- [src/engine/commands.ts](#src-engine-commands)
- [src/engine/health.ts](#src-engine-health)
- [src/ui/app.ts](#src-ui-app)
- [src/ui/dom.ts](#src-ui-dom)
- [src/ui/icons.ts](#src-ui-icons)
- [src/ui/toast.ts](#src-ui-toast)
- [src/ui/theme/tokens.css](#src-ui-theme-tokens)
- [src/styles/main.css](#src-styles-main)
- [src/styles/fonts.css](#src-styles-fonts)
- [src/styles/base.css](#src-styles-base)
- [src/styles/shell.css](#src-styles-shell)
- [src/styles/overlays.css](#src-styles-overlays)
- [src/fonts/](#src-fonts)

---

## package.json {#package-json}

### package.json · scripts
- refers-to: package.json :: scripts
- kind: rationale
- logged: v0.1.0 · 2026-11-26

`check` runs `tsc --noEmit` for src/ and a second pass over tsconfig.node.json so vite.config.ts is typed too. `build` runs `check` first, then `vite build`. Only dev dependencies: typescript, vite, @types/node (for vite.config.ts). Zero runtime dependencies. The donor's ProseMirror, Yjs, mermaid, katex, markdown-it, highlight.js, xterm, lib0, y-* and Tauri CLI entries were dropped because nothing in the shell imports them.

---

## tsconfig.json and tsconfig.node.json {#tsconfig}

### tsconfig.json · compilerOptions
- refers-to: tsconfig.json, tsconfig.node.json
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from the donor. Strict mode with noUncheckedIndexedAccess and exactOptionalPropertyTypes. The node config allows `.ts` import extensions because vite.config.ts imports src/ui/icons.ts directly.

---

## vite.config.ts {#vite-config}

### vite.config.ts · server and preview
- refers-to: vite.config.ts :: defineConfig
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Dev on 5340, preview on 5341, both `host: false` and `strictPort`. Only `/api` is proxied, to http://127.0.0.1:8340, with the donor's origin rewrite so the server sees its own origin. Preview has no proxy, same as the donor. Output goes to `dist`, which the Go binary embeds.

### vite.config.ts · preview proxy
- refers-to: vite.config.ts :: preview.proxy
- kind: rationale
- logged: v0.3.0 · 2026-11-26

Preview now proxies `/api` to the server the same way dev does. Without it the built client on 5341 got a 404 from /api/health and the status line could only ever say the server does not answer. Found in the first browser check under throttling.

### vite.config.ts · keepDistPlaceholder
- refers-to: vite.config.ts :: keepDistPlaceholder
- kind: rationale
- logged: v0.1.0 · 2026-11-26

`emptyOutDir` wipes dist on every build, so the plugin rewrites `dist/.gitkeep` after the bundle closes. The Go embed needs the folder to exist in a clean checkout.

### vite.config.ts · inlineIcons
- refers-to: vite.config.ts :: inlineIcons
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Replaces `<i data-icon="name">` in index.html with the inline SVG from src/ui/icons.ts at serve and build time, so chrome icons exist at first paint with no script. An unknown name fails the build.

### vite.config.ts · removed donor plugins
- refers-to: vite.config.ts :: plugins
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Dropped from the donor: `iconTable` (emitted .vite/icons.json for the editor), `demoBundles` (demo workspaces), `i18nCatalogs` (virtual:i18n), the `sandbox` and `site` build inputs, `manifest: true`, and the proxies for /api/terminal, /healthz, /notices, /events, /mcp, /files, /oauth, /.well-known, /sync. None of those features exist here.

---

## index.html {#index-html}

### index.html · pre-paint theme script
- refers-to: index.html :: head inline script
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Reads `localStorage["formledger.theme"]` (light, dark or auto; default dark) and sets `data-theme` and `data-theme-pref` on the root before the stylesheet applies, so there is no theme flash. No UI writes that key yet; it is the seam for a future theme setting. Cut down from the donor's script, which also restored sidebar, tabs, density, contrast and accent.

### index.html · font preload
- refers-to: index.html :: link rel=preload
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Preloads the Latin Inter face. With `font-display: optional` and the metric-matched "Inter Fallback", text never reflows if the font misses the first frame.

### index.html · status line
- refers-to: index.html :: p.status
- kind: rationale
- logged: v0.1.0 · 2026-11-26

The status line is in the static markup with a fixed block size and a reserved version column, so filling it never moves anything. It starts empty; "Checking the server" appears only if the first answer takes over 300 ms.

---

## oc_install, boot_frontend {#scripts}

### oc_install, oc_install.bat, boot_frontend, boot_frontend.bat
- refers-to: web/ launch scripts
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from the donor. Install runs `npm ci` when a lockfile exists, else `npm install`. Boot runs `npm run dev`.

---

## public/favicon.png {#public-favicon}

### public/favicon.png
- refers-to: public/favicon.png, index.html :: `link rel="icon"`
- kind: explainer
- logged: v0.5.0 · 2026-11-26

A 64 px copy of the official icon (`assets/brand/formledger_icon_dark.png`, supplied by the owner on 2026-11-26), made by resizing with a Lanczos filter. It replaces `favicon.svg`, a placeholder ledger mark drawn for the scaffold in v0.1.0, which is removed. The link is in the head and reserves no space, so it cannot shift the page. The donor's web manifest was not brought over.

---

## dist/.gitkeep {#dist-gitkeep}

### dist/.gitkeep
- refers-to: dist/.gitkeep
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Empty placeholder. The repo .gitignore keeps `/web/dist/*` out and lets this one file in.

---

## src/main.ts {#src-main}

### src/main.ts · entry
- refers-to: src/main.ts
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Creates the engine with the browser `fetch` and `performance.now`, mounts the UI bindings, then starts the health poller. Replaces the donor's 241-line entry, which wired the editor, sync, dock and extensions.

---

## src/engine/index.ts {#src-engine-index}

### src/engine/index.ts · createEngine
- refers-to: src/engine/index.ts :: createEngine
- kind: explainer
- logged: v0.1.0 · 2026-11-26

State keys: `route` (only "home"), `health`, `checking`. Commands: `nav.home`, `server.check`. No DOM access; the fetch function and clock are injected. `server.check` has no button; it exists so a future palette or shortcut can call it.

---

## src/engine/state.ts {#src-engine-state}

### src/engine/state.ts · State
- refers-to: src/engine/state.ts :: State
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from the donor. Per-key watchers fire only when a value changes by `Object.is`, so UI subscribers patch exactly the node bound to that key.

---

## src/engine/commands.ts {#src-engine-commands}

### src/engine/commands.ts · Commands
- refers-to: src/engine/commands.ts :: Commands
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from the donor. `run` is fire and forget for UI; `invoke` validates typed params and is the seam for agents; `catalogue` lists specs.

---

## src/engine/health.ts {#src-engine-health}

### src/engine/health.ts · HealthMonitor
- refers-to: src/engine/health.ts :: HealthMonitor.probe
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Polls `GET /api/health` every 30 s while up and every 5 s while down, 6 s timeout. "ok" needs a 200, `status: "ok"` and `app: "formledger"`; any other JSON answer is "degraded"; no JSON or a network error is "down". Changed from the donor: path `/healthz` became `/api/health`, the `storage` and `latest` fields were removed, the `app` check was added, and `FetchFn` is declared here instead of in the donor's api.ts.

---

## src/ui/app.ts {#src-ui-app}

### src/ui/app.ts · bindStatus
- refers-to: src/ui/app.ts :: bindStatus
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Writes only `textContent` of the status text and version spans and the `data-phase` attribute of the line. The "Checking the server" text goes through `delayedIndicator`, so a fast first answer never shows it. A warning toast appears once when a server that was up stops answering and is dismissed when it comes back.

### src/ui/app.ts · version prefix
- refers-to: src/ui/app.ts :: bindStatus, setText(version)
- kind: rationale
- logged: v0.3.0 · 2026-11-26

The server reports its version with a leading `v` ("v0.2.0"), so the line showed "vv0.2.0". A leading `v` is stripped before one is added, so either form renders once.

### src/ui/app.ts · server toast stays up
- refers-to: src/ui/app.ts :: bindStatus, toast call
- kind: rationale
- logged: v0.3.0 · 2026-11-26

The warning toast is raised with `durationMs: 0`, so it has no timer. With the default 5 s it vanished while the server was still down; now it stays until the server answers and `dismissToast` removes it.

### src/ui/app.ts · bindNav
- refers-to: src/ui/app.ts :: bindNav
- kind: explainer
- logged: v0.1.0 · 2026-11-26

The Home link dispatches `nav.home`; modified clicks fall through to the browser. The route watcher sets `data-route` on the root and `aria-current` on the link. New for this repo.

---

## src/ui/dom.ts {#src-ui-dom}

### src/ui/dom.ts · removed revealApp
- refers-to: src/ui/dom.ts :: revealApp
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

```ts
let revealed = false;

export function revealApp(): void {
  const tauri = (window as unknown as { __TAURI_INTERNALS__?: { invoke(cmd: string): Promise<unknown> } }).__TAURI_INTERNALS__;
  if (revealed || !tauri) return;
  revealed = true;
  requestAnimationFrame(() => requestAnimationFrame(() => requestAnimationFrame(() => void tauri.invoke("app_ready").catch(() => undefined))));
}
```

Told the donor's desktop wrapper to show its window after three frames. Removed because this slice has no desktop hook; whoever wires the src-tauri side may want it back.

---

## src/ui/icons.ts {#src-ui-icons}

### src/ui/icons.ts · PATHS
- refers-to: src/ui/icons.ts :: PATHS
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Cut to the icons the shell uses: `home`, `close` and the four toast tones from the donor, plus a new `logo` ledger mark. Canonical 24 viewBox, 16 px box, 1.75 stroke, `currentColor`. `iconSvg`, `iconNode` and `isIconName` are verbatim.

---

## src/ui/toast.ts {#src-ui-toast}

### src/ui/toast.ts · toast
- refers-to: src/ui/toast.ts :: toast
- kind: explainer
- logged: v0.1.0 · 2026-11-26

From the donor with the i18n import dropped; the Dismiss label is a plain string. Toasts with the same id update in place instead of stacking. Hover and focus pause the timer.

---

## src/ui/theme/tokens.css {#src-ui-theme-tokens}

### src/ui/theme/tokens.css · z-index layer scale
- refers-to: src/ui/theme/tokens.css :: first :root block
- kind: warning-context
- logged: v0.1.0 · 2026-11-26

The only place a numeric z-index may appear. Every other file uses `var(--z-*)`. Merged from the donor's separate z-layers.css so one tokens file owns both.

### src/ui/theme/tokens.css · themes
- refers-to: src/ui/theme/tokens.css :: :root, :root[data-theme="light"]
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Dark is the default on `:root`; light overrides on `data-theme="light"`. Trimmed from the donor: the named dark variants (studio, night, graphite and the rest), palette colours, tooltip, cover, tab bar and editor tokens. Added `--status-h` and `--version-w` for the reserved status line.

---

## src/styles/main.css {#src-styles-main}

### src/styles/main.css · import order
- refers-to: src/styles/main.css
- kind: explainer
- logged: v0.1.0 · 2026-11-26

fonts, tokens, base, shell, overlays. Loaded by a `link` in head, never by script.

---

## src/styles/fonts.css {#src-styles-fonts}

### src/styles/fonts.css · removed faces
- refers-to: src/styles/fonts.css
- kind: removed-code
- logged: v0.1.0 · 2026-11-26

Kept the two normal Inter faces and the Inter metric fallback. Dropped the Inter italic faces and all JetBrains Mono faces; `--font-mono` now resolves to the system monospace stack.

---

## src/styles/base.css {#src-styles-base}

### src/styles/base.css
- refers-to: src/styles/base.css
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Verbatim from the donor: reset, hidden scrollbars, dotted ground, focus ring, `.icon` box, reduced motion.

---

## src/styles/shell.css {#src-styles-shell}

### src/styles/shell.css · app frame
- refers-to: src/styles/shell.css :: .app, .sidebar, .sb-item, .sheet, .topbar
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Adapted from the donor's shell.css: same two-column grid, sidebar rows on a shared icon and label grid, sheet with a fixed top bar. Removed collapse, resize, drawer, tab bar, crumbs and navigation progress. Below 640 px the sidebar becomes a top strip.

### src/styles/shell.css · status line
- refers-to: src/styles/shell.css :: .status
- kind: rationale
- logged: v0.1.0 · 2026-11-26

Grid of dot, text and a fixed `--version-w` column with tabular numerals, at a fixed `--status-h`, so changing text or version never moves anything.

---

## src/styles/overlays.css {#src-styles-overlays}

### src/styles/overlays.css
- refers-to: src/styles/overlays.css
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Toast root and toast rules from the donor's overlays.css, and `.icon-btn` from the donor's controls.css (used by the toast close button). Tooltip, menu, dialog and popover rules were not brought over.

### src/styles/overlays.css · toast exit
- refers-to: src/styles/overlays.css :: .toast.is-leaving
- kind: rationale
- logged: v0.3.0 · 2026-11-26

A leaving toast fades and slides with opacity and transform only. Collapsing its row (`grid-template-rows: 0fr`) moved the top edge of a bottom-anchored toast every frame and logged six layout-shift entries (CLS 0.00046) when the server came back. The row still collapses when the toast is not the top-most one (`:not(:last-child)` in the column-reverse root), so toasts above it slide down instead of jumping; that case still shifts and has not been seen in this client, which raises only one toast.

---

## src/fonts/ {#src-fonts}

### src/fonts/
- refers-to: src/fonts/*
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Inter variable woff2 files and the OFL text, copied verbatim from the donor (which took them from @fontsource-variable/inter 5.3.0). Vendored files, not an npm package.

---

## Account screens {#account-screens}

### src/engine/session.ts
- refers-to: src/engine/session.ts
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Types for the server's account routes (Me, AuthState, Invite, InviteInfo), the `Api` wrapper that turns `{"error":{"code","message"}}` into an `ApiError` carrying the server's message, and `inviteTokenOf` for `/invite/TOKEN`. No DOM access.

### src/engine/index.ts · session state and commands
- refers-to: src/engine/index.ts :: createEngine
- kind: rationale
- logged: v0.3.0 · 2026-11-26

`screen` starts `pending`; `start()` asks `/api/auth/state`, then the invite path, then `unlock=1`, then set-up, then `/api/me`, and sets exactly one screen. The address comes in through `EngineOptions.location` so the engine never reads `window`. Commands `session.setup|login|unlock|logout`, `invite.accept`, `account.claim|lock`, `invites.create|revoke`, `nav.account` take passwords as params and pass them straight to the request; the store never holds one. `enabled` mirrors the `can` list.

### src/main.ts · location
- refers-to: src/main.ts
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Hands `location.pathname` and `location.search` to the engine.

### index.html · gate screens and Account view
- refers-to: index.html :: .gate, .view--account, .topbar
- kind: rationale
- logged: v0.3.0 · 2026-11-26

All four gate forms and the Account view are static markup, shown by `data-screen` and `data-route` on the root, so the first paint already shows the chosen screen (`data-screen="pending"` paints nothing). The topbar shows role before name so a name that grows after a claim moves nothing; Sign out keeps its box with `visibility: hidden` for the silent desktop owner. In Account the claim panel sits above lock and People, so after a claim it leaves and they enter with nothing moving.

### src/ui/account.ts
- refers-to: src/ui/account.ts
- kind: rationale
- logged: v0.3.0 · 2026-11-26

`bindForm` clears the reserved error line, disables the form's buttons while the command runs, shows the server's message on failure and clears password fields after success. Invitation rows are keyed by id and appended; a withdrawn row stays in place struck through until the next sign-in, so withdrawing never moves the rows below it. After set-up, sign-in, unlock or accepting an invitation the address is replaced with `/`.

### src/styles/account.css
- refers-to: src/styles/account.css
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Gate, card, field, button, switch, People and invitation-row rules. `.form__error` has a fixed two-line block size so a message never pushes the submit button. Imported last from main.css.

### src/ui/icons.ts · lock, user
- refers-to: src/ui/icons.ts :: PATHS
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Two stroke icons drawn for this client: `lock` (unlock screen) and `user` (Account in the sidebar).

### src/ui/app.ts · mountAccount
- refers-to: src/ui/app.ts :: mountApp
- kind: explainer
- logged: v0.3.0 · 2026-11-26

Calls `mountAccount` after the nav and status bindings.

### vite.config.ts · /desktop proxy
- refers-to: vite.config.ts :: server.proxy
- kind: rationale
- logged: v0.3.0 · 2026-11-26

The dev server also proxies `/desktop` so `/desktop/enter?key=KEY` reaches the server and its redirect lands on the dev client.

### src/engine/doclists.ts · DOC_LISTS
- refers-to: src/engine/doclists.ts :: DOC_LISTS, loadPage
- kind: explainer
- logged: v0.7.0 · 2026-11-27

One spec per document list: route, `kind` query, the list key in the answer (`docs` or `notes`), party side, the form view a row opens and the right needed for "New" (`null` where a document is only made from another: delivery notes and goods receipts). Delivery notes answer only `customerId` and a stock `value`, no total or currency, so the party name comes from one cached `GET /api/customers?limit=500` (read again once when a note names an id not in the cache) and the amount column is labelled "Stock value". Only the paged routes (`/api/sales/docs`, `/api/purchase/docs`) give `nextCursor`; delivery notes show the first 100.

### src/ui/views/doclists.ts · listView
- refers-to: src/ui/views/doclists.ts :: listView
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Built once on mount on `mountTable`. The status filter writes the address (`?status=`) and `show` reads it back, so the filter survives a reload; every `show` re-reads the first page and `setRows` patches by id. "Load more" appends with `patchRow`. A sequence number drops answers that arrive after a newer request. A draft has no number and shows "Draft" in the number cell. "New" goes to the form view with `{kind}` and is left out at mount when `ctx.can` refuses.

### src/ui/views/ledger-screens.ts · screens
- refers-to: src/ui/views/ledger-screens.ts :: shell
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Five read-only views share one shell: a filter bar and a status line of fixed height above a `mountTable`, so growing rows push nothing. A filter change re-reads and `setRows` patches by key. A serial number drops an answer that arrives after a newer one. The status line carries the facts that are not table rows: whether the trial balance balances, opening and closing of an account, the tie of stock value to the ledger, and per-currency ageing totals when there is more than one currency (the foot row shows a total only for one).

### src/engine/ledger-screens.ts · money places
- refers-to: src/engine/ledger-screens.ts :: amount
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Amounts are shown with two places for every currency, because `format.money` takes the places as an argument and the engine does not hand the client a currency exponent. A currency with another exponent would be shown wrongly until that is added. The stock screen builds one row per item from the valuation and writes the warehouses and their quantities into one cell from the balances.

### src/ui/views/statements.ts · profitAndLossView
- refers-to: src/ui/views/statements.ts :: profitAndLossView, balanceSheetView, runner, goOrRefresh
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Each view builds its filter bar, status line, one `mountTable` per section and the summary block once on mount; every table is a fixed `--st-rows` rows high and scrolls inside, so a long section never pushes the next one down. The dates live in the address; Show navigates, or re-runs when the address would not change (no `hashchange` fires then). A sequence number drops answers older than the latest request, and the busy mark comes through `delayedIndicator`. The run icon is drawn here rather than in the shared `icons.ts`.

### src/engine/lookups.ts · lookup
- refers-to: src/engine/lookups.ts :: lookup, filterEntries, findById, forget
- kind: rationale
- logged: v0.7.0 · 2026-11-27

One promise per kind, kept for the life of the page and dropped if it fails, so every picker of a kind shares one fetch. Paged routes are followed by `nextCursor` (items) or `next` (customers, suppliers) at 200 a page, up to 50 pages. Filtering puts code or name prefix matches before substring matches and skips inactive records. `forget(kind)` is there for a view that has just created a record.

### src/ui/parts/picker.ts · mountPicker
- refers-to: src/ui/parts/picker.ts :: mountPicker, overlayLayer
- kind: rationale
- logged: v0.7.0 · 2026-11-27

The scaffold has no overlay root besides the toast root, so the picker makes one fixed layer on `body` at `--z-popover` and puts each list there, built on first open with eight rows that are rewritten in place and hidden when unused. The list is placed from the input's rectangle, follows it on scroll and resize while open, and opens upward when there is no room below. Enter on an open list is consumed so the grid does not also act on it. Blur with an empty input clears the value; otherwise the label of the current value is put back. `bare` drops the field label for use inside a grid cell; `input` is exposed for keyboard routing.

### src/ui/parts/linegrid.ts · mountLineGrid
- refers-to: src/ui/parts/linegrid.ts :: mountLineGrid
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Rows are CSS grid rows with fixed column widths and a reserved error strip; the totals block under the grid is a fixed width. Typing writes only the line model and calls `onChange`; subtotal, tax and total cells are written only by `setTotals`, which maps its `lines` to the rows `getLines` last returned (blank rows are left out of `getLines`). Picking an item fills an empty description, the sale price (sales family only, as items carry no purchase price) and the item's tax rate. Enter moves down a row in the same column and adds a row on the last; arrow keys move between rows outside the pickers; Ctrl+Delete or the button removes a row, and the last row is cleared rather than removed. Places come from a short list of zero-decimal currencies, else two, because the client has no exponent table; `setCurrency` was added for a form that learns the currency after mount.

### src/engine/payments.ts · FAMILIES
- refers-to: src/engine/payments.ts :: FAMILIES, getStockDoc, remainder
- kind: rationale
- logged: v0.7.0 · 2026-11-27

One family record per direction carries the route base, the party and account field names (`customer`/`deposit`, `supplier`/`paidFrom`), the position route that lists open invoices, and the permissions, so the list and form code is shared. A delivery note answers only ids for its customer, warehouse and item, so the customer is read once per note and the warehouse and item lists once per page (cached, dropped on failure). A goods receipt is a purchase document of kind `receipt`; its post and cancel go to `/api/purchase/receipts/{id}`. Amounts are read and shown with two places.

### src/ui/views/payments.ts · mountForm
- refers-to: src/ui/views/payments.ts :: mountList, mountForm, mountStock
- kind: rationale
- logged: v0.7.0 · 2026-11-27

The form is built once per direction. The party is a plain select filled once from the party list, not the shared picker. The allocation table is keyed by invoice id: the party's open invoices plus the invoices this payment already allocates to, ordered by number, rewritten cell by cell; typing an amount writes only the remainder. The remainder is the amount less the amounts typed for a draft, and the payment's own unallocated amount less those typed for a posted one. Post saves the draft first, then posts with the typed allocations; Allocate is for a posted payment with money left. Buttons are always present and only enabled or disabled; those the person may not use are hidden from mount. A refusal shows the server's sentence in the reserved error line.

### src/ui/views/docform.ts · mountForm
- refers-to: src/ui/views/docform.ts :: mountForm, formView; src/engine/docform.ts :: SPECS, draftBody, actionState
- kind: rationale
- logged: v0.7.0 · 2026-11-27

One form per family (`sales-doc`, `purchase-doc`) is built on first show from `SPECS`; loading another document writes values in place, and the grid's lines are replaced only when they differ from what the server answered. A line naming an item sends only the fields the person filled, so the server fills description, price and tax from the item. Confirm or Post saves the draft first and then posts; every action re-reads the document so status, number and totals come from the server. Make steps for a delivery note or goods receipt need the warehouse picked in the header. Buttons stay in place: disabled when the status does not allow them, `visibility: hidden` when the person may not use them. Sales documents have no reference column, so the reference field is built only for purchase documents.

## masters setup lists

- refers-to: src/ui/views/masters.ts :: mountMaster, src/engine/masters.ts :: MASTERS, buildBody
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Six setup views come from one table of specs. Each view builds its table and a fixed-size form once; opening a row rewrites the field values and locks the fields the server refuses to change after create (code, type, currency, linked account codes). Edit sends only the fields that changed. Account, tax rate and item links are typed as codes, not picked, because the picker slice may not land; the server's own sentence shows when a code is unknown. Accounts have no cursor, so the whole chart is read once.

## masters new row placement

- refers-to: src/ui/views/masters.ts :: mountMaster
- kind: rationale
- logged: v0.7.0 · 2026-11-27

The shared table appends a row it has not seen. After a create, the one new row is moved to its place among the siblings by comparing first-column text with a numeric collation, so a new account lands in code order. Only that row moves; saving an edit rewrites the row in place.

## statements layout shift and fiscal start

- refers-to: src/ui/views/statements.ts, src/styles/views/statements.css :: .st .tbl__fill
- kind: rationale
- logged: v0.7.0 · 2026-11-27

Under CPU 4x and 400 ms latency, the only node that shifted on a hard reload was the empty filler body inside each totals table (0.061 on profit and loss, 0.060 on the balance sheet); it shrinks as rows arrive and holds nothing, so it is hidden and the tables take their height from the shared block variable. Profit and loss leaves From empty (same size) until the fiscal years answer, then fills it and loads once; an address with a from skips the wait. A stale answer is dropped by a counter.

### src/styles/views/ledger-screens.css · table height
- refers-to: src/styles/views/ledger-screens.css :: .ls
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The five screens set `--tbl-block` to the window height less `--ls-above` (250px: the shell header, title, filter bar and status line plus a bottom margin), never under eight rows, so a long trial balance or ledger scrolls inside a box that ends near the bottom of the window. The shared table now sizes its hidden filler from the row count and sticks the whole totals row, so these screens carry no rules of their own for it. Before that, the filler and the totals row moved when rows arrived and Chrome reported it: 0.18 on the trial balance, 0.30 on the ledger, 0.096 on the other three. Re-measured on the fixed table under CPU 4x and 400 ms latency: 0 on all five screens, with the general ledger's account picked by keyboard, every body row 30px, the header cells at y 218 and the totals cells at y 736 whether the body is short or scrolled.

### src/styles/views/grid.css · totals column
- refers-to: src/styles/views/grid.css :: .grid__totals; src/ui/views/docform.ts :: fill
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The amounts column of the totals list is a fixed 16ch, not `auto`: with `auto` it widened as the total grew and the three amounts moved sideways on post (0.00003, sources the three `dd`). The form passes the loaded document's currency to `grid.setCurrency`, which returns early when it has not changed, so the label is written once per document.

### src/ui/views/payments.ts · one invoice load per party
- refers-to: src/ui/views/payments.ts :: loadInvoices; src/styles/views/payments.css :: .pay__alloc-box, .pay .tbl__fill
- kind: rationale
- logged: v0.8.0 · 2026-11-27

Each invoice load takes its own number and only the latest may write rows, and a pick of the party already loaded does nothing, so `open()` and a party pick no longer race to add, remove and re-add a row. The party is the shared picker; a picked party outside the first 200 is added to the local map so its invoices still load. The allocation box is a fixed eight rows with the unallocated line sticky at its foot: before, rows arriving pushed the error line and buttons (0.008 on the received form, 0.0023 on the made form). The shared filler row is hidden under `.pay`: it moved from y 281 to 633 and shrank from 358 to 6px as rows arrived, 0.082 on a goods receipt and 0.085 on the received list.

### src/styles/views/doclists.css · count width
- refers-to: src/styles/views/doclists.css :: .dl__count, --dl-count-width; src/ui/views/doclists.ts :: countText
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The count beside Load more went from empty to "114 shown, more to load", and the button after it moved sideways on every page (0.00063 then 0.00035 per load, sources the button, 0.0011 to 0.0013 over a list). The count now has a fixed 24ch box, right aligned, so the button stays put: 0.0 on quotes, sales orders and purchase orders afterwards, 0.0001 on the invoice lists from the form's buttons, not from the list. The 0.09 seen on delivery notes and goods receipts is the filler row on their forms, not on the lists.

### src/ui/parts/table.ts · badges, grow and the fill page
- refers-to: src/ui/parts/table.ts :: statusTone, writeCell, grow, mono; src/styles/parts.css :: .page--fill, .page__head, .bar, .badge, .tbl--grow, .tbl__empty; src/ui/views/doclists.ts :: listView
- kind: rationale
- logged: v0.8.0 · 2026-11-27

A column tone of `muted` or `danger` still colours the cell as before (ledger screens and statements use them); any other tone value renders a `span.badge` whose `data-tone` is `statusTone(value)`, written in place on patch, so payments' status column turned into badges with no change there. The shell mounts each view into `.page > h1 + .page__body`, so a `.page--fill` mounted into the body makes the page, body and section fill the sheet through `:has`, and a `.page__head` without its own title is lifted into the title row by one control height plus the gap: the New button sits beside the shell's title without a second heading. The lists show "N shown" because the list API returns no total. Rows can differ in currency (each document has its own), so the code stays per row, in a muted mono `Cur` column, and the amount column holds digits only. Measured on a 130 invoice copy at 1400 by 900, CPU 4x, 400 ms and 50 kB/s: table box 720px tall with 100 rows of 30px scrolling inside, load more added exactly 30 rows, filter to cancelled showed 14, layout shift 0 without input and 0 with input on first paint, load more and filter; the trial balance kept 30px rows and its totals at the foot.

### src/ui/parts/linegrid.ts · the document form fills the window
- refers-to: src/ui/parts/linegrid.ts :: flagMissing, idle, emit; src/ui/views/docform.ts :: save, TONES; src/styles/views/docform.css :: .df, .df-number, .df-actions; src/styles/views/grid.css :: .grid__scroll, .grid__row, .grid__totals
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The form is one fixed-height grid (`100dvh` less the top bar, page padding and the shell title, never under sixteen rows) and the line box takes what is left, so the header, totals and actions never move and only the lines scroll: at 1400 by 900 that is eight lines visible instead of a box that pushed the actions off screen. The subtotal and tax amount cells stay in the DOM but sit in zero-width hidden columns, so `setTotals` and the row shape are unchanged; the amount column is the line's net (quantity times price while typing, the server's subtotal once saved) so it adds up to the subtotal under it. The number has a fixed 34ch box and both totals columns are a fixed amount width: with `auto` the badge and the totals moved on post (0.00041, sources `.df-status` and `.grid__totals`), now 0. Actions keep DOM order save, post, cancel, amend for the exit run and are reordered by CSS `order` only. A line counts as typed once its quantity or price is edited; a typed line with no item and no description is no longer dropped by `collect` but stops the save, rings the item cell and names the line in `.df-error`. Measured on a private copy at CPU 4x, 400 ms and 50 kB/s after a hard reload: twenty lines by keyboard, 20 of 20 held their item, posted as SI-2026-000001 with 20 lines through the API, total 675.00, layout shift 0 with and 0 without input on load, entry and post.

### src/ui/views/ledger-screens.ts · table box from its container, statements as a sheet
- refers-to: src/ui/views/ledger-screens.ts :: shell, mark; src/styles/views/ledger-screens.css :: .ls__table, --tbl-block; src/ui/views/statements.ts :: mountSection, mountShell; src/styles/views/statements.css :: .st__sheet, .st__result
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The old 250px `--ls-above` guess is gone: the last child of the page is `.ls__table`, a size container, and the table inside takes `--tbl-block: max(6 rows, 100cqb)`, so the fixed-height totals table fills whatever the page gives it. The general ledger puts the opening balance in as the first row and closing in the foot; the ageing foot colours the 1 to 30 through over 90 columns in the warn tone by column position. The trial balance and stock screens show a balanced or agrees badge in a reserved 18ch slot in the bar. The two statements no longer use the table: each is a sheet (heading, indented lines, medium subtotal) in a scrolling box with the one large result pinned under it; the result value has a fixed 14ch box because it grew from 0.00 and shifted by 0.0001. Measured at 1400 by 900 with 45 invoices and 25 bills, plain and at CPU 4x with 400 ms and 50 kB/s: layout shift 0 on all seven screens without input.

### src/ui/app.ts · home tiles and recent invoices
- refers-to: src/ui/app.ts :: mountHome, tile, recentBlock; src/styles/shell.css :: .home--dash, .tiles, .recent; src/ui/views.ts :: mountViews; src/styles/account.css :: .who
- kind: rationale
- logged: v0.8.0 · 2026-11-27

Home replaces the index.html placeholder once at start with three tiles and two five-row invoice lists, all at final size: the tile value row is a fixed `--space-8`, the lists are five `--row` rows built idle and only written into. Owed to you is the customers total of `/api/receivables/reconcile`, you owe is the suppliers total of `/api/payables/reconcile`, cash is the sum of leaf asset accounts in `/api/reports/balances` whose name holds cash or bank (the chart has no cash flag). Data reloads each time Home is shown; a sequence number stops an old load from writing the lists. Screens now get a `.page__head` with the title and a `.page__actions` box, passed to `mount` as a third argument. The top bar role is the shared `.badge` in the muted tone, placed after the name with `order`, since index.html puts it first. Measured in a built copy at 1400 by 900 and 1400 by 700, CPU 4x, 400 ms and 50 kB/s, after a hard reload: layout shift 0 on Home and 0 on switching to the trial balance and sales invoices, with and without input.

### src/ui/views/masters.ts · setup lists beside a pinned form panel
- refers-to: src/ui/views/masters.ts :: mountMaster, decorate; src/engine/masters.ts :: party, depthOf, title, Field.span; src/styles/views/masters.css :: .masters, .masters__scroll, .masters--tree; src/ui/views/payments.ts :: mountList, mountForm, mountStock
- kind: rationale
- logged: v0.8.0 · 2026-11-27

The six setup screens add `.page--fill` to their page and lay a list that takes the window beside a form panel `--space-14` times 7 wide; the panel is a three-row grid (title, a scroll box holding the fields and the reserved error line, `.form__actions`) so the actions never clip. Fields sit on four columns and carry a span: code, currency and terms take one, names and addresses four. Status and account type are badges through the table's tone, codes are mono through its `mono` column option, and the chart of accounts is indented by a `data-depth` written on each row from the parent chain, since the table has no indent option. A saved row is patched in place, placed by code when new, and stays selected; the title reads `Edit CODE · Name`. Payment lists fill the window with a `.bar` (status, grow, count, one primary); payment and stock forms show status as a `.badge` and order actions quiet first, primary last. Measured in a built copy at CPU 4x, 400 ms and 50 kB/s after a hard reload: shift 0 without input on Customers, the chart, tax rates, payments-in and the payment form; 0.00072 without input when a new tax rate row is placed above an existing one about a second after Enter.

### src/ui/views.ts · family page head on every screen
- refers-to: src/ui/views.ts :: mountViews; src/ui/view-about.ts :: VIEW_ABOUT; src/styles/parts.css :: --page-head, .page__head, .page__heading, .page__eyebrow, .page__title, .page__lead
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md `web/src/styles/home.css` (`.home__head`, `.home__eyebrow`, `.home__title`, `.home__lead`). The head is a fixed `--page-head` high (eyebrow `--text-xs` times 1.4, title `--text-title` times 1.2, line `--text-md` times `--leading`, two `--space-1` gaps: 79.4 px with the current tokens) and each of its three lines is one line with an ellipsis, so a long document number written into `h1.page__title` by the document form cannot change the height. The eyebrow is the view's group, the line is `VIEW_ABOUT[id]`, empty for an id not in the map. `--df-chrome` in docform.css still counts the old head as `max(--control, --text-lg * --leading)`; it should count `var(--page-head)`. Measured in a built copy at committed state, CPU 4x, 400 ms and 50 kB/s, 1400 by 900, after a hard reload in light and dark: head 79.39 px, layout shift 0 without and 0 with input on the trial balance, customers and sales invoices, trial balance totals row bottom 875 inside a table box ending at 876.

### src/ui/parts/exportbtn.ts · export csv in the page head, and the cash flag
- refers-to: src/ui/parts/exportbtn.ts :: mountExport, exportUrl; src/ui/views/doclists.ts; src/ui/views/payments.ts :: mountList; src/ui/views/masters.ts :: syncCash; src/ui/views/ledger-screens.ts; src/ui/views/statements.ts; src/engine/masters.ts :: cashAllowed, buildBody, cell
- kind: rationale
- logged: v0.10.0 · 2026-11-27

The button fetches `/api/export/NAME.csv` with the screen's current controls (`connect-src 'self'` allows it), then saves the blob through a hidden `a[download]` named from `Content-Disposition`, so a 400, 401 or 403 becomes a danger toast instead of a JSON tab. It is prepended to `.page__actions`, so it sits before the primary, and it is hidden without `reports.read`, the permission every export route checks. Busy is `disabled` plus `aria-busy` with an unchanged label, so its width never moves. It sets an inline flex row because the shared `.btn` stacked its icon over its label in the head; a `.exportbtn` rule in parts.css should replace that. A document list exports every row of the filter, not only the pages loaded; the general ledger file has no opening balance row. The chart form shows `isCash` only for leaf asset accounts by `visibility`, so the Active field below it never moves, sends it only when it differs from the row (missing reads as false), and the list shows a muted Cash badge. Measured in a built copy at CPU 4x, 400 ms and 50 kB/s after a hard reload: layout shift 0 without input and 0.00007 with input (the top bar crumbs on navigation), 0 on each export click; head 79.39 px and button width 114.5 px before and during the request.

### src/ui/app.ts · family shell, theme menu and Home head
- refers-to: index.html :: pre-paint script, .sidebar__head, .sidebar__foot, .menu, .topbar__nav, .crumbs, .home__head; src/ui/app.ts :: applyTheme, bindUserMenu, bindHistory; src/ui/account.ts :: bindPasswordToggles; src/styles/shell.css :: .ws-switch, .user-chip, .avatar, .sidebar__version, .live-dot, .crumbs, .home__eyebrow; src/styles/overlays.css :: .menu; src/styles/account.css :: .card, .auth__brand, .auth__pw
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md `web/index.html`, `web/src/styles/shell.css`, `auth.css`, `home.css`, `panels.css`, `forms.css`, `pages.css`, `controls.css`, `web/src/ui/auth.ts` (password toggle) and `web/src/ui/icons.ts` (sun, moon, monitor, chevron, more, logout, arrows, eye). The pre-paint script defaults to `auto` and also writes `data-daypart`, so the greeting is three spans chosen by CSS and never swapped after paint. The theme choice lives in the user chip menu (System theme, Light, Dark) and is stored under `formledger.theme`; under auto a system change is followed live. The window has no company name endpoint, so the sidebar tile is the app icon and the name and Home eyebrow read FormLedger. Back and forward keep a depth in `history.state` per hash entry; the crumb group is read from the active view's `.page__eyebrow`, so it is empty on Home and Account. Index.html icon names must be lowercase letters and hyphens for the vite inliner, hence `back`, `forward`, `chevron`. Measured in a built copy at CPU 4x, 400 ms and 50 kB/s, 1400 by 900, after a hard reload in light and dark: layout shift 0 without input on sign-in, Home and the switch to the trial balance, 0.0001 to 0.0002 with input; first paint takes the scheme's theme; a stored dark choice survives a reload under a light system.

### src/styles/views/docform.css, payments.css · forms that fit the window at any size
- refers-to: src/styles/views/docform.css :: .df-actions, .df-chrome, .page__heading:has(> .df-title); src/styles/views/payments.css :: .pay--stock, .pay--form, .pay__actions
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Checked in light at 1100 by 800, 1400 by 700 and 1400 by 900. The document action row used to scroll sideways, so Post sat off screen at 1100; it now wraps and trails with the primary last. The goods receipt, delivery note and payment forms had no height, so their actions fell below 800; they now take the window height minus `--page-head`, the table gives way and the payment actions are sticky on `--sheet`. The document title row reuses the page head grid: number in the sans face at title size, status badge beside it. At CPU 4x, 400 ms and 50 kB/s, layout shift without input is 0 on payments received, goods receipt and a new purchase invoice and 0.00007 on the trial balance.

### src/styles/account.css, src/ui/parts/table.ts · buttons and empty states from form.md
- refers-to: src/styles/account.css :: .btn, .btn--primary, .btn--danger, .btn--quiet; src/ui/parts/table.ts :: emptyBlock, setEmpty; src/styles/parts.css :: .tbl__empty; src/ui/views/masters.ts :: loadCash; src/engine/masters.ts :: saveCashPreference
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md `web/src/styles/forms.css` (`.btn`, `.btn--primary`, `.btn--danger`, `.btn--ghost` as `.btn--quiet`) and its empty state, keeping the 28 px control height. `--accent-hover` is not a token, so the primary hover mixes `--accent` with `--text`. The table empty state is an icon, a title and a line; `emptyBlock` is shared with the payment allocation box so no view writes into the element. The cash control on the chart of accounts ignores a change while the first answer is pending and puts the old choice back when the server refuses. Checked under 4x CPU and the slowed network: layout shift 0 on five screens, rows 30 px, totals at the foot.

### src/ui/views.ts, src/ui/hubs.ts, src/ui/command-palette.ts · lean sidebar, hubs and the command palette
- refers-to: src/ui/views.ts :: SIDEBAR, SIDEBAR_HIDDEN, EXTRA_SCREENS, mountViews; src/ui/hubs.ts :: HUB_VIEWS, HUB_OF, REPORT_SCREENS, SETUP_SCREENS; src/ui/command-palette.ts :: openPalette; src/ui/app.ts :: bindCommands; src/styles/palette.css :: .cpal; src/styles/shell.css :: .hub, .sb-foot-links, .app[data-sidebar="hidden"]
- kind: rationale
- logged: v0.10.0 · 2026-11-27

The owner asked for form.md's lean sidebar: Search, Home, Dashboards, then the daily selling and buying lists, then Reports, Setup and Templates in the foot. Every other screen lives in the native menubar's Go menu and in the palette as a `go.[view id]` command; the hubs are `#/reports` and `#/setup`, and the hub's foot link takes `aria-current="true"` while one of its screens is open (`HUB_OF`). The sidebar keeps hidden anchors for the trial balance, general ledger and profit and loss so `a.sb-item[href='#/...']` still finds them, but a hidden anchor cannot be clicked: reach those screens by hash, through the Reports hub card (`a.hub__card[data-hub-screen=...]`) or through the palette. The palette is form.md's `web/src/ui/command-palette.ts` and the `.cpal` rules of `web/src/styles/finder.css`, without its layer stack: it keeps its own scrim at `--z-scrim`, the box at `--z-overlay`, returns focus on Escape, and matches each typed word as a substring or, failing that, as letters in order. Write Snapshot has no HTTP route, so the command says to run `formledger snapshot`. `window.__formledgerRun` is what the native menubar calls. Checked under 4x CPU and the slowed network after a reload, dark and light: layout shift without input 0 on load, on opening the palette and on seven screen changes through the palette by keyboard; with input at most 0.0006.

### src/ui/views/dashboards.ts, src/ui/parts/chart.ts · Dashboards view and inline SVG charts
- refers-to: src/ui/views/dashboards.ts :: dashboardsView, tile, card; src/ui/parts/chart.ts :: xyChart, hbarChart, sparkline, monthName; src/engine/dashboards.ts :: periodRange, series, top, change; src/styles/charts.css :: .chart, .chart__frame, .chart__readout, .chart__empty; src/styles/views/dashboards.css :: .dash__grid, .dash__card, .kpi
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md `web/src/ui/bar-chart.ts` (the reuse-in-place `svg` and rect loop, fixed viewBox), `web/src/styles/charts.css` (`.chart`, `.chart__grid`, `.chart__base`, `.chart__tick`, `.chart__value`, `.chart__mark`, `.chart__line`, `.chart__area`, `.dash`, `.dash__grid`, `.dash__card` with its 32 px head and 240 px body, the kpi card, `.chart__kpi-change` as an ok or bad badge). form.md's palette tokens (`--c-blue` and so on) do not exist here, so a series takes a `data-tone` mapped to `--accent`, `--info`, `--success`, `--warning` or `--danger`. Each chart keeps one hit column per month (`.chart__hit`, focusable) that writes the exact values into a readout line under the chart, in reserved height, instead of a tooltip. The view is `nav: false` because the sidebar item belongs to the sidebar owner. The change badge has a fixed `10ch` width on the trailing side and caps at ">999%": with a centered or leading badge its text width moved the line by 0.00003 to 0.0003. Checked under 4x CPU and the slowed network after a hard reload at 1400 by 900 and 1100 by 800: layout shift 0 without input and 0 with input, on load and on changing the period.

### src/ui/views/templates.ts, src/ui/views/docform.ts · Templates gallery, Save as template and Print
- refers-to: src/ui/views/templates.ts :: makeCard, writeCard, mount; src/engine/templates.ts :: categoryCounts, templateKind, printUrl, termsFrom; src/ui/views/docform.ts :: saveTpl, fromTemplate, accounts; src/styles/views/templates.css :: .tplgal, .tplcard, .tplmini
- kind: rationale
- logged: v0.10.0 · 2026-11-27

Ported from form.md `web/src/ui/templates-dialog.ts` (rail with search and category counts, card grid) and `web/src/styles/templates.css` (`.tplgal__*`, `.tplcard`, `.tplcard__flag`), as a page instead of a dialog and with token sizes. The gallery draws eight placeholder cards at final size before the list arrives and then writes into them; Edit and Delete keep their slot with `visibility` on built-in cards. Save as template and Print sit in the page head, not in `.df-actions`, so the action row cannot wrap and `.df-actions button` index 1 stays Post or Confirm; the name field lives in a fixed `30ch` box and Print is hidden with `visibility` on a new draft. A free line from a template keeps its account in a description-to-account map, because the line grid has no account column; the draft body sends it as `incomeAccount` or `expenseAccount`.

### src/ui/views/templates.ts · Zero shift and named accounts on template cards
- refers-to: src/ui/views/templates.ts :: accountLabel, accountsOf, makeCard, writeCard; src/styles/views/templates.css :: .tplcard__text, .tplcard__accts
- kind: rationale
- logged: v0.12.0 · 2026-11-27

The 0.00007 to 0.00033 shift came from `.tplcard__meta`: on a placeholder card the empty name span was zero high, so the meta line filled the stretch row and dropped 4 px when the names arrived. `.tplcard__text` now fixes its rows (a control-high name row and two text rows), which also reserves the new accounts line. That line reads "Posts to 4100 Sales · 4900 Other income" from `accountName`, which the server looks up from the chart on every read, so a renamed account shows its new name; the full list is the line's tooltip and each preview row carries its own account as a tooltip. A template whose lines all name items reads "Posts to item accounts". Checked under 4x CPU and the slowed network after a hard reload at 1400 by 900: layout shift 0 without input and 0 with input.

### src/ui/parts/chart.ts, src/styles/views/dashboards.css · Dashboards measured against a running form.md
- refers-to: src/ui/parts/chart.ts :: axisLabel, xyChart; src/styles/views/dashboards.css :: .dash__card, .kpi, .kpi__figure
- kind: rationale
- logged: v0.12.0 · 2026-11-27

Measured side by side at 1400 by 900, dark, against a form.md build run from a copy (its Sales dashboard template). Same on both sides: card padding 8 px and 12 px, card background, 1 px border at 0.075 white, 32 px head, 12.5 px semibold muted title, 11 px faint axis labels, dashed grid, 2 px line, 0.12 area. Different and changed: card radius was 14 px here against 12 px (now `--radius` plus `--radius-xs`); the KPI figure was 22 px at weight 600 against form.md's 40 px at 650 with -0.02em tracking (now `--text-title`, 650, the same tracking; 40 px does not fit a one-quarter card holding "1,852.20 USD"); the value axis printed "250.30" where form.md prints "$80K" (now compact figures from `Intl.NumberFormat`, assuming two minor digits, with hover readouts still exact). Left alone: form.md KPI body is 150 px against 132 px here (a taller card would push the second row down on every view), form.md draws point dots with value labels on line charts and puts the change figure beside the number, and form.md keeps its legend inside the SVG; each would add reserved height or restructure the card. Checked under 4x CPU and the slowed network after a hard reload at 1400 by 900: layout shift on the dashboards 0 without input and 0 with input; the only shift entry (0.0001) is the shell breadcrumb title.

### src/ui/snapshot-action.ts, src/ui/command-palette.ts, src/styles/palette.css · Write Snapshot and the palette columns
- refers-to: src/ui/snapshot-action.ts :: writeSnapshot; src/ui/command-palette.ts :: KEYS; src/styles/palette.css :: .cpal__row, .cpal__group, .cpal__keys
- kind: rationale
- logged: v0.12.0 · 2026-11-27

`writeSnapshot` posts to `/api/snapshot` and shows one toast (id `snapshot`) only when the answer comes: the absolute path, the table count and the row count; a 403 reads "Only the owner can write a snapshot." A waiting toast was tried first and dropped: it grew from one line to four when the answer replaced it and moved by 0.00108. A second call while one runs is ignored. The `file.snapshot` command in `app.ts` still shows the old command-line hint until its owner points it at `writeSnapshot(engine)`; the check ran on a private copy with that change. Palette rows were `1fr auto auto`, so the group label moved sideways whenever the row's text or key hint changed (0.0001 with input while typing); the columns are now `1fr 12ch 10ch` with the group placed in the trailing column and the key hint ending against it. Print shows Cmd or Ctrl+Alt+P because Cmd or Ctrl+P now opens Search, as in form.md. Checked under 4x CPU and the slowed network at 1400 by 900, palette open, "snapshot" typed, Enter: layout shift 0 without input and 0 with input.

### src/ui/parts/linegrid.ts, src/ui/views/docform.ts, src/styles/views/docform.css, src/engine/format.ts, src/ui/parts/chart.ts · Template accounts and real minor units
- refers-to: src/ui/parts/linegrid.ts :: writeHint, LineGridOptions.accountFor; src/ui/views/docform.ts :: accountNames; src/styles/views/docform.css :: .grid__hint; src/engine/format.ts :: minorUnits; src/ui/parts/chart.ts :: setChartCurrency
- kind: rationale
- logged: v0.13.0 · 2026-11-27

Every description cell carries an empty `.grid__hint` from first paint, absolutely placed at the cell's end, so a form with no template is unchanged and a row stays at its height. When a template's lines arrive, `writeHint` writes the hint text ("4100 Sales") and the tooltip "Posts to 4100 Sales" once per free line. The hint follows the description, because the account still goes out keyed by that text: edit the description and the hint clears, which is the truth about what will be posted. An item line never shows one. The Post and Confirm label swap moved the action row by 0.00016 when a template set the kind to invoice; the primary label now keeps a minimum width of 8ch. `minorUnits` in engine/format is now the one list of zero-decimal currencies; the line grid reads it, and so does the chart's compact axis through `setChartCurrency`, which stays at two places until dashboards.ts calls it with the company currency. Checked under 4x CPU and the slowed network at 1400 by 900: sales and purchase templates opened by a hard reload read 0 shift; typing in two descriptions read 0 with input and 0 without.

### src/ui/key-notice.ts, src/ui/hubs.ts · key backup notice and Setup's encryption facts; zero-decimal dashboards seen
- refers-to: src/ui/key-notice.ts :: mountKeyNotice, keyFacts, keyOf, KeyState; src/ui/hubs.ts :: hub (setup mount)
- kind: rationale
- logged: v0.13.9 · 2026-11-27

Pre-write statement. 1: most sessions never see the notice, so no space is reserved for it in the layout. 2: it is one `aside` built once at final size in `#overlay-root`, fixed at the bottom end of the window at `--z-popover`, so showing or hiding it moves no content. 3: only its `hidden` flag and the path text are ever written, from the `me` and `screen` state. The notice is for the owner only, while the screen is the app, the ledger is encrypted with a key the server made, and no backup is confirmed; "I have backed up the key" posts `/api/me/key-backed-up` and puts the answer into `me`, which hides it. It is not a toast (it must not vanish) and not a dialog (it must not block). It first sat at the bottom start and covered the sidebar's account row; it now sits at the bottom end over the content. The Setup hub appends an Encryption list under its cards with the same three facts; it is built once and only its three values are written. `Me` gains no field in `engine/session.ts` (not this slice's file); `keyOf` reads `key` through a local type. The notice needs `mountKeyNotice(engine)` after `mountAccount(engine)` in `app.ts`, with its owner. Run in a private copy with that line, desktop mode with a key home, 4x CPU, 400 ms and 50000 B/s, hard reload at 1400 by 900: load with the notice 0 shift without input and 0 with; the confirm click 0 and 0; the reload after it 0 and 0, notice gone; desktop mode with no key home, load 0 and 0, no notice. Dashboards with a JPY company (accounts made in JPY so the base currency reads JPY, four posted invoices of 125,000, 196,000, 125,000 and 192,000): cards read 638,000 JPY, the September readout 125,000, the axis top 317K for November's 317,000; the same amounts in USD read 6,380.00 USD and 3.2K. The v0.13.0 reasoning held and nothing in dashboards.ts or chart.ts was changed.

### src/ui/parts/linegrid.ts, src/styles/views/grid.css · thirty pixel line rows, totals from the first paint, removal that moves nothing
- refers-to: src/ui/parts/linegrid.ts :: recompute, rateOf, put, dropRow, setLines; src/styles/views/grid.css :: .grid__line, .grid__err, .grid__scroll; src/styles/views/docform.css :: .grid__hint
- kind: rationale
- logged: v0.13.9 · 2026-11-27

Each `.grid__line` was 47 px: a second grid track of `--grid-err` (16 px) held the per-line error text ("Needs an item", server line errors) under every row, plus a 1 px border. The line is now one track at `block-size: var(--row)` (30 px, border inside), and `.grid__err` is an absolutely placed tag over the row's lower edge at `--z-raised`, hidden while empty, so an error appears without moving anything. The scroll box's minimum is five rows plus one error tag. Totals: the form's `onChange` is a no-op and the document totals came only from the server's answer after a save, while `setLines` never totaled at all, so a template's lines showed no Amount and 0.00 totals. `recompute` now works out each line the way `sales.LineAmounts` does (subtotal half-up from milli quantity, tax half-up from the rate's basis points read from the tax picker's record) and writes only changed text into the existing cells and sums; it runs on every edit, at the end of `setLines`, and again when a line's tax rate resolves. The server's figures still overwrite them after save, and they agree. Removing a line used to pull every row below it up; `dropRow` now copies the following lines' values up one row and drops the last node. The account hint box is a fixed 45 percent wide so its text changing never resizes it. Checked under 4x CPU and the slowed network at 1400 by 900: the twenty-line exit run read 0 at every step; the service-hours template read 1,200.00, 180.00, 0.00 and 1,380.00 at load, 0 shift dark and light; a hand-typed free line 3 at 25.50 read 76.50; removing line 2 and the last line read 0 with and without input; a posted template invoice read subtotal 120000 and total 120000 from the API, as the form showed.

### src/ui/views/payments.ts, src/styles/views/payments.css · allocation column widths under the content policy
- refers-to: src/ui/views/payments.ts :: allocation table colgroup; src/styles/views/payments.css :: .pay__col--number, .pay__col--date, .pay__col--money, .pay__col--input
- kind: rationale
- logged: v0.14.0 · 2026-11-27

The server sends `style-src 'self'`, which blocks every `style` attribute, so the six `col` widths the allocation table wrote as `style="inline-size:var(--pay-col-...)"` never applied in the desktop app; checks that passed `bypass_csp` hid it. They are classes now, reading the same `--pay-col-*` tokens. Setting one property through the CSSOM (`el.style.left`, `style.setProperty`) is not an attribute and the policy allows it, which is why the picker and menu placement stay as they are. Swept with the policy enforced and no bypass, seeded ledger with one posted invoice, 1400 by 900, dark and light: Home, Dashboards, Reports, Setup, Templates, the five document forms, both payment forms and the palette read zero violations; every list and report built by `ui/parts/table.ts` still reads 3 to 10, because its `colgroup` writes `style` per column. Empty desktop Home: the five calls answer 200 with zeros and empty lists while the owner is unclaimed, and nothing is written only because `mountHome`'s load returns early on `claimRequired`.

### src/ui/views/docform.ts · a template's codes become ids before the form is filled
- refers-to: src/ui/views/docform.ts :: fromTemplate, idOf; src/ui/parts/linegrid.ts :: setLines, recompute, flagMissing; src/styles/views/grid.css :: .grid__err
- kind: rationale
- logged: v0.14.0 · 2026-11-27

`POST /api/templates/{id}/use` names the party, items and tax rates by code (`NORD`, `K001`, `ST8`), while the pickers and `setLines` take ids, so a template-started document showed an empty supplier and an empty tax cell and totaled with no tax. `fromTemplate` now resolves each code through `lookup` (matching code first, then id) before `setLines` and `setById`, and drops the answer if another load started meanwhile. Run with the content policy enforced (no bypass), 4x CPU, 400 ms and 50000 B/s, cache off, hard reload at 1400 by 900, 0 policy violations. `#/purchase-doc`: load 0 shift without input and 0 with, every line 30 px; sixteen lines typed 0 and 0, totals live (298.50); select-all and typing 12.75 in a unit price 0 without input and 0.00005 with, in four entries whose only source is a node already gone from the page (the replaced amount text) with previous and current rectangles both 968, 291.77, 86 by 17, so nothing a person sees moves; Save draft with lines 8 and 16 holding a quantity and no item showed "Needs an item" on both, 0 and 0 as the tags appeared and went; with the box scrolled to its end the tag on the last row ran from 657.77 to 673.77 inside a box ending at 675.06, readable, so it was left below the row; removing line 3 of 16 read 0 and 0. A template with one ST8 line on account 5200 for NORD: load 0 and 0, the account hint read "5200 Freight in", totals 120.00, 9.60, 129.60 (before the fix 120.00, 0.00, 120.00 and no supplier); a typed second line "Freight in", 3 at 25.50 with ST8 picked read 196.50, 15.72, 212.22, typing 0 and 0.00001, and after Save draft and posting, PI-2026-000002 read subtotal 19650, tax 1572, total 21222 from the API. A typed free line with any other description is refused by the server (`no_expense_account`), since the form only gets an account from a template description.

### src/ui/views/docform.ts · a free line shows its default account; numbers keep their right edge
- refers-to: src/ui/views/docform.ts :: defaultCode, defaultAccount, run; src/ui/parts/linegrid.ts :: put, refreshHints; src/styles/views/grid.css :: .grid__c-num, .grid__num, .grid__sum-value
- kind: rationale
- logged: v0.14.0 · 2026-11-27

A line with no item now shows the account the server will use, "5100 Purchases and cost of sales" on buying and "4100 Sales" on selling, read from the account lookup once and written by `refreshHints`; the codes mirror the server defaults, so if the owner changes `purchase.expense_account` or `sales.income_account` the hint still names 5100 or 4100. A refusal that starts "line N" also lands on that line's error tag. `put` writes the data of the cell's one text node instead of replacing it; that alone left 0.00007 with input, because right-aligned text that grows a digit moves its start point, and the price input's inner text is replaced by the browser on select-all. Numeric cells, inputs and totals are `direction: rtl` with `unicode-bidi: plaintext`, which keeps the anchor at the right edge and leaves the reading order of the number as typed. Policy enforced, no bypass, 4x CPU, 400 ms, 50000 B/s, cache off, hard reload, 1400 by 900, blank purchase and sales invoices: load 0 and 0, typing "Courier fee", 1, then 42.50 after select-all 0 and 0, Post 0 and 0, 0 violations; PI-2026-000001 posted 5100 debit 42.50 against 2110, SI-2026-000001 posted 1200 against 4100 credit 42.50. The exit script's twenty-line invoice posted with 0 and 0 on every step.

## aesthetic · family tokens, one layer scale, glass popovers (0.15.0, L3)

### src/ui/theme/tokens.css · the family token names mapped onto FormLedger's own
- refers-to: src/ui/theme/tokens.css :: the layer scale block, the family alias block, the light block
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

FormVis's `tokens.css` (the family sheet) names its colours `--accent-color`, `--bg-primary`, `--bg-secondary`, `--bg-tertiary`, `--text-primary`, `--text-secondary`, `--border-color`, `--border-light`, `--surface-*`, `--line-*`, `--glass-*`, `--ctl-*`, `--fs-*` and `--z-*`; FormLedger names the same roles `--accent`, `--sheet`, `--surface`, `--surface-2`, `--text`, `--border`, `--border-strong`. The family names are added as aliases in a second `:root` block, so a stylesheet written for the family (the menu bar, Home, Preferences, the dock) resolves in FormLedger, and no existing rule reads a new name, so no existing component changes colour. The mapping: `--bg-primary` is the sheet, `--bg-secondary` the sidebar surface, `--bg-tertiary` and `--bg-input` the second surface, `--border-color` the quiet border, `--border-light` the strong border, `--text-secondary` a mix between `--text` and `--text-muted`. Names that FormLedger already owns with a different value were kept, not redefined: `--text-muted` (family value is dimmer), `--radius-xs`, `--radius-sm`, `--radius` (3, 4 and 6 in the family; 4, 6 and 8 here, kept so no corner moves), `--space-1` to `--space-8` except the two missing steps `--space-5` and `--space-7` that were added, `--font-mono`, `--accent-wash`, `--danger`, `--success`, `--warning` and `--info`. Added without a clash: `--radius-md`, `--radius-lg`, `--radius-xl`, `--radius-pill`, `--fs-9` to `--fs-18`, `--font-ui`, `--ctl-sm` to `--ctl-xl`, `--shadow-sm` to `--shadow-window`, `--transition-*`, `--ease-glass`, the glass set (`--glass-bg`, `--glass-border`, `--glass-highlight`, `--glass-filter`, `--glass-shadow`) with the family's values, and the semantic `--ok`, `--warn`, `--danger-soft`, `--danger-text`, fills. `--shadow-md` is the exception to the family value: `grid.css` reads `var(--shadow-md, 0 4px 16px rgb(0 0 0 / 0.2))` for the picker, and defining the family's 0.4 would have darkened it, so the token carries the old fallback. Debit and credit colours, chart series and the status colours (`--success`, `--warning`, `--danger`, `--info`) are untouched; the accent stays FormLedger's `#9a8cff` (`#5a46e0` in light).

Light mode follows the family's approach (an override layer over the same names, a lighter and warmer shadow set, a warm scrim, the CTA flipped to the text colour, the group head on the second surface) but keyed on the app's own `:root[data-theme="light"]`, which `index.html` sets before first paint, not on `body.theme-light`. A second `:root[data-theme="light"]` block follows the existing one and overrides only the derived tokens that need to differ: `--group-head`, `--line-0`, `--surface-raised`, `--cta-*`, `--bg-input`, `--bg-scrim`, the soft status tints, `--shadow-sm`, `--shadow-lg`, `--shadow-window`, `--glass-bg`, `--glass-shadow`. They are on the same element as the base light values, so every `color-mix` re-resolves with the light inputs. The family's `light-mode.css` is two lines (menu, dialog and toast shadows under `body.theme-light`); the same effect comes from `--glass-shadow` and `--shadow-lg` here, so no `light-mode.css` file was added.

### src/ui/theme/tokens.css, src/styles/*.css · one z-index scale
- refers-to: src/ui/theme/tokens.css :: the layer scale; src/styles/palette.css :: .cpal-scrim, .cpal; src/styles/key-notice.css :: .keynote; src/styles/views/grid.css :: .picker-layer; src/styles/overlays.css :: .menu
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

No raw `z-index` number existed in any stylesheet or in a `style` string; all ten uses already read `var(--z-*)`, so nothing was swapped for a number. What changed is the scale behind the names, which is now the family's (`--z-under` -1, `--z-base` 0, `--z-local-2/4/5`, `--z-raised` 8, `--z-selected` 9, `--z-rail` 10, `--z-chrome` 100, `--z-menu` 200, `--z-temp` 500, `--z-companion` 800, `--z-taskbar` 900, `--z-modal` 1000, `--z-settings` 1500, `--z-context` 2000, `--z-toast` 3000, `--z-portal` 4000, `--z-home` 10000 and its three neighbours, `--z-overlay` 50000, `--z-overlay-modal` 60000, `--z-debug` 100000). Two names are new to it: `--z-sticky` (9, the sticky grid head over `--z-raised` 8, as 200 over 100 before) and `--z-dock` (850, above `--z-companion` and below `--z-taskbar`, `--z-modal` and the menu popups, so the command palette and every menu draw over the dock). The menu layer for the in-window bar is `--z-menu` (200), the dock layer is `--z-dock` (850). Relative order of every pair that existed is kept (chrome, scrim, palette, popovers, toast). The four old names with no family equivalent were remapped, one hand edit each, removed lines quoted:
- `palette.css` `.cpal-scrim`: `z-index: var(--z-scrim);` became `z-index: calc(var(--z-modal) - 1);`
- `palette.css` `.cpal`: `z-index: var(--z-overlay);` became `z-index: var(--z-modal);` (the name `--z-overlay` now means the family's 50000 and would have lifted the palette over everything)
- `key-notice.css` `.keynote`, `grid.css` `.picker-layer`, `overlays.css` `.menu`: `z-index: var(--z-popover);` became `z-index: var(--z-context);` in each, still over the palette and under the toast
The old `--z-dropdown`, `--z-tooltip`, `--z-popover` and `--z-scrim` were removed from the scale; nothing else read them (grep over `src/`).

### src/styles/scrollbars.css, base.css, main.css · scrollbars as FormVis
- refers-to: src/styles/scrollbars.css; src/styles/base.css; src/styles/main.css
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

FormVis draws no scrollbar anywhere and says so in `scrollbars.css`; FormLedger already did the same in two rules at the top of `base.css`, which were removed from there (`* { scrollbar-width: none !important; }` and `*::-webkit-scrollbar { display: none !important; }`) and written in the family form in a new `scrollbars.css`, imported straight after `base.css`: `-ms-overflow-style`, the button, track, thumb and corner pseudo-elements, and `html, body`. Scrolling by wheel, trackpad, touch and keys is unchanged. The sidebar's `scrollbar-width: thin` and `scrollbar-gutter: stable` in `shell.css` were already overridden by the `!important` rule and reserve no space; left as they are. Fonts: FormVis loads Inter and JetBrains Mono through `@fontsource`; FormLedger bundles Inter Variable as woff2 (`src/fonts/`) and no mono face, so its own fonts stay and the system mono stack remains `--font-mono`.

### src/styles/overlays.css, palette.css · glass on the menu and the palette
- refers-to: src/styles/overlays.css :: .menu; src/styles/palette.css :: .cpal
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

The family gives every menu, dropdown and flyout one liquid-glass look from the theme's own surface. `.menu` and `.cpal` now read it. Removed lines, `.menu`: `background: var(--surface-2);` and `box-shadow: var(--shadow-pop);`; added `background: var(--glass-bg)`, the hairline `inset 0 0 0 1px var(--glass-border)` as an inset shadow (not a border, so the box is the same size and nothing moves), `inset 0 1px 0 var(--glass-highlight)`, `var(--glass-shadow)` and `backdrop-filter: var(--glass-filter)`. `.cpal`: `background: var(--sheet);` and `box-shadow: var(--shadow-pop);` became `background: var(--glass-bg);` and the highlight plus glass shadow, with `border: 1px solid var(--glass-border)` replacing the `--border` hairline of the same width, and the same backdrop filter. Both already fade with opacity and a small transform; the filter is set in the resting state, so no filter is added or removed while they animate. No DOM, size or position changed.

### src/styles/views/docform.css · whole dates and one row of buttons from 1000 px
- refers-to: src/styles/views/docform.css :: .df, .df-fields, .df-actions, .df-btn
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

At a 1200 px window the form is 888 px wide and the eight equal field tracks left each date input 101 px, so the year was cut; at 1000 px it was 76 px. A date needs about 128 px in the app's font (the text "00/00/0000" is 81 px, plus 2 px border, 16 px padding and the picker icon), so `--df-date-w: 128px` joins the `.df` tokens. The bottom row held 905 px of buttons (three Make buttons 399, Save draft 107, Cancel document 151, Amend 89, Confirm 111, gaps) and wrapped below 905 px, leaving the primary button on a second row. Nothing was hidden or removed and no DOM changed: `.df` is now a size container named `df` (`container: df / inline-size`; its width still comes from the page, and the only fixed-position layers, the pickers and menus, live on `body`), so both rules follow the form's own width, which also moves when the dock opens at the right or the sidebar is toggled, where a viewport query would not.
- Fields, `@container df (max-width: 1107px)`: 1107 is eight dates plus seven 12 px gaps. Below it the tracks become four of `minmax(var(--df-date-w), 1fr)`; the customer (or supplier) spans two, then date and due date; the warehouse takes one and notes the rest of the second row (three, or two beside the supplier reference). The row gains one field row (63 px) in the narrow case and keeps its height otherwise; the lines box is the `1fr` row and gives that height up.
- Actions, `@container df (max-width: 959px)`: Save draft, Cancel document and Amend keep their icons and lose their visible words (the label span is clipped to 1 px, still the button's accessible name), with `padding-inline` of `--space-2`, so they are 34 px wide instead of 107, 151 and 89, and the row needs 668 px; `.df-btn` gained `position: relative` to hold the clipped label. Confirm or Post and the three Make buttons keep their words. Removed text, none; added only.
- Checked in a seeded ledger under 4x CPU, sales and purchase forms, 1000, 1200, 1440 and 1871 px wide, dark and light: date inputs 163, 213, 131 and 184 px; visible buttons on one row and the last one ending at the form's right edge at every width; no horizontal scroll; after clicking a date, typing 11042026 and Tab, every field, button, the lines box and the error line kept its rectangle to a tenth of a pixel. The Make buttons and Confirm sit under the "Quote" kind picker, so their labels are the draft's.

### src/ui/views/docform.ts, src/styles/views/docform.css, src/styles/views/grid.css · titles, the lead line and the Description column at 1000 px
- refers-to: src/ui/views/docform.ts :: mountForm (saveBtn, cancelBtn, amendBtn); src/styles/views/docform.css :: .page__heading:has(> .df-title); src/styles/views/grid.css :: .grid, .grid__table, .grid__row
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Titles: the three buttons that lose their words below 960 px of form width now carry `title` set once when they are made (`Save draft`, `Cancel document`, `Amend`, the words of their labels), so hover text names them; no node is added or replaced.

Lead line: the heading is a flex item that gives way to the actions (488 px: the template box, Print and the kind picker), but its grid columns come from the 30 character title and the status column, 554 px, and the lead spanned both, so at 1000 and 1200 px it ran under "Save as template...". The heading with a `.df-title` is now an inline-size container (flex-basis falls to zero and `flex-grow` fills what the actions leave, the same width the flex shrink gave it) and its lead is `max-inline-size: min(72ch, 100cqw)`, so it ends in the ellipsis it already had before the actions: 472 px at 1000 (the text reads "One quote, order or invoi..."), 672 at 1200, whole at 1440 and 1871. Title, status and kind picker did not move.

Description column: the line grid's `min-inline-size` on `.grid__table` was `calc(var(--grid-c-item) * 3 +var(--grid-c-qty) + ...)`; a `+` touching `var(` is not valid inside `calc`, so the declaration was dropped and the table had no minimum. At a 688 px form the fixed columns (168, 80, 112, 136, 120, 32 and gaps) left 0 px for the description, so its header read "D". Now `--grid-c-desc: 96px` is the description track's minimum (`minmax(var(--grid-c-desc), 1fr)`) and the table minimum is the real sum of the columns plus `--space-1 * 10` for eight gaps and the row padding: 784 px, which fits from a 784 px form up. Under `@container df (max-width: 799px)` the numeric columns narrow (item 128, quantity 64, unit price 96, tax 112, amount 104), so the sum is 672 px and the grid does not scroll sideways down to a 688 px form (a 1000 px window). Removed line: `min-inline-size: calc(var(--grid-c-item) * 3 +var(--grid-c-qty) + var(--grid-c-price) + var(--grid-c-tax) + var(--grid-c-num) + var(--grid-c-rm));`.
- Checked as before (seeded ledger, 4x CPU, sales and purchase forms, 1000, 1200, 1440 and 1871 px, dark and light): the Description header 114, 202, 442 and 873 px wide and not clipped; the line grid has no sideways scroll and the page none; the lead's right edge always left of the actions (472 against 488 at 1000, 672 against 688 at 1200); one row of buttons; every title present; after typing a date no rectangle moved.

### src/styles/shell.css, views/docform.css, views/grid.css, palette.css, theme/tokens.css, ui/menus.ts, ui/command-palette.ts, ui/parts/linegrid.ts · verifier's M1, L1, L2, L7
- refers-to: src/styles/shell.css :: .sidebar__inner, .sidebar__nav; src/styles/views/docform.css :: .grid__c-desc, .grid__hint; src/styles/views/grid.css :: the narrow container block; src/ui/parts/linegrid.ts :: writeHint
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

M1 (sidebar with the dock open): `.app` loses `--ft-dock-h` of height (280 px at the bottom) and the sidebar's four rows (head, top links, list, footer) kept `minmax(0, 1fr)` for the list, so at 1000 by 480 with the dock at the bottom the app is 170 px high and the rows overflowed on top of each other, and the list had no height to scroll in. The list row is now `minmax(calc(var(--row) * 4), 1fr)` (four rows at least; it is still the part that shrinks, and it scrolls inside), and `.sidebar__inner` gets `overflow-y: auto` with `overscroll-behavior: contain`, so when even four rows will not fit the whole column scrolls and the footer comes after the list, never over it. The list's own `overscroll-behavior: contain` became `auto`, so a wheel that reaches the end of the list carries on to the column and the footer is reachable. Removed: `grid-template-rows: auto auto minmax(0, 1fr) auto;` and the list's `overscroll-behavior: contain;`. Checked under 4x CPU at 1280 by 720, 1000 by 480 and 1440 by 900, dark and light, dock closed, at the bottom (Ctrl+J) and at the right: every one of 15 links and the user chip scrolled into view lay inside the app area and was the element under its own centre; the list ended where the footer began in every case; only 1000 by 480 with the dock at the bottom scrolls the whole column.

L1 (free line description): the account hint was absolute at 45% of the cell and the input kept 45% of it free, so a 114 px cell showed "Office". The hint is now `min(45%, 14ch)` wide and the input's end padding matches. `.grid__c-desc` is an inline-size container and under 240 px the hint is not drawn and the padding is the normal 8 px; the account moves to the input's hover title. The Description input ends its text in an ellipsis when not focused. The narrow grid columns are item 112, quantity 64, unit price 88, tax 96 and amount 96 (they were 128, 64, 96, 112 and 104), so the description is 162 px at 1000 (it was 114) and 442 at 1440, where "Office supplies for the front desk" shows whole beside the hint. `writeHint` now sets the input's title to the text and, when there is an account, "Posts to ..." after it (`Office supplies for the front desk. Posts to 4100 Sales`), and does it before the early return so the title follows typing. Removed line: `setAttr(r.desc, "title", label ? `Posts to ${label}` : null);`.

L2: `--z-modal-scrim: 999` is a token beside `--z-modal`, and `.cpal-scrim` reads it, in place of `calc(var(--z-modal) - 1)`.

L7: `view.dock` has `keys: "Mod+J"` in the menu list and the palette's key list has `app.preferences` (Cmd or Ctrl and comma) and `view.dock` (Cmd or Ctrl and J). These are labels: the window's own key handler for the dock and the one in `app.ts` for the comma are the only bindings and were not touched. On macOS the system menu takes the same `keys` as an accelerator, as it already does for Mod+P, so AppKit answers the chord and the page does not see it; not run here, there is no Mac. Seen on Linux: the View menu row reads "Agent Dock  Ctrl+J" and the palette rows read "Preferences  Ctrl+," and "Agent dock  Ctrl+J".

### src/ui/menu.ts · PopupMenu and MenuBar, ported from FormVis 2.9.0
- refers-to: src/ui/menu.ts :: PopupMenu, MenuBar, menuCap, barFloor, keyLabel, trimMenu, shows
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Written by hand from FormVis `frontend/src/ui/menu.ts` (2.9.0, with FORM-MENU-OVERLAP-FIX 1.2.0 rules 1 to 8 and sections 3, 3a, 3b already in it). Class prefix `fl-` (`.fl-menubar`, `.fl-menu`, `.fl-menu-list`, `.fl-menu-more`, `.fl-menu-item`, `.fl-menu-btn`), because FormLedger already has a `.menu` (the user menu in `overlays.css`). What FormVis's comments said, kept here:
- `menuCap(top)`: a bar menu, or a submenu of one, is at most three quarters of the window tall and never past the bottom edge (minus 4 px). Set inline as `max-height` before the menu is measured, so it never paints at the wrong size.
- `barFloor()`: the line a point-anchored menu may not go above, just under `.fl-menubar` when it shows, else 4 px from the window top. `r.height > 0` covers the bar hidden for the macOS system menu.
- `floor`: set when a menu opens; neither the menu nor its submenus go above it. `openUnder` (bar menus) puts the top on `y` with no flip, ever. `openAt` (right-click and other point menus) keeps the pointer at a corner: below and right when it fits, else flipped, clamped to the floor not to 4 px. `openBeside` (submenus) reads the root's floor and uses the same cap.
- The card does not scroll; the rows sit in `.fl-menu-list`, which does, so the mask fades the rows into the card's own glass and not the glass, border and shadow. `showMore(instant)` sets `has-more` while rows remain below; on opening it runs with `no-fade` and a forced style read so the hint is already there on the first painted frame and never fades in.
- A scroll of the list closes an open submenu, because the row it hangs from has moved.
- Keyboard: F10, Alt alone (not on a Mac) or Alt with a menu's first letter opens a menu; arrows move through it and across the bar; Enter or Space runs a row or opens its submenu; Escape steps back; Tab closes; Home and End jump; typed letters jump to the next row that starts with them (700 ms to type a word). Focus goes back to where it was before the menu when the menu closes.
Differences from FormVis: rows are `MenuCommand` objects with their own label and key combo (the window's `Commands` registry has neither a key map nor a label per menu), and the host is a small `MenuHost` (`run`, `enabled`, `checked`) so the menu file does not import the engine. A press on a row calls `preventDefault` on `pointerdown`, so a text field keeps focus and Edit, Cut and the like act on it. `trimMenu` drops rows by platform (`on: "mac" | "other" | "native" | "window"`) instead of FormVis's hidden-ids list (FormLedger has no Edit > Menus). No i18n (`t`), no colour per item, no `relabel`. The panel is placed in `#overlay-root`, which has no z-index of its own, so `.fl-menu` stacks on `--z-menu`. Nothing outside this file reads the panel's children or `scrollTop`.

### src/ui/native-menu.ts · the macOS system menu from the same list
- refers-to: src/ui/native-menu.ts :: wantsNativeMenus, menusInWindow, setMenusInWindow, MENUS_IN_WINDOW_KEY, accelerator, PREDEFINED, NativeMenus
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Ported from FormVis `native-menu.ts`. Only in the desktop app on a Mac (`__TAURI_INTERNALS__` and `navigator.platform`), and only while Menus in Window is off (`localStorage["formledger.menusInWindow"] === "1"` keeps the bar in the window; read at start, so the choice applies at the next start). The menu is built with `@tauri-apps/api/menu` from the same `MenuDef` list as the in-window bar, so labels, order, submenus, separators and shortcuts never differ. `accelerator` turns `Mod+Shift+L` into `CmdOrCtrl+Shift+L`; a key Tauri has no name for leaves the item without one rather than failing the menu (the `try` around each item). Edit, the app menu's About, Services, Hide, Hide Others, Show All and Quit, Close Window, Full Screen, Minimize, Zoom and Bring All to Front are Tauri predefined items: they go to the first responder, so Cmd+C and Cmd+V edit a focused field with no command and no `text_edit` shell call (FormVis needed `text_edit.rs` because its Edit rows were app commands; FormLedger's are not). Enabled and tick states refresh 150 ms after a pointer, key, focus or route change, grouped. With Menus in Window on, a minimal system menu is still built (the app menu, Edit, Window, Full Screen and Close), since macOS always shows one and the edit keys need it; the bar shows in the window.

### src/ui/menus.ts · the MenuDef list and mountMenus
- refers-to: src/ui/menus.ts :: MENUS, SHELL, mountMenus, bindKeys
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`MENUS` mirrors `src-tauri/src/menu.rs` (FormLedger, File, Edit, View, Go, Window, Help, the five Go submenus by `go.[view]`) plus `app.home`, `app.preferences` (the app menu on a Mac, Edit elsewhere, Cmd or Ctrl+comma), `view.dock` and `view.menus-in-window` (Mac only, ticked when on). `mountMenus(host, run, isEnabled?)` is the interface the wiring uses: it builds the system menu when `wantsNativeMenus()` and hides `host`, otherwise it mounts `MenuBar` in `host` (which gets `.fl-menubar` and `role="menubar"`); if the system menu fails to build (no permission, older shell) it falls back to the bar. A few ids are the shell's and are handled here, not by `run`: `edit.*` (`document.execCommand` on the focused field; enabled only while a text field has focus), `view.zoomIn`, `view.zoomOut`, `view.zoomReset` (the shell's `zoom` command, the same zoom steps as the old Rust menu), `view.fullscreen`, `window.minimize`, `window.maximize`, `window.close`, `app.quit` (`@tauri-apps/api/window`), `app.reload` and `help.notices`. Outside the desktop app the window ones are disabled. In the window (not with the system menu) the shortcuts shown in the bar are bound on `window` keydown in the bubbling phase and skipped when `defaultPrevented`, so a key the app already handles in `app.ts` (Cmd or Ctrl+P, Shift+L, backslash, Alt+P) is never run twice; `edit.*` keys are left to the browser. `menu.css` is imported here so the bar's rules ship with the module that draws it.

### src/styles/menu.css · the bar, the glass card and the more-below hint
- refers-to: src/styles/menu.css
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

The `.cv-menubar`, `.cv-menu-btn` and `.cv-menu*` rules of FormVis `shell.css` and `panels.css` (both the base set and the glass set at its end), with the 3a hint verbatim under the `fl-` names: the registered `@property --menu-more` so the mask can animate, the opaque-to-transparent mask from `100% - min(88px, 40%)` to `100% - min(22px, 10%)`, the 56 by 12 pill 6 px above the bottom with the 1 px glass border, 160 ms out and 490 ms back in (the transition of the state being entered runs, so `has-more` carries 490 ms), `no-fade` for the opening frame, `scroll-padding-block-end` so a focused row is scrolled clear of the fade, and no transitions under reduced motion. Colours, glass and radii read the family tokens (`--glass-bg`, `--glass-border`, `--glass-highlight`, `--glass-filter`, `--glass-shadow`, `--radius-xl`, `--text-primary`, `--text-secondary`, `--bg-tertiary`, `--fs-13`, `--fs-14`, `--ctl-md`); FormVis's 6 px card padding is `--space-1` here (the scale has no 6). The layer is `--z-menu`. `.fl-menubar` reserves `--ctl-md` of height so the bar's buttons arriving do not move anything, and hides under `.has-native-menus` or `[hidden]`.

### package.json · @tauri-apps/api
- refers-to: package.json :: dependencies
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`@tauri-apps/api` 2.12.5, exact, Apache-2.0 OR MIT: the first runtime dependency of the web client, for the macOS system menu, the shell's zoom command and the window buttons. Pinned to the 2.12 line to match the `tauri` crate (2.12.7 in `Cargo.lock`); the Tauri CLI refuses a minor mismatch between the two. Only `native-menu.ts` and `menus.ts` import it, and only by dynamic `import()`, so the browser build never loads it unless the desktop shell is there.

### src/dock/ · the family agent dock, module 2.2.1
- refers-to: src/dock/adapter.ts, agents.ts, chat.ts, consent.ts, dock.ts, dom.ts, icons.ts, keys.ts, placement.ts, state.ts, strings.ts, terminal.ts, tour.ts, dock.css
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Written out by hand from FormVis 2.9.0's `frontend/src/dock/` (FormDeck's copy is the same bytes); every file compares equal to the reference with `cmp`, so the module's `MANIFEST.json` hashes hold for these fourteen files. `CONTRACT.md` and `MANIFEST.json` themselves were not brought over. Nothing in the folder names an app: FormLedger's names, routes, words and classes are all in `dock-adapter.ts`. The terminal emulator (`terminal.ts`, xterm) is loaded by dynamic `import()` when the first tab opens, so it is its own chunk. Icons are the module's inline `currentColor` SVGs. Layers are `--z-raised` and `--z-overlay` from the scale in `ui/theme/tokens.css`.

### src/dock-adapter.ts · FormLedger's adapter and mountDock
- refers-to: src/dock-adapter.ts :: mountDock, reserveDock, formledgerDock, DockError, errorKind
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`mountDock(host: HTMLElement): { toggle(): void; open(): void; close(): void }` is the export the wiring uses. It applies the stored placement to `<html>` first (`reserveDock`, also exported so the entry can call it before the first paint), builds the `Dock`, mounts it in `host`, and sends `formledger:dock` with `{ open }` on every change of the dock's own state (its close button, Cmd or Ctrl+J), once after mounting, from a microtask so a listener added right after `mountDock` returns hears it. The dock keeps its layout under `formledger.agentDock`, not `formledger.dock`, which is the Preferences switch's `"1"` or `"0"`. Tabs offered: shell, Claude Code, Codex, Cursor. No Chat tab (FormLedger has no chat engine), no `consent` and no `storedChoice`: FormLedger has no MCP server, so no outside agent can ask anything and the adapter reports no consent questions; the module then shows no consent dialog, no Outside agents entry and no consent step in the guide. The ask line opens Claude Code with the text as its first message. Errors are FormLedger's `{error: {code, message}}`: 401 and 403 are refused, 409 `program_missing` is not installed, the router's own 404 "no such endpoint" or a 405 is an older engine, 429 is busy, 502 to 504 and a failed fetch are unreachable. The stream is a same-origin WebSocket carrying the session cookie; the engine checks the origin. Keys that leave a terminal: on a Mac Cmd+P, Cmd+comma and Cmd+backslash; elsewhere Ctrl+Shift+P and Ctrl+comma (plain Ctrl+P stays with the shell, where it is the previous command). Sentences overridden for FormLedger: `empty`, `tourPanelBody`, `tourChatBody`, `tourInstalledBody` and `tourReadyBody` (no Chat and no Antigravity here). Classes: `icon-btn`, `btn`, `btn--primary`, `input`, `field__hint`.

### src/styles/dock-tokens.css, src/styles/terminal.css · tokens and placement
- refers-to: src/styles/dock-tokens.css, src/styles/terminal.css
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`dock-tokens.css` maps every `--dock-*` token onto FormLedger's family names (`--bg-primary`, `--surface-1`, `--line-0` to `--line-2`, `--text-*`, `--accent-*`, `--space-*`, `--radius-*`, `--ctl-*`, `--fs-*`, `--font-mono`), so theme, accent and light mode reach the dock and the terminal colours. `terminal.css` turns the stored size into `--ft-dock-h` (bottom, at most 70vh) or `--ft-dock-w` (right, at most 60vw), both 0 unless the dock is open and the screen is the app. The dock is fixed to the bottom or right edge on `--z-dock` and `.app` gives up exactly that space (`block-size` less `--ft-dock-h`, `margin-inline-end` of `--ft-dock-w`), so opening, closing or dragging the dock moves only the app's bottom or right edge and rebuilds nothing. The `.app` rule is `:root[data-ft-dock][data-ft-dock-side] .app` so it wins over `shell.css` and over `home.css`'s `:root[data-menus="window"] .app` whatever order the sheets load in, and it subtracts `--fl-menubar-h` (0 when the bar is not in the window) as that rule does. The three sheets are imported by `dock-adapter.ts`.

### src/ui/home.ts, index.html, src/styles/home.css · the Home start screen in FormDeck's form
- refers-to: index.html :: .view--home, .home__brand, .home-start; src/ui/home.ts :: mountHome, section; src/ui/app.ts :: mountApp
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Home keeps its markup in `index.html` so its head and start cards exist before the app screen shows: the brand mark (the favicon at a fixed 26 by 26) and name, the daypart greeting, a Preferences button, and six start cards that each open a screen that already works (new sales invoice, new quote, new purchase invoice, record payment, the general ledger, templates). FormDeck's other actions have no FormLedger counterpart today: there is no import endpoint and no second company to open, so neither has a card. The existing dashboard tiles and the last five sales and purchase invoices are the body; `mountHome`, `tile` and `recentBlock` moved unchanged from `app.ts` into `home.ts`, now under "At a glance" and "Recent" headings, and they replace the `[data-ref="home-body"]` placeholder once at mount, while the app screen is still hidden. Removed from index.html: `<p class="home__eyebrow">FormLedger</p>`, `<a class="btn btn--primary" href="#/sales-doc?kind=invoice">New invoice</a>`, `<a class="btn btn--quiet" href="#/payment-in?new=1">Record payment</a>` (both are start cards now). Removed from app.ts: `home.classList.add("home--dash");` (the class is in the markup).

### src/ui/prefs.ts, src/ui/themes.ts, src/styles/prefs.css · Preferences in FormVis's form, theme and accent from the first frame
- refers-to: src/ui/prefs.ts :: prefsView, attachDock, toggleDock, menusInWindow; src/ui/themes.ts :: applyTheme, setTheme, setAccent, followSystem; src/ui/views.ts :: defsAll; index.html :: boot script
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Preferences is the view `#/preferences` (group Setup): a sticky rail of section tabs on the left and the sections stacked on the right, as FormVis's dialog lays them out; a tab scrolls to its section and an IntersectionObserver marks the tab in view, which changes only `aria-selected`. Sections: Appearance (Dark, Light, Match the system; six accents), Menus in Window (only on macOS; writes `formledger.menusInWindow`, the key `native-menu.ts` reads, and says it applies at the next start), Agents (a switch that opens or closes the dock through its handle and follows the dock's `formledger:dock` event; the dock keeps its own state under `formledger.agentDock`), Security (the app lock switch, through the existing `account.lock` command, shown under the same rule as the Account page). The four server settings in `internal/settings` (`instance.name`, `stock.allow_negative`, `purchasing.grni_account`, `purchase.expense_account`) have no HTTP route, so Preferences cannot show them without a new endpoint; none was added. The theme stays under `formledger.theme`; the accent is `formledger.accent`. The head script now also sets `data-accent` and `data-menus` (`native` only for the Tauri shell on macOS with Menus in Window off) before the body is parsed, and accents are CSS rules on `:root[data-accent]` with a light-theme pair each, so no style attribute is written (the server's `style-src 'self'` blocks those). `applyTheme` writes an attribute only when its value changes. Removed from app.ts: `const THEME_KEY = "formledger.theme";` and its `applyTheme(pref: string)` (now in `themes.ts`), the `localStorage.setItem(THEME_KEY, ...)` blocks in the user menu and `shell.theme.toggle`, and the inline `matchMedia(...).addEventListener("change", ...)` (now `followSystem`).

### src/ui/app.ts, src/engine/commands.ts, src/styles/home.css · wiring the menu bar and the dock
- refers-to: src/ui/app.ts :: mountShell, bindCommands; src/engine/commands.ts :: SHELL_COMMANDS; index.html :: .fl-menubar-host, .fl-dock-host
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

`SHELL_COMMANDS` names `app.home`, `app.preferences` (Mod+comma), `view.dock` and `view.menus-in-window` (hidden and disabled off macOS); `bindCommands` registers them. Ctrl or Cmd+comma is handled in the existing keydown handler, which calls `preventDefault`, so `menus.ts`'s key binding skips it. `mountShell` runs last in `mountApp`: `mountMenus` on the header above `#app`, with `enabled` read from the registry, and `mountDock` on `.fl-dock-host` (`display: contents`, so the dock's own `--z-dock` decides its layer); `reserveDock` runs first in `mountApp`. The bar's 30 px is a token, `--fl-menubar-h`, set only under `:root[data-menus="window"]`; `.app` loses that height and `--ft-dock-h`, so the bar never pushes the window. The host has `fl-menubar` from first paint and is hidden off the app screen and when the macOS menu is native. Checked with 4x CPU, 400 ms latency, 50000 B/s and cache off, hard reload at 1400 by 900, production build through `vite preview` against the 0.14.0 server binary: the first frame already had the theme and accent (dark violet, light orange, dark on Preferences), 0 later theme changes, layout shift 0 on each load; the bar was 0 high while the app was hidden and 30 high in the same frame the app appeared, sheet top 30 from that frame on. Theme and accent changes on Preferences: 0 shift, 1 text change in `.app` (the accent's name). Dock open and close: one step each, no in-between frame, `.app` 870 to 590 and back, bar and sheet top unchanged; Chrome counted 0.005 and 0.011 shift, both the sidebar footer following the app's bottom edge, which is the dock's reserved space and not a jump.

### src/ui/menus.ts · the in-window fallback claims the bar row

When the macOS system menu fails to build, `mountMenus` falls back to the in-window bar, but the head script had already set `data-menus="native"`, and `home.css` hides `.fl-menubar-host` and gives `.app` no bar row under that value, so the fallback bar stayed hidden. The fallback now sets `data-menus="window"` on the root before it unhides the host, so the row opens in the same task as the bar is built. Before: `void new NativeMenus(menuHost, () => MENUS).build().catch(() => {` followed directly by `host.hidden = false;`.

### src/dock-adapter.ts · xterm's styles under the strict CSP, as constructed sheets
- refers-to: src/dock-adapter.ts :: adoptScriptStyles, mountDock
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

The window's CSP is `style-src 'self'` and stays so. xterm 6 creates three `<style>` elements by script (`createElement("style")`, then `textContent`): the scrollbar colours, the row and span dimensions, and the theme (font family, colours, the cursor). Measured on a production build served by the engine with its real CSP, in headless Chrome at 4x CPU slowdown: seven `style-src-elem` violations, the terminal text in Inter instead of the monospace font and no cursor. Watching the dock host for those elements and copying them into sheets cannot reach zero violations: one of the reported hashes, `47DEQpj8...`, is the hash of the empty string, so the violation fires when the empty element is inserted, before any observer runs. So `mountDock` first replaces `document.createElement` for the tag `style` only: the caller gets an inert `<template>` (never rendered) whose `textContent` setter puts the text into its own `CSSStyleSheet` with `replaceSync` and adds that sheet to `document.adoptedStyleSheets`, and whose `remove()` takes the sheet out again, so xterm's later theme and size updates and its disposal stay in step. Constructed sheets are CSSOM and outside `style-src`, as the 0.14.0 column widths are. Every other tag goes to the real `createElement`. Style markup parsed from HTML never goes through `createElement` and stays blocked. FormLedger's own code creates no `<style>` elements (the CSP already refused them), so nothing else changes. Same check after: zero violations, zero console errors, rows 18 px each at 18 px steps, the monospace stack on the rows, the cursor drawn in the accent, `echo` answered; three adopted sheets, no `<style>` in the terminal.

### demos/, templates/ · what FormLedger ships to open and to start from
- refers-to: demos/*/data/formledger.db, demos/*/about.json, templates/*.json, README.md :: Demos and templates
- kind: rationale
- logged: v0.15.0 · 2026-12-01 (EST)

Nothing new in the engine. A demo is what FormLedger opens: a data folder, started with `FORMLEDGER_DATA`. A snapshot was not used because it is export only and nothing reads one back. A template is what the Templates screen creates from: the exact body `POST /api/templates` takes. `httpx.Decode` refuses unknown fields, so each file holds only `kind`, `name`, `description`, `category`, `termsDays`, `notes` and `lines`, and licence and credit live in `templates/README.md`. Chart-of-accounts starters were left out: the only loader is `POST /api/accounts/starter`, and it loads the one embedded chart. Another chart would need a new route.

The three demos (Larkspur Lane Cafe, Halftone Field Design Studio, Ironbark Hardware and Supply) were made through this branch's engine and its own API on a fresh data folder, from a script kept outside the repository. Each has the starter chart, the fiscal year 2026, a tax rate (cafe 8 percent, hardware 7.25 percent), a warehouse, items with stock settings, customers, suppliers and an opening capital entry. Each then has September to November 2026 of confirmed purchase orders with posted receipts and supplier invoices, rent and utility bills, sales orders with posted delivery notes and invoices, direct invoices, payments both ways (one part paid, some open) and quotes. The engine was stopped cleanly. Then one row was written straight into the database: `settings.instance.name`, the company name, because the setting has no route. The WAL was checkpointed, the journal mode set to DELETE, and the file vacuumed. Opening writes to a data folder, so the README says to open a copy. Every demo has one owner, `owner@<demo>.example`, password `formledger-demo`. The `.db` files are committed with `git add -f`, because `.gitignore` has `*.db`.

Checked by script, opening a copy of each committed folder in this branch's engine:
- Home's calls answered: owed to you, you owe, cash, and 5 rows each of sales and purchase invoices.
- The trial balance had 10 to 12 accounts and was balanced; the balance sheet balanced.
- Net profit for the quarter: 930.75 (cafe), 15,377.00 (studio) and 853.59 (hardware).
- `/api/reports/verify` passed all five checks.
- Signed in through the window in headless Chrome, Home showed 10 invoice rows and three filled tiles, and the Trial balance screen showed its table.
- Receivables, payables and the stock ledger all agree with their ledger accounts.

The 48 templates were each posted with a write-scope app token to a fresh company with the starter chart, as `templates/README.md` says. All 48 answered 201 and all 48 are listed. Each `POST /api/templates/{id}/use` answer was then saved as a real draft through `/api/sales/docs` or `/api/purchase/docs`, and all 48 drafts were saved.

### index.html, src/styles/shell.css, src/ui/app.ts · the agent and gear buttons at the top right
- refers-to: index.html :: .topbar__tools; src/styles/shell.css :: .topbar, .topbar__tools; src/ui/app.ts :: bindTools
- kind: rationale
- logged: v0.15.1 · 2026-12-01 (EST)

The Form shell standard, line 1: the top bar ends with FormPortal's icon buttons, the agent (robot) button and then the gear. Both SVGs are FormPortal's `index.html` lines 39 and 59 byte for byte (checked with a string compare), and the button style is FormPortal's `.top .icon-btn` (30 px square, 1 px raised edge, 7 px radius, 6 px gap, 16 px glyph at stroke 1.7), mapped to FormLedger's tokens. The top bar grid gains a third `auto` column, so the crumbs keep their `minmax(0, 1fr)` and nothing in the first two columns moves. The right padding goes from `--space-4` to `--space-3` so the gear sits as close to the edge as FormPortal's.

The robot button runs `view.dock`, the same command as View, Agent Dock and Ctrl or Cmd+J. Its pressed look is CSS on `:root[data-ft-dock="open"]`, which `reserveDock` sets before the dock mounts, so a dock saved open shows the pressed button on the first app frame with no class change after. `aria-pressed` follows the `formledger:dock` event the adapter already sends. The gear carries `data-prefs-open` and `aria-haspopup="dialog"`, as FormPortal's does; one delegated click listener runs `app.preferences` for every `[data-prefs-open]`, so the Home button and the user menu item can carry the same attribute. The sidebar head is unchanged: icon, name and version only.

### src/ui/prefs-dialog.ts, src/styles/prefs-dialog.css · Preferences as FormVis's floating dialog with the wire
- refers-to: src/ui/prefs-dialog.ts :: mountPrefsDialog; src/ui/prefs.ts :: prefSections; src/ui/views.ts :: apply; src/ui/app.ts :: app.preferences; index.html :: [data-prefs-open]
- kind: rationale, removed-code
- logged: v0.15.1 · 2026-12-01 (EST)

The Form shell standard, line 2: Preferences is a floating dialog, never a page. Ported by hand from FormVis 2.9.0 `ui/app-dialogs.ts` (`SettingsDialog`, `markSection`, `drawWire`) and `styles/dialogs.css` 155 to 195, through FormPortal's port in `extensions/prefs/index.ts`, which uses a native `<dialog>` with `showModal()`. The native dialog gives the dimmed window (`::backdrop`, `--bg-scrim`), the top layer (no z-index needed for the frame, so the one scale is untouched), an inert window behind it and Esc through the `cancel` event. A Tab and Shift+Tab handler wraps focus inside the dialog, so the browser chrome is never reached either. A click whose target is the dialog itself (the backdrop) closes it. So do the close button, Done, a route change and leaving the app screen (sign out, lock).

The rail floats 28 px left of the panel (`inset-inline-end: calc(100% + var(--space-7))`), FormVis's 232 px, and folds to 76 px icons below 1040 px wide, where the panel moves in to 112 px. The wire is FormVis's: an SVG at the frame's origin with a shade path and a line path, from the active tab's right edge along a trunk in the gap to the port on the panel's left edge at the header divider. It is redrawn on rAF from a ResizeObserver on the frame, window resize and every section change, and only the two `d` attributes and the port's `transform` change, each only when its value differs. FormVis and FormPortal stack every section and scroll-spy them; the standard asks for one section at a time, so each card is `hidden` unless current and the pages scroll back to the top on a switch. The frame has a fixed size (`min(780px, 100vw - 300px)` by `min(86vh, 620px)`), so switching sections changes nothing outside the pages box. FormVis opens and closes its dialogs with no transition (`Dialog.open` and `close` only flip `hidden`), and this does the same.

Every setting stays: Appearance (theme, accent), Menus in Window (macOS only), Agents ("Show the agent dock", the `formledger.agentDock` state the dock already restores before it mounts) and Security (the app lock, which goes through the engine's `account.lock` command, and the Account link). `prefs.ts` keeps the section builders and exports `prefSections(engine)`; `security` takes the engine instead of a view context. Every way in opens the dialog: the gear, Ctrl or Cmd+comma, the FormLedger menu (macOS) or Edit menu (Windows, Linux) Preferences item, the palette, Home's Preferences button and the user menu item (both now `button[data-prefs-open]` instead of links), and an old `#/preferences` link, which `views.ts` turns back into the hash of the view showing and then opens the dialog.

Removed from `src/ui/prefs.ts`, the page view and its scroll spy:

```
export function prefsView(): ViewDef {
  return {
    id: "preferences",
    title: "Preferences",
    group: "Setup",
    nav: false,
    icon: "settings",
    mount(host, ctx) {
      ...
      host.append(h("div", { class: "prefs" }, nav, pages));
      const scroller = host.closest<HTMLElement>("[data-ref='views']");
      const spy = new IntersectionObserver(
```

Removed from `src/ui/views.ts`: `import { prefsView } from "./prefs";` and `const defsAll = [...ALL_VIEWS, ...HUB_VIEWS, prefsView()];`. Removed from `src/ui/app.ts`: `"app.preferences": go("preferences"),`. Removed from `src/styles/prefs.css`: the page layout rules `.prefs`, `.prefs__nav`, `.prefs__tab` and its states, `.prefs__tabicon`, `.prefs__tablabel`, `.prefs__pages` (with `padding-block-end: 40vh`), `.prefs__sec`, `.prefs__sechead` and the `max-width: 760px` media query. Removed from `index.html`: `<a class="btn btn--quiet" href="#/preferences">Preferences</a>` and `<a class="menu__item" role="menuitem" href="#/preferences">`.

### src/dock-adapter.ts · the Antigravity tab
- refers-to: src/dock-adapter.ts :: PROGRAMS, KINDS, record, formledgerDock
- kind: rationale, removed-code
- logged: v0.15.1 · 2026-12-01 (EST)

The dock module (FormVis's, under `src/dock/`) already carries Antigravity: its row in `agents.ts`, its glyph and its strings, and the `K` type parameter FormVis's adapter uses (`DockAdapter<'antigravity'>`). FormLedger's adapter left it out, so the shell standard's line 3 (Claude Code, Codex, Cursor and Antigravity tabs when installed) failed. The adapter now names `Extra = 'antigravity'`, adds it to the built-in tabs, to the status it reads from `/api/agent/status` and to the terminal kinds it accepts back, and opens it through `POST /api/terminal/agent` like Codex and Cursor. The engine side is in `internal/HASHOUT_LOG.md`. Removed: `const PROGRAMS: readonly DockProgram[] = ['claude', 'codex', 'cursor'];`, `const KINDS: readonly PtyKind[] = ['shell', 'claude', 'codex', 'cursor', 'agent'];`, `tabs: () => ({ builtin: ['shell', 'claude', 'codex', 'cursor'] })` and the tour lines "Codex and Cursor each get a button of their own here", which now name Antigravity too.

### src/ui/prefs-dialog.ts · the rail first in focus order, and the trap's list
- refers-to: src/ui/prefs-dialog.ts :: mountPrefsDialog, FOCUSABLE
- kind: warning-context, removed-code
- logged: v0.15.1 · 2026-12-01 (EST)

Found in the throttled check: Tab from the active rail tab left the dialog for the page body. Two causes. The rail was appended after the footer, so the active tab was the last tabbable node in DOM order; and the trap's selector counted the inactive rail tabs (`tabindex="-1"`, roving focus), so its "last" was a tab that Tab never lands on and the wrap never fired. The rail is now the dialog's first child (it is absolutely placed, so the grid of head, pages and foot is unchanged), giving the order rail, close, section, Done, and the selector drops anything with `tabindex="-1"`. After: 25 Tabs and 10 Shift+Tabs all stayed inside, at 1440 by 900 and 1000 by 700. Removed: `h("dialog", { ... }, head, pages, foot, rail, port)` and `"button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex='-1'])"`.

### index.html, src/ui/traffic-lights.ts, src/styles/shell.css, src/styles/home.css · the traffic-light inset
- refers-to: index.html :: pre-paint script, [data-tauri-drag-region]; src/ui/traffic-lights.ts :: watchTrafficLights; src/ui/theme/tokens.css :: --fl-traffic-w, --fl-sidebar-w-lights; src/styles/shell.css :: .sidebar__head; src/styles/home.css :: .fl-menubar-host
- kind: rationale
- logged: v0.15.1 · 2026-12-01 (EST)

The Form shell standard, line 5, with the overlay title bar the shell now asks for on macOS (`src-tauri/HASHOUT_LOG.md`). The pre-paint script sets `data-fl-lights="inset"` in the macOS Tauri window, on the same test it already uses for `data-menus` (`__TAURI_INTERNALS__` and a Mac platform), so the inset is in the first frame. The server hashes the inline script for its CSP when it serves the page, so the longer script needs no other change. `--fl-traffic-w` is 78 px, FormVis's `--cv-traffic-w`. With the menus in the macOS menu bar it is the sidebar head's start padding; with Menus in Window it is the in-window menu bar's start padding instead, because that bar is then the top row. `watchTrafficLights` asks `isFullscreen()` on every resize (the later answer wins) and sets `full`, which drops the padding, or `inset` again. That is FormCite's `traffic-lights.ts`, renamed.

With the inset, the head had 33 px too little for the icon, "FormLedger" and the version, and the name was cut with an ellipsis (measured in a stand-in macOS shell). With native menus the sidebar is `--fl-sidebar-w-lights`, 312 px instead of 264 px. It keys on the attribute being present, not on its value, so entering or leaving full screen does not change the sidebar's width. Measured after: icon and name from 86 to 215 px, version from 234 to 296 px, nothing cut; in full screen the head starts at 8 px. Windows, Linux and the browser have no `data-fl-lights` and keep 264 px.

The window is moved by `data-tauri-drag-region="deep"` on the top bar, the sidebar head and the in-window menu bar. In Tauri 2.12.7's `drag.js` (the locked version), a bare attribute drags only on a press on that element itself, so the crumbs, the title, the brand and the version would not move the window; `deep` drags on any press in the row, and a button, link or other clickable element without the attribute still blocks the drag, so they keep clicking. In a browser the attribute does nothing.

### src/styles/account.css, src/styles/prefs.css · the Form apps' toggle switch for every on/off setting
- refers-to: src/styles/account.css :: .switch, .switch__text, .switch input[type="checkbox"]; src/styles/prefs.css :: .prefs__switch
- kind: rationale, removed-code
- logged: v0.15.1 · 2026-12-01 (EST)

The coordinator's review of the 0.15.1 captures: "Show the agent dock" drew as a plain checkbox, and so did the app lock in Preferences > Security and on the Account page. The Form apps use a toggle switch. FormPortal styles the checkbox itself (`main.css` `.switch`: `appearance: none`, a 36 by 20 px track with radius 10 px, `--bg-tertiary` with a 1 px `--border-light` inset edge, a 16 px knob drawn by `::after` 2 px in, `--text-primary` with `--shadow-sm`, the accent track and a 16 px knob move when checked, and the focus outline). FormVis draws the same sizes with a track span and a knob span (`dialogs.css` `.cv-toggle`). FormLedger's markup is already `<label class="switch"><input type="checkbox" role="switch"><span class="switch__text">`, so FormPortal's rule is applied to that input and no DOM changes: the control is still a real checkbox with `role="switch"`, inside its label (a click on the text toggles it), Space toggles it, the existing `.switch input:focus-visible` ring applies, `:disabled` fades it as FormVis does, and the colours are tokens, so dark and light follow. The row puts the text left and the switch right, as FormVis's `cv-toggle-row` does; in Preferences the row stretches across its group (`.prefs__switch { justify-self: stretch }`), so every switch lines up at the group's right edge. The knob slides with `--dur-fast`, and not at all under reduced motion. The switch is 20 px tall, inside the text's line box, so no row changes height. Checked under 4x CPU throttling on a desktop-mode server (dark and light): every switch is 36 by 20 with `appearance: none`, the knob sits at translateX(16px) when on, Space and a click on the label both toggle the dock, and there was no layout shift in Preferences or on Account. The boolean fields of the Setup forms (`ui/views/masters.ts`) are record data, not settings, and keep their checkbox.

Removed from `.switch`: `grid-template-columns: auto minmax(0, 1fr);` and `column-gap: var(--space-2);`, now `minmax(0, 1fr) auto` and `var(--space-4)`.

### src/ui/dom.ts, src/main.ts · revealApp tells the desktop shell the page has painted
- refers-to: src/ui/dom.ts :: revealApp, twoFrames, REVEAL_WAIT; src/main.ts
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

The owner: "formledger takes 30 seconds JUST TO open" (the released macOS app, 0.15.1). Cause: the shell (`src-tauri/src/reveal.rs`) builds the main window at alpha 0 on macOS and shows it when the page invokes `app_ready`, or after its fallback, then 20 s. v0.1.0 removed the invoke from `revealApp` while the repo had no desktop shell (see #src-ui-dom above), and it was never put back when the shell landed: nothing under `web/src` invoked `app_ready`, so every macOS launch waited the full 20 s after the engine was up. FormCite had the same hole and fixed it in 0.15.1 (its commit 34b278c); this is that fix. Windows and Linux build the window visible (`reveal::BUILD_VISIBLE`) and never waited.

The engine is not the wait. Built here with the Makefile's flags, desktop mode, time from spawn to the ready line and to the first answer on `/api/health`, three runs each: fresh data folder 178 to 263 ms first start (makes the key) and 145 to 181 ms after; the Larkspur demo copied in 185 to 263 ms first start (encrypts it) and 152 to 203 ms after; Ironbark demo with no network at all (own network namespace, DNS failing) 319 to 791 ms, fresh 209 to 409 ms. Nothing on the start path reaches the network: `app.CheckUpdates` is never called, the dock probes agents only when asked. The shell reads the engine's ready line from its stdout; there is no health poll or fixed sleep.

`revealApp` waits two frames twice, each also settling after 120 ms because WebKit may hold `requestAnimationFrame` in a window on screen at alpha 0, then, in the desktop shell only, imports `@tauri-apps/api/core` (already a chunk for the zoom command) and invokes `app_ready`. It writes no node, class or style, so there is nothing to flash or shift; the window first shows on a page that has already painted. Measured with the built bundle served by the engine, a stub `__TAURI_INTERNALS__` recording calls, navigating to `/desktop/enter?key=...` as the shell does: before, no call in any run; after, `app_ready` at 362 to 2674 ms (Chromium at 4x CPU throttling, a busy machine) and 410 to 943 ms (WebKit).

Correction, same day: that first version fired `app_ready` before first contentful paint (verify: 6 of 6 runs at 4x throttling; the runs above show it too, e.g. FCP 724 ms, app_ready 560 ms), because the 120 ms backstop on each two-frame wait beat the animation frames. `revealApp` now waits for the `first-contentful-paint` entry from a buffered `PerformanceObserver` on `paint`, then two frames (120 ms backstop, safe once paint is seen), then invokes. If no paint entry arrives in 1500 ms (`PAINT_BACKSTOP`: WebKit may withhold frames and so paint in an alpha 0 window, or the entry type is unsupported) it goes ahead rather than leave the window to the shell's 6 s fallback. Measured after, 12 runs: Chromium at 4x, FCP 452 to 1104 ms and app_ready 50 to 103 ms after it; WebKit, FCP 221 to 385 ms and app_ready 100 to 147 ms after it. After FCP in every run.

### src/ui/agent-bridge.ts, src/engine/agent.ts · every user action is a command agents can run
- refers-to: src/ui/agent-bridge.ts :: mountAgentBridge, consentFeed, registerShell; src/engine/agent.ts :: registerAgentCommands; src/ui/menus.ts :: shellEntries; src/dock-adapter.ts :: consent
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

The owner's rule: agents must be able to do everything a user can. The registry in `engine/commands.ts` already had typed params, `invoke`, `catalogue`, `mutates` and `risky`, but the page buttons called engine functions directly and the menus' window and edit actions sat in `menus.ts`'s `SHELL` table outside it. `engine/agent.ts` registers each page action over the same engine function the button calls (documents, payments, goods receipts and delivery notes, master lists and the cash rule, reports and dashboard series, templates), so the button and the command cannot drift in what they send. The buttons are not rewired to the commands this release: that is a wider edit of every view for no change in behaviour. `shellEntries()` lifts the `SHELL` table into the registry with its menu labels; `prefs.get` and `prefs.set` cover Preferences (theme, accent, dock, menus in window; the app lock is `account.lock`). Long lists are cut to a limit with the full count.

The bridge opens `GET /api/live?window=1` (EventSource, which reconnects by itself) only once the screen is `app`, after the first paint, so start-up is not delayed; it closes on sign-out. It posts the catalogue, with each command's `enabled` at that moment, 250 ms after the registry, the route or the user changes, and only when it differs from the last one sent. A `command` event runs `commands.invoke` and posts the result; a mutating command then dispatches `formledger:live` itself, because the window's own API calls carry its id and its own changes are ignored on the stream. A toast names mutating agent runs and agent changes (one replacing toast each, ids `agent-run`, `agent-live`). `consent` and `consent-closed` events feed `consentFeed`, which the dock adapter passes as `consent`, so the shared Consent dialog (Deny, Allow once, Always allow) is the approval flow.

### src/ui/views.ts, src/ui/views/*.ts, src/engine/session.ts · live refresh of the open page
- refers-to: src/ui/views.ts :: ViewDef.refresh, refreshActive, view.open, view.current, view.refresh; src/ui/views/docform.ts :: reload, untouched; src/ui/views/payments.ts :: reload, untouched; src/ui/views/masters.ts :: refresh; src/engine/session.ts :: WINDOW_ID
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

`Api.call` sends `x-formledger-window` so the engine's change events name the window that made them and that window ignores its own. On a change from elsewhere the active view refreshes: views whose `show` already reloads (lists, ledger screens, statements, dashboards, templates, payment lists, receipts and delivery notes) are shown again; master lists, which load once, gained `refresh` (reload the table and the cash rule); the document and payment forms gained `refresh`, which reloads the open record and fills it through the existing in-place setters (`setValue`, `sameLines`, the picker only when the party differs), so nothing is rebuilt and nothing flashes. If the open record is a draft the person has edited (the inputs differ from the loaded record), it is not overwritten; a toast says it changed elsewhere. Views with `refresh` that are not open are marked stale and refresh when next shown. `view.open` sets the hash, so history, the sidebar and Back behave as for a click.

### index.html, src/ui/account.ts, src/engine/index.ts · App tokens on Account
- refers-to: index.html :: section[data-ref=tokens]; src/ui/account.ts :: bindTokens; src/engine/index.ts :: loadTokens, tokens.create, tokens.revoke
- kind: rationale
- logged: v0.15.2 · 2026-12-03 (EST)

The dock now mints a token per agent tab, and the owner must be able to see and revoke it; Account had no token screen at all (the cli's hints already pointed there). The panel reuses the People panel's markup and classes (`form--row`, `link-row`, `invites`, `invite-row`), so no CSS was added. It is hidden until a user is signed in and lives on the Account view, which is not shown at start, so it cannot shift the first paint. Rows are keyed by token id: new ones are appended, gone ones removed, the "last used" text patched in place. The list loads on sign-in and each time Account opens (`nav.account`), not on a timer. `tokens.create` and `tokens.revoke` are commands like every other action, and the engine refuses both to agents.

### src/dock/ · the dock module brought to 2.3.1 by hand
- refers-to: src/dock/adapter.ts :: DockAdapter.install, DOCK_PUBLIC; src/dock/agents.ts :: DOCK_AGENTS; src/dock/icons.ts :: grok; src/dock/strings.ts :: grok, install, installing, installed; src/dock/dock.ts :: install, installed, boot, say, ended; src/dock/dock.css
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

FormLedger keeps the dock folder without the family's `MANIFEST.json`, so the 2.3.1 changes were made here by hand, hunk by hunk, after reading FormVis's 2.3.1 folder (sprint reference `ref/dock/`). After the edits every file compares equal to that reference. What 2.3.1 brings: Grok in the kind list with its own picture; an optional adapter `install(kind, {cols, rows})`, which gives a missing program an Install button in its More agents row (`menu.install.[kind]`) and Claude Code's not-installed note one too (`note.install`), both with the button and primary classes; one install at a time; when the install tab ends the dock asks the status again and opens the program if it is now there; and Claude Code as the first tab when the dock opens with nothing open and Claude Code is installed (a shell otherwise). Changed sentences: `programMissing`, `notInstalled` and the two guide bodies that list the other programs. The window is English only, so there are no language tables to extend.

### src/dock-adapter.ts, src/ui/app.ts, src/ui/prefs.ts · Install buttons and the Install commands
- refers-to: src/dock-adapter.ts :: formledgerDock.install, DockControl.install, mountDock; src/ui/prefs.ts :: installAgent; src/ui/app.ts :: bindCommands (dock.install.*)
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

The adapter's `install(kind, {cols, rows})` posts to `/api/terminal/install` and returns the tab record, which is what makes the dock module draw the Install buttons. The command registry gains `dock.install.claude`, `.codex`, `.cursor`, `.antigravity` and `.grok`, labelled "Install <Program>" in the View group, so the palette finds them; each opens the dock and starts the install through the module, so the one-at-a-time rule and the open-when-done step are the module's. They are `risky`, so an agent that runs one through the window bridge waits for the owner's yes: installing software is not something an agent should do unasked.

### src/ui/desktop-entry.ts, src/ui/prefs.ts, src/main.ts · the applications menu notice and switch
- refers-to: src/ui/desktop-entry.ts :: entryStatus, entryKnown, setEntry, noticeEntry; src/ui/prefs.ts :: desktopEntry; src/main.ts
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

After the first paint, `noticeEntry` asks the shell `desktop_entry_status` once (outside the desktop app there is no `__TAURI_INTERNALS__` and nothing is asked). Only when the outcome is `added`, the first start of an AppImage, the app's own toast says "FormLedger was added to your applications menu. You can remove it now or turn this off at any time in Preferences." for 15 s with a Remove action that calls `desktop_entry_set(false)` and replaces the toast with the result. No new overlay: the toast root and its layer already exist. FormLedger calls its settings Preferences, so the sentence names Preferences. Preferences, Appearance gains the group "Applications menu" with the switch "Add to the applications menu (AppImage)", shown only when the shell reports `appimage: true`; a failed change puts the switch back and shows a one-line note. The status is asked at start, long before Preferences can be opened, so the group is already shown or hidden when the dialog first draws.

### src/ui/ui-scale.ts, src/main.ts, index.html · the interface size, before the first paint
- refers-to: src/ui/ui-scale.ts :: bootScale, syncScale, setScale, scaleChord; src/main.ts; index.html :: the head script
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

`ui-scale.ts` is the family file, copied unchanged (key `formai.uiScale`, event `formai:ui-scale`, presets 75 to 150%, custom 50 to 200%). In the desktop app the shell applies the saved zoom as the page loads, and `syncScale` copies the shell's value into the page's key so the menus and Preferences show it. In a browser tab there is no shell, so the zoom is CSS `zoom` on the root: the head script in `index.html` sets it before the body is parsed (the same place that already sets the theme), and `bootScale` at the top of `main.ts` repeats it for a page that skipped the script. Both read the same key and clamp the same way, so they never disagree; a value of 1 writes nothing.

### src/ui/prefs.ts, src/ui/menus.ts, src/ui/app.ts, src/styles/prefs.css · Interface size in Preferences, the View menu and the keys
- refers-to: src/ui/prefs.ts :: interfaceSize, appearance; src/ui/menus.ts :: SHELL (view.zoomIn, view.zoomOut, view.zoomReset), zoom; src/ui/app.ts :: bindCommands (keydown); src/styles/prefs.css :: .prefs__scale, .prefs__scale-row, .prefs__group[hidden]
- kind: rationale, removed-code
- logged: v0.17.0 · 2026-12-11 (EST)

Preferences, Appearance has "Interface size": the six presets as the same segmented radio group the theme uses, and a Custom number field in percent (50 to 200, applied on change or Enter); both follow `formai:ui-scale`, so a change from the menu or the keys shows at once, and the field is not rewritten while it has focus. The View menu already had Zoom In, Zoom Out and Actual Size (Mod and =, -, 0), which called the shell's old `zoom` command and were off outside the desktop app; they now run `zoomIn`, `zoomOut` and `zoomReset`, so the window bar, the macOS menu bar, the command palette (the shell entries are in the registry) and agents all change the one saved size, in a browser tab too. The keys go through `scaleChord` first in the window's own keydown handler, which also takes Ctrl or Cmd with + (shifted =) and _; it marks the event handled, so the in-window menu bar's own binding for the same chord does not run it twice. No FormLedger screen uses those chords for a canvas (charts do not zoom). `.prefs__group` sets `display: grid`, which beat the `hidden` attribute, so hidden groups get `display: none` explicitly. Removed from `menus.ts`: `const zoom = (how: "in" | "out" | "reset") => (): void => { void import("@tauri-apps/api/core").then((m) => m.invoke("zoom", { how })).catch(() => undefined); };` and `enabled: inTauri` on the three items.

### src/ui/themes.ts, src/ui/theme/tokens.css, src/ui/prefs.ts, src/ui/app.ts, index.html · 26 themes, FORM-DARK for new users, readable text on the accent
- refers-to: src/ui/themes.ts :: THEMES, DEFAULT_THEME, DEFAULT_ACCENT, THEME_CHOICES, isThemePref, themeIsLight, accentInk, readTheme, applyTheme, setTheme, setMode; src/ui/theme/tokens.css :: `:root[data-skin=...]`, `--on-accent`; src/ui/prefs.ts :: appearance; src/ui/app.ts :: bindUserMenu, shell.theme.toggle; index.html :: the head script
- kind: rationale, removed-code
- logged: v0.17.0 · 2026-12-11 (EST)

FormLedger had two themes of its own (Dark and Light) and Match the system. It now offers 26: its own two, kept as they were and named FormLedger Dark and FormLedger Light, and 24 from the family set (`family-themes.ts`, the sprint's reference): FORM-DARK, AMOLED Black, Studio Dark, NodeMode Dark, GitHub Dark, Midnight Blue, Forest, Ember, Violet Haze, Slate, Mono Ink, Deep Ocean, Rose Noir, Terminal Green, High Contrast, Graphite, Dusk, Fjord and Aurora (dark), and Sand, Paper, Mist, Sage and Blossom (light), so 6 light in all with FormLedger Light. Two family entries are not taken: the family's Light, whose id `light` is FormLedger Light's saved value and whose place FormLedger Light fills, and Cocoa, the last family dark theme, dropped to stay at 26. Match the system stays as a choice outside the 26 (it switches between FormLedger Dark and Light).

How a family theme maps: `data-theme` stays `dark` or `light` (every existing light rule keys on it), and a new `data-skin` names the family theme; its block in `tokens.css` sets FormLedger's own surface tokens from the family variables: `--ground` from `--canvas-bg`, `--sheet` from `--bg-primary`, `--surface` from `--bg-secondary`, `--surface-2` from `--bg-tertiary`, `--border` and `--border-strong` from `--border-color` and `--border-light`, `--text` from `--text-primary`, `--text-muted` as a 55/45 mix of the family's secondary and muted text, and `--text-faint` from `--text-muted`. The family aliases (`--bg-primary` and the rest) already point back at these tokens, so the dock and Preferences follow. The skin blocks come after the light block, so they win over it at the same specificity. AMOLED Black sets all four surfaces to `#000000` (the family's `--bg-tertiary` `#0d0d0d` is not used there), so every background and panel is true black; FORM-DARK is the family's copy of FormPortal's AMOLED, with `#141414` for raised fields.

Defaults: a device with nothing saved under `formledger.theme` now starts on FORM-DARK (it was Match the system); the accent default stays Violet, `#9a8cff` in dark themes, which is FormLedger's hue in the family list. Saved values are read as before and kept exactly: `dark`, `light` and `auto` are still valid ids and mean what they meant, and no storage key or format changed. The head script knows the 26 ids and the six light ones, so the first frame is already in the chosen theme. The user menu's Light and Dark items and Toggle dark mode (Ctrl or Cmd+Shift+L) now switch the mode: a press that changes the mode goes to FormLedger Light or to FORM-DARK, and a press for the mode already shown keeps the current theme; each item is ticked by the mode in use.

Text on the accent: `accentInk` (the family function, WCAG luminance, black or white, whichever contrasts more) runs on the computed `--accent` each time the theme or accent is applied and is set on the root as `--accent-contrast`; `--on-accent`, which the primary buttons, the selected Preferences tab, the dock's buttons and `--text-on-accent` already read, is now `var(--accent-contrast, ...)` with the old dark and light values' nearest ink as the first-frame fallback. FormLedger's `--accent-ink` already means accent-tinted text, so the readable ink is `--accent-contrast`. The theme-color meta follows the theme's `--ground`. Preferences shows the 26 in a select grouped Dark and Light, after Match the system; agents get the same ids through `prefs.set`. Removed from `themes.ts`: `export type ThemePref = "dark" | "light" | "auto";`, the three-entry `THEME_CHOICES` (`["dark", "Dark"], ["light", "Light"], ["auto", "Match the system"]`), `return v === "dark" || v === "light" || v === "auto" ? v : "auto";` and `const light = pref === "light" || (pref === "auto" && systemLight());`; from `prefs.ts` the three-button theme radio group; from `tokens.css` `--on-accent: #0c0b14;` and `--on-accent: #ffffff;`.

### index.html, src/styles/shell.css, src/ui/prefs.ts, src/ui/menus.ts, src/ui/app.ts · the side panel's brand and About with the version
- refers-to: index.html :: .ws-switch; src/styles/shell.css :: .ws-switch__text, .ws-switch__by; src/ui/prefs.ts :: about, prefSections; src/styles/prefs.css :: .prefs__brand, .prefs__version; src/ui/menus.ts :: MENUS (Help); src/ui/app.ts :: help.about
- kind: rationale
- logged: v0.17.0 · 2026-12-11 (EST)

FormLedger's Home is its main window, and the side panel's head is the sidebar's top row, so FormDeck's `fd-home-brand` (mark, name, "by nodemode.ai") goes there: the FormLedger icon tile and name stay, with "by nodemode.ai" set under the name in the small muted size. It is a second line, not FormDeck's one line, because the server's live dot and version already sit at the right of the same 264 px row and one line would cut the name; the row is the top bar's height either way, so nothing below moves. Checked at 75, 100 and 150%: no clipping. About: macOS already has the system About (the shell's predefined item, which shows the bundle version). Elsewhere, and in the window's own menu bar, there was none, so Preferences gains an About section (mark, name, "by nodemode.ai", "Version v..." and the one-line summary) and Help gains About FormLedger (shown in the window's menu bar) which opens it, also a command in the palette. The version is the one the server reports at `/api/health`, which is `app.Version` in `internal/app/version.go`, the constant the release bump already sets; it follows the health state, so it is right as soon as the server answers.

### src/styles/dock-tokens.css · the More agents menu wraps its sentences and stays inside the dock
- refers-to: src/styles/dock-tokens.css :: `.ft-dock .ft-dock-menu`, `.ft-dock-menu-how.field__hint`, `.ft-dock-empty.field__hint`, `.ft-consent-notice.field__hint`
- kind: fix
- logged: v0.17.0 · 2026-12-11 (EST)

Found while checking the Install buttons in Chrome: the adapter gives the module `field__hint` as its note class, and FormLedger's `.field__hint` (in `parts.css`, for one-line form hints) is `white-space: nowrap` with `overflow: hidden`. In the More agents menu, whose rows are a flex column that sizes to content, each row's sentence became one line 670 to 700 px wide, so the 340 px menu ran past the right edge of the window and cut every sentence; the empty-dock sentence and the consent notice had the same rule. Those three notes now wrap. And the menu, an absolute box under the dock's head with no height limit, ran past the bottom of the window once five programs each had a sentence, a command and an Install button, so the last rows could not be reached; it is now limited to the dock's height under its head and scrolls inside. Both rules live in the app's own dock stylesheet, so the module's files stay as the family's. Measured after: the menu's content is 338 px wide in its 338 px box, and its bottom is inside the window at 1280 by 800 with the dock at the bottom.

### src/dock/terminal.ts · the dock's terminals draw with WebGL, so the page's style-src stays 'self'
- refers-to: src/dock/terminal.ts :: createTerm, open; package.json :: @xterm/addon-webgl
- kind: fix
- logged: v0.18.0 · 2026-12-11 (EST)

xterm 6.0.0's DOM renderer gives every cell with a 24-bit colour (and some contrast-adjusted cells) a `style="color:#..."` or `style="background-color:#..."` attribute through `setAttribute`. The window's policy is `style-src 'self'` (internal/static/static.go `buildCSP`), so Chrome refused each one ("Applying inline style violates ... style-src 'self'", directive `style-src-attr`) and Claude Code's colours were missing. Measured in headless Chrome against a built server, one shell tab printing a 24-bit foreground, a 24-bit background and an ANSI red: 64 `style-src-attr` violations and no 24-bit pixels on 0.17.0. The canvas addon is gone in xterm 6, so `open` now loads `@xterm/addon-webgl` 0.19.0 (MIT, the version paired with xterm 6.0.0 and the one FormSubstrate ships) right after `term.open`, in the same task, so a tab never paints with the DOM rows first. The WebGL renderer draws text into a canvas and sets only CSSOM properties (`el.style.width` and the like), which a CSP does not govern; the check logged no `style-src-elem` violation before or after. After: 0 violations, the pink and blue cells drawn, the same with 4x CPU and a slow network. The policy is unchanged: `style-src-attr 'unsafe-inline'` would also have stopped the errors, but it lets any injected markup carry inline styles, and this needs nothing allowed. When WebGL 2 is missing or its context is lost, the addon is disposed and xterm falls back to its DOM renderer: the terminal still works, and only its 24-bit colours are refused as before. This makes `terminal.ts` the one file in `src/dock/` that differs from the family module 2.3.1 (one import and three lines in `open`); bring it back to the reference when the module takes the renderer itself.

### web/src/dock · module 2.4.0

- refers-to: web/src/dock/agents.ts, dock.ts, dock.css, icons.ts, strings.ts; web/src/dock-adapter.ts :: formledgerDock, mountDock, openAssistant; web/src/ui/dock-tabs.ts
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

The five module files that changed in the family's 2.4.0 (OpenCode, Grok Build and Ollama in the kind list, the Not found group, `tabs().own`) are FormNET 0.13.0's copies byte for byte; `terminal.ts` stays FormLedger's WebGL version from 0.18.0, so it is still the one file that differs. The adapter offers the seven programs in the family's order and its own tabs: Assistant everywhere, and on Android, where the server refuses terminals, Ollama by address and the Termux agents with no terminal kinds. The own-tab icon is wrapped in a `.fl-own-mark` span (display: contents) instead of FormNET's inline style, because the window's style-src is `'self'`.

### web/src/ui/dock-tabs.ts · assistantTab

- refers-to: web/src/ui/dock-tabs.ts :: assistantTab, offered, schema; web/src/engine/providers.ts; web/src/ui/prefs-assistant.ts :: assistantPrefs
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

The assistant's tools are the window's own registered commands with their typed params turned into JSON schema; command ids with dots become underscores for the providers' tool-name rule and are mapped back. Editing, window, sign-in, token, invitation, account, install and preference-setting commands are left out. A command that is not marked `mutates: false` waits for Run it or Skip in the tab, because the window's own session is the owner's and the agents' approval classes do not apply to it; this keeps "posting, cancelling and deleting wait for your approval" true for the assistant too. Results go back to the model as JSON, cut at 8000 characters.

### web/src/ui/titlebar.ts · mountTitlebar

- refers-to: web/src/ui/titlebar.ts :: mountTitlebar, setDesktopTitlebar; web/index.html :: start script; web/src/styles/menu.css :: data-titlebar; web/src/ui/menus.ts :: mountMenus; web/src/ui/native-menu.ts
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

Contract C4. The existing in-window menu row becomes the titlebar on Linux and Windows: the icon is prepended and the title and window buttons appended to the row the MenuBar already fills, so the menus are built once. The start script sets `data-titlebar` from the shell's `window.__FORMLEDGER_TITLEBAR` (own or desktop) or from `window.__FORM_PLATFORM__` (menus, on Android) before the first paint; macOS gets neither, so nothing of the titlebar is ever drawn there. Menus in Window on macOS, its preference, its View item and the minimal native menu it needed are removed; if the native menu bar cannot be built, the shortcuts still work and no menu appears in the window.

### web/src/ui/save-file.ts · deliverFile

- refers-to: web/src/ui/save-file.ts :: deliverFile; web/src/android.ts :: saveOnAndroid, printOnAndroid; web/src/ui/parts/exportbtn.ts; web/src/ui/views/docform.ts; web/src/ui/snapshot-action.ts
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

Every file the window hands the person goes through `deliverFile`: on the desktop the same hidden anchor download as before; on Android the bytes go to the shell's save sheet, because a WebView cannot download a blob URL. Snapshots are written on the server as before and, on Android only, fetched back through the new `GET /api/snapshot/{file}` and saved the same way.

### web/src/ui/prefs-dialog.ts · one scrolling pane

- refers-to: web/src/ui/prefs-dialog.ts :: show, mark, fold, spy, move, paintRail; web/src/styles/prefs-dialog.css
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

Preferences showed one section at a time; the family's window is one scrolling pane of cards whose rail follows the scroll. The cards were already built once, so they are now all shown: a tab scrolls to its card, the scroll marks the tab (quiet for 700 ms after a click, or the wire would cross every tab on the way), a card folds, and the rail folds to icons (`formledger.prefsRailCollapsed`). The head moves the window with the CSS `translate` property (`formledger.prefsSpot`), so the rail, wire and port, which are its children, move with it and the wire is not redrawn. Mod+comma inside the window closes it.

### web/src/ui/select-menu.ts · mountSelectMenus

- refers-to: web/src/ui/select-menu.ts :: open, close, fill; web/src/styles/select-menu.css; web/src/ui/app.ts :: mountShell
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

A native list ignores the theme on Windows and Linux. Instead of hiding each `<select>` behind a button as FormVis does, the select stays where it is and only its opening is taken over (mousedown, Enter, Space, the arrows), so no field moves, labels and forms keep working, and lists added later need no call. One popup serves all of them; it moves into an open `<dialog>` because the top layer covers `#overlay-root`, and a moved Preferences window is the popup's containing block, so its corner is taken off the place. More than 15 choices get a search field. `data-native` opts out; Android keeps its own picker.

### web/src/ui/sidebar.ts · mountSidebar

- refers-to: web/src/ui/sidebar.ts :: size, hide, toggleSidebar; web/src/styles/shell.css :: .sidebar-seam, .sidebar-tab
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

The app's own sidebar takes FormDeck's seam and arrow rather than a second panel on Home: 180 to 420 px, hidden when dragged under 120, double-click and Enter back to the default. The default stays the token (264 px, 312 with macOS traffic lights), not the family's 232, because the head also holds the version. Width and hidden state are saved when a drag ends (`formledger.sidebar`, `formledger.sidebarHidden`) and applied before the first reveal.

### web/src/dock-tour.ts · setDockTourSeen

- refers-to: web/src/dock-tour.ts; web/src/dock-adapter.ts :: firstRun; web/src/ui/prefs.ts :: agents
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

The shared dock module marks its tour as seen only when it is finished, so closing the dock half way brought it back. `firstRun`, which the module asks last, marks it as the tour starts, in the module's own key; nothing in `web/src/dock/` changed.

### web/src/ui/themes.ts · the family's 26

- refers-to: web/src/ui/themes.ts :: THEMES, themeIsOwn; web/src/ui/theme/tokens.css; web/index.html :: start script
- kind: rationale
- logged: v0.20.0 · 2026-12-21 (EST)

Cocoa and the family's Light were missing. The id `light` already means FormLedger Light in saved choices, so the family's Light is `family-light`. FormLedger Dark and Light stay, under More looks after the 26. The gear in `icons.ts` is FormDeck's path; the Setup row uses the same table entry and changes with it.

### web/src/ui/browser-menu.ts, web/src/main.ts · hideBrowserMenu

- refers-to: web/src/ui/browser-menu.ts :: keepsBrowserMenu, hideBrowserMenu; web/src/main.ts; src-tauri/splash/index.html
- kind: rationale
- logged: v0.20.1 · 2026-12-23 (EST)

The family file, copied unchanged. The desktop window is a web page, so a right-click opened the web view's own menu (Back, Refresh, Save as, Print). The listener is on `document`, bubble phase; the splash has the same rule as one line in its script. The menu stays only where text is typed: `closest("input")` alone would also keep it on sliders, checkboxes and colour swatches, so those types are listed out. The terminal keeps it because xterm moves its text box under the pointer, so the menu there is Cut, Copy, Paste. Android is skipped: a long press selects text there and no browser menu exists.

### web/src/engine/format.ts · cancelDay

- refers-to: web/src/engine/format.ts :: today, cancelDay; web/src/engine/docform.ts :: cancelDoc, makeNext; web/src/engine/payments.ts :: cancelPayment, stockAction; web/src/engine/templates.ts :: useTemplate; web/src/ui/home.ts :: load
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The server dates what it is given no date for with the US Eastern day, which is yesterday for much of the day in Europe, Asia and Australia. The window sends its own day wherever it makes, cancels or fills in a document, and asks Home's three figures for that day. The server refuses a cancellation before the document's own day, so `cancelDay` takes the later of the two; `cancelPayment` and `stockAction` read the document first for that, which keeps their callers (the screens and the agents' commands) as they are.

### web/src/ui/views/statements.ts · figures, fillSection, fillResult

- refers-to: web/src/ui/views/statements.ts :: figures, totalRow, fillSection, fillResult; web/src/ui/views/ledger-screens.ts :: named; web/src/ui/views/dashboards.ts :: load; web/src/ui/home.ts :: amount; web/src/engine/format.ts :: perCurrency; web/src/engine/ledger-screens.ts :: balanceLine, tieLine
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The server answers `totals` per currency and drops the single totals when there are several. With one currency every screen looks as it did. With more, a section gets one total row per currency (the first row is reused, the rest come and go with the data), amounts carry their code, and the fixed-height result strip and the Home tiles write the figures in a smaller size in the space they already have. The trial balance names the currency after the account instead of gaining a column. Each figure on the report screens and on Home's tiles is written with its own currency's decimals, taken from the row or from `totals`. `balanceLine` and `tieLine` had no caller and read the single totals; they are removed.

### web/src/engine/payments.ts · paymentPage, listPayments

- refers-to: web/src/engine/payments.ts :: paymentPage, listPayments, byId; web/src/ui/views/payments.ts :: mountList, open; web/src/engine/doclists.ts :: customers, DOC_LISTS; web/src/engine/lookups.ts :: lookup, forget, findById
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Each loader read one page and ignored the cursor the route answers. The payments list pages by 200, not by 100 as the document lists do, so a company with fewer payments than that keeps a total over all of them; while rows are missing the total is labelled "Total shown". `listPayments` still answers everything, for the agents' command that reports the full count. Customer names and item codes come from `lookup`, which reads every page, in place of two private caches of one page each; an id it does not know drops the cache once. A saved payment whose party is past the first page finds it the same way.

### web/src/engine/format.ts, web/src/ui/parts/linegrid.ts, web/src/ui/views/payments.ts · amounts that cannot be read

- refers-to: web/src/engine/format.ts :: parseMoney, qtyInput, moneySample; web/src/ui/parts/linegrid.ts :: unread, flagRow, flagUnread; web/src/ui/views/docform.ts :: unreadLines, save, saveTpl; web/src/ui/views/payments.ts :: entered, allocList, run
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

A comma or space counts only between groups of three digits after a first digit that is not zero, because dropping every comma read `1,50` as 150.00. With three or four decimals `1,234` alone can also mean 1.234, so it is refused, and quantity boxes write `1234` without the comma so the window never writes what it refuses. A red box used to keep the last figure that could be read and Save and Post sent that one; `flagUnread` now stops both and says why on the line's own error tag, and it also clears a server message left on a line by an earlier try. An allocation that could not be read was left out of the posting without a word; `allocList` answers null and nothing is sent. `run` turns the buttons back on when a step stops before the server: before, they stayed gray until a reload.

### web/src/engine/docform.ts, web/src/ui/views/docform.ts, web/src/ui/parts/linegrid.ts · a draft's lines go back as they came

- refers-to: web/src/engine/docform.ts :: readDoc, draftBody, DraftLine; web/src/ui/views/docform.ts :: linesOf, storedAsShown, fill, reset, fromTemplate, saveTpl; web/src/ui/parts/linegrid.ts :: GridLine.account, GridLine.priceOpen; web/src/engine/agent.ts :: draftOf
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The server fills a field that is missing from an item line with the item's own, so leaving out a zero price, an empty tax rate or the account turned a free, untaxed line on 4900 into a taxed one at list price on 4100 at the next save, and Post always saved first. Each line now carries its account from `incomeAccount` or `expenseAccount` (dropped when its item changes) and an item line always sends price and tax. The one exception is `priceOpen`: a purchase line whose price nobody typed, so the server can still fill in the item's purchase price, which the item record does not hold. The map from description to account that a template filled is gone. Post and Confirm skip the save when the form shows exactly what the server answers for the draft at that moment; otherwise the screen is saved first, so what is posted is what is shown. A purchase draft sends an empty warehouse too, else a cleared one came back; a new document starts without the last one's warehouse. A sales form keeps its warehouse when another document opens, because there it is only the choice for Make delivery note. A template keeps the account of an item line only when it is not the item's usual one.

### web/src/engine/format.ts, web/src/ui/parts/linegrid.ts, web/src/ui/views/payments.ts, web/src/engine/masters.ts · amounts in the currency's own decimals

- refers-to: web/src/engine/format.ts :: PLACES, minorUnits, rescale; web/src/ui/parts/linegrid.ts :: setCurrency, relabel, takeList, GridLine.list; web/src/ui/views/docform.ts :: partyPicked, fill, reset, fromTemplate; web/src/ui/views/payments.ts :: places; web/src/engine/masters.ts :: placesOf, convert; web/src/engine/payments.ts :: byId, getStockDoc
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

`PLACES` holds the same exceptions as `internal/money/currency.go`; a code that is not in it has two places. The grid learned the currency only from the first save, so 500 for a yen customer went out as 50000; it now takes it from the party's record when the party is picked, or from the first priced item when that comes first. `setCurrency` keeps the figures on screen, not the minor units: 500.00 becomes 500 yen, and 10.50 turns red because yen has no cents. `GridLine.list` remembers the price and currency of the picked item for as long as nobody types over it, so a dollar item on a yen document is left empty and red, and gets its price back when a dollar customer is picked. `setLines` with a currency relabels without converting, because those lines are already in it. A template saved without a currency (every built-in one, and those saved from a new document before this version) reads as two decimals for free lines and in the item's currency for item lines. The payment form reads places from the picked party for a draft and from the payment itself once posted; the party is now loaded through the shared lookup, which has every page and the currency. The payments list adds each currency on its own.

### web/src/engine/lookups.ts · forget has callers

- refers-to: web/src/engine/lookups.ts :: forget, findById; web/src/engine/masters.ts :: create, update, LOOKUP; web/src/ui/agent-bridge.ts :: live, hello; web/src/ui/dom.ts :: syncOptions; web/src/ui/parts/picker.ts :: wanted; web/src/ui/views/payments.ts :: syncAccounts; web/src/ui/views/ledger-screens.ts :: syncAccounts; web/src/ui/views/docform.ts :: nameAccounts
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The lists behind the pickers lived as long as the page and nothing dropped them, so a new customer was "No match" until a reload. Saving a record in Setup drops its own list; a change by an agent, another window or another person drops all of them before the open view refreshes, and so does each new connection of the live stream, because changes during a gap are never sent again. `findById` reads the list once more before it says an id is unknown. The account choices of the payment form and the general ledger were filled once at mount; `syncOptions` now patches them at each opening and leaves the chosen one in place even when the account was made inactive. `wanted` in the picker makes a slow `setById` give way to a later pick or a later document.

### web/src/ui/parts/unsaved.ts, web/src/ui/views/docform.ts, web/src/ui/views/payments.ts · what was typed is set aside, not dropped

- refers-to: web/src/ui/parts/unsaved.ts :: unsavedStates, sayUnsaved; web/src/ui/views/docform.ts :: signature, dirty, slot, setAside, bringBack, waiting; web/src/ui/views/payments.ts :: setAside, carry, show; web/src/ui/parts/linegrid.ts :: state, restore, stateOf, putState; web/src/styles/overlays.css :: #toast-root
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

There is one form per family, so opening another document wiped a half-typed one. Saving it as a draft without being asked was considered and left out: it would write edits into a saved draft that the person may not want, and a line that cannot be read or a missing customer could not be saved anyway. So the form's content, figures that cannot be read included, is kept in memory under the address it belongs to (a document, a new document of a kind, a template) and comes back when that address is opened again; a stack per address, so two unsaved new invoices both survive. A message says so both times, with the way back or the way to start empty. "Unsaved" is a comparison of the whole form with its content right after it was filled, so an untouched template leaves nothing behind. An address that changes while a save or a load runs waits for the end of it; before, it was ignored and the form showed another document than the address. On the payment form a new address of the same payment used to clear it, so leaving to a list and coming back lost it. The server keeps no allocations with a draft, so `carry` puts the typed ones back after Save draft. `beforeunload` asks in a browser and at Reload; closing the desktop window does not raise it. On the four forms the messages sit above the row of buttons, which they covered.

### web/src/ui/parts/ask-twice.ts · askTwice

- refers-to: web/src/ui/parts/ask-twice.ts :: askTwice; web/src/ui/views/docform.ts :: calmCancel; web/src/ui/views/payments.ts :: calmCancel (payment, receipt and delivery note); web/src/styles/account.css :: .btn.is-armed; web/src/styles/views/payments.css :: .pay__cancel
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Cancelling writes a reversal that cannot be undone, and one click did it. The button asks on itself, as Delete on a template does. It takes the focus when it asks, because WebKit does not focus a clicked button and the blur that puts it back would never come; the second click of a double click does not count; and every refresh of the buttons puts it back, so it can never stay armed for another document. Its width is held while it asks.

### web/src/ui/books-setup.ts, web/src/engine/fiscal.ts · booksSetup, setUpBooks

- refers-to: web/src/ui/books-setup.ts :: booksSetup; web/src/engine/fiscal.ts :: missingBooks, setUpBooks, nextYear, yearName; web/src/ui/home.ts :: mountHome; web/src/ui/views/fiscal.ts :: mountFiscal; web/src/engine/agent.ts :: books.setup, fiscal.list, fiscal.add, period.lock, period.unlock
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

New books have no accounts and no fiscal year, so the first Post was refused, and only the command line could add either. The server still seeds nothing: the days of the year and the currency are the person's to choose, and neither can be changed afterwards, so Home asks. The panel takes the place of the figures, which are all zero then, and shows only to people who may post to the ledger. It adds only what is missing. The year goes first because its dates are what a person can get wrong; a refused year leaves no chart in a currency that is about to be corrected. A `formledger:live` event afterwards lets every open screen read again. On the periods screen Lock and Unlock name the one period the server would accept, the first open one and the last locked one. For agents both wait for the owner's approval.

### web/src/engine/masters.ts · Field.late, itemStock, saveRow, baseCurrency

- refers-to: web/src/engine/masters.ts :: MASTERS (items), itemStock, setItemStock, saveRow, baseCurrency; web/src/ui/views/masters.ts :: loadStock, syncBase, fill; web/src/engine/agent.ts :: item.stock; internal/stock
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The item form had no stocked switch and no purchase price, so goods receipts and delivery notes made from the window moved nothing. The two live on a route of their own (`/api/items/{id}/stock`) and are not in the list's rows: `late` fields are read when a row is opened and stay disabled until they arrive, so a save can never write a value that was only a blank. The PUT makes a new row stocked unless told otherwise, so `stocked` always goes with it. When the item is saved and its stock settings are refused, the form says exactly that and keeps the new item open. A new record is offered the currency most accounts have, because one in another currency than its account is refused and US dollars was the only suggestion.

### web/src/ui/views/payments.ts · saveDraft

- refers-to: web/src/ui/views/payments.ts :: mountForm, saveDraft, run
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

Post saves a draft first and posts it second. When the second step was refused the form did not know its draft, so every further press made another one. The saved payment now becomes the form's own before anything else can fail. The address takes its id with `replaceState`, which fires no `hashchange`: the view would read the draft again and clear the typed allocations and the refusal. With the id in the address, New payment is a different address and opens an empty form. Both steps are skipped when another payment or screen was opened while the save ran.

### web/src/ui/prefs-company.ts, web/src/engine/company.ts · companyPrefs

- refers-to: web/src/ui/prefs-company.ts; web/src/engine/company.ts; web/src/engine/agent.ts :: company.get, company.set; web/src/ui/prefs-dialog.ts :: open, PREFS_OPEN_EVENT; web/src/ui/views/docform.ts :: printBtn
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

The Preferences dialog is built once, before anybody is signed in, so the section reads its figures each time the dialog opens and when something changes elsewhere while it is open. Each control saves on `change` through the registered command, one after another; none is disabled while a save runs, because that would take the focus away. The status lines keep their height, three lines under the accounts, where a refusal explains itself. The page header `X-FormLedger-Company: missing` lets the window say after printing that the page names no company.

### web/src/ui/views/docform.ts, web/src/ui/views/payments.ts · typed, nameAccounts, signature

- refers-to: web/src/ui/views/docform.ts :: typed, signature, fill, nameAccounts, saveTpl; web/src/ui/views/payments.ts :: signature, saveDraft; web/src/engine/company.ts :: loadCompany
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

`fill` waits for the party and warehouse lists, and what was typed meanwhile counted as the stored draft, so Post sent the stored one. The content is now read before the wait. The hint under a line without an item, and the choice whether a template keeps an account, ask for the usual account of the Company settings, since it can be changed there. After a refused Post the draft is on the server, so only typed allocations still count as unsaved; the address takes the id from `?new=1` too, which is how Home and the payments list open the form.

### web/src/ui/books-setup.ts · booksWereReady

- refers-to: web/src/ui/books-setup.ts :: booksWereReady, keepReady, check; web/src/ui/home.ts :: mountHome; web/src/styles/home.css :: .home[data-asking]
- kind: rationale
- logged: v0.20.2 · 2026-12-25 (EST)

On the first start of new books the figures showed until the server had answered, then the set-up panel took their place. They now stay invisible, in their own space, until the answer is there. `formledger.booksReady` in the window's storage remembers that the books were complete once, so every later start shows Home at once. A role that may not post, or an answer that fails, shows the figures.
