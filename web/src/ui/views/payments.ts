import { minorUnits, money, moneySample, parseMoney, perCurrency, qty, today } from "../../engine/format";
import { ApiError } from "../../engine/index";
import { findById } from "../../engine/lookups";
import {
  allocatePayment,
  cancelPayment,
  createPayment,
  FAMILIES,
  getPayment,
  getStockDoc,
  listAssetAccounts,
  openInvoices,
  paymentPage,
  postPayment,
  remainder,
  stockAction,
  updatePayment,
  type StockDoc,
  type StockKind,
  type StockLine,
  type AllocationInput,
  type OpenInvoice,
  type PayDir,
  type PayFamily,
  type Payment,
  type PaymentDraft,
} from "../../engine/payments";
import { delayedIndicator, h, setAttr, setText, syncOptions } from "../dom";
import { askTwice } from "../parts/ask-twice";
import { mountExport } from "../parts/exportbtn";
import { mountPicker, type Picked } from "../parts/picker";
import { emptyBlock, mountTable, statusTone } from "../parts/table";
import { sayUnsaved, unsavedStates } from "../parts/unsaved";
import { dismissToast, toast } from "../toast";
import { hashFor, type ViewContext, type ViewDef } from "../views";

const STATUSES = ["", "draft", "posted", "cancelled"];

function mountList(dir: PayDir, host: HTMLElement, ctx: ViewContext, head: HTMLElement): (params: URLSearchParams) => void {
  const f: PayFamily = FAMILIES[dir];
  host.parentElement?.classList.add("page--fill");
  const root = h("div", { class: "pay pay--list" });
  const statusId = `pay-${dir}-status`;
  const status = h("select", { class: "input pay__status", attrs: { id: statusId } });
  for (const v of STATUSES) status.append(h("option", { attrs: { value: v }, text: v === "cancelled" ? "Canceled" : v ? v.charAt(0).toUpperCase() + v.slice(1) : "All" }));
  const add = h("button", { class: "btn btn--primary", attrs: { type: "button" }, text: dir === "in" ? "Receive payment" : "Make payment" });
  if (!ctx.can(f.draftPerm)) add.hidden = true;
  const count = h("span", { class: "pay__count num", attrs: { "aria-live": "polite" } });
  const more = h("button", { class: "btn btn--quiet", attrs: { type: "button", disabled: "" }, text: "Load more" });
  const bar = h("div", { class: "bar pay__bar" }, h("label", { class: "pay__filter", text: "Status", attrs: { for: statusId } }), status, h("span", { class: "bar__grow" }), count, more);
  head.append(add);
  mountExport(head, { name: dir === "in" ? "payments-in" : "payments-out", params: () => (status.value ? { status: status.value } : {}), can: () => ctx.can("reports.read") });
  const tableHost = h("div", { class: "pay__table" });
  root.append(bar, tableHost);
  host.append(root);
  const form = dir === "in" ? "payment-in" : "payment-out";
  const table = mountTable<Payment>(tableHost, {
    label: dir === "in" ? "Payments received" : "Payments made",
    columns: [
      { key: "number", label: "Number", width: "var(--pay-col-number)", mono: true, text: (p) => p.number ?? "Draft" },
      { key: "date", label: "Date", width: "var(--pay-col-date)", text: (p) => p.date },
      { key: "party", label: dir === "in" ? "Customer" : "Supplier", width: "auto", text: (p) => p.party },
      { key: "status", label: "Status", width: "var(--pay-col-status)", text: (p) => p.status, tone: (p) => p.status },
      { key: "unallocated", label: "Unallocated", width: "var(--pay-col-money)", align: "end", text: (p) => (p.unallocated ? money(p.unallocated, minorUnits(p.currency)) : "") },
      { key: "amount", label: "Amount", width: "var(--pay-col-money)", align: "end", text: (p) => money(p.amount, minorUnits(p.currency)) },
    ],
    rowKey: (p) => p.id,
    empty: dir === "in" ? "Payments received from customers appear here. Press Receive payment to record the first one." : "Payments made to suppliers appear here. Press Make payment to record the first one.",
    foot: true,
    grow: true,
    onOpen: (p) => ctx.go(form, { id: p.id }),
  });
  let seq = 0;
  let cursor = "";
  let shown: Payment[] = [];
  const writeTotal = () => {
    const sums = new Map<string, number>();
    for (const p of shown) if (p.status !== "cancelled") sums.set(p.currency, (sums.get(p.currency) ?? 0) + p.amount);
    const label = cursor ? "Total shown" : "Total";
    const totals = [...sums].map(([currency, value]) => ({ currency, value }));
    if (totals.length > 1) table.setFoot({ number: label, party: perCurrency(totals) });
    else table.setFoot({ number: label, amount: money(totals[0]?.value ?? 0, minorUnits(totals[0]?.currency ?? "")) });
    setText(count, `${shown.length} ${cursor ? "shown" : shown.length === 1 ? "payment" : "payments"}`);
  };
  const load = async (append = false) => {
    const mine = ++seq;
    table.setBusy(true);
    more.disabled = true;
    try {
      const page = await paymentPage(ctx.api, f, status.value, append ? cursor : "");
      if (mine !== seq) return;
      if (append) for (const p of page.rows) table.patchRow(p);
      else table.setRows(page.rows);
      shown = append ? [...shown, ...page.rows] : page.rows;
      cursor = page.next;
      table.setError("");
      writeTotal();
    } catch (e) {
      if (mine === seq) table.setError(e instanceof Error ? e.message : String(e));
    } finally {
      if (mine === seq) {
        table.setBusy(false);
        more.disabled = !cursor;
      }
    }
  };
  more.addEventListener("click", () => void load(true));
  status.addEventListener("change", () => {
    ctx.go(dir === "in" ? "payments-in" : "payments-out", status.value ? { status: status.value } : {});
  });
  add.addEventListener("click", () => ctx.go(form, { new: "1" }));
  return (params) => {
    const want = params.get("status") ?? "";
    if (status.value !== want) status.value = STATUSES.includes(want) ? want : "";
    void load();
  };
}

