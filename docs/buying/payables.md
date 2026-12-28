# Payables · balances, statements, ageing and the tie to the ledger

Package `internal/payables`, the buying-side mirror of `internal/receivables` (see `docs/selling/receivables.md`). It reads; it never writes. Every route needs `reports.read`, which every role has, and runs on the read-only connection pool. It reads the buying tables (`suppliers`, `purchase_docs`, `payments_made`, `payment_made_allocations`) and the journal with SQL of its own, and every sum is done in SQL on whole minor units. It imports no other buying package.

## What counts

- An invoice is a `purchase_docs` row of kind `invoice`. It counts when it is `posted`. Drafts, orders and receipts never count.
- A payment made counts when it is `posted`.
- An invoice's outstanding amount is its total minus the allocations of posted payments made. A payment's unallocated remainder is its amount minus its allocations to invoices that count.
- A supplier's balance is what the company owes: the sum of the outstanding amounts minus the unallocated remainders. That is the same as the invoice totals minus the payment amounts, so allocating a payment never changes a balance.
- As of a day `D`: an invoice or payment counts when its own date is on or before `D` and it had not been cancelled on `D`. A cancellation is dated the way `internal/receivables` dates one: the date of the reversal of its journal entry (the day the ledger sees), or, when there is no reversal to read, the day of `cancelled_at`.
- While `purchase_docs`, `payments_made` or `payment_made_allocations` does not exist yet, each query stands an empty table of that name in for it, so every route answers zeros and empty lists rather than an error.
- An allocation counts on `D` when its payment and its invoice both count and it was made by the end of `D` in US Eastern time.
- An invoice with no due date is due on its own date.
- A date with no value means today in US Eastern time. A date must be a real day written `YYYY-MM-DD`.

## Routes

| Route | Parameters | Answer |
| --- | --- | --- |
| `GET /api/payables/suppliers/{id}` | `{id}` is the supplier id or code; `asOf` | `{supplier, asOf, currency, outstanding, unallocated, balance, invoices:[{id, number, date, dueDate, total, allocated, outstanding, daysPastDue}], payments:[{id, number, date, amount, allocated, unallocated}]}` |
| `GET /api/payables/statement` | `supplier` (id or code, required), `from`, `to` | `{supplier, currency, from, to, opening, lines:[{date, kind, id, number, debit, credit, balance}], closing}` |
| `GET /api/payables/ageing` | `asOf`, `by=due` (default) or `by=date`, `supplier` (id or code) for one supplier | `{asOf, by, rows:[{supplierId, code, name, currency, current, days1to30, days31to60, days61to90, over90, unallocated, total}], totals:[{currency, ...the same columns}]}` |
| `GET /api/payables/reconcile` | `asOf` | `{asOf, accounts:[{accountId, code, name, currency, suppliers, ledger, difference}], totals:[{currency, suppliers, ledger, difference}], suppliers, ledger, difference, agrees}`; the three plain totals are left out when more than one currency has a figure |

Errors are `{"error":{"code","message"}}`: `bad_asOf`, `bad_from`, `bad_to` (400, not a date), `bad_range` (400, from after to), `bad_by` (400), `missing_supplier` (400), `unknown_supplier` (404).

## The position

Without `asOf`: every posted invoice and payment, whatever its date, with `daysPastDue` counted to today. With `asOf`: the position as of that day, by the rules above, with `daysPastDue` counted to that day. `daysPastDue` is a whole number of days, and 0 when the invoice is not yet due. Only invoices with something outstanding and payments with a remainder are listed.

## The statement

One line per event, in date order, signed as the supplier's account in the ledger: `invoice` (credit, the total), `payment` (debit, the amount), `invoice_cancelled` (debit, on the cancellation date) and `payment_cancelled` (credit, on the cancellation date). The balance is credit minus debit, what is owed. On one day, events come in the order they happened. `opening` is the balance before `from`; `from` left out means from the start. The running balance starts from `opening`; `closing` is the balance at the end of `to`. Allocations do not appear: they do not change what is owed.

## Ageing

One row per supplier with something outstanding or unallocated as of `asOf`. Each open invoice's outstanding amount goes in one bucket by the days from its due date (or from its own date with `by=date`) to `asOf`: `current` (not yet due, 0 days or fewer), 1 to 30, 31 to 60, 61 to 90, over 90.

Unallocated payments made are their own negative column and are not netted into a bucket, for the same reason as on the selling side: a payment not allocated has no due date. The row total is the buckets plus that column, which is the supplier's balance. Column totals are given per currency, so two currencies are never added together.

## The tie to the ledger

For each account that is some supplier's payable account: the supplier side (the balances of its suppliers as of `asOf`) and the ledger side (credit minus debit of its lines in entries posted or cancelled on or before `asOf`, counted as `docs/ledger/reports.md` counts them), and the difference. `agrees` is true when every difference is zero. It is zero when every movement on a payable account came from a purchase invoice or a payment made; a manual journal entry on a payable account shows up as a difference.

## Command line

```
formledger cli payables supplier CODE [--as-of D]
formledger cli payables statement CODE [--from D] [--to D]
formledger cli payables ageing [--as-of D] [--by due|date] [--supplier CODE]
formledger cli payables reconcile [--as-of D] [--currency XXX]
```

Each prints the JSON answer, or a table with `--table`, amounts through `money.Format`.

## Decisions taken for the owner, to be confirmed

- Balances, statements and the reconcile are signed as a liability: positive means the company owes the supplier.
- Unallocated payments made in the ageing are their own column, not taken off the oldest bucket.
- The buckets are fixed at 30 days; the ageing can go by due date or by invoice date.
- A supplier is named by id or code in every route.
