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
  engine.state.watch("screen", () => apply());
  window.addEventListener("hashchange", apply);
  apply();
}
