import type { Api, Engine } from "../engine";
import { h, ref, setAttr, setText } from "./dom";
import { iconNode, type IconName } from "./icons";
import { VIEW_ABOUT } from "./view-about";
import { VIEW_ICONS } from "./view-icons";
import { ALL_VIEWS } from "./views/index";
import { HUB_OF, HUB_VIEWS } from "./hubs";

const SIDEBAR: ReadonlyArray<[string, ReadonlyArray<[string, string]>]> = [
  ["Selling", [["quotes", "Quotes"], ["sales-orders", "Sales orders"], ["sales-invoices", "Sales invoices"], ["payments-in", "Payments received"]]],
  ["Buying", [["purchase-orders", "Purchase orders"], ["goods-receipts", "Goods receipts"], ["purchase-invoices", "Purchase invoices"], ["payments-out", "Payments made"]]],
];

const SIDEBAR_HIDDEN: ReadonlyArray<[string, string]> = [["trial-balance", "Trial balance"], ["general-ledger", "General ledger"], ["profit-and-loss", "Profit and loss"]];

const EXTRA_SCREENS: ReadonlyArray<[string, string]> = [["dashboards", "Dashboards"], ["templates", "Templates"]];

export type ViewGroup = "Selling" | "Buying" | "Stock" | "Ledger" | "Setup";

export const VIEW_GROUPS: readonly ViewGroup[] = ["Selling", "Buying", "Stock", "Ledger", "Setup"];

export interface ViewContext {
  engine: Engine;
  api: Api;
  can(action: string): boolean;
  go(id: string, params?: Record<string, string>): void;
}

export interface ViewDef {
  id: string;
  title: string;
  group: ViewGroup;
  nav: boolean;
  icon?: IconName;
  mount(host: HTMLElement, ctx: ViewContext, actions: HTMLElement): void;
  show?(params: URLSearchParams): void;
  refresh?(): void;
  hide?(): void;
}

interface Mounted {
  def: ViewDef;
  section: HTMLElement;
  body: HTMLElement;
  actions: HTMLElement;
  link: HTMLAnchorElement | null;
  ready: boolean;
}

