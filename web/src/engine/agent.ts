import type { Commands, CommandParam } from "./commands";
import { loadCompany, saveCompany, type CompanySettings } from "./company";
import { periodRange, series, top, type Metric, type TopWhat } from "./dashboards";
import { amendDoc, cancelDoc, confirmDoc, loadDoc, makeNext, saveDraft, SPECS, type Draft, type Family } from "./docform";
import { addYear, listPeriods, listYears, setPeriodLock, setUpBooks } from "./fiscal";
import { today } from "./format";
import { loadAgeing, loadLedger, loadStock, loadTrial } from "./ledger-screens";
import { create, listAll, loadCashPreference, MASTERS, saveCashPreference, setItemStock, update, type CashPreference } from "./masters";
import { allocatePayment, cancelPayment, createPayment, FAMILIES, getPayment, getStockDoc, listPayments, openInvoices, postPayment, stockAction, updatePayment, type AllocationInput, type PayDir, type PaymentDraft, type StockKind } from "./payments";
import type { Api } from "./session";
import { balanceSheet, profitAndLoss } from "./statements";
import { createTemplate, deleteTemplate, duplicateOf, listTemplates, updateTemplate, useTemplate, type Template } from "./templates";

type P = Record<string, unknown> | undefined;

const LIMIT = 50;
const enc = encodeURIComponent;
const s = (p: P, k: string, d = ""): string => (typeof p?.[k] === "string" && (p[k] as string).trim() ? (p[k] as string).trim() : d);
const n = (p: P, k: string, d: number): number => (typeof p?.[k] === "number" ? (p[k] as number) : d);
const o = (p: P, k: string): Record<string, unknown> => (p?.[k] && typeof p[k] === "object" && !Array.isArray(p[k]) ? (p[k] as Record<string, unknown>) : {});

function cut<T>(rows: T[], limit: number): { rows: T[]; total: number; truncated?: true } {
  return rows.length > limit ? { rows: rows.slice(0, limit), total: rows.length, truncated: true } : { rows, total: rows.length };
}

const family: CommandParam = { type: "string", required: true, enum: ["sales", "purchase"], description: "sales (quotes, sales orders, sales invoices) or purchase (purchase orders, purchase invoices)" };
const id: CommandParam = { type: "string", required: true };
const dir: CommandParam = { type: "string", required: true, enum: ["in", "out"], description: "in: payments received from customers; out: payments made to suppliers" };
const limit: CommandParam = { type: "integer", min: 1, max: 500, description: `Rows to answer (default ${LIMIT}); the full count is reported.` };
const day: CommandParam = { type: "string", description: "YYYY-MM-DD" };

function draftOf(raw: Record<string, unknown>): Draft {
  const t = (k: string) => (typeof raw[k] === "string" ? (raw[k] as string) : "");
  const lines = Array.isArray(raw.lines) ? (raw.lines as Record<string, unknown>[]) : [];
  return {
    kind: t("kind"),
    date: t("date") || today(),
    dueDate: t("dueDate"),
    partyId: t("partyId"),
    warehouseId: raw.warehouseId as string | undefined,
    reference: t("reference"),
    memo: t("memo"),
    lines: lines.map((l) => ({
      itemId: typeof l.itemId === "string" ? l.itemId : "",
      description: typeof l.description === "string" ? l.description : "",
      qtyMilli: (l.qtyMilli ?? l.quantityMilli ?? 1000) as number,
      unitPrice: l.unitPrice as number | undefined,
      taxRateId: l.taxRateId as string | undefined,
      ...(typeof l.account === "string" ? { account: l.account } : {}),
    })),
  };
}

function allocations(p: P): AllocationInput[] {
  const raw = Array.isArray(p?.allocations) ? (p.allocations as Record<string, unknown>[]) : [];
  return raw.map((a) => ({ invoice: String(a.invoice ?? ""), amount: typeof a.amount === "number" ? a.amount : 0 }));
}

