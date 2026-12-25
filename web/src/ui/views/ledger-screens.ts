import { ApiError } from "../../engine/session";
import { amount, loadAccounts, loadAgeing, loadLedger, loadStock, loadTrial, type AgeingRow, type LedgerLine, type StockRow, type TrialRow } from "../../engine/ledger-screens";
import { perCurrency, qty, today } from "../../engine/format";
import { h, setAttr, setText, syncOptions } from "../dom";
import type { ViewContext, ViewDef, ViewGroup } from "../views";
import { mountTable, type Column, type TableHandle } from "../parts/table";
import { mountExport } from "../parts/exportbtn";

interface Control {
  el: HTMLInputElement | HTMLSelectElement;
  read(): string;
}

interface Screen {
  id: string;
  title: string;
  group: ViewGroup;
  controls: (ctx: ViewContext) => { label: string; control: Control }[];
}

const date = (value: string): Control => {
  const el = h("input", { class: "input ls__date", attrs: { type: "date", value } });
  return { el, read: () => el.value };
};

const choose = (options: [string, string][]): Control => {
  const el = h("select", { class: "input ls__select" });
  for (const [value, label] of options) el.append(h("option", { text: label, attrs: { value } }));
  return { el, read: () => el.value };
};

const dash = (n: number, currency: string) => (n ? amount(n, currency) : "");
const named = <T extends { name: string; currency: string }>(rows: T[]): T[] => rows.map((r) => ({ ...r, name: `${r.name} · ${r.currency}` }));
const OPENING = "opening";
const PICK = "Pick an account to see its ledger lines.";

function shell(host: HTMLElement, controls: { label: string; control: Control }[], onChange: () => void) {
  const bar = h("div", { class: "bar ls__bar" });
  for (const { label, control } of controls) {
    const field = h("label", { class: "ls__field" }, h("span", { class: "ls__label", text: label }), control.el);
    control.el.addEventListener("change", onChange);
    bar.append(field);
  }
  const status = h("span", { class: "ls__status", attrs: { role: "status" } });
  const badge = h("span", { class: "badge ls__badge", attrs: { "data-tone": "muted" } });
  bar.append(h("span", { class: "bar__grow" }), status, badge);
  const tableHost = h("div", { class: "ls__table" });
  host.append(h("div", { class: "page page--fill ls" }, bar, tableHost));
  return { status, badge, tableHost };
}

function mark(badge: HTMLElement, tone: string, text: string) {
  setAttr(badge, "data-tone", tone);
  setText(badge, text);
}

function guard(table: TableHandle<never>, status: HTMLElement) {
  let serial = 0;
  return async (run: () => Promise<string>) => {
    const mine = ++serial;
    table.setBusy(true);
    try {
      const text = await run();
      if (mine !== serial) return;
      table.setError("");
      setText(status, text);
    } catch (e) {
      if (mine !== serial) return;
      table.setError(e instanceof ApiError ? e.message : "The figures could not be read.");
      setText(status, "");
    } finally {
      if (mine === serial) table.setBusy(false);
    }
  };
}

const num = <T extends { currency: string }>(key: string, label: string, pick: (r: T) => number, width = "110px", blank = false): Column<T> => ({
  key,
  label,
  width,
  align: "end",
  text: (r) => (blank ? dash(pick(r), r.currency) : amount(pick(r), r.currency)),
});

function trialScreen(): ViewDef {
  let reload = () => {};
  return {
    id: "trial-balance",
    title: "Trial balance",
    group: "Ledger",
    nav: true,
    mount(host, ctx, actions) {
      const asOf = date(today());
      mountExport(actions, { name: "trial-balance", params: () => ({ asOf: asOf.read() }), can: () => ctx.can("reports.read") });
      const { status, badge, tableHost } = shell(host, [{ label: "As of", control: asOf }], () => reload());
      const cols: Column<TrialRow>[] = [
        { key: "code", label: "Code", width: "110px", mono: true, text: (r) => r.code },
        { key: "name", label: "Account", width: "auto", text: (r) => r.name },
        { key: "type", label: "Type", width: "110px", text: (r) => r.type, tone: () => "muted" },
        num("debit", "Debit", (r) => r.debit, "130px", true),
        num("credit", "Credit", (r) => r.credit, "130px", true),
      ];
      const table = mountTable<TrialRow>(tableHost, { label: "Trial balance", columns: cols, rowKey: (r) => r.accountId, empty: { title: "No ledger lines yet", line: "Post an invoice, a payment or a journal entry and its accounts appear here." }, foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const t = await loadTrial(ctx.api, asOf.read());
          if (t.totals.length > 1) {
            table.setRows(named(t.rows));
            table.setFoot({ name: `Totals: ${perCurrency(t.totals.map((c) => ({ currency: c.currency, value: c.debit })))}` });
            mark(badge, t.balanced ? "ok" : "bad", t.balanced ? "Balanced" : "Not balanced");
            return `${t.rows.length} accounts with a balance`;
          }
          const { currency, debit, credit } = t.totals[0] ?? { currency: "", debit: 0, credit: 0 };
          table.setRows(t.rows);
          table.setFoot({ name: "Total", debit: amount(debit, currency), credit: amount(credit, currency) });
          mark(badge, t.balanced ? "ok" : "bad", t.balanced ? "Balanced" : `Out by ${amount(Math.abs(debit - credit), currency)}`);
          return `${t.rows.length} accounts with a balance`;
        });
    },
    show() {
      reload();
    },
  };
}

