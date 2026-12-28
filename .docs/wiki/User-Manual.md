# User Manual

This is the user manual for FormLedger v0.20.2, written for the person keeping the books, not for a developer. FormLedger keeps a small company's sales, purchases, payments and stock in one ledger on your own computer. Each document you post updates the general ledger and the stock ledger at once, and the reports read straight from them.

The deeper notes are in the repository's `docs/` folder: `docs/selling/`, `docs/buying/`, `docs/stock/`, `docs/ledger/`, `docs/window/README.md`, `docs/ROLES.md`, `docs/EXPORT.md`, `docs/PRINT.md`, `docs/SNAPSHOT.md` and `docs/ENCRYPTION.md`. These pages link to them where it helps.

## First start

1. Open FormLedger. The first screen is **Create your account**: the first person claims this copy (**Claim this copy**) and becomes its owner. Give a name, an email and a password of at least 8 characters, then **Create my account**.
2. If the books are encrypted with a key FormLedger made, a notice says where the key is kept: back it up, then press **I have backed up the key**. Losing the key loses the books.
3. On Home, fill in **Set up the books**: the first and last day of your fiscal year and the currency of your accounts. This adds a starter chart of accounts and the year; nothing can be posted before that.
4. Set up what you sell and buy under **Setup** (customers, suppliers, items, tax rates, warehouses); see [[Manual-Setup-People-and-Security]].

Later starts show **Sign in** (Welcome back. Sign in to open your books.).

## A map of the window

| Area | What it holds |
| --- | --- |
| Menu bar | FormLedger (on macOS), File, Edit, View, Go, Window and Help. On Windows and Linux the menus sit in FormLedger's own titlebar; on macOS in the system menu bar |
| Sidebar | Home, Dashboards, then the screens grouped as Selling, Buying, Stock, Ledger and Setup, with Reports, Templates and your user chip at the foot |
| The screen | A list, a document form, a payment, a report or a setup list |
| Agent dock | Terminals, agent programs and the Assistant (View > Agent Dock, Ctrl+J) |

Home greets you and has cards to start the common jobs (New sales invoice, New quote, New purchase invoice, Record payment, Open the general ledger, Start from a template), then what customers owe you, what you owe and your cash and bank, and the last sales and purchase invoices.

## The manual pages

| Page | What it covers |
| --- | --- |
| [[Manual-Window-Menus-and-Shortcuts]] | Every menu, the command palette, keyboard shortcuts, Preferences, the desktop app |
| [[Manual-Selling]] | Customers, quotes, sales orders, sales invoices, payments received, receivables aging, templates |
| [[Manual-Buying-and-Stock]] | Suppliers, purchase orders, goods receipts, purchase invoices, payments made, payables aging, delivery notes, stock |
| [[Manual-Ledger-and-Reports]] | The chart of accounts, journals, fiscal years and period locks, every report, dashboards |
| [[Manual-Setup-People-and-Security]] | Setup lists, users and roles, invitations, app tokens, the app lock, encryption at rest |
| [[Manual-Exports-and-Printing]] | CSV exports, printing and PDFs, snapshots |
| [[Manual-Agents-and-Assistant]] | The agent dock, the Assistant, agents over MCP, the command line |
| [[Manual-Android]] | FormLedger on Android phones and tablets |

## Common tasks

Bill a customer: **File > New Invoice** (Ctrl+N), pick the customer, add lines (item, quantity, price, tax rate), **Save draft**, then **Post**. Posting writes the invoice to the ledger; after that it cannot be edited, only cancelled (which writes a reversal) or amended.

Record money received: **File > Receive Payment**, pick the customer, the amount and the account, type how much goes against each open invoice, then **Post**.

Check the books: **Go > Ledger > Trial Balance**. A balanced trial balance says debits equal credits.

Find any screen or command: **File > Search...** (Ctrl+P) or **Help > Find a Command...** (Ctrl+Shift+P).

## Related

[[Home]] · [[Getting-Started]] · [[Troubleshooting]]
