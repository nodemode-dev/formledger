use std::sync::Mutex;

use tauri::menu::{Menu, MenuBuilder, MenuEvent, MenuItemBuilder, Submenu, SubmenuBuilder};
use tauri::{AppHandle, Manager, Runtime};

pub struct Zoom(pub Mutex<f64>);

const ZOOM_STEPS: [f64; 9] = [0.67, 0.75, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 1.75];

const SELLING: [(&str, &str); 5] = [
    ("quotes", "Quotes"),
    ("sales-orders", "Sales Orders"),
    ("sales-invoices", "Sales Invoices"),
    ("payments-in", "Payments Received"),
    ("receivables-ageing", "Receivables Aging"),
];
const BUYING: [(&str, &str); 5] = [
    ("purchase-orders", "Purchase Orders"),
    ("goods-receipts", "Goods Receipts"),
    ("purchase-invoices", "Purchase Invoices"),
    ("payments-out", "Payments Made"),
    ("payables-ageing", "Payables Aging"),
];
const STOCK: [(&str, &str); 2] = [("delivery-notes", "Delivery Notes"), ("stock-balance", "Stock Balance")];
const LEDGER: [(&str, &str); 5] = [
    ("reports", "All Reports"),
    ("trial-balance", "Trial Balance"),
    ("general-ledger", "General Ledger"),
    ("profit-and-loss", "Profit and Loss"),
    ("balance-sheet", "Balance Sheet"),
];
const SETUP: [(&str, &str); 7] = [
    ("setup", "All Setup"),
    ("customers", "Customers"),
    ("suppliers", "Suppliers"),
    ("items", "Items"),
    ("tax-rates", "Tax Rates"),
    ("warehouses", "Warehouses"),
    ("accounts", "Chart of Accounts"),
];

fn item<R: Runtime>(app: &AppHandle<R>, id: &str, label: &str, keys: Option<&str>) -> tauri::Result<tauri::menu::MenuItem<R>> {
    let mut b = MenuItemBuilder::with_id(id, label);
    if let Some(k) = keys {
        b = b.accelerator(k);
    }
    b.build(app)
}

fn screens<R: Runtime>(app: &AppHandle<R>, title: &str, list: &[(&str, &str)]) -> tauri::Result<Submenu<R>> {
    let mut b = SubmenuBuilder::new(app, title);
    for (view, label) in list {
        b = b.item(&item(app, &format!("cmd:go.{view}"), label, None)?);
    }
    b.build()
}

