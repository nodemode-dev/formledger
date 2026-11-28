import { minorUnits } from "../../engine/format";
import { h, setAttr, setText } from "../dom";

const NS = "http://www.w3.org/2000/svg";
const W = 600;
const H = 200;
const LEFT = 64;
const RIGHT = 8;
const TOP = 10;
const FOOT = 22;
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

export type Tone = "accent" | "info" | "ok" | "warn" | "bad";

export interface Series {
  name: string;
  tone: Tone;
  values: number[];
}

export interface XYChart {
  el: HTMLElement;
  update(periods: string[], series: Series[]): void;
}

export interface BarRow {
  code: string;
  name: string;
  value: number;
}

export interface HBarChart {
  el: HTMLElement;
  update(rows: BarRow[]): void;
}

export interface Sparkline {
  el: SVGSVGElement;
  update(values: number[]): void;
}

type Fmt = (n: number) => string;

function svg<K extends keyof SVGElementTagNameMap>(tag: K, attrs: Record<string, string> = {}): SVGElementTagNameMap[K] {
  const el = document.createElementNS(NS, tag);
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
  return el;
}

function fit<T extends Element>(g: Element, n: number, make: () => T): T[] {
  while (g.childElementCount > n) g.lastElementChild?.remove();
  while (g.childElementCount < n) g.append(make());
  return Array.from(g.children) as T[];
}

export function monthName(period: string, withYear = false): string {
  const m = MONTHS[Number(period.slice(5, 7)) - 1] ?? period;
  return withYear ? `${m} ${period.slice(0, 4)}` : m;
}

const COMPACT = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 });

let axisPlaces = 2;

export function setChartCurrency(code: string): void {
  axisPlaces = minorUnits(code);
}

function axisLabel(minor: number): string {
  return COMPACT.format(Math.round(minor / 10 ** axisPlaces));
}

function scale(values: number[]): { lo: number; hi: number } {
  let lo = Math.min(0, ...values);
  let hi = Math.max(0, ...values);
  if (lo === hi) hi = lo + 100;
  return { lo, hi };
}

function frame(label: string): { el: HTMLElement; box: HTMLElement; chart: SVGSVGElement; empty: HTMLElement; readout: HTMLElement; table: HTMLTableElement } {
  const chart = svg("svg", { class: "chart", viewBox: `0 0 ${W} ${H}`, role: "img", "aria-label": label, preserveAspectRatio: "xMidYMid meet" });
  const empty = h("p", { class: "chart__empty", text: "No posted entries in this period", attrs: { hidden: "" } });
  const box = h("div", { class: "chart__box" }, chart, empty);
  const readout = h("p", { class: "chart__readout num", attrs: { "aria-live": "polite" } });
  const table = h("table", { class: "visually-hidden" });
  return { el: h("div", { class: "chart__frame" }, box, readout, table), box, chart, empty, readout, table };
}

function fillTable(table: HTMLTableElement, head: string[], rows: string[][]): void {
  const tr = (cells: string[], tag: "th" | "td") => h("tr", {}, ...cells.map((c) => h(tag, { text: c })));
  table.replaceChildren(h("thead", {}, tr(head, "th")), h("tbody", {}, ...rows.map((r) => tr(r, "td"))));
}

