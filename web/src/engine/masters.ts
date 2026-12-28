import type { Api } from "./index";
import { forget, lookup, type LookupKind } from "./lookups";
import { minorUnits, money, moneySample, parseMoney, percent } from "./format";

export type Row = Record<string, unknown>;
export type Kind = "text" | "money" | "int" | "bp" | "select" | "bool";

export interface Field {
  key: string;
  label: string;
  kind: Kind;
  from?: string;
  required?: boolean;
  createOnly?: boolean;
  options?: string[];
  fallback?: string;
  late?: boolean;
  span?: 1 | 2 | 3 | 4;
}

export interface Column {
  key: string;
  label: string;
  width: string;
  end?: boolean;
  mono?: boolean;
  badge?: boolean;
}

export interface Master {
  id: string;
  title: string;
  singular: string;
  path: string;
  listKey: string;
  paged: boolean;
  columns: Column[];
  fields: Field[];
}

const CURRENCY: Field = { key: "currency", label: "Currency", kind: "text", createOnly: true, fallback: "USD", span: 1 };
const ACTIVE: Field = { key: "active", label: "Active", kind: "bool", span: 4 };
const CODE: Field = { key: "code", label: "Code", kind: "text", required: true, createOnly: true, span: 1 };
const NAME: Field = { key: "name", label: "Name", kind: "text", required: true, span: 3 };
const CODE_COL: Column = { key: "code", label: "Code", width: "10ch", mono: true };
const ACTIVE_COL: Column = { key: "active", label: "Status", width: "11ch", badge: true };

function party(receivable: boolean): Field[] {
  return [
    CODE,
    NAME,
    { key: "email", label: "Email", kind: "text", span: 2 },
    { key: "phone", label: "Phone", kind: "text", span: 2 },
    { key: "address", label: "Address", kind: "text", span: 4 },
    { key: "taxId", label: "Tax id", kind: "text", span: 2 },
    CURRENCY,
    { key: "paymentTermsDays", label: "Terms (days)", kind: "int", fallback: "30", span: 1 },
    receivable
      ? { key: "receivableAccount", label: "Receivable account", kind: "text", createOnly: true, span: 2 }
      : { key: "payableAccount", label: "Payable account", kind: "text", createOnly: true, span: 2 },
    ACTIVE,
  ];
}

const PARTY_COLS: Column[] = [
  CODE_COL,
  { key: "name", label: "Name", width: "auto" },
  { key: "email", label: "Email", width: "24ch" },
  { key: "paymentTermsDays", label: "Terms", width: "8ch", end: true },
  ACTIVE_COL,
];

export const MASTERS: Master[] = [
  {
    id: "customers",
    title: "Customers",
    singular: "customer",
    path: "/api/customers",
    listKey: "customers",
    paged: true,
    columns: PARTY_COLS,
    fields: party(true),
  },
  {
    id: "suppliers",
    title: "Suppliers",
    singular: "supplier",
    path: "/api/suppliers",
    listKey: "suppliers",
    paged: true,
    columns: PARTY_COLS,
    fields: party(false),
  },
  {
    id: "items",
    title: "Items",
    singular: "item",
    path: "/api/items",
    listKey: "items",
    paged: true,
    columns: [
      CODE_COL,
      { key: "name", label: "Name", width: "auto" },
      { key: "unit", label: "Unit", width: "8ch" },
      { key: "salePrice", label: "Price", width: "12ch", end: true },
      { key: "taxRate", label: "Tax", width: "8ch", mono: true },
      ACTIVE_COL,
    ],
    fields: [
      CODE,
      NAME,
      { key: "description", label: "Description", kind: "text", span: 4 },
      { key: "unit", label: "Unit", kind: "text", fallback: "each", span: 1 },
      { key: "salePrice", label: "Sale price", kind: "money", span: 2 },
      CURRENCY,
      { key: "incomeAccount", label: "Income account", kind: "text", span: 2 },
      { key: "taxRate", label: "Tax rate", kind: "text", span: 2 },
      { key: "purchasePrice", label: "Purchase price", kind: "money", late: true, span: 2 },
      { key: "stocked", label: "Stocked: receipts and deliveries count it", kind: "bool", late: true, span: 4 },
      ACTIVE,
    ],
  },
  {
    id: "tax-rates",
    title: "Tax rates",
    singular: "tax rate",
    path: "/api/tax-rates",
    listKey: "taxRates",
    paged: false,
    columns: [
      CODE_COL,
      { key: "name", label: "Name", width: "auto" },
      { key: "rateBp", label: "Rate", width: "10ch", end: true },
      { key: "payableAccount", label: "Payable", width: "10ch", mono: true },
      ACTIVE_COL,
    ],
    fields: [
      CODE,
      NAME,
      { key: "rateBp", label: "Rate (basis points)", kind: "bp", required: true, span: 2 },
      { key: "payableAccount", label: "Payable account", kind: "text", required: true, createOnly: true, span: 2 },
      ACTIVE,
    ],
  },
  {
    id: "warehouses",
    title: "Warehouses",
    singular: "warehouse",
    path: "/api/warehouses",
    listKey: "warehouses",
    paged: false,
    columns: [CODE_COL, { key: "name", label: "Name", width: "auto" }, ACTIVE_COL],
    fields: [CODE, NAME, ACTIVE],
  },
  {
    id: "accounts",
    title: "Chart of accounts",
    singular: "account",
    path: "/api/accounts",
    listKey: "accounts",
    paged: false,
    columns: [
      CODE_COL,
      { key: "name", label: "Name", width: "auto" },
      { key: "type", label: "Type", width: "12ch", badge: true },
      { key: "parentCode", label: "Parent", width: "9ch", mono: true },
      { key: "isCash", label: "Cash", width: "10ch", badge: true },
      ACTIVE_COL,
    ],
    fields: [
      CODE,
      NAME,
      { key: "type", label: "Type", kind: "select", options: ["asset", "liability", "equity", "income", "expense"], required: true, createOnly: true, fallback: "asset", span: 2 },
      { key: "parent", label: "Parent", kind: "text", from: "parentCode", createOnly: true, span: 1 },
      CURRENCY,
      { key: "isGroup", label: "Group account", kind: "bool", createOnly: true, span: 4 },
      { key: "isCash", label: "Cash or bank account", kind: "bool", span: 4 },
      ACTIVE,
    ],
  },
];

