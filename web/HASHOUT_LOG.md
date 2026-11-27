# HASHOUT_LOG · frontend · formledger

Living log of all comment content, explainers, rationale, TODOs, & removed (hashed-out) code for the web client. Source files stay comment-free per dev-rules `sub-skills/hashout-log/SUB-SKILL.md`; everything they would have said lives here, indexed. This file is also the compressed contextual map of the web side: read it first, then edit code surgically.

Current build version: v0.2.0
Last updated: 2026-11-26 (US Eastern) · web client shell ported from the form.md donor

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
│   └── favicon.svg                     ledger mark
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
- [public/favicon.svg](#public-favicon)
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

## public/favicon.svg {#public-favicon}

### public/favicon.svg
- refers-to: public/favicon.svg
- kind: explainer
- logged: v0.1.0 · 2026-11-26

New ledger mark in the default dark tokens. The donor's favicon (an embedded PNG of its own brand) and web manifest were not brought over.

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

---

## src/fonts/ {#src-fonts}

### src/fonts/
- refers-to: src/fonts/*
- kind: explainer
- logged: v0.1.0 · 2026-11-26

Inter variable woff2 files and the OFL text, copied verbatim from the donor (which took them from @fontsource-variable/inter 5.3.0). Vendored files, not an npm package.
