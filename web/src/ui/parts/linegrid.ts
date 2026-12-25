import { minorUnits, money, moneySample, parseMoney, parseQty, qtyInput, rescale } from "../../engine/format";
import { h, setAttr, setText } from "../dom";
import type { ViewContext } from "../views";
import { mountPicker, type PickerHandle } from "./picker";

export interface GridLine {
  itemId: string;
  description: string;
  qtyMilli: number;
  unitPrice: number;
  taxRateId: string;
  account?: string | undefined;
  priceOpen?: boolean | undefined;
  list?: { price: number; currency: string } | undefined;
}

export interface GridRowState {
  line: GridLine;
  qty: string;
  price: string;
  badQty: boolean;
  badPrice: boolean;
  flags: string[];
  error: string;
  touched: boolean;
}

export interface GridLineTotals {
  subtotal: number;
  tax: number;
  total: number;
}

export interface GridTotals {
  lines: GridLineTotals[];
  subtotal: number;
  tax: number;
  total: number;
}

export interface LineGridOptions {
  family: "sales" | "purchase";
  currency: string;
  readOnly: boolean;
  onChange(lines: GridLine[]): void;
  accountFor?(line: GridLine): string;
}

export interface LineGridHandle {
  root: HTMLElement;
  getLines(): GridLine[];
  setLines(lines: GridLine[], currency?: string): void;
  currency(): string;
  state(): GridRowState[];
  restore(states: GridRowState[], currency: string): void;
  setTotals(totals: GridTotals): void;
  setReadOnly(readOnly: boolean): void;
  setLineError(index: number, message: string): void;
  focusFirst(): void;
  refreshHints(): void;
  setCurrency(code: string): void;
  flagMissing(): number[];
  flagUnread(): number[];
}

const SVG = "http://www.w3.org/2000/svg";
const COLS = ["item", "desc", "qty", "price", "tax"] as const;
type Col = (typeof COLS)[number];
const FLAGS = ["needs-item", "has-unread", "has-error"];

interface Row {
  el: HTMLElement;
  item: PickerHandle;
  desc: HTMLInputElement;
  hint: HTMLElement;
  qty: HTMLInputElement;
  price: HTMLInputElement;
  tax: PickerHandle;
  sub: HTMLElement;
  taxAmt: HTMLElement;
  total: HTMLElement;
  remove: HTMLButtonElement;
  error: HTMLElement;
  line: GridLine;
  touched: boolean;
}

