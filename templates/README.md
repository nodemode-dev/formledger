# Document templates

Starting points for FormLedger's Templates screen: each `.json` file here is one document template in exactly the shape `POST /api/templates` takes (`kind`, `name`, `description`, `category`, `termsDays`, `notes`, `lines`). Once loaded, a template shows on the Templates screen, and Use opens a new draft from it.

| Kind | Files |
| --- | --- |
| Sales invoices (trades, services, food, products) | 20 |
| Quotes | 8 |
| Sales orders | 5 |
| Purchase orders | 6 |
| Supplier bills (purchase invoices) | 9 |

Every line is a free line booked to an account of the starter chart (4100 Sales, 4900 Other income, 5100 Purchases and cost of sales, 5200 Freight in, 6100 Rent, 6300 Utilities, 6400 Office supplies, 6500 Bank charges), so a template loads into any company that started from the starter chart. Change the prices, quantities and words to your own once it is loaded.

## Load one

With FormLedger running and an app token in `FORMLEDGER_TOKEN` (`./formledger cli token` says how to make one):

```
curl -s -X POST http://127.0.0.1:8340/api/templates \
  -H "Authorization: Bearer $FORMLEDGER_TOKEN" -H "Content-Type: application/json" \
  --data @templates/consulting-day-rate.json
```

All of them:

```
for f in templates/*.json; do curl -s -o /dev/null -w "%{http_code} $f\n" -X POST http://127.0.0.1:8340/api/templates \
  -H "Authorization: Bearer $FORMLEDGER_TOKEN" -H "Content-Type: application/json" --data @"$f"; done
```

Licence Apache-2.0, as FormLedger. Written for FormLedger by nodemode.ai; no third-party content.
