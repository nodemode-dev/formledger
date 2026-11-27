# Stock and buying · the pages and a walk from ten units in to four out

Warehouses and a stock ledger valued at one moving average cost per item; the buying chain that brings stock in; delivery notes on the selling side that take it out and post the cost of what was sold. The phase's exit criterion: receiving ten units and delivering four leaves six on hand at the expected value, and the stock value in the ledger equals the stock ledger's total.

## Pages

| Page | What it covers |
| --- | --- |
| [ledger.md](ledger.md) | warehouses, an item's stock settings, the stock ledger and its moves |
| [valuation.md](valuation.md) | the moving average, valuation and the tie to the inventory accounts |
| [delivery.md](delivery.md) | delivery notes: making one from a sales order, posting, cancelling |
| [../buying/suppliers.md](../buying/suppliers.md) | suppliers and their payable accounts |
| [../buying/documents.md](../buying/documents.md) | purchase orders, receipts and invoices as drafts |
| [../buying/payables.md](../buying/payables.md) | supplier balances, statements, ageing, the tie to the ledger |

## A worked walk

Every request carries `Authorization: Bearer fl_...`. Amounts are whole cents and quantities whole thousandths. The figures are from a run on a fresh data folder on 2026-11-27, after `POST /api/accounts/starter` and the fiscal year 2026.

1. A warehouse, an item and its stock settings, a customer.

```
POST /api/warehouses          {"code":"MAIN","name":"Main warehouse"}
POST /api/items               {"code":"W1","name":"Widget","salePrice":1250,"incomeAccount":"4100","currency":"USD","taxRate":""}
PUT  /api/items/{W1}/stock    {"stocked":true,"inventoryAccount":"1300","cogsAccount":"5100","purchasePrice":500}
POST /api/customers           {"code":"ACME","name":"Acme Corp","receivableAccount":"1200"}
```

2. Ten units in at 5.00. The intended path is a purchase order, confirmed, and its goods receipt posted (`POST /api/purchase/docs/{id}/make-receipt`, `POST /api/purchase/receipts/{id}/post`), which moves ten in at 500 and posts debit 1300, credit 2140, 5000. In the recorded run those routes were not yet served, so the ten units came in through `stock.ReceiveIn` and the same entry was posted through `POST /api/journal`. The stock ledger then holds 10 of W1 in MAIN worth 5000.

3. A sales order for four, confirmed; its delivery note made and posted.

```
POST /api/sales/docs                     {"kind":"order","date":"2026-11-20","customer":"ACME","lines":[{"item":"W1","quantityMilli":4000}]}
POST /api/sales/docs/{order}/confirm     -> SO-2026-000001
POST /api/sales/docs/{order}/make-delivery {"warehouse":"MAIN","date":"2026-11-21"}
POST /api/delivery/notes/{note}/post     -> DN-2026-000001, line unitCost 500, value 2000
```

The delivery posts JE-2026-000002: debit 5100 cost of sales 2000, credit 1300 inventory 2000.

4. The exit criterion.

```
GET /api/stock/balances   -> W1 in MAIN qtyMilli 6000
GET /api/stock/valuation  -> W1 qtyMilli 6000, averageCost 500, value 3000; total 3000
GET /api/reports/general-ledger?account=1300 -> closing 3000
GET /api/reports/general-ledger?account=5100 -> closing 2000
GET /api/stock/reconcile  -> ledgerTotal 3000, stockTotal 3000, difference 0, matched true
```

5. Cancelling the delivery note puts the four back at the same value and reverses the entry.

```
POST /api/delivery/notes/{note}/cancel {"date":"2026-11-22"}   -> cancelled, reversal JE-2026-000003
GET /api/stock/balances   -> qtyMilli 10000
GET /api/stock/valuation  -> value 5000
GET /api/stock/reconcile  -> difference 0
```

Before any stock was on hand, posting the same note was refused with `negative_stock` and left nothing behind: no number taken, no move, no entry. Posting it a second time is refused with `not_draft`.
