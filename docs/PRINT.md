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

Letter for documents in USD, A4 for every other currency; there is no page size setting yet. A page FormTxt draws follows the same rule (see Page size under FormTxt). The page carries the company name (the instance name), the document kind, number, date, due date, currency and status, the customer or supplier, a line table (item, description, quantity, unit price, tax rate, amount before tax) whose header repeats on every page and whose rows wrap, the subtotal, tax and total from the document itself, the notes, and "Page N of M". Drafts carry "DRAFT" and cancelled documents "CANCELLED" across every page. Amounts use the app's own money formatting with thousands separators.

## Fonts and characters

The page uses the PDF core font Helvetica in the Windows-1252 code page, so Latin-1 letters and the usual quotes, dashes and the euro sign print as written. Any other character (Greek, Cyrillic, Chinese, Polish `ł` and so on) is printed visibly as its code, for example `[U+03A9]`, never dropped. No font file ships with FormLedger: the Inter files the window uses are WOFF2, which the PDF library cannot read, and form.md's approach (embedding the Go fonts from `golang.org/x/image`) would add a dependency.

## FormTxt

Rendering goes through a list of renderers, each of which draws a document and a statement, or answers "not available" so the next one is tried. The FormTxt renderer is first and the plain one is last. The response carries `X-FormLedger-Renderer: formtxt` or `plain`, and `./formledger cli print` prints `printed by the plain renderer` (or `formtxt`) on standard error. `--plain` on the command, or `?renderer=plain` on the address, skips FormTxt; `FORMLEDGER_PRINT=plain` in the server's environment skips it for every print.

**Status: verified on 2026-11-27 against FormTxt 0.38.0.** An invoice was drawn by FormTxt through `./formledger cli print invoice SI-2026-000001` (stderr `printed by the formtxt renderer`), and the same command with FormTxt's engine stopped drew the plain page. What it does:

- It finds FormTxt the way FormTxt's own tools do (`setup/report.py`, `setup/catalogue.py`): the engine at `http://127.0.0.1:$FORMTXT_ENGINE_PORT`, port `8210` when unset. There is no discovery file.
- It posts to `/api/reports/run` with the data as `records` (one record per line, the document's header fields repeated on each: `company`, `title`, `number`, `date`, `dueDate`, `customer`, `customerName`, `supplier`, `supplierName`, `currency`, `status`, `memo`, `subtotal`, `taxTotal`, `total`, then `item`, `description`, `quantity`, `unitPrice`, `taxRate`, `lineSubtotal`; a statement's are `customer`, `customerName`, `currency`, `from`, `to`, `opening`, `closing`, then `lineDate`, `event`, `reference`, `debit`, `credit`, `balance`), `mode` `list`, `format` `pdf`, and `out` a file in a fresh temporary folder that it reads back and removes. Amounts arrive formatted, as on the plain page.
- The template is a FormTxt document. FormLedger ships one for every printable kind (below). When the kind's `FORMLEDGER_FORMTXT_TEMPLATE_*` is unset, FormLedger reads FormTxt's document list (`GET /api/documents`, a read FormTxt answers any local caller) and uses the newest document with the kind's exact title for the document's page size, for example `FormLedger invoice template` for a USD invoice and `FormLedger invoice template (A4)` for a EUR one. A set id always wins, per kind: `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE`, `_QUOTE`, `_ORDER`, `_PURCHASE_ORDER`, `_PURCHASE_INVOICE`, `_GOODS_RECEIPT`, `_STATEMENT`; FormLedger then uses that document whatever its page size.
- Any failure (no engine, a refusal, a timeout of 13 seconds, a file that is not a PDF) goes to the plain renderer. When FormTxt answered but did not draw, the response carries the reason in `X-FormLedger-Renderer-Note` (path-escaped) and `cli print` writes it on standard error under the renderer line. A 403 reads: `FormTxt refused to draw the page, so FormLedger drew the plain page. FormTxt said: No FormTxt window is open. Start it with ./formtxt and open the app, then retry. Open FormTxt, allow outside agents when it asks, or turn on Allow outside agents in its Preferences under Privacy, then print again.` A template id FormTxt does not hold (404) names the environment variable to set. The wait is 13 seconds, the owner's choice: a person who has not answered FormTxt's question by then gets the plain page and prints again after answering. FormTxt itself waits up to 180 seconds for the answer and withdraws the question when FormLedger hangs up.

