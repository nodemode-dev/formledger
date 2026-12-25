import { today } from "./format";
import type { Api } from "./index";
import type { Family } from "./docform";

export type TemplateKind = "quote" | "sales-order" | "sales-invoice" | "purchase-order" | "purchase-invoice";

export interface TemplateLine {
  item?: string | undefined;
  description: string;
  quantityMilli: number;
  unitPrice: number;
  currentPrice: boolean;
  taxRate?: string | undefined;
  account?: string | undefined;
  accountName?: string | undefined;
}

export interface Template {
  id: string;
  kind: TemplateKind;
  name: string;
  description: string;
  category: string;
  party: string;
  currency: string;
  termsDays: number;
  notes: string;
  lines: TemplateLine[];
  builtIn: boolean;
}

export interface UsedLine {
  item?: string;
  itemCode?: string;
  description: string;
  quantityMilli: number;
  unitPrice: number;
  taxRate: string;
  account?: string;
  accountName?: string;
}

export interface UsedDraft {
  family: Family;
  kind: string;
  date: string;
  dueDate?: string;
  customer?: string;
  supplier?: string;
  currency?: string;
  memo: string;
  lines: UsedLine[];
}

export const KIND_LABELS: Record<TemplateKind, string> = {
  quote: "Quote",
  "sales-order": "Sales order",
  "sales-invoice": "Sales invoice",
  "purchase-order": "Purchase order",
  "purchase-invoice": "Purchase invoice",
};

export function templateKind(family: Family, docKind: string): TemplateKind {
  if (family === "sales") return docKind === "quote" ? "quote" : docKind === "order" ? "sales-order" : "sales-invoice";
  return docKind === "order" ? "purchase-order" : "purchase-invoice";
}

export function familyOf(kind: TemplateKind): Family {
  return kind.startsWith("purchase") ? "purchase" : "sales";
}

export function categoryOf(t: Template): string {
  return t.category || KIND_LABELS[t.kind];
}

export function categoryCounts(list: Template[]): [string, number][] {
  const counts = new Map<string, number>();
  for (const t of list) counts.set(categoryOf(t), (counts.get(categoryOf(t)) ?? 0) + 1);
  return [...counts.entries()].sort((a, b) => a[0].localeCompare(b[0]));
}

export function matchesQuery(t: Template, q: string): boolean {
  const s = q.trim().toLowerCase();
  if (!s) return true;
  return `${t.name} ${t.description} ${t.category} ${KIND_LABELS[t.kind]}`.toLowerCase().includes(s);
}

export function lineTotal(l: { quantityMilli: number; unitPrice: number }): number {
  return Math.round((l.quantityMilli * l.unitPrice) / 1000);
}

const enc = encodeURIComponent;

export async function listTemplates(api: Api): Promise<Template[]> {
  const out = await api.call<{ templates: Template[] }>("GET", "/api/templates");
  return out.templates ?? [];
}

export async function useTemplate(api: Api, id: string): Promise<UsedDraft> {
  return api.call<UsedDraft>("POST", `/api/templates/${enc(id)}/use`, { date: today() });
}

export async function createTemplate(api: Api, t: Omit<Template, "id" | "builtIn">): Promise<Template> {
  return api.call<Template>("POST", "/api/templates", t);
}

export async function updateTemplate(api: Api, t: Template): Promise<Template> {
  return api.call<Template>("PUT", `/api/templates/${enc(t.id)}`, t);
}

export async function deleteTemplate(api: Api, id: string): Promise<void> {
  await api.call<unknown>("DELETE", `/api/templates/${enc(id)}`);
}

export function duplicateOf(t: Template): Omit<Template, "id" | "builtIn"> {
  return { kind: t.kind, name: `${t.name} (copy)`, description: t.description, category: t.category, party: t.party, currency: t.currency, termsDays: t.termsDays, notes: t.notes, lines: t.lines };
}

export function printKind(family: Family, docKind: string): string {
  if (family === "sales") return docKind;
  return docKind === "order" ? "purchase-order" : "purchase-invoice";
}

export function printUrl(family: Family, docKind: string, numberOrId: string): string {
  return `/api/print/${enc(printKind(family, docKind))}/${enc(numberOrId)}.pdf`;
}

export function termsFrom(date: string, due: string): number {
  if (!date || !due) return 0;
  const days = Math.round((Date.parse(due) - Date.parse(date)) / 86400000);
  return days > 0 ? days : 0;
}
