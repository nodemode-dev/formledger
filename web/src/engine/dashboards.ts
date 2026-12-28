import type { Api } from "./session";

export type Metric = "revenue" | "expenses" | "profit" | "cash" | "receivables" | "payables";
export type TopWhat = "customers" | "items" | "suppliers";
export type PeriodKey = "month" | "quarter" | "year" | "last12";

export interface SeriesPoint {
  period: string;
  value: number;
}

export interface MetricSeries {
  metric: Metric;
  currency: string;
  leftOut: string[];
  by: string;
  from: string;
  to: string;
  points: SeriesPoint[];
  total: number;
  previous: { from: string; to: string; total: number };
}

export interface TopRow {
  code: string;
  name: string;
  value: number;
}

export const PERIODS: { key: PeriodKey; label: string }[] = [
  { key: "month", label: "This month" },
  { key: "quarter", label: "This quarter" },
  { key: "year", label: "This year" },
  { key: "last12", label: "Last 12 months" },
];

const pad = (n: number) => String(n).padStart(2, "0");

export function periodRange(key: PeriodKey, today: string): { from: string; to: string } {
  const y = Number(today.slice(0, 4));
  const m = Number(today.slice(5, 7));
  if (key === "month") return { from: `${y}-${pad(m)}-01`, to: today };
  if (key === "quarter") return { from: `${y}-${pad(Math.floor((m - 1) / 3) * 3 + 1)}-01`, to: today };
  if (key === "year") return { from: `${y}-01-01`, to: today };
  const back = new Date(Date.UTC(y, m - 12, 1));
  return { from: `${back.getUTCFullYear()}-${pad(back.getUTCMonth() + 1)}-01`, to: today };
}

export function series(api: Api, metric: Metric, from: string, to: string): Promise<MetricSeries> {
  const q = new URLSearchParams({ metric, from, to, by: "month" });
  return api.call<MetricSeries>("GET", `/api/reports/series?${q}`);
}

export async function top(api: Api, what: TopWhat, from: string, to: string, limit = 5): Promise<TopRow[]> {
  const q = new URLSearchParams({ what, from, to, limit: String(limit) });
  const r = await api.call<{ rows: TopRow[] }>("GET", `/api/reports/top?${q}`);
  return r.rows;
}

export function change(now: number, before: number): { pct: number | null; dir: "up" | "down" | "flat" } {
  if (now === before) return { pct: 0, dir: "flat" };
  const dir = now > before ? "up" : "down";
  if (before === 0) return { pct: null, dir };
  return { pct: ((now - before) / Math.abs(before)) * 100, dir };
}
