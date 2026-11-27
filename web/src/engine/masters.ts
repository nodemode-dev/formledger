import type { Api } from "./index";
import { money, parseMoney, percent } from "./format";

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
}

export interface Column {
  key: string;
  label: string;
  width: string;
  end?: boolean;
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

const CURRENCY: Field = { key: "currency", label: "Currency", kind: "text", createOnly: true, fallback: "USD" };
const ACTIVE: Field = { key: "active", label: "Active", kind: "bool" };

export const MASTERS: Master[] = [
  {
    id: "customers",
    title: "Customers",
    singular: "customer",
    path: "/api/customers",
    listKey: "customers",
    paged: true,
    columns: [
      { key: "code", label: "Code", width: "9ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "email", label: "Email", width: "22ch" },
      { key: "paymentTermsDays", label: "Terms", width: "8ch", end: true },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      { key: "email", label: "Email", kind: "text" },
      { key: "phone", label: "Phone", kind: "text" },
      { key: "address", label: "Address", kind: "text" },
      { key: "taxId", label: "Tax id", kind: "text" },
      CURRENCY,
      { key: "receivableAccount", label: "Receivable account code", kind: "text", createOnly: true },
      { key: "paymentTermsDays", label: "Payment terms (days)", kind: "int", fallback: "30" },
      ACTIVE,
    ],
  },
  {
    id: "suppliers",
    title: "Suppliers",
    singular: "supplier",
    path: "/api/suppliers",
    listKey: "suppliers",
    paged: true,
    columns: [
      { key: "code", label: "Code", width: "9ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "email", label: "Email", width: "22ch" },
      { key: "paymentTermsDays", label: "Terms", width: "8ch", end: true },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      { key: "email", label: "Email", kind: "text" },
      { key: "phone", label: "Phone", kind: "text" },
      { key: "address", label: "Address", kind: "text" },
      { key: "taxId", label: "Tax id", kind: "text" },
      CURRENCY,
      { key: "payableAccount", label: "Payable account code", kind: "text", createOnly: true },
      { key: "paymentTermsDays", label: "Payment terms (days)", kind: "int", fallback: "30" },
      ACTIVE,
    ],
  },
  {
    id: "items",
    title: "Items",
    singular: "item",
    path: "/api/items",
    listKey: "items",
    paged: true,
    columns: [
      { key: "code", label: "Code", width: "10ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "unit", label: "Unit", width: "8ch" },
      { key: "salePrice", label: "Price", width: "12ch", end: true },
      { key: "taxRate", label: "Tax", width: "8ch" },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      { key: "description", label: "Description", kind: "text" },
      { key: "unit", label: "Unit", kind: "text", fallback: "each" },
      { key: "salePrice", label: "Sale price", kind: "money" },
      CURRENCY,
      { key: "incomeAccount", label: "Income account code", kind: "text" },
      { key: "taxRate", label: "Tax rate code", kind: "text" },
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
      { key: "code", label: "Code", width: "10ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "rateBp", label: "Rate", width: "10ch", end: true },
      { key: "payableAccount", label: "Payable", width: "10ch" },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      { key: "rateBp", label: "Rate (basis points)", kind: "bp", required: true },
      { key: "payableAccount", label: "Payable account code", kind: "text", required: true, createOnly: true },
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
    columns: [
      { key: "code", label: "Code", width: "12ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      ACTIVE,
    ],
  },
  {
    id: "accounts",
    title: "Chart of accounts",
    singular: "account",
    path: "/api/accounts",
    listKey: "accounts",
    paged: false,
    columns: [
      { key: "code", label: "Code", width: "9ch" },
      { key: "name", label: "Name", width: "auto" },
      { key: "type", label: "Type", width: "11ch" },
      { key: "parentCode", label: "Parent", width: "9ch" },
      { key: "active", label: "Active", width: "8ch" },
    ],
    fields: [
      { key: "code", label: "Code", kind: "text", required: true, createOnly: true },
      { key: "name", label: "Name", kind: "text", required: true },
      { key: "type", label: "Type", kind: "select", options: ["asset", "liability", "equity", "income", "expense"], required: true, createOnly: true },
      { key: "parent", label: "Parent account code", kind: "text", from: "parentCode", createOnly: true },
      CURRENCY,
      { key: "isGroup", label: "Group account", kind: "bool", createOnly: true },
      ACTIVE,
    ],
  },
];

export function cell(row: Row, key: string): string {
  const v = row[key];
  if (key === "active") return v ? "yes" : "no";
  if (key === "salePrice" && typeof v === "number") return money(v);
  if (key === "rateBp" && typeof v === "number") return percent(v);
  return v === undefined || v === null ? "" : String(v);
}

export function fieldText(f: Field, row: Row | null): string {
  if (!row) return f.fallback ?? (f.kind === "money" ? "0.00" : "");
  const v = row[f.from ?? f.key];
  if (f.kind === "money") return typeof v === "number" ? money(v) : "0.00";
  if (v === undefined || v === null) return "";
  return String(v);
}

export function boolValue(f: Field, row: Row | null): boolean {
  if (!row) return f.key === "active";
  return Boolean(row[f.key]);
}

export type Raw = Record<string, string | boolean>;

function convert(f: Field, text: string): { ok: true; value: unknown } | { ok: false; error: string } {
  if (f.kind === "money") {
    const n = parseMoney(text);
    return n === null || n < 0 ? { ok: false, error: `${f.label} must be an amount such as 12.50.` } : { ok: true, value: n };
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
    const out = convert(f, text);
    if (!out.ok) return { error: out.error };
    if (current && fieldText(f, current) === text) continue;
    body[f.key] = out.value;
  }
  if (current && Object.keys(body).length === 0) return { error: "Nothing has changed." };
  return { body };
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

export function create(api: Api, m: Master, body: Row): Promise<Row> {
  return api.call<Row>("POST", m.path, body);
}

export function update(api: Api, m: Master, id: string, body: Row): Promise<Row> {
  return api.call<Row>("PATCH", `${m.path}/${id}`, body);
}