function listView(dir: PayDir): ViewDef {
  let show: ((p: URLSearchParams) => void) | null = null;
  return {
    id: dir === "in" ? "payments-in" : "payments-out",
    title: dir === "in" ? "Payments received" : "Payments made",
    group: dir === "in" ? "Selling" : "Buying",
    nav: true,
    mount(host, ctx, actions) {
      show = mountList(dir, host, ctx, actions);
    },
    show(params) {
      show?.(params);
    },
  };
}

interface AllocRow {
  el: HTMLTableRowElement;
  number: HTMLElement;
  date: HTMLElement;
  due: HTMLElement;
  outstanding: HTMLElement;
  done: HTMLElement;
  input: HTMLInputElement;
}

function field(label: string, control: HTMLElement): HTMLElement {
  return h("label", { class: "field pay__field" }, h("span", { class: "field__label", text: label }), control);
}

type FormShow = ((params: URLSearchParams) => void) & { refresh(): void };

interface PaymentState {
  status: string;
  party: Picked | null;
  date: string;
  amount: string;
  account: string;
  memo: string;
  allocations: [string, string][];
}

function mountForm(dir: PayDir, host: HTMLElement, ctx: ViewContext): FormShow {
  const f: PayFamily = FAMILIES[dir];
  const formId = dir === "in" ? "payment-in" : "payment-out";
  const partyHost = h("div", { class: "pay__picker" });
  const date = h("input", { class: "input", attrs: { type: "date" } });
  const amount = h("input", { class: "input pay__num", attrs: { inputmode: "decimal", autocomplete: "off" } });
  const account = h("select", { class: "input" });
  account.append(h("option", { attrs: { value: "" }, text: dir === "in" ? "Default (1120)" : "Default" }));
  const memo = h("input", { class: "input", attrs: { autocomplete: "off" } });
  const number = h("span", { class: "pay__number" });
  const status = h("span", { class: "badge pay__badge", attrs: { "data-tone": "muted" } });
  const head = h("div", { class: "pay__head" }, number, status);
  const grid = h(
    "div",
    { class: "pay__grid" },
    h("div", { class: "pay__field pay__field--party" }, partyHost),
    field("Date", date),
    field("Amount", amount),
    field(dir === "in" ? "Deposit to" : "Paid from", account),
    field("Memo", memo),
  );
  const body = h("tbody");
  const table = h(
    "table",
    { class: "tbl__table pay__alloc", attrs: { "aria-label": "Allocations" } },
    h(
      "colgroup",
      {},
      h("col", { class: "pay__col pay__col--number" }),
      h("col", { class: "pay__col pay__col--date" }),
      h("col", { class: "pay__col pay__col--date" }),
      h("col", { class: "pay__col pay__col--money" }),
      h("col", { class: "pay__col pay__col--money" }),
      h("col", { class: "pay__col pay__col--input" }),
    ),
    h(
      "thead",
      {},
      h(
        "tr",
        {},
        h("th", { attrs: { scope: "col" }, text: "Invoice" }),
        h("th", { attrs: { scope: "col" }, text: "Date" }),
        h("th", { attrs: { scope: "col" }, text: "Due" }),
        h("th", { attrs: { scope: "col", "data-align": "end" }, text: "Outstanding" }),
        h("th", { attrs: { scope: "col", "data-align": "end" }, text: "Allocated" }),
        h("th", { attrs: { scope: "col", "data-align": "end" }, text: "Allocate now" }),
      ),
    ),
    body,
  );
  const allocEmpty = emptyBlock({ title: "Nothing to allocate", line: "Choose a party to see open invoices." }, "pay__empty");
  const remainLabel = h("span", { class: "pay__remain-label", text: "Unallocated" });
  const remainValue = h("span", { class: "pay__remain-value" });
  const remain = h("div", { class: "pay__remain", attrs: { "aria-live": "polite" } }, remainLabel, remainValue);
  const allocBox = h("div", { class: "tbl pay__alloc-box" }, table, allocEmpty.el, remain);
  const save = h("button", { class: "btn", attrs: { type: "button" }, text: "Save draft" });
  const post = h("button", { class: "btn btn--primary", attrs: { type: "button" }, text: "Post" });
  const allocate = h("button", { class: "btn", attrs: { type: "button" }, text: "Allocate" });
  const cancel = h("button", { class: "btn btn--quiet", attrs: { type: "button" }, text: "Cancel payment" });
  const actions = h("div", { class: "form__actions pay__actions" }, cancel, allocate, save, post);
  const error = h("p", { class: "form__error pay__error", attrs: { role: "alert" } });
  const root = h("div", { class: "pay pay--form panel", attrs: { "data-status": "new" } }, head, grid, h("h2", { class: "panel__title pay__sub", text: "Allocation" }), allocBox, error, actions);
  host.append(root);
  const party = mountPicker(partyHost, ctx, {
    kind: f.partyKey,
    label: dir === "in" ? "Customer" : "Supplier",
    required: true,
    onPick: () => onParty(),
  });
  const partyCode = (): string => party.get()?.code ?? "";

  const rows = new Map<string, AllocRow>();
  let current: Payment | null = null;
  const places = (): number => minorUnits(current && current.status !== "draft" ? current.currency : String(party.get()?.record.currency ?? current?.currency ?? ""));
  let seq = 0;
  let endBusy: (() => void) | null = null;
  let running = false;
  let waiting: URLSearchParams | null = null;
  let clean = "";
  let carry: { id: string; allocations: [string, string][] } | null = null;

  const busy = (on: boolean) => {
    if (on && !endBusy) endBusy = delayedIndicator(() => setAttr(root, "data-busy", "true"), () => setAttr(root, "data-busy", null));
    else if (!on && endBusy) {
      endBusy();
      endBusy = null;
    }
  };

  const fail = (e: unknown) => setText(error, e instanceof ApiError || e instanceof Error ? e.message : String(e));

  const entered = (): Map<string, number> => {
    const out = new Map<string, number>();
    for (const [id, r] of rows) {
      const raw = r.input.value.trim();
      const v = raw ? parseMoney(raw, places()) : 0;
      setAttr(r.input, "aria-invalid", v === null || v < 0 ? "true" : null);
      if (v !== null && v > 0) out.set(id, v);
    }
    return out;
  };

  const writeRemainder = () => {
    const typed = amount.value.trim() ? parseMoney(amount.value, places()) : 0;
    setAttr(amount, "aria-invalid", typed === null ? "true" : null);
    const amt = current && current.status !== "draft" ? current.amount : (typed ?? 0);
    const already = current && current.status !== "draft" ? current.allocated : 0;
    const left = remainder(amt, already, entered().values());
    setText(remainValue, money(left, places()));
    setAttr(remain, "data-tone", left < 0 ? "bad" : null);
  };

  const makeRow = (id: string): AllocRow => {
    const cell = (align?: string) => h("td", align ? { attrs: { "data-align": align } } : {});
    const r: AllocRow = {
      el: h("tr", { attrs: { "data-key": id } }),
      number: cell(),
      date: cell(),
      due: cell(),
      outstanding: cell("end"),
      done: cell("end"),
      input: h("input", { class: "input pay__num", attrs: { inputmode: "decimal", autocomplete: "off", "aria-label": "Amount to allocate" } }),
    };
    const inputCell = cell("end");
    inputCell.append(r.input);
    r.el.append(r.number, r.date, r.due, r.outstanding, r.done, inputCell);
    r.input.addEventListener("input", writeRemainder);
    return r;
  };

  const setAllocRows = (invoices: OpenInvoice[], p: Payment | null) => {
    const done = new Map<string, number>();
    const names = new Map<string, string>();
    for (const a of p?.allocations ?? []) {
      done.set(a.invoiceId, (done.get(a.invoiceId) ?? 0) + a.amount);
      names.set(a.invoiceId, a.invoiceNumber ?? a.invoiceId);
    }
    const list: OpenInvoice[] = [...invoices];
    for (const [id, amt] of done) {
      if (!invoices.some((i) => i.id === id)) list.push({ id, number: names.get(id) ?? id, date: "", dueDate: "", total: amt, outstanding: 0 });
    }
    list.sort((a, b) => a.number.localeCompare(b.number));
    const seen = new Set<string>();
    let at: ChildNode | null = body.firstChild;
    const editable = !p || p.status === "draft" || (p.status === "posted" && p.unallocated > 0);
    for (const inv of list) {
      seen.add(inv.id);
      let r = rows.get(inv.id);
      if (!r) {
        r = makeRow(inv.id);
        rows.set(inv.id, r);
      }
      setText(r.number, inv.number);
      setText(r.date, inv.date);
      setText(r.due, inv.dueDate);
      setText(r.outstanding, money(inv.outstanding, places()));
      setText(r.done, done.has(inv.id) ? money(done.get(inv.id) ?? 0, places()) : "");
      r.input.disabled = !editable || inv.outstanding <= 0;
      if (r.input.disabled && r.input.value) r.input.value = "";
      if (r.el === at) at = at.nextSibling;
      else body.insertBefore(r.el, at);
    }
    for (const [id, r] of rows) {
      if (seen.has(id)) continue;
      r.el.remove();
      rows.delete(id);
    }
    if (!list.length) allocEmpty.set(partyCode() ? "No open invoices" : "Nothing to allocate", partyCode() ? "This party has no open invoices to allocate against." : "Choose a party to see open invoices.");
    setAttr(allocBox, "data-empty", list.length ? null : "true");
    writeRemainder();
  };

  let loadSeq = 0;
  let loadedFor: string | null = null;
  const loadInvoices = async (p: Payment | null) => {
    const mine = ++loadSeq;
    const who = party.get();
    if (!who) {
      loadedFor = "";
      setAllocRows([], p);
      return;
    }
    try {
      const inv = await openInvoices(ctx.api, f, who.id);
      if (mine !== loadSeq) return;
      loadedFor = who.code;
      setAllocRows(inv, p);
    } catch (e) {
      if (mine === loadSeq) fail(e);
    }
  };

  let calmCancel = () => {};
  const setButtons = () => {
    calmCancel();
    const st = current?.status ?? "new";
    setAttr(root, "data-status", st);
    const draft = st === "new" || st === "draft";
    const canDraft = ctx.can(f.draftPerm);
    const canPost = ctx.can(f.postPerm);
    save.disabled = !draft || !canDraft;
    post.disabled = !draft || !canPost;
    allocate.disabled = st !== "posted" || !canPost || (current?.unallocated ?? 0) <= 0;
    cancel.disabled = st !== "posted" || !canPost;
    save.hidden = !canDraft;
    post.hidden = allocate.hidden = cancel.hidden = !canPost;
    party.setDisabled(!draft || !canDraft);
    for (const c of [date, amount, account, memo]) c.disabled = !draft || !canDraft;
    setText(number, current?.number ?? (current ? "Draft" : "New payment"));
    setText(status, st === "new" ? "" : st.charAt(0).toUpperCase() + st.slice(1));
    setAttr(status, "data-tone", statusTone(st));
    status.hidden = st === "new";
  };

  const fill = (p: Payment | null) => {
    current = p;
    date.value = p?.date ?? today();
    amount.value = p ? money(p.amount, minorUnits(p.currency)) : "";
    if (p?.account && ![...account.options].some((o) => o.value === p.account)) account.append(h("option", { attrs: { value: p.account }, text: p.account }));
    account.value = p?.account ?? "";
    memo.value = p?.memo ?? "";
    for (const r of rows.values()) r.input.value = "";
    setText(error, "");
    setButtons();
  };

  const draftBody = (): PaymentDraft | null => {
    const amt = parseMoney(amount.value, places());
    if (amt === null || amt <= 0) {
      setText(error, amt === null && amount.value.trim() ? `The amount cannot be read. Write it like ${moneySample(places())}.` : "Enter an amount greater than zero.");
      return null;
    }
    return { party: partyCode(), date: date.value, amount: amt, account: account.value, memo: memo.value.trim() };
  };

  const allocList = (): AllocationInput[] | null => {
    const out = [...entered()].map(([invoice, amt]) => ({ invoice, amount: amt }));
    const bad = [...rows.values()].find((r) => r.input.getAttribute("aria-invalid") === "true");
    if (!bad) return out;
    setText(error, `The amount to allocate to ${bad.number.textContent} cannot be read. Write it like ${moneySample(places())}. Nothing was posted.`);
    return null;
  };

  const run = async (step: () => Promise<string | null>) => {
    setText(error, "");
    busy(true);
    for (const b of [save, post, allocate, cancel]) b.disabled = true;
    running = true;
    try {
      const id = await step();
      if (id) {
        clean = signature();
        dismissToast("unsaved");
        if (waiting) return;
        if (current?.id === id) await open(id);
        else ctx.go(formId, { id });
      } else setButtons();
    } catch (e) {
      fail(e);
      setButtons();
    } finally {
      busy(false);
      running = false;
      const next = waiting;
      waiting = null;
      if (next) show(next);
    }
  };

  const saveDraft = async (): Promise<string | null> => {
    const d = draftBody();
    if (!d) return null;
    const at = seq;
    const was = current;
    const p = was ? await updatePayment(ctx.api, f, was.id, d) : await createPayment(ctx.api, f, d);
    if (at === seq) {
      current = p;
      clean = signature([]);
      if (!was && [hashFor(formId), hashFor(formId, { new: "1" })].includes(location.hash)) history.replaceState(history.state, "", hashFor(formId, { id: p.id }));
    }
    return p.id;
  };

  save.addEventListener("click", () =>
    void run(async () => {
      const id = await saveDraft();
      carry = id ? { id, allocations: allocTexts() } : null;
      return id;
    }),
  );
  post.addEventListener("click", () =>
    void run(async () => {
      const allocs = allocList();
      if (!allocs) return null;
      const id = await saveDraft();
      if (!id) return null;
      await postPayment(ctx.api, f, id, allocs);
      return id;
    }),
  );
  allocate.addEventListener("click", () =>
    void run(async () => {
      if (!current) return null;
      const allocs = allocList();
      if (!allocs) return null;
      if (!allocs.length) {
        setText(error, "Enter an amount against at least one invoice.");
        return null;
      }
      await allocatePayment(ctx.api, f, current.id, allocs);
      return current.id;
    }),
  );
  calmCancel = askTwice(cancel, cancel, "Cancel it?", () =>
    void run(async () => {
      if (!current) return null;
      await cancelPayment(ctx.api, f, current.id);
      return current.id;
    }),
  );
  amount.addEventListener("input", writeRemainder);
  function onParty(): void {
    if (loadedFor === partyCode()) return;
    for (const r of rows.values()) r.input.value = "";
    void loadInvoices(current);
  }

  const allocTexts = (): [string, string][] => [...rows].filter(([, r]) => r.input.value.trim()).map(([id, r]) => [id, r.input.value]);
  const signature = (allocations = allocTexts()) => JSON.stringify([party.get()?.id, date.value, amount.value, account.value, memo.value, allocations]);
  const dirty = () => clean !== "" && signature() !== clean;
  const unsaved = unsavedStates<PaymentState>(dirty);
  const wording = () => (!current ? `The payment you were writing is not saved` : current.status === "draft" ? "Your changes to the draft payment are not saved" : `The amounts you typed for payment ${current.number ?? ""} are not allocated`);

  const setAside = () => {
    if (!dirty()) return;
    const back: Record<string, string> = current ? { id: current.id } : { new: "1" };
    unsaved.put(current?.id ?? "", { status: current?.status ?? "", party: party.get(), date: date.value, amount: amount.value, account: account.value, memo: memo.value, allocations: allocTexts() });
    sayUnsaved(`${wording()}. ${current ? "They are" : "It is"} kept until this window closes.`, { label: "Go back to it", run: () => ctx.go(formId, back) });
  };

  const writeAllocations = (list: [string, string][]) => {
    for (const [id, text] of list) {
      const r = rows.get(id);
      if (r && !r.input.disabled) r.input.value = text;
    }
    writeRemainder();
  };

  const syncAccounts = async () => syncOptions(account, (await listAssetAccounts(ctx.api)).map((a) => ({ value: a.code, text: `${a.code} ${a.name}` })));

  const open = async (id: string | null) => {
    const mine = ++seq;
    busy(true);
    try {
      await syncAccounts().catch(fail);
      const p = id ? await getPayment(ctx.api, f, id) : null;
      const who = p ? await findById(ctx.api, f.partyKey, p.partyId) : null;
      if (mine !== seq) return;
      const moves = (p?.id ?? "") !== (current?.id ?? "");
      if (moves) setAside();
      party.set(who);
      fill(p);
      clean = signature();
      const s = moves ? unsaved.take(p?.id ?? "") : undefined;
      const back = s && s.status === (p?.status ?? "") ? s : undefined;
      if (back) {
        party.set(back.party);
        date.value = back.date;
        amount.value = back.amount;
        account.value = back.account;
        memo.value = back.memo;
      }
      await loadInvoices(p);
      if (mine !== seq) return;
      if (carry && carry.id === p?.id) {
        writeAllocations(carry.allocations);
        carry = null;
      }
      if (back) {
        writeAllocations(back.allocations);
        sayUnsaved(`${wording()}. ${p ? "They are" : "It is"} back as you left ${p ? "them" : "it"}.`, { label: p ? "Drop my changes" : "Start empty", run: () => void (current === p && open(id)) });
      } else if (s) sayUnsaved(`This payment is ${p?.status === "cancelled" ? "canceled" : (p?.status ?? "saved")} now, so your unsaved changes to it are gone.`);
    } catch (e) {
      if (mine === seq) fail(e);
    } finally {
      if (mine === seq) busy(false);
    }
  };

  const reload = () => {
    const was = current;
    if (!was || running) return;
    if (dirty()) {
      dismissToast("payment-changed");
      toast({ id: "payment-changed", tone: "info", message: "Something was changed elsewhere, and this payment has edits that are not saved. Save them, or drop them to see the change.", action: { label: "Drop my edits", run: () => void (current === was && open(was.id)) } });
      return;
    }
    void open(was.id);
  };

  function show(params: URLSearchParams): void {
    if (running) {
      waiting = params;
      return;
    }
    const id = params.get("id");
    if ((id ?? "") === (current?.id ?? "") && dirty()) return;
    void open(id);
  }

  return Object.assign(show, { refresh: reload });
}

