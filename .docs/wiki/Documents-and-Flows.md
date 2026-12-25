# Documents and flows

Selling, buying and stock are chains of numbered documents. A document is a draft until it is confirmed (quotes, orders) or posted (invoices, payments, receipts, delivery notes); posting writes a journal entry through [[Ledger-and-Posting]] and, for stock, a stock ledger move. Each step of a chain makes the next document from the one before, so the chain can be read back (`GET /api/sales/docs/{id}/chain`).

## Layout

| Path | What lives there |
| --- | --- |
| `internal/customers/`, `internal/items/`, `internal/taxrates/` | Customers, items (with stock settings), tax rates in basis points |
| `internal/sales/` | Sales documents (quote, order, invoice) as drafts, totals |
| `internal/salesflow/` | Confirm, cancel, amend, make order, make invoice, make delivery note |
| `internal/invoicing/` | Posting and cancelling sales invoices (`/api/sales/invoices/{id}/post`) |
| `internal/payments/` | Payments received, allocation to invoices |
| `internal/receivables/` | Customer balances, statements, aging, the tie to the ledger |
| `internal/suppliers/`, `internal/purchase/`, `internal/purchaseflow/` | Suppliers, purchase orders and invoices as drafts, make goods receipt and make invoice |
| `internal/billing/` | Posting and cancelling purchase invoices |
| `internal/paymentsmade/`, `internal/payables/` | Payments made, supplier balances and aging |
| `internal/stock/` | Warehouses, the stock ledger at moving average cost, goods receipts |
| `internal/delivery/` | Delivery notes |
| `internal/templates/` | Document templates, and `templates/` with the 48 shipped ones |
| `docs/selling/`, `docs/buying/`, `docs/stock/` | The rules, routes and worked walks |

## How it works

1. **Selling:** quote (SQ) is confirmed, a sales order (SO) is made from it and confirmed, an invoice (SI) is made from the order and posted (debit receivable, credit income and tax payable), a payment (PR) is posted and allocated to invoices (debit the deposit account, credit receivable). A delivery note (DN) made from the order takes stock out at moving average cost and posts the cost of goods sold.
2. **Buying:** a purchase order (PO) is confirmed, a goods receipt (GR) is made from it into a warehouse and posted (stock in at cost, debit inventory), a purchase invoice (PI) is posted (credit payable), and a payment made is allocated against it.
3. **Amounts** are computed by the server from the lines: subtotal per line, tax at the line's rate in basis points, totals. The window shows them as the person types, but the saved numbers are the server's.
4. **Numbers** are taken only when a document is confirmed or posted, so drafts never use up a number.

## The contract

1. A document is edited only as a draft. After that it is cancelled (a reversal) or amended (a new draft linked by `amendsId`).
2. Cancelling must leave every balance where it started: cancel the payment before the invoice (`has_allocations`), the invoice (`has_invoice`) and the delivery note (`has_delivery`) before cancelling or amending their order.
3. A line with no item posts to the default account: 4100 (`sales.income_account`) on sales, 5100 (`purchase.expense_account`) on purchases.
4. The form.md connection only creates drafts; nothing outside the owner's approval posts.
5. Every state change writes an audit row naming the document and the journal entry.

## Gotchas

- Goods receipts and delivery notes cannot be edited before posting in the window.
- An invoice in a currency other than the customer's is refused (`currency_mismatch`).
- Templates are posted to `/api/templates` as they are; a template keeps its party and tax rate since the fix in the CHANGELOG.

## Related

[[Ledger-and-Posting]] · [[Manual-Selling]] · [[Manual-Buying-and-Stock]]
