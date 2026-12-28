# Manual: The window, menus and shortcuts

Every menu of FormLedger, the command palette, the keyboard shortcuts and Preferences. The menus are defined in `web/src/ui/menus.ts`; on a Mac, Ctrl in the keys below is Cmd and Alt is Option. **Help > Keyboard Shortcuts** lists them in the app.

## Menus

| Menu | Items |
| --- | --- |
| FormLedger (macOS only) | About FormLedger, Preferences... (Cmd+,), Account, Services, Hide FormLedger, Hide Others, Show All, Quit FormLedger (Cmd+Q) |
| File | New Invoice (Ctrl+N), New Quote, New Sales Order, New Purchase Order, New Purchase Invoice, Receive Payment, Make Payment, Export CSV..., Print... (Ctrl+Alt+P), Write Snapshot, Search... (Ctrl+P), Close Window (Ctrl+W) |
| Edit | Undo (Ctrl+Z), Redo (Ctrl+Shift+Z), Cut, Copy, Paste, Select All, and on Windows and Linux Preferences... (Ctrl+,) |
| View | Toggle Sidebar (Ctrl+\\), Toggle Dark Mode (Ctrl+Shift+L), Agent Dock (Ctrl+J), Assistant, Use the Desktop's Titlebar (Linux), Back (Ctrl+[), Forward (Ctrl+]), Home, Dashboards, Zoom In (Ctrl+=), Zoom Out (Ctrl+-), Actual Size (Ctrl+0), Reload (Ctrl+R), Enter Full Screen (F11 on Windows and Linux) |
| Go | Home, Dashboards, Templates, and the submenus Selling, Buying, Stock, Ledger and Setup |
| Window | Minimize (Ctrl+M), Maximize (Zoom on a Mac), Bring All to Front (macOS) |
| Help | Find a Command... (Ctrl+Shift+P), Keyboard Shortcuts, Third-Party Notices, About FormLedger |

The **Go** submenus:

| Submenu | Screens |
| --- | --- |
| Selling | Quotes, Sales Orders, Sales Invoices, Payments Received, Receivables Aging |
| Buying | Purchase Orders, Goods Receipts, Purchase Invoices, Payments Made, Payables Aging |
| Stock | Delivery Notes, Stock Balance |
| Ledger | All Reports, Trial Balance, General Ledger, Profit and Loss, Balance Sheet |
| Setup | All Setup, Customers, Suppliers, Items, Tax Rates, Warehouses, Chart of Accounts, Fiscal Years and Periods |

A screen shows only the actions your role allows. The address names the screen (for example `#/quotes?status=posted`), so a reload or a bookmark comes back to the same place.

## The command palette

**File > Search...** (Ctrl+P) or **Help > Find a Command...** (Ctrl+Shift+P) opens one palette that reaches every screen and every command of the window. Type part of a name, then Enter.

## Preferences

**Preferences...** (Ctrl+, or Cmd+,) opens a dialog with a section rail; **Done** closes it.

| Section | Settings |
| --- | --- |
| Appearance | Theme: Dark, Light or Match the system (26 themes, FORM-DARK first, and FormLedger's own Dark and Light under More looks); Accent (six colours, which leave debit, credit and chart colours alone); Interface size (75 to 150%, or a Custom size from 50 to 200%) |
| Titlebar (Linux) | Use the desktop's titlebar; Applications menu: Add to the applications menu (AppImage) |
| Company | Company name, printed on every page you send out; Usual accounts for sales without an item, purchases, and goods received but not invoiced yet (the owner sets them) |
| Agents | Dock: Show the agent dock |
| Assistant | Turn on the assistant (owner only), the Provider, its Model (**Show models**), its key (**Save key**, **Remove key**), and **Add provider** for your own (Name, Base URL); see [[Manual-Agents-and-Assistant]] |
| Security | App lock: Ask for the owner's password when the window opens; **Open Account** |
| About | The version |

## The desktop app

The desktop app (macOS, Windows, Linux) runs its own copy of the server on this computer and shows the same window:

- On Windows and Linux FormLedger draws one titlebar with its icon, the menus, the title and the minimise, maximise and close buttons; on Linux, View > Use the Desktop's Titlebar or Preferences > Titlebar hands it back to your desktop. On macOS the menus are in the system menu bar.
- A Linux AppImage adds itself to the applications menu the first time and says so, with Remove.
- The window stays hidden behind a splash until the page has drawn.
- Exports and PDFs are saved straight into your Downloads folder, under a free name (an existing file is never overwritten). There is no save dialog on the desktop.

In a browser (running from source), the window is at http://127.0.0.1:5340 in development or served by the server at http://127.0.0.1:8340; see [[Getting-Started]].

## Related

[[User-Manual]] · [[Web-Client]] · [[Desktop-Shell]]
