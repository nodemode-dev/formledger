# Delivery notes · stock out against a sales order, cost of sales in

A delivery note takes goods out of one warehouse against a confirmed sales order. Posting it moves stock out through the stock ledger at the item's average cost and posts the cost of what was sold to the journal. Cancelling it puts the stock back at the same value and reverses the entry. Code: `internal/delivery`, `internal/cli/delivery.go`, migration `0017_delivery.sql`.

## Tables

- `delivery_notes(id, number, doc_date, sales_order_id, customer_id, warehouse_id, status, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at)`; `status` is `draft`, `posted` or `cancelled`.
- `delivery_lines(id, note_id, line_no, sales_line_id, item_id, description, quantity_milli, unit_cost, value)`. `unit_cost` and `value` are 0 on a draft and hold what the stock ledger answered once the note is posted.

Triggers in the migration, one rule each:

- a line is added, changed or deleted only while its note is a draft;
- a note that is not a draft is never deleted;
- a draft changes as a draft, or leaves draft only by the posting step: status `posted` with `number`, `posted_by`, `posted_at` and `journal_entry_id`, every other column unchanged (a draft is deleted, never cancelled);
- a posted note changes only to `cancelled`, with `cancelled_by` and `cancelled_at`;
- a cancelled note never changes.

## Making a note

`POST /api/sales/docs/{id}/make-delivery` `{warehouse, date?}` (guard `stock.draft`). The warehouse is a code or an id. The date defaults to today (US Eastern). The answer is a draft note with one line per order line whose item is stocked (`stock.IsStocked`), with the order line's quantity and description.

Refusals (422): `not_confirmed_order` when the document is not a sales order with status `posted`; `already_delivered` when the order already has a note that is not cancelled; `nothing_to_deliver` when no line of the order has a stocked item; `warehouse_not_found`, `warehouse_inactive`. 400 `warehouse_required` when no warehouse is named.

Defaults taken for the owner, to be confirmed:

- No part deliveries in this phase: a note covers its order in full, and an order has at most one note that is not cancelled. Cancel or delete a note to make another.
- An invoice is not required before a delivery, and a delivery is not required before an invoice. Whether one must come first is the owner's question.
- Order lines with no item, or with an item that is not stocked, are left off the note: they move no stock.

## Posting

`POST /api/delivery/notes/{id}/post` (guard `stock.post`). One transaction on the single writer:

1. the next number in the `DN` series for the fiscal year that holds the note's date (`DN-2026-000001`);
2. for each line, `stock.IssueIn` with source kind `delivery_note` and the note's id, from the note's warehouse on the note's date;
3. the unit cost and value the stock ledger answered are written onto the line. This happens while the note is still a draft, before the status step, so the line triggers allow it and need no exception;
4. one journal entry through `posting.PostNew`: debit each item's cost of sales account, credit its inventory account, with the value moved, summed per pair of accounts, in the inventory account's currency;
5. the status step to `posted` with the number and the entry, and an audit row `delivery.post`.

A refusal at any step leaves nothing changed, the number included: `negative_stock` from the stock ledger when the warehouse would go below zero (unless `stock.allow_negative` is on), any refusal of the ledger (a date in no period, a locked period, a zero total), 409 `not_draft` for a note already posted, 422 `item_not_stocked` when an item lost its stock settings after the draft was made, 422 `not_confirmed_order` when its order is no longer confirmed. A refusal is recorded in the audit log after the rollback.

## Cancelling

`POST /api/delivery/notes/{id}/cancel` `{date?, memo?}` (guard `stock.post`) answers `{note, reversal}`. One transaction: `stock.ReverseIn` on each stock move of the note (a move in at the same value), `posting.ReverseIn` on its entry, the step to `cancelled`, an audit row `delivery.cancel`. 409 `already_cancelled` or `not_posted`.

## Reading and deleting

- `GET /api/delivery/notes?status=&order=&limit=` answers `{notes}` with each note's value and its currency: the currency of its journal entry, which is the stock accounts' own, or the order's while the note is a draft without a value (guard `reports.read`).
- `GET /api/delivery/notes/{id}` answers the note with its lines (guard `reports.read`).
- `DELETE /api/delivery/notes/{id}` deletes a draft (guard `stock.draft`), 409 `not_draft` otherwise.

## Command line

```
./formledger cli delivery make ORDER_ID --warehouse CODE [--date YYYY-MM-DD]
./formledger cli delivery post ID
./formledger cli delivery cancel ID [--date YYYY-MM-DD] [--memo TEXT]
./formledger cli delivery list [--status S] [--order ID]
./formledger cli delivery show ID
```
