import type { Engine, Health } from "../engine";
import { money } from "../engine/format";
import { delayedIndicator, h, ref, setAttr, setText } from "./dom";
import { dismissToast, toast } from "./toast";
import { mountAccount } from "./account";
import { hashFor, mountViews } from "./views";

const SERVER_TOAST = "server-health";

function statusText(health: Health): string {
  switch (health.phase) {
    case "ok":
      return "Server answers";
    case "degraded":
      return "Server answers with an error";
    case "down":
      return "Server does not answer";
    default:
      return "";
  }
}

function bindStatus(engine: Engine): void {
  const line = ref("status");
  const text = ref("status-text");
  const version = ref("status-version");
  let settled = false;
  let wasOk = false;

  const endIndicator = delayedIndicator(
    () => {
      if (!settled) setText(text, "Checking the server");
    },
    () => undefined,
  );

  engine.state.watch("health", (health) => {
    if (health.phase === "idle") return;
    if (!settled) {
      settled = true;
      endIndicator();
    }
    setAttr(line, "data-phase", health.phase);
    setText(text, statusText(health));
    setText(version, health.version ? `v${health.version.replace(/^v/, "")}` : "");
    if (health.phase === "ok") {
      if (!wasOk) dismissToast(SERVER_TOAST);
      wasOk = true;
    } else if (wasOk) {
      wasOk = false;
      toast({ id: SERVER_TOAST, tone: "warning", message: "The server stopped answering. Retrying.", durationMs: 0 });
    }
  });
}

const THEME_KEY = "formledger.theme";

function applyTheme(pref: string): void {
  const d = document.documentElement;
  const light = pref === "light" || (pref === "auto" && matchMedia("(prefers-color-scheme: light)").matches);
  d.setAttribute("data-theme", light ? "light" : "dark");
  d.setAttribute("data-theme-pref", pref);
  document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')?.setAttribute("content", light ? "#f3f1ed" : "#08080a");
  document.querySelectorAll<HTMLElement>("[data-theme-choice]").forEach((b) => setAttr(b, "aria-checked", b.dataset.themeChoice === pref ? "true" : "false"));
}

function bindUserMenu(engine: Engine): void {
  const chip = ref<HTMLButtonElement>("user-chip");
  const menu = ref("user-menu");
  const avatar = ref("user-avatar");
  const close = () => {
    menu.classList.remove("is-visible");
    menu.hidden = true;
    setAttr(chip, "aria-expanded", "false");
  };
  const open = () => {
    menu.hidden = false;
    const r = chip.getBoundingClientRect();
    menu.style.insetInlineStart = `${r.left}px`;
    menu.style.insetBlockEnd = `${window.innerHeight - r.top + 4}px`;
    menu.style.inlineSize = `${Math.max(r.width, 220)}px`;
    setAttr(chip, "aria-expanded", "true");
    requestAnimationFrame(() => menu.classList.add("is-visible"));
  };
  chip.addEventListener("click", () => (menu.hidden ? open() : close()));
  menu.addEventListener("click", (e) => {
    const choice = (e.target as HTMLElement).closest<HTMLElement>("[data-theme-choice]")?.dataset.themeChoice;
    if (choice) {
      try {
        localStorage.setItem(THEME_KEY, choice);
      } catch {
        /* storage off */
      }
      applyTheme(choice);
    }
    close();
  });
  document.addEventListener("pointerdown", (e) => {
    if (!menu.hidden && !menu.contains(e.target as Node) && !chip.contains(e.target as Node)) close();
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !menu.hidden) {
      close();
      chip.focus();
    }
  });
  matchMedia("(prefers-color-scheme: light)").addEventListener("change", () => {
    const pref = document.documentElement.getAttribute("data-theme-pref") || "auto";
    if (pref === "auto") applyTheme(pref);
  });
  applyTheme(document.documentElement.getAttribute("data-theme-pref") || "auto");
  engine.state.watch(
    "me",
    (me) => {
      const n = me ? me.user.name || me.user.email || "Owner" : "";
      const parts = n.split(/[\s@.]+/).filter(Boolean);
      setText(avatar, ((parts[0]?.[0] ?? "") + (parts[1]?.[0] ?? "")).toUpperCase());
    },
    { immediate: true },
  );
}