function removeIcon(): SVGSVGElement {
  const svg = document.createElementNS(SVG, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("width", "16");
  svg.setAttribute("height", "16");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.75");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(SVG, "path");
  path.setAttribute("d", "M6 6l12 12M18 6L6 18");
  svg.append(path);
  return svg;
}

function blank(): GridLine {
  return { itemId: "", description: "", qtyMilli: 1000, unitPrice: 0, taxRateId: "", priceOpen: true };
}

function isBlank(l: GridLine): boolean {
  return !l.itemId && !l.description.trim();
}

export function mountLineGrid(host: HTMLElement, ctx: ViewContext, o: LineGridOptions): LineGridHandle {
  const placesFor = minorUnits;
  let currency = o.currency;
  let places = placesFor(currency);
  const fmt = (minor: number) => money(minor, places);
  let readOnly = o.readOnly;
  const rows: Row[] = [];
  let emitted: Row[] = [];

  const head = h(
    "div",
    { class: "grid__row grid__head", attrs: { role: "row" } },
    ...["Item", "Description", "Quantity", "Unit price", "Tax", "Subtotal", "Tax amount", "Amount", ""].map((t) => h("div", { class: "grid__th", attrs: { role: "columnheader" }, text: t })),
  );
  const body = h("div", { class: "grid__body", attrs: { role: "rowgroup" } });
  const addBtn = h("button", { class: "btn grid__add", attrs: { type: "button", title: "Add line (Enter on the last line)" } });
  const plus = document.createElementNS(SVG, "svg");
  plus.setAttribute("viewBox", "0 0 16 16");
  plus.setAttribute("width", "16");
  plus.setAttribute("height", "16");
  plus.setAttribute("fill", "none");
  plus.setAttribute("stroke", "currentColor");
  plus.setAttribute("stroke-width", "1.5");
  plus.setAttribute("stroke-linecap", "round");
  plus.setAttribute("aria-hidden", "true");
  const plusPath = document.createElementNS(SVG, "path");
  plusPath.setAttribute("d", "M8 3v10M3 8h10");
  plus.append(plusPath);
  addBtn.append(plus, h("span", { text: "Add line" }));
  const sumSub = h("span", { class: "grid__sum-value", text: fmt(0) });
  const sumTax = h("span", { class: "grid__sum-value", text: fmt(0) });
  const sumTotal = h("span", { class: "grid__sum-value grid__sum-value--total", text: fmt(0) });
  const totalLabel = h("dt", { text: currency ? `Total ${currency}` : "Total" });
  const totals = h(
    "dl",
    { class: "grid__totals" },
    h("dt", { text: "Subtotal" }),
    h("dd", {}, sumSub),
    h("dt", { text: "Tax" }),
    h("dd", {}, sumTax),
    totalLabel,
    h("dd", {}, sumTotal),
  );
  const root = h(
    "div",
    { class: "grid", attrs: { "data-family": o.family } },
    h("div", { class: "grid__scroll" }, h("div", { class: "grid__table", attrs: { role: "table", "aria-label": "Lines" } }, head, body)),
    h("div", { class: "grid__foot" }, addBtn, totals),
  );
  host.append(root);

  function rateOf(r: Row): number {
    if (!r.line.taxRateId) return 0;
    const picked = r.tax.get();
    const bp = picked && picked.id === r.line.taxRateId ? Number(picked.record.rateBp) : 0;
    return Number.isFinite(bp) ? bp : 0;
  }

  function put(el: HTMLElement, text: string): void {
    const n = el.firstChild;
    if (n instanceof Text && n === el.lastChild) {
      if (n.data !== text) n.data = text;
    } else if (el.textContent !== text || !n) {
      el.replaceChildren(document.createTextNode(text));
    }
  }

  function recompute(): void {
    let s = 0;
    let x = 0;
    for (const r of rows) {
      if (isBlank(r.line) || unread(r)) {
        put(r.sub, "");
        put(r.taxAmt, "");
        put(r.total, "");
        continue;
      }
      const net = Math.round((r.line.qtyMilli * r.line.unitPrice) / 1000);
      const tax = Math.round((net * rateOf(r)) / 10000);
      s += net;
      x += tax;
      put(r.sub, fmt(net));
      put(r.taxAmt, fmt(tax));
      put(r.total, fmt(net));
    }
    put(sumSub, fmt(s));
    put(sumTax, fmt(x));
    put(sumTotal, fmt(s + x));
  }

  function emit(): void {
    recompute();
    o.onChange(collect());
  }

  function idle(r: Row): boolean {
    return isBlank(r.line) && !r.touched;
  }

  function collect(): GridLine[] {
    for (const r of rows) r.el.classList.toggle("is-idle", idle(r));
    emitted = rows.filter((r) => !idle(r));
    return emitted.map((r) => ({ ...r.line }));
  }

  function flagMissing(): number[] {
    const out: number[] = [];
    rows.forEach((r, i) => {
      const bad = !idle(r) && isBlank(r.line);
      if (bad) out.push(i + 1);
      if (bad) setText(r.error, "Needs an item: pick one or remove the line");
      else if (r.el.classList.contains("needs-item")) setText(r.error, "");
      r.el.classList.toggle("needs-item", bad);
    });
    return out;
  }

  function unread(r: Row): string {
    if (idle(r)) return "";
    if (r.qty.classList.contains("is-invalid")) return "The quantity cannot be read: write it like 1.5, above zero";
    if (!r.price.classList.contains("is-invalid")) return "";
    return r.line.list ? `This item is priced in ${r.line.list.currency}: type its price in ${currency}` : `The price cannot be read: write it like ${moneySample(places)}`;
  }

  function flagRow(r: Row): boolean {
    const why = unread(r);
    if (why) setText(r.error, why);
    else if (r.el.classList.contains("has-unread") || r.el.classList.contains("has-error")) setText(r.error, "");
    r.el.classList.toggle("has-unread", Boolean(why));
    r.el.classList.remove("has-error");
    return Boolean(why);
  }

  function flagUnread(): number[] {
    const out: number[] = [];
    rows.forEach((r, i) => {
      if (flagRow(r)) out.push(i + 1);
    });
    return out;
  }

  function takeList(r: Row): void {
    const l = r.line.list;
    if (!l) return;
    const same = !l.currency || l.currency === currency;
    r.line.unitPrice = same ? l.price : 0;
    r.line.priceOpen = false;
    const text = same ? fmt(l.price) : "";
    if (r.price.value !== text) r.price.value = text;
    r.price.classList.toggle("is-invalid", !same);
    if (!same || r.el.classList.contains("has-unread")) flagRow(r);
  }

  function relabel(code: string): void {
    currency = code;
    places = placesFor(code);
    setText(totalLabel, code ? `Total ${code}` : "Total");
  }

  function setCurrency(code: string): void {
    if (code === currency) return;
    const from = places;
    relabel(code);
    for (const r of rows) {
      if (r.line.list) {
        takeList(r);
        continue;
      }
      const v = r.price.classList.contains("is-invalid") ? parseMoney(r.price.value, places) : rescale(r.line.unitPrice, from, places);
      const ok = v !== null && v >= 0;
      if (ok) {
        r.line.unitPrice = v;
        const p = fmt(v);
        if (r.price.value !== p) r.price.value = p;
      }
      r.price.classList.toggle("is-invalid", !ok);
      if (!ok || r.el.classList.contains("has-unread")) flagRow(r);
    }
    recompute();
  }

  function writeHint(r: Row): void {
    const label = r.line.itemId || !o.accountFor ? "" : o.accountFor(r.line);
    const text = r.line.description.trim();
    setAttr(r.desc, "title", text ? (label ? `${text}. Posts to ${label}` : text) : label ? `Posts to ${label}` : null);
    if (r.hint.textContent === label) return;
    setText(r.hint, label);
    r.hint.parentElement?.classList.toggle("has-account", Boolean(label));
  }

  function writeLine(r: Row, l: GridLine): void {
    r.line = { ...l };
    r.touched = false;
    r.el.classList.remove("needs-item", "has-unread", "has-error");
    if (r.desc.value !== l.description) r.desc.value = l.description;
    writeHint(r);
    const q = qtyInput(l.qtyMilli);
    if (r.qty.value !== q) r.qty.value = q;
    const p = fmt(l.unitPrice);
    if (r.price.value !== p) r.price.value = p;
    r.qty.classList.remove("is-invalid");
    r.price.classList.remove("is-invalid");
    takeList(r);
    void r.item.setById(l.itemId);
    void r.tax.setById(l.taxRateId).then(() => {
      if (rows.includes(r) && r.line.taxRateId === l.taxRateId) recompute();
    });
  }

  function clearTotals(r: Row): void {
    put(r.sub, "");
    put(r.taxAmt, "");
    put(r.total, "");
  }

  function applyReadOnly(r: Row): void {
    r.item.setDisabled(readOnly);
    r.tax.setDisabled(readOnly);
    r.desc.readOnly = readOnly;
    r.qty.readOnly = readOnly;
    r.price.readOnly = readOnly;
    r.remove.disabled = readOnly;
  }

  function focusCell(r: Row | undefined, col: Col): void {
    if (!r) return;
    if (col === "item") r.item.focus();
    else if (col === "tax") r.tax.focus();
    else r[col].focus();
  }

  function colOf(r: Row, target: EventTarget | null): Col | null {
    if (target === r.item.input) return "item";
    if (target === r.desc) return "desc";
    if (target === r.qty) return "qty";
    if (target === r.price) return "price";
    if (target === r.tax.input) return "tax";
    return null;
  }

  function addRow(l: GridLine): Row {
    const cell = (cls: string) => h("div", { class: `grid__td ${cls}`, attrs: { role: "cell" } });
    const cItem = cell("grid__c-item");
    const cDesc = cell("grid__c-desc");
    const cQty = cell("grid__c-qty");
    const cPrice = cell("grid__c-price");
    const cTax = cell("grid__c-tax");
    const sub = cell("grid__c-num");
    const taxAmt = cell("grid__c-num");
    const total = cell("grid__c-num grid__c-total");
    const cRm = cell("grid__c-rm");
    const desc = h("input", { class: "input grid__input", attrs: { type: "text", "aria-label": "Description", autocomplete: "off" } });
    const qtyIn = h("input", { class: "input grid__input grid__num", attrs: { type: "text", inputmode: "decimal", "aria-label": "Quantity", autocomplete: "off" } });
    const price = h("input", { class: "input grid__input grid__num", attrs: { type: "text", inputmode: "decimal", "aria-label": "Unit price", autocomplete: "off" } });
    const remove = h("button", { class: "icon-btn grid__rm", attrs: { type: "button", "aria-label": "Remove line", title: "Remove line" } });
    remove.append(removeIcon());
    const hint = h("span", { class: "grid__hint", attrs: { "aria-hidden": "true" } });
    cDesc.append(desc, hint);
    cQty.append(qtyIn);
    cPrice.append(price);
    cRm.append(remove);
    const error = h("div", { class: "grid__err", attrs: { role: "status" } });
    const el = h("div", { class: "grid__row grid__line", attrs: { role: "row" } }, cItem, cDesc, cQty, cPrice, cTax, sub, taxAmt, total, cRm, error);

    const r = {} as Row;
    const item = mountPicker(cItem, ctx, {
      kind: "item",
      label: "Item",
      bare: true,
      onPick: (picked) => {
        if (r.line.itemId !== (picked?.id ?? "")) r.line.account = undefined;
        if (!picked) r.line.list = undefined;
        r.line.itemId = picked?.id ?? "";
        if (picked && r.el.classList.contains("needs-item")) {
          r.el.classList.remove("needs-item");
          setText(r.error, "");
        }
        if (picked) {
          const rec = picked.record;
          if (!r.line.description.trim()) {
            r.line.description = String(rec.description || rec.name || "");
            desc.value = r.line.description;
          }
          if (o.family === "sales" && typeof rec.salePrice === "number") {
            r.line.list = { price: rec.salePrice, currency: String(rec.currency ?? "") };
            if (!currency) setCurrency(r.line.list.currency);
            takeList(r);
          }
          if (typeof rec.taxRateId === "string" && rec.taxRateId) {
            r.line.taxRateId = rec.taxRateId;
            void r.tax.setById(rec.taxRateId).then(recompute);
          }
        }
        writeHint(r);
        emit();
      },
    });
    const tax = mountPicker(cTax, ctx, {
      kind: "tax-rate",
      label: "Tax rate",
      bare: true,
      onPick: (picked) => {
        r.line.taxRateId = picked?.id ?? "";
        emit();
      },
    });
    Object.assign(r, { el, item, desc, hint, qty: qtyIn, price, tax, sub, taxAmt, total, remove, error, line: { ...l }, touched: false });

    desc.addEventListener("input", () => {
      r.line.description = desc.value;
      writeHint(r);
      emit();
    });
    qtyIn.addEventListener("input", () => {
      r.touched = qtyIn.value.trim() !== "";
      const v = parseQty(qtyIn.value);
      const ok = v !== null && v > 0;
      qtyIn.classList.toggle("is-invalid", !ok);
      if (r.el.classList.contains("has-unread")) flagRow(r);
      if (ok) r.line.qtyMilli = v;
      emit();
    });
    qtyIn.addEventListener("blur", () => {
      if (!qtyIn.classList.contains("is-invalid")) qtyIn.value = qtyInput(r.line.qtyMilli);
    });
    price.addEventListener("input", () => {
      r.touched = price.value.trim() !== "";
      const v = parseMoney(price.value, places);
      const ok = v !== null && v >= 0;
      r.line.list = undefined;
      price.classList.toggle("is-invalid", !ok);
      if (r.el.classList.contains("has-unread")) flagRow(r);
      if (ok) {
        r.line.priceOpen = false;
        r.line.unitPrice = v;
      }
      emit();
    });
    price.addEventListener("blur", () => {
      if (!price.classList.contains("is-invalid")) price.value = fmt(r.line.unitPrice);
    });
    remove.addEventListener("click", () => {
      if (readOnly) return;
      dropRow(r);
      emit();
    });
    el.addEventListener("keydown", (ev) => {
      if (readOnly) return;
      const col = colOf(r, ev.target);
      if (!col) return;
      const i = rows.indexOf(r);
      const picker = col === "item" || col === "tax";
      if (ev.key === "Enter" && !ev.shiftKey) {
        ev.preventDefault();
        if (i === rows.length - 1) {
          const next = addRow(blank());
          focusCell(next, "item");
        } else focusCell(rows[i + 1], col);
      } else if (!picker && ev.key === "ArrowDown") {
        ev.preventDefault();
        focusCell(rows[i + 1], col);
      } else if (!picker && ev.key === "ArrowUp") {
        ev.preventDefault();
        focusCell(rows[i - 1], col);
      } else if (ev.key === "Delete" && ev.ctrlKey) {
        ev.preventDefault();
        dropRow(r);
        emit();
        focusCell(rows[i] ?? rows[i - 1], col);
      }
    });

    writeLine(r, l);
    applyReadOnly(r);
    rows.push(r);
    body.append(el);
    return r;
  }

  function stateOf(r: Row): GridRowState {
    return {
      line: { ...r.line },
      qty: r.qty.value,
      price: r.price.value,
      badQty: r.qty.classList.contains("is-invalid"),
      badPrice: r.price.classList.contains("is-invalid"),
      flags: FLAGS.filter((c) => r.el.classList.contains(c)),
      error: r.error.textContent ?? "",
      touched: r.touched,
    };
  }

  function putState(r: Row, s: GridRowState): void {
    writeLine(r, s.line);
    r.touched = s.touched;
    for (const c of FLAGS) r.el.classList.toggle(c, s.flags.includes(c));
    put(r.error, s.error);
    r.qty.value = s.qty;
    r.price.value = s.price;
    r.qty.classList.toggle("is-invalid", s.badQty);
    r.price.classList.toggle("is-invalid", s.badPrice);
  }

  function dropRow(r: Row): void {
    const i = rows.indexOf(r);
    if (i < 0) return;
    if (rows.length === 1) {
      writeLine(r, blank());
      clearTotals(r);
      setText(r.error, "");
      return;
    }
    for (let j = i; j < rows.length - 1; j++) putState(rows[j] as Row, stateOf(rows[j + 1] as Row));
    const last = rows.pop();
    last?.el.remove();
  }

  addBtn.addEventListener("click", () => {
    if (readOnly) return;
    focusCell(addRow(blank()), "item");
  });

  addRow(blank());
  addBtn.disabled = readOnly;

  const handle: LineGridHandle = {
    root,
    getLines: () => collect(),
    currency: () => currency,
    state: () => rows.filter((r) => !idle(r)).map(stateOf),
    restore: (states, code) => {
      handle.setLines(states.map((s) => s.line), code);
      states.forEach((s, i) => putState(rows[i] as Row, s));
      recompute();
      collect();
    },
    setLines: (next, code) => {
      if (code !== undefined && code !== currency) relabel(code);
      const want = Math.max(next.length, 1);
      while (rows.length > want) {
        const r = rows.pop();
        r?.el.remove();
      }
      rows.forEach((r, i) => {
        setText(r.error, "");
        writeLine(r, next[i] ?? blank());
        clearTotals(r);
      });
      for (let i = rows.length; i < want; i++) addRow(next[i] ?? blank());
      recompute();
      collect();
    },
    setTotals: (t) => {
      const targets = emitted.length ? emitted : rows.filter((r) => !isBlank(r.line));
      for (const r of rows) {
        const k = targets.indexOf(r);
        const lt = k >= 0 ? t.lines[k] : undefined;
        if (lt) {
          put(r.sub, fmt(lt.subtotal));
          put(r.taxAmt, fmt(lt.tax));
          put(r.total, fmt(lt.subtotal));
        } else clearTotals(r);
      }
      put(sumSub, fmt(t.subtotal));
      put(sumTax, fmt(t.tax));
      put(sumTotal, fmt(t.total));
    },
    setReadOnly: (value) => {
      readOnly = value;
      addBtn.disabled = value;
      setAttr(root, "data-readonly", value ? "" : null);
      for (const r of rows) applyReadOnly(r);
    },
    setLineError: (index, message) => {
      const r = emitted[index] ?? rows[index];
      if (!r) return;
      setText(r.error, message);
      r.el.classList.toggle("has-error", Boolean(message));
    },
    focusFirst: () => focusCell(rows[0], "item"),
    refreshHints: () => {
      for (const r of rows) writeHint(r);
    },
    flagMissing,
    flagUnread,
    setCurrency,
  };
  return handle;
}
