import {
  SPECS,
  actionState,
  amendDoc,
  cancelDoc,
  confirmDoc,
  confirmLabel,
  kindLabel,
  loadDoc,
  makeNext,
  saveDraft,
  statusLabel,
  type Doc,
  type Draft,
  type Family,
  type FamilySpec,
} from "../../engine/docform";
import { loadCompany } from "../../engine/company";
import { today } from "../../engine/format";
import { lookup, type LookupEntry, type LookupKind } from "../../engine/lookups";
import { createTemplate, printUrl, templateKind, termsFrom, useTemplate, type TemplateLine } from "../../engine/templates";
import { delayedIndicator, h, setAttr, setText } from "../dom";
import { dismissToast, toast } from "../toast";
import { deliverFile } from "../save-file";
import { askTwice } from "../parts/ask-twice";
import { mountLineGrid, type GridLine, type GridRowState, type GridTotals, type LineGridHandle } from "../parts/linegrid";
import { mountPicker, type Picked, type PickerHandle } from "../parts/picker";
import { sayUnsaved, unsavedStates } from "../parts/unsaved";
import type { ViewContext, ViewDef } from "../views";

const SVG = "http://www.w3.org/2000/svg";

function glyph(d: string): SVGSVGElement {
  const svg = document.createElementNS(SVG, "svg");
  svg.setAttribute("viewBox", "0 0 16 16");
  svg.setAttribute("width", "16");
  svg.setAttribute("height", "16");
  svg.setAttribute("fill", "none");
  svg.setAttribute("stroke", "currentColor");
  svg.setAttribute("stroke-width", "1.5");
  svg.setAttribute("stroke-linecap", "round");
  svg.setAttribute("stroke-linejoin", "round");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(SVG, "path");
  path.setAttribute("d", d);
  svg.append(path);
  return svg;
}

const GLYPHS = {
  save: "M3 2.5h8l2.5 2.5v8.5h-10.5z M5.5 2.5v3.5h5v-3.5 M5 13.5v-4h6v4",
  confirm: "M3 8.5l3 3 7-7",
  cancel: "M4 4l8 8 M12 4l-8 8",
  amend: "M10.5 2.5l3 3-8 8h-3v-3z",
  make: "M3 8h9 M9 4.5l3.5 3.5-3.5 3.5",
  print: "M4.5 6V2.5h7V6 M4.5 11.5h-2v-5.5h11v5.5h-2 M4.5 9.5h7v4h-7z",
  template: "M2.5 2.5h11v11h-11z M2.5 6h11 M6 6v7.5",
};

const TONES: Record<string, string> = { draft: "muted", confirmed: "info", open: "info", posted: "ok", paid: "ok", cancelled: "bad" };

function button(label: string, d: string, primary = false): HTMLButtonElement {
  const b = h("button", { class: primary ? "btn btn--primary df-btn" : "btn df-btn", attrs: { type: "button" } });
  b.append(glyph(d), h("span", { class: "df-btn__label", text: label }));
  b.disabled = true;
  return b;
}

function field(label: string, control: HTMLElement): HTMLElement {
  return h("label", { class: "field df-field" }, h("span", { class: "field__label", text: label }), control);
}

function sameLines(a: GridLine[], b: GridLine[]): boolean {
  if (a.length !== b.length) return false;
  return a.every((l, i) => {
    const o = b[i];
    if (!o) return false;
    return l.itemId === o.itemId && l.description === o.description && l.qtyMilli === o.qtyMilli && l.unitPrice === o.unitPrice && l.taxRateId === o.taxRateId && (l.account ?? "") === (o.account ?? "") && !l.priceOpen === !o.priceOpen;
  });
}

function linesOf(d: Doc): GridLine[] {
  return d.lines.map((l) => ({ itemId: l.itemId, description: l.description, qtyMilli: l.quantityMilli, unitPrice: l.unitPrice, taxRateId: l.taxRateId, account: l.account }));
}

function emptyTotals(): GridTotals {
  return { lines: [], subtotal: 0, tax: 0, total: 0 };
}