function placesOf(row: Row): number {
  return minorUnits(String(row.currency ?? "").trim());
}

export function cell(row: Row, key: string): string {
  const v = row[key];
  if (key === "active") return v ? "Active" : "Inactive";
  if (key === "isCash") return v === true ? "Cash" : "";
  if (key === "salePrice" && typeof v === "number") return money(v, placesOf(row));
  if (key === "rateBp" && typeof v === "number") return percent(v);
  return v === undefined || v === null ? "" : String(v);
}

export function depthOf(rows: Row[]): Map<string, number> {
  const parent = new Map<string, string>();
  for (const r of rows) parent.set(String(r.code ?? ""), String(r.parentCode ?? ""));
  const out = new Map<string, number>();
  for (const code of parent.keys()) {
    let d = 0;
    let at = parent.get(code) ?? "";
    while (at && parent.has(at) && d < 6) {
      d++;
      at = parent.get(at) ?? "";
    }
    out.set(code, d);
  }
  return out;
}

export function title(m: Master, row: Row | null): string {
  if (!row) return `New ${m.singular}`;
  const code = String(row.code ?? "");
  const name = String(row.name ?? "");
  return `Edit ${code}${code && name ? " · " : ""}${name}`;
}

export function fieldText(f: Field, row: Row | null): string {
  if (!row) return f.fallback ?? (f.kind === "money" ? "0.00" : "");
  const v = row[f.from ?? f.key];
  if (f.kind === "money") return money(typeof v === "number" ? v : 0, placesOf(row));
  if (v === undefined || v === null) return "";
  return String(v);
}

export function boolValue(f: Field, row: Row | null): boolean {
  if (!row) return f.key === "active";
  return Boolean(row[f.key]);
}

export type Raw = Record<string, string | boolean>;

export function cashAllowed(type: string, isGroup: boolean): boolean {
  return type === "asset" && !isGroup;
}

function convert(f: Field, text: string, places: number): { ok: true; value: unknown } | { ok: false; error: string } {
  if (f.kind === "money") {
    const n = parseMoney(text, places);
    return n === null || n < 0 ? { ok: false, error: `${f.label} must be an amount such as ${moneySample(places)}.` } : { ok: true, value: n };
  }
  if (f.kind === "int" || f.kind === "bp") {
    if (!/^\d+$/.test(text)) return { ok: false, error: `${f.label} must be a whole number.` };
    return { ok: true, value: Number(text) };
  }
  return { ok: true, value: text };
}

