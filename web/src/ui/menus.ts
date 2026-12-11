import "../styles/menu.css";
import { MAC, MenuBar, isCommand, isSub, keyParts, type MenuCommand, type MenuDef, type MenuHost, type MenuItem } from "./menu";
import { NativeMenus, inTauri, menusInWindow, nativeMenusPossible, wantsNativeMenus } from "./native-menu";
import { zoomIn, zoomOut, zoomReset } from "./ui-scale";

const go = (view: string, label: string): MenuCommand => ({ id: `go.${view}`, label });

const SELLING: MenuItem[] = [go("quotes", "Quotes"), go("sales-orders", "Sales Orders"), go("sales-invoices", "Sales Invoices"), go("payments-in", "Payments Received"), go("receivables-ageing", "Receivables Aging")];
const BUYING: MenuItem[] = [go("purchase-orders", "Purchase Orders"), go("goods-receipts", "Goods Receipts"), go("purchase-invoices", "Purchase Invoices"), go("payments-out", "Payments Made"), go("payables-ageing", "Payables Aging")];
const STOCK: MenuItem[] = [go("delivery-notes", "Delivery Notes"), go("stock-balance", "Stock Balance")];
const LEDGER: MenuItem[] = [go("reports", "All Reports"), go("trial-balance", "Trial Balance"), go("general-ledger", "General Ledger"), go("profit-and-loss", "Profit and Loss"), go("balance-sheet", "Balance Sheet")];
const SETUP: MenuItem[] = [go("setup", "All Setup"), go("customers", "Customers"), go("suppliers", "Suppliers"), go("items", "Items"), go("tax-rates", "Tax Rates"), go("warehouses", "Warehouses"), go("accounts", "Chart of Accounts")];

export const MENUS: MenuDef[] = [
  {
    label: "FormLedger",
    items: [
      { id: "app.about", label: "About FormLedger", on: "native" },
      "-",
      { id: "app.preferences", label: "Preferences...", keys: "Mod+,", on: "mac" },
      { id: "nav.account", label: "Account" },
      "-",
      { id: "app.services", label: "Services", on: "native" },
      "-",
      { id: "app.hide", label: "Hide FormLedger", on: "native" },
      { id: "app.hideOthers", label: "Hide Others", on: "native" },
      { id: "app.showAll", label: "Show All", on: "native" },
      "-",
      { id: "app.quit", label: "Quit FormLedger", keys: "Mod+Q" },
    ],
  },
  {
    label: "File",
    items: [
      { id: "new.salesInvoice", label: "New Invoice", keys: "Mod+N" },
      { id: "new.quote", label: "New Quote" },
      { id: "new.salesOrder", label: "New Sales Order" },
      { id: "new.purchaseOrder", label: "New Purchase Order" },
      { id: "new.purchaseInvoice", label: "New Purchase Invoice" },
      { id: "new.paymentIn", label: "Receive Payment" },
      { id: "new.paymentOut", label: "Make Payment" },
      "-",
      { id: "file.exportCsv", label: "Export CSV..." },
      { id: "file.print", label: "Print...", keys: "Mod+Alt+P" },
      { id: "file.snapshot", label: "Write Snapshot" },
      "-",
      { id: "palette.open", label: "Search...", keys: "Mod+P" },
      "-",
      { id: "window.close", label: "Close Window", keys: "Mod+W" },
    ],
  },
  {
    label: "Edit",
    items: [
      { id: "edit.undo", label: "Undo", keys: "Mod+Z" },
      { id: "edit.redo", label: "Redo", keys: "Mod+Shift+Z" },
      "-",
      { id: "edit.cut", label: "Cut", keys: "Mod+X" },
      { id: "edit.copy", label: "Copy", keys: "Mod+C" },
      { id: "edit.paste", label: "Paste", keys: "Mod+V" },
      { id: "edit.selectAll", label: "Select All", keys: "Mod+A" },
      "-",
      { id: "app.preferences", label: "Preferences...", keys: "Mod+,", on: "other" },
    ],
  },
  {
    label: "View",
    items: [
      { id: "shell.toggleSidebar", label: "Toggle Sidebar", keys: "Mod+\\" },
      { id: "shell.theme.toggle", label: "Toggle Dark Mode", keys: "Mod+Shift+L" },
      { id: "view.dock", label: "Agent Dock", keys: "Mod+J" },
      { id: "view.menus-in-window", label: "Menus in Window", check: true, on: "mac" },
      "-",
      { id: "nav.back", label: "Back", keys: "Mod+[" },
      { id: "nav.forward", label: "Forward", keys: "Mod+]" },
      { id: "app.home", label: "Home" },
      go("dashboards", "Dashboards"),
      "-",
      { id: "view.zoomIn", label: "Zoom In", keys: "Mod+=" },
      { id: "view.zoomOut", label: "Zoom Out", keys: "Mod+-" },
      { id: "view.zoomReset", label: "Actual Size", keys: "Mod+0" },
      "-",
      { id: "app.reload", label: "Reload", keys: "Mod+R" },
      { id: "view.fullscreen", label: "Enter Full Screen", keys: "F11", on: "window" },
      { id: "view.fullscreen", label: "Enter Full Screen", on: "native" },
    ],
  },
  {
    label: "Go",
    items: [
      { id: "app.home", label: "Home" },
      go("dashboards", "Dashboards"),
      go("templates", "Templates"),
      "-",
      { label: "Selling", items: SELLING },
      { label: "Buying", items: BUYING },
      { label: "Stock", items: STOCK },
      { label: "Ledger", items: LEDGER },
      { label: "Setup", items: SETUP },
    ],
  },
  {
    label: "Window",
    items: [
      { id: "window.minimize", label: "Minimize", keys: "Mod+M" },
      { id: "window.maximize", label: MAC ? "Zoom" : "Maximize" },
      "-",
      { id: "window.front", label: "Bring All to Front", on: "native" },
    ],
  },
  {
    label: "Help",
    items: [
      { id: "palette.open", label: "Find a Command...", keys: "Mod+Shift+P" },
      { id: "shell.showShortcuts", label: "Keyboard Shortcuts" },
      "-",
      { id: "help.notices", label: "Third-Party Notices" },
      { id: "help.about", label: "About FormLedger", on: "window" },
    ],
  },
];

