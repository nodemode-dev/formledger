import { forget, lookup } from "./lookups";
import type { Api } from "./session";

export interface FiscalYear {
  id: string;
  name: string;
  startDate: string;
  endDate: string;
}

export interface Period {
  id: string;
  name: string;
  startDate: string;
  endDate: string;
  status: "open" | "locked";
}

export interface Missing {
  accounts: boolean;
  year: boolean;
}

function shift(day: string, years: number, days: number): string {
  const d = new Date(`${day}T00:00:00Z`);
  d.setUTCFullYear(d.getUTCFullYear() + years);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}

export async function listYears(api: Api): Promise<FiscalYear[]> {
  const out = await api.call<{ years: FiscalYear[] | null }>("GET", "/api/fiscal-years");
  return [...(out.years ?? [])].sort((a, b) => a.startDate.localeCompare(b.startDate));
}

export async function listPeriods(api: Api, yearId: string): Promise<Period[]> {
  const out = await api.call<{ periods: Period[] | null }>("GET", `/api/periods?year=${encodeURIComponent(yearId)}`);
  return [...(out.periods ?? [])].sort((a, b) => a.startDate.localeCompare(b.startDate));
}

export function yearName(start: string, end: string, taken: readonly string[] = []): string {
  if (!start || !end) return "";
  const [a, b] = [start.slice(0, 4), end.slice(0, 4)];
  const name = a === b ? a : `${a}-${b}`;
  return taken.includes(name) ? `${start} to ${end}` : name;
}

export function nextYear(years: readonly FiscalYear[], today: string): { startDate: string; endDate: string } {
  const last = years[years.length - 1];
  if (!last) return { startDate: `${today.slice(0, 4)}-01-01`, endDate: `${today.slice(0, 4)}-12-31` };
  const startDate = shift(last.endDate, 0, 1);
  return { startDate, endDate: shift(startDate, 1, -1) };
}

export async function addYear(api: Api, name: string, startDate: string, endDate: string): Promise<FiscalYear> {
  return (await api.call<{ year: FiscalYear }>("POST", "/api/fiscal-years", { name, startDate, endDate })).year;
}

export async function setPeriodLock(api: Api, id: string, locked: boolean): Promise<Period> {
  return (await api.call<{ period: Period }>("POST", `/api/periods/${encodeURIComponent(id)}/${locked ? "lock" : "unlock"}`, {})).period;
}

export async function missingBooks(api: Api): Promise<Missing> {
  const [accounts, years] = await Promise.all([lookup(api, "account"), listYears(api)]);
  return { accounts: !accounts.length, year: !years.length };
}

export async function setUpBooks(api: Api, startDate: string, endDate: string, currency: string): Promise<{ accounts: number; year: string }> {
  forget("account");
  const missing = await missingBooks(api);
  const year = missing.year ? (await addYear(api, yearName(startDate, endDate), startDate, endDate)).name : "";
  let accounts = 0;
  if (missing.accounts) {
    accounts = (await api.call<{ created: number }>("POST", "/api/accounts/starter", { currency })).created;
    forget("account");
  }
  return { accounts, year };
}