function formView(dir: PayDir): ViewDef {
  let show: FormShow | null = null;
  return {
    id: dir === "in" ? "payment-in" : "payment-out",
    title: dir === "in" ? "Payment received" : "Payment made",
    group: dir === "in" ? "Selling" : "Buying",
    nav: false,
    mount(host, ctx) {
      show = mountForm(dir, host, ctx);
    },
    show(params) {
      show?.(params);
    },
    refresh() {
      show?.refresh();
    },
  };
}

function mountStock(kind: StockKind, host: HTMLElement, ctx: ViewContext): (params: URLSearchParams) => void {
  const perm = "stock.post";
  const number = h("span", { class: "pay__number" });
  const status = h("span", { class: "badge pay__badge", attrs: { "data-tone": "muted" } });
  const value = (label: string) => {
    const v = h("span", { class: "pay__value" });
    return { v, el: h("div", { class: "field pay__field" }, h("span", { class: "field__label", text: label }), v) };
  };
  const party = value(kind === "receipt" ? "Supplier" : "Customer");
  const date = value("Date");
  const warehouse = value("Warehouse");
  const memo = value("Memo");
  const root = h("div", { class: "pay pay--stock panel", attrs: { "data-status": "new" } });
  const tableHost = h("div", { class: "pay__table" });
  const post = h("button", { class: "btn btn--primary", attrs: { type: "button" }, text: "Post" });
  const cancel = h("button", { class: "btn btn--quiet pay__cancel", attrs: { type: "button" }, text: "Cancel" });
  const back = h("button", { class: "btn", attrs: { type: "button" }, text: kind === "receipt" ? "All receipts" : "All delivery notes" });
  const error = h("p", { class: "form__error pay__error", attrs: { role: "alert" } });
  root.append(
    h("div", { class: "pay__head" }, number, status),
    h("div", { class: "pay__grid" }, party.el, date.el, warehouse.el, memo.el),
    tableHost,
    error,
    h("div", { class: "form__actions pay__actions" }, back, cancel, post),
  );
  host.append(root);
  const table = mountTable<StockLine>(tableHost, {
    label: "Lines",
    columns: [
      { key: "line", label: "#", width: "var(--pay-col-line)", align: "end", text: (l) => String(l.lineNo) },
      { key: "item", label: "Item", width: "var(--pay-col-number)", text: (l) => l.item },
      { key: "description", label: "Description", width: "auto", text: (l) => l.description },
      { key: "qty", label: "Quantity", width: "var(--pay-col-money)", align: "end", text: (l) => qty(l.quantityMilli) },
      { key: "amount", label: kind === "receipt" ? "Amount" : "Value", width: "var(--pay-col-money)", align: "end", text: (l) => money(l.amount, minorUnits(current?.currency ?? "")) },
    ],
    rowKey: (l) => l.id,
    empty: "No lines.",
    foot: true,
  });
  const canPost = ctx.can(perm);
  post.hidden = cancel.hidden = !canPost;
  let current: StockDoc | null = null;
  let seq = 0;
  let calmCancel = () => {};
  const setButtons = () => {
    calmCancel();
    const st = current?.status ?? "";
    setAttr(root, "data-status", st || "new");
    post.disabled = st !== "draft" || !canPost;
    cancel.disabled = st !== "posted" || !canPost;
    setText(number, current ? current.number || "Draft" : "");
    setText(status, st.charAt(0).toUpperCase() + st.slice(1));
    setAttr(status, "data-tone", statusTone(st));
    status.hidden = !st;
  };
  const open = async (id: string | null) => {
    const mine = ++seq;
    setText(error, "");
    if (!id) {
      current = null;
      table.setRows([]);
      setButtons();
      setText(error, "No document named in the address.");
      return;
    }
    table.setBusy(true);
    try {
      const d = await getStockDoc(ctx.api, kind, id);
      if (mine !== seq) return;
      current = d;
      setText(party.v, d.party);
      setText(date.v, d.date);
      setText(warehouse.v, d.warehouse);
      setText(memo.v, d.memo);
      table.setRows(d.lines);
      table.setFoot({ description: `${d.lines.length} lines`, amount: money(d.total, minorUnits(d.currency)) });
      setButtons();
    } catch (e) {
      if (mine === seq) setText(error, e instanceof Error ? e.message : String(e));
    } finally {
      if (mine === seq) table.setBusy(false);
    }
  };
  const act = (action: "post" | "cancel") => async () => {
    if (!current) return;
    const id = current.id;
    post.disabled = cancel.disabled = true;
    setText(error, "");
    try {
      await stockAction(ctx.api, kind, id, action);
      await open(id);
    } catch (e) {
      setText(error, e instanceof Error ? e.message : String(e));
      setButtons();
    }
  };
  post.addEventListener("click", () => void act("post")());
  calmCancel = askTwice(cancel, cancel, "Cancel it?", () => void act("cancel")());
  back.addEventListener("click", () => ctx.go(kind === "receipt" ? "goods-receipts" : "delivery-notes"));
  return (params) => void open(params.get("id"));
}

function stockView(kind: StockKind): ViewDef {
  let show: ((p: URLSearchParams) => void) | null = null;
  return {
    id: kind === "receipt" ? "goods-receipt" : "delivery-note",
    title: kind === "receipt" ? "Goods receipt" : "Delivery note",
    group: kind === "receipt" ? "Buying" : "Stock",
    nav: false,
    mount(host, ctx) {
      show = mountStock(kind, host, ctx);
    },
    show(params) {
      show?.(params);
    },
  };
}

export const views: ViewDef[] = [
  listView("in"),
  listView("out"),
  formView("in"),
  formView("out"),
  stockView("delivery"),
  stockView("receipt"),
];
