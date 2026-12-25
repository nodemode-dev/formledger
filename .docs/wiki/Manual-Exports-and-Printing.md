# Manual: Exports, printing and snapshots

Three ways to take figures out of FormLedger: a CSV of any list or report, a PDF of a document, and a read-only SQLite snapshot of the books for analysis. Deeper notes: `docs/EXPORT.md`, `docs/PRINT.md` and `docs/SNAPSHOT.md`.

## CSV

**Export CSV** on any list or report, or **File > Export CSV...**, downloads what the screen shows, every row (not just the first page), as `NAME-YYYY-MM-DD.csv` dated in US Eastern time. The file is plain RFC 4180 CSV in UTF-8. Your role decides what you may export: a list you cannot read cannot be exported ("Your role cannot export this list.").

From the command line: `./formledger cli export NAME [--out FILE]` with an app token.

## Printing and PDFs

**Print** on a document, or **File > Print...** (Ctrl+Alt+P, Cmd+Option+P on a Mac), makes a PDF of the open quote, sales order, sales invoice, purchase order, purchase invoice or goods receipt. FormLedger draws a plain page itself, Letter for documents in USD and A4 for every other currency. When FormTxt, the family's document app, is running and set up for it, FormTxt draws the page instead; if FormTxt refuses, the plain page is used and you are told. Your company's name stands at the top once the owner has set it in Preferences > Company; until then that place is empty and FormLedger says so after printing.

A draft prints too, named for its kind (for example `invoice-draft.pdf`), since it has no number yet. A customer statement prints from the command line: `./formledger cli print` (see `docs/PRINT.md`).

## Snapshots

**File > Write Snapshot** (owner only) writes a plain SQLite file of the books, `formledger-snapshot-YYYY-MM-DD.sqlite`, made for analysis in FormCel or any tool that opens SQLite. A notice says where it was written and how many tables and rows it holds. Names are resolved (account, party and item codes, document numbers), so one query with a GROUP BY gives rows ready to pivot.

A snapshot is never encrypted and holds nothing private: no users, sessions, tokens, audit rows, secrets or who posted what. Keep it somewhere safe all the same, because it holds every figure.

From the command line, with the server stopped: `FORMLEDGER_DATA=/path/to/data ./formledger report snapshot [--out FILE] [--force]`.

## Where files go

| Where | CSV and PDF | Snapshot |
| --- | --- | --- |
| Desktop app | Straight into your Downloads folder under a free name; no dialog | Written by the server; the notice gives the path |
| Browser | The browser's downloads | Written by the server; the notice gives the path |
| Android | The system's save sheet (Android's ACTION_CREATE_DOCUMENT): you choose where and under which name, up to 50 MB | Handed to the same save sheet |

On Android, **Print** opens Android's print service, where you can also save as PDF.

## Related

[[User-Manual]] · [[Manual-Ledger-and-Reports]] · [[Manual-Android]]
