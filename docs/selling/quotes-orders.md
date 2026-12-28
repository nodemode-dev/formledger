# Quotes and orders · confirm, cancel, make an order, amend, the chain

Package `internal/salesflow`. A quote or a sales order is a row of `sales_docs` (kind `quote` or `order`) with its `sales_lines`; drafts are created, edited and deleted through `/api/sales/docs` (see the sales documents page). This page covers what happens after the draft: confirming it, cancelling it, making an order from a quote, amending, and reading the chain of documents.

Quotes and orders carry no ledger lines. Confirming, cancelling and amending them writes nothing to the journal, so every action here needs only `sales.draft` (owner, accountant, sales). Reading the chain needs `reports.read`.

Each action runs in one transaction on the single writer connection and writes an audit row (object kind `sales_doc`) in the same transaction. A refusal changes nothing and writes a `refused` audit row with its code. A refusal by a business rule answers 422 `{"error":{"code","message"}}`; an unknown id answers 404 `doc_not_found`.

## Status

A draft has status `draft` and no number. A confirmed quote or order has status `posted` and a number. A cancelled one has status `cancelled` and keeps its number; numbers are never reused (B-DOC-08). The database triggers of `0011_sales_docs.sql` allow only these steps.

## Confirm · `POST /api/sales/docs/{id}/confirm`

Audit action `sales.confirm`. Checks, in order:

| Check | Code |
|---|---|
| the document is a quote or an order (an invoice is posted under `/api/sales/invoices`) | `wrong_kind` |
| the document is a draft | `not_draft` |
| it has at least one line | `no_lines` |
| each line's subtotal plus tax equals its total, and the stored totals equal the sums of the lines | `totals_mismatch` |
| the customer exists and is active | `customer_inactive` |
| the document's currency is the customer's | `currency_mismatch` |
| the date falls in a fiscal year | `no_fiscal_year` |

The number comes from the `SQ` (quote) or `SO` (order) series of the fiscal year that holds the document's date, such as `SQ-2026-000001`, taken inside the same transaction, so a refused confirm never uses a number and the series has no gaps. The answer is the confirmed document with its lines.

Confirming an amendment (a document with `amendsId`) also cancels the document it amends, in the same transaction, when that one is still confirmed. If an order, invoice or delivery note that is not cancelled was made from the amended document in the meantime, the confirm is refused `amended_has_dependent`.

## Cancel · `POST /api/sales/docs/{id}/cancel`

Audit action `sales.cancel`. Only a confirmed quote or order.

| Check | Code |
|---|---|
| a quote or an order | `wrong_kind` |
| not a draft (delete a draft instead) | `not_confirmed` |
| not already cancelled | `already_cancelled` |
| a quote with an order made from it that is not cancelled | `has_order` |
| an order with an invoice made from it that is not cancelled | `has_invoice` |
| an order with a delivery note made from it that is not cancelled | `has_delivery` |

A dependent counts while it is a draft or confirmed or posted; the message names it (B-DOC-09). Cancel or delete the dependent first. Nothing is reversed, since nothing was posted.

## Make an order · `POST /api/sales/docs/{id}/make-order`

Body `{date?}`, query `?again=1`. Audit action `sales.make_order`. From a confirmed quote only (`wrong_kind`, `not_confirmed`). The new document is a draft order with `sourceId` set to the quote, the quote's customer, currency and memo, and its lines copied with their stored unit prices, tax rates, income accounts and amounts, not today's item prices: the customer was quoted those figures. It is dated today in US Eastern time unless `date` is given (`bad_date`, 400, for a date that is not a real `YYYY-MM-DD`).

A quote that already has an order that is not cancelled is refused `has_order`, so a double click or a retried request does not make a second order by accident. `?again=1` makes another order anyway, for a deliberate repeat at the quoted prices.

## Amend · `POST /api/sales/docs/{id}/amend`

Body `{date?}`. Audit action `sales.amend`. For a confirmed or cancelled quote or order, a new draft of the same kind with `amendsId` set to it, the same `sourceId`, and the lines copied; dated as the original unless `date` is given (B-DOC-06).

| Check | Code |
|---|---|
| a quote or an order | `wrong_kind` |
| not a draft (edit a draft instead) | `is_draft` |
| no other amendment of it that is not cancelled | `already_amended` |
| a confirmed quote with an order that is not cancelled | `has_order` |
| a confirmed order with an invoice that is not cancelled | `has_invoice` |
| an order with a delivery note that is not cancelled | `has_delivery` |

The amendment gets its own number when it is confirmed, not when it is created, so drafts never take a number from a series.

Decision for the owner, to be confirmed: an order that already has an invoice that is not cancelled cannot be amended. The invoice is the document that reached the ledger; amending the order under it would leave an invoice made from a cancelled order. Cancel the invoice first (its ledger entry is reversed), then amend the order, confirm the amendment, and make a new invoice from it. The same rule applies to a quote with an order.

## The chain · `GET /api/sales/docs/{id}/chain`

Answers `{doc, before, after}`. Each row is `{id, kind, number, date, status, total, currency, sourceId, amendsId, relation, of, createdAt}`, where `of` is the id of the document the row hangs from. Both lists are in the order the documents were created, oldest first.

- `before`: walking up from the document, its source (`relation: "source"`) and the document it amends (`"amended"`), and theirs in turn.
- `after`: walking down, every document made from it (`"made"`: orders from a quote, invoices from an order) and every amendment (`"amendment"`), and theirs in turn.

Invoices are included, so the chain of an invoice shows its order and quote. Payments are not part of the chain yet. Cancelled documents are listed with their status, so a screen can show the whole history.

## Command line

With an app token (see the ledger command line page):

```
./formledger cli sales confirm ID
./formledger cli sales cancel ID
./formledger cli sales make-order QUOTE_ID [--date YYYY-MM-DD] [--again]
./formledger cli sales amend ID [--date YYYY-MM-DD]
./formledger cli sales chain ID [--table]
```

Each prints the JSON answer, or a table with `--table`. A refusal prints its message and exits 1.
