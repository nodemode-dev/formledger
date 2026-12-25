# The window

The web client is the same app as the command line and the server's routes, shown as screens. Everything it does goes through the routes described in `docs/selling/`, `docs/buying/`, `docs/stock/` and `docs/ledger/`; it keeps no numbers of its own. This page says what is on each screen and what is not there yet.

## Getting around

The sidebar groups the screens: Selling, Buying, Stock, Ledger and Setup, with a small icon beside each screen. The address in the browser names the screen, for example `#/quotes?status=posted`, so a reload or a bookmark comes back to the same place. A screen shows only the actions your role allows.

## Lists

There is one list for each kind of document: quotes, sales orders, sales invoices, delivery notes, payments received, purchase orders, goods receipts, purchase invoices and payments made. Each shows the number, date, party, status and total, can be narrowed by status, and loads more rows on request, 100 at a time (payments 200). On the payments lists the total at the foot reads "Total shown" until every row is there. The count beside the Load more button has a fixed width, so the button does not move when rows arrive. A draft that has no number yet reads "Draft". Open a row with a click or with Enter. A table that has a totals row has a fixed height and scrolls inside it; its rows keep their height and the totals row stays at the foot.

## The document form

Quotes, sales orders, sales invoices, purchase orders and purchase invoices share one form: who it is for, the dates, and a grid of lines. A line is an item, a description, a quantity, a unit price and a tax rate. Pick the party and each item by typing part of its code or name; the list of matches keeps a minimum height of 320 pixels while it filters, so it does not jump between sides of the field.

The grid of lines has a fixed height of eight lines and scrolls after that; the totals and the buttons stay under it.

The server works out every amount. Line totals and the document total appear after a save, in space that was already there for them.

The buttons along the bottom are always the same ones; a button that does not apply right now is grayed, not removed. From there a document is saved as a draft, confirmed or posted, cancelled or amended, and the next document in the chain is made: an order from a quote, an invoice from an order, a delivery note or a goods receipt.

The made document, a cancellation and a draft from a template are dated with the day of your own computer, wherever you are. A document dated later than today is cancelled on its own day.

When the server refuses something, for example a locked period, its own sentence is shown under the grid.

## Edits that are not saved

When another document or payment is opened while the form holds something that is not saved, the form's content is set aside and a message says so. It is back when that document, or a new one of the same kind, is opened again, with a button to start empty. What was set aside is kept until the window closes or is reloaded; a browser asks before that. Nothing is saved to the books on its own.

## Typing amounts

The decimal sign is the point: `1234.56`. Commas or spaces are read only as thousands separators, in groups of three digits, as in `1,234.56`. Anything else, such as `1,50`, turns the box red. A quantity, and an amount in a currency with three decimals, also refuses `1,234` on its own, because it can mean two things: type `1234` or `1.234`. While a box is red nothing is saved, posted or allocated; the line or the message under the form says which figure to correct.

Every amount has the number of decimals of its currency: none for the yen, three for the Kuwaiti dinar, two for most (the table is in `docs/ledger/money.md`). A document or payment is in the currency of its customer or supplier. A price typed before the party is picked keeps its figures when the currency becomes known, and turns red when that currency has no such decimals. An item that is priced in another currency than the document gets no price of its own: the box is empty and red until a price is typed.

## Payments

A payment names the party (picked by typing part of its code or name, as on the document form), the date, the amount and the account, and lists that party's open invoices in a box of eight rows that scrolls. Type an amount against each invoice the payment covers; what is left over is shown as you type and stays on account.

## Goods receipts and delivery notes

These are made from an order and shown read-only, with Post and Cancel. Here and on documents and payments, Cancel asks on the button itself: the first press turns it into "Cancel it?", the second cancels, and leaving the button puts it back.

## Setup

While the books have no accounts or no fiscal year nothing can be posted. Home then shows the owner and the accountant the panel "Set up the books": the first and last day of the fiscal year and the currency of the accounts. It adds the starter chart of accounts (`docs/ledger/accounts.md`) and the year with its monthly periods (`docs/ledger/periods.md`), only what is missing, and then makes way for the figures. An account keeps its currency for good, so choose it before pressing the button.

Customers, suppliers, items, tax rates, warehouses and the chart of accounts each have a list and a small form to add one or edit the opened row. Linked accounts and tax rates are typed as codes for now. A new record is offered the currency most of the accounts have.

An item also has its purchase price and the switch "Stocked: receipts and deliveries count it". Goods receipts and delivery notes move stock only for a stocked item, and the switch can be turned off only while none is on hand. The inventory and cost of sales accounts are the ones the server finds by its rule (`docs/stock/ledger.md`); another choice is made on the command line.

Fiscal years and periods shows one year at a time with the state of each month. Lock closes the first open period to postings, Unlock opens the last locked one again, and the form at the side adds a year.

## Ledger and position screens

Trial balance (as of a day, and whether it balances), general ledger (one account over a range, with a running balance), profit and loss (over a range that starts at the fiscal year's first day), balance sheet (as of a day), receivables and payables ageing, and stock balance with its value and the check against the books. `docs/ledger/statements.md` describes how profit and loss and the balance sheet are built.

## Not there yet

- The ledger screens, the statements and the tiles on Home show two decimal places for every currency.
- Journal entries have no screen; they are written with `./formledger cli journal` (`docs/ledger/cli.md`) or over the routes.
- Receipts and delivery notes cannot be edited before posting.
- There is no search across documents and no printing.
- The setup lists have no delete, because the server has none.
