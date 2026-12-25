# Profit and loss and the balance sheet

Two statements built from the same journal lines as the trial balance: every line of an entry whose status is `posted` or `cancelled` (a cancelled entry stays counted because its reversal, also posted, cancels it out). Drafts are never counted. Both routes need the right `reports.read`.

## Profit and loss

`GET /api/reports/profit-and-loss?from=YYYY-MM-DD&to=YYYY-MM-DD`

- `to` defaults to today in US Eastern time; `from` defaults to the first of January of the year of `to`. A `from` later than `to` is refused with 400 `bad_range`.
- Lines dated from `from` to `to`, both included, on accounts of type `income` and `expense`, summed per account. An account whose movement in the range nets to zero is left out.
- Income amounts are credit minus debit; expense amounts are debit minus credit, so both are positive in the usual case.
- Answer: `{from, to, income: {type, title, lines: [{accountId, code, name, currency, amount}], total}, expenses: {...}, netProfit}` where `netProfit` is income total minus expenses total. All amounts are integers in minor units.

## Balance sheet

`GET /api/reports/balance-sheet?asOf=YYYY-MM-DD`

- `asOf` defaults to today in US Eastern time. The older spelling `as_of` is still read when `asOf` is not given. All lines dated on or before that day.
- Sections `assets` (debit minus credit), `liabilities` and `equity` (credit minus debit), in the same section shape as above.
- `unclosedResult` is income minus expenses over every line up to `asOf`, the same sum the profit and loss gives from the first entry to `asOf`. `totalEquity` is the equity section total plus `unclosedResult`, and `totalLiabilitiesAndEquity` is liabilities plus `totalEquity`. `balanced` is true when assets equal that sum.

### How the year's result reaches the balance sheet

FormLedger has no year-end closing entry yet: income and expense accounts are never moved to retained earnings by a posting. So the balance sheet carries the result itself. Every income and expense line ever posted up to `asOf` is summed into one line, "Unclosed result", shown inside equity. Since every posted entry balances, assets always equal liabilities plus equity plus that result. When a closing step is added later, the closing entry moves the result into retained earnings (`3200` in the starter chart) and this line falls to the result of the years not yet closed. Nothing in this route has to change for that.

## Accounting source for the layout

The split into a statement of financial position at the end of the period and a statement of profit or loss for the period follows IAS 1 Presentation of Financial Statements, as described on the IFRS Foundation's page for the standard (https://www.ifrs.org/issued-standards/list-of-standards/ias-1-presentation-of-financial-statements/, fetched 2026-11-27). That page lists the two statements as part of a complete set and says profit or loss may be shown alone or with other comprehensive income. It does not list the line items, and FormLedger does not yet split current from non-current items or show other comprehensive income: sections follow the five account types of the chart.

## Command line

- `./formledger cli statement pl [--from D] [--to D] [--currency XXX]`
- `./formledger cli statement bs [--as-of D] [--currency XXX]`

With `--table` every amount is written in its account's own currency; `--currency` only names the one for a statement without rows.

## In the window

Two views in the Ledger group, "Profit and loss" (a From and To date) and "Balance sheet" (an As of date). Each section is a table of fixed height with its totals row; the summary underneath shows the net profit or loss, or the unclosed result, total equity and total liabilities and equity. The dates are kept in the address, so a reload shows the same statement.

## Defaults to confirm

- Currencies are kept apart and never converted (rule 4 of `money.md`). Both routes also answer `totals`, one row per currency with that currency's figures: `{currency, income, expenses, netProfit}` for the profit and loss, `{currency, assets, liabilities, equity, unclosedResult, totalEquity, totalLiabilitiesAndEquity, balanced}` for the balance sheet. With one currency the plain fields (`total`, `netProfit`, `unclosedResult`, `totalEquity`, `totalLiabilitiesAndEquity`) hold the same figures; with more than one they are left out, because no single number would be right. `balanced` is true when every currency balances. In the window each section then has one total row per currency. Every account in the starter chart is in one currency, `USD` unless another is chosen when the chart is loaded.
- In the window, the profit and loss starts on the first day of the fiscal year (from `GET /api/fiscal-years`) that contains the end date, and on the first of January of the end date's year when no fiscal year contains it. The route itself, called without `from`, still uses the first of January.