### The shipped templates

| Kind | Title (Letter, for USD) | Data file | What it adds to the invoice layout |
| --- | --- | --- | --- |
| `quote` | `FormLedger quote template` | `formtxt_quote.json` | "Quote for" the customer; the due date reads "Valid until" |
| `order` | `FormLedger order template` | `formtxt_order.json` | sales order, "Bill to" the customer |
| `invoice` | `FormLedger invoice template` | `formtxt_invoice.json` | |
| `purchase-order` | `FormLedger purchase order template` | `formtxt_purchase_order.json` | "Supplier" name and code |
| `purchase-invoice` | `FormLedger purchase invoice template` | `formtxt_purchase_invoice.json` | "Supplier", and "Supplier ref" (`supplierRef`) |
| `goods-receipt` | `FormLedger goods receipt template` | `formtxt_goods_receipt.json` | "Received from" the supplier, "Supplier ref", no due date, lines with item, description and quantity only, no amounts |
| `statement` | `FormLedger statement template` | `formtxt_statement.json` | |

Each data file is FormLedger's own, in FormTxt's `.ftxt` document format, embedded in the binary under `internal/printout/`. The records FormLedger sends now also carry `supplierRef`. A delivery note and a payment receipt are not printable kinds (the plain renderer draws only the kinds in the table at the top), so no template ships for them.

`./formledger formtxt-template KIND [--a4] [--out FILE]` writes one kind (default `invoice`, file `formledger-KIND.ftxt`, or `formledger-KIND-a4.ftxt` with `--a4`). `./formledger formtxt-template --all --out DIR` writes all 14 files, every kind in both sizes.

### Page size

FormTxt's `/api/reports/run` takes no page size (its fields are `template`, `data`, `mode`, `groupBy`, `format`, `out`, `overwrite`, `title`); the size is the template's own section page. So each kind ships in two sizes made from one data file: the file holds the Letter page (612 by 792 points), and `--a4` writes the same document with an A4 page (595.28 by 841.89 points), side margins of 51.64 points so the tables keep their 492 point width, and ` (A4)` added to the title. FormLedger asks FormTxt for the title that matches the plain page's rule: Letter for USD, A4 for every other currency, for documents and statements alike. A person who prints only in USD opens only the Letter files and never sees the A4 ones, and the reverse; only someone who prints in both opens both. When the matching size is not in FormTxt, the plain page is drawn (in the right size) with the note `FormTxt holds no document named FormLedger invoice template (A4), so FormLedger drew the plain page. Run ./formledger formtxt-template invoice --a4, ...`. FormLedger never uses a template of the other size, so a FormTxt page is never a different size than the plain page would be.

