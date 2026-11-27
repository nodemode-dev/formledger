# FormLedger window · design rules

FormLedger is the financial counterpart of form.md. It uses form.md's tokens, shell and type as they are (`web/src/ui/theme/tokens.css`); this page says how a finance screen is laid out with them. A screen that follows these rules should read as calm, dense and exact: a person scans a column of numbers and finds the one they want.

## The page

- A screen is one `.page`: the page head, one toolbar, then the content. Nothing floats in the middle of a row.
- The page head is form.md's (`web/src/styles/home.css` `.home__head`, `.home__eyebrow`, `.home__title`, `.home__lead`): an accent uppercase eyebrow naming the sidebar group (Selling, Buying, Stock, Ledger, Setup), the title at `--text-title`, and one muted line saying what the screen is for, from `web/src/ui/view-about.ts` keyed by view id. Actions trail at the foot of the head. The head has a fixed height, `--page-head` in `web/src/styles/parts.css` (eyebrow `--text-xs` times 1.4, title `--text-title` times 1.2, line `--text-md` times `--leading`, two `--space-1` gaps: 79.4 px with the current tokens), so nothing below it moves. Eyebrow, title and line each stay on one line and end in an ellipsis.
- A list or ledger screen fills the window: `.page--fill` makes the page as tall as the sheet, and its table takes the rest (`.tbl--grow`, or `--tbl-block` for a table with totals). A table is never a short box on an empty page.
- The title row holds the title on the leading side and the screen's one primary action on the trailing side (`.page__head`, `.page__actions`). One primary button per screen; every other button is quiet.
- Space comes from the scale only (`--space-1` to `--space-8`). Sections are `--space-6` apart, controls in a row `--space-2`, a label and its field `--space-1`.

## The toolbar

- `.bar` is one row at control height: filters on the leading side, then `.bar__grow`, then counts and secondary actions on the trailing side.
- A filter is a label and a control side by side; labels are `--text-sm`, muted.
- A count ("114 of 127") is muted text with tabular figures and a reserved width. "Load more" sits beside it as a quiet button and keeps its place.

## Tables

- Rows are `--row` high, always. Header cells are `--text-xs`, muted, medium weight, not uppercase. The header and the totals row stay in view while the body scrolls.
- Text is leading aligned; amounts, quantities and counts are trailing aligned with tabular figures (`.num`, or a column with `align: "end"`). Codes and document numbers use the mono face; names use the sans face.
- An amount shows its digits; the currency code is shown once, in the column header or the totals, not on every row, unless rows can differ in currency.
- A zero in a debit or credit column is blank, not "0.00". A negative amount has a leading minus sign and takes `--danger` only in a result (a loss, an overdue balance), never in ordinary rows.
- A status is a `.badge` with a tone, never bold text: `muted` for a draft, `info` for confirmed or open, `ok` for posted or paid, `warn` for part paid or overdue, `bad` for cancelled.
- A row that opens shows the pointer and the hover wash across the whole row; the document number is the row's first cell.
- An empty table is form.md's empty state: a muted icon, a title (`.tbl__empty-title`, medium weight) and one muted line (`.tbl__empty-line`), centered in the box (`.tbl__empty`). The table option `empty` takes a string (it becomes the line under the default title "Nothing here yet") or `{ title, line }`; a view changes the text with `setEmpty(title, line)` on the table handle, never by writing into the element. The line says what the list is for and how to add the first row. The block is absolute inside the box, so its text never moves the rows.
- Totals rows are semibold with a strong top border. Section subtotals in a statement are medium weight; the result line (net profit, total assets) is the only large number on the screen.

## Forms

- A field is `.field`: label above, control below, optional hint or error line under it with reserved height. Fields sit on a grid of equal columns; short values (code, date, currency, terms) get short fields, names and addresses get wide ones.
- A form never clips: if it is taller than its box, the box scrolls and the actions stay pinned at its foot (`.form__actions`).
- Actions are trailing aligned at the foot: quiet buttons first, the primary button last. A destructive action is quiet and takes `--danger` on hover; it is never the primary.
- Buttons are form.md's (`web/src/styles/forms.css` `.btn`), kept at `--control` height (28 px, form.md uses 32): an inline grid that lays an icon (14 px) and label out in a row with `--space-2` between, `--border` edge, `--surface-2` fill, `--active` on hover, 0.6 opacity when disabled or `aria-busy`, a 2 px focus offset. `.btn--primary` is the accent fill with a transparent edge and a hover tint (`--accent-hover` does not exist in the tokens, so the hover is `color-mix` of `--accent` with `--text`). `.btn--danger` is a `--danger` text on a 10 percent wash, for a confirmed destructive step. `.btn--quiet` is form.md's `.btn--ghost`: no fill, no edge, `--hover` wash. Rules live in `web/src/styles/account.css`.
- The chart of accounts screen carries one quiet control above the list, "Cash on Home counts:", a fixed-size select (Automatic, Accounts marked cash or bank, Accounts named cash or bank) beside one muted line naming the accounts counted. It saves at the change; a refusal puts the old choice back and shows a toast. It is hidden (space kept) for a role without `settings.manage`.
- Text, date and select fields follow form.md `web/src/styles/forms.css` (`.input`, `.select`): surface fill, `--border` edge, `--radius-sm`, `--space-3` inline padding, `--text-md` text, a `--border-strong` edge on hover, an accent edge with a 3 px `--accent-wash` ring on focus, `--danger` edge when invalid, a muted fill when disabled, and the native select's drawn arrow; checkboxes take `accent-color: var(--accent)` as in form.md `settings.css`. Rules live in `web/src/styles/base.css`.
- Required fields are marked in the label. An error names the field and says what to do.
- A document form reads top to bottom as the paper would: who and when in a header block, the lines, then totals trailing aligned under the amount column, then the actions.

## The shell

- The top bar holds back and forward, then the breadcrumb (the sidebar group, a tile, the screen title), as in form.md. It carries no name, role or sign out. Who you are lives in the user chip at the foot of the sidebar (avatar, name, a "more" mark); it opens a menu with Account (the role as a muted hint), the theme choice (system, light, dark) and Sign out.
- The sidebar is short, as in form.md: Search, Home and Dashboards at the top, then the selling and buying documents, then a foot with Reports, Setup, Templates and the user chip. Reports and Setup are hub pages of cards, one per screen; every screen is also in the command palette (Ctrl or Cmd+Shift+P) and, in the desktop shell, in the Go menu of the menubar. The current screen is marked with the accent wash and an accent icon.
- Home is a working page: what is owed to you, what you owe, cash, and the last documents, each a link to its screen.

## Where FormLedger differs from form.md, and why

- Tables are denser than form.md's database table: rows stay `--row` (30 px) and never stretch to fill the box, because a ledger is read as a column of numbers and more rows on screen is the point. Empty space under the rows is filler, and the totals row sits at the foot (`data-foot`, `--tbl-rows`, `.tbl-wrap`).
- Fields are `--control` (28 px) high, not form.md's 34 px, so setup forms, the document form and the toolbars keep their measured heights.
- form.md uses the large head on Home only; FormLedger puts it on every screen so each one says what it is for, since most people open a finance screen to do one job.

## What never happens

- Nothing moves when data arrives or when a row is added: space is reserved first (law two of the build rules).
- No raw colours, sizes or stacking numbers in a screen's CSS: tokens only.
- No icon without `currentColor`, no icon library.