const NOT_TEXT = new Set(["button", "checkbox", "radio", "range", "color", "file", "submit", "reset", "image"]);

function textFieldFocused(): boolean {
  const a = document.activeElement;
  if (a instanceof HTMLTextAreaElement) return !a.readOnly && !a.disabled;
  if (a instanceof HTMLInputElement) return !NOT_TEXT.has(a.type) && !a.readOnly && !a.disabled;
  return a instanceof HTMLElement && a.isContentEditable;
}

const win = (act: (w: import("@tauri-apps/api/window").Window) => Promise<unknown>) => (): void => {
  void import("@tauri-apps/api/window").then((m) => act(m.getCurrentWindow())).catch(() => undefined);
};
const zoom = (step: () => Promise<number>) => (): void => {
  void step().catch(() => undefined);
};
const edit = (name: string) => (): void => {
  document.execCommand(name);
};

interface Shell {
  run: () => void;
  enabled: () => boolean;
}

const SHELL: Record<string, Shell> = {
  "edit.undo": { run: edit("undo"), enabled: textFieldFocused },
  "edit.redo": { run: edit("redo"), enabled: textFieldFocused },
  "edit.cut": { run: edit("cut"), enabled: textFieldFocused },
  "edit.copy": { run: edit("copy"), enabled: textFieldFocused },
  "edit.paste": { run: edit("paste"), enabled: textFieldFocused },
  "edit.selectAll": { run: edit("selectAll"), enabled: textFieldFocused },
  "view.zoomIn": { run: zoom(zoomIn), enabled: () => true },
  "view.zoomOut": { run: zoom(zoomOut), enabled: () => true },
  "view.zoomReset": { run: zoom(zoomReset), enabled: () => true },
  "view.fullscreen": { run: win(async (w) => w.setFullscreen(!(await w.isFullscreen()))), enabled: inTauri },
  "window.minimize": { run: win((w) => w.minimize()), enabled: inTauri },
  "window.maximize": { run: win((w) => w.toggleMaximize()), enabled: inTauri },
  "window.close": { run: win((w) => w.close()), enabled: inTauri },
  "app.quit": { run: win((w) => w.close()), enabled: inTauri },
  "app.reload": { run: () => location.reload(), enabled: () => true },
  "help.notices": { run: () => void window.open(`${location.origin}/notices`), enabled: () => true },
};

