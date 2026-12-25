import { ApiError } from "../../engine";
import { minorUnits, money, perCurrency, today } from "../../engine/format";
import {
  balanceSheet,
  fiscalStart,
  profitAndLoss,
  resultLabel,
  type StatementLine,
  type StatementSection,
} from "../../engine/statements";
import { delayedIndicator, h, setAttr, setText } from "../dom";
import { mountExport } from "../parts/exportbtn";
import { hashFor, type ViewContext, type ViewDef } from "../views";

function goOrRefresh(ctx: ViewContext | null, id: string, params: Record<string, string>, refresh: () => void): void {
  if (location.hash === hashFor(id, params)) refresh();
  else ctx?.go(id, params);
}

const SVG = "http://www.w3.org/2000/svg";

function runIcon(): SVGSVGElement {
  const svg = document.createElementNS(SVG, "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("width", "16");
  svg.setAttribute("height", "16");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.75");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  const path = document.createElementNS(SVG, "path");
  path.setAttribute("d", "M4 12a8 8 0 1 0 2.3-5.6M4 4v4h4");
  svg.append(path);
  return svg;
}

interface Figure {
  currency: string;
  value: number;
}

interface TotalRow {
  el: HTMLElement;
  label: HTMLElement;
  value: HTMLElement;
}

interface Section {
  name: string;
  box: HTMLElement;
  list: HTMLElement;
  none: HTMLElement;
  totals: TotalRow[];
}

function figures<T extends { currency: string }>(totals: T[], one: number | undefined, pick: (t: T) => number): Figure[] {
  return totals.length > 1 ? totals.map((t) => ({ currency: t.currency, value: pick(t) })) : [{ currency: "", value: one ?? 0 }];
}

function totalRow(name: string): TotalRow {
  const label = h("span", { text: `Total ${name}` });
  const value = h("span", { class: "num", text: money(0) });
  return { el: h("p", { class: "st__sub" }, label, value), label, value };
}

function mountSection(host: HTMLElement, title: string, span = "in this range"): Section {
  const list = h("div", { class: "st__lines" });
  const none = h("p", { class: "st__none", text: `No ${title.toLowerCase()} ${span}.` });
  const name = title.toLowerCase();
  const total = totalRow(name);
  const box = h("section", { class: "st__section", attrs: { "aria-label": title } }, h("h2", { class: "st__heading", text: title }), list, none, total.el);
  host.append(box);
  return { name, box, list, none, totals: [total] };
}

function lineRow(l: StatementLine, mixed: boolean): HTMLElement {
  return h(
    "div",
    { class: "st__line" },
    h("span", { class: "st__code", text: l.code }),
    h("span", { class: "st__name", text: l.name }),
    h("span", { class: "st__amount num", text: mixed ? perCurrency([{ currency: l.currency, value: l.amount }]) : money(l.amount) }),
  );
}

function fillSection(s: Section, data: StatementSection, totals: Figure[], extra: StatementLine[] = []): void {
  const all = [...data.lines, ...extra];
  const mixed = totals.length > 1;
  s.list.replaceChildren(...all.map((l) => lineRow(l, mixed)));
  setAttr(s.none, "hidden", all.length ? "" : null);
  totals.forEach((t, i) => {
    let row = s.totals[i];
    if (!row) {
      row = totalRow(s.name);
      s.totals.push(row);
      s.box.append(row.el);
    }
    setText(row.label, mixed ? `Total ${s.name}, ${t.currency}` : `Total ${s.name}`);
    setText(row.value, mixed ? money(t.value, minorUnits(t.currency)) : money(t.value));
  });
  for (const row of s.totals.splice(totals.length)) row.el.remove();
}

function fillResult(shell: Shell, label: string, totals: Figure[]): void {
  const mixed = totals.length > 1;
  setText(shell.result.label, label);
  setAttr(shell.result.value, "data-mixed", mixed ? "true" : null);
  setText(shell.result.value, mixed ? perCurrency(totals) : money(totals[0]?.value ?? 0));
}

interface Shell {
  root: HTMLElement;
  bar: HTMLFormElement;
  status: HTMLElement;
  badge: HTMLElement;
  sheet: HTMLElement;
  result: { label: HTMLElement; value: HTMLElement };
}

function dateField(label: string, input: HTMLInputElement): HTMLElement {
  return h("label", { class: "st__field" }, h("span", { class: "st__label", text: label }), input);
}

function dateInput(name: string): HTMLInputElement {
  return h("input", { class: "input st__date", attrs: { type: "date", name, required: "" } });
}

function mountShell(host: HTMLElement, fields: HTMLElement[], resultLabelText: string): Shell {
  const run = h("button", { class: "btn btn--primary st__run", attrs: { type: "submit" } }, runIcon(), h("span", { text: "Show" }));
  const status = h("span", { class: "st__status", attrs: { role: "status", "aria-live": "polite" } });
  const badge = h("span", { class: "badge st__badge", attrs: { "data-tone": "muted" } });
  const bar = h("form", { class: "bar st__bar", attrs: { role: "search" } }, ...fields, run, h("span", { class: "bar__grow" }), status, badge);
  const sheet = h("div", { class: "st__sheet", attrs: { "data-ready": "false" } });
  const label = h("span", { class: "st__result-label", text: resultLabelText });
  const value = h("span", { class: "st__result-value num", text: money(0) });
  const body = h("div", { class: "st__body" }, sheet, h("div", { class: "st__result" }, label, value));
  const root = h("div", { class: "page page--fill st" }, bar, body);
  host.append(root);
  return { root, bar, status, badge, sheet, result: { label, value } };
}

function failText(err: unknown): string {
  return err instanceof ApiError || err instanceof Error ? err.message : "The statement could not be loaded.";
}

function runner(shell: Shell, load: () => Promise<string>): () => void {
  let seq = 0;
  return () => {
    const mine = ++seq;
    const stop = delayedIndicator(
      () => setAttr(shell.root, "aria-busy", "true"),
      () => setAttr(shell.root, "aria-busy", null),
    );
    load()
      .then((line) => {
        if (mine !== seq) return;
        setAttr(shell.sheet, "data-ready", "true");
        setText(shell.status, line);
        setAttr(shell.status, "data-tone", null);
      })
      .catch((err) => {
        if (mine !== seq) return;
        setText(shell.status, failText(err));
        setAttr(shell.status, "data-tone", "danger");
      })
      .finally(stop);
  };
}

function profitAndLossView(): ViewDef {
  let ctx: ViewContext | null = null;
  let refresh: () => void = () => undefined;
  const from = dateInput("from");
  const to = dateInput("to");
  let startSeq = 0;
  return {
    id: "profit-and-loss",
    title: "Profit and loss",
    group: "Ledger",
    nav: true,
    mount(host, c, actions) {
      ctx = c;
      mountExport(actions, { name: "profit-and-loss", params: () => ({ from: from.value, to: to.value }), can: () => c.can("reports.read") });
      const shell = mountShell(host, [dateField("From", from), dateField("To", to)], "Net profit");
      const income = mountSection(shell.sheet, "Income");
      const expenses = mountSection(shell.sheet, "Expenses");
      refresh = runner(shell, async () => {
        if (!ctx) return "";
        const p = await profitAndLoss(ctx.api, from.value, to.value);
        const net = figures(p.totals, p.netProfit, (t) => t.netProfit);
        fillSection(income, p.income, figures(p.totals, p.income.total, (t) => t.income));
        fillSection(expenses, p.expenses, figures(p.totals, p.expenses.total, (t) => t.expenses));
        fillResult(shell, net.length > 1 ? "Net profit or loss" : resultLabel(net[0]?.value ?? 0), net);
        setAttr(shell.result.value, "data-tone", net.length === 1 && (net[0]?.value ?? 0) < 0 ? "danger" : null);
        return `${p.from} to ${p.to}`;
      });
      shell.bar.addEventListener("submit", (e) => {
        e.preventDefault();
        goOrRefresh(ctx, "profit-and-loss", { from: from.value, to: to.value }, refresh);
      });
    },
    show(params) {
      const day = params.get("to") || today();
      to.value = day;
      const given = params.get("from");
      if (given) {
        from.value = given;
        refresh();
        return;
      }
      const mine = ++startSeq;
      from.value = "";
      const api = ctx?.api;
      if (!api) return;
      void fiscalStart(api, day).then((start) => {
        if (mine !== startSeq) return;
        from.value = start;
        refresh();
      });
    },
  };
}

function balanceSheetView(): ViewDef {
  let ctx: ViewContext | null = null;
  let refresh: () => void = () => undefined;
  const asOf = dateInput("asOf");
  return {
    id: "balance-sheet",
    title: "Balance sheet",
    group: "Ledger",
    nav: true,
    mount(host, c, actions) {
      ctx = c;
      mountExport(actions, { name: "balance-sheet", params: () => ({ asOf: asOf.value }), can: () => c.can("reports.read") });
      const shell = mountShell(host, [dateField("As of", asOf)], "Total liabilities and equity");
      const assets = mountSection(shell.sheet, "Assets", "on this day");
      const liabilities = mountSection(shell.sheet, "Liabilities", "on this day");
      const equity = mountSection(shell.sheet, "Equity", "on this day");
      refresh = runner(shell, async () => {
        if (!ctx) return "";
        const b = await balanceSheet(ctx.api, asOf.value);
        fillSection(assets, b.assets, figures(b.totals, b.assets.total, (t) => t.assets));
        fillSection(liabilities, b.liabilities, figures(b.totals, b.liabilities.total, (t) => t.liabilities));
        const unclosed: StatementLine[] = figures(b.totals, b.unclosedResult, (t) => t.unclosedResult)
          .filter((t) => t.value)
          .map((t) => ({ accountId: "", code: "", name: "Unclosed result", currency: t.currency, amount: t.value }));
        fillSection(equity, b.equity, figures(b.totals, b.totalEquity, (t) => t.totalEquity), unclosed);
        fillResult(shell, "Total liabilities and equity", figures(b.totals, b.totalLiabilitiesAndEquity, (t) => t.totalLiabilitiesAndEquity));
        setAttr(shell.badge, "data-tone", b.balanced ? "ok" : "bad");
        setText(shell.badge, b.balanced ? "Balanced" : b.totals.length > 1 ? "Not balanced" : `Out by ${money(Math.abs((b.assets.total ?? 0) - (b.totalLiabilitiesAndEquity ?? 0)))}`);
        return `As of ${b.asOf}`;
      });
      shell.bar.addEventListener("submit", (e) => {
        e.preventDefault();
        goOrRefresh(ctx, "balance-sheet", { asOf: asOf.value }, refresh);
      });
    },
    show(params) {
      asOf.value = params.get("asOf") || today();
      refresh();
    },
  };
}

export const views: ViewDef[] = [profitAndLossView(), balanceSheetView()];
