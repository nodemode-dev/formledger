import { h } from "./dom";
import { iconNode } from "./icons";
import { keyFacts } from "./key-notice";
import { VIEW_ABOUT } from "./view-about";
import { VIEW_ICONS } from "./view-icons";
import type { ViewDef, ViewGroup } from "./views";

export interface HubScreen {
  id: string;
  title: string;
  group: ViewGroup;
}

export const REPORT_SCREENS: readonly HubScreen[] = [
  { id: "trial-balance", title: "Trial balance", group: "Ledger" },
  { id: "general-ledger", title: "General ledger", group: "Ledger" },
  { id: "profit-and-loss", title: "Profit and loss", group: "Ledger" },
  { id: "balance-sheet", title: "Balance sheet", group: "Ledger" },
  { id: "receivables-ageing", title: "Receivables aging", group: "Selling" },
  { id: "payables-ageing", title: "Payables aging", group: "Buying" },
  { id: "stock-balance", title: "Stock balance", group: "Stock" },
  { id: "delivery-notes", title: "Delivery notes", group: "Stock" },
];

export const SETUP_SCREENS: readonly HubScreen[] = [
  { id: "customers", title: "Customers", group: "Setup" },
  { id: "suppliers", title: "Suppliers", group: "Setup" },
  { id: "items", title: "Items", group: "Setup" },
  { id: "tax-rates", title: "Tax rates", group: "Setup" },
  { id: "warehouses", title: "Warehouses", group: "Setup" },
  { id: "accounts", title: "Chart of accounts", group: "Setup" },
  { id: "fiscal-years", title: "Fiscal years and periods", group: "Setup" },
];

export const HUB_OF: Record<string, string> = Object.fromEntries([
  ...REPORT_SCREENS.map((s) => [s.id, "reports"]),
  ...SETUP_SCREENS.map((s) => [s.id, "setup"]),
]);

function hub(id: string, title: string, group: ViewGroup, screens: readonly HubScreen[]): ViewDef {
  return {
    id,
    title,
    group,
    nav: false,
    mount(host, ctx) {
      const grid = h("div", { class: "hub" });
      for (const s of screens) {
        const mark = h("span", { class: "hub__icon" });
        const icon = VIEW_ICONS[s.id];
        if (icon) mark.append(iconNode(icon));
        grid.append(
          h(
            "a",
            { class: "hub__card", attrs: { href: `#/${s.id}`, "data-hub-screen": s.id } },
            mark,
            h("span", { class: "hub__name", text: s.title }),
            h("span", { class: "hub__about", text: VIEW_ABOUT[s.id] ?? "" }),
          ),
        );
      }
      host.append(grid);
      if (id === "setup") host.append(keyFacts(ctx.engine));
    },
  };
}

export const HUB_VIEWS: readonly ViewDef[] = [hub("reports", "Reports", "Ledger", REPORT_SCREENS), hub("setup", "Setup", "Setup", SETUP_SCREENS)];
