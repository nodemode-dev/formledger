import { cancelDay, today } from "./format";
import type { Api } from "./index";

export type Family = "sales" | "purchase";
export type DocStatus = "draft" | "posted" | "cancelled";

export interface DocLine {
  id: string;
  lineNo: number;
  itemId: string;
  item: string;
  description: string;
  quantityMilli: number;
  unitPrice: number;
  taxRateId: string;
  taxRate: string;
  rateBp: number;
  lineSubtotal: number;
  lineTax: number;
  lineTotal: number;
}

export interface Doc {
  id: string;
  kind: string;
  number: string;
  date: string;
  dueDate: string;
  partyId: string;
  currency: string;
  status: DocStatus;
  sourceId: string;
  amendsId: string;
  warehouseId: string;
  reference: string;
  subtotal: number;
  taxTotal: number;
  total: number;
  memo: string;
  lines: DocLine[];
}

export interface DraftLine {
  itemId: string;
  description: string;
  qtyMilli: number;
  unitPrice: number;
  taxRateId: string;
  account?: string | undefined;
}

export interface Draft {
  kind: string;
  date: string;
  dueDate: string;
  partyId: string;
  warehouseId: string;
  reference: string;
  memo: string;
  lines: DraftLine[];
}

export type MakeTarget = "sales-doc" | "purchase-doc" | "delivery-note" | "goods-receipt";

export interface MakeStep {
  key: string;
  label: string;
  from: string;
  path: string;
  target: MakeTarget;
  needsWarehouse: boolean;
  action: string;
}

export interface FamilySpec {
  family: Family;
  view: "sales-doc" | "purchase-doc";
  title: string;
  base: string;
  partyKind: "customer" | "supplier";
  partyLabel: string;
  partyField: "customer" | "supplier";
  kinds: { id: string; label: string }[];
  hasReference: boolean;
  draftAction: string;
  postAction: string;
  makes: MakeStep[];
}

export const SPECS: Record<Family, FamilySpec> = {
  sales: {
    family: "sales",
    view: "sales-doc",
    title: "Sales document",
    base: "/api/sales",
    partyKind: "customer",
    partyLabel: "Customer",
    partyField: "customer",
    kinds: [
      { id: "quote", label: "Quote" },
      { id: "order", label: "Sales order" },
      { id: "invoice", label: "Sales invoice" },
    ],
    hasReference: false,
    draftAction: "sales.draft",
    postAction: "sales.post",
    makes: [
      { key: "make-order", label: "Make order", from: "quote", path: "make-order", target: "sales-doc", needsWarehouse: false, action: "sales.draft" },
      { key: "make-invoice", label: "Make invoice", from: "order", path: "make-invoice", target: "sales-doc", needsWarehouse: false, action: "sales.draft" },
      { key: "make-delivery", label: "Make delivery note", from: "order", path: "make-delivery", target: "delivery-note", needsWarehouse: true, action: "stock.draft" },
    ],
  },
  purchase: {
    family: "purchase",
    view: "purchase-doc",
    title: "Purchase document",
    base: "/api/purchase",
    partyKind: "supplier",
    partyLabel: "Supplier",
    partyField: "supplier",
    kinds: [
      { id: "order", label: "Purchase order" },
      { id: "invoice", label: "Purchase invoice" },
    ],
    hasReference: true,
    draftAction: "purchase.draft",
    postAction: "purchase.post",
    makes: [
      { key: "make-receipt", label: "Make goods receipt", from: "order", path: "make-receipt", target: "goods-receipt", needsWarehouse: true, action: "purchase.draft" },
      { key: "make-invoice", label: "Make invoice", from: "order", path: "make-invoice", target: "purchase-doc", needsWarehouse: false, action: "purchase.draft" },
    ],
  },
};

export function kindLabel(spec: FamilySpec, kind: string): string {
  return spec.kinds.find((k) => k.id === kind)?.label ?? kind;
}

export function statusLabel(kind: string, status: DocStatus): string {
  if (status === "draft") return "Draft";
  if (status === "cancelled") return "Canceled";
  return kind === "invoice" ? "Posted" : "Confirmed";
}

export function confirmLabel(kind: string): string {
  return kind === "invoice" ? "Post" : "Confirm";
}

function str(v: unknown): string {
  return typeof v === "string" ? v : "";
}

function num(v: unknown): number {
  return typeof v === "number" && Number.isInteger(v) ? v : 0;
}

export function readDoc(spec: FamilySpec, raw: Record<string, unknown>): Doc {
  const rawLines = Array.isArray(raw.lines) ? (raw.lines as Record<string, unknown>[]) : [];
  return {
    id: str(raw.id),
    kind: str(raw.kind),
    number: str(raw.number),
    date: str(raw.date),
    dueDate: str(raw.dueDate),
    partyId: str(spec.family === "sales" ? raw.customerId : raw.supplierId),
    currency: str(raw.currency),
    status: (str(raw.status) || "draft") as DocStatus,
    sourceId: str(raw.sourceId),
    amendsId: str(raw.amendsId),
    warehouseId: str(raw.warehouseId),
    reference: str(raw.supplierRef),
    subtotal: num(raw.subtotal),
    taxTotal: num(raw.taxTotal),
    total: num(raw.total),
    memo: str(raw.memo),
    lines: rawLines.map((l) => ({
      id: str(l.id),
      lineNo: num(l.lineNo),
      itemId: str(l.itemId),
      item: str(l.item),
      description: str(l.description),
      quantityMilli: num(l.quantityMilli),
      unitPrice: num(l.unitPrice),
      taxRateId: str(l.taxRateId),
      taxRate: str(l.taxRate),
      rateBp: num(l.rateBp),
      lineSubtotal: num(l.lineSubtotal),
      lineTax: num(l.lineTax),
      lineTotal: num(l.lineTotal),
    })),
  };
}

