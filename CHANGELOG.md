# Changelog

## 0.20.2

A fix release: documents and the ledger stay together, drafts post as you wrote them, amounts keep their own currency's decimals, and new books are set up in the window.

### New
- **Set up the books.** Home asks for your fiscal year and currency and adds a starter chart of accounts and the year. Before, that needed the command line, and nothing could be posted until it was done.
- **Fiscal Years and Periods**, under Setup, adds years and locks or unlocks months.
- **Company**, in Preferences, holds the name printed on quotes, orders, invoices and statements, and the usual accounts for sales, purchases and goods received. Before, every page named FormLedger as the seller. `formledger cli settings` does the same.
- **Purchase price and Stocked** on items. Goods receipts and delivery notes count an item only when it is stocked.
- App tokens have the scope "write, for an agent".

### Changed
- Posting, cancelling and deleting by an agent always wait for your yes. A write token that an agent uses over MCP counts as an agent's, so give your own scripts a token of their own.
- A price, quantity or amount that cannot be read stops Save, Post and Allocate and says which one to correct. `1,50` is marked as unreadable; before, it was taken as 150.00.
- Cancel asks on the button before it cancels a document, payment, goods receipt or delivery note.
- The journal entry behind a document is cancelled only together with the document. Where it was cancelled alone in an earlier version, cancelling the document now sets the books right.
- An invoice or goods receipt made from an order keeps the order's customer or supplier and cannot be posted for more than was ordered. A delivered sales order can be cancelled or amended only after its delivery note is.
- Goods cannot leave stock on a day before they came in, a goods receipt whose goods were sold since says which step comes first when you cancel it, and an item's inventory account can change only while none of it is on hand.
- Reports, Home and the dashboards keep currencies apart. Before, yen were added to cents. The trial balance leaves out accounts with a zero balance.
- Only FormLedger's own window can change the books from a browser.
- Books that a newer FormLedger has changed are left alone, with a message.

### Fixed
- Posting a draft keeps each line's account, a price of zero and "no tax". Before, opening a draft and pressing Post could change all three.
- Amounts have the decimals of their own currency on documents, payments, item prices, the command line and the delivery notes CSV. Before, 500 typed for a yen customer became 50,000 yen.
- A half-written document or payment is kept when you open another one, and a payment that cannot be posted stays one draft however often you press Post.
- New and changed customers, suppliers, items, tax rates and accounts are in the pickers at once, and a new purchase document no longer starts with the warehouse of the last one.
- Delivery notes and payments have Load more, and a payment opens with its customer however many customers you have.
- Documents you make, cancel or start from a template are dated with your own computer's day. Before, it was the US Eastern day. A cancellation is never dated before what it cancels.
- Export CSV on the balance sheet gives the day you chose. Before, it was always today.
- After a short first year the next fiscal year can be posted to, with numbers such as `JE-2026-07-000001`. A date outside every fiscal year says where to add one.
- A yes given to an agent after more than 30 seconds is no longer reported as a server that does not answer.
- Books whose first encryption was cut short, for example by a power cut, open again, and it works in a folder with a percent sign or a hash in its name. When the key file is missing, the desktop app says where it belongs instead of making a new one.
- A tax rate used on purchase documents keeps its rate, and `formledger cli period list` works without `--year`.

## 0.20.1

A small fix release.

### Fixed
- Right-clicking the window no longer opens the browser's menu (Back, Refresh, Save as, Print). Text fields and the terminal keep Cut, Copy and Paste.

## 0.20.0

FormLedger's window now works the way the other FormAI apps do, and an agent program can start its MCP server with one command.

### New
- **Preferences in one window.** Every section is on one page you can scroll, with the list of sections beside it. Sections fold, the list shrinks to icons, and you can move the window by its title; it opens where you left it.
- **A sidebar you can size.** Drag its edge to make it wider or narrower, drag it far to the left to hide it, or use the arrow at the middle of the edge. FormLedger remembers both.
- **All 26 themes.** Light and Cocoa join the list. FormLedger Dark and FormLedger Light are still there, under More looks.
- **Show agent dock tour again**, under Preferences, Agents. The short tour now shows by itself only the first time the dock opens; Skip, or closing the dock half way, ends it for good.
- **One command for agents.** `formledger run mcp` starts the MCP server, and `formledger run mcp --check` says in one line whether it is there. `formledger cli mcp` still works.

### Changed
- Choice lists follow the theme on every system, and long ones have a search field.
- The gear is the same one as in the other FormAI apps.
- Preferences, Assistant shows the last four characters of a saved provider key, and opening it no longer asks the system keychain.

### Fixed
- The theme, the panel sizes and the dock's place are kept when FormLedger has to start on another port.

## 0.19.1

A release so the Android app is built. 0.19.0's Android build stopped while downloading Kotlin from Maven Central, which turned the build machine away; nothing in FormLedger was at fault. The build now uses Google's copy of Maven Central, and 0.19.1 carries everything in 0.19.0.

### Fixed
- The Android app (Android 14 and newer, 64-bit ARM) is in this release. 0.19.0 had none.

## 0.19.0

FormLedger comes to Android, gains an assistant with the AI provider of your choice, draws its own titlebar on Windows and Linux, and keeps every key in the system keychain or a properly sealed file.

### New
- **FormLedger for Android.** Android 14 and newer on 64-bit ARM: the same books and the same window as on the desktop, with the server running on the device. The layout follows the device: the desktop layout on a wide window with a mouse, touch-sized on tablets, one column on phones, with the full menu row always there. Exports, document PDFs and snapshots are saved through Android's save sheet, and Print uses Android's print service.
- **The Assistant.** Choose a provider under Preferences, Assistant: OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, or any OpenAI-compatible service of your own, with its key and model. The Assistant tab in the agent dock answers with it and works through FormLedger's own commands, asking you before any that changes the books. It is off until the owner turns it on.
- **More agents.** OpenCode and Ollama join Claude Code, Codex, Cursor and Antigravity in the agent dock, and Grok is now Grok Build. Programs that are not on your computer are listed under Not found with their Install button. OpenCode starts with FormLedger's tools already connected.
- **Agents on Android.** The dock offers Ollama on a computer on your network by its address, and Claude Code, Codex, OpenCode and Grok Build inside Termux once Termux reports them, with the two setup steps shown when Termux needs them.
- **Own titlebar on Windows and Linux.** The window draws one titlebar with the app icon, the menus, the title and the minimise, maximise and close buttons, drags from its empty space and resizes from every edge. On Linux, Preferences, Titlebar and View, Use the Desktop's Titlebar hand it back to your desktop.