export function registerAgentCommands(commands: Commands, api: Api, inApp: () => boolean): void {
  const add = (c: Parameters<Commands["register"]>[0]) => commands.register({ enabled: inApp, ...c });
  const spec = (p: P) => SPECS[s(p, "family") as Family];
  const pay = (p: P) => FAMILIES[s(p, "dir") as PayDir];

  add({ id: "doc.list", label: () => "List sales or purchase documents", group: () => "Documents", mutates: false, params: { family, kind: { type: "string", description: "quote, order or invoice" }, status: { type: "string", enum: ["draft", "posted", "cancelled"] }, limit },
    run: async (p) => {
      const q = new URLSearchParams({ limit: String(n(p, "limit", LIMIT)) });
      if (s(p, "kind")) q.set("kind", s(p, "kind"));
      if (s(p, "status")) q.set("status", s(p, "status"));
      return api.call<unknown>("GET", `${spec(p).base}/docs?${q}`);
    } });
  add({ id: "doc.get", label: () => "Read a document", group: () => "Documents", mutates: false, params: { family, id }, run: (p) => loadDoc(api, spec(p), s(p, "id")) });
  add({ id: "doc.save", label: () => "Save a document draft", group: () => "Documents", description: "Create a draft (no id) or change one. draft: { kind, date, dueDate, partyId, warehouseId, reference, memo, lines: [{ itemId, description, qtyMilli, unitPrice, taxRateId, account }] }; money in minor units, quantity in thousandths. Without unitPrice, taxRateId or account an item line takes the item's own; unitPrice 0 is free and taxRateId \"\" is no tax. lines replaces all lines of the draft.",
    params: { family, id: { type: "string" }, draft: { type: "object", required: true } },
    run: (p) => saveDraft(api, spec(p), s(p, "id") || null, draftOf(o(p, "draft"))) });
  add({ id: "doc.confirm", label: () => "Confirm or post a document", group: () => "Documents", risky: true, description: "Confirms a quote or order; posts an invoice to the ledger.", params: { family, id },
    run: async (p) => confirmDoc(api, spec(p), await loadDoc(api, spec(p), s(p, "id"))) });
  add({ id: "doc.cancel", label: () => "Cancel a document", group: () => "Documents", risky: true, description: "A posted invoice is cancelled with a reversal.", params: { family, id },
    run: async (p) => cancelDoc(api, spec(p), await loadDoc(api, spec(p), s(p, "id"))) });
  add({ id: "doc.amend", label: () => "Amend a document", group: () => "Documents", risky: true, params: { family, id },
    run: async (p) => ({ id: await amendDoc(api, spec(p), await loadDoc(api, spec(p), s(p, "id"))) }) });
  add({ id: "doc.make", label: () => "Make the next document", group: () => "Documents", description: "make-order from a quote, make-invoice from an order, make-delivery (sales) or make-receipt (purchase) from an order, which need warehouseId.",
    params: { family, id, step: { type: "string", required: true, enum: ["make-order", "make-invoice", "make-delivery", "make-receipt"] }, warehouseId: { type: "string" } },
    run: async (p) => {
      const sp = spec(p);
      const step = sp.makes.find((m) => m.key === s(p, "step"));
      if (!step) throw new Error(`${s(p, "family")} documents have no step ${s(p, "step")}`);
      return { id: await makeNext(api, sp, await loadDoc(api, sp, s(p, "id")), step, s(p, "warehouseId")), target: step.target };
    } });
  add({ id: "doc.delete", label: () => "Delete a draft document", group: () => "Documents", risky: true, params: { family, id },
    run: (p) => api.call<unknown>("DELETE", `${spec(p).base}/docs/${enc(s(p, "id"))}`) });

  add({ id: "payment.list", label: () => "List payments", group: () => "Payments", mutates: false, params: { dir, status: { type: "string", enum: ["draft", "posted", "cancelled"] }, limit },
    run: async (p) => cut(await listPayments(api, pay(p), s(p, "status")), n(p, "limit", LIMIT)) });
  add({ id: "payment.get", label: () => "Read a payment", group: () => "Payments", mutates: false, params: { dir, id }, run: (p) => getPayment(api, pay(p), s(p, "id")) });
  add({ id: "payment.openInvoices", label: () => "Open invoices of a party", group: () => "Payments", mutates: false, params: { dir, partyId: { type: "string", required: true } }, run: (p) => openInvoices(api, pay(p), s(p, "partyId")) });
  add({ id: "payment.save", label: () => "Save a payment draft", group: () => "Payments", description: "draft: { party (code), date, amount (minor units), account (bank or cash account code), memo }. No id creates one.",
    params: { dir, id: { type: "string" }, draft: { type: "object", required: true } },
    run: (p) => {
      const d = o(p, "draft");
      const draft: PaymentDraft = { party: String(d.party ?? ""), date: String(d.date ?? today()), amount: typeof d.amount === "number" ? d.amount : 0, account: String(d.account ?? ""), memo: String(d.memo ?? "") };
      return s(p, "id") ? updatePayment(api, pay(p), s(p, "id"), draft) : createPayment(api, pay(p), draft);
    } });
  const allocs: CommandParam = { type: "array", description: "[{ invoice: invoice id, amount: minor units }]" };
  add({ id: "payment.post", label: () => "Post a payment", group: () => "Payments", risky: true, params: { dir, id, allocations: allocs },
    run: async (p) => { await postPayment(api, pay(p), s(p, "id"), allocations(p)); return getPayment(api, pay(p), s(p, "id")); } });
  add({ id: "payment.allocate", label: () => "Allocate a payment to invoices", group: () => "Payments", risky: true, params: { dir, id, allocations: { ...allocs, required: true } },
    run: async (p) => { await allocatePayment(api, pay(p), s(p, "id"), allocations(p)); return getPayment(api, pay(p), s(p, "id")); } });
  add({ id: "payment.cancel", label: () => "Cancel a payment", group: () => "Payments", risky: true, params: { dir, id },
    run: async (p) => { await cancelPayment(api, pay(p), s(p, "id")); return getPayment(api, pay(p), s(p, "id")); } });

  const kind: CommandParam = { type: "string", required: true, enum: ["receipt", "delivery"], description: "receipt: goods receipt; delivery: delivery note" };
  add({ id: "stockdoc.get", label: () => "Read a goods receipt or delivery note", group: () => "Stock", mutates: false, params: { kind, id }, run: (p) => getStockDoc(api, s(p, "kind") as StockKind, s(p, "id")) });
  for (const act of ["post", "cancel"] as const) {
    add({ id: `stockdoc.${act}`, label: () => (act === "post" ? "Post a goods receipt or delivery note" : "Cancel a goods receipt or delivery note"), group: () => "Stock", risky: true, params: { kind, id },
      run: async (p) => { await stockAction(api, s(p, "kind") as StockKind, s(p, "id"), act); return getStockDoc(api, s(p, "kind") as StockKind, s(p, "id")); } });
  }

  const master: CommandParam = { type: "string", required: true, enum: MASTERS.map((m) => m.id) };
  const masterOf = (p: P) => {
    const m = MASTERS.find((x) => x.id === s(p, "master"));
    if (!m) throw new Error(`no list named ${s(p, "master")}`);
    return m;
  };
  add({ id: "master.list", label: () => "List customers, suppliers, items, tax rates, warehouses or accounts", group: () => "Setup", mutates: false, params: { master, limit }, run: async (p) => cut(await listAll(api, masterOf(p)), n(p, "limit", LIMIT)) });
  add({ id: "master.save", label: () => "Add or change a customer, supplier, item, tax rate, warehouse or account", group: () => "Setup", description: "body is the record's JSON as the engine takes it (see docs/selling and docs/ledger); no id adds one.",
    params: { master, id: { type: "string" }, body: { type: "object", required: true } },
    run: (p) => (s(p, "id") ? update(api, masterOf(p), s(p, "id"), o(p, "body")) : create(api, masterOf(p), o(p, "body"))) });
  add({ id: "item.stock", label: () => "Set an item's stock settings", group: () => "Setup", description: "stocked: whether goods receipts and delivery notes count it; purchasePrice in minor units, kept as it is when left out.",
    params: { id, stocked: { type: "boolean", required: true }, purchasePrice: { type: "integer", min: 0 } },
    run: (p) => setItemStock(api, s(p, "id"), { stocked: p?.stocked === true, ...(typeof p?.purchasePrice === "number" ? { purchasePrice: p.purchasePrice } : {}) }) });
  add({ id: "cash.get", label: () => "How cash is counted", group: () => "Setup", mutates: false, run: async () => ({ preference: await loadCashPreference(api) }) });
  add({ id: "cash.set", label: () => "Set how cash is counted", group: () => "Setup", params: { preference: { type: "string", required: true, enum: ["auto", "flagged", "named"] } },
    run: async (p) => ({ preference: await saveCashPreference(api, s(p, "preference") as CashPreference) }) });
  add({ id: "books.setup", label: () => "Set up empty books", group: () => "Setup", description: "Adds the starter chart when there are no accounts and the first fiscal year when there is none; does nothing for what exists. currency is the ISO 4217 code of every account in the chart and cannot be changed later.",
    params: { startDate: { ...day, required: true }, endDate: { ...day, required: true }, currency: { type: "string", required: true } }, run: (p) => setUpBooks(api, s(p, "startDate"), s(p, "endDate"), s(p, "currency")) });
  add({ id: "fiscal.list", label: () => "List fiscal years and their periods", group: () => "Setup", mutates: false,
    run: async () => Promise.all((await listYears(api)).map(async (y) => ({ ...y, periods: await listPeriods(api, y.id) }))) });
  add({ id: "fiscal.add", label: () => "Add a fiscal year", group: () => "Setup", description: "Makes the year and one period for each month; at most 18 months, no overlap, dates fixed afterwards.",
    params: { name: { type: "string", required: true }, startDate: { ...day, required: true }, endDate: { ...day, required: true } }, run: (p) => addYear(api, s(p, "name"), s(p, "startDate"), s(p, "endDate")) });
  for (const act of ["lock", "unlock"] as const) {
    add({ id: `period.${act}`, label: () => (act === "lock" ? "Lock a period" : "Unlock a period"), group: () => "Setup", risky: true, description: act === "lock" ? "Every earlier period of the year must be locked already." : "Only the last locked period of a year can be unlocked.",
      params: { id }, run: (p) => setPeriodLock(api, s(p, "id"), act === "lock") });
  }
  add({ id: "company.get", label: () => "Company name and usual accounts", group: () => "Setup", mutates: false, run: () => loadCompany(api) });
  const account = (what: string): CommandParam => ({ type: "string", description: `Code of the account for ${what}; empty goes back to the usual one.` });
  add({ id: "company.set", label: () => "Set the company name and usual accounts", group: () => "Setup", params: { name: { type: "string", description: "The name printed on quotes, orders, invoices and statements." }, incomeAccount: account("sales lines without an item"), expenseAccount: account("purchase lines"), grniAccount: account("goods received and not invoiced yet") },
    run: (p) => saveCompany(api, Object.fromEntries(Object.entries(p ?? {}).filter(([, v]) => typeof v === "string")) as Partial<CompanySettings>) });

  add({ id: "report.trialBalance", label: () => "Trial balance", group: () => "Reports", mutates: false, params: { asOf: day, limit },
    run: async (p) => { const t = await loadTrial(api, s(p, "asOf", today())); return { ...t, ...cut(t.rows, n(p, "limit", LIMIT)) }; } });
  add({ id: "report.generalLedger", label: () => "General ledger of an account", group: () => "Reports", mutates: false, params: { account: { type: "string", required: true, description: "account code" }, from: day, to: day, limit },
    run: async (p) => { const l = await loadLedger(api, s(p, "account"), s(p, "from"), s(p, "to", today())); return { ...l, ...cut(l.lines, n(p, "limit", LIMIT)), lines: undefined }; } });
  add({ id: "report.ageing", label: () => "Receivables or payables ageing", group: () => "Reports", mutates: false, params: { side: { type: "string", required: true, enum: ["receivables", "payables"] }, asOf: day, by: { type: "string", enum: ["due", "date"] }, limit },
    run: async (p) => { const a = await loadAgeing(api, s(p, "side") as "receivables" | "payables", s(p, "asOf", today()), s(p, "by", "due")); return { totals: a.totals, ...cut(a.rows, n(p, "limit", LIMIT)) }; } });
  add({ id: "report.stock", label: () => "Stock balance and valuation", group: () => "Reports", mutates: false, params: { asOf: day, limit },
    run: async (p) => { const st = await loadStock(api, s(p, "asOf", today())); return { ...st, ...cut(st.rows, n(p, "limit", LIMIT)) }; } });
  add({ id: "report.profitAndLoss", label: () => "Profit and loss", group: () => "Reports", mutates: false, params: { from: { ...day, required: true }, to: day }, run: (p) => profitAndLoss(api, s(p, "from"), s(p, "to", today())) });
  add({ id: "report.balanceSheet", label: () => "Balance sheet", group: () => "Reports", mutates: false, params: { asOf: day }, run: (p) => balanceSheet(api, s(p, "asOf", today())) });
  const period: CommandParam = { type: "string", enum: ["month", "quarter", "year", "last12"], description: "A dashboard period, used when from and to are not given." };
  const range = (p: P) => (s(p, "from") ? { from: s(p, "from"), to: s(p, "to", today()) } : periodRange((s(p, "period", "year")) as "year", today()));
  add({ id: "dashboard.series", label: () => "Dashboard series", group: () => "Reports", mutates: false, params: { metric: { type: "string", required: true, enum: ["revenue", "expenses", "profit", "cash", "receivables", "payables"] }, period, from: day, to: day },
    run: (p) => { const r = range(p); return series(api, s(p, "metric") as Metric, r.from, r.to); } });
  add({ id: "dashboard.top", label: () => "Dashboard top customers, items or suppliers", group: () => "Reports", mutates: false, params: { what: { type: "string", required: true, enum: ["customers", "items", "suppliers"] }, period, from: day, to: day, limit: { type: "integer", min: 1, max: 50 } },
    run: (p) => { const r = range(p); return top(api, s(p, "what") as TopWhat, r.from, r.to, n(p, "limit", 5)); } });

  const find = async (tid: string): Promise<Template> => {
    const t = (await listTemplates(api)).find((x) => x.id === tid);
    if (!t) throw new Error(`no template has the id ${tid}`);
    return t;
  };
  add({ id: "template.list", label: () => "List templates", group: () => "Templates", mutates: false, params: { limit }, run: async (p) => cut(await listTemplates(api), n(p, "limit", LIMIT)) });
  add({ id: "template.use", label: () => "Read a template as a draft", group: () => "Templates", mutates: false, description: "Answers the draft a template fills in; open it in the window with view.open { view: sales-doc or purchase-doc, template: id }.", params: { id }, run: (p) => useTemplate(api, s(p, "id")) });
  add({ id: "template.save", label: () => "Add or change a template", group: () => "Templates", description: "template: { name, kind (quote, sales-order, sales-invoice, purchase-order, purchase-invoice), category, customer or supplier, memo, terms, lines }; no id adds one.",
    params: { id: { type: "string" }, template: { type: "object", required: true } },
    run: async (p) => {
      const t = o(p, "template") as unknown as Omit<Template, "id" | "builtIn">;
      return s(p, "id") ? updateTemplate(api, { ...(await find(s(p, "id"))), ...t, id: s(p, "id") }) : createTemplate(api, t);
    } });
  add({ id: "template.duplicate", label: () => "Duplicate a template", group: () => "Templates", params: { id }, run: async (p) => createTemplate(api, duplicateOf(await find(s(p, "id")))) });
  add({ id: "template.delete", label: () => "Delete a template", group: () => "Templates", risky: true, params: { id }, run: async (p) => { await deleteTemplate(api, s(p, "id")); } });
}
