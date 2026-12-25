import { minorUnits, money as formatMoney } from "../../engine/format";
import {
  KIND_LABELS,
  categoryCounts,
  categoryOf,
  createTemplate,
  deleteTemplate,
  duplicateOf,
  familyOf,
  lineTotal,
  listTemplates,
  matchesQuery,
  updateTemplate,
  type Template,
} from "../../engine/templates";
import { h, setAttr, setText } from "../dom";
import { iconNode } from "../icons";
import { toast } from "../toast";
import type { ViewContext, ViewDef } from "../views";

const PLACEHOLDERS = 8;
const PREVIEW_LINES = 4;
const ALL = "";

interface Card {
  el: HTMLElement;
  kind: HTMLElement;
  party: HTMLElement;
  rows: { desc: HTMLElement; amt: HTMLElement; row: HTMLElement }[];
  total: HTMLElement;
  name: HTMLElement;
  meta: HTMLElement;
  accts: HTMLElement;
  flag: HTMLElement;
  use: HTMLButtonElement;
  edit: HTMLButtonElement;
  dup: HTMLButtonElement;
  del: HTMLButtonElement;
  rename: HTMLInputElement;
  t: Template | null;
  armed: boolean;
}

function btn(label: string, cls: string): HTMLButtonElement {
  return h("button", { class: `btn btn--quiet tplcard__btn ${cls}`, attrs: { type: "button" }, text: label });
}

function money(n: number, currency: string): string {
  return currency ? `${formatMoney(n, minorUnits(currency))} ${currency}` : formatMoney(n);
}

function accountLabel(l: { account?: string | undefined; accountName?: string | undefined }): string {
  if (!l.account) return "";
  return l.accountName ? `${l.account} ${l.accountName}` : l.account;
}

function accountsOf(t: Template): string {
  const seen = new Set<string>();
  for (const l of t.lines) {
    const label = accountLabel(l as { account?: string; accountName?: string });
    if (label) seen.add(label);
  }
  return [...seen].join(" · ");
}

function makeCard(): Card {
  const kind = h("span", { class: "tplmini__kind" });
  const party = h("span", { class: "tplmini__party" });
  const rows = Array.from({ length: PREVIEW_LINES }, () => {
    const desc = h("span", { class: "tplmini__desc" });
    const amt = h("span", { class: "tplmini__amt" });
    return { desc, amt, row: h("div", { class: "tplmini__row" }, desc, amt) };
  });
  const total = h("span", { class: "tplmini__total" });
  const mini = h(
    "div",
    { class: "tplmini", attrs: { "aria-hidden": "true" } },
    h("div", { class: "tplmini__head" }, h("span", { class: "tplmini__brand" }), kind),
    party,
    h("div", { class: "tplmini__rows" }, ...rows.map((r) => r.row)),
    h("div", { class: "tplmini__foot" }, total),
  );
  const flag = h("span", { class: "tplcard__flag" });
  const name = h("span", { class: "tplcard__name" });
  const rename = h("input", { class: "input tplcard__rename", attrs: { type: "text", maxlength: "120", "aria-label": "Template name", hidden: "" } });
  const meta = h("span", { class: "tplcard__meta" });
  const accts = h("span", { class: "tplcard__accts" });
  const use = h("button", { class: "btn btn--primary tplcard__use", attrs: { type: "button" }, text: "Use" });
  const edit = btn("Edit", "tplcard__edit");
  const dup = btn("Duplicate", "tplcard__dup");
  const del = btn("Delete", "tplcard__del");
  const el = h(
    "article",
    { class: "tplcard is-pending", attrs: { "aria-busy": "true" } },
    h("div", { class: "tplcard__thumb" }, mini, flag),
    h("div", { class: "tplcard__text" }, name, rename, meta, accts),
    h("div", { class: "tplcard__actions" }, use, dup, edit, del),
  );
  return { el, kind, party, rows, total, name, meta, accts, flag, use, edit, dup, del, rename, t: null, armed: false };
}

