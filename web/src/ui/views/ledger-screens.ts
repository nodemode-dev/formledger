import { ApiError } from "../../engine/session";
import { amount, balanceLine, loadAccounts, loadAgeing, loadLedger, loadStock, loadTrial, tieLine, type AgeingRow, type LedgerLine, type StockRow, type TrialRow } from "../../engine/ledger-screens";
import { qty, today } from "../../engine/format";
import { h, setText } from "../dom";
import type { ViewContext, ViewDef, ViewGroup } from "../views";
import { mountTable, type Column, type TableHandle } from "../parts/table";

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
  const el = h("input", { class: "input ls__input", attrs: { type: "date", value } });
  return { el, read: () => el.value };
};

const choose = (options: [string, string][]): Control => {
  const el = h("select", { class: "input ls__input" });
  for (const [value, label] of options) el.append(h("option", { text: label, attrs: { value } }));
  return { el, read: () => el.value };
};

const dash = (n: number) => (n ? amount(n) : "");

function shell(host: HTMLElement, controls: { label: string; control: Control }[], onChange: () => void) {
  const bar = h("div", { class: "ls__bar" });
  for (const { label, control } of controls) {
    const field = h("label", { class: "ls__field" }, h("span", { class: "ls__label", text: label }), control.el);
    control.el.addEventListener("change", onChange);
    bar.append(field);
  }
  const status = h("p", { class: "ls__status", attrs: { role: "status" } });
  const tableHost = h("div", { class: "ls__table" });
  host.classList.add("ls");
  host.append(bar, status, tableHost);
  return { status, tableHost };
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

const num = <T>(key: string, label: string, pick: (r: T) => number, width = "110px", blank = false): Column<T> => ({
  key,
  label,
  width,
  align: "end",
  text: (r) => (blank ? dash(pick(r)) : amount(pick(r))),
});

function trialScreen(): ViewDef {
  let reload = () => {};
  return {
    id: "trial-balance",
    title: "Trial balance",
    group: "Ledger",
    nav: true,
    mount(host, ctx) {
      const asOf = date(today());
      const { status, tableHost } = shell(host, [{ label: "As of", control: asOf }], () => reload());
      const cols: Column<TrialRow>[] = [
        { key: "code", label: "Code", width: "110px", text: (r) => r.code },
        { key: "name", label: "Account", width: "auto", text: (r) => r.name },
        { key: "type", label: "Type", width: "110px", text: (r) => r.type, tone: () => "muted" },
        num("debit", "Debit", (r) => r.debit, "130px", true),
        num("credit", "Credit", (r) => r.credit, "130px", true),
      ];
      const table = mountTable<TrialRow>(tableHost, { label: "Trial balance", columns: cols, rowKey: (r) => r.accountId, empty: "No ledger lines yet.", foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const t = await loadTrial(ctx.api, asOf.read());
          table.setRows(t.rows);
          table.setFoot({ name: "Total", debit: amount(t.totalDebit), credit: amount(t.totalCredit) });
          return balanceLine(t);
        });
    },
    show() {
      reload();
    },
  };
}

function ledgerScreen(): ViewDef {
  let reload = () => {};
  return {
    id: "general-ledger",
    title: "General ledger",
    group: "Ledger",
    nav: true,
    mount(host, ctx) {
      const account = choose([["", "Choose an account"]]);
      const from = date("");
      const to = date(today());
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
        { key: "date", label: "Date", width: "110px", text: (r) => r.date },
        { key: "number", label: "Entry", width: "150px", text: (r) => r.number },
        { key: "memo", label: "Memo", width: "auto", text: (r) => r.memo },
        num("debit", "Debit", (r) => r.debit, "120px", true),
        num("credit", "Credit", (r) => r.credit, "120px", true),
        num("balance", "Balance", (r) => r.balance, "130px"),
      ];
      const table = mountTable<LedgerLine>(tableHost, { label: "General ledger", columns: cols, rowKey: (r) => `${r.entryId}:${r.lineNo}`, empty: "No lines in this range.", foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () => {
        if (!account.read()) return;
        void run(async () => {
          const l = await loadLedger(ctx.api, account.read(), from.read(), to.read());
          table.setRows(l.lines);
          table.setFoot({ memo: "Opening", balance: amount(l.opening) });
          return `Opening ${amount(l.opening)}, closing ${amount(l.closing)}, ${l.totalLines} lines${l.totalLines > l.lines.length ? ` (first ${l.lines.length} shown)` : ""}.`;
        });
      };
      void loadAccounts(ctx.api)
        .then((list) => {
          for (const a of list) account.el.append(h("option", { text: `${a.code}  ${a.name}`, attrs: { value: a.code } }));
        })
        .catch((e) => table.setError(e instanceof ApiError ? e.message : "The accounts could not be read."));
    },
    show() {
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
    mount(host, ctx) {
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
      const cols: Column<AgeingRow>[] = [
        { key: "name", label: party, width: "auto", text: (r) => `${r.code}  ${r.name}` },
        { key: "cur", label: "Cur", width: "56px", text: (r) => r.currency, tone: () => "muted" },
        num("current", "Current", (r) => r.current, "104px", true),
        num("d30", "1 to 30", (r) => r.days1to30, "104px", true),
        num("d60", "31 to 60", (r) => r.days31to60, "104px", true),
        num("d90", "61 to 90", (r) => r.days61to90, "104px", true),
        num("over", "Over 90", (r) => r.over90, "104px", true),
        num("un", "Unallocated", (r) => r.unallocated, "112px", true),
        num("total", "Total", (r) => r.total, "120px"),
      ];
      const table = mountTable<AgeingRow>(tableHost, { label: title, columns: cols, rowKey: (r) => r.id, empty: "Nothing outstanding.", foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const a = await loadAgeing(ctx.api, side, asOf.read(), by.read());
          table.setRows(a.rows);
          const one = a.totals.length === 1 ? a.totals[0] : null;
          table.setFoot(
            one
              ? { name: "Total", cur: one.currency, current: dash(one.current), d30: dash(one.days1to30), d60: dash(one.days31to60), d90: dash(one.days61to90), over: dash(one.over90), un: dash(one.unallocated), total: amount(one.total) }
              : { name: a.totals.length ? "Several currencies, see the line above" : "Total" },
          );
          return a.totals.length > 1 ? a.totals.map((t) => `${t.currency} ${amount(t.total)}`).join(" · ") : `${a.rows.length} ${party.toLowerCase()}s with a balance.`;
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
    mount(host, ctx) {
      const asOf = date(today());
      const { status, tableHost } = shell(host, [{ label: "As of", control: asOf }], () => reload());
      const cols: Column<StockRow>[] = [
        { key: "code", label: "Item", width: "120px", text: (r) => r.code },
        { key: "name", label: "Name", width: "auto", text: (r) => r.name },
        { key: "where", label: "Warehouses", width: "220px", text: (r) => r.where, tone: () => "muted" },
        { key: "qty", label: "Quantity", width: "110px", align: "end", text: (r) => qty(r.qtyMilli) },
        num("avg", "Average cost", (r) => r.averageCost, "130px"),
        num("value", "Value", (r) => r.value, "130px"),
      ];
      const table = mountTable<StockRow>(tableHost, { label: "Stock valuation", columns: cols, rowKey: (r) => r.itemId, empty: "No stock movements yet.", foot: true });
      const run = guard(table as TableHandle<never>, status);
      reload = () =>
        void run(async () => {
          const s = await loadStock(ctx.api, asOf.read());
          table.setRows(s.rows);
          table.setFoot({ name: "Total", value: amount(s.total) });
          return tieLine(s);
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
  ageingScreen("receivables-ageing", "Receivables ageing", "Selling", "receivables", "Customer"),
  ageingScreen("payables-ageing", "Payables ageing", "Buying", "payables", "Supplier"),
  stockScreen(),
];
