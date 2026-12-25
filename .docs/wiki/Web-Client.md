# Web client

The window is a vanilla TypeScript client with no UI framework, built by Vite into `web/dist` and embedded into the server binary by `embed.go`. It keeps no numbers of its own: every screen reads and writes through the server's routes, and the server's amounts and refusals are what it shows. One command registry is behind the menus, the palette, the keyboard and agents.

## Layout

| Path | What lives there |
| --- | --- |
| `web/src/main.ts` | Entry: create the engine, mount the UI, start |
| `web/src/engine/index.ts`, `web/src/engine/state.ts`, `web/src/engine/session.ts` | The client engine: state, session, health |
| `web/src/engine/commands.ts` | The command registry: every action with typed parameters (type, required, enum, min, max) |
| `web/src/engine/docform.ts`, `web/src/engine/doclists.ts`, `web/src/engine/payments.ts`, `web/src/engine/masters.ts`, `web/src/engine/templates.ts`, `web/src/engine/statements.ts`, `web/src/engine/dashboards.ts`, `web/src/engine/ledger-screens.ts` | Screen logic per area, talking to the routes |
| `web/src/engine/agent.ts`, `web/src/engine/providers.ts` | The agent bridge and the Assistant's provider calls |
| `web/src/ui/app.ts` | Mounts the shell, the sidebar and the views |
| `web/src/ui/views/` | The screens: document form, lists, payments, ledger screens, statements, setup lists, templates, dashboards |
| `web/src/ui/menus.ts`, `web/src/ui/menu.ts`, `web/src/ui/native-menu.ts`, `web/src/ui/titlebar.ts` | The menu bar, the macOS native menu, the own titlebar on Windows and Linux |
| `web/src/ui/prefs-dialog.ts`, `web/src/ui/prefs.ts`, `web/src/ui/prefs-company.ts`, `web/src/ui/prefs-assistant.ts` | Preferences: Appearance, Titlebar, Company, Agents, Assistant, Security, About |
| `web/src/ui/command-palette.ts` | Search... and Find a Command... |
| `web/src/ui/save-file.ts`, `web/src/android.ts` | Delivering a file: a download, or Android's save sheet |
| `web/src/dock/`, `web/src/dock-adapter.ts`, `web/src/ui/dock-tabs.ts` | The family's shared agent dock and FormLedger's tabs (Assistant, Ollama, Termux agents) |
| `web/src/ui/themes.ts`, `web/src/ui/theme/`, `web/src/styles/` | 26 themes, the accent, the styles |
| `web/vite.config.ts` | Ports 5340 and 5341, `host` false, the `/api` proxy to 8340, icon inlining |
| `web/HASHOUT_LOG.md` | Decisions for the client |

## How it works

1. `npm run dev` (or `./formledger`) serves the window on 127.0.0.1:5340 and proxies `/api` to the server on 8340.
2. A screen is addressed by the hash, for example `#/quotes?status=posted`, so reload and bookmarks return to it.
3. A user action runs a registered command. The same command runs from the menu, the palette, a key, a button or an agent (`app_run` over MCP), so all of them behave the same and respect the same approval.
4. The live stream (`/api/live`) refreshes the open page in place after any write, from any client; a form with unsaved edits keeps them and says the document changed.

## The contract

1. Every new user action is a registered command with typed parameters in `web/src/engine/commands.ts`; money-moving, destructive and people actions carry the approval class that makes agents wait for the owner.
2. The client never computes a stored amount; it shows what the server answers.
3. No layout shift: space for values that arrive later is reserved, lists keep their height, buttons stay in place and gray out instead of disappearing.
4. No icon library: icons are inline SVG from `web/src/ui/icons.ts`, inlined into `index.html` at build.
5. No comments in code; decisions go in `web/HASHOUT_LOG.md`.

## Gotchas

- `npm run build` runs the type check first (`npm run check`), so a type error stops the build and CI.
- The Vite dev server is loopback only (`host` false); never expose it.
- `docs/window/README.md` still says there is no printing in the window; Print exists since the PDF work. The wiki follows the code.

## Related

[[Architecture]] · [[Agents-and-MCP]] · [[Manual-Window-Menus-and-Shortcuts]]
