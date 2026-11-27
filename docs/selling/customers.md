# Customers

A customer is the party a quote, order, invoice or payment received belongs to. Customers live in the `customers` table (migration `0009_customers.sql`) and in the Go package `internal/customers`. Every selling document names one customer and takes its currency from it; posting an invoice or a payment debits or credits the customer's receivable account.

## The model

| Field | JSON | Meaning |
|---|---|---|
| `id` | `id` | Stable random id. Documents point at it. |
| `code` | `code` | Short code people type, unique, 1 to 20 letters, digits, dots or hyphens. Fixed at create. |
| `name` | `name` | Required, 1 to 120 characters. |
| `email` | `email` | Optional. When given, one plain address such as `name@example.com`. |
| `phone`, `address`, `tax_id` | `phone`, `address`, `taxId` | Optional free text, at most 500 characters each. |
| `currency` | `currency` | ISO 4217 code known to `internal/money`, default `USD` (`money.DefaultCurrency`). Every document of the customer uses it. |
| `receivable_account_id` | `receivableAccountId`, `receivableAccount` (the code) | The ledger account that holds what the customer owes. |
| `payment_terms_days` | `paymentTermsDays` | 0 to 365, default 30. 0 means due on receipt. |
| `active` | `active` | An inactive customer is kept for history and reports. |

## The rules

- The code is unique. A second customer with a taken code is refused with 409 `code_taken`.
- The receivable account is an active asset account, not a group, in the customer's currency. The database refuses an account that is not an asset account or is a group, by a trigger on insert and on a change of the account; the service checks all four conditions first and answers 422 `bad_receivable` with the reason.
- When no receivable account is given, the default is the active asset account that is not a group, is in the customer's currency and has "receivable" in its name, the lowest code first. In the starter chart that is `1200 Accounts receivable`. When there is no such account the account must be given, and the answer is 422 `receivable_required`.
- The currency and the receivable account cannot change once any document exists for the customer: a row in `sales_docs` or in `payments`, whatever its status. A table that does not exist yet is skipped. The answer is 422 `customer_has_documents`.
- There is no delete. A customer is deactivated with `active: false` and can be made active again with `active: true`.
- Other packages turn a code or an id into a customer with `customers.Service.Resolve(ctx, q, codeOrID)`, which tries the code first, then the id, and answers 422 `unknown_customer` for neither.

These are defaults taken for the owner and are to be confirmed: the default receivable account found by name, the 30 day default terms, and the lock on currency and receivable account once a document exists.

## Routes

Reading needs `reports.read`; creating and changing need `sales.draft` (owner, accountant, sales). Errors answer `{"error":{"code","message"}}`.

| Route | Body or query | Answer |
|---|---|---|
| `GET /api/customers` | `?q=` text in the code or name, `?active=1` or `0`, `?limit=` 1 to 200 (default 50), `?cursor=` | `{customers, next}`, ordered by code; `next` is empty on the last page |
| `POST /api/customers` | `{code, name, email?, phone?, address?, taxId?, currency?, receivableAccount?, paymentTermsDays?}` | 201 and the customer |
| `GET /api/customers/{id}` | | the customer, or 404 `customer_not_found` |
| `PATCH /api/customers/{id}` | any of `{name, email, phone, address, taxId, currency, receivableAccount, paymentTermsDays, active}` | the customer; an empty body is 422 `empty_patch` |

Every create records an audit row `customer.create` with the code, name, currency, receivable account and terms. Every change records `customer.update` with the code and `changes`, each changed field as `[before, after]`.

## Command line

The verbs call the running server with an app token (`FORMLEDGER_URL`, `FORMLEDGER_TOKEN`). Each prints JSON, or a table with `--table`. CODE is the customer's code.

```
formledger cli customers list [--q TEXT] [--active yes|no] [--limit N] [--cursor C]
formledger cli customers add CODE NAME [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--receivable CODE] [--currency C]
formledger cli customers show CODE
formledger cli customers update CODE [--name N] [--email E] [--phone P] [--address A] [--tax-id T] [--terms N] [--receivable CODE] [--currency C] [--activate]
formledger cli customers deactivate CODE
```

Only the flags typed are sent, so `--terms 0` sets due on receipt and a flag left out leaves its field as it is.
