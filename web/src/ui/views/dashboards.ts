import { change, PERIODS, periodRange, series, top, type Metric, type MetricSeries, type PeriodKey, type TopRow } from "../../engine/dashboards";
import { minorUnits, money, today } from "../../engine/format";
import { h, setAttr, setText } from "../dom";
import { hbarChart, setChartCurrency, sparkline, xyChart, type HBarChart, type XYChart } from "../parts/chart";
import type { ViewContext, ViewDef } from "../views";

const SVG = "http://www.w3.org/2000/svg";
let places = 2;

function arrow(): SVGSVGElement {
  const el = document.createElementNS(SVG, "svg");
  for (const [k, v] of Object.entries({ viewBox: "0 0 16 16", width: "12", height: "12", "aria-hidden": "true", fill: "none", stroke: "currentColor", "stroke-width": "2", "stroke-linecap": "round", "stroke-linejoin": "round" })) el.setAttribute(k, v);
  const p = document.createElementNS(SVG, "path");
  p.setAttribute("d", "M8 13V3M4 7l4-4 4 4");
  el.append(p);
  return el;
}

function card(title: string, target: string, ctx: () => ViewContext | null, kind: string, body: HTMLElement): HTMLElement {
  const link = h("button", { class: "dash__title", text: title, attrs: { type: "button", title: `Open ${title.toLowerCase()} screen` } });
  link.addEventListener("click", () => ctx()?.go(target));
  return h("section", { class: "dash__card", attrs: { "data-kind": kind, "aria-label": title } }, h("header", { class: "dash__head" }, link), h("div", { class: "dash__body" }, body));
}

interface Tile {
  el: HTMLElement;
  fill(s: MetricSeries, goodWhenUp: boolean): void;
  fail(): void;
}

function tile(title: string, target: string, ctx: () => ViewContext | null): Tile {
  const figure = h("p", { class: "kpi__figure num", text: " " });
  const spark = sparkline(`${title} by month`);
  const badge = h("span", { class: "badge kpi__change num", attrs: { "data-tone": "muted" } });
  const arrowBox = h("span", { class: "kpi__arrow" }, arrow());
  const changeText = h("span", { text: " " });
  badge.append(arrowBox, changeText);
  const against = h("span", { class: "kpi__against", text: "against the period before" });
  const body = h("div", { class: "kpi" }, figure, h("div", { class: "kpi__spark" }, spark.el), h("p", { class: "kpi__foot" }, against, badge));
  const el = card(title, target, ctx, "kpi", body);
  return {
    el,
    fill(s, goodWhenUp) {
      places = minorUnits(s.currency);
      setChartCurrency(s.currency);
      setText(figure, `${money(s.total, places)} ${s.currency}`);
      setAttr(figure, "data-tone", s.metric === "profit" && s.total < 0 ? "danger" : null);
      spark.update(s.points.map((p) => p.value));
      const c = change(s.total, s.previous.total);
      const good = c.dir === "flat" ? null : (c.dir === "up") === goodWhenUp;
      setAttr(badge, "data-tone", good === null ? "muted" : good ? "ok" : "bad");
      setAttr(badge, "data-dir", c.dir);
      setText(changeText, c.pct === null ? "new" : Math.abs(c.pct) >= 1000 ? ">999%" : `${Math.abs(c.pct).toFixed(1)}%`);
      setAttr(badge, "aria-label", `${c.dir === "flat" ? "No change" : c.dir === "up" ? "Up" : "Down"}${c.pct === null ? "" : ` ${Math.abs(c.pct).toFixed(1)} percent`} against ${s.previous.from} to ${s.previous.to}, which was ${money(s.previous.total, places)}`);
    },
    fail() {
      setText(figure, "Could not load");
    },
  };
}

