<p align="center">
  <img src="assets/brand/formledger_icon_dark.png" width="128" height="128" alt="FormLedger icon">
</p>

<h1 align="center">FormLedger</h1>

<p align="center">
  <b>Books for a small company; sales, purchases, payments and stock in one ledger.</b><br>
  Every sale, purchase, payment and stock movement is a numbered document<br>
  that posts to shared ledgers for money and stock. Local-first, on your own machine,<br>
  and scriptable from the command line.
</p>

<p align="center">
  <img alt="version v0.20.2" src="https://img.shields.io/badge/version-v0.20.2-eef0f4?style=flat-square">
  <img alt="Go 1.26+" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="TypeScript and Vite" src="https://img.shields.io/badge/TypeScript-Vite-3178c6?style=flat-square">
  <img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-3a3a3a?style=flat-square">
  <img alt="Status: Live - v0.20.2" src="https://img.shields.io/badge/status-Live%20--%20v0.20.2-2ea043?style=flat-square">
</p>

<p align="center">
  <a href="#download"><b>Download FormLedger</b></a> ·
  <a href="#run-it-from-source">Run it from source</a>
</p>

<br>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="assets/screens/invoice-light.webp">
    <img src="assets/screens/invoice.webp" alt="FormLedger with a posted sales invoice for a customer open: four lines with quantities, unit prices and sales tax, a subtotal of 6,672.00, tax of 533.76 and a total of 7,205.76 USD, the date and due date shown whole, one row of buttons along the foot, the menu bar along the top and the sidebar of selling, buying, ledger and setup screens at the left" width="100%">
  </picture>
  <br>
  <sub>A posted sales invoice: the lines, the tax and the total the server worked out, with the menu bar in the window. The page follows your GitHub theme; the app has 26 themes of its own, dark and light.</sub>
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#everything-in-the-box">In the box</a> ·
  <a href="#built-for-agents">Agents</a> ·
  <a href="#network">Network</a> ·
  <a href="#under-the-hood">Under the hood</a> ·
  <a href="#download">Download</a> ·
  <a href="#run-it-from-source">Run from source</a>
</p>

<br>

<table>
  <tr>
    <td width="25%" valign="top"><h3>One ledger</h3>Documents post to a general ledger and a stock ledger, and a trial balance and the stock check say whether the books agree.</td>
    <td width="25%" valign="top"><h3>Whole chains</h3>Quote, order, invoice and payment on the selling side; order, receipt, bill and payment on the buying side.</td>
    <td width="25%" valign="top"><h3>Roles and audit</h3>Six roles, invitations by the owner, and an audit trail the database will not let anyone edit.</td>
    <td width="25%" valign="top"><h3>Scriptable</h3>A command line and an HTTP API drive the same books as the window.</td>
  </tr>
</table>

<br>

## Features