function writeCard(c: Card, t: Template, canWrite: boolean): void {
  c.t = t;
  c.armed = false;
  c.el.classList.remove("is-pending");
  setAttr(c.el, "aria-busy", null);
  setAttr(c.el, "data-id", t.id);
  setAttr(c.el, "data-builtin", t.builtIn ? "" : null);
  setText(c.kind, KIND_LABELS[t.kind]);
  setText(c.party, t.notes || t.description || " ");
  c.rows.forEach((r, i) => {
    const l = t.lines[i];
    r.row.classList.toggle("is-empty", !l);
    setText(r.desc, l ? l.description || l.item || "" : "");
    setAttr(r.row, "title", l ? accountLabel(l as { account?: string; accountName?: string }) || null : null);
    setText(r.amt, l ? (l.currentPrice ? "current price" : money(lineTotal(l), t.currency)) : "");
  });
  setText(c.total, money(t.lines.reduce((s, l) => s + lineTotal(l), 0), t.currency));
  setText(c.name, t.name);
  setText(c.meta, `${KIND_LABELS[t.kind]} · ${t.lines.length} ${t.lines.length === 1 ? "line" : "lines"}`);
  const accts = accountsOf(t);
  setText(c.accts, accts ? `Posts to ${accts}` : "Posts to item accounts");
  setAttr(c.accts, "title", accts || null);
  setText(c.flag, t.builtIn ? "Built in" : "Yours");
  setAttr(c.flag, "data-tone", t.builtIn ? "builtin" : "own");
  setText(c.del, "Delete");
  c.del.classList.remove("is-armed");
  const own = !t.builtIn && canWrite;
  c.edit.classList.toggle("is-off", !own);
  c.del.classList.toggle("is-off", !own);
  c.edit.disabled = !own;
  c.del.disabled = !own;
  c.dup.disabled = !canWrite;
  c.use.disabled = !canWrite;
  c.el.title = t.description;
}

