# FormLedger

<img src="assets/brand/formledger_icon_dark.png" alt="The FormLedger icon" width="128">

A local-first business app from the FormAI family of apps: every sale, purchase, payment and stock movement is a numbered document that posts to shared ledgers for money and stock.

**Status:** early. People can sign in with a role, the owner can invite others, and an audit trail records who did what ([`docs/ROLES.md`](docs/ROLES.md)). The ledger core works from the command line and over the server's routes: a chart of accounts, fiscal periods, journal entries that post and cancel, and a trial balance ([`docs/ledger/`](docs/ledger/)). So does the selling chain: customers, items and tax rates, then a quote, an order, an invoice that posts to the ledger, payments with part payment, and receivables ageing ([`docs/selling/`](docs/selling/README.md)). And the buying chain and stock: suppliers, purchase orders, goods receipts into a warehouse, purchase invoices, payments made, payables ageing, a stock ledger valued at moving average cost, and delivery notes that take stock out and post its cost ([`docs/buying/`](docs/buying/documents.md), [`docs/stock/`](docs/stock/README.md)). The web client now has screens for this: a list for every document type, one form for sales and purchase documents with a line grid, payments with allocation, the setup lists, and trial balance, general ledger, profit and loss, balance sheet, ageing and stock ([`docs/window/`](docs/window/README.md)). They are new and only partly checked in a browser; the desktop app in `src-tauri/` has not been compiled. [`docs/BEHAVIOURS.md`](docs/BEHAVIOURS.md) lists what the app commits to do.

## Run it from source

**Requires:** Go 1.26 and Node 22, the versions the checks use.

```sh
./formledger_oc_install    # Go modules and the web client's packages
./formledger               # server at http://127.0.0.1:8340, web client dev server at http://127.0.0.1:5340
./build_app --server-only  # compiles bin/formledger with the web client inside
./formledger cli --help    # the ledger from the command line, through the running server
```

The command line needs an app token in `FORMLEDGER_TOKEN`; [`docs/ledger/cli.md`](docs/ledger/cli.md) shows how to make one and walks from an empty company to a trial balance.

| Port | What listens | Change it with |
| --- | --- | --- |
| 8340 | the server, on this computer only | `FORMLEDGER_ADDR` |
| 5340 | the web client's dev server | |
| 5341 | the web client's preview server | |

The data directory is `./data` (`FORMLEDGER_DATA`). Working on the code: see [`CONTRIBUTING.md`](CONTRIBUTING.md), [`BRANCHING.md`](BRANCHING.md) and [`AGENTS.md`](AGENTS.md).

**License:** Apache-2.0. Copyright 2026 NodeAgentc, Inc. See [`LICENSE`](LICENSE) and [`NOTICE.md`](NOTICE.md).
