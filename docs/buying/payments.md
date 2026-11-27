# Payments made

A payment made records money paid out to a supplier. It posts one journal entry and can be allocated to one or more of that supplier's posted purchase invoices, in full or in part. What is not allocated stays on account. This is behaviour B-BUY-06, the mirror of payments received (`docs/selling/payments.md`): every rule there holds here unless this page says otherwise.

Code: `internal/paymentsmade` (copied from `internal/payments`, then edited by hand), migration `internal/store/migrations/0016_payments_made.sql`, command-line verbs in `internal/cli/paymentsmade.go`.

## The model

- `payments_made`: one row per payment. `amount` is a positive whole number of minor units; `currency` is always the supplier's; `paid_from_account_id` is the asset account the money left. `status` is `draft`, `posted` or `cancelled`. Posting fills `number` (series `PM`, for example `PM-2026-000001`), `journal_entry_id`, `posted_by` and `posted_at`; cancelling fills `cancelled_by` and `cancelled_at`.
- `payment_made_allocations`: one row per purchase invoice a payment pays, with its `amount`, at most once per invoice (`UNIQUE (payment_id, invoice_id)`). `invoice_id` points at `purchase_docs`.
- A payment's unallocated remainder is its amount minus the sum of its allocations.
- A purchase invoice's outstanding amount is its `total` minus the allocations whose payment made is `posted`. Allocations of a cancelled payment stay as history and stop counting.

Suppliers and purchase invoices are read with SQL against the Phase 6 contract; their packages are not imported.

## Ledger effect

Posting a payment made posts one entry through `posting.PostNew` in the same transaction, memo `Payment PM-... to CODE`:

| Account | Debit | Credit |
|---|---|---|
| the supplier's payable account | amount | |
| the account paid from | | amount |

Allocations post nothing: the payable was already debited with the whole amount.

## Account paid from

The `paidFrom` given by code, or, when none is given, account `1120`, the starter chart's "Bank account". It must exist (`unknown_account`, or `paid_from_required` when the default `1120` is missing), be an `asset` that is not a group (`bad_paid_from_account`), be active (`inactive_account`), and be in the payment's currency (`currency_mismatch`).

## What the buying side adds: an overdraft is shown, not refused

A payment made that takes the account paid from below zero is posted all the same: the ledger does not know a bank's limit, and the money has already left. The answer to `post` carries `paidFromBalance`, the account's ledger balance (debits less credits over posted and cancelled entries, the trial balance's rule) after the payment, and `overdrawn: true` when that balance is below zero, so a person sees it. `pay post` prints the same line.

## Routes

Reading needs `reports.read`; drafts need `purchase.draft`; post, allocate and cancel need `purchase.post`. Each change writes its audit row in the same transaction; a refused post, allocate or cancel writes a `refused` audit row.

| Route | Does | Audit |
|---|---|---|
| `GET /api/purchase/payments?status=&supplier=&limit=&cursor=` | list, newest first; `supplier` is a code; `limit` 1 to 200, default 50; answers `{payments, nextCursor}` | |
| `POST /api/purchase/payments` `{supplier, date, amount, paidFrom?, memo?}` | create a draft | `payment_made.draft_create` |
| `GET /api/purchase/payments/{id}` | one payment with `allocated`, `unallocated` and its allocations | |
| `PATCH /api/purchase/payments/{id}` | replace a draft (same body as create) | `payment_made.draft_update` |
| `DELETE /api/purchase/payments/{id}` | delete a draft | `payment_made.draft_delete` |
| `POST /api/purchase/payments/{id}/post` `{allocations?: [{invoice, amount}]}` | post, with optional allocations; answers the payment with `paidFromBalance` and `overdrawn` | `payment_made.post` |
| `POST /api/purchase/payments/{id}/allocate` `{allocations: [{invoice, amount}]}` | allocate more of a posted payment | `payment_made.allocate` |
| `POST /api/purchase/payments/{id}/cancel` `{date?, memo?}` | cancel a posted payment; answers `{payment, reversal}` | `payment_made.cancel` |
| `GET /api/purchase/invoices/{id}/allocations` | a purchase invoice's `outstanding` and every allocation, with each payment's number and status | |

`invoice` in an allocation is the purchase invoice's id or its number. Amounts are JSON integers of minor units; anything else is refused with `bad_amount` (400).

## Checks and their codes

Malformed input answers 400; a refusal by a business rule answers 422 with its code, `{"error":{"code","message"}}`.

Draft: `supplier_required` (400), `bad_date` (400), `bad_amount` (400), `too_long` (400), `unknown_supplier`, `inactive_supplier`, and the paid-from codes above. Replace and delete of a payment that is not a draft: `not_draft`.

Post: `not_draft`; then each allocation; then `no_fiscal_year` and every posting check of the ledger.

Each allocation, first refusal wins: `invoice_required` (400), `bad_amount` (400), `bad_allocation_amount`, `unknown_invoice`, `not_an_invoice` (an order or a goods receipt), `invoice_not_posted`, `other_supplier`, `currency_mismatch`, `duplicate_invoice`, `over_outstanding`, `over_payment`.

Allocate: `not_posted`, `allocations_required` (400), then the same checks. Cancel: `not_posted`, `already_cancelled`, then the ledger's checks on the reversal.

## The database backstop

Triggers in `0016_payments_made.sql`, rule for rule those of `0012_payments.sql`, refuse whatever code runs: an allocation added to a cancelled payment, or to a posted one beyond its remainder; a change to or removal of an allocation of a payment that is not a draft; deleting a payment that is not a draft; a draft leaving draft other than as `posted` with its number, journal entry, poster and time; any change to a posted payment other than to `cancelled`; any change to a cancelled payment.

Removing allocations follows the same rule as the selling side, to be confirmed by the owner: a posted payment's allocations are never removed and there is no unallocate action. A wrong allocation is corrected by cancelling the payment and entering it again.

## Part payment, a worked example

Purchase invoice `PI-2026-000001` from ACME, total 1000.00, posted.

1. `PM-2026-000001` of 400.00, posted with `PI-2026-000001:400.00`. Outstanding 600.00.
2. `PM-2026-000002` of 700.00. `PI-2026-000001:600.01` is refused, `over_outstanding`; another supplier's invoice is refused, `other_supplier`. Posted with `PI-2026-000001:600.00`: outstanding 0.00, and 100.00 stays on account.
3. Cancelling `PM-2026-000001` posts a reversal (debit the account paid from, credit the payable, 400.00); its allocation stops counting and the outstanding amount is 400.00 again.

## Cancelling

Cancelling reverses the journal entry in the same transaction (`posting.ReverseIn`, dated `date` or today, US Eastern), sets the payment to `cancelled` and keeps its allocations as history. A purchase invoice with allocations of posted payments cannot be cancelled (the purchase invoice slice refuses it): cancel the payments first.

## Command line

```
./formledger cli pay new --supplier CODE --date D --amount A [--from CODE] [--memo M]
./formledger cli pay post ID [INVOICE:AMOUNT ...]
./formledger cli pay allocate ID INVOICE:AMOUNT...
./formledger cli pay cancel ID [--date D] [--memo M]
./formledger cli pay list [--status S] [--supplier CODE] [--limit N] [--cursor C]
./formledger cli pay show ID
```

Amounts are decimal strings such as `400.00`, read in the supplier's or the payment's currency.