pub fn build<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Menu<R>> {
    let app_menu = SubmenuBuilder::new(app, "FormLedger")
        .about(None)
        .separator()
        .item(&item(app, "cmd:app.preferences", "Preferences...", Some("CmdOrCtrl+,"))?)
        .item(&item(app, "cmd:nav.account", "Account", None)?)
        .separator()
        .services()
        .separator()
        .hide()
        .hide_others()
        .show_all()
        .separator()
        .quit()
        .build()?;
    let file = SubmenuBuilder::new(app, "File")
        .item(&item(app, "cmd:new.salesInvoice", "New Invoice", Some("CmdOrCtrl+N"))?)
        .item(&item(app, "cmd:new.quote", "New Quote", None)?)
        .item(&item(app, "cmd:new.salesOrder", "New Sales Order", None)?)
        .item(&item(app, "cmd:new.purchaseOrder", "New Purchase Order", None)?)
        .item(&item(app, "cmd:new.purchaseInvoice", "New Purchase Invoice", None)?)
        .item(&item(app, "cmd:new.paymentIn", "Receive Payment", None)?)
        .item(&item(app, "cmd:new.paymentOut", "Make Payment", None)?)
        .separator()
        .item(&item(app, "cmd:file.exportCsv", "Export CSV...", None)?)
        .item(&item(app, "cmd:file.print", "Print...", Some("CmdOrCtrl+Alt+P"))?)
        .item(&item(app, "cmd:file.snapshot", "Write Snapshot", None)?)
        .separator()
        .item(&item(app, "cmd:palette.open", "Search...", Some("CmdOrCtrl+P"))?)
        .separator()
        .close_window()
        .build()?;
    let edit = SubmenuBuilder::new(app, "Edit")
        .undo()
        .redo()
        .separator()
        .cut()
        .copy()
        .paste()
        .select_all()
        .build()?;
    let view = SubmenuBuilder::new(app, "View")
        .item(&item(app, "cmd:shell.toggleSidebar", "Toggle Sidebar", Some("CmdOrCtrl+\\"))?)
        .item(&item(app, "cmd:shell.theme.toggle", "Toggle Dark Mode", Some("CmdOrCtrl+Shift+L"))?)
        .item(&item(app, "cmd:view.dock", "Agent Dock", Some("CmdOrCtrl+J"))?)
        .item(&item(app, "cmd:view.menus-in-window", "Menus in Window", None)?)
        .separator()
        .item(&item(app, "cmd:nav.back", "Back", Some("CmdOrCtrl+["))?)
        .item(&item(app, "cmd:nav.forward", "Forward", Some("CmdOrCtrl+]"))?)
        .item(&item(app, "cmd:app.home", "Home", None)?)
        .item(&item(app, "cmd:go.dashboards", "Dashboards", None)?)
        .separator()
        .item(&item(app, "zoom:in", "Zoom In", Some("CmdOrCtrl+="))?)
        .item(&item(app, "zoom:out", "Zoom Out", Some("CmdOrCtrl+-"))?)
        .item(&item(app, "zoom:reset", "Actual Size", Some("CmdOrCtrl+0"))?)
        .separator()
        .item(&item(app, "app:reload", "Reload", Some("CmdOrCtrl+R"))?)
        .fullscreen()
        .build()?;
    let go = SubmenuBuilder::new(app, "Go")
        .item(&item(app, "cmd:app.home", "Home", None)?)
        .item(&item(app, "cmd:go.dashboards", "Dashboards", None)?)
        .item(&item(app, "cmd:go.templates", "Templates", None)?)
        .separator()
        .item(&screens(app, "Selling", &SELLING)?)
        .item(&screens(app, "Buying", &BUYING)?)
        .item(&screens(app, "Stock", &STOCK)?)
        .item(&screens(app, "Ledger", &LEDGER)?)
        .item(&screens(app, "Setup", &SETUP)?)
        .build()?;
    let window = SubmenuBuilder::new(app, "Window")
        .minimize()
        .maximize()
        .separator()
        .bring_all_to_front()
        .build()?;
    let help = SubmenuBuilder::new(app, "Help")
        .item(&item(app, "cmd:palette.open", "Find a Command...", Some("CmdOrCtrl+Shift+P"))?)
        .item(&item(app, "cmd:shell.showShortcuts", "Keyboard Shortcuts", None)?)
        .separator()
        .item(&item(app, "app:notices", "Third-Party Notices", None)?)
        .build()?;
    MenuBuilder::new(app)
        .items(&[&app_menu, &file, &edit, &view, &go, &window, &help])
        .build()
}

fn step(current: f64, up: bool) -> f64 {
    if up {
        ZOOM_STEPS.iter().copied().find(|z| *z > current + 0.001).unwrap_or(current)
    } else {
        ZOOM_STEPS.iter().rev().copied().find(|z| *z < current - 0.001).unwrap_or(current)
    }
}

fn apply_zoom<R: Runtime>(app: &AppHandle<R>, window: &tauri::WebviewWindow<R>, how: &str) {
    let zoom = app.state::<Zoom>();
    let mut z = zoom.0.lock().unwrap();
    *z = match how {
        "in" => step(*z, true),
        "out" => step(*z, false),
        _ => 1.0,
    };
    let _ = window.set_zoom(*z);
}

#[tauri::command]
pub fn zoom<R: Runtime>(app: AppHandle<R>, window: tauri::WebviewWindow<R>, how: String) -> Result<(), String> {
    if !matches!(how.as_str(), "in" | "out" | "reset") {
        return Err(format!("unknown zoom step {how}"));
    }
    apply_zoom(&app, &window, &how);
    Ok(())
}

pub fn handle<R: Runtime>(app: &AppHandle<R>, event: MenuEvent) {
    let Some(window) = app.get_webview_window("main") else {
        return;
    };
    let id = event.id().as_ref();
    if let Some(command) = id.strip_prefix("cmd:") {
        let js = format!("window.__formledgerRun && window.__formledgerRun({command:?})");
        let _ = window.eval(js);
        return;
    }
    match id {
        "zoom:in" | "zoom:out" | "zoom:reset" => apply_zoom(app, &window, &id[5..]),
        "app:reload" => {
            let _ = window.eval("location.reload()");
        }
        "app:notices" => {
            let _ = window.eval("window.open(location.origin + '/notices')");
        }
        _ => {}
    }
}
