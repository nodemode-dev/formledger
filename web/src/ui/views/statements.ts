import { ApiError } from "../../engine";
import { money, today } from "../../engine/format";
import {
  balanceSheet,
  fiscalStart,
  profitAndLoss,
  resultLabel,
  type StatementLine,
  type StatementSection,
} from "../../engine/statements";
import { delayedIndicator, h, setAttr, setText } from "../dom";
import { mountTable, type TableHandle } from "../parts/table";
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

interface Section {
  table: TableHandle<StatementLine>;
  title: string;
}

function mountSection(host: HTMLElement, title: string, span = "in this range"): Section {
  const wrap = h("div", { class: "st__section" }, h("h2", { class: "st__heading", text: title }));
  host.append(wrap);
  const table = mountTable<StatementLine>(wrap, {
    label: title,
    columns: [
      { key: "code", label: "Code", width: "var(--st-code)", text: (r) => r.code },
      { key: "name", label: "Account", width: "auto", text: (r) => r.name },
      { key: "amount", label: "Amount", width: "var(--st-amount)", align: "end", text: (r) => money(r.amount), tone: (r) => (r.amount < 0 ? "danger" : "") },
    ],
    rowKey: (r) => r.accountId,
    empty: `No ${title.toLowerCase()} ${span}.`,
    foot: true,
  });
  table.setFoot({ name: `Total ${title.toLowerCase()}`, amount: money(0) });
  return { table, title };
}

function fillSection(s: Section, data: StatementSection): void {
  s.table.setRows(data.lines);
  s.table.setFoot({ name: `Total ${s.title.toLowerCase()}`, amount: money(data.total) });
}

interface Shell {
  root: HTMLElement;
  bar: HTMLFormElement;
  status: HTMLElement;
  summary: HTMLElement;
  sections: HTMLElement;
  run: HTMLButtonElement;
}

function dateField(label: string, input: HTMLInputElement): HTMLElement {
  return h("label", { class: "st__field" }, h("span", { class: "st__label", text: label }), input);
}

function dateInput(name: string): HTMLInputElement {
  return h("input", { class: "input st__date", attrs: { type: "date", name, required: "" } });
}

function mountShell(host: HTMLElement, fields: HTMLElement[]): Shell {
  const run = h("button", { class: "btn btn--primary st__run", attrs: { type: "submit" } }, runIcon(), h("span", { text: "Show" }));
  const bar = h("form", { class: "st__bar", attrs: { role: "search" } }, ...fields, run);
  const status = h("p", { class: "st__status", attrs: { role: "status", "aria-live": "polite" } });
  const sections = h("div", { class: "st__sections" });
  const summary = h("div", { class: "st__summary" });
  const root = h("div", { class: "st" }, bar, status, sections, summary);
  host.append(root);
  return { root, bar, status, summary, sections, run };
}

function summaryLine(host: HTMLElement, label: string): { label: HTMLElement; value: HTMLElement } {
  const l = h("span", { class: "st__sum-label", text: label });
  const v = h("span", { class: "st__sum-value", text: money(0) });
  host.append(h("p", { class: "st__sum" }, l, v));
  return { label: l, value: v };
}

function failText(err: unknown): string {
  return err instanceof ApiError || err instanceof Error ? err.message : "The statement could not be loaded.";
}

function runner(shell: Shell, sections: Section[], load: () => Promise<string>): () => void {
  let seq = 0;
  return () => {
    const mine = ++seq;
    const stop = delayedIndicator(
      () => {
        setAttr(shell.root, "aria-busy", "true");
        for (const s of sections) s.table.setBusy(true);
      },
      () => {
        setAttr(shell.root, "aria-busy", null);
        for (const s of sections) s.table.setBusy(false);
      },
    );
    load()
      .then((line) => {
        if (mine !== seq) return;
        for (const s of sections) s.table.setError("");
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
    mount(host, c) {
      ctx = c;
      const shell = mountShell(host, [dateField("From", from), dateField("To", to)]);
      const income = mountSection(shell.sections, "Income");
      const expenses = mountSection(shell.sections, "Expenses");
      const net = summaryLine(shell.summary, "Net profit");
      refresh = runner(shell, [income, expenses], async () => {
        if (!ctx) return "";
        const p = await profitAndLoss(ctx.api, from.value, to.value);
        fillSection(income, p.income);
        fillSection(expenses, p.expenses);
        setText(net.label, resultLabel(p.netProfit));
        setText(net.value, money(p.netProfit));
        setAttr(net.value, "data-tone", p.netProfit < 0 ? "danger" : null);
        return `From ${p.from} to ${p.to}, posted entries and the reversals of cancelled ones.`;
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
    mount(host, c) {
      ctx = c;
      const shell = mountShell(host, [dateField("As of", asOf)]);
      const assets = mountSection(shell.sections, "Assets", "on this day");
      const liabilities = mountSection(shell.sections, "Liabilities", "on this day");
      const equity = mountSection(shell.sections, "Equity", "on this day");
      const result = summaryLine(shell.summary, "Unclosed result in equity");
      const totalEquity = summaryLine(shell.summary, "Total equity");
      const both = summaryLine(shell.summary, "Total liabilities and equity");
      refresh = runner(shell, [assets, liabilities, equity], async () => {
        if (!ctx) return "";
        const b = await balanceSheet(ctx.api, asOf.value);
        fillSection(assets, b.assets);
        fillSection(liabilities, b.liabilities);
        fillSection(equity, b.equity);
        setText(result.value, money(b.unclosedResult));
        setText(totalEquity.value, money(b.totalEquity));
        setText(both.value, money(b.totalLiabilitiesAndEquity));
        setAttr(both.value, "data-tone", b.balanced ? null : "danger");
        return b.balanced
          ? `As of ${b.asOf}: assets equal liabilities plus equity.`
          : `As of ${b.asOf}: assets and liabilities plus equity differ by ${money(b.assets.total - b.totalLiabilitiesAndEquity)}.`;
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