### Changed
- **macOS keeps its menus in the menu bar only.** The Menus in Window option is gone; the View menu has Assistant in its place.
- **Where keys are kept.** Provider keys go to the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service). Where there is none, they go to an encrypted file readable only by you, whose key lives in your config folder, never beside the file. On Android the ledger's own key is sealed with a key held by the Android Keystore; if Android cannot open it, FormLedger says so and does not start rather than make a new one.

## 0.18.0

The agent dock's terminals open on Windows, and Claude Code's colours show in every dock tab.

### New
- **Terminals on Windows.** The dock's shell tab, the Claude Code, Codex, Cursor, Antigravity and Grok tabs and the Install buttons now work in the Windows app, through the Windows pseudo console (ConPTY, Windows 10 version 1809 or newer). The Windows start routes from 0.17.0 are what they use. macOS and Linux are unchanged.

### Fixed
- **Colours in the dock's terminals.** The terminals now draw with WebGL, so Claude Code's 24-bit colours show and the window no longer logs dozens of "Applying inline style violates" errors per tab. The window's security policy is unchanged. Without WebGL the terminal draws as before.

## 0.17.0

Grok joins the agent dock, any missing agent installs with one click, FormLedger gets 26 themes and an interface size, and the Windows and Linux desktop apps start and update more reliably.

