# Sales invoices

A sales invoice is made from a confirmed sales order, posted to the ledger, and cancelled with a reversal. The code is `internal/invoicing`; the ledger side goes through `posting.PostNew` and `posting.ReverseIn` (see `docs/ledger/posting.md`).

## Routes

| Route | Right | What it does |
| --- | --- | --- |
| `POST /api/sales/docs/{id}/make-invoice` `{date?}` | `sales.draft` | a new draft invoice from a confirmed order; answers 201 with the invoice |
| `POST /api/sales/invoices/{id}/post` | `sales.post` | posts a draft invoice; answers the posted invoice |
| `POST /api/sales/invoices/{id}/cancel` `{date?, memo?}` | `sales.post` | cancels a posted invoice; answers `{invoice, reversal}` |
| `GET /api/sales/invoices/{id}` | `reports.read` | the invoice with its lines, `outstanding` and `journalEntryNumber` |

Command line: `formledger cli invoice make ORDER_ID [--date YYYY-MM-DD]`, `invoice post ID`, `invoice cancel ID [--date] [--memo]`, `invoice show ID`.

Defaults taken for the owner, to be confirmed: prices exclude tax; quantities are whole thousandths (`quantity_milli`); each line's subtotal and tax are rounded half-up to the minor unit, per line; one currency per document, equal to the customer's. The amounts themselves are worked out when the order is written; an invoice copies them.

## Making an invoice

The source must be an order whose status is `posted` (confirmed). The invoice is a new draft with `source_id` set to the order, the order's customer, currency, memo, stored totals and lines copied row for row. Its date is the one given, or today in US Eastern; its due date is that date plus the customer's `payment_terms_days`.

This phase has no part-invoicing: an order that already has an invoice that is not cancelled is refused with `already_invoiced`. To invoice an order again, cancel its invoice first. A source that is not a confirmed order is refused with `not_confirmed_order`.

## Posting an invoice

One transaction does all of it, or none of it:

1. The invoice must be a draft (`not_draft`, 409), have at least one line (`no_lines`), a total above zero (`not_positive`), an active customer (`customer_inactive`) and the customer's currency (`currency_mismatch`). An invoice made from an order must still be for that order's customer (`source_party`) and may not bill more of an item than the order's lines hold together (`over_ordered`, B-SELL-05). Billing less, another price, and lines without an item (freight, a fee) are free; an invoice made on its own is not compared with anything.
2. The number comes from the `SI` series for the fiscal year that holds the invoice date, such as `SI-2026-000001` (`no_fiscal_year` when no year holds it).
3. One journal entry is posted through `posting.PostNew`, dated the invoice date, its memo naming the invoice number and the customer:
   - debit the customer's receivable account with the invoice total;
   - credit each income account with the sum of its lines' subtotals;
   - credit each tax rate's payable account with the sum of its lines' tax;
   - a sum of zero makes no line.
4. The invoice becomes `posted` with its number, `journal_entry_id`, `posted_by` and `posted_at`.
5. An audit row `invoice.post` names the invoice number and the entry number.

The entry passes exactly the checks a hand-made journal entry passes. If the ledger refuses it (a locked period, a date in no period, an inactive or group account, a currency mismatch, an entry that does not balance), the invoice is refused with the ledger's own code and nothing changes: the invoice stays a draft and the `SI` number is not used. A refusal leaves only an `invoice.post` audit row with outcome refused.

## Cancelling an invoice

Decision for the owner, to be confirmed: an invoice with allocations from posted payments is refused with `has_allocations` (422). It is never cancelled around its payments.

Otherwise one transaction reverses the invoice's journal entry through `posting.ReverseIn` (dated the given date or today, memo `Cancellation of invoice SI-...` unless one is given), marks the invoice `cancelled` with `cancelled_by` and `cancelled_at`, and writes the audit row `invoice.cancel`. The original entry and its reversal stay in the books and net to zero on every account. A locked period refuses with `period_locked` and leaves the invoice posted. A draft is deleted, not cancelled (`not_posted`, 409); a cancelled invoice answers `already_cancelled` (409).

The path that puts every balance back where it started, quote to order to invoice to payment: cancel the payment first (its reversal moves the receivable back up and the deposit account back down), then cancel the invoice (its reversal clears the receivable, income and tax). The customer's balance and every account touched are then where they were before the invoice.

## What is outstanding

`Outstanding` is the one definition the payments and receivables code mirrors in SQL: a cancelled invoice owes zero; any other invoice owes its total minus the allocations of posted payments (`payment_allocations` joined to `payments` with status `posted`). While the payments tables do not exist, nothing is counted as allocated.