type FormShow = ((params: URLSearchParams) => void) & { refresh(): void };

interface FormState {
  base: string;
  date: string;
  due: string;
  reference: string;
  memo: string;
  party: Picked | null;
  warehouse: Picked | null;
  currency: string;
  rows: GridRowState[];
}

function mountForm(spec: FamilySpec, host: HTMLElement, ctx: ViewContext, headActions: HTMLElement): FormShow {
  const firstKind = spec.kinds[0]?.id ?? "order";
  let doc: Doc | null = null;
  let newKind = firstKind;
  let fromTpl = "";
  let clean = "";
  let waiting: URLSearchParams | null = null;
  let loadSeq = 0;
  const accountNames = new Map<string, string>();
  let defaultCode = spec.family === "sales" ? "4100" : "5100";
  let defaultAccount = "";

  const root = h("div", { class: "df", attrs: { "data-family": spec.family } });

  const kindSelect = h("select", { class: "input df-kind", attrs: { "aria-label": "Kind" } });
  for (const k of spec.kinds) kindSelect.append(h("option", { attrs: { value: k.id }, text: k.label }));
  const shellTitle = host.closest(".page")?.querySelector<HTMLElement>(".page__title") ?? null;
  const numberText = shellTitle ?? h("h2", { class: "df-number", text: "New draft" });
  numberText.classList.add("df-number");
  const statusText = h("span", { class: "badge df-status", attrs: { "data-status": "draft", "data-tone": "muted" }, text: "Draft" });
  const busyText = h("span", { class: "df-busy", attrs: { "aria-live": "polite" }, text: "Working" });
  const title = h("div", { class: "df-title" }, statusText, busyText);
  if (shellTitle) shellTitle.after(title);
  else title.prepend(numberText);
  const tplBtn = h("button", { class: "btn btn--quiet df-head-btn df-tpl__open", attrs: { type: "button", title: "Save these lines and this header as a reusable template" } });
  tplBtn.append(glyph(GLYPHS.template), h("span", { text: "Save as template..." }));
  const tplName = h("input", { class: "input df-tpl__name", attrs: { type: "text", maxlength: "120", autocomplete: "off", "aria-label": "Template name", placeholder: "Template name" } });
  const tplSave = h("button", { class: "btn btn--primary df-tpl__save", attrs: { type: "button" }, text: "Save" });
  const tplForm = h("span", { class: "df-tpl__form", attrs: { hidden: "" } }, tplName, tplSave);
  const tplBox = h("span", { class: "df-tpl" }, tplBtn, tplForm);
  const printBtn = h("button", { class: "btn btn--quiet df-head-btn df-print", attrs: { type: "button", title: "Download this document as a PDF" } });
  printBtn.append(glyph(GLYPHS.print), h("span", { text: "Print" }));
  headActions.append(tplBox, printBtn, kindSelect);

  const partyHost = h("div", { class: "df-picker" });
  const dateInput = h("input", { class: "input", attrs: { type: "date", required: "" } });
  const dueInput = h("input", { class: "input", attrs: { type: "date" } });
  const refInput = h("input", { class: "input", attrs: { type: "text", maxlength: "120", autocomplete: "off" } });
  const warehouseHost = h("div", { class: "df-picker" });
  const memoInput = h("input", { class: "input", attrs: { type: "text", maxlength: "500", autocomplete: "off" } });
  const fields = h(
    "div",
    { class: spec.hasReference ? "df-fields df-fields--ref" : "df-fields" },
    h("div", { class: "field df-field df-field--party" }, partyHost),
    field("Date", dateInput),
    field("Due date", dueInput),
    ...(spec.hasReference ? [field("Supplier reference", refInput)] : []),
    h("div", { class: "field df-field" }, warehouseHost),
    h("label", { class: "field df-field df-field--notes" }, h("span", { class: "field__label", text: "Notes" }), memoInput),
  );

  const gridHost = h("div", { class: "df-lines" });
  const errorLine = h("p", { class: "df-error", attrs: { role: "alert" } });

  const saveBtn = button("Save draft", GLYPHS.save);
  const confirmBtn = button("Confirm", GLYPHS.confirm, true);
  const cancelBtn = button("Cancel document", GLYPHS.cancel);
  const amendBtn = button("Amend", GLYPHS.amend);
  saveBtn.classList.add("df-btn--save");
  saveBtn.title = "Save draft";
  cancelBtn.classList.add("df-btn--cancel");
  cancelBtn.title = "Cancel document";
  amendBtn.classList.add("df-btn--amend");
  amendBtn.title = "Amend";
  const makeBtns = new Map(spec.makes.map((m) => [m.key, button(m.label, GLYPHS.make)]));
  const actions = h("div", { class: "df-actions" }, saveBtn, confirmBtn, cancelBtn, amendBtn, h("span", { class: "df-actions__gap" }), ...makeBtns.values());

  root.append(fields, gridHost, errorLine, actions);
  host.append(root);

  const party = mountPicker(partyHost, ctx, { kind: spec.partyKind, label: spec.partyLabel, required: true, onPick: () => partyPicked() });
  const warehouse: PickerHandle = mountPicker(warehouseHost, ctx, { kind: "warehouse", label: "Warehouse", onPick: () => refresh() });
  const grid: LineGridHandle = mountLineGrid(gridHost, ctx, { family: spec.family, currency: "", readOnly: false, onChange: () => undefined, accountFor: (l) => (l.account ? (accountNames.get(l.account) ?? l.account) : defaultAccount) });
  const nameAccounts = () =>
    void Promise.all([lookup(ctx.api, "account"), loadCompany(ctx.api).catch(() => null)])
      .then(([list, company]) => {
        defaultCode = company?.[spec.family === "sales" ? "incomeAccount" : "expenseAccount"] || defaultCode;
        for (const e of list) accountNames.set(e.code, `${e.code} ${e.name}`);
        const a = list.find((e) => e.code === defaultCode && e.active);
        defaultAccount = a ? `${a.code} ${a.name}` : "";
        grid.refreshHints();
      })
      .catch(() => undefined);

  const setError = (message: string) => setText(errorLine, message);

  const setValue = (input: HTMLInputElement | HTMLSelectElement, value: string) => {
    if (input.value !== value) input.value = value;
  };

  const setDenied = (b: HTMLButtonElement, denied: boolean) => {
    b.classList.toggle("is-denied", denied);
    setAttr(b, "aria-hidden", denied ? "true" : null);
  };

  let calmCancel = () => {};
  const refresh = () => {
    calmCancel();
    const state = actionState(spec, doc, ctx.can, warehouse.get()?.id ?? "", newKind);
    const kind = doc?.kind ?? newKind;
    const postAction = kind === "invoice" ? spec.postAction : spec.draftAction;
    saveBtn.disabled = !state.save;
    confirmBtn.disabled = !state.confirm;
    cancelBtn.disabled = !state.cancel;
    amendBtn.disabled = !state.amend;
    setDenied(saveBtn, !ctx.can(spec.draftAction));
    setDenied(amendBtn, !ctx.can(spec.draftAction));
    setDenied(confirmBtn, !ctx.can(postAction));
    setDenied(cancelBtn, !ctx.can(postAction));
    setText(confirmBtn.querySelector(".df-btn__label") as HTMLElement, confirmLabel(kind));
    for (const m of spec.makes) {
      const b = makeBtns.get(m.key) as HTMLButtonElement;
      b.disabled = !state.makes[m.key];
      setDenied(b, !ctx.can(m.action) || !spec.kinds.some((k) => k.id === m.from));
    }
    const editable = !doc || doc.status === "draft";
    kindSelect.disabled = !!doc;
    for (const input of [dateInput, dueInput, refInput, memoInput]) input.readOnly = !editable;
    party.setDisabled(!editable);
    warehouse.setDisabled(!editable && spec.family === "purchase");
    setText(numberText, `${kindLabel(spec, kind)} ${doc ? doc.number || "draft" : "new"}`);
    const status = doc?.status ?? "draft";
    setAttr(statusText, "data-status", status);
    setAttr(statusText, "data-tone", TONES[status] ?? "muted");
    setText(statusText, statusLabel(kind, status));
    setAttr(root, "data-readonly", editable ? null : "");
    printBtn.classList.toggle("is-off", !doc);
    printBtn.disabled = !doc;
    tplBox.classList.toggle("is-off", !ctx.can(spec.draftAction));
  };

  function partyPicked(): void {
    const code = party.get()?.record.currency;
    if (typeof code === "string" && code) grid.setCurrency(code);
    refresh();
  }

  const writeTotals = (d: Doc) => {
    grid.setTotals({
      lines: d.lines.map((l) => ({ subtotal: l.lineSubtotal, tax: l.lineTax, total: l.lineTotal })),
      subtotal: d.subtotal,
      tax: d.taxTotal,
      total: d.total,
    });
  };

  const typed = () => JSON.stringify([dateInput.value, dueInput.value, refInput.value, memoInput.value, grid.state().map((r) => [r.line, r.qty, r.price])]);
  const signature = (text = typed()) => JSON.stringify([text, party.get()?.id, spec.family === "purchase" && warehouse.get()?.id]);
  const dirty = () => (!doc || doc.status === "draft") && signature() !== clean;
  const unsaved = unsavedStates<FormState>(dirty);
  const slot = () => doc?.id ?? (fromTpl ? `template:${fromTpl}` : `new:${newKind}`);
  const wording = () => (doc ? `Your changes to the ${kindLabel(spec, doc.kind).toLowerCase()} draft are not saved` : `The ${kindLabel(spec, newKind).toLowerCase()} you were writing is not saved`);

  const setAside = () => {
    if (!dirty()) return;
    const back: Record<string, string> = doc ? { id: doc.id } : fromTpl ? { template: fromTpl } : { kind: newKind };
    unsaved.put(slot(), { base: JSON.stringify(doc), date: dateInput.value, due: dueInput.value, reference: refInput.value, memo: memoInput.value, party: party.get(), warehouse: warehouse.get(), currency: grid.currency(), rows: grid.state() });
    sayUnsaved(`${wording()}. ${doc ? "They are" : "It is"} kept until this window closes.`, { label: "Go back to it", run: () => ctx.go(spec.view, back) });
  };

  const bringBack = (drop: () => void) => {
    const s = unsaved.take(slot());
    if (!s) return;
    if (doc && doc.status !== "draft") {
      sayUnsaved(`This document is ${statusLabel(doc.kind, doc.status).toLowerCase()} now, so your unsaved changes to it are gone.`);
      return;
    }
    const moved = s.base !== JSON.stringify(doc);
    setValue(dateInput, s.date);
    setValue(dueInput, s.due);
    setValue(refInput, s.reference);
    setValue(memoInput, s.memo);
    party.set(s.party);
    if (s.warehouse || spec.family === "purchase") warehouse.set(s.warehouse);
    grid.restore(s.rows, s.currency);
    refresh();
    sayUnsaved(moved ? "Your unsaved changes are back, but this draft was changed elsewhere since. Saving replaces that change." : `${wording()}. ${doc ? "They are" : "It is"} back as you left ${doc ? "them" : "it"}.`, { label: doc ? "Drop my changes" : "Start empty", run: drop });
  };

  const fill = async (d: Doc) => {
    doc = d;
    fromTpl = "";
    setValue(kindSelect, d.kind);
    setValue(dateInput, d.date);
    setValue(dueInput, d.dueDate);
    setValue(refInput, d.reference);
    setValue(memoInput, d.memo);
    const lines = linesOf(d);
    if (grid.currency() !== d.currency || grid.flagUnread().length || !sameLines(grid.getLines(), lines)) grid.setLines(lines, d.currency);
    writeTotals(d);
    grid.setReadOnly(d.status !== "draft");
    refresh();
    const text = typed();
    clean = signature(text);
    await Promise.all([
      party.get()?.id === d.partyId ? Promise.resolve() : party.setById(d.partyId),
      (spec.family === "sales" && !d.warehouseId) || warehouse.get()?.id === d.warehouseId ? Promise.resolve() : warehouse.setById(d.warehouseId),
    ]);
    refresh();
    clean = signature(text);
  };

  const reset = (kind: string) => {
    doc = null;
    fromTpl = "";
    newKind = spec.kinds.some((k) => k.id === kind) ? kind : firstKind;
    setValue(kindSelect, newKind);
    setValue(dateInput, today());
    setValue(dueInput, "");
    setValue(refInput, "");
    setValue(memoInput, "");
    party.set(null);
    warehouse.set(null);
    grid.setLines([], "");
    grid.setTotals(emptyTotals());
    grid.setReadOnly(false);
    setError("");
    refresh();
    clean = signature();
  };

  const draft = (): Draft => ({
    kind: doc?.kind ?? newKind,
    date: dateInput.value,
    dueDate: dueInput.value,
    partyId: party.get()?.id ?? "",
    warehouseId: warehouse.get()?.id ?? "",
    reference: refInput.value,
    memo: memoInput.value,
    lines: grid.getLines().map((l) => ({ ...l, unitPrice: l.itemId && l.priceOpen ? undefined : l.unitPrice })),
  });

  let running = false;
  const run = async (work: () => Promise<void>) => {
    if (running) return;
    running = true;
    setError("");
    root.setAttribute("aria-busy", "true");
    const done = delayedIndicator(
      () => busyText.classList.add("is-on"),
      () => busyText.classList.remove("is-on"),
    );
    try {
      await work();
    } catch (e) {
      const message = e instanceof Error ? e.message : String(e);
      const at = /^line (\d+) (.+)$/.exec(message);
      if (at) grid.setLineError(Number(at[1]) - 1, `This line ${at[2]}`);
      setError(message);
    } finally {
      done();
      root.removeAttribute("aria-busy");
      running = false;
      const next = waiting;
      waiting = null;
      if (next) show(next);
    }
  };

  const unreadLines = (): string => {
    const bad = grid.flagUnread();
    return bad.length ? `${bad.length === 1 ? "Line" : "Lines"} ${bad.join(", ")} ${bad.length === 1 ? "has" : "have"} a quantity or price that cannot be read.` : "";
  };

  const save = async (): Promise<Doc> => {
    const wasNew = !doc;
    const missing = grid.flagMissing();
    if (missing.length) throw new Error(`${missing.length === 1 ? "Line" : "Lines"} ${missing.join(", ")} ${missing.length === 1 ? "needs" : "need"} an item. Pick an item or remove the line.`);
    const unread = unreadLines();
    if (unread) throw new Error(`${unread} Nothing was saved.`);
    const saved = await saveDraft(ctx.api, spec, doc?.id ?? null, draft());
    dismissToast("unsaved");
    await fill(saved);
    if (wasNew && !waiting) ctx.go(spec.view, { id: saved.id });
    return saved;
  };

  const storedAsShown = async (): Promise<Doc | null> => {
    const was = doc;
    if (!was || dirty()) return null;
    const now = await loadDoc(ctx.api, spec, was.id);
    return JSON.stringify(now) === JSON.stringify(was) ? now : null;
  };

  saveBtn.addEventListener("click", () => run(async () => void (await save())));
  confirmBtn.addEventListener("click", () =>
    run(async () => {
      const saved = (await storedAsShown()) ?? (await save());
      await fill(await confirmDoc(ctx.api, spec, saved));
    }),
  );
  calmCancel = askTwice(cancelBtn, cancelBtn.querySelector(".df-btn__label") as HTMLElement, "Cancel it?", () =>
    void run(async () => {
      if (doc) await fill(await cancelDoc(ctx.api, spec, doc));
    }),
  );
  amendBtn.addEventListener("click", () =>
    run(async () => {
      if (doc) ctx.go(spec.view, { id: await amendDoc(ctx.api, spec, doc) });
    }),
  );
  for (const m of spec.makes) {
    (makeBtns.get(m.key) as HTMLButtonElement).addEventListener("click", () =>
      run(async () => {
        if (doc) ctx.go(m.target, { id: await makeNext(ctx.api, spec, doc, m, warehouse.get()?.id ?? "") });
      }),
    );
  }
  const closeTpl = () => {
    tplForm.hidden = true;
    tplBtn.hidden = false;
    tplName.value = "";
  };
  tplBtn.addEventListener("click", () => {
    tplBtn.hidden = true;
    tplForm.hidden = false;
    tplName.focus();
  });
  const saveTpl = async () => {
    const name = tplName.value.trim();
    if (!name) {
      tplName.focus();
      return;
    }
    const unread = unreadLines();
    if (unread) {
      toast({ id: "template", tone: "danger", message: `${unread} The template was not saved.` });
      return;
    }
    const d = draft();
    tplSave.disabled = true;
    try {
      const items = d.lines.some((l) => l.itemId && l.account) ? await lookup(ctx.api, "item") : [];
      const usual = (itemId: string) => (spec.family === "sales" ? items.find((e) => e.id === itemId)?.record.incomeAccount : defaultCode);
      const lines: TemplateLine[] = d.lines
        .filter((l) => l.itemId || l.description.trim() || l.qtyMilli || l.unitPrice)
        .map((l) => ({ item: l.itemId || undefined, description: l.description, quantityMilli: l.qtyMilli, unitPrice: l.unitPrice ?? 0, currentPrice: false, taxRate: l.taxRateId || undefined, account: l.itemId && l.account === usual(l.itemId) ? undefined : l.account || undefined }));
      await createTemplate(ctx.api, {
        kind: templateKind(spec.family, d.kind),
        name,
        description: "",
        category: "",
        party: d.partyId,
        currency: grid.currency(),
        termsDays: termsFrom(d.date, d.dueDate),
        notes: d.memo,
        lines,
      });
      closeTpl();
      toast({ id: "template", tone: "success", message: `Saved the template "${name}".` });
    } catch (e) {
      toast({ id: "template", tone: "danger", message: e instanceof Error ? e.message : String(e) });
    } finally {
      tplSave.disabled = false;
    }
  };
  tplSave.addEventListener("click", () => void saveTpl());
  tplName.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      void saveTpl();
    } else if (e.key === "Escape") {
      e.preventDefault();
      closeTpl();
      tplBtn.focus();
    }
  });
  let printing = false;
  printBtn.addEventListener("click", async () => {
    if (!doc || printing) return;
    printing = true;
    printBtn.disabled = true;
    try {
      const res = await fetch(printUrl(spec.family, doc.kind, doc.number || doc.id), { credentials: "same-origin", cache: "no-store" }).catch(() => null);
      if (!res || !res.ok) {
        const data = res ? ((await res.json().catch(() => null)) as { error?: { message?: string } } | null) : null;
        const msg = !res ? "The server does not answer. Try again in a moment." : res.status === 403 ? "Your role cannot print this document." : (data?.error?.message ?? `The server answered ${res.status}.`);
        toast({ id: "print", tone: "danger", message: `Print failed: ${msg}` });
        return;
      }
      const m = /filename="([^"]+)"/.exec(res.headers.get("content-disposition") ?? "");
      await deliverFile(await res.blob(), m?.[1] ?? `${doc.number || doc.kind}.pdf`);
      if (res.headers.get("x-formledger-company") === "missing") toast({ id: "print", tone: "info", durationMs: 12000, message: "This page names no company, because none is set. The owner sets the name in Preferences, Company." });
    } finally {
      printing = false;
      printBtn.disabled = !doc;
    }
  });
  const fromTemplate = (id: string, again = true) => {
    const seq = ++loadSeq;
    void run(async () => {
      const used = await useTemplate(ctx.api, id);
      if (seq !== loadSeq) return;
      setAside();
      reset(used.kind);
      fromTpl = id;
      for (const l of used.lines) if (l.account && l.accountName) accountNames.set(l.account, `${l.account} ${l.accountName}`);
      setValue(dateInput, used.date || today());
      setValue(dueInput, used.dueDate ?? "");
      setValue(memoInput, used.memo ?? "");
      const entryOf = async (kind: LookupKind, code: string | undefined): Promise<LookupEntry | undefined> => {
        if (!code) return undefined;
        const list = await lookup(ctx.api, kind);
        return list.find((e) => e.code === code) ?? list.find((e) => e.id === code);
      };
      const lines = await Promise.all(
        used.lines.map(async (l): Promise<GridLine> => {
          const item = await entryOf("item", l.item);
          const priced = spec.family === "sales" && item ? { price: l.unitPrice, currency: used.currency || String(item.record.currency ?? "") } : undefined;
          return { itemId: item?.id ?? "", description: l.description, qtyMilli: l.quantityMilli, unitPrice: l.unitPrice, taxRateId: (await entryOf("tax-rate", l.taxRate))?.id ?? "", account: l.account, priceOpen: spec.family === "purchase" && !!item && !l.unitPrice, list: priced };
        }),
      );
      const partyId = (await entryOf(spec.partyKind, spec.family === "sales" ? used.customer : used.supplier))?.id;
      if (seq !== loadSeq) return;
      grid.setLines(lines, used.currency ?? "");
      if (!grid.currency()) grid.setCurrency(lines.find((l) => l.list)?.list?.currency ?? "");
      if (partyId) await party.setById(partyId);
      partyPicked();
      clean = signature();
      if (!again) return;
      bringBack(() => {
        if (doc) return;
        reset(newKind);
        fromTemplate(id, false);
      });
    });
  };

  kindSelect.addEventListener("change", () => {
    if (doc) return;
    newKind = kindSelect.value;
    refresh();
  });
  root.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") {
      e.preventDefault();
      if (!saveBtn.disabled) saveBtn.click();
    }
  });

  reset(newKind);

  const reload = () => {
    const was = doc;
    if (!was || running) return;
    const seq = ++loadSeq;
    void loadDoc(ctx.api, spec, was.id)
      .then(async (d) => {
        if (seq !== loadSeq || doc !== was) return;
        if (dirty()) {
          dismissToast("doc-changed");
          toast({ id: "doc-changed", tone: "info", message: "This document was changed elsewhere. Save your edits, or drop them to see the change.", action: { label: "Drop my edits", run: () => void (doc === was && fill(d)) } });
          return;
        }
        await fill(d);
      })
      .catch(() => undefined);
  };

  const show = (params: URLSearchParams) => {
    nameAccounts();
    if (running) {
      waiting = params;
      return;
    }
    const id = params.get("id");
    const tpl = params.get("template");
    const asked = params.get("kind");
    const kind = spec.kinds.some((k) => k.id === asked) ? String(asked) : firstKind;
    if (slot() === (id || (tpl ? `template:${tpl}` : `new:${kind}`))) return;
    if (!id && tpl) {
      fromTemplate(tpl);
      return;
    }
    if (!id) {
      setAside();
      reset(kind);
      bringBack(() => void (doc || reset(kind)));
      return;
    }
    const seq = ++loadSeq;
    void run(async () => {
      const d = await loadDoc(ctx.api, spec, id);
      if (seq !== loadSeq) return;
      setAside();
      await fill(d);
      bringBack(() => void (doc === d && fill(d)));
    });
  };
  return Object.assign(show, { refresh: reload });
}

function formView(family: Family): ViewDef {
  const spec = SPECS[family];
  let show: FormShow | null = null;
  return {
    id: spec.view,
    title: spec.title,
    group: family === "sales" ? "Selling" : "Buying",
    nav: false,
    mount(host, ctx, actions) {
      show = mountForm(spec, host, ctx, actions);
    },
    show(params) {
      show?.(params);
    },
    refresh() {
      show?.refresh();
    },
  };
}

export const views: ViewDef[] = [formView("sales"), formView("purchase")];