function dashboardsView(): ViewDef {
  let ctx: ViewContext | null = null;
  let period: PeriodKey = "last12";
  let seq = 0;
  const getCtx = () => ctx;
  const fmt = (n: number) => money(n, places);
  const tiles = {
    revenue: tile("Revenue", "profit-and-loss", getCtx),
    expenses: tile("Expenses", "profit-and-loss", getCtx),
    profit: tile("Profit", "profit-and-loss", getCtx),
    cash: tile("Cash", "balance-sheet", getCtx),
  };
  const revExp: XYChart = xyChart("bars", "Revenue and expenses by month", fmt);
  const profit: XYChart = xyChart("line", "Profit by month", fmt, true);
  const cash: XYChart = xyChart("line", "Cash balance at each month end", fmt);
  const arap: XYChart = xyChart("line", "Receivables and payables at each month end", fmt);
  const customers: HBarChart = hbarChart("Top customers by invoiced amount before tax", fmt);
  const items: HBarChart = hbarChart("Top items by invoiced amount before tax", fmt);
  const status = h("span", { class: "dash__status", attrs: { "aria-live": "polite" } });
  const buttons = PERIODS.map((p) => {
    const b = h("button", { class: "seg__btn", text: p.label, attrs: { type: "button", "aria-pressed": String(p.key === period) } });
    b.addEventListener("click", () => {
      if (period === p.key) return;
      period = p.key;
      for (const [i, x] of buttons.entries()) setAttr(x, "aria-pressed", String(PERIODS[i]?.key === period));
      void load();
    });
    return b;
  });

  const load = async () => {
    const c = ctx;
    if (!c) return;
    const mine = ++seq;
    const { from, to } = periodRange(period, today());
    setText(status, `${from} to ${to}`);
    const metrics: Metric[] = ["revenue", "expenses", "profit", "cash", "receivables", "payables"];
    try {
      const [rv, ex, pr, ca, ar, ap, tc, ti] = await Promise.all([
        ...metrics.map((m) => series(c.api, m, from, to)),
        top(c.api, "customers", from, to),
        top(c.api, "items", from, to),
      ]) as [MetricSeries, MetricSeries, MetricSeries, MetricSeries, MetricSeries, MetricSeries, TopRow[], TopRow[]];
      if (mine !== seq) return;
      if (rv.leftOut.length) setText(status, `${from} to ${to} · ${rv.currency} only, ${rv.leftOut.join(", ")} not counted`);
      tiles.revenue.fill(rv, true);
      tiles.expenses.fill(ex, false);
      tiles.profit.fill(pr, true);
      tiles.cash.fill(ca, true);
      const periods = rv.points.map((p) => p.period);
      const vals = (s: MetricSeries) => s.points.map((p) => p.value);
      revExp.update(periods, [
        { name: "Revenue", tone: "accent", values: vals(rv) },
        { name: "Expenses", tone: "info", values: vals(ex) },
      ]);
      profit.update(periods, [{ name: "Profit", tone: "ok", values: vals(pr) }]);
      cash.update(periods, [{ name: "Cash", tone: "accent", values: vals(ca) }]);
      arap.update(periods, [
        { name: "Receivables", tone: "accent", values: vals(ar) },
        { name: "Payables", tone: "warn", values: vals(ap) },
      ]);
      customers.update(tc);
      items.update(ti);
    } catch {
      if (mine !== seq) return;
      setText(status, "Could not load the figures. Try again in a moment.");
      for (const t of Object.values(tiles)) t.fail();
    }
  };

  return {
    id: "dashboards",
    title: "Dashboards",
    group: "Ledger",
    nav: false,
    mount(host, c) {
      ctx = c;
      host.append(
        h(
          "div",
          { class: "dash" },
          h("div", { class: "bar" }, h("div", { class: "seg", attrs: { role: "group", "aria-label": "Period" } }, ...buttons), h("span", { class: "bar__grow" }), status),
          h(
            "div",
            { class: "dash__grid" },
            tiles.revenue.el,
            tiles.expenses.el,
            tiles.profit.el,
            tiles.cash.el,
            card("Revenue and expenses by month", "profit-and-loss", getCtx, "chart", revExp.el),
            card("Profit by month", "profit-and-loss", getCtx, "chart", profit.el),
            card("Cash balance", "balance-sheet", getCtx, "chart", cash.el),
            card("Receivables and payables", "balance-sheet", getCtx, "chart", arap.el),
            card("Top customers", "sales-invoices", getCtx, "chart", customers.el),
            card("Top items", "sales-invoices", getCtx, "chart", items.el),
          ),
        ),
      );
    },
    show() {
      void load();
    },
  };
}

export const views: ViewDef[] = [dashboardsView()];
