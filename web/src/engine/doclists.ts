import type { Api } from "./session";
import type { ViewGroup } from "../ui/views";

export type DocStatus = "draft" | "posted" | "cancelled";

export const STATUSES: readonly DocStatus[] = ["draft", "posted", "cancelled"];

export interface DocRow {
  id: string;
  number: string;
  date: string;
  party: string;
  status: DocStatus;
  total: number;
  currency: string;
}

export interface DocPage {
  rows: DocRow[];
  next: string;
}

export interface DocListSpec {
  id: string;
  title: string;
  group: ViewGroup;
  path: string;
  kind: string;
  key: "docs" | "notes";
  party: "customer" | "supplier";
  totalLabel: string;
  paged: boolean;
  form: string;
  newAction: string | null;
  empty: string;
}

export const DOC_LISTS: readonly DocListSpec[] = [
  { id: "quotes", title: "Quotes", group: "Selling", path: "/api/sales/docs", kind: "quote", key: "docs", party: "customer", totalLabel: "Total", paged: true, form: "sales-doc", newAction: "sales.draft", empty: "Quotes you send to customers appear here. Use New to draft the first one." },
  { id: "sales-orders", title: "Sales orders", group: "Selling", path: "/api/sales/docs", kind: "order", key: "docs", party: "customer", totalLabel: "Total", paged: true, form: "sales-doc", newAction: "sales.draft", empty: "Orders customers have placed appear here. Use New, or make one from a quote." },
  { id: "sales-invoices", title: "Sales invoices", group: "Selling", path: "/api/sales/docs", kind: "invoice", key: "docs", party: "customer", totalLabel: "Total", paged: true, form: "sales-doc", newAction: "sales.draft", empty: "Invoices you bill to customers appear here. Use New to draft the first one." },
  { id: "delivery-notes", title: "Delivery notes", group: "Stock", path: "/api/delivery/notes", kind: "", key: "notes", party: "customer", totalLabel: "Stock value", paged: false, form: "delivery-note", newAction: null, empty: "Goods sent to customers appear here. Make a delivery note from a confirmed sales order." },
  { id: "purchase-orders", title: "Purchase orders", group: "Buying", path: "/api/purchase/docs", kind: "order", key: "docs", party: "supplier", totalLabel: "Total", paged: true, form: "purchase-doc", newAction: "purchase.draft", empty: "Orders you place with suppliers appear here. Use New to draft the first one." },
  { id: "goods-receipts", title: "Goods receipts", group: "Buying", path: "/api/purchase/docs", kind: "receipt", key: "docs", party: "supplier", totalLabel: "Total", paged: true, form: "goods-receipt", newAction: null, empty: "Goods received from suppliers appear here. Make a receipt from a confirmed purchase order." },
  { id: "purchase-invoices", title: "Purchase invoices", group: "Buying", path: "/api/purchase/docs", kind: "invoice", key: "docs", party: "supplier", totalLabel: "Total", paged: true, form: "purchase-doc", newAction: "purchase.draft", empty: "Bills from suppliers appear here. Use New to enter the first one." },
];

export const PAGE_SIZE = 100;

export function isStatus(value: string | null): value is DocStatus {
  return value !== null && (STATUSES as readonly string[]).includes(value);
}

interface RawDoc {
  id: string;
  number?: string | null;
  date: string;
  status: DocStatus;
  total?: number;
  value?: number;
  currency?: string;
  customerId?: string;
  customerName?: string;
  customer?: string;
  supplierName?: string;
  supplier?: string;
}

let customerNames: Promise<Map<string, string>> | null = null;

function customers(api: Api): Promise<Map<string, string>> {
  customerNames ??= api
    .call<{ customers: { id: string; code: string; name: string }[] }>("GET", "/api/customers?limit=500")
    .then((out) => new Map((out.customers ?? []).map((c) => [c.id, c.name || c.code])))
    .catch(() => {
      customerNames = null;
      return new Map<string, string>();
    });
  return customerNames;
}

function partyOf(spec: DocListSpec, d: RawDoc, names: Map<string, string>): string {
  if (spec.party === "supplier") return d.supplierName || d.supplier || "";
  if (spec.key === "notes") return names.get(d.customerId ?? "") ?? d.customerId ?? "";
  return d.customerName || d.customer || "";
}

export async function loadPage(api: Api, spec: DocListSpec, status: DocStatus | null, cursor = ""): Promise<DocPage> {
  const q = new URLSearchParams();
  if (spec.kind) q.set("kind", spec.kind);
  if (status) q.set("status", status);
  q.set("limit", String(PAGE_SIZE));
  if (cursor) q.set("cursor", cursor);
  let [out, names] = await Promise.all([
    api.call<Record<string, unknown>>("GET", `${spec.path}?${q.toString()}`),
    spec.key === "notes" ? customers(api) : Promise.resolve(new Map<string, string>()),
  ]);
  const raw = (out[spec.key] as RawDoc[] | null) ?? [];
  if (spec.key === "notes" && raw.some((d) => d.customerId && !names.has(d.customerId))) {
    forgetParties();
    names = await customers(api);
  }
  const rows = raw.map((d) => ({
    id: d.id,
    number: d.number ?? "",
    date: d.date,
    party: partyOf(spec, d, names),
    status: d.status,
    total: spec.key === "notes" ? (d.value ?? 0) : (d.total ?? 0),
    currency: d.currency ?? "",
  }));
  return { rows, next: spec.paged ? String(out.nextCursor ?? "") : "" };
}

export function forgetParties(): void {
  customerNames = null;
}
