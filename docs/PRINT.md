# Printing documents as PDF

FormLedger draws a plain PDF of a sales or purchase document itself, with no other program installed. When FormTxt is running and set up for it, FormTxt draws the page instead (see FormTxt below).

## What can be printed

| Kind | Document |
| --- | --- |
| `quote` | sales quote |
| `order` | sales order |
| `invoice` | sales invoice |
| `purchase-order` | purchase order |
| `purchase-invoice` | purchase invoice |
| `goods-receipt` | goods receipt |

A customer statement prints at `GET /api/print/statement/{customer code or id}.pdf`. The query (`from`, `to`) passes through to `GET /api/receivables/statement` unchanged, and the page shows the customer, the period, the opening balance, one row per invoice, payment or cancellation (date, number, description, debit, credit, running balance) and the closing balance. The statement route gives no ageing, so the page has none. `./formledger cli print statement CODE [--from DATE] [--to DATE] [--out FILE]` writes the same bytes, and the file is named `statement-CODE-TO.pdf`. Its PDF dates are the `to` date, so reruns are byte-identical.

## Address and command

`GET /api/print/{kind}/{number}.pdf` answers `application/pdf` as an attachment named after the document number. A draft has no number yet: ask for it by its id and the file is named `invoice-draft.pdf` (or the kind's name). The route reads the document through its own JSON route, so it needs exactly the permission that reading the document needs, and answers that route's refusal unchanged.

`./formledger cli print KIND NUMBER [--out FILE] [--token-file FILE] [--plain]` fetches the same address with the app token (`FORMLEDGER_TOKEN` or `--token-file`, server at `FORMLEDGER_URL`) and writes the same bytes to standard output or `FILE`.

The same document gives the same bytes every time: the PDF's creation and change dates are the document's latest of created, posted and cancelled time.

## The page

Letter for documents in USD, A4 for every other currency; there is no page size setting yet. The page carries the company name (the instance name), the document kind, number, date, due date, currency and status, the customer or supplier, a line table (item, description, quantity, unit price, tax rate, amount before tax) whose header repeats on every page and whose rows wrap, the subtotal, tax and total from the document itself, the notes, and "Page N of M". Drafts carry "DRAFT" and cancelled documents "CANCELLED" across every page. Amounts use the app's own money formatting with thousands separators.

## Fonts and characters

The page uses the PDF core font Helvetica in the Windows-1252 code page, so Latin-1 letters and the usual quotes, dashes and the euro sign print as written. Any other character (Greek, Cyrillic, Chinese, Polish `ł` and so on) is printed visibly as its code, for example `[U+03A9]`, never dropped. No font file ships with FormLedger: the Inter files the window uses are WOFF2, which the PDF library cannot read, and form.md's approach (embedding the Go fonts from `golang.org/x/image`) would add a dependency.

## FormTxt

Rendering goes through a list of renderers, each of which draws a document and a statement, or answers "not available" so the next one is tried. The FormTxt renderer is first and the plain one is last. The response carries `X-FormLedger-Renderer: formtxt` or `plain`, and `./formledger cli print` prints `printed by the plain renderer` (or `formtxt`) on standard error. `--plain` on the command, or `?renderer=plain` on the address, skips FormTxt; `FORMLEDGER_PRINT=plain` in the server's environment skips it for every print.

**Status: unverified.** The FormTxt renderer is built against FormTxt's documented `report run` route and has never produced a PDF here. What it does:

- It finds FormTxt the way FormTxt's own tools do (`setup/report.py`, `setup/catalogue.py`): the engine at `http://127.0.0.1:$FORMTXT_ENGINE_PORT`, port `8210` when unset. There is no discovery file.
- It posts to `/api/reports/run` with the data as `records` (one record per line, the document's header fields repeated on each: `company`, `title`, `number`, `date`, `dueDate`, `customer`, `customerName`, `supplier`, `supplierName`, `currency`, `status`, `memo`, `subtotal`, `taxTotal`, `total`, then `item`, `description`, `quantity`, `unitPrice`, `taxRate`, `lineSubtotal`; a statement's are `customer`, `customerName`, `currency`, `from`, `to`, `opening`, `closing`, then `lineDate`, `event`, `reference`, `debit`, `credit`, `balance`), `mode` `list`, `format` `pdf`, and `out` a file in a fresh temporary folder that it reads back and removes. Amounts arrive formatted, as on the plain page.
- The template is a FormTxt document id, named per kind in the server's environment: `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE`, `_QUOTE`, `_ORDER`, `_PURCHASE_ORDER`, `_PURCHASE_INVOICE`, `_GOODS_RECEIPT`, `_STATEMENT`. A kind with no template goes to the plain renderer.
- Any failure (no engine, a refusal, a timeout of 45 seconds, a file that is not a PDF) goes to the plain renderer.

Why no templates ship and why it could not be shown: FormTxt's report route merges into a document that already lives in FormTxt's own store, and creating a document there is answered only by the FormTxt window (`POST /api/documents` answers `Only the FormTxt window can do this`). The route also asks the person **Allow outside agents?** in the open window before it writes a file (FormTxt `README.md`, Mail merge and list reports; `backend/app/routers/reports.py` `run`; `backend/app/routers/mcp.py` `consent`). With FormTxt's engine running and no window, it answers 403 `No FormTxt window is open`, and FormLedger prints with the plain renderer. A person who wants FormTxt pages makes a template in the FormTxt window from its built-in `business-invoice` template with merge fields named as above, allows outside agents once, and sets the environment variables.
