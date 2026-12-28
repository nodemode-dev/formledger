import { filterEntries, findById, label, lookup, type LookupEntry } from "../../engine/lookups";
import { h, setAttr, setText } from "../dom";
import type { ViewContext } from "../views";

export type PickKind = "customer" | "supplier" | "item" | "tax-rate" | "account" | "warehouse";

export interface Picked {
  id: string;
  code: string;
  name: string;
  record: Record<string, unknown>;
}

export interface PickerOptions {
  kind: PickKind;
  label: string;
  value?: Picked | null;
  required?: boolean;
  bare?: boolean;
  accept?(candidate: Picked): boolean;
  onPick(picked: Picked | null): void;
}

export interface PickerHandle {
  root: HTMLElement;
  input: HTMLInputElement;
  get(): Picked | null;
  set(picked: Picked | null): void;
  setById(id: string): Promise<void>;
  setDisabled(disabled: boolean): void;
  focus(): void;
}

const ROWS = 8;
let seq = 0;
let layer: HTMLElement | null = null;

function overlayLayer(): HTMLElement {
  if (layer && layer.isConnected) return layer;
  layer = h("div", { class: "picker-layer" });
  document.body.append(layer);
  return layer;
}

function toPicked(e: LookupEntry): Picked {
  return { id: e.id, code: e.code, name: e.name, record: e.record };
}

