# Items

An item is something the company sells: a product or a service, with a price, a unit, the income account its sales credit, and an optional default tax rate. It lives in the `items` table (migration `0010_items.sql`) and in the Go package `internal/items`. Tax rates are described in [tax.md](tax.md).

## The model

| Field | Meaning |
|---|---|
| `id` | Stable random id. Sales lines point at it. |
| `code` | Short code people type, unique, 1 to 40 letters, digits, dots, hyphens or underscores. Fixed at create. |
| `name` | 1 to 120 characters. |
| `description` | Up to 2000 characters, default empty. |
| `unit` | Unit of sale, up to 20 characters, default `each`. |
| `salePrice` | Price of one unit in minor units, excluding tax, as a JSON integer: 1999 is 19.99 USD. Zero or more. |
| `currency` | ISO 4217 code, default `USD`. Fixed at create. Must equal the income account's currency. |
| `incomeAccount` | Code of the account a sale credits. Must be an active `income` account that is not a group. |
| `taxRate` | Optional code of an active tax rate that new lines take by default. |
| `active` | An inactive item cannot be put on a new line (`Resolve` answers 422 `inactive_item`). |

There is no delete. A sales line names its item, so an item is retired with `active: false`.

## The default income account

When `incomeAccount` is left out, the item takes the active, non-group `income` account with the lowest code. In the starter chart that is `4100 Sales`. With no such account the create answers 422 `no_income_account`.

## What changes and what lines keep

Name, description, unit, price, income account, default tax rate and active can all change. A sales line copies the unit price, the tax rate and the income account at the moment it is written (`sales_lines.unit_price`, `tax_rate_id`, `income_account_id`), so changing the item changes only lines written afterwards. Lines already on a document, posted or draft, keep their own copy.

## Why prices are integers

A float cannot hold 19.99 exactly, and the error turns into a cent that differs between machines. Prices are whole minor units in an `INTEGER` column and a JSON integer on the wire: `19.99` or `"19.99"` in `salePrice` answers 422 `bad_price`. The command line takes a decimal string and turns it into minor units with `money.Parse` for the item's currency, which refuses more decimals than the currency has (`1.999` for USD).

## Rounding

A line's subtotal is quantity times unit price rounded half-up to the minor unit; its tax is the subtotal times the rate in basis points, rounded half-up per line. The worked examples are in [tax.md](tax.md#the-rounding-rule).

## For other packages

`items.New(st).Resolve(ctx, q, code)` answers the item for an active code, 422 `unknown_item` or `inactive_item` otherwise. `Get` and `ByCode` read any item. Other slices of this phase read the `items` table by SQL instead.

## Routes

| Route | Guard | Body or answer |
|---|---|---|
| `GET /api/items?q=&active=1\|0&limit=&cursor=` | `reports.read` | `{items:[...],nextCursor}`; `q` searches code and name; `limit` 1 to 200, default 50 |
| `GET /api/items/{id}` | `reports.read` | the item |
| `POST /api/items` | `sales.post` | `{code,name,description?,unit?,salePrice,currency?,incomeAccount?,taxRate?}`; 201; audit `item.create` |
| `PATCH /api/items/{id}` | `sales.post` | `{name?,description?,unit?,salePrice?,incomeAccount?,taxRate?,active?}`; `taxRate: ""` clears it; audit `item.update` with before and after |

Refusals: `bad_price`, `bad_income_account`, `currency_mismatch`, `unknown_account`, `unknown_tax_rate`, `inactive_tax_rate`, `code_taken` (409), `empty_patch`. A `sales` role user can list and read items but not create or change them.

## Command line

```
./formledger cli items list [--q TEXT] [--active 1|0] [--limit N] [--cursor C] [--table]
./formledger cli items add CODE NAME PRICE [--currency XXX] [--unit U] [--income CODE] [--tax CODE] [--description TEXT]
./formledger cli items show CODE
./formledger cli items update CODE [--name N] [--description D] [--unit U] [--price P] [--income CODE] [--tax CODE|none] [--active true|false]
./formledger cli items deactivate CODE
```

PRICE is a decimal string such as `12.50`.
