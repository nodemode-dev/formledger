# Manual: Buying and stock

The buying chain (a purchase order, a goods receipt into a warehouse, a purchase invoice and a payment made) and the stock ledger, valued at one moving average cost per item, with delivery notes that take stock out. Deeper notes: `docs/buying/` and `docs/stock/README.md`.

Before you buy, set up the supplier, the items (with their stock settings when you keep them in stock) and a warehouse (Go > Setup).

## The screens

| Screen | Where | What it lists |
| --- | --- | --- |
| Purchase Orders | Go > Buying > Purchase Orders | Orders to suppliers |
| Goods Receipts | Go > Buying > Goods Receipts | Stock received into a warehouse |
| Purchase Invoices | Go > Buying > Purchase Invoices | Suppliers' bills, draft and posted |
| Payments Made | Go > Buying > Payments Made | Money paid to suppliers |
| Payables Aging | Go > Buying > Payables Aging | What you owe each supplier, by age |
| Delivery Notes | Go > Stock > Delivery Notes | Stock sent to customers |
| Stock Balance | Go > Stock > Stock Balance | What is on hand in each warehouse, its value, and the check against the books |

## Purchase orders and invoices

Purchase orders and purchase invoices use the same form as sales documents (see [[Manual-Selling]]): the supplier, the dates, the supplier's reference, an optional warehouse, and the line grid. **Save draft**, **Confirm** (order) or **Post** (invoice), **Cancel document**, **Amend**, **Print** and **Save as template...** work the same way. A purchase line with no item posts to the purchases account (5100, or the `purchase.expense_account` setting).

From a confirmed purchase order: **Make goods receipt** (asks for the warehouse) and **Make invoice**.

## Goods receipts and delivery notes

A goods receipt is made from a purchase order, and a delivery note from a sales order (**Make delivery note**). Both are shown read-only, with **Post** and **Cancel** (press it twice). Posting a receipt moves stock in at its cost and debits the inventory account; posting a delivery note moves stock out at the moving average cost and posts the cost of what was sold. Goods cannot leave on a day before they came in. A receipt whose goods have since been sold at the average cost may be refused a cancel, because it would leave a wrong value on the item: cancel the later delivery notes first. An item's inventory account can change only while none of it is on hand. Known gap: receipts and delivery notes cannot be edited before posting.

## Record a supplier's bill and pay it

1. **File > New Purchase Invoice**, or Home's New purchase invoice card (Record a supplier's bill).
2. Pick the supplier, add the lines, **Save draft**, then **Post**.
3. **File > Make Payment**, pick the supplier, the amount and the account, allocate it against the open bills, then **Post**.

## Stock value

Stock Balance shows the quantity and value per item and warehouse, and whether the stock value agrees with the inventory accounts in the ledger. Quantities are kept in thousandths and amounts in whole minor units, so nothing is lost to rounding in floats.

## Related

[[User-Manual]] · [[Manual-Selling]] · [[Manual-Ledger-and-Reports]] · [[Documents-and-Flows]]