function bindHistory(engine: Engine): void {
  const back = ref<HTMLButtonElement>("nav-back");
  const fwd = ref<HTMLButtonElement>("nav-forward");
  const group = ref("topbar-group");
  let depth = 0;
  let max = 0;
  history.replaceState({ ...(history.state as object | null), flDepth: 0 }, "");
  const sync = () => {
    back.disabled = depth <= 0;
    fwd.disabled = depth >= max;
  };
  window.addEventListener("hashchange", () => {
    const st = history.state as { flDepth?: number } | null;
    if (st && typeof st.flDepth === "number") depth = st.flDepth;
    else {
      depth += 1;
      max = depth;
      history.replaceState({ flDepth: depth }, "");
    }
    sync();
  });
  back.addEventListener("click", () => history.back());
  fwd.addEventListener("click", () => history.forward());
  engine.state.watch(
    "route",
    (route) => {
      const eyebrow = document.querySelector(`[data-view="${route}"] .page__eyebrow`);
      setText(group, eyebrow?.textContent ?? "");
    },
    { immediate: true },
  );
  sync();
}

function bindNav(engine: Engine): void {
  const home = ref<HTMLAnchorElement>("nav-home");
  home.addEventListener("click", (e) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
    e.preventDefault();
    engine.commands.run("nav.home");
  });
  engine.state.watch(
    "route",
    (route) => {
      setAttr(document.documentElement, "data-route", route);
      setAttr(home, "aria-current", route === "home" ? "page" : null);
    },
    { immediate: true },
  );
}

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
    h("header", { class: "recent__head" }, h("h2", { class: "recent__title", text: title }), h("a", { class: "recent__all", attrs: { href: `#/${view}` }, text: "View all" })),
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
      setText(r.total, d ? money(d.total) : "");
    });
    setText(empty, docs.length ? "" : emptyText);
  };
  const fail = () => {
    fill([]);
    setText(empty, "This list could not be loaded.");
  };
  return { el, fill, fail };
}

function mountHome(engine: Engine): void {
  const home = document.querySelector<HTMLElement>(".view--home .home");
  const placeholder = home?.querySelector(".empty");
  if (!home || !placeholder) return;
  home.classList.add("home--dash");
  const [owedEl, owed] = tile("Owed to you", "receivables-ageing", "Open customer balances");
  const oweEl = tile("You owe", "payables-ageing", "Open supplier balances");
  const cashEl = tile("Cash and bank", "balance-sheet", "Cash and bank accounts");
  const sales = recentBlock("Last sales invoices", "sales-invoices", "sales-doc", "No sales invoices yet. Start one from Sales invoices.");
  const buys = recentBlock("Last purchase invoices", "purchase-invoices", "purchase-doc", "No purchase invoices yet. Start one from Purchase invoices.");
  placeholder.replaceWith(h("div", { class: "tiles" }, owedEl, oweEl[0], cashEl[0]), h("div", { class: "recents" }, sales.el, buys.el));

  const api = engine.api;
  const amount = (t: Tile, p: Promise<number>) =>
    p.then(
      (v) => setText(t.value, money(v)),
      () => setText(t.value, "Not available"),
    );
  let seq = 0;
  const load = () => {
    const me = engine.state.get("me");
    if (engine.state.get("screen") !== "app" || engine.state.get("route") !== "home" || !me || me.claimRequired) return;
    const mine = ++seq;
    const live = () => mine === seq;
    void amount(owed, api.call<{ customers: number }>("GET", "/api/receivables/reconcile").then((r) => r.customers));
    void amount(oweEl[1], api.call<{ suppliers: number }>("GET", "/api/payables/reconcile").then((r) => r.suppliers));
    void amount(
      cashEl[1],
      api.call<{ accounts: { name: string; type: string; isGroup: boolean; balance: number }[] }>("GET", "/api/reports/balances").then((r) =>
        r.accounts.filter((a) => a.type === "asset" && !a.isGroup && /cash|bank/i.test(a.name)).reduce((s, a) => s + a.balance, 0),
      ),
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

export function mountApp(engine: Engine): void {
  bindNav(engine);
  bindUserMenu(engine);
  bindHistory(engine);
  bindStatus(engine);
  mountHome(engine);
  mountAccount(engine);
  mountViews(engine);
}
