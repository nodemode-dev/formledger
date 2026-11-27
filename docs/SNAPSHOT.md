# The FormCel snapshot

`./formledger report snapshot` writes a plain SQLite file with its own flat schema, made for analysis in FormCel or any other tool that opens SQLite. It is not a copy of the live tables: names are resolved (account codes, party codes, item codes, document numbers), so one `SELECT` with a `GROUP BY` gives rows ready to pivot.

## Command

```
FORMLEDGER_DATA=/path/to/data ./formledger report snapshot [--out FILE] [--force]
```

- `--out FILE` · where to write. Default `formledger-snapshot-YYYY-MM-DD.sqlite` in the current folder, dated in the company's time zone.
- `--force` · replace FILE if it exists. Without it an existing file is refused (exit 2).
- The data folder is read from `FORMLEDGER_DATA`, as for `serve`.
- The command opens the database itself, so it refuses while a FormLedger server holds the data folder (exit 2, "FormLedger is already running on ..."). Stop the server, write the snapshot, start it again. The command holds the same lock while it works, so a server cannot start halfway through.
- It prints the file path and the row count of each table.

## Guarantees

- Consistent: every table is read inside one read transaction on the live database, so all tables show the same moment.
- Whole or nothing: the file is written under a hidden temporary name in the same folder (`.FILE.partPID`) and renamed into place only when complete. A reader never sees half a file; a failed run leaves no file.
- Plain: never encrypted, `journal_mode=DELETE`, no `-wal` or `-shm` files left behind, `ANALYZE` and `VACUUM` run. Any SQLite reader opens it read only (`file:FILE?mode=ro`).
- `PRAGMA user_version` holds the snapshot schema version.
- File mode `0600`.
- Nothing private: no users, sessions, API tokens, invites, password or token hashes, audit rows, secrets, or settings other than the company name. Who created or posted a record is left out.

## Schema version rule

The schema version is `1`, in `meta.schema_version` and `PRAGMA user_version`. It goes up by one when a table or column is removed or renamed, or when the meaning or unit of a column changes. Adding a new table, a new column at the end of a table, or a new value in a text column such as `doc_type` does not bump it, so a reader should name its columns and not use `SELECT *` by position. `meta.ledger_schema` is the live database migration number at the time of the snapshot and is for support only.

## Money and quantities

- Every amount comes twice. `X_minor` is an exact INTEGER in minor units (cents for USD). `X` without the suffix is REAL in major units: `X_minor / currencies.scale`. Pivot on `X`; when an exact total matters, sum `X_minor` and divide once.
- Every row that holds money has a `currency` column. The base currency is in `meta.base_currency`.
- Quantities: `quantity_milli` is an exact INTEGER in thousandths; `quantity` is `quantity_milli / 1000.0`.
- Dates are TEXT `YYYY-MM-DD`; `month` is TEXT `YYYY-MM`, ready to pivot on.

## Tables

### meta

Key and value pairs, both TEXT.

| key | meaning |
|---|---|
| schema_version | snapshot schema version, see the rule above |
| app_name | `FormLedger` |
| app_version | version of the program that wrote the file |
| ledger_schema | live migration number |
| company_name | the company name setting |
| base_currency | the currency most accounts use |
| time_zone | the company's time zone (`America/New_York`) |
| created_at | when the snapshot was written, local time, `YYYY-MM-DD HH:MM:SS ZZZ` |
| created_at_iso | the same moment, RFC 3339 with offset |
| created_at_utc | the same moment, RFC 3339 in UTC |
| money_rule | one line restating the money rule |

### currencies

| column | type | meaning |
|---|---|---|
| code | TEXT | ISO 4217 code |
| exponent | INTEGER | digits after the decimal point |
| scale | INTEGER | `10 ^ exponent`, the divisor from minor to major units |

### accounts

| column | type | meaning |
|---|---|---|
| code | TEXT | account code, the key used everywhere else |
| name | TEXT | account name |
| type | TEXT | `asset`, `liability`, `equity`, `income` or `expense` |
| normal_side | TEXT | `debit` for asset and expense, `credit` for the rest |
| parent_code | TEXT | code of the parent group, NULL at the top |
| is_group | INTEGER | 1 for a group account that takes no postings |
| currency | TEXT | account currency |
| active | INTEGER | 1 when active |
| is_cash | INTEGER | 1 when the account is flagged as a cash or bank account, see `docs/ledger/cash-accounts.md` |

### fiscal_periods

| column | type | meaning |
|---|---|---|
| fiscal_year | TEXT | fiscal year name |
| period | TEXT | period name |
| start_date | TEXT | first day |
| end_date | TEXT | last day |
| status | TEXT | `open` or `locked` |

### warehouses

| column | type | meaning |
|---|---|---|
| code | TEXT | warehouse code |
| name | TEXT | warehouse name |
| active | INTEGER | 1 when active |

### parties

Customers and suppliers in one table.

