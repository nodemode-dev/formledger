# Receivables · balances, statements, ageing and the tie to the ledger

Package `internal/receivables`. It reads; it never writes. Every route needs `reports.read`, which every role has, and runs on the read-only connection pool. It reads the selling tables (`customers`, `sales_docs`, `payments`, `payment_allocations`) and the journal with SQL of its own, and every sum is done in SQL on whole minor units.

## What counts

- An invoice is a `sales_docs` row of kind `invoice`. It counts when it is `posted`. Drafts never count.
- A payment counts when it is `posted`.
- An invoice's outstanding amount is its total minus the allocations of posted payments. A payment's unallocated remainder is its amount minus its allocations to invoices that count.
- A customer's balance is the sum of the outstanding amounts minus the unallocated remainders. That is the same as the invoice totals minus the payment amounts, so allocating a payment never changes a balance; it only moves money from the unallocated column to an invoice.
- As of a day `D`: an invoice or payment counts when its own date is on or before `D` and it had not been cancelled on `D`. The day of a cancellation is the date of the reversal of its journal entry, the same day the ledger sees. So an ageing as of last month still shows an invoice cancelled this week, and the customer side agrees with the ledger on every day, not only today.
- An allocation counts on `D` when its payment and its invoice both count and it was made by the end of `D` in US Eastern time.
- An invoice with no due date is due on its own date.
- A date with no value means today in US Eastern time. A date must be a real day written `YYYY-MM-DD`.

## Routes

| Route | Parameters | Answer |
| --- | --- | --- |
| `GET /api/receivables/customers/{id}` | `{id}` is the customer id or code; `asOf` | `{customer, asOf, currency, outstanding, unallocated, balance, invoices:[{id, number, date, dueDate, total, allocated, outstanding, daysPastDue}], payments:[{id, number, date, amount, allocated, unallocated}]}` |
| `GET /api/receivables/statement` | `customer` (id or code, required), `from`, `to` | `{customer, currency, from, to, opening, lines:[{date, kind, id, number, debit, credit, balance}], closing}` |
| `GET /api/receivables/ageing` | `asOf`, `by=due` (default) or `by=date`, `customer` (id or code) for one customer | `{asOf, by, rows:[{customerId, code, name, currency, current, days1to30, days31to60, days61to90, over90, unallocated, total}], totals:[{currency, ...the same columns}]}` |
| `GET /api/receivables/reconcile` | `asOf` | `{asOf, accounts:[{accountId, code, name, currency, customers, ledger, difference}], totals:[{currency, customers, ledger, difference}], customers, ledger, difference, agrees}`; the three plain totals are left out when more than one currency has a figure |

Errors are `{"error":{"code","message"}}`: `bad_asOf`, `bad_from`, `bad_to` (400, not a date), `bad_range` (400, from after to), `bad_by` (400), `missing_customer` (400), `unknown_customer` (404).

## The position

Without `asOf`: every posted invoice and payment, whatever its date, with `daysPastDue` counted to today. With `asOf`: the position as of that day, by the rules above, with `daysPastDue` counted to that day. `daysPastDue` is a whole number of days, and 0 when the invoice is not yet due. Only invoices with something outstanding and payments with a remainder are listed.

## The statement

One line per event, in date order: `invoice` (debit, the total), `payment` (credit, the amount), `invoice_cancelled` (credit, on the reversal date) and `payment_cancelled` (debit, on the reversal date). On one day, events come in the order they happened. `opening` is the balance before `from`; `from` left out means from the start. The running balance starts from `opening`; `closing` is the balance at the end of `to`. Allocations do not appear: they do not change what the customer owes.

## Ageing

One row per customer with something outstanding or unallocated as of `asOf`. Each open invoice's outstanding amount goes in one bucket by the days from its due date (or from its own date with `by=date`) to `asOf`: `current` (not yet due, 0 days or fewer), 1 to 30, 31 to 60, 61 to 90, over 90.

Unallocated payments are their own negative column and are not netted into a bucket. A payment that is not allocated has no due date, so no bucket is its own; netting it against the oldest bucket would make an overdue invoice look settled when the customer has not said which invoice the money was for. The row total is the buckets plus that column, which is the customer's balance. Column totals are given per currency, so two currencies are never added together.

## The tie to the ledger

For each account that is some customer's receivable account: the customer side (the balances of its customers as of `asOf`) and the ledger side (debit minus credit of its lines in entries posted or cancelled on or before `asOf`, counted as `docs/ledger/reports.md` counts them), and the difference. `agrees` is true when every difference is zero. It is zero when every movement on a receivable account came from an invoice or a payment; a manual journal entry on a receivable account shows up as a difference.

## Command line

```
formledger cli receivables customer CODE [--as-of D]
formledger cli receivables statement CODE [--from D] [--to D]
formledger cli receivables ageing [--as-of D] [--by due|date] [--customer CODE]
formledger cli receivables reconcile [--as-of D] [--currency XXX]
```

Each prints the JSON answer, or a table with `--table`, amounts through `money.Format`.

## Decisions taken for the owner, to be confirmed

- Unallocated payments in the ageing are their own column, not taken off the oldest bucket.
- The buckets are fixed at 30 days; the ageing can go by due date or by invoice date.
- A customer is named by id or code in every route.
