# CSV export

Every list and report can be downloaded as CSV.

    GET /api/export/NAME.csv?PARAM=VALUE...
    ./formledger cli export NAME [--out FILE] [--token-file FILE] [--PARAM VALUE]...

The command line fetches the same route with the app token (`FORMLEDGER_TOKEN` or `--token-file`, server from `FORMLEDGER_URL`) and writes the bytes unchanged, to standard output or to `--out FILE`. Every flag other than `--out` and `--token-file` is passed on as a query parameter: `--account 1110` becomes `?account=1110`.

## How it works

The export route runs the list or report's own JSON route inside the server, with the caller's own session or token. So each export takes exactly the query parameters of its JSON route and is guarded by exactly the same permission; a refusal or a bad parameter answers that route's own status and JSON error body. An unknown name answers `404` with `{"error":{"code":"not_found","message":"no such export"}}`. Without a session it answers `401`.

A list is read to the end: the export follows `nextCursor` (or `next`) page by page until it is empty, so the file holds every row, not the first page. `cursor` is ignored if given; `limit` only sets the page size.

## The file

- RFC 4180 through Go `encoding/csv`: comma separated, CRLF line ends, a field with a comma, quote or line break is quoted and its quotes doubled.
- UTF-8 with no byte order mark.
- `Content-Type: text/csv; charset=utf-8` and `Content-Disposition: attachment; filename="NAME-YYYY-MM-DD.csv"`, the date being today in US Eastern time.
- One header row of lower_snake_case names, taken from the JSON field names in their JSON order (`taxTotal` becomes `tax_total`, `days1to30` becomes `days_1_to_30`). A nested object is spread into prefixed columns (`account` in the general ledger gives `account_code`, `account_name` and so on). Nested lists (document lines, allocations) are left out.
- Report-wide values (`as_of`, `from`, `to`, `by`, the ledger's `account_*`) are repeated on every row so each row stands alone.
- Dates are YYYY-MM-DD. A time stamp field (`created_at`, `posted_at` and the like) is written as its US Eastern date; an empty one is an empty cell.
- Money is a plain decimal in major units of the row's currency, with a leading `-` when negative: never a thousands separator, never a currency sign. Every row with money carries a `currency` column. The money fields are `debit`, `credit`, `balance`, `amount`, `total`, `subtotal`, `tax_total`, `opening`, `closing`, `value`, `unit_cost`, `current`, the ageing buckets, `allocated`, `unallocated`, `outstanding` and any field ending in `price` or `amount`.
- Other numbers (`rate_bp`, `quantity_milli`, `payment_terms_days`, `line_count`) are written as the JSON integer. Booleans are `true` or `false`.
- Formula guard: a cell in a TEXT column (a JSON string, such as a name, memo or code) that starts with `=`, `+`, `-` or `@` is written with a single quote in front, so a spreadsheet shows it as text and does not run it as a formula. `=HYPERLINK("x")` is written `'=HYPERLINK("x")`. Numbers and amounts are never changed, so `-60.15` stays a number.
- A list with no rows has no field names to read, so its file is the single header `empty`.

## Names

Columns are listed in file order. `*` marks money.

| Name | JSON route | Parameters | Permission | Columns |
|---|---|---|---|---|
| quotes | `/api/sales/docs?kind=quote` | status, customer, limit | reports.read | id, kind, number, date, due_date, customer_id, customer, customer_name, currency, status, source_id, amends_id, subtotal*, tax_total*, total*, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at, line_count |
| sales-orders | `/api/sales/docs?kind=order` | as quotes | as quotes | as quotes |
| sales-invoices | `/api/sales/docs?kind=invoice` | as quotes | as quotes | as quotes |
| purchase-orders | `/api/purchase/docs?kind=order` | status, supplier, limit | as its JSON route | id, kind, number, date, due_date, supplier_id, supplier, supplier_name, currency, status, source_id, amends_id, warehouse_id, warehouse, supplier_ref, subtotal*, tax_total*, total*, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at, line_count |
| purchase-invoices | `/api/purchase/docs?kind=invoice` | as purchase-orders | as purchase-orders | as purchase-orders |
| goods-receipts | `/api/purchase/docs?kind=receipt` | as purchase-orders | as purchase-orders | as purchase-orders |
| delivery-notes | `/api/delivery/notes` | status, order, limit (default 500) | reports.read | id, number, date, sales_order_id, customer_id, warehouse_id, status, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at, value*, currency |
| payments-in | `/api/sales/payments` | as its JSON route | as its JSON route | id, number, date, customer_id, customer, currency, amount*, deposit_account_id, deposit, status, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at, allocated*, unallocated* |
| payments-out | `/api/purchase/payments` | as its JSON route | as its JSON route | id, number, date, supplier_id, supplier, currency, amount*, paid_from_account_id, paid_from, status, journal_entry_id, memo, created_by, created_at, posted_by, posted_at, cancelled_by, cancelled_at, allocated*, unallocated* |
| customers | `/api/customers` | as its JSON route | as its JSON route | id, code, name, email, phone, address, tax_id, currency, receivable_account_id, receivable_account, payment_terms_days, active, created_at, updated_at |
| suppliers | `/api/suppliers` | as its JSON route | as its JSON route | id, code, name, email, phone, address, tax_id, currency, payable_account_id, payable_account, payment_terms_days, active, created_at, updated_at |
| items | `/api/items` | as its JSON route | as its JSON route | id, code, name, description, unit, sale_price*, currency, income_account_id, income_account, tax_rate_id, tax_rate, active, created_at, updated_at |
| tax-rates | `/api/tax-rates` | as its JSON route | as its JSON route | id, code, name, rate_bp, payable_account_id, payable_account, active, created_at, updated_at |
| warehouses | `/api/warehouses` | as its JSON route | as its JSON route | id, code, name, active, created_at, updated_at |
| accounts | `/api/accounts` | as its JSON route | as its JSON route | id, code, name, type, parent_id, parent_code, is_group, currency, active, created_at, updated_at |
| trial-balance | `/api/reports/trial-balance` | asOf, groups | reports.read | as_of, account_id, code, name, type, currency, is_group, parent_id, debit*, credit* |
| general-ledger | `/api/reports/general-ledger` | account (required), from, to | reports.read | account_account_id, account_code, account_name, account_type, account_currency, account_is_group, from, to, date, number, entry_id, line_no, memo, debit*, credit*, balance*, currency |
| receivables-ageing | `/api/receivables/ageing` | as its JSON route (asOf, by) | as its JSON route | as_of, by, customer_id, code, name, currency, current*, days_1_to_30*, days_31_to_60*, days_61_to_90*, over_90*, unallocated*, total* |
| payables-ageing | `/api/payables/ageing` | as its JSON route (asOf, by) | as its JSON route | as_of, by, supplier_id, code, name, currency, current*, days_1_to_30*, days_31_to_60*, days_61_to_90*, over_90*, unallocated*, total* |
| stock-balance | `/api/stock/balances` | as its JSON route | as its JSON route | as_of, then the balance row fields |
| profit-and-loss | `/api/reports/profit-and-loss` | from, to | reports.read | from, to, section (income or expense), account_id, code, name, currency, amount* |
| balance-sheet | `/api/reports/balance-sheet` | asOf | reports.read | as_of, section (asset, liability or equity), account_id, code, name, currency, amount* |

Report totals are not written as rows: the sum of a money column over the file equals the JSON route's total (trial balance debit and credit, each statement section, each ageing currency).
