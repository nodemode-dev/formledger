# FormLedger

A local-first business app from the FormAI family of apps: every sale, purchase, payment and stock movement is a numbered document that posts to shared ledgers for money and stock.

**Status:** early. People can sign in with a role, the owner can invite others, and an audit trail records who did what ([`docs/ROLES.md`](docs/ROLES.md)). There are no ledgers or documents yet, and the desktop app in `src-tauri/` has not been compiled. [`docs/BEHAVIOURS.md`](docs/BEHAVIOURS.md) lists what the app commits to do.

## Run it from source

**Requires:** Go 1.26 and Node 22, the versions the checks use.

```sh
./formledger_oc_install    # Go modules and the web client's packages
./formledger               # server at http://127.0.0.1:8340, web client dev server at http://127.0.0.1:5340
./build_app --server-only  # compiles bin/formledger with the web client inside
```

| Port | What listens | Change it with |
| --- | --- | --- |
| 8340 | the server, on this computer only | `FORMLEDGER_ADDR` |
| 5340 | the web client's dev server | |
| 5341 | the web client's preview server | |

The data directory is `./data` (`FORMLEDGER_DATA`). Working on the code: see [`CONTRIBUTING.md`](CONTRIBUTING.md), [`BRANCHING.md`](BRANCHING.md) and [`AGENTS.md`](AGENTS.md).

**License:** Apache-2.0. Copyright 2026 NodeAgentc, Inc. See [`LICENSE`](LICENSE) and [`NOTICE.md`](NOTICE.md).