**Run on 2026-11-27 against FormTxt 0.38.0** (a copy on port 8901 with its own data folder, window in headless Chrome; FormLedger 0.13.9 work on 8801, seeded with `fl_exit.py --seed`, no `FORMLEDGER_FORMTXT_TEMPLATE_*` set). One draft of each kind was made through the API (quote, sales order, invoice for ACME; purchase order, purchase invoice and goods receipt for a supplier NORD with supplier ref NP-4471; an invoice in EUR for a EUR customer) and printed by id with `cli print`. Before the templates were in FormTxt each printed plain with the missing-template note (the EUR invoice's note named the `(A4)` title). After the 14 files from `--all` were opened through File > Open or import file and Always allow was clicked once, all eight prints (the seven kinds plus the EUR invoice) were drawn by FormTxt in 0.28 to 0.88 seconds. Page sizes: every USD document and the statement 612 by 792 points (Letter), the EUR invoice 595.28 by 841.89 points (A4), the same as the plain renderer gave for each. The statement had no rows because nothing was posted.

### How the template is used

FormLedger carries an invoice template as its own data, written in FormTxt's `.ftxt` document format (`internal/printout/formtxt_invoice.json`, embedded in the binary). It is titled `FormLedger invoice template` and holds the company name, the document title and number, date, due date, currency and status, the bill-to customer name and code, a line table whose header row repeats on every page and whose second row is marked to repeat once per line (`item`, `description`, `quantity`, `unitPrice` as Rate, `taxRate`, `lineSubtotal` as Amount), then subtotal, tax, total with the currency, the notes, and "Page N of M" in the footer. A statement template ships the same way (`internal/printout/formtxt_statement.json`, titled `FormLedger statement template`, written by `./formledger formtxt-template statement`): company, period, customer name and code, currency, opening balance, one repeating row per event (`lineDate`, `event`, `reference`, `debit`, `credit`, `balance`) and the closing balance. With no `from` the heading reads "Statement to" and the end date. The two lookups are separate, so each kind uses its template once it is in FormTxt.

FormLedger does not put the template into FormTxt by itself. FormTxt gives an outside program no way to create a document: every write but `/mcp` and `/api/reports/run` needs the key only FormTxt's own window holds for that launch, `/mcp` runs the window's editing commands (none of which types text or opens a file from a path), and `/api/reports/run` merges into a document that must already be in FormTxt's library. Taking the window's key from its session storage, or writing into FormTxt's data folder, would get past FormTxt's consent, so FormLedger does neither. The person adds it once:

1. Run `./formledger formtxt-template KIND` (add `--a4` for documents not in USD), or `--all --out DIR` for every kind in both sizes. It writes `formledger-KIND.ftxt` and names the full path and the title.
2. In the FormTxt window, choose File > Open or import file and pick that file. FormTxt adds it to its library as `FormLedger invoice template`. Set `FORMTXT_ENGINE_PORT` in FormLedger's server environment when FormTxt is not on 8210; no template id is needed.
3. Print once with the window open. FormTxt asks **Allow an outside agent to make changes in FormTxt?**, naming the temporary file it will write, with Deny, Allow once and Always allow all outside agents. Answer within 13 seconds, or print again after answering. Always allow saves `agentsAllowed` in FormTxt's own `settings.json` in its data folder (not the system password store), so later prints draw with no window open. Allow once lets that one print through without saving the answer (read from FormTxt's `consent`, not tried here).

Until step 2 is done, printing goes to the plain renderer with the note: `FormTxt holds no document named FormLedger invoice template, so FormLedger drew the plain page. Run ./formledger formtxt-template invoice, open the file it writes in FormTxt with File > Open or import file, then print again.`

**Run on 2026-11-27 against FormTxt 0.38.0** (a copy with its own engine on port 8701 and data folder, its window built from its own frontend and opened in headless Chrome; FormLedger's server had no `FORMLEDGER_FORMTXT_TEMPLATE_*` variable set). On the fresh FormTxt library, `cli print invoice SI-2026-000001` printed plain in 0.32 seconds with the note above. The file from `formledger formtxt-template` was then opened through File > Open or import file; the next print raised FormTxt's question, Always allow was clicked 2.15 seconds in, and the page was drawn by FormTxt from the shipped template in 2.87 seconds (`printed by the formtxt renderer`): every field, the three lines, subtotal 68.13, tax 5.45 and total USD 73.58 were filled. With the window open but the question left unanswered, FormLedger gave up after 13.13 seconds and printed plain with the 13 second note. With FormTxt's engine stopped it printed plain in 0.35 seconds, since nothing answered on the port. Then `cli print statement ACME` printed plain with the statement note, the statement file was opened the same way, and the next statement print was drawn by FormTxt in 0.20 seconds with outside agents already allowed. FormTxt's report route also keeps each merged result in its own library (here `Invoice SI-2026-000001`); that is FormTxt's behavior and FormLedger does not remove it.

With the engine running and no window, and outside agents not allowed, FormTxt answers 403 `No FormTxt window is open`, and FormLedger prints with the plain renderer and the note above.
