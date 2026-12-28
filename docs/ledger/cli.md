# The command line · `formledger cli`

`formledger cli` keeps the books from a terminal. It is a client of the running FormLedger server: it sends HTTP requests with an app token and never opens the database, because one server process is the only writer in every mode. Start the server first (`./formledger backend`, or the desktop app), then run the commands from any terminal that can reach it.

```
./formledger cli --help                 the unix launcher (bin/formledger if built, else go run)
formledger.bat cli --help               the Windows launcher (up to nine arguments)
bin/formledger cli --help               the compiled binary
```

## Connecting

| Setting | What it does |
|---|---|
| `FORMLEDGER_URL` | the server address; unset, `FORMLEDGER_ENGINE_URL` (set in the agent dock's terminals), else `http://127.0.0.1:8340` |
| `FORMLEDGER_TOKEN` | the app token, `fl_...` |
| `--token-file FILE` | read the token from a file instead (it wins over the variable) |
| `--table` | print a table instead of the server's JSON |

Every command prints JSON on stdout, or a table with `--table`. A problem prints one plain sentence on stderr: no token, a refused token, a read-only token asked to change something, a role that may not do the action, a server that does not answer, or a server that does not know the command yet. Exit codes: 0 done, 1 refused or failed, 2 wrong usage. `--help` works at every level (`formledger cli journal --help`, `formledger cli journal new --help`).

`formledger cli mcp` serves the same commands, every engine route and the open window's commands to Claude Code and other agents over MCP; see [agents.md](agents.md).

## Making the first app token

A token cannot be made from the command line. `POST /api/me/tokens` needs a signed-in browser session, and an app token may not make another one; `formledger cli token` only prints these steps.

In the window, Account, App tokens makes one (name and scope; the `fl_...` value is shown once) and lists and revokes them. The agent dock makes one for each agent tab by itself. Without the window, a token is made with curl and a session cookie; the `fl_...` value is in the answer's `token` field and is shown once:

```
curl -c jar -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"..."}' "$FORMLEDGER_URL/api/auth/login"
curl -b jar -H 'Content-Type: application/json' \
  -d '{"name":"cli","scope":"write"}' "$FORMLEDGER_URL/api/me/tokens"
```

Use `"scope":"read"` for a read-only token: it may read and run reports and is refused on every change. Use `"scope":"agent"` for a token you hand to an agent: it writes, but posting, cancelling, deleting and the other steps listed in [agents.md](agents.md) wait for the owner's yes in the window. A plain write token becomes an agent's token once an agent uses it over MCP, so give your own scripts a token of their own. A token acts with its owner's role (see `docs/ROLES.md`). `formledger cli whoami` shows the token's user, role and allowed actions.

## Commands

| Command | Route |
|---|---|
| `accounts list [--tree]` | `GET /api/accounts` |
| `accounts add CODE NAME TYPE [--parent CODE] [--group] [--currency XXX]` | `POST /api/accounts` |
| `accounts starter [--currency XXX]` | `POST /api/accounts/starter` |
| `accounts rename CODE NAME` | `PATCH /api/accounts/{id}` |
| `accounts deactivate CODE` | `PATCH /api/accounts/{id}` |
| `year add NAME START END` | `POST /api/fiscal-years` (the server makes monthly periods) |
| `year list` | `GET /api/fiscal-years` |
| `period list [--year NAME]` | `GET /api/periods?year=ID`, once for every year without `--year` |
| `period lock NAME`, `period unlock NAME` | `POST /api/periods/{id}/lock`, `/unlock` |
| `journal new --date D [--memo M] [--currency XXX] [--post] LINE...` | `POST /api/journal`, then `/post` with `--post` |
| `journal list [--status S] [--from D] [--to D] [--limit N] [--cursor C]` | `GET /api/journal` |
| `journal show ID`, `journal delete ID` | `GET`, `DELETE /api/journal/{id}` |
| `post ID` | `POST /api/journal/{id}/post` |
| `cancel ID [--date D] [--memo M]` | `POST /api/journal/{id}/cancel` |
| `report tb [--as-of D]` | `GET /api/reports/trial-balance` |
| `report gl ACCOUNT [--from D] [--to D]` | `GET /api/reports/general-ledger` |
| `settings list` | `GET /api/settings` |
| `settings set KEY VALUE` | `PATCH /api/settings` |
| `whoami` | `GET /api/me` |

The company settings are `instance.name` (the company name on printed pages), `sales.income_account`, `purchase.expense_account` and `purchasing.grni_account` (account codes). An empty value (`""`) goes back to the usual one. Only the owner may change them, and each change is written to the audit trail. The goods received account can change only while the present one is at zero: the invoices for goods already received have to clear the account that the receipts used (`grni_in_use`).

Dates are `YYYY-MM-DD`. Accounts, years and periods are named by code or name; the command line finds the id. A journal line is `CODE:debit:AMOUNT` or `CODE:credit:AMOUNT`. The amount is a decimal (`1200.50`) turned into whole minor units with the entry's currency rules, so `1.234` is refused for USD and a float is never sent. The server alone judges balance: an unbalanced draft is saved, and its posting is refused. Periods lock in order: an earlier open period must be locked first.

## Worked example · from an empty company to a trial balance

```
$ export FORMLEDGER_URL=http://127.0.0.1:8340 FORMLEDGER_TOKEN=fl_...
$ formledger cli accounts starter
{
  "created": 33
}
$ formledger cli year add FY2026 2026-01-01 2026-12-31
$ formledger cli journal new --date 2026-03-02 --memo "Owner capital" \
    1120:debit:5000.00 3100:credit:5000.00 --post --table
JE-2026-000001  2026-03-02  posted  USD  Owner capital  7wgpsw3rl5l7w5a3k25whjsrpi
$ formledger cli journal new --date 2026-03-05 --memo Rent \
    6100:debit:1200.50 1120:credit:1200.50 --post --table
JE-2026-000002  2026-03-05  posted  USD  Rent  yxfvkxgxr4imkgkucrlitdbffi
$ formledger cli journal new --date 2026-03-06 --memo Unbalanced \
    6400:debit:10.00 1120:credit:9.99 --post
formledger: the draft xa3zzbolq7k4k4lwb7mcdykxa4 was saved but not posted: the entry does not balance: debits 1000, credits 999, debits exceed credits by 1 minor units of USD (unbalanced)
$ formledger cli journal delete xa3zzbolq7k4k4lwb7mcdykxa4
$ formledger cli report tb --as-of 2026-12-31 --table
Trial balance as of 2026-12-31
CODE  NAME             TYPE     DEBIT    CREDIT
1120  Bank account     asset    3799.50
3100  Owner's capital  equity            5000.00
6100  Rent             expense  1200.50
      Total                     5000.00  5000.00
```

Locking a period stops posting into it:

```
$ formledger cli period lock 2026-01
$ formledger cli period lock 2026-02
$ formledger cli period lock 2026-03
$ formledger cli journal new --date 2026-03-20 6300:debit:80.00 1120:credit:80.00 --post
formledger: the draft 4h3rszgnzfubqwbxrzhpneuukm was saved but not posted: period 2026-03 is locked (period_locked)
```

The ids and numbers above come from one run against a fresh data folder; yours will differ.
