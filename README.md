<p align="center">
  <img src="assets/brand/formledger_icon_dark.png" width="128" height="128" alt="FormLedger icon">
</p>

<h1 align="center">FormLedger</h1>

<p align="center">
  <b>Books for a small company; sales, purchases, payments and stock in one ledger.</b><br>
  Every sale, purchase, payment and stock movement is a numbered document<br>
  that posts to shared ledgers for money and stock. Local-first, on your own machine.
</p>

<p align="center">
  <img alt="version v0.14.0" src="https://img.shields.io/badge/version-v0.14.0-eef0f4?style=flat-square">
  <img alt="Go 1.26+" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="TypeScript and Vite" src="https://img.shields.io/badge/TypeScript-Vite-3178c6?style=flat-square">
  <img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-3a3a3a?style=flat-square">
  <img alt="Status: early" src="https://img.shields.io/badge/status-early-d69e2e?style=flat-square">
</p>

<p align="center">
  <a href="#download">Download</a> ·
  <a href="#run-it-from-source">Run it from source</a>
</p>

<p align="center">
  <a href="#features">Features</a> · <a href="#everything-in-the-box">In the box</a> · <a href="#built-for-agents">Agents</a> · <a href="#under-the-hood">Under the hood</a> ·
  <a href="#download">Download</a> · <a href="#run-it-from-source">Run from source</a>
</p>

<table>
  <tr>
    <td width="25%" valign="top"><h3>One ledger</h3>Documents post to a general ledger and a stock ledger, and a trial balance and the stock check say whether the books agree.</td>
    <td width="25%" valign="top"><h3>Whole chains</h3>Quote, order, invoice and payment on the selling side; order, receipt, bill and payment on the buying side.</td>
    <td width="25%" valign="top"><h3>Roles and audit</h3>Six roles, invitations by the owner, and an audit trail the database will not let anyone edit.</td>
    <td width="25%" valign="top"><h3>Scriptable</h3>A command line and an HTTP API drive the same books as the window.</td>
  </tr>
</table>

## Features

<table>
  <tr>
    <td width="50%" valign="top">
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
</table>

## Everything in the box

<table>
  <tr>
    <td width="33%" valign="top"><h4>Window</h4>A list for every document type · one form with a line grid for sales and purchase documents · payments with allocation · setup lists · a dashboard of revenue, expenses, profit, cash and top customers by month · a command palette that reaches every screen · light, dark or system theme. See <a href="docs/window/README.md"><code>docs/window/</code></a></td>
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

## Under the hood

- **Go server:** one process is the only writer to the database; amounts are whole numbers of a currency's minor unit, never floats.
- **Encryption at rest:** the database is encrypted when you give the server a key (`formledger keygen`, then `FORMLEDGER_KEY_FILE`); `formledger encrypt` converts an existing ledger. Without a key the ledger is stored plain, and the server says so when it starts. See [`docs/ENCRYPTION.md`](docs/ENCRYPTION.md).
- **Web client:** vanilla TypeScript and Vite, with no UI framework, embedded into the server binary by `./build_app --server-only`.
- **Desktop shell:** a Tauri shell in `src-tauri/` around the server binary, with a native menubar (File, Edit, View, Go, Window, Help). It has not been compiled yet, so the menubar has not been run.
- **Checks:** `./formledger check` runs gofmt, go vet and the web client's type check.

## Download

Not released yet. The desktop app has not been compiled and there is no release to download. To use FormLedger now, run it from source below.

## Run it from source

**Requires:** Go 1.26 and Node 22, the versions the checks use.

```sh
git clone https://github.com/nodemode-dev/formledger.git
cd formledger
./formledger_oc_install    # Go modules and the web client's packages
./formledger               # server at http://127.0.0.1:8340, web client dev server at http://127.0.0.1:5340
./build_app --server-only  # compiles bin/formledger with the web client inside
./formledger help          # every launcher command
```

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
> **Status:** early. The ledger, selling, buying and stock work from the command line and over the server's routes. The window's screens for them are new and only partly checked in a browser, and the desktop app in `src-tauri/` has not been compiled.

**Contributing:** see [`CONTRIBUTING.md`](CONTRIBUTING.md), [`BRANCHING.md`](BRANCHING.md) and [`AGENTS.md`](AGENTS.md). Security reports: [`SECURITY.md`](SECURITY.md).

## Repository

| Path | What it is |
| --- | --- |
| `cmd/formledger/` | Entry point: the server and the `cli` subcommands |
| `internal/` | The Go server: ledger, selling, buying, stock, reports, printing, roles, audit |
| `web/` | The TypeScript and Vite client |
| `src-tauri/` | The desktop shell around the server binary |
| `docs/` | What each part does and the behaviors the app commits to |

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
