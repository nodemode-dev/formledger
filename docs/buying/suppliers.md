# Suppliers

A supplier is the party a purchase order, goods receipt, purchase invoice or payment made belongs to. Suppliers live in the `suppliers` table (migration `0013_suppliers.sql`) and in the Go package `internal/suppliers`, the buying-side mirror of `internal/customers` (see `docs/selling/customers.md`). Every buying document names one supplier and takes its currency from it; posting a purchase invoice credits the supplier's payable account and posting a payment made debits it.

## The model

| Field | JSON | Meaning |
|---|---|---|
| `id` | `id` | Stable random id. Documents point at it. |
| `code` | `code` | Short code people type, unique, 1 to 20 letters, digits, dots or hyphens. Fixed at create. |
| `name` | `name` | Required, 1 to 120 characters. |
| `email` | `email` | Optional. When given, one plain address such as `name@example.com`. |
| `phone`, `address`, `tax_id` | `phone`, `address`, `taxId` | Optional free text, at most 500 characters each. |
| `currency` | `currency` | ISO 4217 code known to `internal/money`, default `USD` (`money.DefaultCurrency`). Every document of the supplier uses it. |
| `payable_account_id` | `payableAccountId`, `payableAccount` (the code) | The ledger account that holds what the company owes the supplier. |
| `payment_terms_days` | `paymentTermsDays` | 0 to 365, default 30. 0 means due on receipt. |
| `active` | `active` | An inactive supplier is kept for history and reports. |

## The rules

- The code is unique. A second supplier with a taken code is refused with 409 `code_taken`.
- The payable account is an active liability account, not a group, in the supplier's currency. The database refuses an account that is not a liability account or is a group, by a trigger on insert and on a change of the account; the service checks all four conditions first and answers 422 `bad_payable` with the reason.
- When no payable account is given, the default is found by this rule: among active liability accounts that are not groups and are in the supplier's currency, the account with code `2110` (the starter chart's `Accounts payable`) comes first; failing that, the lowest code whose name contains "accounts payable". When there is none the account must be given, and the answer is 422 `payable_required`.
- The currency and the payable account cannot change once any document exists for the supplier: a row in `purchase_docs` or in `payments_made`, whatever its status. Whether each table exists is asked of `sqlite_master` first, and a table that does not exist yet is skipped. The answer is 422 `supplier_has_documents`.
- There is no delete. A supplier is deactivated with `active: false` and can be made active again with `active: true`.
- Other packages turn a code or an id into a supplier with `suppliers.Service.Resolve(ctx, q, codeOrID)`, which tries the code first, then the id, and answers 422 `unknown_supplier` for neither.

These are defaults taken for the owner and are to be confirmed: the default payable account `2110` with the name rule behind it, the 30 day default terms, and the lock on currency and payable account once a document exists.

## Routes

Reading needs `reports.read`; creating and changing need `purchase.draft`. Errors answer `{"error":{"code","message"}}`.

| Route | Body or query | Answer |
|---|---|---|
| `GET /api/suppliers` | `?q=` text in the code or name, `?active=1` or `0`, `?limit=` 1 to 200 (default 50), `?cursor=` | `{suppliers, next}`, ordered by code; `next` is empty on the last page |
| `POST /api/suppliers` | `{code, name, email?, phone?, address?, taxId?, currency?, payableAccount?, paymentTermsDays?}` | 201 and the supplier |
| `GET /api/suppliers/{id}` | | the supplier, or 404 `supplier_not_found` |
| `PATCH /api/suppliers/{id}` | any of `{name, email, phone, address, taxId, currency, payableAccount, paymentTermsDays, active}` | the supplier; an empty body is 422 `empty_patch` |

Every create records an audit row `supplier.create` with the code, name, currency, payable account and terms. Every change records `supplier.update` with the code and `changes`, each changed field as `[before, after]`.

## Command line

The verbs call the running server with an app token (`FORMLEDGER_URL`, `FORMLEDGER_TOKEN`). Each prints JSON, or a table with `--table`. CODE is the supplier's code.

```
formledger cli suppliers list [--q TEXT] [--active yes|no] [--limit N] [--cursor C]
formledger cli suppliers add CODE NAME [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--payable CODE] [--currency C]
formledger cli suppliers show CODE
formledger cli suppliers update CODE [--name N] [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--payable CODE] [--currency C] [--activate]
formledger cli suppliers deactivate CODE
```

Only the flags typed are sent, so `--terms 0` sets due on receipt and a flag left out leaves its field as it is.
