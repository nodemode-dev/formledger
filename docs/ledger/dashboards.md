# Dashboards

The Dashboards screen (`#/dashboards`) shows the company's figures for a period: This month, This quarter, This year or Last 12 months (the default). Every period ends today; This month starts on the first of the month, This quarter on the first day of the calendar quarter, This year on January 1, and Last 12 months on the first day of the month eleven months back. Amounts are in the company's main currency, the currency of most accounts that have been posted to (before the first posting, of most accounts). Accounts and invoices in another currency are not counted, and the line beside the period names the currencies left out.

Every number comes from two read-only routes, both guarded by `reports.read`:

- `GET /api/reports/series?metric=revenue|expenses|profit|cash|receivables|payables&from=YYYY-MM-DD&to=YYYY-MM-DD&by=month` answers `{metric, currency, leftOut:[currency], by, from, to, points:[{period, value}], total, previous:{from, to, total}}`. Values are whole minor units. Every month in the range has a point, with value 0 when nothing was posted.
- `GET /api/reports/top?what=customers|items|suppliers&from=&to=&limit=5` answers `{what, from, to, currency, leftOut:[currency], rows:[{code, name, value}]}`. `limit` is 1 to 50.

A bad metric, date, range or limit answers 400 in the house error shape (`bad_metric`, `bad_from`, `bad_to`, `bad_range`, `bad_by`, `bad_what`, `bad_limit`). A series covers at most 120 months.

## Which ledger lines count

The series read journal lines with the same filter as the trial balance and the statements: entries whose status is posted or cancelled. A cancelled entry and its reversal are both counted, so together they net to nothing in the month they share, and each counts in its own month when they differ, exactly as in the trial balance. Drafts never count.

## The cards

- **Revenue** tile: income accounts, credit less debit, for the period. The figure equals the profit and loss statement's total income for the same dates. Its sparkline is the monthly points. The badge compares the figure with the same number of days just before the period (`previous`); up is good.
- **Expenses** tile: expense accounts, debit less credit. Equals the statement's total expenses. Up is bad.
- **Profit** tile: revenue less expenses. Equals the statement's net profit. A loss shows in the danger tone.
- **Cash** tile: the balance of the cash accounts at the end of the period, chosen by the company's cash rule (`cash.accounts`: flagged, named or auto, see `cash-accounts.md`). Equals the cash total of `GET /api/reports/balances?asOf=` the period's last day. The badge compares it with the balance at the end of the previous span.
- **Revenue and expenses by month**: grouped bars of the monthly revenue and expense points. Its title opens the profit and loss screen.
- **Profit by month**: a line with an area over a zero line; a month with a loss dips under the line and is marked in the danger tone. Opens profit and loss.
- **Cash balance**: the cash balance at each month end (or at the period's last day for the last month). Opens the balance sheet.
- **Receivables and payables**: the balances at each month end of the control accounts named on customers (receivable accounts, debit less credit) and on suppliers (payable accounts, credit less debit). The last points equal those accounts' lines on the balance sheet for the same day. Opens the balance sheet.
- **Top customers** and **Top items**: posted sales invoices dated in the period, summed before tax, by customer and by item, largest first, five rows. Cancelled invoices are left out. Opens the sales invoices list.

## How they tie

For a period from F to T:

- series revenue total = profit and loss `income.total` for F to T
- series expenses total = profit and loss `expenses.total`
- series profit total = profit and loss `netProfit`
- last cash point = balances route `cash.total` as of T
- last receivables point = the sum of the receivable control accounts' balances as of T, and last payables point the same for payable accounts, sign turned

Checked on a company with 60 sales invoices, 30 purchase invoices, 15 journals and 6 payments over 14 months, for December 1, 2025 to November 27, 2026: revenue 3,074,572, expenses 2,596,268 and profit 478,304 matched the statement; cash 4,123,928, receivables 3,522,435 and payables 1,443,363 matched the balances route.

## The window

Each card is built once at its final size before any figure arrives; a period change redraws the marks inside the same boxes. Each chart is inline SVG in token colors with a title, an `aria-label`, a visually hidden data table, and a readout line under the chart that shows the exact value of the hovered or focused month or row in space kept for it. When a period has nothing posted, the chart says "No posted entries in this period" in the same box.
