import type { Api } from "./session";

const KEYS = {
  name: "instance.name",
  incomeAccount: "sales.income_account",
  expenseAccount: "purchase.expense_account",
  grniAccount: "purchasing.grni_account",
} as const;

export type CompanyField = keyof typeof KEYS;
export type CompanySettings = Record<CompanyField, string>;
export interface AccountChoice { code: string; name: string }

export const ACCOUNT_TYPES: Record<Exclude<CompanyField, "name">, string> = { incomeAccount: "income", expenseAccount: "expense", grniAccount: "liability" };

const FIELDS = Object.keys(KEYS) as CompanyField[];

function toCompany(out: { settings: Record<string, string> }): CompanySettings {
  return Object.fromEntries(FIELDS.map((f) => [f, out.settings[KEYS[f]] ?? ""])) as CompanySettings;
}

export async function loadCompany(api: Api): Promise<CompanySettings> {
  return toCompany(await api.call("GET", "/api/settings"));
}

export async function saveCompany(api: Api, change: Partial<CompanySettings>): Promise<CompanySettings> {
  const body: Record<string, string> = {};
  for (const f of FIELDS) if (change[f] !== undefined) body[KEYS[f]] = change[f];
  return toCompany(await api.call("PATCH", "/api/settings", body));
}

export async function accountChoices(api: Api): Promise<Record<string, AccountChoice[]>> {
  const out = await api.call<{ accounts: { code: string; name: string; type: string; isGroup: boolean; active: boolean }[] | null }>("GET", "/api/accounts");
  const byType: Record<string, AccountChoice[]> = {};
  for (const a of out.accounts ?? []) if (a.active && !a.isGroup) (byType[a.type] ??= []).push({ code: a.code, name: a.name });
  return byType;
}
