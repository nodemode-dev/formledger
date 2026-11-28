import { delayedIndicator, h, setAttr, setText } from "../dom";
import { iconNode } from "../icons";

export interface EmptyText {
  title: string;
  line: string;
}

export interface EmptyBlock {
  el: HTMLElement;
  set(title: string, line: string): void;
}

const EMPTY_TITLE = "Nothing here yet";

export function emptyBlock(text: EmptyText, extraClass = ""): EmptyBlock {
  const title = h("p", { class: "tbl__empty-title", text: text.title });
  const line = h("p", { class: "tbl__empty-line", text: text.line });
  const el = h("div", { class: extraClass ? `tbl__empty ${extraClass}` : "tbl__empty" }, h("span", { class: "tbl__empty-icon", attrs: { "aria-hidden": "true" } }, iconNode("document")), title, line);
  return {
    el,
    set(t, l) {
      setText(title, t);
      setText(line, l);
    },
  };
}

export interface Column<T> {
  key: string;
  label: string;
  width: string;
  align?: "start" | "end";
  text(row: T): string;
  tone?(row: T): string;
  mono?: boolean;
}

export interface TableOptions<T> {
  label: string;
  columns: Column<T>[];
  rowKey(row: T): string;
  empty: string | EmptyText;
  foot?: boolean;
  grow?: boolean;
  onOpen?(row: T): void;
}

export type BadgeTone = "muted" | "info" | "ok" | "warn" | "bad";

const BADGE_TONES: Record<string, BadgeTone> = {
  muted: "muted",
  info: "info",
  ok: "ok",
  warn: "warn",
  bad: "bad",
  draft: "muted",
  confirmed: "info",
  open: "info",
  posted: "ok",
  paid: "ok",
  partpaid: "warn",
  partiallypaid: "warn",
  partial: "warn",
  overdue: "warn",
  cancelled: "bad",
  canceled: "bad",
  void: "bad",
};

export function statusTone(status: string): BadgeTone {
  return BADGE_TONES[status.toLowerCase().replace(/[\s_-]+/g, "")] ?? "muted";
}

const BADGE_LABELS: Record<string, string> = { cancelled: "Canceled" };

const CELL_TONES =new Set(["muted", "danger"]);

function writeCell(cell: HTMLTableCellElement, text: string, tone: string) {
  const badge = cell.firstElementChild instanceof HTMLSpanElement && cell.firstElementChild.classList.contains("badge") ? cell.firstElementChild : null;
  if (tone && !CELL_TONES.has(tone)) {
    setAttr(cell, "data-tone", null);
    const el = badge ?? h("span", { class: "badge" });
    if (!badge) cell.replaceChildren(el);
    setText(el, BADGE_LABELS[text.toLowerCase()] ?? text.charAt(0).toUpperCase() + text.slice(1));
    setAttr(el, "data-tone", statusTone(tone));
    return;
  }
  if (badge) cell.replaceChildren();
  setText(cell, text);
  setAttr(cell, "data-tone", tone || null);
}

export interface TableHandle<T> {
  root: HTMLElement;
  setRows(rows: T[]): void;
  patchRow(row: T): void;
  removeRow(key: string): void;
  setFoot(cells: Record<string, string>): void;
  setBusy(busy: boolean): void;
  setError(message: string): void;
  setEmpty(title: string, line: string): void;
}

