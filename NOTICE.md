# Notice

FormLedger. Copyright 2026 NodeAgentc, Inc. Licensed under the Apache License 2.0 (`LICENSE`).

## Ported code

A file brought over from another Form repository gets a row here with its source, that source's license and version, and what came over. The source belongs to the same owner.

| Source | License | What came over |
| --- | --- | --- |
| form.md v0.61.1 (`nodemode-dev/form.md`) | Apache-2.0 | `cmd/formledger/main.go`, `embed.go` and `internal/` (`app`, `config`, `httpx`, `i18n`, `ids`, `netguard`, `nowindow`, `secrets`, `settings`, `store` with its migration runner and the instance and settings tables, `server`, `static`, `startup`), reduced to a skeleton and renamed, with the encryption hooks cut for now. Since 0.3.0 also `internal/auth` (password hashing nearly verbatim; the desktop entry, sessions, tokens and invitations cut down to one company and one role per person), `internal/policy` (the roles and actions are FormLedger's own), `internal/audit` and `internal/auditapi` (the workspace, page and agent parts, the purge and the export removed), `internal/crypt` and `internal/cryptvfs` (nearly verbatim, not switched on yet), and the users, sessions, tokens and invitations tables cut from form.md's accounts migration. `web/`: the engine store and commands, `ui/dom`, `ui/icons`, `ui/toast`, the theme tokens and shell styles, the Vite and TypeScript configuration, `oc_install` and `boot_frontend`. `src-tauri/`: the whole shell, renamed, with the menus reduced. The root launcher, installer, `build_app` and `Makefile`. `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md`, `SECURITY.md`, `BRANCHING.md`, `.github/` and `.claude/settings.json`, rewritten for this repository. Since 0.10.0 also, from form.md at its `main` of 2026-11-27: the system-theme start in `web/index.html`; the sidebar head, user chip and menu, the top bar's back, forward and crumb, the sign-in card and the Home head (`web/src/styles/shell.css`, `auth.css`, `home.css`, `panels.css`, `pages.css`, `controls.css`, `web/src/ui/auth.ts`, `web/src/ui/icons.ts`, the tokens); the field, select and checkbox styles (`forms.css`, `settings.css`); the page head (`home.css`); the PDF page setup and page counter (`internal/transfer/pdf.go`); and the splash page's layout, which FormLedger shows with its own icon. Since 0.11.0 also, from the same `main`: the native menubar and its wiring (`src-tauri/src/menu.rs`, `main.rs`); the command palette (`web/src/ui/command-palette.ts`, the `.cpal`, scrim and dialog rules); the buttons (`forms.css`); the bar chart and the chart and dashboard card rules (`web/src/ui/bar-chart.ts`, `charts.css`); and encryption at rest, now switched on when a key is given (`internal/crypt/key.go`, `internal/cryptvfs/vfs.go`, `internal/store/store.go`, `internal/ops/encrypt.go`, the key options in `internal/config/config.go` and the `keygen` and `encrypt` commands) |
| FormVis 2.9.0 (`nodemode-dev/formvis`), the shared dock module 2.2.1 | Apache-2.0 | Since 0.15.0: `web/src/dock/` (written out by hand, byte for byte the module's TypeScript and `dock.css`), with FormLedger's own `web/src/dock-adapter.ts`, `web/src/styles/dock-tokens.css` and `web/src/styles/terminal.css`; `internal/dock/` is a Go rewrite of the terminal, agent program and status routes of FormVis's `backend/app/routers/terminal.py`, `services/terminal.py` and `services/agent_programs.py` |
| FormVis 2.10.1 (`nodemode-dev/formvis`) | Apache-2.0 | Since 0.17.0: `src-tauri/src/system_wayland.rs`, with the opt-out variable and message renamed for FormLedger |
| The Form apps' shared desktop shell files, suite release of December 2026 | Apache-2.0 | Since 0.17.0: `src-tauri/src/desktop_entry.rs`, `src-tauri/src/ui_scale.rs` and `web/src/ui/ui-scale.ts`, unchanged |
| FormNET 0.13.0 (`nodemode-dev/formNET`) | Apache-2.0 | Since 0.19.0: `internal/formsecrets/formsecrets.go`, the family's key store in Go, unchanged but for its import path, and `internal/userfile/` (`Write` and `Create`; the Windows access-list check left out); `internal/providers/providers.go` and `chat.go`, the setting read from FormLedger's settings table; `web/src/android.ts`, `web/src/ui/dock-tabs.ts` and the Android shell in `android/` with `setup/build_android`, renamed and cut to what FormLedger needs; the shared dock module 2.4.0's `agents.ts`, `dock.ts`, `dock.css`, `icons.ts` and `strings.ts`, unchanged |
| form.md 0.68.0 (`nodemode-dev/form.md`) | Apache-2.0 | Since 0.19.0: `src-tauri/src/titlebar.rs`, renamed |
| The Form apps' shared Android files, suite sprint of December 2026 | Apache-2.0 | Since 0.19.0: `android/app/src/main/java/ai/nodemode/formledger/SecretKey.kt`, `Termux.kt` and `EngineProvider.kt`, unchanged but for the package line |

## Third-party software

Each component gets a row here with its license and its use before it is added.

| Component | License | Use |
| --- | --- | --- |
| modernc.org/sqlite v1.60.1 and modernc.org/libc v1.77.1 | BSD-3-Clause | server |
| golang.org/x/crypto v0.58.0 | BSD-3-Clause | server |
| github.com/go-pdf/fpdf v0.9.0, the version form.md ships | MIT, read from the module's LICENSE: Copyright (c) 2021 The Go-PDF authors, (c) 2020 David Barnes, (c) 2017 Kurt Jung and contributors | server, the built-in PDF printouts |
| golang.org/x/sys v0.49.0 | BSD-3-Clause, read from the module's LICENSE: Copyright 2009 The Go Authors | server, the Windows pseudo console (ConPTY) behind the agent dock's terminals |
| The indirect Go modules in `go.sum` (go-humanize, google/uuid, go-isatty, go-strftime, bigfft, x/net, x/text, mathutil, memory) | the same modules form.md uses; their licenses have not been read for this repository yet | server |
| Inter, the variable latin and latin-ext files from @fontsource-variable/inter 5.3.0, by way of form.md | SIL Open Font License 1.1, text in `web/src/fonts/Inter-OFL.txt` | interface font |
| typescript 7.0.2 | Apache-2.0 | building the web client; not shipped |
| vite 8.4.0 and what it pulls in (rolldown, postcss and others: MIT; lightningcss: MPL-2.0; picocolors: ISC; source-map-js: BSD-3-Clause), and @types/node | MIT | building the web client; not shipped |
| Tauri 2 with the shell, dialog, opener and single-instance plugins | MIT OR Apache-2.0, per form.md's notices | desktop shell, which has not been compiled yet |
| windows-sys, objc2, objc2-app-kit | the same crates form.md's shell uses; their licenses have not been read for this repository yet | desktop shell |
| @tauri-apps/api 2.12.5 | Apache-2.0 OR MIT, read from the package's `license` field | web client, loaded only inside the desktop app: the macOS menu bar, the zoom steps and the window buttons of the menus |
| @tauri-apps/cli 2.12.5 and its per-platform binary packages | Apache-2.0 OR MIT, read from the package's `license` field | building the desktop app (`build_app` runs it); not shipped |
| @xterm/xterm 6.0.0 and @xterm/addon-fit 0.11.0, the versions FormVis 2.9.0 ships | MIT, read from the packages' LICENSE: Copyright (c) 2017-2019 The xterm.js authors, (c) 2014-2016 SourceLair Private Company, (c) 2012-2013 Christopher Jeffrey | web client, the agent dock's terminal emulator, loaded when the first terminal tab opens |
| @xterm/addon-webgl 0.19.0, the version FormSubstrate ships | MIT, read from the package's LICENSE: Copyright (c) 2018 The xterm.js authors | web client, draws the dock's terminals with WebGL so their colours need no inline styles |
| github.com/creack/pty v1.1.24 | MIT, read from the module's LICENSE: Copyright (c) 2011 Keith Rarick | server, the pseudo-terminals behind the agent dock on macOS and Linux (Windows uses ConPTY through golang.org/x/sys) |
| github.com/zalando/go-keyring v0.2.9 | MIT, read from the module's LICENSE: Copyright (c) 2016 Zalando SE; its internal/shellescape: Copyright (c) 2016 Alessio Treglia | server, the key store's system keychain (`internal/formsecrets`): the macOS Keychain, the Windows Credential Manager, a Linux Secret Service |
| github.com/godbus/dbus/v5 v5.2.2 | BSD-2-Clause, read from the module's LICENSE: Copyright (c) 2013, Georg Reinke, Google | server, D-Bus for the Linux Secret Service (linked on Linux and Android; Android never calls it) |
| AndroidX appcompat 1.7.1, activity-ktx 1.10.1, webkit 1.14.0, and the Kotlin standard library 2.2.21 | Apache-2.0 | the Android app's shell; Android builds only |
| github.com/danieljoos/wincred v1.2.3 | MIT, read from the module's LICENSE: Copyright (c) 2014 Daniel Joos | server, the Windows Credential Manager, Windows only |

The web client's runtime dependencies are the ones listed above as "web client".