export function shellEntries(): Array<{ id: string; label: string } & Shell> {
  const labels = new Map<string, string>();
  const walk = (items: MenuItem[]): void => {
    for (const i of items) {
      if (isSub(i)) walk(i.items);
      else if (isCommand(i) && !labels.has(i.id)) labels.set(i.id, i.label.replace(/\.+$/, ""));
    }
  };
  for (const d of MENUS) walk(typeof d.items === "function" ? d.items() : d.items);
  return Object.entries(SHELL).map(([id, s]) => ({ id, label: labels.get(id) ?? id, ...s }));
}

function matches(e: KeyboardEvent, combo: string): boolean {
  const parts = keyParts(combo);
  const key = parts[parts.length - 1] ?? "";
  const mods = new Set(parts.slice(0, -1));
  const mod = MAC ? e.metaKey : e.ctrlKey;
  if (mods.has("Mod") !== mod || mods.has("Shift") !== e.shiftKey || mods.has("Alt") !== e.altKey) return false;
  if (!mods.has("Mod") && (e.ctrlKey || e.metaKey)) return false;
  if (/^[A-Za-z]$/.test(key)) return e.code === `Key${key.toUpperCase()}`;
  if (/^[0-9]$/.test(key)) return e.code === `Digit${key}`;
  if (key === "=") return e.key === "=" || e.key === "+";
  return e.key === key;
}

function keyed(defs: MenuDef[]): MenuCommand[] {
  const out: MenuCommand[] = [];
  const walk = (items: MenuItem[]): void => {
    for (const i of items) {
      if (isSub(i)) walk(i.items);
      else if (isCommand(i) && i.keys && !i.id.startsWith("edit.") && i.on !== "native") out.push(i);
    }
  };
  for (const d of defs) walk(typeof d.items === "function" ? d.items() : d.items);
  return out;
}

function bindKeys(host: MenuHost): void {
  const list = keyed(MENUS);
  window.addEventListener("keydown", (e) => {
    if (e.defaultPrevented || e.repeat) return;
    const hit = list.find((c) => c.keys && matches(e, c.keys));
    if (!hit || !host.enabled(hit.id)) return;
    e.preventDefault();
    host.run(hit.id);
  });
}

export function mountMenus(host: HTMLElement, run: (id: string) => void, isEnabled?: (id: string) => boolean): void {
  const allowed = isEnabled ?? (() => true);
  const menuHost: MenuHost = {
    run: (id) => {
      const s = SHELL[id];
      if (s) s.run();
      else run(id);
    },
    enabled: (id) => {
      const s = SHELL[id];
      if (s) return s.enabled();
      if (id === "view.menus-in-window") return nativeMenusPossible() && allowed(id);
      return allowed(id);
    },
    checked: (id) => id === "view.menus-in-window" && menusInWindow(),
  };
  const inWindow = (): void => {
    new MenuBar(host, menuHost, MENUS);
    bindKeys(menuHost);
  };
  if (wantsNativeMenus()) {
    if (!host.classList.contains("fl-menubar")) host.classList.add("fl-menubar");
    host.hidden = true;
    void new NativeMenus(menuHost, () => MENUS).build().catch(() => {
      document.documentElement.setAttribute("data-menus", "window");
      host.hidden = false;
      inWindow();
    });
    return;
  }
  inWindow();
  if (nativeMenusPossible()) void new NativeMenus(menuHost, () => MENUS, true).build().catch(() => undefined);
}