export function mountTable<T>(host: HTMLElement, o: TableOptions<T>): TableHandle<T> {
  const align = (c: Column<T>) => ({ "data-align": c.align ?? "start" });
  const body = h("tbody");
  const footCells = new Map<string, HTMLElement>();
  const empty = emptyBlock(typeof o.empty === "string" ? { title: EMPTY_TITLE, line: o.empty } : o.empty);
  const error = h("p", { class: "tbl__error", attrs: { role: "alert" } });
  const table = h(
    "table",
    { class: "tbl__table", attrs: { "aria-label": o.label } },
    h("colgroup", {}, ...o.columns.map((c) => {
      const col = h("col");
      col.style.inlineSize = c.width;
      return col;
    })),
    h("thead", {}, h("tr", {}, ...o.columns.map((c) => h("th", { attrs: { scope: "col", ...align(c) }, text: c.label })))),
    body,
  );
  if (o.foot) {
    const row = h("tr");
    for (const c of o.columns) {
      const cell = h("td", { attrs: align(c) });
      footCells.set(c.key, cell);
      row.append(cell);
    }
    const fill = h("td", { attrs: { colspan: String(o.columns.length), "aria-hidden": "true" } });
    table.append(h("tbody", { class: "tbl__fill" }, h("tr", {}, fill)), h("tfoot", {}, row));
  }
  const root = h("div", { class: o.grow ? "tbl tbl--grow" : "tbl", attrs: o.foot ? { "data-empty": "true", "data-foot": "true" } : { "data-empty": "true" } }, table, empty.el, error);
  host.append(o.grow && o.foot ? h("div", { class: "tbl-wrap" }, root) : root);

  const rows = new Map<string, { el: HTMLTableRowElement; row: T }>();

  const fill = (el: HTMLTableRowElement, row: T) => {
    o.columns.forEach((c, i) => {
      const cell = el.cells[i];
      if (!cell) return;
      writeCell(cell, c.text(row), c.tone?.(row) || "");
    });
  };

  const make = (key: string, row: T): HTMLTableRowElement => {
    const el = h("tr", { attrs: o.onOpen ? { "data-key": key, tabindex: "0" } : { "data-key": key } });
    for (const c of o.columns) el.append(h("td", { attrs: c.mono ? { ...align(c), "data-mono": "true" } : align(c) }));
    fill(el, row);
    return el;
  };

  const open = (target: EventTarget | null) => {
    const el = target instanceof Element ? target.closest<HTMLTableRowElement>("tr[data-key]") : null;
    const hit = el ? rows.get(el.dataset.key ?? "") : undefined;
    if (hit) o.onOpen?.(hit.row);
  };
  if (o.onOpen) {
    setAttr(root, "data-open", "true");
    body.addEventListener("click", (e) => open(e.target));
    body.addEventListener("keydown", (e) => {
      if (e.key === "Enter") open(e.target);
    });
  }

  const mark = () => {
    setAttr(root, "data-empty", rows.size ? null : "true");
    if (o.foot) root.style.setProperty("--tbl-rows", String(rows.size));
  };
  let endBusy: (() => void) | null = null;

  return {
    root,
    setRows(next) {
      const seen = new Set<string>();
      let at: ChildNode | null = body.firstChild;
      for (const row of next) {
        const key = o.rowKey(row);
        seen.add(key);
        let hit = rows.get(key);
        if (hit) {
          hit.row = row;
          fill(hit.el, row);
        } else {
          hit = { el: make(key, row), row };
          rows.set(key, hit);
        }
        if (hit.el === at) at = at.nextSibling;
        else body.insertBefore(hit.el, at);
      }
      for (const [key, hit] of rows) {
        if (seen.has(key)) continue;
        hit.el.remove();
        rows.delete(key);
      }
      mark();
    },
    patchRow(row) {
      const key = o.rowKey(row);
      const hit = rows.get(key);
      if (hit) {
        hit.row = row;
        fill(hit.el, row);
        return;
      }
      const el = make(key, row);
      rows.set(key, { el, row });
      body.append(el);
      mark();
    },
    removeRow(key) {
      const hit = rows.get(key);
      if (!hit) return;
      hit.el.remove();
      rows.delete(key);
      mark();
    },
    setFoot(cells) {
      for (const [key, cell] of footCells) setText(cell, cells[key] ?? "");
    },
    setBusy(busy) {
      if (busy && !endBusy) {
        endBusy = delayedIndicator(
          () => setAttr(root, "data-busy", "true"),
          () => setAttr(root, "data-busy", null),
        );
      } else if (!busy && endBusy) {
        endBusy();
        endBusy = null;
      }
    },
    setError(message) {
      setText(error, message);
    },
    setEmpty(title, line) {
      empty.set(title, line);
    },
  };
}
