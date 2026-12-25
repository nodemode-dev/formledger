import type { Engine } from "../engine";
import { minorUnits, money, perCurrency, today } from "../engine/format";
import { booksSetup, booksWereReady } from "./books-setup";
import { h, setAttr, setText } from "./dom";
import { hashFor } from "./views";

interface Tile {
  value: HTMLElement;
  note: HTMLElement;
}

interface RecentDoc {
  id: string;
  number?: string | null;
  date: string;
  status: string;
  total: number;
  currency: string;
  customerName?: string;
  supplierName?: string;
}

const RECENT_ROWS = 5;

const TONES: Record<string, string> = { draft: "muted", confirmed: "info", open: "info", posted: "ok", paid: "ok", part_paid: "warn", partly_paid: "warn", overdue: "warn", cancelled: "bad" };

function tile(label: string, view: string, note: string): [HTMLAnchorElement, Tile] {
  const value = h("span", { class: "tile__value num" });
  const noteEl = h("span", { class: "tile__note", text: note });
  const el = h("a", { class: "tile", attrs: { href: `#/${view}` } }, h("span", { class: "tile__label", text: label }), value, noteEl);
  return [el, { value, note: noteEl }];
}

function recentBlock(title: string, view: string, form: string, emptyText: string): { el: HTMLElement; fill(docs: RecentDoc[]): void; fail(): void } {
  const rows = Array.from({ length: RECENT_ROWS }, () => {
    const num = h("span", { class: "recent__num" });
    const party = h("span", { class: "recent__party" });
    const date = h("span", { class: "recent__date" });
    const badge = h("span", { class: "badge", attrs: { "data-tone": "muted" } });
    const total = h("span", { class: "recent__total num" });
    const a = h("a", { class: "recent__row", attrs: { href: `#/${view}`, "data-idle": "" } }, num, party, date, badge, total);
    return { a, num, party, date, badge, total };
  });
  const empty = h("p", { class: "recent__empty", text: "" });
  const list = h("div", { class: "recent__list" }, ...rows.map((r) => r.a), empty);
  const el = h(
    "section",
    { class: "recent" },
    h("header", { class: "recent__head" }, h("h3", { class: "recent__title", text: title }), h("a", { class: "recent__all", attrs: { href: `#/${view}` }, text: "View all" })),
    list,
  );
  const fill = (docs: RecentDoc[]) => {
    rows.forEach((r, i) => {
      const d = docs[i];
      setAttr(r.a, "data-idle", d ? null : "");
      setAttr(r.a, "href", d ? hashFor(form, { id: d.id }) : `#/${view}`);
      setText(r.num, d ? d.number || "Draft" : "");
      setText(r.party, d ? d.customerName || d.supplierName || "" : "");
      setText(r.date, d ? d.date : "");
      const status = d ? d.status.replace(/_/g, " ") : "";
      setText(r.badge, status.charAt(0).toUpperCase() + status.slice(1));
      setAttr(r.badge, "data-tone", d ? TONES[d.status] ?? "muted" : "muted");
      setText(r.total, d ? money(d.total, minorUnits(d.currency)) : "");
    });
    setText(empty, docs.length ? "" : emptyText);
  };
  const fail = () => {
    fill([]);
    setText(empty, "This list could not be loaded.");
  };
  return { el, fill, fail };
}

function section(title: string, link: [string, string] | null, ...body: HTMLElement[]): HTMLElement {
  const head = h("header", { class: "home-section__head" }, h("h2", { class: "home-section__title", text: title }));
  if (link) head.append(h("a", { class: "home-section__link", attrs: { href: link[0] }, text: link[1] }));
  return h("section", { class: "home-section", attrs: { "aria-label": title } }, head, ...body);
}

export function mountHome(engine: Engine): void {
  const home = document.querySelector<HTMLElement>(".view--home .home");
  const placeholder = home?.querySelector("[data-ref='home-body']");
  if (!home || !placeholder) return;
  const [owedEl, owed] = tile("Owed to you", "receivables-ageing", "Open customer balances");
  const oweEl = tile("You owe", "payables-ageing", "Open supplier balances");
  const cashEl = tile("Cash and bank", "balance-sheet", "Cash and bank accounts");
  const sales = recentBlock("Last sales invoices", "sales-invoices", "sales-doc", "No sales invoices yet. Start one from Sales invoices.");
  const buys = recentBlock("Last purchase invoices", "purchase-invoices", "purchase-doc", "No purchase invoices yet. Start one from Purchase invoices.");
  const glance = section("At a glance", ["#/dashboards", "Dashboards"], h("div", { class: "tiles" }, owedEl, oweEl[0], cashEl[0]));
  const recent = section("Recent", null, h("div", { class: "recents" }, sales.el, buys.el));
  setAttr(home, "data-asking", booksWereReady() ? null : "");
  const setup = booksSetup(engine, (yes) => {
    glance.hidden = recent.hidden = yes;
    setAttr(home, "data-asking", null);
  });
  placeholder.replaceWith(setup.el, glance, recent);
  document.addEventListener("formledger:live", () => setup.check());

  const api = engine.api;
  const amount = (t: Tile, p: Promise<{ currency: string; value: number }[]>) =>
    p.then(
      (list) => {
        const [first] = list;
        const mixed = list.length > 1;
        setText(t.value, mixed ? perCurrency(list) : money(first?.value ?? 0, minorUnits(first?.currency ?? "")));
        setAttr(t.value, "title", mixed ? perCurrency(list) : null);
        setAttr(t.value, "data-mixed", mixed ? "true" : null);
      },
      () => setText(t.value, "Not available"),
    );
  let seq = 0;
  const load = () => {
    const me = engine.state.get("me");
    if (engine.state.get("screen") !== "app" || engine.state.get("route") !== "home" || !me) return;
    const mine = ++seq;
    const live = () => mine === seq;
    setup.check();
    void amount(owed, api.call<{ totals: { currency: string; customers: number }[] }>("GET", `/api/receivables/reconcile?asOf=${today()}`).then((r) => r.totals.map((t) => ({ currency: t.currency, value: t.customers }))));
    void amount(oweEl[1], api.call<{ totals: { currency: string; suppliers: number }[] }>("GET", `/api/payables/reconcile?asOf=${today()}`).then((r) => r.totals.map((t) => ({ currency: t.currency, value: t.suppliers }))));
    void amount(
      cashEl[1],
      api.call<{ cash: { totals: { currency: string; total: number }[] } }>("GET", `/api/reports/balances?asOf=${today()}`).then((r) => r.cash.totals.map((t) => ({ currency: t.currency, value: t.total }))),
    );
    api
      .call<{ docs: RecentDoc[] }>("GET", `/api/sales/docs?kind=invoice&limit=${RECENT_ROWS}`)
      .then((r) => live() && sales.fill(r.docs), () => live() && sales.fail());
    api
      .call<{ docs: RecentDoc[] }>("GET", `/api/purchase/docs?kind=invoice&limit=${RECENT_ROWS}`)
      .then((r) => live() && buys.fill(r.docs), () => live() && buys.fail());
  };
  engine.state.watch("route", load);
  engine.state.watch("screen", load);
  engine.state.watch("me", load);
}
