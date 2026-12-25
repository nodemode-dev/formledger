import type { Api } from "./session";

export interface StatementLine {
  accountId: string;
  code: string;
  name: string;
  currency: string;
  amount: number;
}

export interface StatementSection {
  type: string;
  title: string;
  lines: StatementLine[];
  total?: number;
}

export interface ResultTotals {
  currency: string;
  income: number;
  expenses: number;
  netProfit: number;
}

export interface ProfitAndLoss {
  from: string;
  to: string;
  income: StatementSection;
  expenses: StatementSection;
  netProfit?: number;
  totals: ResultTotals[];
}

export interface PositionTotals {
  currency: string;
  assets: number;
  liabilities: number;
  equity: number;
  unclosedResult: number;
  totalEquity: number;
  totalLiabilitiesAndEquity: number;
  balanced: boolean;
}

export interface BalanceSheet {
  asOf: string;
  assets: StatementSection;
  liabilities: StatementSection;
  equity: StatementSection;
  unclosedResult?: number;
  totalEquity?: number;
  totalLiabilitiesAndEquity?: number;
  balanced: boolean;
  totals: PositionTotals[];
}

export function yearStart(day: string): string {
  return `${day.slice(0, 4)}-01-01`;
}

interface FiscalYear {
  startDate: string;
  endDate: string;
}

export async function fiscalStart(api: Api, day: string): Promise<string> {
  try {
    const r = await api.call<{ years: FiscalYear[] }>("GET", "/api/fiscal-years");
    const hit = r.years.find((y) => y.startDate <= day && day <= y.endDate);
    return hit ? hit.startDate : yearStart(day);
  } catch {
    return yearStart(day);
  }
}

export function profitAndLoss(api: Api, from: string, to: string): Promise<ProfitAndLoss> {
  const q = new URLSearchParams({ from, to });
  return api.call<ProfitAndLoss>("GET", `/api/reports/profit-and-loss?${q}`);
}

export function balanceSheet(api: Api, asOf: string): Promise<BalanceSheet> {
  const q = new URLSearchParams({ as_of: asOf });
  return api.call<BalanceSheet>("GET", `/api/reports/balance-sheet?${q}`);
}

export function resultLabel(net: number): string {
  return net < 0 ? "Net loss" : "Net profit";
}
