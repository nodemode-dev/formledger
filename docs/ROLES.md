# Roles

FormLedger gives every user one role. What a role may do is set in one place, `internal/policy/policy.go`, and every server route asks that table through `policy.Can`. This page is the same table in plain words. Each row names the behavior in `docs/BEHAVIOURS.md` it serves.

## The roles

- **owner** · the person who set up this copy. Exactly one. Manages users and settings and may do everything below.
- **accountant** · drafts and posts in every book, reads the audit trail and reports. Cannot manage users or settings.
- **sales** · drafts sales documents and reads reports. Cannot post.
- **purchasing** · drafts purchase documents and reads reports. Cannot post.
- **stock** · drafts stock documents and reads reports. Cannot post.
- **viewer** · reads reports. Cannot create, edit or post anything.

## Role by action

| Action | What it allows | owner | accountant | sales | purchasing | stock | viewer | Behavior |
|---|---|---|---|---|---|---|---|---|
| `users.manage` | invite users, list and withdraw invitations | yes | no | no | no | no | no | B-ROLE-03 |
| `settings.manage` | change settings of this copy, turn the app lock on or off | yes | no | no | no | no | no | B-ROLE-03 |
| `audit.read` | read the audit trail | yes | yes | no | no | no | no | B-AUDIT-01 |
| `ledger.draft` | create and edit journal drafts | yes | yes | no | no | no | no | B-ROLE-03 |
| `ledger.post` | post, cancel and amend journals | yes | yes | no | no | no | no | B-ROLE-03 |
| `sales.draft` | create and edit sales drafts | yes | yes | yes | no | no | no | B-ROLE-03 |
| `sales.post` | post, cancel and amend sales documents | yes | yes | no | no | no | no | B-ROLE-03 |
| `purchase.draft` | create and edit purchase drafts | yes | yes | no | yes | no | no | B-ROLE-03 |
| `purchase.post` | post, cancel and amend purchase documents | yes | yes | no | no | no | no | B-ROLE-03 |
| `stock.draft` | create and edit stock drafts | yes | yes | no | no | yes | no | B-ROLE-03 |
| `stock.post` | post, cancel and amend stock documents | yes | yes | no | no | no | no | B-ROLE-03 |
| `reports.read` | open reports | yes | yes | yes | yes | yes | yes | B-ROLE-02 |

Every row also serves B-ROLE-01: a user acts only through the role they hold, and a request with no signed-in user is refused with 401.

## Credentials

- A browser session acts with its user's full role.
- An app token acts with its owner's role. A read-only app token may only use the read actions (`audit.read`, `reports.read`) and is refused (403, `read_only`) on any write request.
- A refused action answers 403 and changes nothing (B-ROLE-02).

## What is not built yet

- B-ROLE-01 allows a user to hold several roles at once. This build gives each user exactly one role.
- `users.manage`, `settings.manage`, `audit.read`, `ledger.draft`, `ledger.post` and `reports.read` guard routes today: drafts of journal entries need `ledger.draft`; posting, cancelling, the chart of accounts, fiscal years and period locks need `ledger.post`; reading accounts, entries and reports needs `reports.read`. Since the selling chain landed, `sales.draft` and `sales.post` guard routes too: customers and drafts of every sales document need `sales.draft`, and so do confirming, cancelling and amending quotes and orders, which carry no ledger lines; items, tax rates, and posting or cancelling an invoice or a payment need `sales.post`. Since the buying chain and stock landed, the purchase and stock actions guard routes too: suppliers, purchase drafts, and confirming, cancelling or amending a purchase order need `purchase.draft`; posting or cancelling a purchase invoice or a payment made needs `purchase.post`; delivery note drafts need `stock.draft`; warehouses, an item's stock settings, the negative-stock setting, and posting or cancelling a goods receipt or a delivery note need `stock.post`.
- B-AUDIT-01 is built except for the old values of an edited draft, whose row holds only the new totals. Setting up, signing in and out, failed sign-ins, claiming the account, the app lock, invitations, app tokens, desktop entry, every change to the setup lists and to a document or journal entry, period locks and every refused request write a row to an audit trail that the database will not let anyone edit or delete. `GET /api/audit` reads it for a role with `audit.read`.
- B-ROLE-03 asks for a separate right to open and close periods. Locking and unlocking a period needs `ledger.post`, the right that also posts to the ledger.
