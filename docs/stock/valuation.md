# Stock valuation · moving average

FormLedger values stock by one method in this phase: the moving average, also called the weighted average cost recalculated as each delivery is received. This page states the method, the rounding, the choices made for the owner, and a worked example. Code: `internal/stock` (`ReceiveIn`, `IssueIn`, `ReverseIn`, `Value`).

## Sources

- **AASB 102 Inventories, paragraph 27** (Australian Accounting Standards Board, the national standard setter's text of IAS 2), read at standards.aasb.gov.au. Taken from it: under the weighted average cost formula the cost of each item comes from the weighted average of the cost of similar items at the start of a period and those bought during it, and the average "may be calculated on a periodic basis, or as each additional shipment is received". FormLedger uses the second choice. The IFRS Foundation's own HTML of IAS 2 could not be fetched (its site refuses automated reading), so the national text was used.
- **Intermediate Financial Accounting 1, section 7.3** (Michael Van Roestel, eCampusOntario open textbook, CC BY-NC-SA 4.0), read at ecampusontario.pressbooks.pub. Taken from it: in a perpetual system this is called the moving average cost; the average "is recalculated after each purchase", and the revised average is then used for the cost of goods sold at each sale.

The two are independent: one is a standard setter's text, the other a university teaching text.

## The method

For each item, for the whole company (quantity is kept per warehouse, the cost is one per item):

- The truth is two integers: the quantity on hand in thousandths of a unit, and the value on hand in minor units. Both are written on every stock move as `item_qty_after` and `item_value_after`.
- The average cost is never stored. It is value divided by quantity whenever it is shown, so it cannot drift away from the value.
- A receipt adds quantity and value. Its value is quantity times unit cost: `MulRate(unit_cost, qty_milli, 1000, HalfUp)`, rounded half-up once to the minor unit. The new average is (value before plus value received) over (quantity before plus quantity received).
- An issue takes the issued share of the value on hand: `MulRate(value_on_hand, qty_issued, qty_on_hand, HalfUp)`. Issuing the whole quantity takes the whole value, so the value left is exactly zero. An issue does not change the average beyond the rounding of one minor unit.
- A reversal writes the opposite quantity and the opposite value of the move it reverses, not a recomputed value, so a document and its cancel net to zero on the item. When goods went out at the average after a receipt, taking that receipt back at its own cost could leave no units with a value, or units worth less than nothing, and the next sale would be costed wrong. Such a cancel is refused with `stock_value_left` unless negative stock is allowed: cancel the later deliveries first, then the receipt, and deliver again. A cancel that brings the item back to exactly where it stood before the receipt is never refused for this.

## Negative stock

Refused by default with code `negative_stock` when a warehouse's quantity of an item would go below zero, now or on any day from the document's own date on: a delivery dated before the goods came in is refused and the message names the day. The setting `stock.allow_negative` (`GET/PUT /api/stock/settings` `{allowNegative}`, default off) allows it for every item. With it on, the cost used when the issue is larger than the item's quantity on hand is decided as follows:

- the part that is on hand takes all of the item's value on hand;
- the excess is valued at the last average the item had while its quantity was above zero and its value not negative (that move's value over its quantity, half-up);
- an item that never had stock uses its `purchase_price` from its stock settings, which may be zero.

A receipt that follows simply adds its quantity and value, so the average comes back to value over quantity once the quantity is above zero again. Any value left when the quantity returns to exactly zero stays on the item and is visible in the valuation and in the reconcile.

## Worked example

One item, one warehouse, starting empty, amounts in USD. Quantities and values are what the stock ledger holds after each move.

| Step | Move | Value moved | Quantity after | Value after | Average after |
|---|---|---|---|---|---|
| 1 | Receive 10 at 5.00 | 50.00 | 10 | 50.00 | 5.00 |
| 2 | Receive 10 at 7.00 | 70.00 | 20 | 120.00 | 6.00 |
| 3 | Issue 4 | 4 / 20 of 120.00 = 24.00 | 16 | 96.00 | 6.00 |
| 4 | Receive 4 at 9.00 | 36.00 | 20 | 132.00 | 6.60 |
| 5 | Issue 3 | 3 / 20 of 132.00 = 19.80 | 17 | 112.20 | 6.60 |

Rounding case, checked by running the seam during the build: three receipts of 0.333 units at 1.00 are each worth 0.333 times 1.00 = 0.333, rounded half-up to 0.33, so 0.999 units are worth 0.99. Issuing all 0.999 takes 0.99 and leaves a value of exactly 0.00.

## Defaults taken for the owner, to be confirmed

- One average cost per item for the whole company; quantity per warehouse.
- An issue is valued at the average at that moment; the negative-stock check is per warehouse.
- Rounding is half-up to the minor unit, once per move.
- The negative-stock setting is one switch for the company, not per item.
