# The stock ledger

The stock ledger is the list of every movement of stock, one row per item and warehouse, written only when a stock document is posted or cancelled. It lives in `internal/stock` and migration `0014_stock.sql`. Valuation is described in `valuation.md`.

## Tables

- `warehouses` · code, name, active. A warehouse is never deleted. Deactivating it is refused with `warehouse_holds_stock` while any item's quantity in it is not zero.
- `item_stock` · one row per stocked item: `stocked`, the inventory account, the cost of sales account, the purchase price. An item with no row is not stocked and moves nothing.
- `stock_moves` · append-only. Triggers refuse every UPDATE and DELETE; a correction is a reversing move. Each row holds the date, the signed quantity in thousandths (`qty_milli`, never zero), the unit cost, the signed value in minor units, the item's quantity and value after the move, the warehouse's quantity after the move, the document that made it (`source_kind`, `source_id`), the move it reverses if any, who made it and when. `seq` is gapless and gives the order the moves were written in. A move can be reversed at most once (a unique index on `reverses_id`).

## The seam other modules call

Every function runs inside the caller's transaction on the single writer, so the stock move and the journal entry of a document commit together or not at all.

- `ReceiveIn(ctx, tx, Move, actorID) (*Moved, error)` adds stock at `Move.UnitCost`.
- `IssueIn(ctx, tx, Move, actorID) (*Moved, error)` removes stock at the item's moving average; `Move.UnitCost` is ignored and the cost used is answered. Refused with `negative_stock` (naming the item, the warehouse and the shortfall) when the warehouse would go below zero, now or on any day from the move's date on (the message and `data.date` name the first such day), unless `stock.allow_negative` is on.
- `ReverseIn(ctx, tx, moveID, actorID, date) (*Moved, error)` writes the opposite move at the same value. Refused with `already_reversed` or `is_reversal`. Reversing a receipt takes stock out and runs the same negative check, and is refused with `stock_value_left` when it would leave a value on no units or units with a value below zero (see `valuation.md`). An empty date keeps the original's date.
- `IsStocked(ctx, q, itemID)` answers the inventory account id, the cost of sales account id and whether the item is stocked.

`Moved` answers the move id, the quantity, the unit cost and the value, all above zero; the row in the table keeps the sign. Other refusals: `bad_date`, `bad_quantity`, `bad_source`, `bad_actor`, `unknown_item`, `not_stocked`, `unknown_warehouse`, `inactive_warehouse`, `bad_unit_cost`.

## An item's stock settings

`GET/PUT /api/items/{id}/stock` `{stocked?, inventoryAccount?, cogsAccount?, purchasePrice?}`; `{id}` is the item's id or code. The accounts are found by this rule, in order:

1. the account code given in the body;
2. the account the item already has;
3. the account with code `1300` (inventory) or `5100` (cost of sales);
4. the lowest code among accounts whose name contains "inventory" or "cost of".

Every candidate must be active, not a group, in the item's currency, and of the right type: the inventory account an asset account, the cost of sales account an expense account. A wrong type is refused with `bad_inventory_account` or `bad_cogs_account`; when nothing fits, `no_inventory_account` or `no_cost_of_sales_account`. A new row is stocked unless the body says `stocked: false`. Turning `stocked` off is refused with `item_holds_stock` while the item has a quantity on hand, and so is another inventory account while the item has a quantity or a value on hand, because the value would stay behind on the old account. The cost of sales account may change at any time. In books where the account was changed under stock before version 0.20.2, a journal entry between the two inventory accounts puts the value where the item now keeps it.

## Routes

Reads need `reports.read`; every change needs `stock.post` and records an audit row (`warehouse.create`, `warehouse.update`, `item.stock`, `stock.settings`).

- `GET /api/warehouses`, `POST /api/warehouses` `{code,name}`, `PATCH /api/warehouses/{id}` `{name?,active?}`
- `GET /api/stock/balances?warehouse=&item=&asOf=` · quantity per item and warehouse on a day (default today, US Eastern)
- `GET /api/stock/moves?item=&warehouse=&from=&to=&limit=&cursor=` · the moves in `seq` order, `nextCursor` when there are more
- `GET /api/stock/valuation?asOf=` · per item: quantity, average cost, value; `totals` per currency and `total`
- `GET /api/stock/reconcile?asOf=` · the valuation total against the balance of every inventory account named in `item_stock`, read from journal entries posted or cancelled up to the day (the trial balance's rule), with `difference` (ledger minus stock) and `matched`, and the same per currency in `totals`. Here and in the valuation the single totals are left out when stock is kept in more than one currency
- `GET /api/stock/settings`, `PUT /api/stock/settings` `{allowNegative}`

As-of figures add up the moves dated on or before the day, so a back-dated move counts on its own date.

## Command line

`./formledger cli stock` with `warehouses`, `warehouse-add CODE NAME`, `item-set ITEMCODE [--stocked[=false]] [--price P] [--inventory CODE] [--cogs CODE]`, `balances`, `moves ITEMCODE`, `valuation`, `reconcile`; each prints JSON, or a table with `--table`.

## Not in this phase

Stock adjustments and transfers between warehouses have no document yet; the ledger takes moves only from goods receipts and delivery notes. The negative-stock setting is one switch for the company, not per item.
