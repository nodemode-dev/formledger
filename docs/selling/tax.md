# Tax rates

A tax rate is a named percentage that a sales line charges on its subtotal and credits to a liability account. It lives in the `tax_rates` table (migration `0010_items.sql`) and in the Go package `internal/taxrates`.

## The model

| Field | Meaning |
|---|---|
| `id` | Stable random id. Items and sales lines point at it. |
| `code` | Short code people type, unique, 1 to 20 letters, digits, dots, hyphens or underscores. Fixed at create. |
| `name` | 1 to 120 characters. Can be changed. |
| `rateBp` | The rate in basis points: 1 basis point is 0.01%, so 825 is 8.25% and 10000 is 100%. Whole number, 0 to 10000. |
| `payableAccount` | Code of the account the tax is credited to when an invoice posts. Must be a `liability` account that is not a group. Fixed at create. |
| `active` | An inactive rate cannot be chosen for a new item or line (`Resolve` answers 422 `inactive_tax_rate`). Lines that already use it keep it. |

There is no delete: lines that used a rate must still name it.

## Why the rate is an integer

Money in FormLedger is whole minor units and a float never appears. A rate held as a float (0.0825) cannot represent most decimal percentages exactly, and the error shows up as a cent that differs between two machines or two runs. Basis points hold every rate with two decimals of a percent exactly, and the tax on a line is then integer arithmetic. Over the API, `rateBp` is a JSON integer: `7.25` or `"7.25%"` answers 422 `bad_rate`. The command line accepts a percent with at most two decimals and turns it into basis points with string arithmetic, no float: `7.25%` is 725, `8%` is 800, `7.255%` is refused.

## Why a used rate never changes

Once any sales line names a tax rate, its `rateBp` cannot change (422 `rate_in_use`). A posted line keeps its own tax amount, but a rate row that later said something else would make the line and its rate disagree, and a report that recomputed tax from the rate would not match the ledger. When the law changes the rate, add a new tax rate (for example `ST-2027`), point items at it, and deactivate the old one. The name and the active flag can always change. The check reads `sales_lines` only once that table exists in the database.

## The rounding rule

Tax is worked out per line: the line subtotal times `rateBp`, divided by 10000, rounded half-up to the minor unit, with `money.MulRate(subtotal, rateBp, 10000, money.HalfUp)`. Half-up means an exact half goes away from zero. A document's tax total is the sum of its lines' tax, never the tax of the summed subtotals. Other packages call `taxrates.Compute(subtotal, rateBP int64) (int64, error)`, which refuses a rate outside 0 to 10000.

Three worked examples (printed by `Compute`):

| Subtotal | Rate | Exact tax | Rounded |
|---|---|---|---|
| 1999 (19.99) | 825 (8.25%) | 164.9175 | 165 (1.65) |
| 1 (0.01) | 5000 (50%) | 0.5 | 1 (0.01), the half goes up |
| 333 (3.33) | 1000 (10%) | 33.3 | 33 (0.33) |

## Routes

| Route | Guard | Body or answer |
|---|---|---|
| `GET /api/tax-rates` | `reports.read` | `{taxRates:[...]}` ordered by code |
| `POST /api/tax-rates` | `sales.post` | `{code,name,rateBp,payableAccount}`; answers 201 with the rate; audit `taxrate.create` |
| `PATCH /api/tax-rates/{id}` | `sales.post` | `{name?,active?,rateBp?}`; audit `taxrate.update` with before and after |

Refusals: `bad_rate`, `bad_payable_account` (wrong type or a group), `unknown_account`, `code_taken` (409), `rate_in_use`, `empty_patch`.

## Command line

```
./formledger cli tax list [--table]
./formledger cli tax add CODE NAME RATE PAYABLE      RATE is 725 or 7.25%
./formledger cli tax update CODE [--name N] [--rate RATE] [--active true|false]
```
