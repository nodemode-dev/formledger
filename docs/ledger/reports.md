# Ledger reports

Read-only queries over the journal. Every route needs `reports.read`, which every role has. All sums are done in SQL on whole minor units.

## What counts

- An entry counts when its status is `posted` or `cancelled`. A cancelled entry and its reversal both count and net to zero. A draft never counts.
- A balance is debit minus credit for every account type, so an account that normally carries a credit balance (a liability, equity or income account) shows a negative number in `balances` and in the general ledger's running balance. The trial balance shows the net on its debit or its credit side instead, and leaves out an account or a roll-up row whose net is zero on that day.
- A date with no value means today in US Eastern time, the same day the posting step stamps.

## Routes

| Route | Parameters | Answer |
| --- | --- | --- |
| `GET /api/reports/trial-balance` | `asOf=YYYY-MM-DD`, `groups=1` to add roll-up rows for group accounts | `{asOf, rows:[{accountId, code, name, type, debit, credit}], totalDebit, totalCredit, balanced}` |
| `GET /api/reports/general-ledger` | `account=CODE` (required), `from`, `to`, `limit` (default 200, at most 1000), `cursor` | `{account, opening, lines:[{date, number, entryId, memo, debit, credit, balance}], closing, totalLines, nextCursor}` |
| `GET /api/reports/balances` | `asOf=YYYY-MM-DD` | one balance per account, in one query |
| `GET /api/reports/period-activity` | `period=ID` (required) | debits and credits per account inside that period, with totals |
| `GET /api/reports/verify` | none | `{ok, checks:[{name, ok, message, entryIds}], totalDebit, totalCredit}` |

The trial balance and the period activity also answer `totals: [{currency, debit, credit, balanced}]`, one row per currency. `totalDebit` and `totalCredit` are left out when accounts of more than one currency have a figure, since amounts in different currencies are never added; `balanced` is true when every currency balances. A roll-up row is given once per currency found under its group.

The general ledger's running balance is computed before the page is cut, so a second page carries on from the first page's last balance. `opening` is the balance before `from`. Period activity goes by the period an entry was posted into, not by its date.

## The integrity check

`verify` runs six checks and lists the entry ids of any that fail:

- `entries_balance` · every posted or cancelled entry has equal debits and credits
- `lines_have_accounts` · every line points at an existing account
- `posted_have_number_and_period` · every posted entry has a number and a period
- `cancelled_have_reversal` · every cancelled entry has a posted reversal
- `documents_have_live_entries` · every posted document's entry is still posted; where an entry was cancelled on its own (possible before version 0.20.2), cancelling its document sets it right
- `grand_totals_agree` · total debits equal total credits across the ledger

## Refusals

| Code | Status | When |
| --- | --- | --- |
| `bad_asOf`, `bad_range`, `bad_limit` | 400 | a date that does not exist, `from` after `to`, a limit out of range |
| `missing_account` | 400 | the general ledger was asked for without `account` |
| `unknown_account`, `unknown_period` | 404 | no account has that code, no period has that id |

## Example

A company with cash (1000), capital (3000), sales (4000) and rent (5000), six posted entries, the sixth cancelled later in the year:

```
GET /api/reports/trial-balance?asOf=2026-03-31
1000  debit 297500
3000  credit 500000
4000  credit 157500
5000  debit 360000
totalDebit 657500  totalCredit 657500  balanced true
```

The reversal is dated after 2026-03-31, so it is not in this answer; asked for with today's date, rent shows 240000 and the totals still agree.

## Not yet

- No profit and loss, balance sheet or ageing; those are later phases.
- The checks in `verify` have only been seen passing; nobody has damaged a ledger to watch them fail.
- The roll-up rows of `groups=1` have not been exercised with group accounts that have children with movement.