<table>
  <tr>
    <td width="50%" valign="top">
      <picture>
        <source media="(prefers-color-scheme: light)" srcset="assets/screens/report-light.webp">
        <img src="assets/screens/report.webp" alt="The Trial balance report as of a day, with a Balanced badge, nine accounts listed with their debit or credit and equal debit and credit totals of 185,405.84" width="100%">
      </picture>
      <br><sub>A trial balance of a sample company: nine accounts, and debits equal credits.</sub>
      <h3>The ledger core</h3>A chart of accounts, fiscal years and period locks, and journal entries that post and cancel by reversal. A trial balance, general ledger, profit and loss and balance sheet read from it. See <a href="docs/ledger/"><code>docs/ledger/</code></a>.
    </td>
    <td width="50%" valign="top">
      <h3>Selling</h3>Customers, items and tax rates, then a quote, an order, an invoice that posts to the ledger, payments with part payment, and receivables aging. Document templates, built-in and your own, start a quote, order or invoice from the Templates screen. See <a href="docs/selling/README.md"><code>docs/selling/</code></a>.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>Buying and stock</h3>Suppliers, purchase orders, goods receipts into a warehouse, purchase invoices, payments made and payables aging. A stock ledger valued at moving average cost, and delivery notes that take stock out and post its cost. See <a href="docs/buying/documents.md"><code>docs/buying/</code></a> and <a href="docs/stock/README.md"><code>docs/stock/</code></a>.
    </td>
    <td width="50%" valign="top">
      <h3>People and audit</h3>Every user has one role, the owner invites the others, and an audit trail records who did what. See <a href="docs/ROLES.md"><code>docs/ROLES.md</code></a>.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <picture>
        <source media="(prefers-color-scheme: light)" srcset="assets/screens/home-light.webp">
        <img src="assets/screens/home.webp" alt="The Home start screen with six cards for the first things to do, three figures for what customers owe, what is owed to suppliers and cash and bank, and the last sales and purchase invoices" width="100%">
      </picture>
      <br><sub>Home, from 0.15.0: where to start, then the figures and the last invoices.</sub>
      <h3>A start screen</h3>Home opens with cards for a new sales invoice, quote or purchase invoice, a payment, the general ledger and a template, above what customers owe you, what you owe and your cash.
    </td>
    <td width="50%" valign="top">
      <picture>
        <source media="(prefers-color-scheme: light)" srcset="assets/screens/preferences-light.webp">
        <img src="assets/screens/preferences.webp" alt="The Preferences dialog floating over the window, its section rail at the left with Appearance, Agents and Security, a wire from the Appearance tab to the panel, and the theme choices Dark, Light and Match the system with six accent colours" width="100%">
      </picture>
      <br><sub>Preferences, from 0.15.1 a floating dialog: theme, accent, the agent dock and the app lock.</sub>
      <h3>Preferences</h3>26 themes, FORM-DARK first, or the system's light or dark, six accents that leave debit, credit and chart colours alone, the interface size from 50 to 200%, the company name on printed pages, the agent dock and the app lock.
    </td>
  </tr>
</table>

## Everything in the box

<table>
  <tr>
    <td width="33%" valign="top"><h4>Window</h4>A list for every document type · one form with a line grid for sales and purchase documents · payments with allocation · setup lists · a dashboard of revenue, expenses, profit, cash and top customers by month · a command palette that reaches every screen · light, dark or system theme · from 0.15.0, a menu bar (in the window on Windows and Linux, the system menu on macOS), a Home start screen and Preferences (theme, accent, the agent dock and the app lock), from 0.15.1 a floating dialog opened by the gear at the top right. See <a href="docs/window/README.md"><code>docs/window/</code></a></td>
    <td width="33%" valign="top"><h4>Reports</h4>Trial balance · general ledger · profit and loss · balance sheet · receivables and payables aging · stock balance and value</td>
    <td width="33%" valign="top"><h4>Taking figures out</h4>CSV of every list and report · PDF of quotes, orders, invoices, purchase documents and customer statements · a read-only SQLite snapshot of the books. See <a href="docs/EXPORT.md"><code>docs/EXPORT.md</code></a>, <a href="docs/PRINT.md"><code>docs/PRINT.md</code></a> and <a href="docs/SNAPSHOT.md"><code>docs/SNAPSHOT.md</code></a></td>
  </tr>
</table>

## Built for agents

The command line is a client of the running server; it never opens the database. It prints JSON, or a table with `--table`, and needs an app token in `FORMLEDGER_TOKEN`.

```sh
./formledger cli --help     # every command: accounts, journal, sales, invoice, payment, stock, report, export, print ...
./formledger cli token      # how to make an app token
./formledger cli whoami     # the user and role behind the token
```

[`docs/ledger/cli.md`](docs/ledger/cli.md) walks from an empty company to a trial balance. What the app commits to do is listed in [`docs/BEHAVIOURS.md`](docs/BEHAVIOURS.md), and [`AGENTS.md`](AGENTS.md) is the guide for coding agents working on the repo.