| column | type | meaning |
|---|---|---|
| kind | TEXT | `customer` or `supplier` |
| code | TEXT | party code, unique within a kind |
| name | TEXT | party name |
| email, phone, address, tax_id | TEXT | contact details as entered |
| currency | TEXT | party currency |
| account_code | TEXT | receivable account of a customer, payable account of a supplier |
| payment_terms_days | INTEGER | days from document date to due date |
| active | INTEGER | 1 when active |

### items

| column | type | meaning |
|---|---|---|
| code | TEXT | item code |
| name, description, unit | TEXT | as entered |
| currency | TEXT | price currency |
| sale_price, sale_price_minor | REAL, INTEGER | list sale price |
| purchase_price, purchase_price_minor | REAL, INTEGER | standard purchase price, NULL when the item has no stock settings |
| income_account_code | TEXT | income account for sales |
| tax_code | TEXT | default tax rate code, NULL for none |
| tax_rate_percent | REAL | that rate in percent |
| stocked | INTEGER | 1 when stock is tracked |
| inventory_account_code, cogs_account_code | TEXT | stock accounts, NULL when not set |
| active | INTEGER | 1 when active |

### ledger_lines

One row per line of every journal entry that counts in the ledger: posted entries, and cancelled entries together with the reversal that cancelled them (the pair nets to zero, as in the app's trial balance). Drafts are left out.

| column | type | meaning |
|---|---|---|
| entry_number | TEXT | journal entry number |
| entry_date | TEXT | posting date |
| month | TEXT | `YYYY-MM` of entry_date |
| fiscal_year, period | TEXT | fiscal year and period names |
| line_no | INTEGER | line number inside the entry |
| account_code, account_name, account_type | TEXT | the account posted to |
| doc_type | TEXT | the document that made the entry: `sales_invoice`, `purchase_receipt`, `purchase_invoice`, `payment_received`, `payment_made`, `delivery_note`, or `journal` for a manual entry |
| doc_number | TEXT | that document's number, or the entry number for a manual entry; a reversal carries the number of what it reverses, so the pair groups together |
| party_kind, party_code, party_name | TEXT | the customer or supplier of the document, NULL for a manual entry |
| description | TEXT | line memo, or the entry memo when the line has none |
| currency | TEXT | entry currency |
| debit, credit, amount | REAL | major units; `amount = debit - credit` |
| debit_minor, credit_minor, amount_minor | INTEGER | the same in minor units |
| entry_status | TEXT | `posted` or `cancelled` |
| is_reversal | INTEGER | 1 when the entry reverses a cancelled one |

Indexes: `entry_date`; `account_code, entry_date`; `month, account_code`; `party_kind, party_code`.

### documents

One row per sales and purchase document and delivery note, every status.

| column | type | meaning |
|---|---|---|
| doc_id | TEXT | stable internal id, joins to document_lines and allocations |
| doc_type | TEXT | `sales_quote`, `sales_order`, `sales_invoice`, `purchase_order`, `purchase_receipt`, `purchase_invoice`, `delivery_note` |
| number | TEXT | document number, NULL for a draft |
| doc_date, month, due_date | TEXT | dates |
| party_kind, party_code, party_name | TEXT | customer or supplier |
| warehouse_code | TEXT | warehouse of a purchase document or delivery note |
| source_number | TEXT | number of the document it was made from (order of a receipt or delivery note) |
| status | TEXT | `draft`, `posted` or `cancelled` |
| currency | TEXT | document currency |
| subtotal, tax_total, total (and `_minor`) | REAL, INTEGER | totals; for a delivery note the stock value at cost, with no tax |
| memo | TEXT | as entered |

### document_lines

| column | type | meaning |
|---|---|---|
| doc_id, doc_type, doc_number, doc_date, month, status | | copied from the document so a line pivots alone |
| party_kind, party_code | TEXT | copied from the document |
| line_no | INTEGER | line number |
| item_code, item_name | TEXT | item, NULL for a free text line |
| description | TEXT | line text |
| account_code | TEXT | income account (sales) or expense account (purchase), NULL for a delivery note |
| tax_code | TEXT | tax rate code |
| currency | TEXT | document currency |
| quantity, quantity_milli | REAL, INTEGER | quantity |
| unit_price, line_subtotal, line_tax, line_total (and `_minor`) | REAL, INTEGER | line money; for a delivery note the unit cost and value |

### payments

Payments received from customers and made to suppliers.

| column | type | meaning |
|---|---|---|
| payment_id | TEXT | stable internal id |
| direction | TEXT | `received` or `made` |
| number | TEXT | payment number, NULL for a draft |
| pay_date, month | TEXT | dates |
| party_kind, party_code, party_name | TEXT | customer or supplier |
| account_code | TEXT | bank or cash account |
| status | TEXT | `draft`, `posted` or `cancelled` |
| currency | TEXT | payment currency |
| amount, allocated, unallocated (and `_minor`) | REAL, INTEGER | amount, the part allocated to invoices, the rest |
| memo | TEXT | as entered |

### allocations

| column | type | meaning |
|---|---|---|
| direction | TEXT | `received` or `made` |
| payment_id, payment_number, payment_status, pay_date | | the payment |
| invoice_id, invoice_number | TEXT | the invoice it settles (doc_id and number in documents) |
| party_kind, party_code | TEXT | customer or supplier |
| currency | TEXT | payment currency |
| amount, amount_minor | REAL, INTEGER | amount allocated |

### stock_moves

One row per stock move, append only, in order.

| column | type | meaning |
|---|---|---|
| seq | INTEGER | global order of moves |
| move_date, month | TEXT | dates |
| item_code, item_name | TEXT | item |
| warehouse_code, warehouse_name | TEXT | warehouse |
| source_kind | TEXT | what made the move, as the app records it |
| source_number | TEXT | number of the receipt, delivery note or document behind it |
| is_reversal | INTEGER | 1 when the move reverses another |
| currency | TEXT | item currency |
| quantity, quantity_milli | REAL, INTEGER | signed: in is positive, out is negative |
| unit_cost, value (and `_minor`) | REAL, INTEGER | cost per unit and signed value of the move |

## Example SELECTs to pivot

Profit and loss by month (income positive, expense negative; pivot month across, account down):

```sql
SELECT month, account_type, account_code, account_name, ROUND(SUM(credit - debit), 2) AS amount
FROM ledger_lines WHERE account_type IN ('income', 'expense')
GROUP BY month, account_code ORDER BY month, account_code;
```

Receivables by customer:

```sql
SELECT l.party_code, l.party_name, ROUND(SUM(l.amount), 2) AS balance
FROM ledger_lines l
JOIN parties p ON p.kind = 'customer' AND p.code = l.party_code AND p.account_code = l.account_code
GROUP BY l.party_code, l.party_name HAVING SUM(l.amount_minor) <> 0 ORDER BY balance DESC;
```

Sales by item and month:

```sql
SELECT month, item_code, item_name, SUM(quantity) AS quantity, ROUND(SUM(line_subtotal), 2) AS net_sales
FROM document_lines WHERE doc_type = 'sales_invoice' AND status = 'posted'
GROUP BY month, item_code ORDER BY month, item_code;
```

Stock on hand and value by warehouse:

```sql
SELECT warehouse_code, warehouse_name, item_code, SUM(quantity) AS quantity, ROUND(SUM(value), 2) AS value
FROM stock_moves GROUP BY warehouse_code, item_code
HAVING SUM(quantity_milli) <> 0 ORDER BY warehouse_code, item_code;
```

Sales by customer by month (posted invoices only, so a cancelled invoice drops out; pivot month across, customer down):

```sql
SELECT month, party_code AS customer_code, party_name AS customer_name, COUNT(*) AS invoices,
	ROUND(SUM(subtotal), 2) AS net_sales, ROUND(SUM(tax_total), 2) AS tax, ROUND(SUM(total), 2) AS gross_sales
FROM documents WHERE doc_type = 'sales_invoice' AND status = 'posted'
GROUP BY month, party_code ORDER BY month, party_code;
```

Trial balance as of a date, equal to the app's own:

```sql
SELECT account_code, account_name, SUM(debit_minor) - SUM(credit_minor) AS net_minor
FROM ledger_lines WHERE entry_date <= '2026-12-31'
GROUP BY account_code HAVING net_minor <> 0 ORDER BY account_code;
```

`ROUND(..., 2)` suits two digit currencies; for an exact total sum the `_minor` column and divide by `currencies.scale`.

## Opening it in FormCel

FormCel reads a SQLite file as a data source with one SELECT (its `README.md`, "SQLite as a data source"). In the window, a query's Source list has "SQLite database (SELECT)": give the snapshot's full path, paste one of the SELECTs above, leave "Allow saving to this database" off, then pivot the result (a pivot step on `month` with values `amount`, or a PivotTable on the loaded table). The window path was not run here; the engine path below was.

The same thing without the window, through FormCel's own query engine (`backend/app/services/pquery.py`: `sqlite_table`, `run`, and the `pivot` step), from a FormCel checkout's `backend` folder:

```python
from app.services import pquery
sql = "SELECT month, account_type, account_code, account_name, ROUND(SUM(credit - debit), 2) AS amount FROM ledger_lines WHERE account_type IN ('income', 'expense') GROUP BY month, account_code ORDER BY month, account_code"
out = pquery.run({"source": {"kind": "sqlite", "path": "/path/formledger-snapshot-2026-11-27.sqlite", "sql": sql},
                  "steps": [{"op": "pivot", "column": "month", "values": "amount", "agg": "sum"}]}, {})
```

On a company with twelve months of invoices and rent, the profit and loss SELECT returned 24 rows, and the pivot returned one row per account (`4100 Sales`, `6100 Rent`) with a column per month `2026-01` to `2026-12`. FormCel read the snapshot as written: no pragma, type, journal mode or column name had to change. FormCel's `run` marks text that looks like a number with a leading `'` (so `4100` stays text in a cell); that is FormCel's cell convention, not part of the file.
