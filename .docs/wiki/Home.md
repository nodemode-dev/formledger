# FormLedger Wiki

FormLedger is the books of a small company on your own computer: sales, purchases, payments and stock in one ledger. Every quote, order, invoice, payment, goods receipt and delivery note is a numbered document that posts to a shared general ledger and stock ledger, and the trial balance and the stock check say whether the books agree. One Go server is the only writer to an SQLite database (encrypted at rest when given a key), a vanilla TypeScript window shows the books, a command line and an HTTP API drive the same books, agents work through an MCP server, and a Tauri 2 shell and an Android shell package it all. It is part of the FormAI family of apps and free under Apache-2.0.

**Current version:** v0.20.0 (`src-tauri/tauri.conf.json`, `internal/app/version.go`) · **Stack:** Go 1.26 server with SQLite, TypeScript and Vite window, Tauri 2 desktop shell, Kotlin Android shell · **Platforms:** web (from source), macOS, Windows, Linux, Android (in testing) · built by NodeAgentc, Inc.

## Status at a glance

| Area | State |
| --- | --- |
| Ledger core (accounts, journals, fiscal years, period locks, reports) | Stable, in daily use |
| Selling, buying, stock and payments | Stable, with screens, the command line and the routes |
| Roles, invitations and the audit trail | Stable |
| Encryption at rest | Stable when a key is given; without one the ledger is stored plain and the server says so |
| Desktop apps (macOS, Windows, Linux) | Built and released by formcompiler |
| Agent dock and MCP (`formledger cli mcp`) | Working; the Windows terminals since v0.18.0 |
| Assistant with an AI provider (v0.19.0) | **In testing**: off until the owner turns it on; live provider calls not run in the build environment |
| Android app (v0.19.0, first APK in v0.19.1) | **In testing**: built by formcompiler's experimental android extra; not run on a device from this repository |
| Own titlebar on Windows and Linux (v0.19.0) | **In testing** |
| Automated tests | None by the owner's decision; CI builds, vets and runs a smoke check |

## Where to go

- Using the app: [[User-Manual]], then [[Manual-Window-Menus-and-Shortcuts]] · [[Manual-Selling]] · [[Manual-Buying-and-Stock]] · [[Manual-Ledger-and-Reports]] · [[Manual-Setup-People-and-Security]] · [[Manual-Exports-and-Printing]] · [[Manual-Agents-and-Assistant]] · [[Manual-Android]]
- New machine or new contributor: [[Getting-Started]]
- How the parts fit: [[Architecture]]
- Subsystems: [[Server-and-Modules]] · [[Ledger-and-Posting]] · [[Documents-and-Flows]] · [[Web-Client]] · [[Security-and-Encryption]] · [[Agents-and-MCP]] · [[Desktop-Shell]] · [[Android]]
- Conventions and CI: [[Development-Workflow]]
- Cutting a release: [[Releasing]]
- Something broke: [[Troubleshooting]]

The specification is `docs/BEHAVIOURS.md`; the area notes are in `docs/`.

## Editing this wiki

The source of truth is `.docs/wiki/` in this repository. Edit pages on a `docs/*` branch and merge them through a pull request like code. The `wiki` workflow (`.github/workflows/wiki.yml`) publishes `.docs/wiki/` to the GitHub wiki on every push to `main` that touches it, and can be run by hand. Direct edits in the GitHub wiki UI are overwritten by the next publish. The GitHub wiki must have one page created by hand once before the first publish, because the workflow clones the wiki repository and it does not exist until then.

Changing a subsystem's contract means updating its page in the same pull request.

Formatting rule for every page: no emoji, and no em dash (use the interpunct `·`, a comma, a colon or parentheses). Versions are written `v1.2.3`; times are US Eastern.
