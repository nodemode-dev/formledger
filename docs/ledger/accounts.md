# Chart of accounts

The chart of accounts is the list of ledger accounts every journal line posts to. It lives in the `accounts` table (migration `0005_accounts.sql`) and in the Go package `internal/coa`.

## The model

| Field | Meaning |
|---|---|
| `id` | Stable random id. Journal lines point at it. |
| `code` | Short code people type, unique, 1 to 20 letters, digits, dots or hyphens. Request bodies and queries name accounts by code. |
| `name` | 1 to 120 characters. Can be renamed. |
| `type` | One of `asset`, `liability`, `equity`, `income`, `expense`. Fixed at create. |
| `parent` | Optional. Must be a group account of the same type. Fixed at create. |
| `isGroup` | A group holds other accounts and takes no postings. Fixed at create. |
| `currency` | ISO 4217 code, default `USD` (`money.DefaultCurrency`). Fixed at create. A posting refuses a line whose account has another currency than the entry. |
| `active` | An inactive account takes no new postings. Can be switched either way. |

There is no delete. An account with posted lines must stay readable for every report, so an account is never removed; deactivating it is how it is retired. Type, parent, group flag and currency do not change after create, so what has already been posted keeps its meaning.

Other packages turn a code into an account with `coa.Service.Resolve(ctx, q, code)`, which answers 422 `unknown_account` for a code that does not exist. Whether the account is active and not a group is checked by posting.

## The starter chart

A new company can load a small generic chart for a trading company with one call. It loads only when the chart is empty; once any account exists the call creates nothing and answers `{"created":0}`. Every account in it is in the currency given in the call, `USD` when none is given. In the window, Home offers it while the books have no accounts or no fiscal year.

This chart is a default written for FormLedger. The owner has not yet reviewed it, and it is not advice for any jurisdiction. Rename, deactivate or add accounts to fit the business.

| Code | Name | Type | Group | Parent |
|---|---|---|---|---|
| 1000 | Assets | asset | yes | |
| 1100 | Current assets | asset | yes | 1000 |
| 1110 | Cash on hand | asset | | 1100 |
| 1120 | Bank account | asset | | 1100 |
| 1200 | Accounts receivable | asset | | 1100 |
| 1300 | Inventory | asset | | 1100 |
| 1400 | Prepaid expenses | asset | | 1100 |
| 1500 | Fixed assets | asset | yes | 1000 |
| 1510 | Equipment | asset | | 1500 |
| 1590 | Accumulated depreciation | asset | | 1500 |
| 2000 | Liabilities | liability | yes | |
| 2100 | Current liabilities | liability | yes | 2000 |
| 2110 | Accounts payable | liability | | 2100 |
| 2120 | Sales tax payable | liability | | 2100 |
| 2130 | Accrued expenses | liability | | 2100 |
| 2140 | Goods received not invoiced | liability | | 2100 |
| 2500 | Long-term loans | liability | | 2000 |
| 3000 | Equity | equity | yes | |
| 3100 | Owner's capital | equity | | 3000 |
| 3200 | Retained earnings | equity | | 3000 |
| 4000 | Income | income | yes | |
| 4100 | Sales | income | | 4000 |
| 4200 | Sales returns and discounts | income | | 4000 |
| 4900 | Other income | income | | 4000 |
| 5000 | Cost of goods sold | expense | yes | |
| 5100 | Purchases and cost of sales | expense | | 5000 |
| 5200 | Freight in | expense | | 5000 |
| 6000 | Operating expenses | expense | yes | |
| 6100 | Rent | expense | | 6000 |
| 6200 | Wages | expense | | 6000 |
| 6300 | Utilities | expense | | 6000 |
| 6400 | Office supplies | expense | | 6000 |
| 6500 | Bank charges | expense | | 6000 |
| 6600 | Depreciation | expense | | 6000 |

That is 34 accounts, 9 of them groups. Accumulated depreciation is an asset account that carries a credit balance, because the five types have no separate contra type. Sales returns and discounts is likewise an income account that carries a debit balance.

## Routes

All answers are JSON. Errors answer `{"error":{"code","message"}}`.

| Route | Needs | Does |
|---|---|---|
| `GET /api/accounts` | `reports.read` | `{accounts:[...]}`, flat, ordered by code. |
| `GET /api/accounts?tree=1` | `reports.read` | `{accounts:[...]}` as roots, each with `children`, ordered by code at every level. |
| `POST /api/accounts` | `ledger.post` | Body `{code,name,type,parent?,isGroup?,currency?}`, `parent` is a code. Answers 201 with the account. Audit row `account.create`. |
| `PATCH /api/accounts/{id}` | `ledger.post` | Body `{name?,active?}`. Answers the account. Audit row `account.update` with name and active before and after. |
| `POST /api/accounts/starter` | `ledger.post` | Body `{currency?}`. Loads the starter chart into an empty chart. Answers `{created}`. Audit row `account.starter` when something was created. |

Refusals: a taken code is 409 `code_taken`; a bad code, name, type or currency is 422 `bad_code`, `bad_name`, `bad_type` or `bad_currency`; a parent that does not exist, is not a group, or has another type is 422 `bad_parent`; an unknown id is 404 `account_not_found`; an unknown field in a body is 400 `bad_json`. A signed-in person without the needed action gets 403 `forbidden`.