export function buildBody(m: Master, raw: Raw, current: Row | null): { body: Row } | { error: string } {
  const body: Row = {};
  for (const f of m.fields) {
    if (current && f.createOnly) continue;
    if (f.key === "active" && !current) continue;
    if (f.key === "isCash") {
      const next = cashAllowed(String(raw.type ?? ""), Boolean(raw.isGroup)) && Boolean(raw.isCash);
      if (next !== (current?.isCash === true)) body.isCash = next;
      continue;
    }
    if (f.kind === "bool") {
      const next = Boolean(raw[f.key]);
      if (!current || next !== Boolean(current[f.key])) body[f.key] = next;
      continue;
    }
    const text = String(raw[f.key] ?? "").trim();
    if (!text) {
      if (f.required) return { error: `${f.label} is required.` };
      if (current && fieldText(f, current) !== "") body[f.key] = "";
      continue;
    }
    if (!current && f.kind === "money" && text === fieldText(f, null)) continue;
    const out = convert(f, text, placesOf(current ?? raw));
    if (!out.ok) return { error: out.error };
    if (current && fieldText(f, current) === text) continue;
    body[f.key] = out.value;
  }
  if (current && Object.keys(body).length === 0) return { error: "Nothing has changed." };
  return { body };
}

const stockOf = (r: Row | null): Row => ({ stocked: r?.stocked === true, purchasePrice: r?.purchasePrice ?? 0 });

export async function itemStock(api: Api, id: string): Promise<Row> {
  return stockOf(await api.call<Row>("GET", `/api/items/${encodeURIComponent(id)}/stock`));
}

export async function setItemStock(api: Api, id: string, body: Row): Promise<Row> {
  return stockOf(await api.call<Row>("PUT", `/api/items/${encodeURIComponent(id)}/stock`, body));
}

export async function saveRow(api: Api, m: Master, current: Row | null, body: Row, raw: Raw): Promise<{ row: Row; error: string }> {
  const { stocked, purchasePrice, ...own } = body;
  const row = !current ? await create(api, m, own) : Object.keys(own).length ? await update(api, m, String(current.id), own) : current;
  if (m.id !== "items") return { row, error: "" };
  const held = { ...row, ...stockOf(current) };
  if (purchasePrice === undefined && (stocked === undefined || (!current && !stocked))) return { row: held, error: "" };
  try {
    const next = await setItemStock(api, String(row.id), { stocked: raw.stocked === true, ...(purchasePrice === undefined ? {} : { purchasePrice }) });
    return { row: { ...row, ...next }, error: "" };
  } catch (e) {
    return { row: held, error: `The item is saved, its stock settings are not: ${e instanceof Error ? e.message : String(e)}` };
  }
}

export async function listAll(api: Api, m: Master): Promise<Row[]> {
  const out: Row[] = [];
  let cursor = "";
  for (let page = 0; page < 50; page++) {
    const query = m.paged ? `?limit=200${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}` : "";
    const res = await api.call<Row>("GET", `${m.path}${query}`);
    out.push(...((res[m.listKey] as Row[] | undefined) ?? []));
    cursor = String(res.next ?? res.nextCursor ?? "");
    if (!m.paged || !cursor) break;
  }
  return out;
}

export type CashPreference = "auto" | "flagged" | "named";

export const CASH_CHOICES: { value: CashPreference; label: string }[] = [
  { value: "auto", label: "Automatic" },
  { value: "flagged", label: "Accounts marked cash or bank" },
  { value: "named", label: "Accounts named cash or bank" },
];

export async function loadCashPreference(api: Api): Promise<CashPreference> {
  const res = await api.call<{ preference: CashPreference }>("GET", "/api/reports/cash-rule");
  return res.preference;
}

export async function saveCashPreference(api: Api, preference: CashPreference): Promise<CashPreference> {
  const res = await api.call<{ preference: CashPreference }>("PUT", "/api/reports/cash-rule", { preference });
  return res.preference;
}

export async function cashSummary(api: Api): Promise<string> {
  const res = await api.call<{ cash?: { accounts?: { code: string }[] } }>("GET", "/api/reports/balances");
  const list = res.cash?.accounts ?? [];
  if (!list.length) return "No accounts count as cash right now.";
  return `${list.length} ${list.length === 1 ? "account" : "accounts"}: ${list.map((a) => a.code).join(", ")}`;
}

export async function baseCurrency(api: Api): Promise<string> {
  const counts = new Map<string, number>();
  for (const { record: r } of await lookup(api, "account")) if (!r.isGroup) counts.set(String(r.currency), (counts.get(String(r.currency)) ?? 0) + 1);
  return [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))[0]?.[0] ?? String(CURRENCY.fallback);
}

const LOOKUP: Record<string, LookupKind> = { customers: "customer", suppliers: "supplier", items: "item", "tax-rates": "tax-rate", warehouses: "warehouse", accounts: "account" };

export async function create(api: Api, m: Master, body: Row): Promise<Row> {
  const row = await api.call<Row>("POST", m.path, body);
  forget(LOOKUP[m.id]);
  return row;
}

export async function update(api: Api, m: Master, id: string, body: Row): Promise<Row> {
  const row = await api.call<Row>("PATCH", `${m.path}/${id}`, body);
  forget(LOOKUP[m.id]);
  return row;
}
