import { money } from "../../engine/format";
import {
  FAMILIES,
  listPayments,
  type PayDir,
  type PayFamily,
  type Payment,
} from "../../engine/payments";
import { h } from "../dom";
import { mountTable } from "../parts/table";
import type { ViewContext, ViewDef } from "../views";

const STATUSES = ["", "draft", "posted", "cancelled"];

function mountList(dir: PayDir, host: HTMLElement, ctx: ViewContext): (params: URLSearchParams) => void {
  const f: PayFamily = FAMILIES[dir];
  const root = h("div", { class: "pay pay--list" });
  const status = h("select", { class: "input pay__status", attrs: { "aria-label": "Status" } });
  for (const v of STATUSES) status.append(h("option", { attrs: { value: v }, text: v ? v.charAt(0).toUpperCase() + v.slice(1) : "All" }));
  const add = h("button", { class: "btn btn--primary", attrs: { type: "button" }, text: "New payment" });
  if (!ctx.can(f.draftPerm)) add.hidden = true;
  const bar = h("div", { class: "pay__bar" }, status, add);
  const tableHost = h("div", { class: "pay__table" });
  root.append(bar, tableHost);
  host.append(root);
  const form = dir === "in" ? "payment-in" : "payment-out";
  const table = mountTable<Payment>(tableHost, {
    label: dir === "in" ? "Payments received" : "Payments made",
    columns: [
      { key: "number", label: "Number", width: "var(--pay-col-number)", text: (p) => p.number ?? "Draft" },
      { key: "date", label: "Date", width: "var(--pay-col-date)", text: (p) => p.date },
      { key: "party", label: dir === "in" ? "Customer" : "Supplier", width: "auto", text: (p) => p.party },
      { key: "status", label: "Status", width: "var(--pay-col-status)", text: (p) => p.status, tone: (p) => p.status },
      { key: "unallocated", label: "Unallocated", width: "var(--pay-col-money)", align: "end", text: (p) => money(p.unallocated) },
      { key: "amount", label: "Amount", width: "var(--pay-col-money)", align: "end", text: (p) => money(p.amount) },
    ],
    rowKey: (p) => p.id,
    empty: "No payments yet.",
    foot: true,
    onOpen: (p) => ctx.go(form, { id: p.id }),
  });
  let seq = 0;
  const load = async () => {
    const mine = ++seq;
    table.setBusy(true);
    try {
      const rows = await listPayments(ctx.api, f, status.value);
      if (mine !== seq) return;
      table.setRows(rows);
      table.setError("");
      const total = rows.filter((p) => p.status !== "cancelled").reduce((a, p) => a + p.amount, 0);
      table.setFoot({ number: `${rows.length} shown`, amount: money(total) });
    } catch (e) {
      if (mine === seq) table.setError(e instanceof Error ? e.message : String(e));
    } finally {
      if (mine === seq) table.setBusy(false);
    }
  };
  status.addEventListener("change", () => {
    ctx.go(dir === "in" ? "payments-in" : "payments-out", status.value ? { status: status.value } : {});
  });
  add.addEventListener("click", () => ctx.go(form, { new: "1" }));
  return (params) => {
    const want = params.get("status") ?? "";
    if (status.value !== want) status.value = STATUSES.includes(want) ? want : "";
    void load();
  };
}

function listView(dir: PayDir): ViewDef {
  let show: ((p: URLSearchParams) => void) | null = null;
  return {
    id: dir === "in" ? "payments-in" : "payments-out",
    title: dir === "in" ? "Payments received" : "Payments made",
    group: dir === "in" ? "Selling" : "Buying",
    nav: true,
    mount(host, ctx) {
      show = mountList(dir, host, ctx);
    },
    show(params) {
      show?.(params);
    },
  };
}

export const views: ViewDef[] = [listView("in"), listView("out")];
