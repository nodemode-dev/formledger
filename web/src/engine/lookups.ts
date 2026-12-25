import type { Api } from "./session";

export type LookupKind = "customer" | "supplier" | "item" | "tax-rate" | "account" | "warehouse";

export interface LookupEntry {
  id: string;
  code: string;
  name: string;
  active: boolean;
  record: Record<string, unknown>;
}

interface Source {
  path: string;
  key: string;
  paged: boolean;
}

const SOURCES: Record<LookupKind, Source> = {
  customer: { path: "/api/customers", key: "customers", paged: true },
  supplier: { path: "/api/suppliers", key: "suppliers", paged: true },
  item: { path: "/api/items", key: "items", paged: true },
  "tax-rate": { path: "/api/tax-rates", key: "taxRates", paged: false },
  account: { path: "/api/accounts", key: "accounts", paged: false },
  warehouse: { path: "/api/warehouses", key: "warehouses", paged: false },
};

const MAX_PAGES = 50;

const cache = new Map<LookupKind, Promise<LookupEntry[]>>();

function toEntry(r: Record<string, unknown>): LookupEntry {
  return {
    id: String(r.id ?? ""),
    code: String(r.code ?? ""),
    name: String(r.name ?? ""),
    active: r.active === undefined ? true : Boolean(r.active),
    record: r,
  };
}

async function fetchAll(api: Api, kind: LookupKind): Promise<LookupEntry[]> {
  const src = SOURCES[kind];
  const out: LookupEntry[] = [];
  let cursor = "";
  for (let page = 0; page < MAX_PAGES; page++) {
    const query = src.paged ? `?limit=200${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}` : "";
    const body = await api.call<Record<string, unknown>>("GET", `${src.path}${query}`);
    const rows = body[src.key];
    if (Array.isArray(rows)) for (const r of rows) out.push(toEntry(r as Record<string, unknown>));
    const next = body.nextCursor ?? body.next ?? "";
    if (!src.paged || typeof next !== "string" || !next) break;
    cursor = next;
  }
  return out;
}

export function lookup(api: Api, kind: LookupKind): Promise<LookupEntry[]> {
  let hit = cache.get(kind);
  if (!hit) {
    hit = fetchAll(api, kind);
    cache.set(kind, hit);
    hit.catch(() => {
      if (cache.get(kind) === hit) cache.delete(kind);
    });
  }
  return hit;
}

export function forget(kind?: LookupKind): void {
  if (kind) cache.delete(kind);
  else cache.clear();
}

export async function findById(api: Api, kind: LookupKind, id: string): Promise<LookupEntry | null> {
  const held = lookup(api, kind);
  const hit = (await held).find((e) => e.id === id);
  if (hit) return hit;
  if (cache.get(kind) === held) cache.delete(kind);
  return (await lookup(api, kind)).find((e) => e.id === id) ?? null;
}

export function filterEntries(list: LookupEntry[], text: string, limit: number): LookupEntry[] {
  const q = text.trim().toLowerCase();
  const out: LookupEntry[] = [];
  if (!q) {
    for (const e of list) {
      if (!e.active) continue;
      out.push(e);
      if (out.length >= limit) break;
    }
    return out;
  }
  const starts: LookupEntry[] = [];
  const contains: LookupEntry[] = [];
  for (const e of list) {
    if (!e.active) continue;
    const code = e.code.toLowerCase();
    const name = e.name.toLowerCase();
    if (code.startsWith(q) || name.startsWith(q)) starts.push(e);
    else if (code.includes(q) || name.includes(q)) contains.push(e);
    if (starts.length >= limit) break;
  }
  for (const e of starts) if (out.length < limit) out.push(e);
  for (const e of contains) if (out.length < limit) out.push(e);
  return out;
}

export function label(e: { code: string; name: string }): string {
  return e.code ? `${e.code} · ${e.name}` : e.name;
}
