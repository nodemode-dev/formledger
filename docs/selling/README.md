# Selling · the pages and a walk from a quote to a paid invoice

The selling chain: customers, items and tax rates; a quote, a sales order made from it, a sales invoice made from the order, and a payment received against the invoice; and the receivables read over all of them.

## Pages

| Page | What it covers |
| --- | --- |
| [customers.md](customers.md) | customers, their currency, receivable account and payment terms |
| [items.md](items.md) | items for sale, price, income account, default tax rate |
| [tax.md](tax.md) | tax rates in basis points and their payable account |
| [documents.md](documents.md) | the sales document tables, drafts, totals and number series |
| [quotes-orders.md](quotes-orders.md) | confirming, cancelling and amending quotes and orders, making an order |
| [invoices.md](invoices.md) | making an invoice from an order, posting it, cancelling it |
| [payments.md](payments.md) | payments received, allocation to invoices, posting and cancelling |
| [receivables.md](receivables.md) | a customer's balance, statements, ageing, the tie to the ledger |

## A worked walk

Every request carries `Authorization: Bearer fl_...` (an app token, see `docs/ledger/cli.md`). The amounts are whole cents. The figures below are from a run on a fresh data folder on 2026-11-27, after `POST /api/accounts/starter` and `POST /api/fiscal-years` `{"name":"FY2026","startDate":"2026-01-01","endDate":"2026-12-31"}`.

1. A tax rate, an item and a customer.

```
POST /api/tax-rates  {"code":"ST8","name":"Sales tax 8%","rateBp":800,"payableAccount":"2120"}
POST /api/items      {"code":"W1","name":"Widget","salePrice":12500,"incomeAccount":"4100","taxRate":"ST8","currency":"USD"}
POST /api/customers  {"code":"ACME","name":"Acme Corp","receivableAccount":"1200","paymentTermsDays":30}
```

2. A quote for four widgets, confirmed. The server computes the totals: subtotal 50000, tax 4000, total 54000.

```
POST /api/sales/docs  {"kind":"quote","date":"2026-11-02","customer":"ACME","lines":[{"item":"W1","quantityMilli":4000}]}
POST /api/sales/docs/{quote}/confirm            -> number SQ-2026-000001, status posted
```

3. An order made from the quote, confirmed. Quotes and orders write nothing to the ledger.

```
POST /api/sales/docs/{quote}/make-order         -> a draft order with sourceId = the quote
POST /api/sales/docs/{order}/confirm            -> number SO-2026-000001
```

4. An invoice made from the order and posted. The due date is the invoice date plus the customer's terms.

```
POST /api/sales/docs/{order}/make-invoice  {"date":"2026-11-03"}   -> dueDate 2026-12-03
POST /api/sales/invoices/{invoice}/post                            -> number SI-2026-000001
```

The posting writes one journal entry:

```
JE-2026-000001 2026-11-03 Invoice SI-2026-000001
    1200 Accounts receivable  debit  540.00
    4100 Sales                       credit 500.00
    2120 Sales tax payable           credit  40.00
```

`GET /api/receivables/customers/ACME` now answers balance 54000 with SI-2026-000001 open for 54000.

5. A payment received for the whole total, posted with its allocation.

```
POST /api/sales/payments  {"customer":"ACME","date":"2026-11-20","amount":54000,"deposit":"1120"}
POST /api/sales/payments/{payment}/post  {"allocations":[{"invoice":"{invoice}","amount":54000}]}   -> PR-2026-000001
```

```
JE-2026-000002 2026-11-20 Payment PR-2026-000001 from ACME
    1120 Bank account         debit  540.00
    1200 Accounts receivable         credit 540.00
```

The customer's balance is zero with nothing open; `GET /api/receivables/reconcile` answers customers 0, ledger 0, difference 0.

6. Undoing it: cancel the payment, then the invoice (an invoice with allocations from posted payments is refused, see invoices.md).

```
POST /api/sales/payments/{payment}/cancel   -> JE-2026-000003: 1120 credit 540.00, 1200 debit 540.00
POST /api/sales/invoices/{invoice}/cancel   -> JE-2026-000004: 1200 credit 540.00, 4100 debit 500.00, 2120 debit 40.00
```

The customer's balance is zero with nothing open, the trial balance shows nothing on 1120, 1200, 2120 and 4100, and reconcile still answers a difference of zero. The statement keeps the history:

```
formledger cli receivables statement ACME --table
DATE        NUMBER          KIND               DEBIT   CREDIT  BALANCE
                            Opening                            0.00
2026-11-03  SI-2026-000001  invoice            540.00          540.00
2026-11-20  PR-2026-000001  payment                    540.00  0.00
2026-11-27  PR-2026-000001  payment_cancelled  540.00          540.00
2026-11-27  SI-2026-000001  invoice_cancelled          540.00  0.00
                            Closing                            0.00
```

An ageing as of a day before the cancellations still shows the invoice, because on that day it was owed.