export function mountPicker(host: HTMLElement, ctx: ViewContext, o: PickerOptions): PickerHandle {
  const id = `picker-${++seq}`;
  const input = h("input", {
    class: "input picker__input",
    attrs: {
      type: "text",
      role: "combobox",
      autocomplete: "off",
      spellcheck: "false",
      "aria-label": o.label,
      "aria-autocomplete": "list",
      "aria-expanded": "false",
      "aria-controls": `${id}-list`,
    },
  });
  if (o.required) input.required = true;
  const root = o.bare
    ? h("div", { class: "picker picker--bare", attrs: { "data-kind": o.kind } }, input)
    : h("label", { class: "field picker", attrs: { "data-kind": o.kind } }, h("span", { class: "field__label", text: o.label }), input);
  host.append(root);

  let list: HTMLElement | null = null;
  const rows: HTMLElement[] = [];
  const empty = h("div", { class: "picker__empty", text: "" });
  let shown: LookupEntry[] = [];
  let shownFor = "";
  let active = -1;
  let open = false;
  let value: Picked | null = o.value ?? null;
  let token = 0;
  let wanted = 0;

  function ensureList(): HTMLElement {
    if (list) return list;
    list = h("div", { class: "picker__list", attrs: { id: `${id}-list`, role: "listbox", hidden: "" } });
    for (let i = 0; i < ROWS; i++) {
      const row = h("div", { class: "picker__row", attrs: { role: "option", id: `${id}-o${i}`, hidden: "" } }, h("span", { class: "picker__code" }), h("span", { class: "picker__name" }));
      row.addEventListener("mousedown", (ev) => {
        ev.preventDefault();
        choose(i);
      });
      rows.push(row);
      list.append(row);
    }
    list.append(empty);
    overlayLayer().append(list);
    return list;
  }

  function place(): void {
    if (!list) return;
    const r = input.getBoundingClientRect();
    list.style.left = `${Math.round(r.left)}px`;
    const room = Math.max(list.offsetHeight, 320);
    list.style.minHeight = `${room}px`;
    const below = r.bottom + room <= window.innerHeight || r.top < room;
    list.style.top = `${Math.round(below ? r.bottom : r.top - room)}px`;
    list.style.width = `${Math.max(Math.round(r.width), 240)}px`;
  }

  function mark(i: number): void {
    rows[active]?.classList.remove("is-active");
    active = i;
    const row = rows[active];
    if (row) {
      row.classList.add("is-active");
      setAttr(input, "aria-activedescendant", row.id);
    } else setAttr(input, "aria-activedescendant", null);
  }

  function paint(entries: LookupEntry[], note: string): void {
    shown = entries;
    shownFor = input.value;
    rows.forEach((row, i) => {
      const e = entries[i];
      const [code, name] = [row.children[0], row.children[1]];
      if (e && code && name) {
        setText(code, e.code);
        setText(name, e.name);
        setAttr(row, "hidden", null);
      } else setAttr(row, "hidden", "");
    });
    setText(empty, note);
    setAttr(empty, "hidden", note ? null : "");
    mark(entries.length ? 0 : -1);
  }

  async function refresh(): Promise<void> {
    const mine = ++token;
    try {
      const all = await lookup(ctx.api, o.kind);
      if (mine !== token || !open) return;
      const accept = o.accept;
      const pool = accept ? all.filter((e) => accept(toPicked(e))) : all;
      const hits = filterEntries(pool, input.value, ROWS);
      paint(hits, hits.length ? "" : "No match");
      place();
    } catch (err) {
      if (mine !== token || !open) return;
      paint([], err instanceof Error ? err.message : "Could not load the list");
    }
  }

  function show(): void {
    if (input.disabled) return;
    const el = ensureList();
    place();
    if (!open) {
      open = true;
      setAttr(el, "hidden", null);
      setAttr(input, "aria-expanded", "true");
      window.addEventListener("scroll", place, true);
      window.addEventListener("resize", place);
    }
    void refresh();
  }

  function close(): void {
    if (!open) return;
    open = false;
    token++;
    window.removeEventListener("scroll", place, true);
    window.removeEventListener("resize", place);
    if (list) setAttr(list, "hidden", "");
    setAttr(input, "aria-expanded", "false");
    mark(-1);
  }

  function write(picked: Picked | null): void {
    value = picked;
    const text = picked ? label(picked) : "";
    if (input.value !== text) input.value = text;
  }

  async function commitTyped(text: string, at: number): Promise<void> {
    if (!text) return;
    const all = await lookup(ctx.api, o.kind).catch(() => [] as LookupEntry[]);
    const accept = o.accept;
    const pool = accept ? all.filter((e) => accept(toPicked(e))) : all;
    const q = text.toLowerCase();
    const exact = pool.find((e) => e.active && (e.code.toLowerCase() === q || label(e).toLowerCase() === q));
    const hit = exact ?? (at >= 0 ? shown[at] : undefined) ?? filterEntries(pool, text, 1)[0];
    if (!hit) return;
    const picked = toPicked(hit);
    wanted++;
    write(picked);
    close();
    o.onPick(picked);
  }

  function choose(i: number): void {
    const e = shown[i];
    if (!e) return;
    const picked = toPicked(e);
    wanted++;
    write(picked);
    close();
    o.onPick(picked);
  }

  input.addEventListener("focus", () => input.select());
  input.addEventListener("input", show);
  input.addEventListener("keydown", (ev) => {
    if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
      ev.preventDefault();
      if (!open) {
        show();
        return;
      }
      if (!shown.length) return;
      const n = Math.min(shown.length, ROWS);
      mark(ev.key === "ArrowDown" ? (active + 1) % n : (active - 1 + n) % n);
    } else if (ev.key === "Enter") {
      const text = input.value.trim();
      if (open || (text && (!value || text !== label(value)))) {
        ev.preventDefault();
        ev.stopPropagation();
        void commitTyped(text, open && shownFor === input.value ? active : -1);
      }
    } else if (ev.key === "Escape") {
      if (open) {
        ev.preventDefault();
        ev.stopPropagation();
        close();
        write(value);
      }
    }
  });
  input.addEventListener("blur", () => {
    close();
    if (!input.value.trim()) {
      if (value) {
        value = null;
        o.onPick(null);
      }
    } else write(value);
  });

  write(value);

  return {
    root,
    input,
    get: () => value,
    set: (picked) => {
      wanted++;
      write(picked);
    },
    setById: async (pid) => {
      const mine = ++wanted;
      if (!pid) {
        write(null);
        return;
      }
      if (value && value.id === pid) return;
      const e = await findById(ctx.api, o.kind, pid);
      if (mine === wanted) write(e ? toPicked(e) : null);
    },
    setDisabled: (disabled) => {
      input.disabled = disabled;
      if (disabled) close();
    },
    focus: () => input.focus(),
  };
}