function parse(hash: string): { id: string; params: URLSearchParams } {
  const raw = hash.replace(/^#\/?/, "");
  const cut = raw.indexOf("?");
  return { id: cut < 0 ? raw : raw.slice(0, cut), params: new URLSearchParams(cut < 0 ? "" : raw.slice(cut + 1)) };
}

export function hashFor(id: string, params: Record<string, string> = {}): string {
  const query = new URLSearchParams(params).toString();
  return `#/${id}${query ? `?${query}` : ""}`;
}

export function mountViews(engine: Engine): void {
  const scroller = ref("views");
  const nav = ref("nav-views");
  const title = ref("topbar-title");
  const views = new Map<string, Mounted>();
  let active: Mounted | null = null;

  const ctx: ViewContext = {
    engine,
    api: engine.api,
    can: (action) => engine.state.get("me")?.can.includes(action) ?? false,
    go: (id, params) => {
      location.hash = hashFor(id, params);
    },
  };

  const defsAll = [...ALL_VIEWS, ...HUB_VIEWS];
  const navLink = (id: string, title: string, hidden = false) => {
    const mark = h("span", { class: "sb-icon" });
    const icon = VIEW_ICONS[id];
    if (icon) mark.append(iconNode(icon));
    const a = h("a", { class: "sb-item", attrs: { href: hashFor(id) } }, mark, h("span", { class: "sb-label", text: title }));
    if (hidden) a.hidden = true;
    return a;
  };
  for (const [group, items] of SIDEBAR) {
    nav.append(h("p", { class: "sb-group", text: group }));
    for (const [id, title] of items) nav.append(navLink(id, title));
  }
  for (const [id, title] of SIDEBAR_HIDDEN) nav.append(navLink(id, title, true));
  const links = new Map<string, HTMLAnchorElement>();
  document.querySelectorAll<HTMLAnchorElement>(".sidebar a.sb-item[href^='#/']").forEach((a) => links.set(a.getAttribute("href")!.slice(2), a));
  let hubLink: HTMLAnchorElement | null = null;

  for (const group of VIEW_GROUPS) {
    const defs = defsAll.filter((d) => d.group === group);
    for (const def of defs) {
      const body = h("div", { class: "page__body" });
      const actions = h("div", { class: "page__actions" });
      const section = h(
        "section",
        { class: "view view--page", attrs: { "data-view": def.id, "aria-label": def.title } },
        h(
          "div",
          { class: "page" },
          h(
            "header",
            { class: "page__head" },
            h(
              "div",
              { class: "page__heading" },
              h("p", { class: "page__eyebrow", text: def.group }),
              h("h1", { class: "page__title", text: def.title }),
              h("p", { class: "page__lead", text: VIEW_ABOUT[def.id] ?? "" }),
            ),
            actions,
          ),
          body,
        ),
      );
      scroller.append(section);
      views.set(def.id, { def, section, body, actions, link: links.get(def.id) ?? null, ready: false });
    }
  }

  const leave = () => {
    if (!active) return;
    setAttr(active.section, "data-active", null);
    if (active.link) setAttr(active.link, "aria-current", null);
    if (hubLink) setAttr(hubLink, "aria-current", null);
    hubLink = null;
    active.def.hide?.();
    active = null;
  };

  const apply = () => {
    if (engine.state.get("screen") !== "app") return;
    const { id, params } = parse(location.hash);
    const next = views.get(id);
    if (id === "preferences") {
      history.replaceState(history.state, "", location.pathname + location.search + (active ? hashFor(active.def.id) : ""));
      engine.commands.run("app.preferences");
      return;
    }
    if (!next) {
      if (id) history.replaceState(null, "", location.pathname + location.search);
      return;
    }
    if (!next.ready) {
      next.def.mount(next.body, ctx, next.actions);
      next.ready = true;
    }
    if (active !== next) {
      leave();
      active = next;
      engine.state.set("route", id);
      setAttr(next.section, "data-active", "true");
      if (next.link) {
        setAttr(next.link, "aria-current", "page");
        next.link.scrollIntoView({ block: "nearest" });
      }
      hubLink = links.get(HUB_OF[id] ?? "") ?? null;
      if (hubLink) setAttr(hubLink, "aria-current", "true");
      setText(title, next.def.title);
    }
    next.def.show?.(params);
  };

  engine.state.watch("route", (route) => {
    if (route !== "home" && route !== "account") return;
    leave();
    if (location.hash) history.replaceState(null, "", location.pathname + location.search);
  });
  const screens: Array<[string, string, string]> = defsAll.filter((d) => d.nav || HUB_VIEWS.includes(d)).map((d) => [d.id, d.title, d.group]);
  for (const [id, t] of EXTRA_SCREENS) if (!views.has(id) || !screens.some((s) => s[0] === id)) screens.push([id, t, "Go to"]);
  for (const [id, t, group] of screens) {
    if (engine.commands.get(`go.${id}`)) continue;
    engine.commands.register({
      id: `go.${id}`,
      label: () => (HUB_VIEWS.some((d) => d.id === id) ? `All ${t.toLowerCase()}` : t),
      group: () => group,
      mutates: false,
      enabled: () => engine.state.get("screen") === "app",
      run: () => {
        location.hash = hashFor(id);
      },
    });
  }
  const stale = new Set<Mounted>();
  const refreshActive = () => {
    if (!active) return;
    stale.delete(active);
    if (active.def.refresh) active.def.refresh();
    else active.def.show?.(parse(location.hash).params);
  };
  document.addEventListener("formledger:live", () => {
    for (const v of views.values()) if (v.ready && v !== active && v.def.refresh) stale.add(v);
    refreshActive();
  });
  const ids = [...views.keys()].sort();
  const current = () => {
    const { id, params } = parse(location.hash);
    const route = engine.state.get("route");
    return { view: active ? active.def.id : route, title: active?.def.title ?? (route === "home" ? "Home" : route === "account" ? "Account" : ""), params: Object.fromEntries(params), hash: id ? location.hash : "" };
  };
  engine.commands.register({
    id: "view.open",
    label: () => "Open a page",
    group: () => "Navigation",
    description: "Open any page of the window. id opens one document, payment, receipt or delivery note; kind picks the kind of a new document (quote, order, invoice); status filters a list; from, to and asOf set a report's dates; template starts a document from a template.",
    mutates: false,
    enabled: () => engine.state.get("screen") === "app",
    params: {
      view: { type: "string", required: true, enum: ["home", "account", ...ids] },
      id: { type: "string" },
      kind: { type: "string" },
      status: { type: "string" },
      template: { type: "string" },
      from: { type: "string", description: "YYYY-MM-DD" },
      to: { type: "string", description: "YYYY-MM-DD" },
      asOf: { type: "string", description: "YYYY-MM-DD" },
    },
    run: (p) => {
      const view = String(p?.view ?? "");
      if (view === "home" || view === "account") {
        engine.commands.run(view === "home" ? "nav.home" : "nav.account");
        return current();
      }
      const params: Record<string, string> = {};
      for (const k of ["id", "kind", "status", "template", "from", "to", "asOf"]) if (typeof p?.[k] === "string" && p[k]) params[k] = p[k] as string;
      location.hash = hashFor(view, params);
      return { view, title: views.get(view)?.def.title ?? "", params, hash: location.hash };
    },
  });
  engine.commands.register({
    id: "view.current",
    label: () => "What is on screen",
    group: () => "Navigation",
    description: "The open page, its title and its address parameters.",
    mutates: false,
    run: () => current(),
  });
  engine.commands.register({
    id: "view.refresh",
    label: () => "Refresh this page",
    group: () => "View",
    mutates: false,
    enabled: () => engine.state.get("screen") === "app",
    run: () => {
      refreshActive();
      return current();
    },
  });
  engine.state.watch("screen", () => apply());
  window.addEventListener("hashchange", apply);
  window.addEventListener("hashchange", () => {
    if (active && stale.has(active)) refreshActive();
  });
  apply();
}
