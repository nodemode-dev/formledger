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

**Status: verified on 2026-11-27 against FormTxt 0.38.0.** An invoice was drawn by FormTxt through `./formledger cli print invoice SI-2026-000001` (stderr `printed by the formtxt renderer`), and the same command with FormTxt's engine stopped drew the plain page. What it does:

- It finds FormTxt the way FormTxt's own tools do (`setup/report.py`, `setup/catalogue.py`): the engine at `http://127.0.0.1:$FORMTXT_ENGINE_PORT`, port `8210` when unset. There is no discovery file.
- It posts to `/api/reports/run` with the data as `records` (one record per line, the document's header fields repeated on each: `company`, `title`, `number`, `date`, `dueDate`, `customer`, `customerName`, `supplier`, `supplierName`, `currency`, `status`, `memo`, `subtotal`, `taxTotal`, `total`, then `item`, `description`, `quantity`, `unitPrice`, `taxRate`, `lineSubtotal`; a statement's are `customer`, `customerName`, `currency`, `from`, `to`, `opening`, `closing`, then `lineDate`, `event`, `reference`, `debit`, `credit`, `balance`), `mode` `list`, `format` `pdf`, and `out` a file in a fresh temporary folder that it reads back and removes. Amounts arrive formatted, as on the plain page.
- The template is a FormTxt document. FormLedger ships one for invoices (below). When `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE` is unset, FormLedger reads FormTxt's document list (`GET /api/documents`, a read FormTxt answers any local caller) and uses the newest document titled `FormLedger invoice template`. A set id always wins, per kind: `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE`, `_QUOTE`, `_ORDER`, `_PURCHASE_ORDER`, `_PURCHASE_INVOICE`, `_GOODS_RECEIPT`, `_STATEMENT`. Any other kind with no id set goes to the plain renderer.
- Any failure (no engine, a refusal, a timeout of 13 seconds, a file that is not a PDF) goes to the plain renderer. When FormTxt answered but did not draw, the response carries the reason in `X-FormLedger-Renderer-Note` (path-escaped) and `cli print` writes it on standard error under the renderer line. A 403 reads: `FormTxt refused to draw the page, so FormLedger drew the plain page. FormTxt said: No FormTxt window is open. Start it with ./formtxt and open the app, then retry. Open FormTxt, allow outside agents when it asks, or turn on Allow outside agents in its Preferences under Privacy, then print again.` A template id FormTxt does not hold (404) names the environment variable to set. The wait is 13 seconds, the owner's choice: a person who has not answered FormTxt's question by then gets the plain page and prints again after answering. FormTxt itself waits up to 180 seconds for the answer and withdraws the question when FormLedger hangs up.

### The shipped invoice template

FormLedger carries an invoice template as its own data, written in FormTxt's `.ftxt` document format (`internal/printout/formtxt_invoice.json`, embedded in the binary). It is titled `FormLedger invoice template` and holds the company name, the document title and number, date, due date, currency and status, the bill-to customer name and code, a line table whose header row repeats on every page and whose second row is marked to repeat once per line (`item`, `description`, `quantity`, `unitPrice` as Rate, `taxRate`, `lineSubtotal` as Amount), then subtotal, tax, total with the currency, the notes, and "Page N of M" in the footer. A statement template ships the same way (`internal/printout/formtxt_statement.json`, titled `FormLedger statement template`, written by `./formledger formtxt-template statement`): company, period, customer name and code, currency, opening balance, one repeating row per event (`lineDate`, `event`, `reference`, `debit`, `credit`, `balance`) and the closing balance. With no `from` the heading reads "Statement to" and the end date. The two lookups are separate, so each kind uses its template once it is in FormTxt.

FormLedger does not put the template into FormTxt by itself. FormTxt gives an outside program no way to create a document: every write but `/mcp` and `/api/reports/run` needs the key only FormTxt's own window holds for that launch, `/mcp` runs the window's editing commands (none of which types text or opens a file from a path), and `/api/reports/run` merges into a document that must already be in FormTxt's library. Taking the window's key from its session storage, or writing into FormTxt's data folder, would get past FormTxt's consent, so FormLedger does neither. The person adds it once:

1. Run `./formledger formtxt-template` (or `--out FILE`). It writes `formledger-invoice.ftxt` and names the full path.
2. In the FormTxt window, choose File > Open or import file and pick that file. FormTxt adds it to its library as `FormLedger invoice template`. Set `FORMTXT_ENGINE_PORT` in FormLedger's server environment when FormTxt is not on 8210; no template id is needed.
3. Print once with the window open. FormTxt asks **Allow an outside agent to make changes in FormTxt?**, naming the temporary file it will write, with Deny, Allow once and Always allow all outside agents. Answer within 13 seconds, or print again after answering. Always allow saves `agentsAllowed` in FormTxt's own `settings.json` in its data folder (not the system password store), so later prints draw with no window open. Allow once lets that one print through without saving the answer (read from FormTxt's `consent`, not tried here).

Until step 2 is done, printing goes to the plain renderer with the note: `FormTxt holds no document named FormLedger invoice template, so FormLedger drew the plain page. Run ./formledger formtxt-template, open the file it writes in FormTxt with File > Open or import file, then print again.`

**Run on 2026-11-27 against FormTxt 0.38.0** (a copy with its own engine on port 8701 and data folder, its window built from its own frontend and opened in headless Chrome; FormLedger's server had no `FORMLEDGER_FORMTXT_TEMPLATE_*` variable set). On the fresh FormTxt library, `cli print invoice SI-2026-000001` printed plain in 0.32 seconds with the note above. The file from `formledger formtxt-template` was then opened through File > Open or import file; the next print raised FormTxt's question, Always allow was clicked 2.15 seconds in, and the page was drawn by FormTxt from the shipped template in 2.87 seconds (`printed by the formtxt renderer`): every field, the three lines, subtotal 68.13, tax 5.45 and total USD 73.58 were filled. With the window open but the question left unanswered, FormLedger gave up after 13.13 seconds and printed plain with the 13 second note. With FormTxt's engine stopped it printed plain in 0.35 seconds, since nothing answered on the port. Then `cli print statement ACME` printed plain with the statement note, the statement file was opened the same way, and the next statement print was drawn by FormTxt in 0.20 seconds with outside agents already allowed. FormTxt's report route also keeps each merged result in its own library (here `Invoice SI-2026-000001`); that is FormTxt's behavior and FormLedger does not remove it.

With the engine running and no window, and outside agents not allowed, FormTxt answers 403 `No FormTxt window is open`, and FormLedger prints with the plain renderer and the note above.
