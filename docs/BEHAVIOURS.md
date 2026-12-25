# FormLedger behaviors

This file lists the behaviors FormLedger commits to. Each one is an outcome that a person using the app, or a command run against its data, can check. None of them says how the app is built.

FormLedger is a local-first business app and the system of record for a small company. Every sale, purchase, payment and stock movement is a numbered document that posts to shared ledgers for money and stock. Version 1 covers accounts, selling, buying and stock.

How to read an entry:

- The id is stable. A behavior that is dropped keeps its id retired; ids are never reused.
- "v1: matched" means version 1 commits to the behavior and the app does it. "v1: matched in part" names what is missing. "v1: planned, not built" means version 1 commits to it and the app does not do it yet. "v1: not matched" means it is out of scope.
- The phase is the DEV_PLAN phase that delivers it.
- Sources follow the verified-sourcing rule: each key claim names at least two independent approved sources, or carries an explicit single-source note. Source short names are expanded in Sources Used at the end. Where a behavior states a FormLedger design choice (a default, a limit) rather than a general accounting fact, the entry says so; the sources then back the underlying practice, not the choice.
- Worked numbers in this file are FormLedger's own arithmetic on a sourced method.

There are 64 behaviors that version 1 commits to and 9 not-matched items. Of the 64, 48 are matched, 12 are matched in part (B-DOC-06, B-SELL-01, B-SELL-09, B-SELL-11, B-BUY-01, B-BUY-02, B-BUY-07, B-STOCK-07, B-ROLE-01, B-ROLE-03, B-AUDIT-01, B-AUDIT-02) and 4 are planned and not built (B-PERIOD-05, B-SELL-03, B-BUY-04, B-STOCK-09). As to sources, 56 of the 64 rest fully on two or more independent sources, 7 are flagged as single-source, and 1 (B-AUDIT-01) has a two-source main claim with a single-source part.

## 1. Double entry (ledger core)

### B-LEDGER-01 · Every posting balances

Every posted document writes at least one debit line and at least one credit line to the general ledger, and for that document the total of debits equals the total of credits.

v1: matched · Phase 4

[Source: OpenStax, Principles of Accounting Vol. 1, section 3.5 ("The dollar value of the debits must equal the dollar value of the credits"); corroborated by IRS Publication 583 (total debits must equal total credits after posting to the ledger accounts)]

### B-LEDGER-02 · An unbalanced posting is refused

An attempt to post a document whose debits and credits differ is refused with a message that states the difference, and nothing is written to any ledger.

v1: matched · Phase 4

[Source: Frappe ERPNext user manual, Journal Entry ("Total Debit and Total Credit must be equal before submission"); corroborated by OpenStax section 3.5 (an entry whose debits and credits differ puts the equation out of balance)]

### B-LEDGER-03 · The trial balance totals to zero

At any date, the sum of all general ledger debits minus the sum of all credits is exactly zero. Seen as a trial balance, the debit column total equals the credit column total.

v1: matched · Phase 4

[Source: OpenStax section 3.6 (the final debit column total must equal the final credit column total); corroborated by IRS Publication 583]

### B-LEDGER-04 · The accounting equation holds

At any date, total assets equal total liabilities plus total equity, where equity includes profit or loss not yet closed to retained earnings.

v1: matched · Phase 4

[Source: OpenStax section 2.2 ("Assets equal Liabilities plus Owner's Equity"); also OpenStax section 4.5 (the balance sheet shows the equation balanced)]
Note: This claim is supported by a single source (OpenStax, two sections of one textbook) and could not be independently corroborated in this pass.

### B-LEDGER-05 · Control accounts agree with party balances

At any date, the balance of the receivables account equals the sum of all customer balances, and the balance of the payables account equals the sum of all supplier balances.

v1: matched · Phase 4

[Source: OpenStax section 7.4 (the receivables subsidiary ledger total must agree with the receivables general ledger account); corroborated by Microsoft Dynamics 365 Business Central help, Aged Accounts Payable report (used to reconcile the vendor subledger against the payables accounts in the general ledger)]

### B-LEDGER-06 · Manual journal entries

A user with posting rights can make a journal entry that names accounts, debits and credits directly. It follows the same draft, post and cancel life as every other document and must balance before it posts.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry ("A Journal Entry records a balanced debit and credit directly in the General Ledger"); corroborated by OpenStax section 3.5 (the journal is the first place information enters the accounting system)]

## 2. Document life (ledger core)

### B-DOC-01 · Three states

Every document is in exactly one state: draft, posted or cancelled. A new document starts as a draft. A cancelled document stays visible with its state shown and a link to the entries that reversed it.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry (save as draft, submit to post, cancel); corroborated by Business Central help, Correct or cancel unpaid sales invoices (a cancelled posted invoice is marked Canceled and links to its corrective credit memo)]

### B-DOC-02 · Only posted documents touch the ledgers

