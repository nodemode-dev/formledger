# Sales documents · tables, drafts and totals

This page covers the core every sales document shares: the two tables, what the database itself refuses, drafts, totals and the number series. Confirming, cancelling, converting, amending, invoicing and payments are described in their own pages beside this one (`quotes-orders.md`, `invoices.md` and the payments page) and write to these tables with SQL.

Package `internal/sales`, migration `internal/store/migrations/0011_sales_docs.sql`, numbering in `internal/series`, verbs in `internal/cli/sales.go`.

## Defaults taken for the owner, to be confirmed

- Prices exclude tax.
- A quantity is a whole number of thousandths (`quantity_milli`): 2.5 is 2500.
- A line's subtotal is quantity times unit price, rounded half-up to the minor unit. Its tax is the subtotal times the rate in basis points, rounded half-up, per line. Both go through `money.MulRate`.
- One currency per document, and it equals the customer's.

## The tables

`sales_docs`: `id`, `kind` (`quote`, `order`, `invoice`), `number` (unique, empty while a draft), `doc_date`, `due_date`, `customer_id`, `currency`, `status` (`draft`, `posted`, `cancelled`), `source_id` (the document it was made from), `amends_id` (the document it amends), `subtotal`, `tax_total`, `total`, `journal_entry_id` (invoices only), `memo`, `created_by`, `created_at`, `posted_by`, `posted_at`, `cancelled_by`, `cancelled_at`.

`sales_lines`: `id`, `doc_id`, `line_no`, `item_id` (empty for a free line), `description`, `quantity_milli` (above zero), `unit_price` (zero or more), `tax_rate_id`, `income_account_id`, `line_subtotal`, `line_tax`, `line_total`.

Both are `STRICT`. Money is whole minor units in `INTEGER` columns. A confirmed quote or order uses the status `posted`.

## What the database refuses

| Trigger | Refuses |
| --- | --- |
| `sales_lines_no_insert`, `sales_lines_no_update`, `sales_lines_no_delete` | adding, changing or deleting a line whose document is not a draft |
| `sales_docs_no_delete` | deleting a document that is posted or cancelled |
| `sales_docs_draft_step` | a draft that keeps a number, a poster, a journal entry or a cancel stamp; a draft leaving draft except to `posted` with `number`, `posted_by` and `posted_at` set and every other column unchanged; an invoice posted without `journal_entry_id`; a quote or order posted with one |
| `sales_docs_posted_frozen` | any change to a posted document except `status` to `cancelled` with `cancelled_by` and `cancelled_at` set and every other column unchanged |
| `sales_docs_cancelled_frozen` | any change at all to a cancelled document |

The column checks also refuse a `quantity_milli` of zero or less and a negative `unit_price`.

## The UPDATE statements the triggers allow

Confirm a quote or an order (status `posted`, no journal entry), with the number from `series.Next`:

```sql
UPDATE sales_docs SET status = 'posted', number = ?, posted_by = ?, posted_at = ?
WHERE id = ? AND status = 'draft';
```

Post an invoice, after `posting.PostNew` made its journal entry in the same transaction:

```sql
UPDATE sales_docs SET status = 'posted', number = ?, posted_by = ?, posted_at = ?, journal_entry_id = ?
WHERE id = ? AND status = 'draft' AND kind = 'invoice';
```

Cancel a posted document (for an invoice, after `posting.ReverseIn` in the same transaction):

```sql
UPDATE sales_docs SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
WHERE id = ? AND status = 'posted';
```

Every other column must keep its value in the same statement, so set nothing else. Amending and converting create a new draft row with `amends_id` or `source_id`; they never update the old row.

## Numbers

`series.Next(ctx, tx, prefix, label, date)` steps the `number_series` row for the prefix in the fiscal year that holds `date`, inside the caller's transaction, and answers `PREFIX-LABEL-000001`. An empty `label` takes the four-digit year the fiscal year starts in, with the month added for a second fiscal year that starts in the same calendar year (`SI-2026-07-000001`), the same as journal entries (`JE`); see `docs/ledger/posting.md`. A date in no fiscal year is refused with `no_fiscal_year` (422). Prefixes: `SQ` quote, `SO` order, `SI` invoice, `PR` payment received. The `number_series` triggers of migration 0008 keep each series gapless.