export function isBlankLine(l: DraftLine): boolean {
  return !l.itemId && !l.description.trim() && l.qtyMilli === 0 && l.unitPrice === 0;
}

export function draftBody(spec: FamilySpec, d: Draft, create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {
    date: d.date,
    memo: d.memo,
    [spec.partyField]: d.partyId,
    lines: d.lines
      .filter((l) => !isBlankLine(l))
      .map((l) => {
        if (!l.itemId) {
          const free: Record<string, unknown> = { description: l.description, quantityMilli: l.qtyMilli, unitPrice: l.unitPrice, taxRate: l.taxRateId };
          if (l.account) free[spec.family === "sales" ? "incomeAccount" : "expenseAccount"] = l.account;
          return free;
        }
        const out: Record<string, unknown> = { item: l.itemId, quantityMilli: l.qtyMilli };
        if (l.description.trim()) out.description = l.description;
        if (l.unitPrice > 0) out.unitPrice = l.unitPrice;
        if (l.taxRateId) out.taxRate = l.taxRateId;
        return out;
      }),
  };
  if (create) body.kind = d.kind;
  if (d.dueDate) body.dueDate = d.dueDate;
  if (spec.hasReference) body.supplierRef = d.reference;
  if (spec.family === "purchase" && d.warehouseId) body.warehouse = d.warehouseId;
  return body;
}

const enc = encodeURIComponent;

export async function loadDoc(api: Api, spec: FamilySpec, id: string): Promise<Doc> {
  return readDoc(spec, await api.call<Record<string, unknown>>("GET", `${spec.base}/docs/${enc(id)}`));
}

export async function saveDraft(api: Api, spec: FamilySpec, id: string | null, d: Draft): Promise<Doc> {
  const raw = id
    ? await api.call<Record<string, unknown>>("PATCH", `${spec.base}/docs/${enc(id)}`, draftBody(spec, d, false))
    : await api.call<Record<string, unknown>>("POST", `${spec.base}/docs`, draftBody(spec, d, true));
  return readDoc(spec, raw);
}

export async function confirmDoc(api: Api, spec: FamilySpec, doc: Doc): Promise<Doc> {
  const path = doc.kind === "invoice" ? `${spec.base}/invoices/${enc(doc.id)}/post` : `${spec.base}/docs/${enc(doc.id)}/confirm`;
  await api.call<unknown>("POST", path, {});
  return loadDoc(api, spec, doc.id);
}

export async function cancelDoc(api: Api, spec: FamilySpec, doc: Doc): Promise<Doc> {
  const path = doc.kind === "invoice" ? `${spec.base}/invoices/${enc(doc.id)}/cancel` : `${spec.base}/docs/${enc(doc.id)}/cancel`;
  await api.call<unknown>("POST", path, doc.kind === "invoice" ? { date: cancelDay(doc.date) } : {});
  return loadDoc(api, spec, doc.id);
}

export async function amendDoc(api: Api, spec: FamilySpec, doc: Doc): Promise<string> {
  const out = await api.call<Record<string, unknown>>("POST", `${spec.base}/docs/${enc(doc.id)}/amend`, {});
  return str(out.id);
}

export async function makeNext(api: Api, spec: FamilySpec, doc: Doc, step: MakeStep, warehouseId: string): Promise<string> {
  const body: Record<string, unknown> = { date: today() };
  if (step.needsWarehouse) body.warehouse = warehouseId;
  const out = await api.call<Record<string, unknown>>("POST", `${spec.base}/docs/${enc(doc.id)}/${step.path}`, body);
  return str(out.id);
}

export interface ActionState {
  save: boolean;
  confirm: boolean;
  cancel: boolean;
  amend: boolean;
  makes: Record<string, boolean>;
}

export function actionState(spec: FamilySpec, doc: Doc | null, can: (a: string) => boolean, warehouseId: string, newKind = ""): ActionState {
  const status = doc?.status ?? "draft";
  const kind = doc?.kind ?? newKind;
  const draft = status === "draft";
  const posted = status === "posted";
  const postAction = kind === "invoice" ? spec.postAction : spec.draftAction;
  const makes: Record<string, boolean> = {};
  for (const m of spec.makes) makes[m.key] = !!doc && posted && kind === m.from && can(m.action) && (!m.needsWarehouse || !!warehouseId);
  return {
    save: draft && can(spec.draftAction),
    confirm: draft && can(postAction) && can(spec.draftAction),
    cancel: !!doc && posted && can(postAction),
    amend: !!doc && status !== "draft" && can(spec.draftAction),
    makes,
  };
}
