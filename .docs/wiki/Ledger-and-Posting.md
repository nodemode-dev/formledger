# Ledger and posting

The ledger core: the chart of accounts, fiscal years and their monthly periods, journal entries, and the single posting path every document goes through. Every sales invoice, purchase invoice, payment, goods receipt and delivery note becomes a journal entry by calling `internal/posting`, so the checks a hand-made journal entry passes are the checks every document passes. The reports read the posted lines.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/coa/` | The chart of accounts, the starter chart, the cash flag |
| `internal/fiscal/` | Fiscal years, one period per calendar month, period locks |
| `internal/journal/` | Journal drafts and reads |
| `internal/posting/` | `post.go`, `cancel.go`, `checks.go`, `compose.go`, `number.go`, `periods.go`, `refusal.go`: posting, cancelling by reversal, the ordered checks, numbering |
| `internal/series/` | Number series per fiscal year, such as `JE-2026-000001`; a second year that starts in the same calendar year adds its month (`JE-2026-07-000001`). Prefixes: JE journal (`internal/posting/number.go`), SQ quote, SO sales order, SI sales invoice, PR payment received (`internal/series/series.go`), PO purchase order and GR goods receipt (`internal/purchaseflow/refusal.go`), PI purchase invoice (`internal/billing/post.go`), DN delivery note (`internal/delivery/service.go`) |
| `internal/money/` | Minor units, currencies, `Allocate`, `MulRate` and rounding |
| `internal/reports/` | Trial balance, general ledger, profit and loss, balance sheet, balances, series and top lists for dashboards |
| `internal/store/migrations/0005_accounts.sql`, `0006_fiscal.sql`, `0007_journal.sql`, `0008_numbering.sql`, `0018_account_cash.sql` | The ledger tables and the database triggers that refuse illegal updates |
| `docs/ledger/` | `accounts.md`, `journal.md`, `posting.md`, `periods.md`, `reports.md`, `statements.md`, `money.md`, `cash-accounts.md`, `dashboards.md`, `cli.md` |

## How it works

1. A journal entry starts as a draft with no number and no period.
2. `POST /api/journal/{id}/post` runs one transaction on the single writer: load, run every check in order, take the next number from the fiscal year's series, set the status, number and period, write the audit row. Any failure rolls back everything, the number included.
3. The checks, first failure wins: `not_draft`, `too_few_lines`, `line_sides`, `total_too_large`, `unbalanced`, `zero_total`, `account_missing`, `account_inactive`, `account_is_group`, `currency_mismatch`, `no_period`, `period_locked`.
4. Cancelling (`POST /api/journal/{id}/cancel`) never edits the entry: it posts a reversal (`reverses_id` set) dated the given day or today, never before the entry's own day (`reversal_before_entry`), and marks the original cancelled. The entry of a posted document is refused here (`belongs_to_document`); the document's own cancel reverses it.
5. Reports count entries whose status is posted or cancelled, so an entry and its reversal net to nothing.

## The contract

1. Posted rows are never updated or deleted. The database triggers refuse it; never add an UPDATE that a trigger does not allow.
2. Every posting balances and runs in one transaction. A document that posts calls `posting.PostNew` and `posting.ReverseForDocument`, never writes journal rows itself, and its table is named in `internal/posting/owner.go`.
3. Money is whole minor units with a currency code; rates are basis points; rounding goes through `internal/money`.
4. A locked period refuses postings, from every path: window, command line, agents.
5. A new report reads only posted and cancelled entries, and must tie to the trial balance.

## Gotchas

- Year-end closing is not built yet.
- A document date must fall in a fiscal year's period, or posting refuses with `no_period`; a fresh company needs a fiscal year first.
- Some window screens show two decimals for every currency; the dashboards follow the currency's own decimal places.

## Related

[[Architecture]] · [[Documents-and-Flows]] · [[Manual-Ledger-and-Reports]]