Saving a draft writes nothing to the money or stock ledger, and drafts appear in no financial or stock report. Posting writes all of the document's ledger lines at once, dated with the document's posting date.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry ("Submission posts the debit and credit to the General Ledger"; a draft does not affect it) and Accounts Receivable (draft invoices are excluded because they have not posted ledger entries); corroborated by Business Central help, Sell products (posting the order creates the item and customer ledger entries)]

### B-DOC-03 · A posted document is not edited

No user, whatever their role, can change the lines, amounts, accounts, party or date of a posted document. The only way to change its effect is to cancel it, and optionally amend.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry ("Do not edit a submitted posting"); corroborated by Business Central help, Correct or cancel unpaid sales invoices (a posted invoice is corrected by a cancelling or corrective document, not by editing it)]

### B-DOC-04 · A posted document is not deleted

A posted or cancelled document cannot be deleted. Its number, its ledger lines and its reversal stay in the books.

v1: matched · Phase 4

[Source: Business Central help, Create number series (financial transactions must follow "an unbroken sequence with no deleted numbers" for audit); corroborated by IRS Rev. Proc. 98-25 section 5 (retained records must reconcile with the books and identify the underlying source documents)]

### B-DOC-05 · Cancelling writes reversing entries

Cancelling a posted document writes new ledger lines that exactly reverse its original lines, in both the money ledger and the stock ledger. The original lines remain. The net effect of the document and its reversal on every account and every item is zero.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry ("Cancellation reverses the submitted document"); corroborated by Business Central help, Correct or cancel unpaid sales invoices (the credit memo reverses the general ledger and inventory ledger entries and is left for the audit trail)]

### B-DOC-06 · Amending makes a new linked document

Amending a cancelled document creates a new draft with the same content and a reference to the document it amends. The original stays cancelled. The amended document gets its own new number when it is created.

v1: matched in part · Phase 4 · quotes, sales orders and purchase orders can be amended ([quotes and orders](selling/quotes-orders.md)), and the number comes when the amendment is confirmed. Not built: amending a cancelled invoice, payment, receipt, delivery note or journal entry

[Source: Frappe ERPNext, Journal Entry (correct a submitted entry through the permitted cancellation and amendment process); corroborated by Business Central help, Correct or cancel unpaid sales invoices (correcting creates a new invoice with the same information and marks the original Canceled)]

### B-DOC-07 · Numbering from a series

Each document type draws its number from its own series, made of a fixed prefix and a counter (for example SINV-00001). Numbers within a series are consecutive.

v1: matched · Phase 4

[Source: Business Central help, Create number series ("Number series are consecutive"; one code per document type); corroborated by Frappe ERPNext, Naming Series (a prefix with a padded counter, for example PO-1503-WN-00001)]

### B-DOC-08 · Numbers are never reused

A number, once given, is never given again in the same series, including after the document is cancelled. A posted series has no gaps.

v1: matched · Phase 4

[Source: Business Central help, Create number series (gaps are not allowed by default; an unbroken sequence with no deleted numbers)]
Note: This claim is supported by a single source and could not be independently corroborated.

### B-DOC-09 · A document others depend on cannot be cancelled

Cancelling a document is refused while a later posted document depends on it (for example, an invoice with a payment allocated to it, or a delivery an invoice was made from). The message names the dependent document. Cancelling the dependent document first makes the cancel possible.

v1: matched · Phase 4

[Source: Frappe ERPNext, Journal Entry (cancellation and amendment are subject to linked documents); corroborated by Business Central help, Correct or cancel unpaid sales invoices (a paid or partly paid invoice cannot be cancelled from the invoice itself)]

### B-DOC-10 · Numbers stay unique with several users

When several users post documents of the same type at the same time, each document still gets a distinct number from the series and the series stays without gaps.

v1: matched · Phase 11

[Source: Business Central help, Create number series (consecutive, unbroken series)]
Note: This claim is supported by a single source and could not be independently corroborated. The concurrency part is a FormLedger design commitment.

## 3. Periods (ledger core)

### B-PERIOD-01 · Fiscal years and periods

The company defines fiscal years by start and end date, normally twelve consecutive months, each divided into periods. A document cannot be posted on a date that falls outside every defined fiscal year.

v1: matched · Phase 4

[Source: IRS Publication 583 (a tax year is usually 12 consecutive months; a fiscal year ends on the last day of any month except December); corroborated by Frappe ERPNext, Fiscal Year ("A transaction cannot be posted outside a valid Fiscal Year")]

### B-PERIOD-02 · A closed period refuses postings

When a period is closed or locked, any attempt to post a document dated inside it is refused, and the message names the period. Nothing is written.

v1: matched · Phase 4

[Source: Frappe ERPNext, Accounting Period (creation of a selected document type dated in the closed range is blocked); corroborated by Business Central help, Specify posting periods (Allow Posting From and Allow Posting To set when users can post to the general ledger)]

### B-PERIOD-03 · A closed period also refuses cancel and amend

Cancelling or amending a document dated inside a closed period is refused in the same way, so the closed period's figures cannot change.

v1: matched · Phase 4

