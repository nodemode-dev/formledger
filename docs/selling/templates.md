# Document templates

A template is a named, reusable document body: its kind, a name, a description, a category, an optional customer or supplier, a currency, payment terms in days, notes, and its lines. Using a template makes a new draft; it never posts anything.

## Kinds

| Template kind | Makes |
| --- | --- |
| `quote` | a sales quote |
| `sales-order` | a sales order |
| `sales-invoice` | a sales invoice |
| `purchase-order` | a purchase order |
| `purchase-invoice` | a purchase invoice |

## Built-in templates

FormLedger ships seven starter templates, marked "Built in": Service invoice (hours), Product invoice, Retainer invoice (monthly), Quote with options, Deposit invoice (50 percent), Purchase order (stock) and Purchase invoice (services). They are read-only; Duplicate makes an editable copy. Their lines are free descriptions with an account from the starter chart (4100 Sales, 4900 Other income, 5100 Purchases and cost of sales, 5200 Freight in), so they work on a company with no items yet. On a company whose chart has no such account, the draft shows the account error when saved; change the line or duplicate the template.

## In the window

Open Templates (`#/templates`). The left rail has a search field and one entry per category with its count; each card shows a small preview of the document's header and first four lines with the total, the name, the kind and line count, and "Built in" or "Yours".

- Use opens the sales or purchase document form on a new draft filled from the template (`#/sales-doc?template=ID` or `#/purchase-doc?template=ID`). The date is today and the due date is today plus the template's terms.
- Duplicate makes a copy named "(copy)" that is yours.
- Edit (yours only) renames the template in place: Enter saves, Escape cancels.
- Delete (yours only) asks once on the button itself; a second click deletes.

On the document form, "Save as template..." in the page header asks for a name in place and saves the current header (customer or supplier, payment terms counted from the date to the due date, notes) and lines. Print, beside it, downloads the saved document's PDF from `GET /api/print/{kind}/{number or id}.pdf` (see `docs/PRINT.md`) and shows a message if the server refuses; it is hidden on a new draft.

## Routes

| Route | Does |
| --- | --- |
| `GET /api/templates?kind=&q=` | lists built-in templates first, then yours by name |
| `GET /api/templates/{id}` | one template |
| `POST /api/templates` | creates one of yours |
| `PUT /api/templates/{id}` | replaces one of yours |
| `DELETE /api/templates/{id}` | deletes one of yours |
| `POST /api/templates/{id}/use` | returns a new draft body; saves nothing. Takes `{date?}`, the day to date it; the window sends the computer's own day |

A line is `{item, description, quantityMilli, unitPrice, currentPrice, taxRate, account}`. When `currentPrice` is true and the line names an item, `use` takes the item's current sale price; otherwise the template's own price. `use` answers `{family, kind, date, dueDate, customer or supplier, currency, memo, lines, template}`.

Reading templates needs what reading documents needs. Creating, changing, deleting or using a template needs the right to draft that kind of document (`sales.draft` or `purchase.draft`). Built-in templates answer 409 to a change or delete. Templates live in the `doc_templates` table (migration 0019) and every change is recorded in the audit log as `template.create`, `template.update` or `template.delete`.
