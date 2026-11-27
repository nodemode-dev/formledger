# Payments received

A payment received records money a customer paid in. It posts one journal entry and can be allocated to one or more of that customer's posted invoices, in full or in part. What is not allocated stays on account.

Code: `internal/payments`, migration `internal/store/migrations/0012_payments.sql`, command-line verbs in `internal/cli/payments.go`.

## The model

- `payments`: one row per payment. `amount` is a positive whole number of minor units; `currency` is always the customer's; `deposit_account_id` is the asset account the money went into. `status` is `draft`, `posted` or `cancelled`. Posting fills `number` (series `PR`, for example `PR-2026-000001`), `journal_entry_id`, `posted_by` and `posted_at`; cancelling fills `cancelled_by` and `cancelled_at`.
- `payment_allocations`: one row per invoice a payment pays, with its `amount`. A payment allocates to an invoice at most once (`UNIQUE (payment_id, invoice_id)`).
- A payment's unallocated remainder is its amount minus the sum of its allocations.
- An invoice's outstanding amount is its `total` minus the allocations whose payment is `posted`. Allocations of a cancelled payment stay as history and stop counting.

## Ledger effect

Posting a payment posts one entry in the same transaction, memo `Payment PR-... from CODE`:

| Account | Debit | Credit |
|---|---|---|
| deposit account | amount | |
| the customer's receivable account | | amount |

Allocations do not post anything: the receivable was already credited with the whole amount. They only say which invoices the money paid.

## Deposit account

The `deposit` given by code, or, when none is given, account `1120`, the starter chart's "Bank account". It must exist (`unknown_account`, or `deposit_required` when the default `1120` is missing), be an `asset` that is not a group (`bad_deposit_account`), be active (`inactive_account`), and be in the payment's currency (`currency_mismatch`).

## Routes

Reading needs `reports.read`; drafts need `sales.draft`; post, allocate and cancel need `sales.post`. Each change writes its audit row in the same transaction; a refused post, allocate or cancel writes a `refused` audit row.

| Route | Does | Audit |
|---|---|---|
| `GET /api/sales/payments?status=&customer=&limit=&cursor=` | list, newest first; `customer` is a code; `limit` 1 to 200, default 50; answers `{payments, nextCursor}` | |
| `POST /api/sales/payments` `{customer, date, amount, deposit?, memo?}` | create a draft | `payment.draft_create` |
| `GET /api/sales/payments/{id}` | one payment with `allocated`, `unallocated` and its allocations | |
| `PATCH /api/sales/payments/{id}` | replace a draft (same body as create) | `payment.draft_update` |
| `DELETE /api/sales/payments/{id}` | delete a draft | `payment.draft_delete` |
| `POST /api/sales/payments/{id}/post` `{allocations?: [{invoice, amount}]}` | post, with optional allocations | `payment.post` |
| `POST /api/sales/payments/{id}/allocate` `{allocations: [{invoice, amount}]}` | allocate more of a posted payment | `payment.allocate` |
| `POST /api/sales/payments/{id}/cancel` `{date?, memo?}` | cancel a posted payment; answers `{payment, reversal}` | `payment.cancel` |
| `GET /api/sales/invoices/{id}/allocations` | an invoice's `outstanding` and every allocation, with each payment's number and status (an addition to the Phase 5 contract) | |

`invoice` in an allocation is the invoice's id or its number. Amounts are JSON integers of minor units; a decimal or a string is refused with `bad_amount` (400).

## Checks and their codes

Malformed input answers 400; a refusal by a business rule answers 422 with its code, `{"error":{"code","message"}}`.

Draft (create and replace): `customer_required` (400), `bad_date` (400), `bad_amount` (400, also for zero or a negative amount), `too_long` (400, memo over 1000 characters), `unknown_customer`, `inactive_customer`, and the deposit account codes above. Replace and delete of a payment that is not a draft: `not_draft`.

Post: `not_draft`; then each allocation; then `no_fiscal_year` from the number series and every posting check of the ledger (for example a date in no period, a locked period).

Each allocation, first refusal wins:

| Code | Refused when |
|---|---|
| `invoice_required` (400) | no invoice named |
| `bad_amount` (400) | the amount is not a JSON integer |
| `bad_allocation_amount` | the amount is zero or negative |
| `unknown_invoice` | no sales document with that id or number |
| `not_an_invoice` | the document is a quote or an order |
| `invoice_not_posted` | the invoice is a draft or cancelled |
| `other_customer` | the invoice belongs to another customer |
| `currency_mismatch` | the invoice is in another currency |
| `duplicate_invoice` | the payment already allocates to that invoice, or the request names it twice |
| `over_outstanding` | the amount is more than the invoice's outstanding amount |
| `over_payment` | the payment's allocations together would be more than its amount |

Allocate: `not_posted` (draft or cancelled payment), `allocations_required` (400, empty list), then the same allocation checks against the allocations the payment already has.

Cancel: `not_posted` (a draft, which is deleted instead), `already_cancelled`, then the ledger's own checks on the reversal (for example the original period locked).

## The database backstop

Triggers in `0012_payments.sql` refuse, whatever code runs:

- an allocation added to a cancelled payment, or to a posted payment beyond its unallocated remainder;
- a change to, or removal of, an allocation of a payment that is not a draft;
- deleting a payment that is not a draft;
- a draft leaving draft other than as `posted` with its number, journal entry, poster and time;
- any change to a posted payment other than to `cancelled` with `cancelled_by` and `cancelled_at`;
- any change to a cancelled payment.

Decision, to be confirmed by the owner: a posted payment's allocations are never removed and there is no unallocate action. A wrong allocation is corrected by cancelling the payment and entering it again.

## Partial payment, a worked example

Invoice `SI-2026-000001` for ACME, total 1000.00, posted.

1. Payment `PR-2026-000001` of 400.00, posted with `SI-2026-000001:400.00`. Outstanding 600.00; the payment's remainder 0.00.
2. Payment `PR-2026-000002` of 700.00. Posting it with `SI-2026-000001:650.00` is refused, `over_outstanding`. Posted with `SI-2026-000001:600.00`: outstanding 0.00, and the payment keeps 100.00 on account (`unallocated` 100.00), ready to allocate to ACME's next invoice with `allocate`.
3. Receivable 1200 for ACME now reads 1000.00 debit less 1100.00 credit: the customer has paid 100.00 more than invoiced.
4. Cancelling `PR-2026-000001` posts a reversal (debit 1200, credit 1120, 400.00); its allocation stops counting and the invoice's outstanding amount is 400.00 again.

## Cancelling

Cancelling a posted payment reverses its journal entry inside the same transaction (`posting.ReverseIn`, dated `date` or today, US Eastern), sets the payment to `cancelled`, and leaves its allocations in place as history; they no longer reduce any invoice's outstanding amount. A cancelled payment never changes again.

An invoice with allocations of posted payments cannot be cancelled (the invoicing slice refuses it). To undo the whole chain, cancel the payments first, then the invoice: every balance returns to where it was.

## Command line

```
./formledger cli payment new --customer CODE --date D --amount A [--deposit CODE] [--memo M]
./formledger cli payment post ID [INVOICE:AMOUNT ...]
./formledger cli payment allocate ID INVOICE:AMOUNT...
./formledger cli payment cancel ID [--date D] [--memo M]
./formledger cli payment list [--status S] [--customer CODE] [--limit N] [--cursor C]
./formledger cli payment show ID
```

Amounts are decimal strings such as `400.00`, read with `money.Parse` in the customer's or the payment's currency. `INVOICE` is an invoice id or number.

Not built in this phase: making a payment from an invoice in one step.