[Source: Frappe ERPNext, Accounting Period (blocks "creation, amendment, or cancellation" in the closed range)]
Note: This claim is supported by a single source and could not be independently corroborated.

### B-PERIOD-04 · Only an authorised role opens or closes a period

Closing, locking and reopening a period are actions limited to a role that holds that right, and each one is recorded in the audit trail.

v1: matched · Phase 4

[Source: Business Central help, Specify posting periods (posting periods can be set per user, so only certain people can post when a period is closing); corroborated by Frappe ERPNext, Accounting Period (period restrictions are strict and exemption roles may not override them)]

### B-PERIOD-05 · Year-end closing moves profit to equity

Closing a fiscal year writes a balanced closing entry that brings every income and expense account to zero for the new year and moves the net profit or loss into an equity account. The balance sheet totals do not change.

v1: planned, not built · Phase 4 · see [fiscal years and periods](ledger/periods.md); until then the balance sheet shows the result as its own line ([statements](ledger/statements.md))

[Source: OpenStax section 2.2 (net income or loss becomes owner's capital); corroborated by Frappe ERPNext, Accounting Period (a Period Closing Voucher handles profit and loss)]

## 4. Money (ledger core)

### B-MONEY-01 · Every amount has a currency code

Every amount on a document and on a ledger line carries a three-letter ISO 4217 currency code.

v1: matched · Phase 4

[Source: ISO, ISO 4217 Currency codes (three-letter alphabetic codes); corroborated by Business Central help, Set up invoice rounding (rounding rules are set per currency on the currency card)]

### B-MONEY-02 · Amounts are whole minor units

Every stored amount is a whole number of the currency's minor unit (for example cents for USD). No ledger line holds a fraction of a minor unit, so ledger sums are exact. Display converts to the major unit using the currency's number of decimal places.

v1: matched · Phase 4

[Source: ISO 4217 (the standard records each currency's minor unit, dividing into 100 or 1000); corroborated by Frappe ERPNext, Invoice rounding issue (set Smallest Currency Fraction Value, such as 0.01 for a one-cent currency)]
Storing integers is a FormLedger design choice; the sources back the minor unit as the smallest amount.

### B-MONEY-03 · Rounding happens at document level

Each line amount is rounded once to the minor unit. The document total is the sum of the rounded lines. If a rounded total is used, the difference is posted on its own line to a rounding account, so the posting still balances and the posted total equals the total shown on the document.

v1: matched · Phase 4

[Source: Business Central help, Set up invoice rounding ("an extra line is added with the rounding amount and posted with the other invoice lines"); corroborated by Frappe ERPNext, Invoice rounding issue (rounded total and currency precision settings decide the result)]

## 5. Selling chain

### B-SELL-01 · Each selling document is made from the one before

A sales order can be made from a quote, a delivery from a sales order, a sales invoice from a sales order or a delivery, and a payment received from an invoice. Each made document records the document it came from, and the source shows what has been made from it.

v1: matched in part · Phase 5 · not built: a sales invoice made from a delivery; it is made from the order ([sales invoices](selling/invoices.md))

[Source: Business Central help, Make sales quotes (the order or invoice shows the ID of the quote it was made from); corroborated by Frappe ERPNext, Sales Invoice (create the invoice from a submitted sales order or a delivery note)]

### B-SELL-02 · A delivery takes stock out

Posting a delivery writes one stock ledger entry per item and warehouse, reducing the quantity on hand by the delivered quantity.

v1: matched · Phase 5

[Source: Frappe ERPNext, Delivery Note ("a Stock Ledger Entry is made for each Item and stock is updated"); corroborated by Business Central help, Sell products (posting the shipment creates item ledger entries)]

### B-SELL-03 · Partial delivery

A sales order can be delivered in parts. The order shows the delivered quantity per line and stays open until every line is fully delivered or closed.

v1: planned, not built · Phase 5 · a delivery note covers its order in full ([delivery notes](stock/delivery.md))

[Source: Business Central help, Sell products (Qty. to Ship for part of the order quantity); corroborated by Frappe ERPNext, Delivery Note (unshipped items carry over from the order)]

### B-SELL-04 · A delivery posts cost of goods sold

Posting a delivery credits the stock account and debits cost of goods sold with the stock value of the goods delivered, at the valuation in force at that moment.

v1: matched · Phase 5

[Source: Frappe ERPNext, Perpetual Inventory (the stock account and cost of goods sold are affected by the valuation amount on delivery); corroborated by Business Central help, Reconciliation with the general ledger (inventory decreases post to the inventory account with a balancing income statement account)]

### B-SELL-05 · Invoices cannot bill more than was ordered

A sales invoice made from an order cannot bill a quantity greater than the quantity ordered minus the quantity already invoiced. The order shows how much of it has been billed.

v1: matched · Phase 5

[Source: Frappe ERPNext, Sales Invoice (bill only the lines that are ready; the order's billed percentage updates); corroborated by Business Central help, Sell products (the quantity to invoice is limited by what has been shipped)]

### B-SELL-06 · A sales invoice posts the receivable

Posting a sales invoice debits the customer's receivable with the grand total, credits income with the net line amounts and credits each tax account with its tax. An invoice made from a delivery does not move stock a second time.

v1: matched · Phase 5

[Source: Frappe ERPNext, Sales Invoice (receivable debited with Grand Total, income and tax accounts credited; leave Update Stock off when made from a delivery note); corroborated by Business Central help, Sell products (posting the invoice creates customer ledger entries)]

### B-SELL-07 · Payment received reduces what the customer owes

Posting a payment received debits the bank or cash account, credits the customer's receivable and lowers the outstanding amount of each invoice it is allocated to.

v1: matched · Phase 5

[Source: Frappe ERPNext, Payment Entry (receive debits bank or cash and credits receivables, reducing the outstanding amount); corroborated by Business Central help, Reconcile customer payments manually (a payment is applied to close open entries)]

### B-SELL-08 · One payment can settle several invoices

A single payment can be allocated across several invoices of the same customer. The total allocated can be less than or equal to the payment but never more.

v1: matched · Phase 5

[Source: Frappe ERPNext, Payment Entry ("One Payment Entry can settle several invoices"; allocation "cannot exceed the available amount"); corroborated by Business Central help, Reconcile customer payments manually (Amount to Apply per entry across several entries)]

### B-SELL-09 · Partial payment

An invoice that has received some but not all of its total shows the status partly paid and the remaining outstanding amount. It shows paid when the outstanding amount reaches zero.

v1: matched in part · Phase 5 · the outstanding amount is kept and shown ([sales invoices](selling/invoices.md)). Not built: the words partly paid and paid; such an invoice shows as posted

[Source: Frappe ERPNext, Sales Invoice (Partly Paid until the outstanding amount is cleared, then Paid); corroborated by Business Central help, Reconcile customer payments manually (partial payments can be applied; fully applied entries are closed)]

### B-SELL-10 · Unallocated money stays with the customer

Any part of a payment not allocated to an invoice stays on the customer's account as an unallocated credit that can be allocated to a later invoice.

v1: matched · Phase 5

[Source: Frappe ERPNext, Payment Entry (the remainder is kept as an unallocated advance for that customer)]
Note: This claim is supported by a single source and could not be independently corroborated.

### B-SELL-11 · Receivables ageing

The receivables ageing report shows, as of a chosen date, each customer's outstanding amounts grouped into age buckets of a chosen length, aged by due date or by posting date as the user chooses.

v1: matched in part · Phase 5 · not built: choosing the length of the buckets; they are fixed at 30 days ([receivables](selling/receivables.md))

[Source: Frappe ERPNext, Accounts Receivable (outstanding grouped by a configured number of days; ageing based on Due Date or Posting Date); corroborated by OpenStax section 9.2 (receivables organised into categories by length of time outstanding)]

## 6. Buying chain

### B-BUY-01 · Each buying document is made from the one before

A goods receipt can be made from a purchase order, a purchase invoice from a goods receipt or a purchase order, and a payment made from a purchase invoice. Each made document records its source.

v1: matched in part · Phase 6 · not built: a purchase invoice made from a goods receipt; it is made from the order ([purchase invoices](buying/invoices.md))

[Source: Frappe ERPNext, Purchase Receipt (a receipt is made from a submitted purchase order; a purchase invoice is made from the receipt); corroborated by Business Central help, Record purchases (a purchase order is posted as a receipt and an invoice)]

### B-BUY-02 · A goods receipt brings stock in

Posting a goods receipt writes stock ledger entries that raise the quantity on hand in the receiving warehouse. A purchase order can be received in parts and shows the received quantity per line.

v1: matched in part · Phase 6 · not built: receiving an order in parts; a goods receipt covers its order in full ([orders and receipts](buying/orders-receipts.md))

[Source: Frappe ERPNext, Purchase Receipt (a Stock Ledger Entry for the accepted quantity in the accepted warehouse); corroborated by Business Central help, Record purchases (Qty. to Receive and Qty. Received for partial receipts)]

### B-BUY-03 · A goods receipt posts stock value

Posting a goods receipt debits the warehouse's stock account and credits a stock-received-not-billed account with the value received.

v1: matched · Phase 6

[Source: Frappe ERPNext, Perpetual Inventory (store accounts debited, Stock Received But Not Billed credited); corroborated by Business Central help, Reconciliation with the general ledger (inventory value changes post to the inventory account in the balance sheet)]

### B-BUY-04 · Invoices cannot bill more than was received

A purchase invoice made from a purchase order cannot bill goods that have not been received on that order.

v1: planned, not built · Phase 6 · an invoice may be posted before the receipt ([purchase invoices](buying/invoices.md))

[Source: Business Central help, Record purchases ("before you can invoice, you must record a receipt"); corroborated by Frappe ERPNext, Purchase Receipt (the purchase invoice is made from the receipt)]

### B-BUY-05 · A purchase invoice posts the payable

Posting a purchase invoice clears the stock-received-not-billed amount for the goods it bills and credits the supplier's payable.

v1: matched · Phase 6

[Source: Frappe ERPNext, Purchase Receipt (the later Purchase Invoice clears Stock Received But Not Billed and creates the supplier payable); corroborated by Business Central help, Record purchases (a G/L entry is created in the relevant payables account and a vendor ledger entry is created)]

### B-BUY-06 · Payment made reduces what is owed

Posting a payment made debits the supplier's payable, credits the bank or cash account and lowers the outstanding amount of each purchase invoice it is allocated to, with the same allocation rules as B-SELL-08 and B-SELL-09.

v1: matched · Phase 6

[Source: Frappe ERPNext, Payment Entry (pay debits payables and credits bank or cash); corroborated by Business Central help, Record purchases (posting the invoice activates payment to the vendor according to the payment terms)]

### B-BUY-07 · Payables ageing

The payables ageing report shows, as of a chosen date, each supplier's outstanding amounts grouped into age buckets of a chosen length.

v1: matched in part · Phase 6 · not built: choosing the length of the buckets; they are fixed at 30 days ([payables](buying/payables.md))

[Source: Business Central help, Aged Accounts Payable report (periods of equal length as of a specified date; outstanding balance per period); corroborated by Frappe ERPNext, Accounts Receivable (the same report family; "Accounts Receivable and Accounts Payable are built from the Payment Ledger")]

## 7. Stock

### B-STOCK-01 · Stock is kept per item and warehouse

The company defines warehouses. Every stock movement names an item, a warehouse, a quantity and a value, and on-hand quantity is known per item per warehouse.

v1: matched · Phase 6

[Source: Frappe ERPNext, Stock Ledger (entries name the item and warehouse, for example Chair into Stores) and Perpetual Inventory (each warehouse can have its own stock account); corroborated by Business Central help, Costing methods (average cost can be calculated per item or per item and location)]

### B-STOCK-02 · A stock ledger with running balances

The stock ledger is a dated list of entries, each showing the quantity change, the value change, and the balance quantity, balance value and valuation rate after it. Entries are only added, never changed.

v1: matched · Phase 6

[Source: Frappe ERPNext, Stock Ledger (entries show the valuation rate and balance value); corroborated by Business Central help, Costing methods (application keeps track of the remaining quantity)]

### B-STOCK-03 · Only posted stock documents write stock entries

Stock ledger entries come only from posted deliveries, goods receipts and stock adjustments, and from the reversal of those documents.

v1: matched · Phase 6

[Source: Frappe ERPNext, Stock Ledger (entries are generated from delivery notes, purchase receipts, stock entries and stock reconciliation); corroborated by Business Central help, Sell products and Record purchases (posting creates item ledger entries)]

### B-STOCK-04 · Moving average valuation

Each item is valued by moving average. Every receipt recalculates the valuation rate as (value on hand before plus value received) divided by (quantity on hand before plus quantity received). Every issue is valued at the current rate and does not change the rate.

v1: matched · Phase 6

[Source: Frappe ERPNext, Calculation of valuation rate in FIFO and moving average (the value is recalculated every time an item is acquired); corroborated by Business Central help, Costing methods (unit cost is the average unit cost at each point after a purchase) and OpenStax section 10.2 (averages the cost of all units on hand every time an addition is made)]

### B-STOCK-05 · Moving average worked example

For one item in one warehouse, starting empty, amounts in USD:

1. Receive 10 units at 100.00. On hand: 10 units, value 1,000.00, rate 100.00.
2. Receive 20 units at 120.00, value 2,400.00. On hand: 30 units, value 3,400.00, rate 3,400.00 / 30 = 113.33 (113.333... before rounding).
3. Deliver 15 units. Issue value is 15 / 30 of 3,400.00 = 1,700.00. On hand: 15 units, value 1,700.00, rate still 113.33.

A command that replays these three documents must show exactly these balances, and the delivery must post 1,700.00 to cost of goods sold. The issue value is taken as a share of the value on hand, rounded once to the cent, so the stock value never drifts from the sum of its entries.

v1: matched · Phase 6

[Source: Frappe ERPNext, Calculation of valuation rate in FIFO and moving average (the same figures: ((10 * 100) + (20 * 120)) / 30 = 113.33 and 15 * 113.33 = 1700); corroborated by Business Central help, Costing methods (average example with outbound entries valued at the average)]
The rounding rule in the last sentence is a FormLedger design choice.

### B-STOCK-06 · Stock value in the general ledger equals the stock ledger

At any date, the balance of the stock accounts in the general ledger equals the total value in the stock ledger, for the whole company and for each warehouse that has its own stock account.

v1: matched · Phase 6

[Source: Frappe ERPNext, Purchase Receipt ("keeps the warehouse value in sync with the General Ledger"); corroborated by Business Central help, Reconciliation with the general ledger (inventory values post to the inventory account automatically every time an inventory transaction is posted)]

### B-STOCK-07 · Negative stock is refused by default

A posting that would take an item's on-hand quantity in a warehouse below zero is refused, and the message names the item, the warehouse and the shortfall. An administrator can allow negative stock for a named item; it is off by default.

v1: matched in part · Phase 6 · not built: allowing it for one item; the setting is one switch for the company ([stock ledger](stock/ledger.md))

[Source: Business Central help (Dynamics NAV 2013 R2), Prevent Negative Inventory field ("Specifies if you can post transactions that will bring inventory levels below zero"); corroborated by Frappe ERPNext, Stock Settings (Allow Negative Stock can be set globally or per item)]
The sources show that both refusing and allowing are recognized settings. Refusing by default is a FormLedger design choice.

### B-STOCK-08 · Cancelling a stock document reverses stock

Cancelling a posted delivery or goods receipt writes reversing stock ledger entries and reversing stock value entries in the general ledger. The cancel is refused if the reversal would take on-hand stock below zero while negative stock is not allowed.

v1: matched · Phase 6

[Source: Business Central help, Correct or cancel unpaid sales invoices (the credit memo applies to all general ledger and inventory ledger entries of the original); corroborated by Frappe ERPNext, Journal Entry (cancellation reverses the submitted document)]

### B-STOCK-09 · Stock adjustment

A stock adjustment document sets a counted quantity for an item in a warehouse. Posting it writes the stock ledger difference and a balancing general ledger entry, so B-STOCK-06 still holds.

v1: planned, not built · Phase 6 · stock moves only through goods receipts and delivery notes ([stock ledger](stock/ledger.md))

[Source: Frappe ERPNext, Stock Ledger (Stock Reconciliation generates stock ledger entries); corroborated by Business Central help, Reconciliation with the general ledger (negative adjustments are recorded in item ledger and value entries and posted to the inventory accounts)]

## 8. Roles and audit

### B-ROLE-01 · Users act through roles

Every user holds one or more roles, and a user may do exactly what the union of their roles allows. A user with no role can do nothing.

v1: matched in part · Phase 3 · not built: several roles for one user; each user has exactly one ([roles](ROLES.md))

[Source: Frappe ERPNext, Role based permissions (a user can hold several roles at once); corroborated by Business Central help, Assign permissions (all users must be assigned one or more permission sets before they can access the system)]

### B-ROLE-02 · A viewer only views

A user whose only role is viewer can open documents, ledgers and reports but cannot create, edit, post, cancel or amend anything. Each refused action leaves the data unchanged.

v1: matched · Phase 3

[Source: Business Central help, Assign permissions (read, insert, modify, delete and execute are granted separately); corroborated by Frappe ERPNext, Role based permissions (read, write and create are separate rights)]

### B-ROLE-03 · Drafting and posting are separate rights

A clerk role can create and edit drafts but cannot post, cancel or amend. A poster role can post, cancel and amend. Opening or closing periods and managing users are further separate rights.

v1: matched in part · Phase 3 · quotes and orders carry no ledger lines, so a drafting role may also confirm, cancel and amend them. Not built: a separate right for periods; locking and unlocking goes with posting to the ledger ([roles](ROLES.md))

[Source: Frappe ERPNext, Role based permissions (permissions apply at creation, saving, submission, cancellation and amendment, and submit and cancel are granted to some roles only); corroborated by Business Central help, Assign permissions (insert and modify can be limited to indirect use through posting)]

### B-AUDIT-01 · Every action is recorded

Every create, edit, post, cancel and amend, and every change to roles, periods and settings, is recorded with the user, the date and time, the document or record, the action, and for edits the old and new values. Audit records can be read by permitted roles but cannot be edited or deleted by anyone.

v1: matched in part · Phase 3 · not built: the old values of an edited draft; its row holds the new totals ([roles](ROLES.md)). Edits of customers, suppliers, items, tax rates, warehouses, accounts and settings do keep both

[Source: Business Central help, Change log (User ID, Date and Time, Old Value, New Value, Type of Change); corroborated by Frappe ERPNext, Document Versioning (the changes made, the time of change and the person responsible)]
The rule that audit records cannot be edited or deleted is a FormLedger design commitment; the single-source note below applies to it.
Note: That part is supported by a single source (IRS Rev. Proc. 98-25, which requires records that keep an audit trail) and could not be independently corroborated.

### B-AUDIT-02 · Every ledger line traces to its document

From any money or stock ledger line a user can open the document that wrote it, and from any posted document a user can list every ledger line it wrote, including reversal lines.

v1: matched in part · Phase 3 · a stock move names its document, a document names its journal entry, and the entry's memo names the document's number ([sales invoices](selling/invoices.md)). Not built: opening the document from a ledger line in the window

[Source: IRS Rev. Proc. 98-25 section 5 (records must carry enough transaction-level detail that the underlying source documents can be identified); corroborated by Business Central help, Correct or cancel unpaid sales invoices (the corrective document is kept for the audit trail and linked from the original)]

## 9. Reports

### B-REPORT-01 · Trial balance

The trial balance lists, as of a date, every account with a nonzero balance. Its debit total equals its credit total (B-LEDGER-03), and each account's figure equals that account's closing balance in the general ledger report for the same date.

v1: matched · Phase 7

[Source: OpenStax section 3.6 ("a list of all accounts in the general ledger that have nonzero balances"); corroborated by IRS Publication 583 (total debits must equal total credits after posting to the ledger)]

### B-REPORT-02 · General ledger

The general ledger report lists, for each account and date range, every posted line in date order with document reference and a running balance. The opening balance plus the lines equals the closing balance.

v1: matched · Phase 7

[Source: OpenStax section 3.5 (posting transfers data from the journal to the general ledger, where running balances are kept); corroborated by IRS Publication 583 (a ledger holds the totals from the journals, organised by account)]

### B-REPORT-03 · Profit and loss

The profit and loss report shows, for a date range, income and expense accounts and the net profit or loss as income minus expenses. Its net figure equals the change in undistributed profit in the balance sheet over the same range.

v1: matched · Phase 7

[Source: OpenStax section 4.5 (an income statement shows performance for a period; total expenses are subtracted from total revenues to get net income)]
Note: This claim is supported by a single source and could not be independently corroborated.

### B-REPORT-04 · Balance sheet

The balance sheet shows, as of a date, assets, liabilities and equity. Total assets equal total liabilities plus equity, with the current fiscal year's profit to date shown in equity and equal to the profit and loss report for the year to that date.

v1: matched · Phase 7

[Source: OpenStax section 4.5 (the balance sheet lists what is owned and owed on a specific date and shows the accounting equation balanced); also OpenStax section 2.2]
Note: This claim is supported by a single source (one textbook) and could not be independently corroborated.

### B-REPORT-05 · Receivables ageing reconciles

The receivables ageing total, as of a date, equals the receivables account balance in the general ledger as of the same date.

v1: matched · Phase 8

[Source: OpenStax section 7.4 (the receivables subsidiary ledger total must agree with the general ledger account); corroborated by Frappe ERPNext, Accounts Receivable (compare on the same report date and currency when the report and ledger differ)]

### B-REPORT-06 · Payables ageing reconciles

The payables ageing total, as of a date, equals the payables account balance in the general ledger as of the same date.

v1: matched · Phase 8

[Source: Business Central help, Aged Accounts Payable report (used to reconcile the vendor subledger against the payables accounts in the general ledger); corroborated by OpenStax section 7.4 (the same rule stated for receivables)]

### B-REPORT-07 · Stock balance reconciles

The stock balance report shows, as of a date, quantity and value per item per warehouse. Its total value equals the stock ledger total (B-STOCK-02) and the stock accounts in the general ledger (B-STOCK-06) as of the same date.

v1: matched · Phase 8

[Source: Frappe ERPNext, Quick Stock Balance (current stock balance quantity and value of an item in a specified warehouse on a specified date); corroborated by Business Central help, Reconciliation with the general ledger (inventory ledger reconciled to the inventory accounts)]

### B-REPORT-08 · Reports agree with one another

On the same data and date, the figures that appear in more than one report are identical: trial balance against general ledger, profit and loss against balance sheet, ageing against control accounts, stock balance against stock accounts. A command can run all of these checks and report each pair as equal or not.

v1: matched · Phase 8

[Source: OpenStax section 7.4 (if the numbers did not match, the error must be found and fixed); corroborated by IRS Rev. Proc. 98-25 section 5 (records must reconcile with the books)]

## 10. Not matched in v1

These are out of scope for version 1. FormLedger makes no claim about them, and no screen, command or document type for them exists.

- B-OUT-01 · Manufacturing (bills of materials, work orders). v1: not matched.
- B-OUT-02 · Payroll. v1: not matched.
- B-OUT-03 · Human resources records. v1: not matched.
- B-OUT-04 · Point of sale. v1: not matched.
- B-OUT-05 · Fixed asset depreciation. v1: not matched.
- B-OUT-06 · Project costing. v1: not matched.
- B-OUT-07 · Country tax packs (statutory tax rules and returns). v1: not matched.
- B-OUT-08 · Bank feeds. v1: not matched.
- B-OUT-09 · Multi-company consolidation. v1: not matched.

These items are scope decisions, not factual claims, and carry no sources.

## Single-source behaviors

B-LEDGER-04, B-DOC-08, B-DOC-10, B-PERIOD-03, B-SELL-10, B-AUDIT-01 (the cannot-edit part only), B-REPORT-03, B-REPORT-04. Further, these entries rest on two sources for the practice but on a FormLedger design choice for one detail: B-MONEY-02 (integer storage), B-STOCK-05 (rounding rule), B-STOCK-07 (refuse by default), B-DOC-10 (concurrency), B-AUDIT-01 (immutability).

## Sources Used

Textbook (Rice University, OpenStax, Principles of Accounting, Volume 1: Financial Accounting):

- Section 2.2, accounting equation: https://openstax.org/books/principles-financial-accounting/pages/2-2-define-explain-and-provide-examples-of-current-and-noncurrent-assets-current-and-noncurrent-liabilities-equity-revenues-and-expenses
- Section 3.5, journal entries and posting: https://openstax.org/books/principles-financial-accounting/pages/3-5-use-journal-entries-to-record-transactions-and-post-to-t-accounts
- Section 3.6, trial balance: https://openstax.org/books/principles-financial-accounting/pages/3-6-prepare-a-trial-balance
- Section 4.5, financial statements: https://openstax.org/books/principles-financial-accounting/pages/4-5-prepare-financial-statements-using-the-adjusted-trial-balance
- Section 7.4, subsidiary ledgers: https://openstax.org/books/principles-financial-accounting/pages/7-4-prepare-a-subsidiary-ledger
- Section 9.2, receivables ageing: https://openstax.org/books/principles-financial-accounting/pages/9-2-account-for-uncollectible-accounts-using-the-balance-sheet-and-income-statement-approaches
- Section 10.2, weighted average cost: https://openstax.org/books/principles-financial-accounting/pages/10-2-calculate-the-cost-of-goods-sold-and-ending-inventory-using-the-periodic-method

Government and standards bodies:

- IRS Publication 583, Starting a Business and Keeping Records: https://www.irs.gov/publications/p583
- IRS Rev. Proc. 98-25, records kept in automated systems: https://www.irs.gov/node/4437
- ISO, ISO 4217 Currency codes: https://www.iso.org/iso-4217-currency-codes.html

Official user documentation, Frappe ERPNext user manual (docs.frappe.io):

- Journal Entry: https://docs.frappe.io/erpnext/user/manual/en/journal-entry
- Accounting Period: https://docs.frappe.io/erpnext/user/manual/en/accounting-period
- Fiscal Year: https://docs.frappe.io/erpnext/user/manual/en/fiscal-year
- Naming Series: https://docs.frappe.io/erpnext/user/manual/en/naming-series
- Sales Invoice: https://docs.frappe.io/erpnext/user/manual/en/sales-invoice
- Delivery Note: https://docs.frappe.io/erpnext/user/manual/en/delivery-note
- Payment Entry: https://docs.frappe.io/erpnext/user/manual/en/payment-entry
- Accounts Receivable: https://docs.frappe.io/erpnext/user/manual/en/accounts-receivable
- Purchase Receipt: https://docs.frappe.io/erpnext/user/manual/en/purchase-receipt
- Stock Ledger: https://docs.frappe.io/erpnext/user/manual/en/stock-ledger
- Perpetual Inventory: https://docs.frappe.io/erpnext/user/manual/en/perpetual-inventory
- Valuation rate, FIFO and moving average: https://docs.frappe.io/erpnext/user/manual/en/calculation-of-valuation-rate-in-fifo-and-moving-average
- Stock Settings: https://docs.frappe.io/erpnext/user/manual/en/stock-settings
- Quick Stock Balance: https://docs.frappe.io/erpnext/user/manual/en/stock-balance
- Role based permissions: https://docs.frappe.io/erpnext/user/manual/en/role-based-permissions
- Document Versioning: https://docs.frappe.io/erpnext/user/manual/en/document-versioning
- Invoice rounding issue: https://docs.frappe.io/erpnext/invoice-rounding-issue

Official user documentation, Microsoft Dynamics 365 Business Central help (learn.microsoft.com):

- Make sales quotes: https://learn.microsoft.com/en-us/dynamics365/business-central/sales-how-make-offers
- Sell products: https://learn.microsoft.com/en-us/dynamics365/business-central/sales-how-sell-products
- Record purchases: https://learn.microsoft.com/en-us/dynamics365/business-central/purchasing-how-record-purchases
- Create number series: https://learn.microsoft.com/en-us/dynamics365/business-central/ui-create-number-series
- Specify posting periods: https://learn.microsoft.com/en-us/dynamics365/business-central/finance-how-specify-posting-periods
- Costing methods: https://learn.microsoft.com/en-us/dynamics365/business-central/design-details-costing-methods
- Reconciliation with the general ledger: https://learn.microsoft.com/en-us/dynamics365/business-central/design-details-reconciliation-with-the-general-ledger
- Change log: https://learn.microsoft.com/en-us/dynamics365/business-central/across-log-changes
- Reconcile customer payments manually: https://learn.microsoft.com/en-us/dynamics365/business-central/receivables-how-apply-sales-transactions-manually
- Correct or cancel unpaid sales invoices: https://learn.microsoft.com/en-us/dynamics365/business-central/sales-how-correct-cancel-sales-invoice
- Assign permissions: https://learn.microsoft.com/en-us/dynamics365/business-central/ui-define-granular-permissions
- Aged Accounts Payable report: https://learn.microsoft.com/en-us/dynamics365/business-central/reports/report-322
- Set up invoice rounding: https://learn.microsoft.com/en-us/dynamics365/business-central/finance-set-up-invoice-rounding
- Prevent Negative Inventory field (Dynamics NAV 2013 R2): https://learn.microsoft.com/en-us/previous-versions/dynamics-nav-2013-r2/dn414711(v=nav.71)

Independence: OpenStax, the IRS, ISO, Frappe and Microsoft are separate organizations. Two pages from the same organization are counted as one source.
