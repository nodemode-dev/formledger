# Purchase documents · tables, drafts and totals

This page covers the core every purchase document shares: the two tables, what the database itself refuses, drafts and totals. Confirming, cancelling and amending orders, receipts, purchase invoices and payments made are written by other slices and write to these tables with SQL, using the statements below.

Package `internal/purchase`, migration `internal/store/migrations/0015_purchase_docs.sql`, verbs in `internal/cli/purchase.go`.

## Defaults taken for the owner, to be confirmed

- Prices exclude tax.
- A quantity is a whole number of thousandths (`quantity_milli`): 2.5 is 2500.
- A line's subtotal is quantity times unit price, rounded half-up to the minor unit. Its tax is the subtotal times the rate in basis points, rounded half-up, per line. Both go through `money.MulRate`, the same rule as sales documents.
- One currency per document, and it equals the supplier's.
- A line naming an item books to the purchases account found by this rule: the account code in the setting `purchase.expense_account` when that setting exists and is not empty, else `5100` (the starter chart's "Purchases and cost of sales"). The account must exist, be active and not be a group; otherwise the draft is refused with `unknown_account` or `bad_account`.

## The tables

`purchase_docs`: `id`, `kind` (`order`, `receipt`, `invoice`), `number` (unique, empty while a draft), `doc_date`, `due_date`, `supplier_id`, `currency`, `status` (`draft`, `posted`, `cancelled`), `source_id` (the document it was made from), `amends_id` (the document it amends), `warehouse_id` (where a receipt puts the stock), `supplier_ref` (the supplier's own number), `subtotal`, `tax_total`, `total`, `journal_entry_id` (a receipt or an invoice with ledger lines; never an order), `memo`, `created_by`, `created_at`, `posted_by`, `posted_at`, `cancelled_by`, `cancelled_at`.

`purchase_lines`: `id`, `doc_id`, `line_no`, `item_id` (empty for a free line), `description`, `quantity_milli` (above zero), `unit_price` (zero or more), `tax_rate_id`, `expense_account_id`, `line_subtotal`, `line_tax`, `line_total`.

Both are `STRICT`. Money is whole minor units in `INTEGER` columns. A confirmed order uses the status `posted`. `suppliers` comes from migration 0013 and `warehouses` from migration 0014.

## What the database refuses

| Trigger | Refuses |
| --- | --- |
| `purchase_lines_no_insert`, `purchase_lines_no_update`, `purchase_lines_no_delete` | adding, changing or deleting a line whose document is not a draft |
| `purchase_docs_no_delete` | deleting a document that is posted or cancelled |
| `purchase_docs_draft_step` | a draft that keeps a number, a poster, a journal entry or a cancel stamp; a draft leaving draft except to `posted` with `number`, `posted_by` and `posted_at` set and every other column unchanged; an order posted with a `journal_entry_id` |
| `purchase_docs_posted_frozen` | any change to a posted document except `status` to `cancelled` with `cancelled_by` and `cancelled_at` set and every other column unchanged |
| `purchase_docs_cancelled_frozen` | any change at all to a cancelled document |
| `purchase_docs_receipt_warehouse` | posting a receipt whose `warehouse_id` is empty |

A receipt or an invoice may post with or without `journal_entry_id`, because a receipt of items that are not stocked has no ledger lines. The column checks also refuse a `quantity_milli` of zero or less and a negative `unit_price`.

## The UPDATE statements the triggers allow

Confirm an order (status `posted`, no journal entry), with the number from `series.Next` and the prefix `PO`:

```sql
UPDATE purchase_docs SET status = 'posted', number = ?, posted_by = ?, posted_at = ?
WHERE id = ? AND status = 'draft' AND kind = 'order';
```

Post a receipt (prefix `GR`, warehouse already set on the draft) or an invoice (prefix `PI`), after `posting.PostNew` made its journal entry in the same transaction:

```sql
UPDATE purchase_docs SET status = 'posted', number = ?, posted_by = ?, posted_at = ?, journal_entry_id = ?
WHERE id = ? AND status = 'draft' AND kind IN ('receipt', 'invoice');
```

A receipt whose lines move no stock has no entry: run the order statement above with `kind = 'receipt'`, leaving `journal_entry_id` empty. A receipt draft made without a warehouse gets one while it is still a draft: `UPDATE purchase_docs SET warehouse_id = ? WHERE id = ? AND status = 'draft'`.

Cancel a posted document (for a receipt or an invoice, after `posting.ReverseIn` in the same transaction):

```sql
UPDATE purchase_docs SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
WHERE id = ? AND status = 'posted';
```

Every other column must keep its value in the same statement, so set nothing else. Amending and making a receipt or invoice create a new draft row with `amends_id` or `source_id`; they never update the old row.

## Drafts

`POST /api/purchase/docs` with `{kind, date, dueDate?, supplier, warehouse?, supplierRef?, memo?, lines}` creates a draft:

- `supplier` is a code or an id, and the supplier must be active (else 422 `inactive_supplier`).
- `date` is `YYYY-MM-DD`. `dueDate` may not be before it. An invoice with no `dueDate` gets `date` plus the supplier's `payment_terms_days`.
- The currency is the supplier's.
- `warehouse` is a code or id of an active warehouse; any kind may carry one, and a receipt needs one before it posts.
- A line is `{item?, description?, quantityMilli, unitPrice?, taxRate?, expenseAccount?}`. A line naming an item (code or id, active) takes the item's description (else its name), its tax rate, and its price from `item_stock.purchase_price` when that table holds a row for the item (else 0); its expense account is the purchases account above. The line may override each. A free line must give `description`, `unitPrice` and `expenseAccount` (an account code, active and not a group). `taxRate` is a code or id; an empty string means no tax.
- `quantityMilli` and `unitPrice` must be JSON integers: `2.5`, `"3"` or `1e3` is refused with 400 `bad_number`.

`GET /api/purchase/docs/{id}` answers the document with its lines. `PATCH` takes the same fields, all optional, on a draft: the kind never changes, `lines` replaces every line, and an invoice or goods receipt made from an order keeps the order's supplier (422 `source_party`). `DELETE` removes a draft and its lines. A non-draft answers 409 `not_draft`. `GET /api/purchase/docs?kind=&status=&supplier=&limit=&cursor=` lists newest first and answers `{docs, nextCursor}`.

Reading needs `reports.read`; the three writes need `purchase.draft` and record `purchase.draft_create`, `purchase.draft_update` and `purchase.draft_delete` in the audit log.

## Totals

The server computes every amount and stores it on every write; a client never sends one.

```
line_subtotal = half_up(quantity_milli * unit_price / 1000)
line_tax      = half_up(line_subtotal * rate_bp / 10000)
line_total    = line_subtotal + line_tax
subtotal      = sum(line_subtotal)   tax_total = sum(line_tax)   total = sum(line_total)
```

A result that does not fit in a signed 64-bit integer is refused with 422 `overflow`.

Worked example, a purchase order in USD, tax rate 2000 bp (20%), item BOLT with a stock purchase price of 30:

| Line | Quantity | Price | Subtotal | Tax | Total |
| --- | --- | --- | --- | --- | --- |
| BOLT, price from `item_stock` | 10333 (10.333) | 30 | 10333 x 30 / 1000 = 309.99, so 310 | 62 | 372 |
| NUT, price overridden | 3000 (3) | 125 | 375 | 75 | 450 |
| Freight, free line, account 5100 | 1000 (1) | 1999 | 1999 | 399.8, so 400 | 2399 |
| Document | | | 2684 | 537 | 3221 |

## Command line

```
./formledger cli purchase new KIND --supplier CODE --date D [--due D] [--warehouse CODE] [--ref R] [--memo M] [--currency XXX] LINE...
./formledger cli purchase list [--kind K] [--status S] [--supplier CODE] [--limit N] [--cursor C]
./formledger cli purchase show ID
./formledger cli purchase delete ID
```

A LINE is `ITEMCODE:QTY` or `ITEMCODE:QTY:PRICE`, read by the same parser as the sales verbs. QTY has at most three decimals and is read without floating point; PRICE is read by `money.Parse` in the supplier's currency, which the command line asks the server for. `--currency` is a check: when it names another currency the command stops and makes no draft. Free lines are made through the API. Add `--table` for a table instead of JSON.
