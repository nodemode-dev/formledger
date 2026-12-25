# Manual: The ledger, reports and dashboards

The chart of accounts, journal entries, fiscal years and period locks, and every report the window shows. Deeper notes: `docs/ledger/` (accounts, journal, posting, periods, reports, statements, dashboards, cash accounts, the command line).

## The rules of the books

- Money is kept as whole minor units (cents) with a currency code, never as a decimal float.
- Every posting balances and is written in one step, or not at all.
- A posted entry is never edited or deleted. Cancelling writes a reversal dated when you cancel, never before the day of what it cancels.
- The entry behind an invoice, payment, goods receipt or delivery note is cancelled with that document, not on its own.
- A locked period refuses postings. A document's date must fall inside a fiscal year.

## The chart of accounts

**Go > Setup > Chart of Accounts** lists the accounts with their Code, Name, Type, Parent and Status. **New** adds one; open a row to change it and **Save**. A group account only gathers others and cannot be posted to. An asset account that is not a group can be marked **Cash or bank account**; Home's Cash and bank figure adds those up (the setting "Cash on Home counts:" with Accounts marked cash or bank, Accounts named cash or bank, or Automatic). A new company has no accounts; **Set up the books** on Home adds a starter chart in the currency you choose, with 1110 Cash on hand and 1120 Bank account flagged.

## Journals, fiscal years and period locks

**Go > Setup > Fiscal Years and Periods** shows a fiscal year with its monthly periods and whether each is Open or Locked. The form at the side adds a year of at most 18 months; its dates cannot be changed afterwards. **Lock** closes the first open period to postings and **Unlock** opens the last locked one again, so the locked months are always one run from the start of the year.

Journal entries (dated sets of debit and credit lines) are kept by the server and reached from the command line and the routes in this version, not from a window screen:

```sh
./formledger cli --help        # accounts, journal, fiscal, report, export, print ...
```

`docs/ledger/cli.md` walks from an empty company to a trial balance. Locking a period and posting or cancelling a journal need the owner or accountant role. Year-end closing is not built yet.

## Reports

**Go > Ledger > All Reports** (or Reports at the foot of the sidebar) opens the list; each is one click:

| Report | Where | What it shows |
| --- | --- | --- |
| Trial Balance | Go > Ledger > Trial Balance | Every account with a balance, its debit or credit as of a day, and whether the books balance ("Balanced") |
| General Ledger | Go > Ledger > General Ledger | Every posting of one account over a range, with a running balance |
| Profit and Loss | Go > Ledger > Profit and Loss | Income less expenses over a range that starts on a fiscal year's first day: Net profit or Net loss |
| Balance Sheet | Go > Ledger > Balance Sheet | Assets, liabilities and equity as of a day |
| Receivables Aging | Go > Selling > Receivables Aging | What each customer owes, by age |
| Payables Aging | Go > Buying > Payables Aging | What you owe each supplier, by age |
| Stock Balance | Go > Stock > Stock Balance | Stock on hand and its value, checked against the books |

Pick the dates and press **Show**. Every report has **Export CSV**. Books with accounts in more than one currency get one total per currency; amounts in different currencies are never added together, and the dashboards count the main currency and name the others.

## Dashboards

**View > Dashboards** or **Go > Dashboards** shows the company's figures for This month, This quarter, This year or Last 12 months (the default): Revenue, Expenses, Profit and Cash tiles, revenue and expenses by month, profit by month, the cash balance, receivables and payables, and the top customers and items. Each figure equals the matching report for the same dates; a chart's title opens that report.

Known gap: amounts are shown with two decimal places for every currency in some screens; the dashboards follow the currency's decimal places.

## Related

[[User-Manual]] · [[Ledger-and-Posting]] · [[Manual-Exports-and-Printing]]
