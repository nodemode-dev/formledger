# Manual: Selling

The selling chain: a quote, a sales order made from it, a sales invoice that posts to the ledger, and a payment received against it, with what customers owe you read over all of them. Deeper notes: `docs/selling/README.md` and the pages beside it.

Before you sell, set up the customer, the items and the tax rates (Go > Setup; see [[Manual-Setup-People-and-Security]]). A fiscal year must hold the document's date.

## The screens

| Screen | Where | What it lists |
| --- | --- | --- |
| Quotes | Go > Selling > Quotes | Prices offered before the work is sold |
| Sales Orders | Go > Selling > Sales Orders | Confirmed orders |
| Sales Invoices | Go > Selling > Sales Invoices | Invoices, draft and posted |
| Payments Received | Go > Selling > Payments Received | Money received from customers |
| Receivables Aging | Go > Selling > Receivables Aging | What each customer owes, by age |

Each list shows the number, date, party, status and total, can be narrowed by status (**All statuses**, Draft, Posted or Confirmed, Canceled), has **New**, loads 100 rows at a time (**Load more**), and has **Export CSV**.

## The document form

Quotes, sales orders and sales invoices share one form: the customer, the dates, and a grid of lines. A line is an item, a description, a quantity, a unit price and a tax rate. Pick the customer and each item by typing part of its code or name. A line with no item posts to the sales income account (4100, or the `sales.income_account` setting).

The server works out every amount; the line totals and the document total show as you type and are fixed when saved. The buttons along the foot are always the same; one that does not apply now is grayed:

| Button | What it does |
| --- | --- |
| **Save draft** | Keeps the document as a draft. A draft has no number yet and can be changed freely |
| **Confirm** (quote, order) or **Post** (invoice) | Gives it its number. Posting an invoice writes one journal entry: debit the customer's receivable, credit income and the tax payable |
| **Cancel document** | Cancels a confirmed or posted document. For an invoice the journal entry is reversed; the original is never edited or deleted |
| **Amend** | Makes a new draft copy of a confirmed or cancelled quote or order, linked to it |
| **Make order** (from a quote), **Make invoice** and **Make delivery note** (from a sales order) | Make the next document in the chain; a delivery note asks for the warehouse |
| **Print** | A PDF of the document; see [[Manual-Exports-and-Printing]] |
| **Save as template...** | Keeps the document as a template under a Template name |

When the server refuses something, for example a locked period, its own sentence shows under the grid.

Rules that protect the books: an invoice with payments allocated to it cannot be cancelled (cancel the payment first); an order with an invoice or a delivery note that is not cancelled cannot be cancelled or amended (cancel that first); an invoice made from an order keeps the order's customer and cannot bill more of an item than was ordered (less, another price and extra lines without an item are fine). Documents you make, cancel or start from a template are dated with your own computer's day.

## Bill a customer, step by step

1. **File > New Invoice** (Ctrl+N), or Home's New sales invoice card.
2. Pick the customer, set the date and the due date.
3. Add the lines. Check the subtotal, tax and total.
4. **Save draft**, then **Post**. The invoice gets a number such as `SI-2026-000001`.

## Receive a payment

1. **File > Receive Payment**, or Home's Record payment card.
2. Pick the customer, the date, the amount and the cash or bank account.
3. The customer's open invoices are listed with what is Outstanding. Type an amount against each invoice the payment covers (**Allocate**); what is left over stays on account (Unallocated).
4. **Save draft**, then **Post**. A posted payment can be allocated later with **Allocate now**, or cancelled with **Cancel payment**.

## Templates

**Go > Templates** lists document templates, built in and your own (All templates, by category, with **Search templates**). **Use** opens a new draft from one. FormLedger ships 48 templates (sales invoices by trade, quotes, sales orders, purchase orders and supplier bills).

## Receivables

Receivables Aging shows each customer's open balance by age. A customer statement (opening balance, each invoice, payment and cancellation, running balance) is printed as a PDF from the command line or the print route, not from a window button in this version; see [[Manual-Exports-and-Printing]].

## Related

[[User-Manual]] · [[Manual-Buying-and-Stock]] · [[Documents-and-Flows]]
