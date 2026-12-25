# Purchase invoices

A purchase invoice records a supplier's bill. It is made from a confirmed purchase order, posted to the ledger, and cancelled with a reversal. The code is `internal/billing`; the ledger side goes through `posting.PostNew` and `posting.ReverseIn` (see `docs/ledger/posting.md`). It is the mirror of the sales invoice (`docs/selling/invoices.md`).

## Two defaults that need the owner's eye

1. **Tax on a purchase is debited to the tax rate's own account.** A tax rate has one account (`tax_rates.payable_account_id`), the same one sales tax is credited to. A purchase line's tax is debited there, so tax paid on purchases offsets tax charged on sales in one account. A company that keeps a separate input-tax (recoverable tax) account, or that cannot recover the tax and wants it added to the cost, needs a different rule, which this phase does not have.
2. **An invoice for stocked goods clears goods received not invoiced at the order's price.** For a line of a stocked item the invoice debits goods received not invoiced (account `2140` unless the setting `purchasing.grni_account` names another code) with the line's subtotal from the order. The goods receipt credits that account with the same order price. When the goods arrive before the invoice, the two cancel out. When the invoice arrives first, the account is left in debit until the receipt is posted; nothing refuses an invoice before its receipt in this phase. There is no price variance: the invoice copies the order's amounts.

## Routes

| Route | Right | What it does |
| --- | --- | --- |
| `POST /api/purchase/docs/{id}/make-invoice` `{supplierRef?, date?}` | `purchase.draft` | a new draft purchase invoice from a confirmed purchase order; answers 201 with the invoice |
| `POST /api/purchase/invoices/{id}/post` | `purchase.post` | posts a draft purchase invoice; answers the posted invoice |
| `POST /api/purchase/invoices/{id}/cancel` `{date?, memo?}` | `purchase.post` | cancels a posted purchase invoice; answers `{invoice, reversal}` |
| `GET /api/purchase/invoices/{id}` | `reports.read` | the invoice with its lines, `outstanding` and `journalEntryNumber` |

Command line: `formledger cli bill make ORDER_ID [--ref R] [--date YYYY-MM-DD]`, `bill post ID`, `bill cancel ID [--date] [--memo]`, `bill show ID`.

## Making an invoice

The source must be a purchase order whose status is `posted` (confirmed); anything else is refused with `not_confirmed_order`. The invoice is a new draft of kind `invoice` with `source_id` set to the order, the order's supplier, currency, warehouse, memo and stored totals, and its lines copied row for row with their stored amounts (nothing is recomputed). `supplierRef` is the supplier's own invoice number, kept in `supplier_ref`. The date is the one given, or today in US Eastern; the due date is that date plus the supplier's `payment_terms_days`.

There is no part-invoicing in this phase: an order that already has an invoice that is not cancelled is refused with `already_invoiced`. To invoice the order again, cancel its invoice first.

The same supplier and the same supplier reference on two invoices that are not cancelled is refused with `duplicate_supplier_ref`, because paying one bill twice is the commonest mistake on the buying side. It is checked when the invoice is made and again when it is posted. An empty reference is not compared; a cancelled invoice frees its reference.

## Posting an invoice

One transaction does all of it, or none of it:

1. The invoice must be a draft (`not_draft`, 409), have at least one line (`no_lines`), a total above zero (`not_positive`), an active supplier (`supplier_inactive`) and the supplier's currency (`currency_mismatch`), and pass the supplier reference check. An invoice made from an order must still be for that order's supplier (`source_party`) and may not bill more of an item than the order's lines hold together (`over_ordered`). Billing less, another price, and lines without an item are free.
2. The number comes from the `PI` series for the fiscal year that holds the invoice date, such as `PI-2026-000001` (`no_fiscal_year` when no year holds it).
3. One journal entry is posted through `posting.PostNew`, dated the invoice date, its memo naming the invoice number, the supplier and the supplier's reference:
   - for each line of a stocked item (one `internal/stock` says is stocked), debit goods received not invoiced with its subtotal (`grni_account_missing` when that account code is not in the chart);
   - for each other line, debit its expense account with its subtotal;
   - debit each tax rate's account with the sum of its lines' tax;
   - credit the supplier's payable account with the total;
   - a sum of zero makes no line.
4. The invoice becomes `posted` with its number, `journal_entry_id`, `posted_by` and `posted_at`.
5. An audit row `bill.post` names the invoice number and the entry number.

The entry passes exactly the checks a hand-made journal entry passes. If the ledger refuses it (a locked period, a date in no period, an inactive or group account, a currency mismatch, an entry that does not balance), the invoice is refused with the ledger's own code and nothing changes: the invoice stays a draft and the `PI` number is not used. A refusal leaves only a `bill.post` audit row with outcome refused.

## Cancelling an invoice

An invoice with allocations from posted payments made is refused with `has_allocations` (422): cancel those payments first. The allocations are read from `payment_made_allocations` joined to `payments_made`, and only when those tables exist.

Otherwise one transaction reverses the invoice's journal entry through `posting.ReverseIn` (dated the given date or today, memo `Cancellation of purchase invoice PI-...` unless one is given), marks the invoice `cancelled` with `cancelled_by` and `cancelled_at`, and writes the audit row `bill.cancel`. The original entry and its reversal stay in the books and net to zero on every account. A locked period refuses with `period_locked` and leaves the invoice posted. A draft is deleted, not cancelled (`not_posted`, 409); a cancelled invoice answers `already_cancelled` (409).

## What is outstanding

`billing.Outstanding`: a cancelled invoice owes zero; any other invoice owes its total minus the allocations of posted payments made. While the payments-made tables do not exist, nothing is counted as allocated.