## Drafts

`POST /api/sales/docs` with `{kind, date, dueDate?, customer, memo?, lines}` creates a draft:

- `customer` is a code or an id, and the customer must be active.
- `date` is `YYYY-MM-DD`. `dueDate` may not be before it. An invoice with no `dueDate` gets `date` plus the customer's `payment_terms_days`.
- The currency is the customer's.
- A line is `{item?, description?, quantityMilli, unitPrice?, taxRate?, incomeAccount?}`. A line naming an item (code or id, active) takes the item's description (else its name), sale price, tax rate and income account; the line may override each. An item priced in another currency needs its own `unitPrice`. A free line must give `description`, `unitPrice` and `incomeAccount` (an account code, active and not a group). `taxRate` is a code or id; an empty string means no tax.
- `quantityMilli` and `unitPrice` must be JSON integers: `2.5`, `"3"` or `1e3` is refused with 400 `bad_number`.

`GET /api/sales/docs/{id}` answers the document with its lines. `PATCH` takes the same fields, all optional, on a draft: the kind never changes, `lines` replaces every line, and an invoice made from an order keeps the order's customer (422 `source_party`). `DELETE` removes a draft and its lines. A non-draft answers 409 `not_draft`. `GET /api/sales/docs?kind=&status=&customer=&limit=&cursor=` lists newest first and answers `{docs, nextCursor}`.

Reading needs `reports.read`; the three writes need `sales.draft` and record `sales.draft_create`, `sales.draft_update` and `sales.draft_delete` in the audit log.

## Totals

The server computes every amount and stores it on every write; a client never sends one.

```
line_subtotal = half_up(quantity_milli * unit_price / 1000)
line_tax      = half_up(line_subtotal * rate_bp / 10000)
line_total    = line_subtotal + line_tax
subtotal      = sum(line_subtotal)   tax_total = sum(line_tax)   total = sum(line_total)
```

A result that does not fit in a signed 64-bit integer is refused with 422 `overflow`.

Worked example 1, USD, tax rate 825 bp (8.25%):

| Line | Quantity | Price | Subtotal | Tax | Total |
| --- | --- | --- | --- | --- | --- |
| Widget | 3000 (3) | 1999 | 5997 | 5997 x 825 / 10000 = 494.75, so 495 | 6492 |
| Consulting hour | 2500 (2.5) | 12500 | 31250 | 2578.125, so 2578 | 33828 |
| Site visit, free line, no tax | 1000 (1) | 4050 | 4050 | 0 | 4050 |
| Document | | | 41297 | 3073 | 44370 |

Worked example 2, same rate, showing the half-up on the subtotal:

| Line | Quantity | Price | Subtotal | Tax | Total |
| --- | --- | --- | --- | --- | --- |
| Widget | 1500 (1.5) | 1999 | 1500 x 1999 / 1000 = 2998.5, so 2999 | 247.4175, so 247 | 3246 |
| Consulting hour, price overridden | 250 (0.25) | 13000 | 3250 | 268.125, so 268 | 3518 |
| Document | | | 6249 | 515 | 6764 |

## Command line

```
./formledger cli sales new KIND --customer CODE --date D [--due D] [--memo M] [--currency XXX] LINE...
./formledger cli sales list [--kind K] [--status S] [--customer CODE] [--limit N] [--cursor C]
./formledger cli sales show ID
./formledger cli sales delete ID
```

A LINE is `ITEMCODE:QTY` or `ITEMCODE:QTY:PRICE`. QTY has at most three decimals and is read without floating point; PRICE is read by `money.Parse` in the customer's currency, which the command line asks the server for. `--currency` is a check: when it names another currency the command stops and makes no draft. Free lines are made through the API. Add `--table` for a table instead of JSON.
