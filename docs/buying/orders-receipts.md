# Purchase orders and goods receipts

This page covers the life of a purchase order after its draft is saved, and the goods receipt that brings the ordered stock in. Drafts themselves (create, edit, delete, list) are on [documents.md](documents.md); the purchase invoice made from an order is on [invoices.md](invoices.md). The code is `internal/purchaseflow`.

Every action below runs as one transaction on the single writer connection. A success writes an audit row inside that transaction; a refusal rolls everything back (the document number included) and then writes a `refused` audit row. A refusal by a business rule answers 422 with `{"error":{"code","message"}}`.

## Defaults taken for the owner, to be confirmed

- A goods receipt covers its order in full. There are no part receipts in this phase: an order that already has a receipt that is not cancelled refuses a second one with `has_receipt`. To receive again, cancel the receipt first.
- A receipt values stock at the purchase order line's unit price before tax. Tax is not part of stock value; it is booked by the purchase invoice.
- The goods-received-not-invoiced account is the account whose code is in setting `purchasing.grni_account`, default `2140` ("Goods received not invoiced", a current liability in the starter chart). A company whose chart predates this account adds it with `POST /api/accounts` `{"code":"2140","name":"Goods received not invoiced","type":"liability","parent":"2100"}`. The owner names another account in Preferences, Company, or with `formledger cli settings set purchasing.grni_account CODE`, for example one in a supplier's currency. That is possible only while the present account is at zero, because the purchase invoice has to clear the account its receipt used.
- A line whose item is not stocked (no row in `item_stock`, or `stocked` off), and a line with no item, moves nothing and posts nothing.

## Purchase orders

Orders carry no ledger lines. Confirming, cancelling and amending need `purchase.draft`.

### Confirm · `POST /api/purchase/docs/{id}/confirm`

Gives a draft order its number (`PO-YYYY-NNNNNN` through `series.Next`) and status `posted`. Checks, in order:

| Code | When |
| --- | --- |
| `wrong_kind` | the document is a receipt or an invoice |
| `not_draft` | the order is already confirmed or cancelled |
| `no_lines` | the order has no lines |
| `totals_mismatch` | a line's subtotal plus tax is not its total, or the header totals are not the sum of the lines |
| `supplier_inactive` | the supplier is missing or inactive |
| `currency_mismatch` | the order's currency is not the supplier's |
| `no_fiscal_year` | the order's date falls in no fiscal year |

Confirming an amendment cancels the order it amends in the same transaction, refused with `amended_has_dependent` while that order has a live receipt or invoice.

### Cancel · `POST /api/purchase/docs/{id}/cancel`

Moves a confirmed order to `cancelled`. Refused with `already_cancelled`, `not_confirmed` (a draft is deleted instead), `has_receipt` or `has_invoice` while a receipt or invoice made from it is not cancelled.

### Amend · `POST /api/purchase/docs/{id}/amend` `{date?}`

The rule `internal/salesflow` uses, mirrored. Makes a new draft order with `amends_id` and the original's lines. Refused with `is_draft` (edit a draft instead), `already_amended` while another amendment is not cancelled, and, for a confirmed order, `has_receipt` or `has_invoice` while something made from it is live. A cancelled order can be amended.

### Chain · `GET /api/purchase/docs/{id}/chain`

Needs `reports.read`. Answers `{doc, before, after}`: the documents this one was made from or amends, and the documents made from it or amending it, each with `relation` (`source`, `amended`, `made`, `amendment`), number, status, total and journal entry.

## Goods receipts

### Make · `POST /api/purchase/docs/{id}/make-receipt` `{warehouse, date?}`

Needs `purchase.draft`. From a confirmed order, makes a draft of kind `receipt` with `source_id` set to the order, the order's lines copied, and `warehouse_id` set from the warehouse code. The date defaults to today, US Eastern. Refused with `wrong_kind`, `not_confirmed`, `has_receipt` (a receipt not cancelled exists), `warehouse_required` or `no_warehouse` (unknown or inactive).

### Post · `POST /api/purchase/receipts/{id}/post`

Needs `stock.post`. Takes the next `GR-YYYY-NNNNNN` number; for each line whose item is stocked (`stock.IsStocked`), calls `stock.ReceiveIn` at the line's unit price with source kind `goods_receipt` and the receipt's id; then posts one journal entry through `posting.PostNew`: debit each item's inventory account and credit goods received not invoiced, with the values the stock moves answered. When no line is stocked, or the value is zero, no entry is written and `journal_entry_id` stays empty. The receipt becomes `posted`; audit action `receipt.post`.

Refusals: `wrong_kind`, `not_draft`, `no_lines`, `totals_mismatch`, `warehouse_required`, `supplier_inactive`, `currency_mismatch`, `not_confirmed` (its order is no longer confirmed), `source_party` (another supplier than the order's), `over_ordered` (more of an item than the order's lines hold together), `no_fiscal_year`, `no_grni_account`, and every refusal of the posting step (a locked period, a date in no period, an inactive account, a currency mismatch) or of the stock seam. Any of them leaves nothing changed: no stock move, no entry and no number used.

### Cancel · `POST /api/purchase/receipts/{id}/cancel` `{date?, memo?}`

Needs `stock.post`. Finds the receipt's moves by source, reverses each with `stock.ReverseIn`, reverses its entry with `posting.ReverseIn` dated `date` (default today), and moves the receipt to `cancelled`; audit action `receipt.cancel`. Refused with `already_cancelled`, `not_posted` (a draft is deleted instead), and `negative_stock` when the warehouse no longer holds the quantity received (the goods have already gone out) and `stock_value_left` when goods went out at the average since and the cancel would leave a wrong value behind (`docs/stock/valuation.md`), unless setting `stock.allow_negative` is on. A locked period on the original entry or on the reversal date refuses it as posting does.

## Ledger effect, worked

An order for 10 units of item `WIDGET` at 5.00 USD, stocked with inventory account `1300`, is confirmed as `PO-2026-000001`. A receipt into warehouse `MAIN` is made and posted as `GR-2026-000001`.

Stock: one move of +10.000 at unit cost 500, value 5000; `MAIN` holds 10 units worth 50.00.

Journal entry, memo "Goods receipt GR-2026-000001":

| Account | Debit | Credit |
| --- | --- | --- |
| 1300 Inventory | 50.00 | |
| 2140 Goods received not invoiced | | 50.00 |

Cancelling the receipt writes a move of -10.000 at the same value and a reversal entry (debit 2140 50.00, credit 1300 50.00), leaving both the stock ledger and the two accounts at zero. When the purchase invoice is posted, it debits 2140 for the stocked lines and credits accounts payable (see [invoices.md](invoices.md)), so 2140 holds only what has arrived but not yet been billed.

## Command line

`./formledger cli purchase confirm ID`, `purchase cancel ID`, `purchase amend ID [--date]`, `purchase make-receipt ID --warehouse CODE [--date]`, `purchase chain ID`, `receipt post ID`, `receipt cancel ID [--date] [--memo]`.