export function xyChart(kind: "bars" | "line", label: string, fmt: Fmt, area = false): XYChart {
  const f = frame(label);
  const grid = svg("g", { class: "chart__grid-g" });
  const ticks = svg("g");
  const zero = svg("line", { class: "chart__base", x1: String(LEFT), x2: String(W - RIGHT) });
  const marks = svg("g");
  const labels = svg("g");
  const hits = svg("g");
  const cursor = svg("line", { class: "chart__cursor", y1: String(TOP), y2: String(H - FOOT), visibility: "hidden" });
  f.chart.append(grid, ticks, marks, zero, cursor, labels, hits);
  let shown: { periods: string[]; series: Series[] } = { periods: [], series: [] };

  const read = (i: number | null) => {
    if (i === null) {
      f.readout.replaceChildren(
        ...shown.series.map((s) => h("span", { class: "chart__key", attrs: { "data-tone": s.tone } }, h("span", { class: "chart__swatch", attrs: { "aria-hidden": "true" } }), s.name)),
      );
      cursor.setAttribute("visibility", "hidden");
      return;
    }
    const p = shown.periods[i] ?? "";
    setText(f.readout, `${monthName(p, true)} · ${shown.series.map((s) => `${s.name} ${fmt(s.values[i] ?? 0)}`).join(" · ")}`);
  };

  return {
    el: f.el,
    update(periods, series) {
      shown = { periods, series };
      const n = periods.length;
      const all = series.flatMap((s) => s.values);
      const empty = all.every((v) => v === 0);
      setAttr(f.empty, "hidden", empty ? null : "");
      setAttr(f.chart, "data-empty", empty ? "true" : null);
      const { lo, hi } = scale(all);
      const span = H - FOOT - TOP;
      const y = (v: number) => TOP + ((hi - v) / (hi - lo)) * span;
      const slot = (W - LEFT - RIGHT) / Math.max(1, n);
      const cx = (i: number) => LEFT + slot * i + slot / 2;
      const levels = lo < 0 ? [hi, 0, lo] : [hi, hi / 2, 0];
      fit(grid, levels.length, () => svg("line", { class: "chart__grid", x1: String(LEFT), x2: String(W - RIGHT) })).forEach((l, i) => {
        const yy = y(levels[i] ?? 0).toFixed(1);
        l.setAttribute("y1", yy);
        l.setAttribute("y2", yy);
      });
      fit(ticks, levels.length, () => svg("text", { class: "chart__tick", x: String(LEFT - 6), "text-anchor": "end", "dominant-baseline": "middle" })).forEach((t, i) => {
        t.setAttribute("y", y(levels[i] ?? 0).toFixed(1));
        t.textContent = axisLabel(levels[i] ?? 0);
      });
      const zy = y(0).toFixed(1);
      zero.setAttribute("y1", zy);
      zero.setAttribute("y2", zy);
      const step = n > 12 ? 2 : 1;
      fit(labels, n, () => svg("text", { class: "chart__tick", "text-anchor": "middle", y: String(H - 6) })).forEach((t, i) => {
        t.setAttribute("x", cx(i).toFixed(1));
        t.textContent = (n - 1 - i) % step === 0 ? monthName(periods[i] ?? "") : "";
      });
      if (kind === "bars") {
        const groups = fit(marks, series.length, () => svg("g"));
        const bw = (slot * 0.72) / Math.max(1, series.length);
        groups.forEach((g, si) => {
          const s = series[si];
          if (!s) return;
          g.setAttribute("data-tone", s.tone);
          fit(g, n, () => svg("rect", { class: "chart__mark chart__bar", rx: "1.5" })).forEach((r, i) => {
            const v = s.values[i] ?? 0;
            const top = Math.min(y(v), y(0));
            r.setAttribute("x", (LEFT + slot * i + slot * 0.14 + bw * si).toFixed(1));
            r.setAttribute("width", Math.max(1, bw - 1).toFixed(1));
            r.setAttribute("y", top.toFixed(1));
            r.setAttribute("height", Math.abs(y(v) - y(0)).toFixed(1));
          });
        });
      } else {
        const groups = fit(marks, series.length, () => {
          const g = svg("g");
          g.append(svg("path", { class: "chart__area" }), svg("path", { class: "chart__line" }), svg("path", { class: "chart__line chart__line--loss" }));
          return g;
        });
        groups.forEach((g, si) => {
          const s = series[si];
          if (!s) return;
          g.setAttribute("data-tone", s.tone);
          const pts = s.values.map((v, i) => `${cx(i).toFixed(1)},${y(v).toFixed(1)}`);
          const line = pts.length ? `M${pts.join("L")}` : "";
          const [areaPath, linePath, lossPath] = Array.from(g.children) as SVGPathElement[];
          linePath?.setAttribute("d", line);
          areaPath?.setAttribute("d", area && pts.length ? `${line}L${cx(n - 1).toFixed(1)},${zy}L${cx(0).toFixed(1)},${zy}Z` : "");
          const loss = s.values.map((v, i) => (v < 0 && area ? `M${cx(i).toFixed(1)},${zy}L${cx(i).toFixed(1)},${y(v).toFixed(1)}` : "")).join("");
          lossPath?.setAttribute("d", loss);
        });
      }
      fit(hits, n, () => {
        const r = svg("rect", { class: "chart__hit", tabindex: "0", y: String(TOP), height: String(span) });
        return r;
      }).forEach((r, i) => {
        r.setAttribute("x", (LEFT + slot * i).toFixed(1));
        r.setAttribute("width", slot.toFixed(1));
        r.setAttribute("aria-label", `${monthName(periods[i] ?? "", true)}: ${series.map((s) => `${s.name} ${fmt(s.values[i] ?? 0)}`).join(", ")}`);
        r.onpointerenter = r.onfocus = () => {
          const x = cx(i).toFixed(1);
          cursor.setAttribute("x1", x);
          cursor.setAttribute("x2", x);
          cursor.setAttribute("visibility", "visible");
          read(i);
        };
        r.onpointerleave = r.onblur = () => read(null);
      });
      read(null);
      fillTable(f.table, ["Month", ...series.map((s) => s.name)], periods.map((p, i) => [monthName(p, true), ...series.map((s) => fmt(s.values[i] ?? 0))]));
    },
  };
}