### New
- **Grok is the fifth agent program.** The dock has a Grok tab next to Claude Code, Codex, Cursor and Antigravity when Grok is on your computer, with its own key and FormLedger's tools connected through a settings file in its own folder that only your user can read.
- **Install buttons.** A program that is not on your computer has an Install button under More agents (Claude Code's note has one too). One click runs the maker's own installer in a dock tab, with the command shown, and opens the program when it is done. The command list has Install Claude Code, Codex, Cursor, Antigravity and Grok as well.
- **The dock opens on Claude Code** when it is installed and nothing else is open.
- **26 themes.** FormLedger Dark and Light stay, and 24 more join them, among them FORM-DARK, AMOLED Black in true black, and five more light themes. New on a computer with no saved theme: FORM-DARK, with the Violet accent. If you already chose a theme or an accent, you keep exactly what you chose; switch any time in Preferences, Appearance.
- **Readable text on the accent.** Text on buttons and tabs in the accent colour is black or white, whichever reads better on that colour.
- **Interface size.** Preferences, Appearance, Interface size: 75, 90, 100, 110, 125 or 150%, or any size from 50 to 200%. View, Zoom In, Zoom Out and Actual Size and Ctrl or Cmd with plus, minus and 0 change the same size, and it is kept between starts. It replaces the View menu's old zoom, which was lost at quit.
- **Linux AppImage in the applications menu.** The AppImage adds itself to your applications menu with its icon the first time it starts and says so, with a Remove button. Preferences, Appearance has Add to the applications menu (AppImage) to turn it off at any time.
- **About.** Preferences has an About section with the version, and Help, About FormLedger opens it. The sidebar's head reads FormLedger by nodemode.ai.

### Fixed
- **Windows: agent programs start without cmd.exe getting in the way.** Claude Code's connection settings go in a private file instead of on the command line, programs installed with npm start without the command interpreter, and words the command interpreter would change go through a file, a short path name or, for a first message, straight into the tab.
- **Windows: the shell tab** starts your shell even when COMSPEC is quoted or wrong, falling back to cmd.exe and then PowerShell.
- **Windows installer:** stops a running FormLedger server before it replaces files, so updating while FormLedger is open no longer stops with an error.
- Linux AppImage no longer crashes at start on Wayland desktops; it uses the system's Wayland libraries when present; FORMLEDGER_BUNDLED_WAYLAND=1 keeps the AppImage's own copies; deb, rpm and Flatpak are not affected.
- **A message to a running Claude Code tab** from the dock's ask line arrives as one paste, so a message with several lines is no longer sent at its first line break.
- **The More agents menu** wraps its sentences and scrolls inside the dock instead of running off the window.

### Known issues
- The dock's terminals still do not open on Windows; the Windows start routes are ready for when they do.
- Colours that Claude Code draws in a dock tab can be missing in the window, because the page's security policy blocks the terminal's inline colour styles.

## 0.16.0

FormLedger opens in about three seconds on a Mac instead of twenty or more, and Claude Code and the other agents can now do everything you can in it.

### Fixed
- **Slow open on macOS.** The desktop app keeps its window hidden until the page says it is ready, and the page had stopped saying so, so every launch waited out a 20 second safety timer behind the splash. The page now says so as soon as it has drawn, and the safety timer is 6 seconds. Windows and Linux were not affected.

### New
- **Agents can do everything you can.** Every page action is a typed command (invoices and other documents, payments, stock, master data, cash, reports, the dashboard, templates, the menus and Preferences), 115 in all, that Claude Code and the other agents can list and run. A new `formledger cli mcp` server gives agents the ledger's data and every engine route, going through the running engine so it stays the only writer.
- **Claude Code in the dock works with no setup.** Each agent tab gets its own access key, passed to it with the engine's address, and Claude Code is started with FormLedger's tools already connected. The key is listed under Account, App tokens, revoked when the tab closes, and cleaned up after a crash.
- **App tokens in Account:** see your keys, make one (shown once, with Copy) and revoke any of them.
- **The open page follows changes.** When an agent or the command line changes the books, the page you have open updates at once; a draft you are editing is kept, with a note.

### Changed
- **You approve the risky steps.** When an agent deletes, posts, cancels, allocates, amends or confirms, locks a period, invites someone, locks the app, signs out or quits, FormLedger asks you in the window first; with no window open the step is refused. Agents cannot sign in or create or revoke keys, and read-only keys stay read-only.

### Known issues
- The plain `formledger cli` run with your own token is not approval-gated; it is your scripted path. Only the agent tools are.
- Codex, Cursor and Antigravity tabs get a key and the engine's address, but not yet the agent tools set up for them.
- Part of a first launch on a Mac can be macOS checking the downloaded app; signing and notarisation are done when the app is built.

## 0.15.1

FormLedger's window now matches the other Form apps at the top right, in Preferences and around the macOS traffic lights.

### New
- **Two buttons at the top right of the window:** the robot opens and closes the agent dock and stays lit while the dock is open, and the gear opens Preferences. They look and sit as they do in FormPortal.
- **Antigravity in the agent dock:** a tab of its own next to Claude Code, Codex and Cursor when Antigravity's `agy` is installed on your computer, with its install line when it is not.

### Changed
- **Preferences is a floating dialog** over the dimmed window, not a page. Its sections (Appearance, Menus in Window on macOS, Agents and Security) sit in a rail at its left, a drawn line joins the chosen section to the panel, and one section shows at a time. Esc, Done, the close button or a click outside closes it, and Tab stays inside it while it is open. Every way in opens the dialog: the gear, Cmd or Ctrl plus comma, the Preferences menu item, the command palette, the Preferences button on Home and the item in the user menu. Every setting is where it was.
- **On/off settings are toggle switches,** the same as in the other Form apps: Menus in Window, Show the agent dock and the app lock in Preferences, and the app lock on the Account page. The label sits on the left and the switch on the right. Clicking the label or pressing Space still turns it on or off.
- **macOS:** the window has no grey title strip any more; the page runs to the top edge, as in the other Form apps. The traffic lights sit over the sidebar head, which starts 78 pixels in so the FormLedger name stays clear of them, and the sidebar is a little wider to keep the name and version whole. With Menus in Window on, the menu bar starts 78 pixels in instead. In full screen the inset goes away. The window is dragged by the top bar, the sidebar head or the menu bar.
- **macOS:** the menu bar shown while the window first loads has Account, Agent Dock and Menus in Window, like the full menu bar that replaces it.

### Fixed
- The dock's tour named only Codex and Cursor as the other agent programs.

### Known issues
- macOS: none of the macOS changes were run on a Mac: the title bar, the traffic-light inset, dragging the window, full screen and the system menu. They were checked in a browser that pretends to be the macOS app.
- Windows: the dock's tabs cannot open a terminal yet; the dock says so.
- The rest of the 0.15.0 known issues still apply.

### Under the hood
- The dialog is a port of FormVis's Preferences dialog (`SettingsDialog` and its wire) through FormPortal's version of it, on a native `<dialog>`. The shell asks macOS for an overlay title bar and the window may now start a drag and toggle maximize (two new permissions in `capabilities/main.json`). The engine's agent status and `/api/terminal/agent` take `antigravity`.
- Checked: `tsc --noEmit` (both configs), `npm run build`, `go build ./...`, `go vet ./...` and `cargo check` of the desktop shell on Linux pass. There are no Go, window or Rust tests in the repository. A demo company (Ironbark Hardware and Supply) was served by this branch's binary and opened in headless Chrome with the CPU slowed four times and the content security policy enforced: no layout shift on load (dark and light, with the dock saved open or closed), on opening and closing Preferences, on switching its sections or on opening and closing the dock; the dialog's frame stayed the same size and place on every section at 1440 by 900 and 1000 by 700. The switches were checked in a desktop-mode server, dark and light, in Preferences and on Account, with no layout shift. In a stand-in macOS shell the inset was on the first frame, went away in full screen and came back, and the system menu was built from the same list as the in-window bar with all seven menus. Home, the sales and purchase invoice lists, a sales invoice, the general ledger, the trial balance, profit and loss and Reports were looked at at 1440 by 900 and 1280 by 800: none needs more than a short scroll, and the general ledger with no account chosen says so under its account picker.
- Not run: a Mac, Windows, a desktop build or installer.

FormLedger gets the family's menu bar, a Home start screen, Preferences and the agent dock, and takes on the family look.

### New
- **A menu bar in the window on Windows and Linux:** FormLedger, File, Edit, View, Go, Window and Help, made from the same list as the commands in the command palette. Alt or F10 opens it; the arrow keys, Home, End and the first letter of an item move through it. A menu opens under the bar and is never taller than three quarters of the window; a long one scrolls and shows a small hint at its foot while more rows lie below.
- **macOS: the system menu,** made from the same list, with Preferences under FormLedger. View > Menus in Window puts the bar in the window instead, from the next start.
- **Home** is a start screen: the FormLedger mark and name, a greeting, six cards for the first things to do (new sales invoice, new quote, new purchase invoice, record a payment, open the general ledger, start from a template), and under them the figures and last invoices that Home showed before.
- **Preferences** (Cmd or Ctrl plus comma, Edit > Preferences on Windows and Linux, FormLedger > Preferences on macOS, or the Preferences button on Home): theme Dark, Light or Match the system, six accent colours, the agent dock switch and the app lock. Theme and accent are in place from the first frame, so the window does not flash.
- **Agent dock** (View > Agent Dock, or Cmd or Ctrl plus J): a terminal panel beside the books with a shell tab and tabs for Claude Code, Codex and Cursor. A program that is not installed shows its install line. Only the owner of the books can open it, and only from this computer.
- **Three demo companies** in `demos/`: Larkspur Lane Cafe, Halftone Field Design Studio and Ironbark Hardware and Supply. Each is a data folder with three months of posted selling, buying, stock and payments. Copy one, start FormLedger with `FORMLEDGER_DATA` set to the copy, and sign in with the email in its `about.json` and the password `formledger-demo`. Every company, person and address in them is invented.
- **48 document templates** in `templates/` for the Templates screen: 20 sales invoices by trade, 8 quotes, 5 sales orders, 6 purchase orders and 9 supplier bills. Each file is posted to `/api/templates` as it is; Use opens a new draft from it.

### Improved
- The window follows the family's colour, spacing and type names, with a light theme built on them, glass on the menus and the command palette, and one stacking order for menus, palette, dock, dialogs and notices. Debit, credit and chart colours are as they were.
- The Agent Dock menu row shows its key (Cmd or Ctrl plus J) and the command palette shows keys for the dock and for Preferences.

### Fixed
- **With the agent dock open,** the links in the sidebar could sit under Reports, Setup and Templates and the user chip, and the list could not scroll. The list now scrolls above them.
- **A line with no item** showed only the first word or two of its description in the line grid. It now shows its text, and the full text is its hover title.
- **A sales or purchase document in a narrow window** cut the year off its date fields and wrapped the buttons along its foot onto a second row. The dates now show whole and the buttons stay on one row down to a window 1000 pixels wide, with their names as hover titles where only an icon fits. The line under the title now ends before the buttons, and the Description column of the lines no longer shrinks to a single letter.

### Changed
- Windows and Linux: the menu bar is drawn by the window. Before, the system drew the native menu as a bar of its own above it.
- The Settings menu item is called Preferences.

### Known issues
- macOS: the system menu and Menus in Window were not run on a Mac.
- Windows: the dock's tabs cannot open a terminal yet; the dock says so.
- Home has no Open or recent ledgers, because FormLedger keeps one company in its data folder and has no import.
- Preferences does not show the company settings (the instance name, negative stock, the goods received account and the purchases account); the server has no route for them yet.
- Still open from 0.14.0: a desktop ledger with no chart of accounts does not point you to Setup from Home; an empty ledger shows 0.00 with no currency code; the account shown on a line with no item is 5100 or 4100 even if the setting names another; reading the snapshot from FormCel's window was not checked.

### Under the hood
- Build: `build_app` takes `--config`, as FormCompiler passes it; the Tauri command line is a pinned dev dependency of `web` (2.12.5); CI also runs on `compile_v*` branches. New dependencies are `@xterm/xterm` 6.0.0, `@xterm/addon-fit` 0.11.0, `@tauri-apps/api` 2.12.5 and `github.com/creack/pty` 1.1.24, each with a row in `NOTICE.md`.
- Checked: gofmt, `go build`, `go vet`, `tsc --noEmit` and `npm run build` pass, and the server answers `/api/health`. There are no Go or window tests in the repository. The Linux desktop build was run on the release tree, before the last window fixes (the sidebar, the free line and the key hints, which change window styles and a few lines of window code, not the Rust, the build scripts or the server): it made `FormLedger_0.15.0_amd64.deb` (10.17 MiB, package version 0.15.0) and `FormLedger_0.15.0_amd64.AppImage` (84.50 MiB). Under a virtual display the AppImage started, and its server answered `/api/health` with v0.15.0. A demo (Larkspur Lane Cafe) was served by the built binary and opened in headless Chrome with the content security policy enforced, with no violations. The window itself was not photographed, so it is not verified. In headless Chrome with the CPU slowed four times, the menus stayed under the bar and under three quarters of the window at four window sizes, Home and Preferences drew with the final theme and accent on the first frame with no layout shift, and the dock opened and closed in one step. The dock's terminal was run against the server's own content security policy with no violations. The sales and purchase forms were looked at under the same slowdown at 1000, 1200, 1440 and 1871 pixels, dark and light, and the sidebar with the dock open was looked at at 1280 by 720, 1000 by 480 and 1440 by 900, with the dock at the bottom and at the right. All 48 templates were loaded with an app token and each made a draft, and the three demo companies were opened on this branch's server and their Home shows their invoices.
- Not run: a Mac (the system menu, Menus in Window, the `.dmg`), Windows (the build, the installer, the in-window bar, the dock), the `.rpm`, a live terminal under the content security policy, the build after the last window fixes, and a look at the installed Linux window. The macOS Cmd+J accelerator was not run.

## 0.14.0

Lists and reports get their column widths back, the first screen of the desktop app is filled in, and a line with no item posts to a named account.

### Fixed
- **Column widths on every list and report** were being refused by the app's own security rule and never applied, so columns spread evenly. They apply now. The same fault in the payment allocation table is fixed.
- **Home in the desktop app** showed its three cards with no figures and two blank panels until the account was claimed. It now shows 0.00 and a plain sentence in each panel on an empty ledger.
- **A document started from a template lost its supplier or customer and its tax rate,** so the totals left out tax. Both are kept now.
- **A line with no item on a purchase document was refused** because nothing said which account it posts to. It now posts to the purchases account (5100, or the `purchase.expense_account` setting), and a sales line with no item posts to 4100 (or `sales.income_account`). The line shows that account, for example "5100 Purchases and cost of sales", before you save.
- **Delivery notes** failed to load its customer names; it asked the server for more rows than it allows.

### Improved
- When the server refuses one line of a document, the reason shows on that line.
- Numbers in a document's lines and totals no longer nudge as you type.

### Known issues
- A desktop ledger that has no chart of accounts yet does not point you to Setup from Home.
- An empty ledger shows 0.00 with no currency code.
- The account shown on a line with no item is 5100 or 4100 even if the setting names another account.
- Reading the snapshot from FormCel's window was not checked.

### Under the hood
- Every browser check for this version ran with the app's content security policy enforced; earlier checks had bypassed it. Printing through FormTxt was run with posted, numbered documents in Letter and A4 and a statement with rows. Not run: the packaged app, and anything on macOS or Windows.

## 0.13.9

Every printable document has a FormTxt template, document lines are tighter and add up as you type, and the window tells the owner to back up the key.

### New
- **FormTxt templates for every printable document:** quote, sales order, invoice, purchase order, purchase invoice, goods receipt and statement, each in Letter and A4. `formledger formtxt-template KIND` writes one, `--a4` picks A4, and `formledger formtxt-template --all --out DIR` writes all 14. Open them once in FormTxt and FormLedger finds each by its name.
- **Key backup notice:** when FormLedger made the key itself, as the desktop app does, the owner sees a notice saying the books are encrypted, where the key file is and that losing it loses the books, until they press "I have backed up the key". Setup always shows whether the books are encrypted, where the key is and whether it is backed up.

### Improved
- **Document lines are 30 pixels tall,** down from 47, with no empty band under each line. A line's error shows as a small tag on the line and moves nothing.
- **Removing a line** no longer moves the lines below it.

### Changed
- **FormTxt pages follow the plain page's size:** Letter for USD, A4 for other currencies.

### Fixed
- A document started from a template showed no amounts and totals of 0.00 until it was saved. Amounts, subtotal, tax and total now show as soon as the lines appear and as you type.
- The goods receipt template was looked up under a name that did not match `FORMLEDGER_FORMTXT_TEMPLATE_GOODS_RECEIPT`.

### Known issues
- You still open the template files in FormTxt yourself; FormTxt gives an outside program no way to add a document.
- The plain renderer has no delivery note or payment receipt, so neither has a template.
- Reading the snapshot from FormCel's window was not checked for this version.

### Under the hood
- The desktop app was compiled on Linux for the first time and opened on a virtual display: it started the server, made its key once, kept using it on the second start, and the ledger file was not readable as a plain database. Dashboards were checked with a currency that has no minor unit. Not run: the packaged app on macOS or Windows.

## 0.13.0

FormLedger ships its own FormTxt templates, and a document started from a template shows where each line posts.

### New
- **FormTxt templates in the box:** `formledger formtxt-template` writes FormLedger's invoice template as a file, and `formledger formtxt-template statement` writes the statement one. Open the file once in FormTxt (File > Open or import file). After that FormLedger finds the template in FormTxt by its name, with nothing to set. `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE` still works and wins when set.
- **Account names on template lines:** in a document started from a template, each free line shows the account it posts to, for example "4100 Sales", at the end of its description.

### Changed
- **FormLedger waits 13 seconds for FormTxt,** down from 100, then prints the plain page and says why.

### Fixed
- Opening a document from a template no longer nudges the buttons at the bottom as "Confirm" becomes "Post".
- Dashboard figures and chart axes follow the currency's decimal places, so a currency with no minor unit is no longer shown 100 times too small.

### Known issues
- FormLedger cannot put its template into FormTxt for you: FormTxt gives an outside program no way to create a document, so you open the file there once (`docs/PRINT.md`).
- Quotes, orders and the buying documents have no FormTxt template yet; they print with the plain renderer.
- FormTxt keeps each page it draws as a document in its own library.

### Under the hood
- Checked for this version: an invoice and a statement drawn by FormTxt 0.38.0 from the shipped templates, and the plain page after an unanswered question at 13 seconds. Not run: the dashboard change with a currency that has no minor unit; the desktop app was not compiled, and nothing ran on macOS or Windows.

## 0.12.0

FormLedger writes a snapshot from the window, keeps its own key on the desktop, tells you when FormTxt did not draw a page, and names the accounts its templates post to.

### New
- **Write snapshot** in the menubar and the command palette writes the snapshot at once, into a `snapshots` folder inside the data folder, and says where it is and how many tables and rows it holds. Only the owner can write one.
- **A key of its own:** with `FORMLEDGER_KEY_HOME` set and no key file given, the server makes a key once, keeps it there and encrypts the ledger from then on, converting an existing plain ledger on first start. The desktop app is written to set this to its app data folder.
- **Template cards name their accounts,** for example "Posts to 4100 Sales · 4900 Other income", read from your chart of accounts.

### Improved
- **Printing through FormTxt:** when FormTxt does not draw the page, `cli print` says why under the "printed by" line, for example that FormTxt needs its window open and outside agents allowed, or that it has no such template. FormLedger waits 100 seconds for FormTxt, up from 45.
- **Dashboards** sit closer to form.md's: larger figures on the number cards, short labels on the value axis (2K, not 2000.00), and the same card corners.
- **The command palette** keeps its columns still while you type.

### Changed
- **Ctrl or Cmd+P opens Search,** as in form.md. Print is Ctrl or Cmd+Alt+P.
- **`formledger encrypt` keeps a plain copy** of the old database beside it, named `formledger-plain-copy-` and the date, and never overwrites an earlier copy. That copy is not encrypted: delete or move it once the encrypted ledger opens.

### Fixed
- The templates screen no longer moves a line on each card as the names arrive.
- A print that FormTxt refused used to fall back to the plain page without a word.

### Known issues
- Losing the key loses the books. Back the key file up; `docs/ENCRYPTION.md` says how. On the desktop the first-run warning is in the server's log, not in the window.
- FormLedger ships no FormTxt template. You make one in FormTxt and set `FORMLEDGER_FORMTXT_TEMPLATE_INVOICE` to its id (`docs/PRINT.md`).
- A document started from a template does not show the account each line posts to.
- The short axis labels on charts assume a currency with two decimal places.
- The top bar's title moves slightly as the dashboards screen loads.

### Under the hood
- Checked for this version: an invoice was drawn by FormTxt 0.38.0 and, with FormTxt stopped, by the plain renderer. Not run: the desktop app and its menubar were not compiled, and nothing ran on macOS or Windows.

## 0.11.0

FormLedger gets dashboards with charts, document templates, a short sidebar with a command palette and a full menubar, and encryption at rest.

### New
- **Dashboards:** four tiles (revenue, expenses, profit, cash) with a sparkline and the change on the period before, and six charts: revenue and expenses by month, profit, cash, receivables and payables, top customers and top items. Each chart has a data table for screen readers, and pointing at a month shows its exact figures. `docs/ledger/dashboards.md` says where every number comes from.
- **Templates:** a Templates screen with built-in starting points and your own. A document form can be saved as a template and filled from one.
- **Print** on the document form.
- **A short sidebar, as in form.md:** Search, Home and Dashboards, the selling and buying documents, and a foot with Reports, Setup and Templates. Reports and Setup are pages of cards, one per screen.
- **A command palette** (Ctrl or Cmd+Shift+P, or Search in the sidebar) that opens every screen and starts every new document from the keyboard.
- **A full menubar for the desktop app,** ported from form.md: File (new documents, Export CSV, Print), Edit, View, Go (every screen), Window and Help. It has not been compiled or run.
- **Encryption at rest,** as form.md does it: `formledger keygen` makes a key, `FORMLEDGER_KEY_FILE` names it, and `formledger encrypt` converts an existing ledger. `docs/ENCRYPTION.md` has the steps. Without a key the ledger is stored plain and the server says so at start.
- **Cash on Home** can be chosen in the window, above the chart of accounts.
- **PDFs through FormTxt:** the server asks a running FormTxt to draw a printout first and falls back to the built-in pages. `./formledger cli print` takes `--plain` and says which one answered.
- Routes `GET /api/reports/series` and `GET /api/reports/top` behind the dashboards.

### Changed
- Buttons and empty lists look as they do in form.md.
- Spelling is American English on screen and in the docs: "Canceled", "aging". Stored values and route names are unchanged.
- The README follows the family's layout.

### Known issues
- Nothing creates a key for you, on the desktop or elsewhere, so encryption is off until you make one. form.md works the same way.
- `formledger encrypt` keeps no plain copy of the old database; copy the data folder first.
- The FormTxt printout has not been seen working: FormTxt refuses outside requests unless its window is open and a person allows them, and it holds its own templates. Every print here came from the built-in pages.
- FormCel's engine read a snapshot with one SELECT and pivoted it; FormCel's window was not used.
- Write Snapshot in the menubar and palette only tells you the command to run.
- The desktop shell has not been compiled.

## 0.10.0

FormLedger now looks and behaves like a member of the Form family: its shell, sign-in, page heads and fields were brought over from form.md and checked against form.md running beside it.

### New
- The splash shows FormLedger's app icon, as form.md's splash shows its own.
- The window follows your system's light or dark theme, with a choice of System, Light or Dark in the menu at the foot of the sidebar.
- Sign-in, first set-up, unlock and invitations are one card on the dotted ground, with a show-password control.
- The sidebar is headed by the app icon, name, a live dot and the version, and ends in a chip with your name that opens a menu for your account, the theme and signing out.
- The top bar has back and forward and shows where you are as group and screen.
- Every screen opens with its group, a large title and one line saying what it is for.
- "Export CSV" on every list, ledger screen and statement, with the filters you have on.
- PDFs: invoices, quotes, orders, purchase documents and customer statements, by `./formledger cli print KIND NUMBER` or from the server. `docs/PRINT.md` says how.
- A "Cash or bank account" tick on asset accounts, and a company choice of how Home counts cash: ticked accounts, accounts named cash or bank, or automatic (ticked ones if any are ticked). `docs/ledger/cash-accounts.md` explains it.
- Home greets you and offers "New invoice" and "Record payment".

### Changed
- Fields, selects and tick boxes look and focus as they do in form.md.
- The delivery note list is read in pages like the other lists, so its export is no longer cut off at 500.
- An export of an empty list now has its real column header.
- The snapshot's accounts table has a new last column, `is_cash`.

### Fixed
- In narrower windows the document form's buttons, and the payment, goods receipt and delivery note forms' buttons, could fall outside the window.
- A gray band behind the payment form's buttons in the light theme.

### Known issues
- Buttons still differ a little from form.md's (hover, the danger style, height); the list is in the pull request.
- The window has no place yet to change how Home counts cash; it can be set through the server only.
- PDFs print letters outside Western European alphabets as codes such as `[U+0141]`, not as the letters.
- PDFs through FormTxt are not built. The window has no print button yet.
- The sidebar and Home show "FormLedger" where your company's name should be.
- Tables' empty messages do not yet have form.md's icon and title.
- The desktop app has not been built yet, so the splash has been checked as a page, not in the running app.

## 0.9.0

The window has had its first design pass, and two ways to take your figures out have arrived.

### New
- Home is a working page: what customers owe you, what you owe suppliers, cash and bank, and your last five sales and purchase invoices, each a link to its screen.
- CSV export for every list and statement, from the server and from the command line (`./formledger cli export NAME`). `docs/EXPORT.md` lists every name and its columns. The window has no export buttons yet.
- `./formledger report snapshot` writes a plain, read-only SQLite file of your books for a spreadsheet to open, with the server stopped. `docs/SNAPSHOT.md` describes every table and gives ready queries.
- The trial balance, the stock screen and the balance sheet say with a badge whether they agree.

### Changed
- Every list and ledger screen fills the window, with its filters in one bar, and its main button on the title row.
- A status is a colored badge everywhere. Codes and document numbers use the fixed-width face; amounts line up on the right.
- The document form reads like the paper: one heading with the number and status, a tidy header block, the lines, totals under the amount column, then the buttons with the main one last. A posted document shows as read-only.
- Profit and loss and the balance sheet are laid out as statements, with the result as the one large number at the foot.
- The setup screens show the list beside a form panel that scrolls, with its buttons always in view. The chart of accounts is indented by level.
- The top bar shows where you are on the left and who you are on the right. The sidebar scrolls on a short window.
- A zero in a debit or credit column is left blank.

### Fixed
- The setup form no longer cuts off its lower fields.
- A document line with a quantity or price but no item is now pointed out when you save, where it used to be dropped without a word.

### Known issues
- The design pass followed rules written for this app on form.md's colors and type; it has not been compared with form.md's own screens side by side.
- The light theme, windows narrower than 1400 px and the purchase form were not looked at in this pass.
- Totals on a draft document show 0.00 until it is saved.
- An exported delivery note list stops at 500 notes.
- Invoice and statement PDFs are not built yet.
- The desktop app has not been built yet; the window runs in a browser against the server.

### Under the hood
- One page of design rules, `docs/window/DESIGN.md`, and shared page, bar, badge, field and table classes that every screen now uses.

## 0.8.0

The window has now been run as a whole: a twenty-line invoice typed, posted and followed through three ledger screens, with nothing on screen moving.

### New
- Every screen in the sidebar has an icon.
- The payment form picks the customer or supplier with the same search box the document form uses.
- Profit and loss starts on the first day of your fiscal year, not on January 1.

### Changed
- Tables with a totals row have a fixed height and scroll inside it. The totals stay at the foot and the header stays at the top.
- The line grid on a document shows eight lines and scrolls after that, so the totals and buttons under it stay where they are while you add lines.
- The list of open invoices on a payment shows eight rows and scrolls after that.
- A new account, customer, item or other setup row appears at its place in code order, not at the end.

### Fixed
- Choosing a party on a payment no longer adds, removes and re-adds an invoice row.
- The totals on a document no longer move sideways when it is posted.
- The search box's list no longer jumps from above the field to below it while you type.
- "Load more" no longer moves when the count beside it changes width.
- Profit and loss, the balance sheet and the ledger screens no longer shift when their rows arrive.

### Known issues
- The look of the screens is plain. Row heights and spacing are now steady, but the design has not had a pass of its own.
- A line with only a quantity or a price, and no item or description, is dropped without a message when the document is saved.
- Amounts show two decimals for every currency.
- Delivery notes are still outside a sales order's chain, and there are no part receipts, part deliveries or part invoices.
- The desktop app has not been built yet; the window runs in a browser against the server.

### Under the hood
- The shared table writes its row count to one custom property and a hidden filler row takes the spare height.

## 0.7.0

The web client gets its first screens. Until now everything was done from the command line or the server's routes. This is a first pass: it has been run in a browser in parts, not yet as a whole.

### New
- A sidebar of screens grouped as Selling, Buying, Stock, Ledger and Setup. The address names the screen, so a reload comes back to the same place.
- A list for every kind of document, narrowed by status, with more rows loaded on request.
- One form for quotes, orders and invoices on both the selling and the buying side: pick the party and each item by typing, enter lines in a grid, save, confirm or post, cancel, amend, and make the next document in the chain.
- Payments received and made: enter the amount, spread it across the party's open invoices, and see what is left over as you type.
- Goods receipts and delivery notes, shown with their lines, with Post and Cancel.
- Setup lists for customers, suppliers, items, tax rates, warehouses and the chart of accounts, each with a small form to add or edit.
- Trial balance, general ledger, receivables and payables ageing, and stock balance with its value.
- Profit and loss over a range of dates and a balance sheet as of a day, as screens, as server routes, and as `./formledger cli statement pl` and `bs`.

### Known issues
- Entering a twenty-line invoice in the form has not been completed in a check: one run posted an invoice with nine of twenty lines, and the cause has not been confirmed.
- Small movements on screen were measured in several places and are not all traced. The largest known one: a list's totals row sits under its rows and moves once when they arrive.
- There is no year-end closing step, so the balance sheet shows the result so far as "Unclosed result" inside equity.
- Profit and loss starts on January 1 of the end date's year unless you give a start date.
- Amounts are shown with two decimal places for every currency.
- Payments use a plain list to choose the party, and the setup forms take account and tax codes as typed text.
- No icons in the sidebar, no printing, no search across documents.
- The desktop app has still not been compiled, and data is still not encrypted on disk.

### Under the hood
- `docs/window/README.md` describes the screens; `docs/ledger/statements.md` describes the two statements and names its source.
- The dev server's ports can be set with `FORMLEDGER_UI_PORT` and `FORMLEDGER_SERVER_PORT`.

## 0.6.0

Buying and stock arrive. You can order from a supplier, receive the goods into a warehouse, record the supplier's invoice, pay it, and deliver what you sold, with stock counted and valued along the way. Still from the command line and the server's routes only.

### New
- Suppliers, with payment terms and the account their invoices are owed from.
- Purchase orders, goods receipts and purchase invoices, numbered with no gaps: `PO-2026-000001`, `GR-...`, `PI-...`.
- Make a goods receipt and a purchase invoice from a purchase order in one step each.
- Payments made, numbered `PM-...`, in full, in part, across several invoices, or on account.
- A supplier's invoice number is recorded, and the same number from the same supplier is refused a second time, so a bill is not paid twice.
- Payables: a supplier's balance, a statement, ageing by days overdue as of any day, and a check that ties what you owe to the ledger.
- Warehouses and a stock ledger. Every movement of stock is a line that can never be edited or deleted; a mistake is reversed.
- Stock is valued at moving average cost: each receipt updates an item's average, and each delivery leaves at the average of that moment.
- Delivery notes, numbered `DN-...`, made from a sales order: they take stock out and post the cost of what was sold.
- Delivering more than is on hand is refused, unless you turn on a setting that allows negative stock.
- Stock balances per warehouse, the movement list, a valuation as of any day, and a check that the stock ledger's value equals the inventory account in the books.
- `./formledger cli` gains suppliers, payables, purchase, receipt, bill, pay, stock and delivery commands.
- The starter chart gains "Goods received not invoiced" (2140). A company set up earlier adds that account itself before receiving goods.

### Known issues
- The web client has no screens for any of this yet.
- A goods receipt and a delivery note cover their order in full; there are no part receipts or part deliveries yet. An order is invoiced once, in full.
- A purchase invoice takes the order's prices. If the supplier's invoice differs, there is no way to record the difference yet.
- An item has one average cost for the whole company; quantity is kept per warehouse.
- Tax on a purchase is debited to the tax rate's own account. This is a default that has not been reviewed.
- A delivery does not need an invoice first, and an invoice does not need a delivery.
- Delivery notes do not show in a sales order's chain yet.
- Amend exists for purchase orders only, as for quotes and sales orders.
- Data is still not encrypted on disk, and the desktop app has still not been compiled.

### Under the hood
- `docs/buying/` and `docs/stock/` describe each part; `docs/stock/README.md` walks ten units in, four out and six left.
- `docs/stock/valuation.md` states the moving average method with the sources it was written from.

## 0.5.0

Selling arrives. You can quote a customer, turn the quote into an order and the order into an invoice, take payment, and see who owes what, from the command line or over the server's routes. FormLedger now has its official icon.

### New
- Customers, with payment terms and the account their invoices are owed in.
- Items with a price, and tax rates. Prices and tax are whole minor units and basis points, so nothing is ever rounded twice.
- Quotes, orders and invoices share one shape. Each starts as a draft whose totals the server works out, and gets a number with no gaps when it is confirmed or posted: `SQ-2026-000001`, `SO-...`, `SI-...`.
- Make an order from a quote and an invoice from an order in one step; the chain between them can be read back.
- Posting an invoice writes its journal entry in the same step: what the customer owes, the income, and the tax. If the ledger refuses it, for example for a locked period, nothing changes and no number is used.
- Payments received, numbered `PR-...`, can pay an invoice in full or in part, cover several invoices, or stay on account.
- Cancelling an invoice or a payment posts a reversal. An invoice with payments against it must have those cancelled first.
- Amend a quote or an order: a new draft replaces it when confirmed.
- Receivables: a customer's balance and open invoices, a statement with a running balance, and ageing by days overdue, each as of any day. A check ties what customers owe to the ledger.
- `./formledger cli` gains customers, items, tax, sales, invoice, payment and receivables commands.
- The official FormLedger icon, in the browser tab and in the desktop icon set.

### Changed
- Once a quote, order, invoice or payment is confirmed or posted, the database itself refuses any edit to it or its lines.

### Known issues
- The web client has no selling or ledger screens yet.
- Prices exclude tax; tax is rounded half-up on each line. These are defaults that have not been reviewed.
- An order can be invoiced once, in full. There is no part-invoicing yet.
- A posted payment's allocations cannot be removed; cancel the payment and enter it again.
- One currency per document, which must be the customer's.
- A document's number comes from the fiscal year of its date, so a date outside every fiscal year is refused, for quotes too.
- An amended order keeps pointing at the original quote, and amending is refused while anything was made from the document.
- Data is still not encrypted on disk, and the desktop app has its icons now but has still not been compiled.

### Under the hood
- `docs/selling/` describes each part and walks from a quote to a paid invoice and back.
- Two functions in the posting package let a document post or reverse its journal entry inside its own transaction.

## 0.4.0

The ledger arrives. You can keep a chart of accounts, open a fiscal year, write journal entries, post them and read a trial balance, from the command line or over the server's routes. The web client does not show the ledger yet.

### New
- A chart of accounts with five account types, groups and sub-accounts. A starter chart of 33 accounts for a small trading company can be loaded into an empty company.
- Fiscal years with monthly periods. A period can be locked, and nothing can be posted into a locked period.
- Journal entries start as drafts that you can change or delete. Posting a draft gives it a number such as `JE-2026-000001`, with no gaps.
- Posting is refused, with a reason, when an entry does not balance, has fewer than two lines, uses an inactive or group account, or falls in a locked period or outside every fiscal year.
- A posted entry cannot be edited or deleted, by anyone, the database included. Cancelling it posts a reversal and marks the original as cancelled.
- Reports: a trial balance as of a date, a general ledger for one account with a running balance, balances for every account, activity for one period, and a check that the whole ledger balances.
- `./formledger cli` works with the running server through an app token: accounts, years and periods, journal entries, post, cancel and reports. `./formledger cli --help` lists the commands, and `docs/ledger/cli.md` walks from an empty company to a trial balance.
- Money is kept as whole minor units with a currency code, never as a fraction, for the 165 currencies of ISO 4217 that have minor units.
- Every change to accounts, periods and journal entries is written to the audit trail, refusals included.

### Known issues
- The web client has no ledger screens yet.
- One currency per entry, `USD` unless you say otherwise; an account's currency cannot differ from its entry's. Whether a company keeps one currency or several is still open.
- The starter chart is a default that has not been reviewed.
- Periods must be locked in order within a year, and unlocked from the latest back.
- The answers of post and cancel leave empty fields as `null` and show account ids, while reading an entry shows empty text and account codes.
- Two fiscal years that start in the same calendar year cannot both number their entries.
- There is no year-end closing yet.
- Data is still not encrypted on disk.

### Under the hood
- `docs/ledger/` describes each part: money, accounts, periods, journal, posting, reports and the command line.

## 0.3.0

Accounts arrive. People can sign in, each with a role, and the app keeps a record of who did what. There are still no ledgers or documents.

### New
- The first visit to a served copy asks you to create the owner's account. After that, people sign in with an email address and a password.
- The owner invites people by link and gives each a role: accountant, sales, purchasing, stock or viewer. Each role sees only the actions it is allowed.
- On the desktop the app opens without asking you to sign in. You can turn on an app lock that asks for your password each time it opens.
- Before you invite anyone on the desktop, the app asks you to claim the account with an email address and a password.
- App tokens let a script or another app act with your role. A token can be made read-only.
- An audit trail records setting up, signing in and out, failed sign-ins, invitations, tokens and every refused request, with who and when. Nobody can edit or delete it, the owner included. The owner and accountants can read it.
- The web client has screens for set-up, sign-in, unlock, accepting an invitation, and an Account view.

### Changed
- A copy that was only ever used on the desktop refuses to start as a server until its account has been claimed.

### Fixed
- The version showed as "vv0.2.0" in the web client.
- The "server stopped" notice now stays until the server is back.
- The built web client run with `npm run preview` could not reach the server.

### Known issues
- Each person has one role; several roles at once are not supported yet.
- The audit trail covers accounts only, because nothing else exists yet. There is no screen for reading it.
- Data is not encrypted on disk yet. The parts for it are in the code but not switched on.
- The desktop app in `src-tauri/` has not been compiled and cannot be bundled until the app has its icon set.

### Under the hood
- `docs/ROLES.md` lists the roles and what each may do.
- The server no longer lists settings it does not use in `--help`.

## 0.2.0

The first scaffold. The server starts and serves the web client; there are no ledgers or documents yet.

### New
- `./formledger_oc_install` installs what the app needs, and `./formledger` starts the server and the web client.
- `./build_app --server-only` compiles `bin/formledger`, one program with the web client inside.
- The web client opens on a Home view with a line that says whether the server answers.
- The server listens on this computer only, at `127.0.0.1:8340`, and answers a health check at `/api/health`.
- `docs/BEHAVIOURS.md` lists the 64 behaviors the app commits to, with the sources for each.

### Known issues
- The desktop app in `src-tauri/` has not been compiled and cannot be bundled until the app has its icon set.
- The desktop app's window would not open yet: the server does not answer its sign-in.
- `formledger --help` lists some settings that nothing reads yet.

## 0.1.0

- The repository's first commit: the license, the notice and a short README.