function mount(host: HTMLElement, ctx: ViewContext): () => void {
  let all: Template[] = [];
  let cat = ALL;
  let query = "";
  let seq = 0;

  const searchInput = h("input", { class: "tplgal__input", attrs: { type: "search", placeholder: "Search templates", "aria-label": "Search templates", autocomplete: "off" } });
  const search = h("label", { class: "tplgal__search" }, iconNode("search"), searchInput);
  const cats = h("div", { class: "tplgal__cats", attrs: { role: "group", "aria-label": "Categories" } });
  const rail = h("aside", { class: "tplgal__rail" }, search, cats);
  const heading = h("h2", { class: "tplgal__heading", text: "All templates" });
  const shown = h("span", { class: "tplgal__shown", attrs: { "aria-live": "polite" } });
  const grid = h("div", { class: "tplgal__grid" });
  const empty = h("p", { class: "tplgal__empty", attrs: { hidden: "" }, text: "No template matches. Clear the search or pick another category." });
  const main = h("div", { class: "tplgal__browse" }, h("div", { class: "tplgal__bar" }, heading, shown), grid, empty);
  host.append(h("div", { class: "tplgal" }, rail, main));

  const cards: Card[] = [];
  const canWrite = (t: Template) => ctx.can(familyOf(t.kind) === "sales" ? "sales.draft" : "purchase.draft");
  const catButtons = new Map<string, { b: HTMLButtonElement; count: HTMLElement }>();

  const catButton = (key: string, label: string) => {
    const count = h("span", { class: "tplgal__count" });
    const b = h("button", { class: "tplgal__cat", attrs: { type: "button", "aria-pressed": "false", "data-cat": key } }, h("span", { class: "tplgal__catname", text: label }), count);
    b.addEventListener("click", () => {
      cat = key;
      apply();
    });
    catButtons.set(key, { b, count });
    cats.append(b);
    return { b, count };
  };
  catButton(ALL, "All templates");

  const syncCats = () => {
    const counts = categoryCounts(all);
    const want = new Set([ALL, ...counts.map(([k]) => k)]);
    for (const [k, v] of catButtons) {
      if (!want.has(k)) {
        v.b.remove();
        catButtons.delete(k);
      }
    }
    for (const [k] of counts) if (!catButtons.has(k)) catButton(k, k);
    const order = [ALL, ...counts.map(([k]) => k)];
    order.forEach((k, i) => {
      const v = catButtons.get(k);
      if (v && cats.children[i] !== v.b) cats.insertBefore(v.b, cats.children[i] ?? null);
    });
    setText((catButtons.get(ALL) as { count: HTMLElement }).count, String(all.length));
    for (const [k, n] of counts) setText((catButtons.get(k) as { count: HTMLElement }).count, String(n));
    if (!catButtons.has(cat)) cat = ALL;
  };

  const apply = () => {
    for (const [k, v] of catButtons) setAttr(v.b, "aria-pressed", k === cat ? "true" : "false");
    setText(heading, cat || "All templates");
    let n = 0;
    for (const c of cards) {
      const t = c.t;
      const vis = !!t && (cat === ALL || categoryOf(t) === cat) && matchesQuery(t, query);
      if (c.el.hidden === vis) c.el.hidden = !vis;
      if (vis) n++;
    }
    setText(shown, `${n} shown`);
    empty.hidden = n > 0;
  };

  const ensureCards = (n: number) => {
    while (cards.length < n) {
      const c = makeCard();
      wire(c);
      cards.push(c);
      grid.append(c.el);
    }
    while (cards.length > n) (cards.pop() as Card).el.remove();
  };

  const render = () => {
    syncCats();
    ensureCards(all.length);
    all.forEach((t, i) => writeCard(cards[i] as Card, t, canWrite(t)));
    apply();
  };

  const load = async () => {
    const mine = ++seq;
    try {
      const list = await listTemplates(ctx.api);
      if (mine !== seq) return;
      all = list;
      render();
    } catch (e) {
      toast({ id: "templates", tone: "danger", message: e instanceof Error ? e.message : String(e) });
    }
  };

  const fail = (e: unknown) => toast({ id: "templates", tone: "danger", message: e instanceof Error ? e.message : String(e) });

  function wire(c: Card): void {
    c.use.addEventListener("click", () => {
      if (!c.t) return;
      ctx.go(familyOf(c.t.kind) === "sales" ? "sales-doc" : "purchase-doc", { template: c.t.id });
    });
    c.dup.addEventListener("click", async () => {
      if (!c.t) return;
      try {
        const copy = await createTemplate(ctx.api, duplicateOf(c.t));
        toast({ id: "templates", tone: "success", message: `Made "${copy.name}".` });
        await load();
      } catch (e) {
        fail(e);
      }
    });
    c.del.addEventListener("click", async () => {
      if (!c.t || c.t.builtIn) return;
      if (!c.armed) {
        c.armed = true;
        c.del.classList.add("is-armed");
        setText(c.del, "Delete?");
        return;
      }
      try {
        await deleteTemplate(ctx.api, c.t.id);
        toast({ id: "templates", tone: "success", message: `Deleted "${c.t.name}".` });
        await load();
      } catch (e) {
        fail(e);
      }
    });
    c.del.addEventListener("blur", () => {
      if (!c.armed) return;
      c.armed = false;
      c.del.classList.remove("is-armed");
      setText(c.del, "Delete");
    });
    const closeRename = () => {
      c.rename.hidden = true;
      c.name.hidden = false;
    };
    c.edit.addEventListener("click", () => {
      if (!c.t || c.t.builtIn) return;
      c.rename.value = c.t.name;
      c.name.hidden = true;
      c.rename.hidden = false;
      c.rename.focus();
      c.rename.select();
    });
    c.rename.addEventListener("keydown", async (e) => {
      if (e.key === "Escape") {
        e.preventDefault();
        closeRename();
        return;
      }
      if (e.key !== "Enter" || !c.t) return;
      e.preventDefault();
      const name = c.rename.value.trim();
      if (!name) return;
      try {
        const saved = await updateTemplate(ctx.api, { ...c.t, name });
        closeRename();
        writeCard(c, { ...saved, builtIn: false }, canWrite(saved));
        apply();
      } catch (err) {
        fail(err);
      }
    });
    c.rename.addEventListener("blur", closeRename);
  }

  for (let i = 0; i < PLACEHOLDERS; i++) {
    const c = makeCard();
    wire(c);
    cards.push(c);
    grid.append(c.el);
  }
  searchInput.addEventListener("input", () => {
    query = searchInput.value;
    apply();
  });

  return () => void load();
}

export const views: ViewDef[] = [
  (() => {
    let show: (() => void) | null = null;
    return {
      id: "templates",
      title: "Templates",
      group: "Selling",
      nav: false,
      icon: "template",
      mount(host: HTMLElement, ctx: ViewContext) {
        show = mount(host, ctx);
      },
      show() {
        show?.();
      },
    } satisfies ViewDef;
  })(),
];
