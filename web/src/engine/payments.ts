import type { Api } from "./index";

export type PayDir = "in" | "out";

export interface Allocation {
  id: string;
  invoiceId: string;
  invoiceNumber: string | null;
  amount: number;
}

export interface Payment {
  id: string;
  number: string | null;
  date: string;
  party: string;
  partyId: string;
  currency: string;
  amount: number;
  account: string;
  status: string;
  memo: string;
  allocated: number;
  unallocated: number;
  allocations: Allocation[];
}

export interface OpenInvoice {
  id: string;
  number: string;
  date: string;
  dueDate: string;
  total: number;
  outstanding: number;
}

export interface Party {
  id: string;
  code: string;
  name: string;
  currency: string;
}

export interface Account {
  id: string;
  code: string;
  name: string;
  type: string;
  isGroup: boolean;
  active: boolean;
}

export interface PaymentDraft {
  party: string;
  date: string;
  amount: number;
  account: string;
  memo: string;
}

export interface AllocationInput {
  invoice: string;
  amount: number;
}

export interface PayFamily {
  dir: PayDir;
  base: string;
  partyKey: "customer" | "supplier";
  accountKey: "deposit" | "paidFrom";
  partyList: string;
  position: string;
  draftPerm: string;
  postPerm: string;
}

export const FAMILIES: Record<PayDir, PayFamily> = {
  in: {
    dir: "in",
    base: "/api/sales/payments",
    partyKey: "customer",
    accountKey: "deposit",
    partyList: "/api/customers",
    position: "/api/receivables/customers/",
    draftPerm: "sales.draft",
    postPerm: "sales.post",
  },
  out: {
    dir: "out",
    base: "/api/purchase/payments",
    partyKey: "supplier",
    accountKey: "paidFrom",
    partyList: "/api/suppliers",
    position: "/api/payables/suppliers/",
    draftPerm: "purchase.draft",
    postPerm: "purchase.post",
  },
};

type Raw = Record<string, unknown>;

const s = (v: unknown): string => (typeof v === "string" ? v : "");
const n = (v: unknown): number => (typeof v === "number" && Number.isInteger(v) ? v : 0);

function toPayment(f: PayFamily, r: Raw): Payment {
  const allocs = Array.isArray(r.allocations) ? (r.allocations as Raw[]) : [];
  return {
    id: s(r.id),
    number: typeof r.number === "string" ? r.number : null,
    date: s(r.date),
    party: s(r[f.partyKey]),
    partyId: s(r[`${f.partyKey}Id`]),
    currency: s(r.currency),
    amount: n(r.amount),
    account: s(r[f.accountKey]),
    status: s(r.status),
    memo: s(r.memo),
    allocated: n(r.allocated),
    unallocated: n(r.unallocated),
    allocations: allocs.map((a) => ({
      id: s(a.id),
      invoiceId: s(a.invoiceId),
      invoiceNumber: typeof a.invoiceNumber === "string" ? a.invoiceNumber : null,
      amount: n(a.amount),
    })),
  };
}

const enc = encodeURIComponent;

export async function listPayments(api: Api, f: PayFamily, status = ""): Promise<Payment[]> {
  const q = new URLSearchParams({ limit: "200" });
  if (status) q.set("status", status);
  const out = await api.call<{ payments: Raw[] | null }>("GET", `${f.base}?${q}`);
  return (out.payments ?? []).map((r) => toPayment(f, r));
}

export async function getPayment(api: Api, f: PayFamily, id: string): Promise<Payment> {
  return toPayment(f, await api.call<Raw>("GET", `${f.base}/${enc(id)}`));
}

function body(f: PayFamily, d: PaymentDraft): Raw {
  const out: Raw = { [f.partyKey]: d.party, date: d.date, amount: d.amount, memo: d.memo };
  if (d.account) out[f.accountKey] = d.account;
  return out;
}

export async function createPayment(api: Api, f: PayFamily, d: PaymentDraft): Promise<Payment> {
  return toPayment(f, await api.call<Raw>("POST", f.base, body(f, d)));
}

export async function updatePayment(api: Api, f: PayFamily, id: string, d: PaymentDraft): Promise<Payment> {
  return toPayment(f, await api.call<Raw>("PATCH", `${f.base}/${enc(id)}`, body(f, d)));
}

export async function postPayment(api: Api, f: PayFamily, id: string, allocations: AllocationInput[]): Promise<void> {
  await api.call<Raw>("POST", `${f.base}/${enc(id)}/post`, allocations.length ? { allocations } : {});
}

export async function allocatePayment(api: Api, f: PayFamily, id: string, allocations: AllocationInput[]): Promise<void> {
  await api.call<Raw>("POST", `${f.base}/${enc(id)}/allocate`, { allocations });
}

export async function cancelPayment(api: Api, f: PayFamily, id: string): Promise<void> {
  await api.call<Raw>("POST", `${f.base}/${enc(id)}/cancel`, {});
}

export async function listParties(api: Api, f: PayFamily): Promise<Party[]> {
  const key = f.partyKey === "customer" ? "customers" : "suppliers";
  const out = await api.call<Record<string, Raw[] | null>>("GET", `${f.partyList}?limit=200`);
  return (out[key] ?? []).map((r) => ({ id: s(r.id), code: s(r.code), name: s(r.name), currency: s(r.currency) }));
}

export async function listAssetAccounts(api: Api): Promise<Account[]> {
  const out = await api.call<{ accounts: Raw[] | null }>("GET", "/api/accounts");
  return (out.accounts ?? [])
    .map((r) => ({ id: s(r.id), code: s(r.code), name: s(r.name), type: s(r.type), isGroup: r.isGroup === true, active: r.active !== false }))
    .filter((a) => a.type === "asset" && !a.isGroup && a.active);
}

export async function openInvoices(api: Api, f: PayFamily, partyId: string): Promise<OpenInvoice[]> {
  const out = await api.call<{ invoices: Raw[] | null }>("GET", `${f.position}${enc(partyId)}`);
  return (out.invoices ?? []).map((r) => ({
    id: s(r.id),
    number: s(r.number),
    date: s(r.date),
    dueDate: s(r.dueDate),
    total: n(r.total),
    outstanding: n(r.outstanding),
  }));
}

export function remainder(amount: number, already: number, entered: Iterable<number>): number {
  let left = amount - already;
  for (const v of entered) left -= v;
  return left;
}
