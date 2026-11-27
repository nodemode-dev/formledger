import type { Api } from "./session";
import { money, qty } from "./format";

export interface TrialRow {
  accountId: string;
  code: string;
  name: string;
  type: string;
  isGroup: boolean;
  debit: number;
  credit: number;
}
export interface Trial {
  asOf: string;
  rows: TrialRow[];
  totalDebit: number;
  totalCredit: number;
  balanced: boolean;
}
export interface LedgerLine {
  date: string;
  number: string;
  entryId: string;
  lineNo: number;
  memo: string;
  debit: number;
  credit: number;
  balance: number;
}
export interface Ledger {
  opening: number;
  lines: LedgerLine[];
  closing: number;
  totalLines: number;
}
export interface AccountOption {
  code: string;
  name: string;
  isGroup: boolean;
}
export interface AgeingRow {
  id: string;
  code: string;
  name: string;
  currency: string;
  current: number;
  days1to30: number;
  days31to60: number;
  days61to90: number;
  over90: number;
  unallocated: number;
  total: number;
}
export interface Ageing {
  rows: AgeingRow[];
  totals: Omit<AgeingRow, "id" | "code" | "name">[];
}
export interface StockRow {
  itemId: string;
  code: string;
  name: string;
  qtyMilli: number;
  averageCost: number;
  value: number;
  where: string;
}
export interface Stock {
  rows: StockRow[];
  total: number;
  ledgerTotal: number;
  difference: number;
  matched: boolean;
}

const query = (params: Record<string, string>) => {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v) q.set(k, v);
  const s = q.toString();
  return s ? `?${s}` : "";
};

export const amount = (n: number): string => money(n);

export async function loadTrial(api: Api, asOf: string): Promise<Trial> {
  const out = await api.call<Trial>("GET", `/api/reports/trial-balance${query({ asOf })}`);
  return { ...out, rows: (out.rows ?? []).filter((r) => !r.isGroup) };
}

export async function loadAccounts(api: Api): Promise<AccountOption[]> {
  const out = await api.call<{ accounts: AccountOption[] }>("GET", "/api/accounts");
  return (out.accounts ?? []).filter((a) => !a.isGroup);
}

export async function loadLedger(api: Api, account: string, from: string, to: string): Promise<Ledger> {
  const out = await api.call<Ledger>("GET", `/api/reports/general-ledger${query({ account, from, to, limit: "1000" })}`);
  return { ...out, lines: out.lines ?? [] };
}

export async function loadAgeing(api: Api, side: "receivables" | "payables", asOf: string, by: string): Promise<Ageing> {
  const out = await api.call<{ rows: Record<string, unknown>[]; totals: Ageing["totals"] }>("GET", `/api/${side}/ageing${query({ asOf, by })}`);
  const idKey = side === "receivables" ? "customerId" : "supplierId";
  const rows = (out.rows ?? []).map((r) => ({ ...(r as unknown as AgeingRow), id: String(r[idKey] ?? r.code) }));
  return { rows, totals: out.totals ?? [] };
}

export async function loadStock(api: Api, asOf: string): Promise<Stock> {
  const q = query({ asOf });
  const [val, bal, rec] = await Promise.all([
    api.call<{ items: { itemId: string; itemCode: string; itemName: string; qtyMilli: number; averageCost: number; value: number }[]; total: number }>("GET", `/api/stock/valuation${q}`),
    api.call<{ balances: { itemId: string; warehouseCode: string; qtyMilli: number }[] }>("GET", `/api/stock/balances${q}`),
    api.call<{ ledgerTotal: number; stockTotal: number; difference: number; matched: boolean }>("GET", `/api/stock/reconcile${q}`),
  ]);
  const where = new Map<string, string[]>();
  for (const b of bal.balances ?? []) {
    if (!b.qtyMilli) continue;
    const list = where.get(b.itemId) ?? [];
    list.push(`${b.warehouseCode} ${qty(b.qtyMilli)}`);
    where.set(b.itemId, list);
  }
  const rows = (val.items ?? []).map((i) => ({
    itemId: i.itemId,
    code: i.itemCode,
    name: i.itemName,
    qtyMilli: i.qtyMilli,
    averageCost: i.averageCost,
    value: i.value,
    where: (where.get(i.itemId) ?? []).join(", "),
  }));
  return { rows, total: val.total ?? 0, ledgerTotal: rec.ledgerTotal, difference: rec.difference, matched: rec.matched };
}

export function balanceLine(t: { balanced: boolean; totalDebit: number; totalCredit: number }): string {
  return t.balanced ? "The trial balance balances." : `The trial balance does not balance: difference ${amount(t.totalDebit - t.totalCredit)}.`;
}

export function tieLine(s: Stock): string {
  return s.matched
    ? `Stock value ${amount(s.total)} agrees with the inventory accounts in the ledger (${amount(s.ledgerTotal)}).`
    : `Stock value ${amount(s.total)} differs from the ledger ${amount(s.ledgerTotal)} by ${amount(s.difference)}.`;
}
