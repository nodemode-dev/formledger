import type { Api, Engine } from "../engine";
import { h, ref, setAttr, setText } from "./dom";
import { iconNode, type IconName } from "./icons";
import { VIEW_ABOUT } from "./view-about";
import { VIEW_ICONS } from "./view-icons";
import { ALL_VIEWS } from "./views/index";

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

  for (const group of VIEW_GROUPS) {
    const defs = ALL_VIEWS.filter((d) => d.group === group);
    if (!defs.length) continue;
    if (defs.some((d) => d.nav)) nav.append(h("p", { class: "sb-group", text: group }));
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
      let link: HTMLAnchorElement | null = null;
      if (def.nav) {
        const mark = h("span", { class: "sb-icon" });
        const icon = def.icon ?? VIEW_ICONS[def.id];
        if (icon) mark.append(iconNode(icon));
        link = h("a", { class: "sb-item", attrs: { href: hashFor(def.id) } }, mark, h("span", { class: "sb-label", text: def.title }));
        nav.append(link);
      }
      views.set(def.id, { def, section, body, actions, link, ready: false });
    }
  }

  const leave = () => {
    if (!active) return;
    setAttr(active.section, "data-active", null);
    if (active.link) setAttr(active.link, "aria-current", null);
    active.def.hide?.();
    active = null;
  };

  const apply = () => {
    if (engine.state.get("screen") !== "app") return;
    const { id, params } = parse(location.hash);
    const next = views.get(id);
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
      setText(title, next.def.title);
    }
    next.def.show?.(params);
  };

  engine.state.watch("route", (route) => {
    if (route !== "home" && route !== "account") return;
    leave();
    if (location.hash) history.replaceState(null, "", location.pathname + location.search);
  });
  engine.state.watch("screen", () => apply());
  window.addEventListener("hashchange", apply);
  apply();
}