export function hbarChart(label: string, fmt: Fmt, slots = 5): HBarChart {
  const f = frame(label);
  const rowH = (H - TOP) / slots;
  const rows = svg("g");
  f.chart.append(rows);
  f.empty.textContent = "No posted invoices in this period";
  return {
    el: f.el,
    update(data) {
      setAttr(f.empty, "hidden", data.length ? "" : null);
      const max = Math.max(1, ...data.map((d) => d.value));
      const barW = W - 180 - 110;
      fit(rows, data.length, () => {
        const g = svg("g", { class: "chart__row", tabindex: "0" });
        g.append(
          svg("text", { class: "chart__tick chart__tick--name", x: "0", "dominant-baseline": "middle" }),
          svg("rect", { class: "chart__mark chart__bar", rx: "2", x: "180", "data-tone": "accent" }),
          svg("text", { class: "chart__value", "dominant-baseline": "middle" }),
        );
        return g;
      }).forEach((g, i) => {
        const d = data[i];
        if (!d) return;
        const [name, bar, value] = Array.from(g.children) as [SVGTextElement, SVGRectElement, SVGTextElement];
        const cy = TOP + rowH * i + rowH / 2;
        const w = Math.max(2, (d.value / max) * barW);
        name.setAttribute("y", cy.toFixed(1));
        name.textContent = d.name.length > 24 ? `${d.name.slice(0, 23)}…` : d.name;
        bar.setAttribute("y", (cy - rowH * 0.3).toFixed(1));
        bar.setAttribute("height", (rowH * 0.6).toFixed(1));
        bar.setAttribute("width", w.toFixed(1));
        value.setAttribute("x", (180 + w + 8).toFixed(1));
        value.setAttribute("y", cy.toFixed(1));
        value.textContent = fmt(d.value);
        g.setAttribute("aria-label", `${d.name}: ${fmt(d.value)}`);
        g.onpointerenter = g.onfocus = () => setText(f.readout, `${d.code} · ${d.name} · ${fmt(d.value)}`);
        g.onpointerleave = g.onblur = () => setText(f.readout, "");
      });
      setText(f.readout, "");
      fillTable(f.table, ["Code", "Name", "Value"], data.map((d) => [d.code, d.name, fmt(d.value)]));
    },
  };
}

export function sparkline(label: string): Sparkline {
  const SW = 120;
  const SH = 32;
  const el = svg("svg", { class: "chart spark", viewBox: `0 0 ${SW} ${SH}`, role: "img", "aria-label": label, preserveAspectRatio: "none" });
  const areaPath = svg("path", { class: "chart__area" });
  const linePath = svg("path", { class: "chart__line", "vector-effect": "non-scaling-stroke" });
  el.append(areaPath, linePath);
  return {
    el,
    update(values) {
      const n = values.length;
      if (n < 2 || values.every((v) => v === 0)) {
        linePath.setAttribute("d", `M0,${SH - 2}L${SW},${SH - 2}`);
        areaPath.setAttribute("d", "");
        return;
      }
      const lo = Math.min(...values);
      const hi = Math.max(...values);
      const y = (v: number) => 2 + ((hi - v) / (hi - lo || 1)) * (SH - 4);
      const pts = values.map((v, i) => `${((i / (n - 1)) * SW).toFixed(1)},${y(v).toFixed(1)}`);
      linePath.setAttribute("d", `M${pts.join("L")}`);
      areaPath.setAttribute("d", `M${pts.join("L")}L${SW},${SH}L0,${SH}Z`);
    },
  };
}