From 0.15.0 the window also has an agent dock, opened from View, Agent Dock, the robot button at the top right or with Cmd or Ctrl plus J: a terminal panel beside the books with a shell tab and tabs for Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama when they are installed on your computer; the ones that are not are listed under Not found. A program that is missing has an Install button under More agents, which runs its maker's installer in a tab with the command shown and opens the program when it is done. Only the owner of the books can open it, and only from this computer. From 0.18.0 its terminals open on Windows too, through the Windows pseudo console (Windows 10 version 1809 or newer).

From 0.15.2 agents can do what you can do at the window. `./formledger run mcp` is an MCP server for Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity and others (`claude mcp add formledger -e FORMLEDGER_TOKEN=fl_... -- /path/to/formledger run mcp`; `./formledger run mcp --check` says in one line whether it is there, and `cli mcp` still works): it reads and writes the books over every engine route and the command line, and runs any of the window's commands, from opening a page to posting an invoice or changing a preference. Posting, cancelling, allocating, deleting, period locks and invitations wait for your yes in the window, also when an agent runs the command line or calls the server itself, sign-in and tokens stay with you, and whatever an agent changes shows in the open window at once. In the agent dock it needs no setup: each agent tab gets its own token, listed under Account, App tokens and withdrawn when the tab closes, and Claude Code, Grok Build and OpenCode start with the server already connected.

From 0.19.0 the dock also has an Assistant tab. Choose a provider under Preferences, Assistant: OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio or any OpenAI-compatible service of your own, with its key and model. The assistant is off until the owner turns it on; it works through the window's own commands and asks before any that changes the books. Keys are kept in the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service), or, where there is none, in an encrypted file readable only by you whose key lives in your config folder, never beside it; they are sent only to the provider they belong to.

On Linux and Windows the window draws its own titlebar with the menus, the title and the window buttons; on Linux, Preferences, Titlebar can hand the titlebar back to your desktop. macOS keeps its menus in the menu bar at the top of the screen. [`docs/ledger/agents.md`](docs/ledger/agents.md) lists the tools.

## Network

FormLedger keeps the books on your own computer.

- **The server** listens on `127.0.0.1:8340` and answers this computer only. `FORMLEDGER_ADDR` changes the address; an address other machines can reach is your choice to make. `FORMLEDGER_TLS_CERT` with `FORMLEDGER_TLS_KEY`, or `FORMLEDGER_ACME_DOMAINS`, serve it over HTTPS.
- **The desktop app** starts its own copy of the server on a loopback address, which stays on this computer.
- **Nothing calls out.** The window loads no font, script or image from another host, and the server makes no outbound request of its own, apart from the certificate authority when you set `FORMLEDGER_ACME_DOMAINS`.
- **The command line** talks only to the server at `FORMLEDGER_URL`, with an app token.
- **The agent dock** (from 0.15.0) runs a shell and agent programs on this computer. What those programs send over the network is up to them and to you.

Security reports go through [`SECURITY.md`](SECURITY.md).

## Under the hood

- **Go server:** one process is the only writer to the database; amounts are whole numbers of a currency's minor unit, never floats.
- **Encryption at rest:** the database is encrypted when you give the server a key (`formledger keygen`, then `FORMLEDGER_KEY_FILE`); `formledger encrypt` converts an existing ledger. Without a key the ledger is stored plain, and the server says so when it starts. See [`docs/ENCRYPTION.md`](docs/ENCRYPTION.md).
- **Web client:** vanilla TypeScript and Vite, with no UI framework, embedded into the server binary by `./build_app --server-only`.
- **Desktop shell:** a Tauri 2 shell in `src-tauri/` around the server binary. From 0.15.0 the menu bar (File, Edit, View, Go, Window, Help) is drawn in the window on Windows and Linux, and macOS gets the system menu from the same list.
- **Checks:** `./formledger check` runs gofmt, go vet and the web client's type check.

<!-- formbench:start -->
## FormBench

