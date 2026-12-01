# Demos

Three complete, invented small companies, each a FormLedger data folder with three months of posted work (September to November 2026): sales and purchase documents, goods in and out of stock, payments both ways, and the reports that follow from them. Every company, person and address is fictional; email addresses use the reserved `.example` domain.

| Folder | Company | What it shows |
| --- | --- | --- |
| `larkspur-cafe` | Larkspur Lane Cafe | catering and wholesale beans with sales tax, stock bought and delivered, rent and utilities |
| `halftone-studio` | Halftone Field Design Studio | project work billed as deposit and balance, day rates, prints sold from stock |
| `ironbark-hardware` | Ironbark Hardware and Supply | three wholesalers into stock, trade accounts and counter sales, freight |

## Open one

Opening a data folder writes to it, so open a copy:

```
cp -R demos/larkspur-cafe/data /tmp/larkspur-cafe
FORMLEDGER_DATA=/tmp/larkspur-cafe ./formledger
```

Then sign in at http://127.0.0.1:8340 with the email in the demo's `about.json` and the password `formledger-demo`. Home shows the balances and the last invoices; Reports holds the trial balance, profit and loss and balance sheet for the period.

Each folder's `about.json` names the demo, describes it and gives its licence (Apache-2.0, as FormLedger) and credit.