function ledgerScreen(): ViewDef {
  let reload = () => {};
  let syncAccounts = () => {};
  return {
    id: "general-ledger",
    title: "General ledger",
    group: "Ledger",
    nav: true,
    mount(host, ctx, actions) {
      const account = choose([["", "Choose an account"]]);
      const from = date("");
      const to = date(today());
      mountExport(actions, { name: "general-ledger", params: () => ({ account: account.read(), from: from.read(), to: to.read() }), can: () => ctx.can("reports.read") });
      const { status, tableHost } = shell(
        host,
        [
          { label: "Account", control: account },
          { label: "From", control: from },
          { label: "To", control: to },
        ],
        () => reload(),
      );
      const cols: Column<LedgerLine>[] = [
        { key: "date", label: "Date", width: "110px", mono: true, text: (r) => r.date },
        { key: "number", label: "Entry", width: "150px", mono: true, text: (r) => r.number },
        { key: "memo", label: "Memo", width: "auto", text: (r) => r.memo, tone: (r) => (r.entryId === OPENING ? "muted" : "") },
        num("debit", "Debit", (r) => r.debit, "120px", true),
        num("credit", "Credit", (r) => r.credit, "120px", true),
        num("balance", "Balance", (r) => r.balance, "130px"),
      ];
      const table = mountTable<LedgerLine>(tableHost, { label: "General ledger", columns: cols, rowKey: (r) => `${r.entryId}:${r.lineNo}`, empty: { title: "No account chosen", line: PICK }, foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () => {
        if (!account.read()) return;
        void run(async () => {
          const l = await loadLedger(ctx.api, account.read(), from.read(), to.read());
          table.setEmpty("No lines in this range", "Pick another date range or account to see its ledger lines.");
          const first: LedgerLine = { date: from.read(), number: "", entryId: OPENING, lineNo: 0, memo: "Opening balance", debit: 0, credit: 0, balance: l.opening, currency: l.account.currency };
          table.setRows([first, ...l.lines]);
          const sum = (pick: (r: LedgerLine) => number) => l.lines.reduce((s, r) => s + pick(r), 0);
          table.setFoot({ memo: "Closing balance", debit: dash(sum((r) => r.debit), l.account.currency), credit: dash(sum((r) => r.credit), l.account.currency), balance: amount(l.closing, l.account.currency) });
          return `${l.totalLines} lines${l.totalLines > l.lines.length ? `, first ${l.lines.length} shown` : ""}`;
        });
      };
      syncAccounts = () =>
        void loadAccounts(ctx.api)
          .then((list) => syncOptions(account.el as HTMLSelectElement, list.map((a) => ({ value: a.code, text: `${a.code}  ${a.name}` }))))
          .catch((e) => table.setError(e instanceof ApiError ? e.message : "The accounts could not be read."));
    },
    show() {
      syncAccounts();
      reload();
    },
  };
}

function ageingScreen(id: string, title: string, group: ViewGroup, side: "receivables" | "payables", party: string): ViewDef {
  let reload = () => {};
  return {
    id,
    title,
    group,
    nav: true,
    mount(host, ctx, actions) {
      const asOf = date(today());
      const by = choose([
        ["due", "Due date"],
        ["date", "Invoice date"],
      ]);
      const { status, tableHost } = shell(
        host,
        [
          { label: "As of", control: asOf },
          { label: "Counted from", control: by },
        ],
        () => reload(),
      );
      tableHost.dataset.ageing = "true";
      mountExport(actions, { name: id, params: () => ({ asOf: asOf.read(), by: by.read() }), can: () => ctx.can("reports.read") });
      const cols: Column<AgeingRow>[] = [
        { key: "code", label: "Code", width: "100px", mono: true, text: (r) => r.code },
        { key: "name", label: party, width: "auto", text: (r) => r.name },
        { key: "cur", label: "Cur", width: "56px", mono: true, text: (r) => r.currency, tone: () => "muted" },
        num("current", "Current", (r) => r.current, "104px", true),
        num("d30", "1 to 30", (r) => r.days1to30, "104px", true),
        num("d60", "31 to 60", (r) => r.days31to60, "104px", true),
        num("d90", "61 to 90", (r) => r.days61to90, "104px", true),
        num("over", "Over 90", (r) => r.over90, "104px", true),
        num("un", "Unallocated", (r) => r.unallocated, "112px", true),
        num("total", "Total", (r) => r.total, "120px"),
      ];
      const table = mountTable<AgeingRow>(tableHost, { label: title, columns: cols, rowKey: (r) => r.id, empty: { title: "Nothing outstanding", line: "Open invoices past their due date are listed here by age." }, foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const a = await loadAgeing(ctx.api, side, asOf.read(), by.read());
          table.setRows(a.rows);
          const one = a.totals.length === 1 ? a.totals[0] : null;
          const cell = (n: number) => dash(n, one?.currency ?? "");
          table.setFoot(
            one
              ? { name: "Total", cur: one.currency, current: cell(one.current), d30: cell(one.days1to30), d60: cell(one.days31to60), d90: cell(one.days61to90), over: cell(one.over90), un: cell(one.unallocated), total: amount(one.total, one.currency) }
              : { name: a.totals.length ? "Several currencies, see the line above" : "Total" },
          );
          return a.totals.length > 1 ? a.totals.map((t) => `${t.currency} ${amount(t.total, t.currency)}`).join(" · ") : `${a.rows.length} ${party.toLowerCase()}s with a balance`;
        });
    },
    show() {
      reload();
    },
  };
}

function stockScreen(): ViewDef {
  let reload = () => {};
  return {
    id: "stock-balance",
    title: "Stock balance and valuation",
    group: "Stock",
    nav: true,
    mount(host, ctx, actions) {
      const asOf = date(today());
      mountExport(actions, { name: "stock-balance", params: () => ({ asOf: asOf.read() }), can: () => ctx.can("reports.read") });
      const { status, badge, tableHost } = shell(host, [{ label: "As of", control: asOf }], () => reload());
      const cols: Column<StockRow>[] = [
        { key: "code", label: "Item", width: "120px", mono: true, text: (r) => r.code },
        { key: "name", label: "Name", width: "auto", text: (r) => r.name },
        { key: "where", label: "Warehouses", width: "220px", text: (r) => r.where, tone: () => "muted" },
        { key: "qty", label: "Quantity", width: "110px", align: "end", text: (r) => qty(r.qtyMilli) },
        num("avg", "Average cost", (r) => r.averageCost, "130px"),
        num("value", "Value", (r) => r.value, "130px"),
      ];
      const table = mountTable<StockRow>(tableHost, { label: "Stock valuation", columns: cols, rowKey: (r) => r.itemId, empty: { title: "No stock movements yet", line: "Goods receipts and delivery notes add quantities here." }, foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const s = await loadStock(ctx.api, asOf.read());
          const mixed = s.totals.length > 1;
          const currency = s.totals[0]?.currency ?? "";
          table.setRows(mixed ? named(s.rows) : s.rows);
          table.setFoot(mixed ? { name: `Totals: ${perCurrency(s.totals)}` } : { name: "Total", value: amount(s.total ?? 0, currency) });
          mark(badge, s.matched ? "ok" : "bad", s.matched ? "Agrees with ledger" : s.difference === undefined ? "Differs from ledger" : `Differs by ${amount(Math.abs(s.difference), currency)}`);
          return `${s.rows.length} items`;
        });
    },
    show() {
      reload();
    },
  };
}

export const views: ViewDef[] = [
  trialScreen(),
  ledgerScreen(),
  ageingScreen("receivables-ageing", "Receivables aging", "Selling", "receivables", "Customer"),
  ageingScreen("payables-ageing", "Payables aging", "Buying", "payables", "Supplier"),
  stockScreen(),
];