<p>
  <a href="https://formai.tools/benchmarks/formledger/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://formai.tools/benchmarks/formledger/score-dark.svg">
      <img src="https://formai.tools/benchmarks/formledger/score.svg" alt="FormLedger's current FormBench scores: Parity and Beyond" width="720">
    </picture>
  </a>
</p>

How FormLedger compares with what it replaces and with its open rivals, check by check: [formai.tools/benchmarks/formledger](https://formai.tools/benchmarks/formledger/). The picture always shows the newest scores.
<!-- formbench:end -->

## Download

Pick the file for your computer from the [Releases page](https://github.com/nodemode-dev/formledger/releases) of this repository. Each file is named `formledger-<version>-<platform>` with the kind of file at the end.

| Your computer | File to download | What it is |
|---|---|---|
| Mac with Apple silicon (M1 or newer) | `formledger-<version>-macos-arm64.dmg` | Disk image. Open it and drag FormLedger to Applications. |
| Mac with an Intel processor | `formledger-<version>-macos-x64.dmg` | The same for Intel Macs. |
| Windows PC (64-bit Intel or AMD) | `formledger-<version>-windows-x64-setup.exe` | Installer. The one most people on Windows want. |
| Windows PC (64-bit Intel or AMD) | `formledger-<version>-windows-x64.msi` | The same app as an MSI installer, for IT teams that install on many PCs. |
| Linux PC (64-bit Intel or AMD) | `formledger-<version>-linux-x64.AppImage` | One file that runs on most Linux systems with no install. |
| Linux PC (64-bit Intel or AMD) | `formledger-<version>-linux-x64.deb` | Package for Debian, Ubuntu, Linux Mint and Pop!_OS. |
| Linux PC (64-bit Intel or AMD) | `formledger-<version>-linux-x64.rpm` | Package for Fedora, Red Hat, Rocky Linux and openSUSE. |

Needs macOS 12 or newer on a Mac, and a Linux system with glibc 2.35 or newer (Ubuntu 22.04 has it). `SHA256SUMS.txt` on the same page lists a checksum for every file, to confirm that a download arrived whole.

All FormLedger builds are compiled and released from [FormCompiler](https://github.com/nodemode-dev/formcompiler); this repo holds the source.

## Android

From 0.19.0 FormLedger also builds for Android 14 and newer on 64-bit ARM devices, as `formledger-<version>-android-arm64.apk`. It is the same server and the same window as the desktop app: the Go server runs inside the app on the device and an Android WebView shows the books, with the desktop layout on a wide window with a mouse, a touch-sized one on tablets and one column on phones. The full menu row is always there and scrolls sideways when narrow.

- The books stay on the device, encrypted at rest. Their key and your provider keys are sealed with a key held by the Android Keystore; if Android can no longer open it, FormLedger says so and does not start rather than make a new one.
- CSV exports, document PDFs and snapshots are saved through Android's save sheet, and Print uses Android's print service.
- Terminals do not run on Android. The agent dock offers the Assistant, Ollama on a computer on your network (or in Termux) by its address, and Claude Code, Codex, OpenCode and Grok Build inside Termux when Termux reports them; without Termux or its permission, the dock shows the two setup steps.

Build it yourself with `setup/build_android` (see [`android/README.md`](android/README.md)).

## Run it from source

**Requires:** Go 1.26 and Node 22, the versions the checks use. The desktop shell also needs Rust and the Tauri 2 system packages.

```sh
git clone https://github.com/nodemode-dev/formledger.git
cd formledger
./formledger_oc_install    # Go modules and the web client's packages
./formledger               # server at http://127.0.0.1:8340, web client dev server at http://127.0.0.1:5340
./build_app --server-only  # compiles bin/formledger with the web client inside
./formledger help          # every launcher command
```

`./formledger desktop dev` opens the desktop window instead, with the server just compiled.

On Windows use `formledger_oc_install.bat` and `formledger.bat`.

| Port | What listens | Change it with |
| --- | --- | --- |
| 8340 | the server, on this computer only | `FORMLEDGER_ADDR` |
| 5340 | the web client's dev server | |
| 5341 | the web client's preview server | |

| Variable | Purpose |
| --- | --- |
| `FORMLEDGER_ADDR` | Listen address of the server, default `127.0.0.1:8340` |
| `FORMLEDGER_DATA` | Data directory for the database, default `./data` |
| `FORMLEDGER_URL` | Server the command line talks to, default `http://127.0.0.1:8340` |
| `FORMLEDGER_TOKEN` | App token for the command line |
| `FORMLEDGER_KEY_FILE` | Key file that turns on encryption at rest; unset means the ledger is stored plain |
| `FORMLEDGER_KEY_HOME` | Folder where the server makes and keeps its own key (`formledger.key`) when no key file is given. The desktop app sets it to its app data folder. Losing that key loses the books: back it up (`docs/ENCRYPTION.md`) |

> [!IMPORTANT]
> **Status:** built and released for macOS, Windows and Linux. Selling, buying, stock, the chart of accounts, fiscal years, period locks and the reports have screens in the window and work from the command line and over the server's routes; journal entries are written from the command line and the routes only. [`docs/BEHAVIOURS.md`](docs/BEHAVIOURS.md) marks what is planned and not built, such as year-end closing, part deliveries and stock adjustments; see [`CHANGELOG.md`](CHANGELOG.md) for what each release adds.

**Contributing:** branch from `main`, keep changes to source here, and leave packaging and releases to FormCompiler. See [`CONTRIBUTING.md`](CONTRIBUTING.md), [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md), [`BRANCHING.md`](BRANCHING.md) and [`AGENTS.md`](AGENTS.md). Report security issues privately as [`SECURITY.md`](SECURITY.md) describes.

## Demos and templates

| What | Where | How it opens |
| --- | --- | --- |
| 3 demos: Larkspur Lane Cafe, Halftone Field Design Studio, Ironbark Hardware and Supply | [`demos/`](demos/README.md) | each is a data folder with three months of posted selling, buying, stock and payments; copy it and start `FORMLEDGER_DATA=<the copy> ./formledger`, then sign in with the `about.json` email and the password `formledger-demo` |
| 48 document templates: 20 sales invoices by trade, 8 quotes, 5 sales orders, 6 purchase orders, 9 supplier bills | [`templates/`](templates/README.md) | each file is posted to `/api/templates` as it is, then shows on the Templates screen, where Use opens a new draft |

Every company, person and address in them is invented. They are Apache-2.0, as FormLedger.

## Repository

| Path | What it is |
| --- | --- |
| `cmd/formledger/` | Entry point: the server and the `cli` subcommands |
| `internal/` | The Go server: ledger, selling, buying, stock, reports, printing, roles, audit |
| `web/` | The TypeScript and Vite client |
| `src-tauri/` | The desktop shell around the server binary |
| `docs/` | What each part does and the behaviours the app commits to |
| `formledger` · `build_app` | The launcher (`./formledger help`) and the build script behind it |

Docs: [`docs/`](docs/) · Agents: [`CLAUDE.md`](CLAUDE.md), [`AGENTS.md`](AGENTS.md) · Contributing: [`BRANCHING.md`](BRANCHING.md)

<br>

---

## Maintainers

| Maintainer | Role |
| --- | --- |
| [@nodemode-ai](https://github.com/nodemode-ai) | Owner |
| [@gbarnai](https://github.com/gbarnai) | Co-owner |

Code owners are set in [`.github/CODEOWNERS`](.github/CODEOWNERS).

## License

FormLedger is licensed under the Apache License 2.0 ([`LICENSE`](LICENSE), SPDX `Apache-2.0`). Copyright 2026 NodeAgentc, Inc. Third-party notices: [`NOTICE.md`](NOTICE.md).
