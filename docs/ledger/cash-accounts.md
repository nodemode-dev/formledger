# Cash and bank accounts

Home shows a "Cash and bank" figure. Which accounts it adds up is decided by a flag on each account and a company preference that chooses between the flag and the account names.

## The flag

Every account has `isCash` in its JSON (`is_cash` in the database, 0 or 1). It is returned by `GET /api/accounts`, set on `POST /api/accounts` and changed with `PATCH /api/accounts/{id}`:

```json
{"isCash": true}
```

Only an asset account that is not a group can carry the flag. Anything else is refused with status 422 and code `bad_cash`:

- a liability, equity, income or expense account: "only an asset account can be a cash or bank account"
- a group account: "a group account cannot be a cash or bank account; mark the accounts under it"

The starter chart flags `1110 Cash on hand` and `1120 Bank account`. Migration `0018_account_cash.sql` adds the column with 0 for every account that already exists, so an older company has no flagged account until someone marks one.

## The preference

The company preference `cash.accounts` has three values:

| value | accounts counted |
|---|---|
| `flagged` | only accounts with `isCash` |
| `named` | non-group asset accounts whose name contains "cash" or "bank", in any case |
| `auto` | the flagged accounts when at least one account is flagged, otherwise the `named` rule |

`auto` is the default. A new company starts with 1110 and 1120 flagged, so `auto` counts the flags. An older company upgraded from before the flag has none, so `auto` falls back to the names and its figure does not change. As soon as one account is flagged, `auto` counts only the flagged accounts; flag every cash and bank account at once, or choose `named` until that is done.

## Reading the figure

`GET /api/reports/balances` keeps `asOf` and `accounts` (each row now also carries `isCash`) and adds `cash`:

```json
"cash": {
  "preference": "auto",
  "rule": "flagged",
  "total": 307500,
  "accounts": [
    {"code": "1110", "name": "Cash on hand", "currency": "USD", "balance": 50000},
    {"code": "1120", "name": "Bank account", "currency": "USD", "balance": 250000},
    {"code": "1125", "name": "Petty float", "currency": "USD", "balance": 7500}
  ]
}
```

`rule` is `flagged` or `named`, never `auto`: it says which rule `auto` resolved to. Amounts are minor units, debit minus credit, as of `asOf`. `totals: [{currency, total}]` gives one figure per currency that has cash; `total` is that figure when there is one currency and is left out when there are more, since they cannot be added.

## Switching

Read the preference with `GET /api/reports/cash-rule` (permission `reports.read`) and change it with `PUT /api/reports/cash-rule` (permission `settings.manage`):

```json
{"preference": "named"}
```

Both answer `{"preference": "...", "options": ["auto", "flagged", "named"]}`. Any other value is refused with 422 `bad_preference`. The change is stored in the `settings` table under `cash.accounts` and audited as `settings.update`.
