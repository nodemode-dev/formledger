import { baseCurrency, boolValue, buildBody, CASH_CHOICES, cashAllowed, cashSummary, cell, depthOf, fieldText, itemStock, listAll, loadCashPreference, MASTERS, saveCashPreference, saveRow, title, type CashPreference, type Field, type Master, type Raw, type Row } from "../../engine/masters";
import { ApiError } from "../../engine/session";
import { h, setAttr, setText } from "../dom";
import type { IconName } from "../icons";
import { mountExport } from "../parts/exportbtn";
import { mountTable, type TableHandle } from "../parts/table";
import { toast } from "../toast";
import type { ViewContext, ViewDef } from "../views";

const ICONS: Record<string, IconName> = { customers: "user", suppliers: "user" };

function mountMaster(m: Master, host: HTMLElement, ctx: ViewContext): { show(): void; refresh(): void } {
  host.parentElement?.classList.add("page--fill");
  const root = h("div", { class: m.id === "accounts" ? "masters masters--tree" : "masters" });
  const listHost = h("div", { class: "masters__list" });
  root.append(listHost);

  const cashSelect = h("select", { class: "input cashrule__select", attrs: { id: "cashrule-select", "aria-describedby": "cashrule-line" } });
  for (const c of CASH_CHOICES) cashSelect.append(h("option", { text: c.label, attrs: { value: c.value } }));
  const cashLine = h("span", { class: "cashrule__line", attrs: { id: "cashrule-line", "aria-live": "polite" } });
  const cashControl = h("span", { class: "cashrule__control" }, h("label", { class: "cashrule__label", text: "Cash on Home counts:", attrs: { for: "cashrule-select" } }), cashSelect);
  const cashBar = h("div", { class: "cashrule" }, cashControl, cashLine);
  if (m.id === "accounts") listHost.append(cashBar);
  let cashReady = false;
  let cashShown: CashPreference = "auto";
  const refreshCash = () => {
    void cashSummary(ctx.api).then(
      (text) => setText(cashLine, text),
      () => setText(cashLine, ""),
    );
  };
  cashSelect.addEventListener("change", () => {
    const next = cashSelect.value as CashPreference;
    if (!cashReady) {
      cashSelect.value = cashShown;
      return;
    }
    cashReady = false;
    saveCashPreference(ctx.api, next).then(
      (saved) => {
        cashShown = saved;
        refreshCash();
      },
      (e: unknown) => {
        cashSelect.value = cashShown;
        toast({ id: "cash-rule", tone: "danger", message: e instanceof ApiError && e.status === 403 ? "Your role cannot change how cash is counted." : e instanceof ApiError ? e.message : "The cash setting could not be saved." });
      },
    ).finally(() => {
      cashReady = true;
    });
  });
  const loadCash = () => {
    setAttr(cashControl, "data-hidden", ctx.can("settings.manage") ? null : "true");
    void loadCashPreference(ctx.api).then(
      (p) => {
        cashShown = p;
        cashSelect.value = p;
        cashReady = true;
      },
      () => undefined,
    );
    refreshCash();
  };
  host.append(root);

  let depth = new Map<string, number>();
  const tree = m.id === "accounts";
  const table: TableHandle<Row> = mountTable<Row>(listHost, {
    label: m.title,
    columns: m.columns.map((c) => ({
      key: c.key,
      label: c.label,
      width: c.width,
      align: c.end ? "end" : "start",
      mono: c.mono === true,
      text: (r: Row) => cell(r, c.key),
      tone: (r: Row) => (!c.badge ? "" : c.key === "active" ? (r.active ? "ok" : "inactive") : cell(r, c.key) ? "inactive" : ""),
    })),
    rowKey: (r) => String(r.id),
    empty: { title: `No ${m.title.toLowerCase()} yet`, line: "Fill in the form at the right and press Save to add the first one." },
    grow: true,
    onOpen: (r) => fill(r),
  });

  const decorate = (tr: Element | null | undefined) => {
    if (!tree || !(tr instanceof HTMLElement)) return;
    const code = tr.firstElementChild?.textContent ?? "";
    const d = Math.min(depth.get(code) ?? 0, 4);
    setAttr(tr, "data-depth", d ? String(d) : null);
  };
  const rowEl = (id: string) => listHost.querySelector<HTMLElement>(`tr[data-key="${CSS.escape(id)}"]`);

  const heading = h("h2", { class: "masters__title" });
  const fieldsBox = h("div", { class: "masters__fields" });
  const error = h("p", { class: "form__error", attrs: { role: "alert" } });
  const save = h("button", { class: "btn btn--primary", text: "Save", attrs: { type: "button" } });
  const fresh = h("button", { class: "btn btn--quiet", text: "New", attrs: { type: "button", title: `Clear the form to add a new ${m.singular}` } });
  const panel = h(
    "section",
    { class: "panel masters__form", attrs: { "aria-label": `${m.title} form` } },
    heading,
    h("div", { class: "masters__scroll" }, fieldsBox, error),
    h("div", { class: "form__actions masters__actions" }, fresh, save),
  );
  root.append(panel);

  const inputs = new Map<string, { field: Field; input: HTMLInputElement | HTMLSelectElement; wrap: HTMLElement }>();
  for (const f of m.fields) {
    const boolean = f.kind === "bool";
    const id = `${m.id}-${f.key}`;
    let input: HTMLInputElement | HTMLSelectElement;
    if (f.kind === "select") {
      input = h("select", { class: "input", attrs: { id } });
      for (const o of f.options ?? []) input.append(h("option", { text: o, attrs: { value: o } }));
    } else {
      input = h("input", { class: boolean ? "" : "input", attrs: { id, type: boolean ? "checkbox" : "text", autocomplete: "off", spellcheck: "false" } });
    }
    if (f.required) setAttr(input, "aria-required", "true");
    const label = h("label", { class: "field__label", text: f.label, attrs: { for: id } });
    if (f.required) label.append(h("span", { class: "masters__req", text: " *", attrs: { "aria-hidden": "true" } }));
    const wrap = h("div", { class: boolean ? "masters__field masters__field--bool" : "field masters__field", attrs: { "data-span": String(f.span ?? 4) } }, ...(boolean ? [input, label] : [label, input]));
    inputs.set(f.key, { field: f, input, wrap });
    fieldsBox.append(wrap);
  }

  const cash = inputs.get("isCash");
  const syncCash = () => {
    if (!cash) return;
    const type = inputs.get("type")?.input.value ?? "";
    const group = inputs.get("isGroup")?.input;
    const show = cashAllowed(type, group instanceof HTMLInputElement && group.checked);
    const want = show ? "" : "hidden";
    if (cash.wrap.style.visibility !== want) cash.wrap.style.visibility = want;
    setAttr(cash.wrap, "aria-hidden", show ? null : "true");
  };
  inputs.get("type")?.input.addEventListener("change", syncCash);
  inputs.get("isGroup")?.input.addEventListener("change", syncCash);

  let current: Row | null = null;
  const currency = inputs.get("currency")?.input;
  let base = inputs.get("currency")?.field.fallback ?? "";
  const syncBase = () => {
    if (!currency) return;
    void baseCurrency(ctx.api).then(
      (code) => {
        if (!current && currency.value === base) currency.value = code;
        base = code;
      },
      () => undefined,
    );
  };
  const loadStock = (row: Row) =>
    void itemStock(ctx.api, String(row.id)).then(
      (stock) => {
        if (current !== row) return;
        current = { ...row, ...stock };
        for (const { field, input } of inputs.values()) {
          if (!field.late) continue;
          if (input instanceof HTMLInputElement && input.type === "checkbox") input.checked = boolValue(field, current);
          else input.value = fieldText(field, current);
          input.disabled = false;
        }
      },
      (e: unknown) => {
        if (current === row) setText(error, `The stock settings of this item could not be read: ${e instanceof Error ? e.message : String(e)}`);
      },
    );
  const fill = (row: Row | null) => {
    current = row;
    for (const { field, input } of inputs.values()) {
      if (input instanceof HTMLInputElement && input.type === "checkbox") {
        const on = boolValue(field, row);
        if (input.checked !== on) input.checked = on;
      } else if (input.value !== fieldText(field, row)) {
        input.value = fieldText(field, row);
      }
      const locked = Boolean(row) && (field.createOnly === true || (field.late === true && row?.[field.key] === undefined));
      if (input.disabled !== locked) input.disabled = locked;
    }
    if (row && m.id === "items" && row.stocked === undefined) loadStock(row);
    if (!row && currency) currency.value = base;
    syncCash();
    setText(heading, title(m, row));
    setText(error, "");
    for (const tr of listHost.querySelectorAll<HTMLElement>("tr[data-selected]")) {
      if (!row || tr.dataset.key !== String(row.id)) setAttr(tr, "data-selected", null);
    }
    if (row) {
      const tr = rowEl(String(row.id));
      if (tr) setAttr(tr, "data-selected", "true");
    }
  };
  fresh.addEventListener("click", () => fill(null));
  fill(null);

  const WRITE: Record<string, string> = { customers: "sales.draft", suppliers: "purchase.draft", items: "sales.post", "tax-rates": "sales.post", warehouses: "stock.post", accounts: "ledger.post" };
  const allowed = () => ctx.can(WRITE[m.id] ?? "");
  const gate = () => {
    const ok = allowed();
    if (save.disabled === ok) save.disabled = !ok;
    if (fresh.disabled === ok) fresh.disabled = !ok;
  };

  const place = (row: Row) => {
    const tr = listHost.querySelector<HTMLElement>(`tr[data-key="${CSS.escape(String(row.id))}"]`);
    const body = tr?.parentElement;
    if (!tr || !body) return;
    const code = String(row.code ?? "");
    for (const other of body.children) {
      if (other === tr) return;
      const text = other.firstElementChild?.textContent ?? "";
      if (text.localeCompare(code, undefined, { numeric: true }) > 0) {
        body.insertBefore(tr, other);
        return;
      }
    }
  };

  let saving = false;
  const submit = async () => {
    if (saving || !allowed()) return;
    const raw: Raw = {};
    for (const { field, input } of inputs.values()) {
      raw[field.key] = input instanceof HTMLInputElement && input.type === "checkbox" ? input.checked : input.value;
    }
    const built = buildBody(m, raw, current);
    if ("error" in built) {
      setText(error, built.error);
      return;
    }
    saving = true;
    save.disabled = true;
    setText(error, "");
    try {
      const isNew = !current;
      const { row, error: rest } = await saveRow(ctx.api, m, current, built.body, raw);
      if (tree && isNew) depth.set(String(row.code ?? ""), row.parentCode ? (depth.get(String(row.parentCode)) ?? 0) + 1 : 0);
      table.patchRow(row);
      decorate(rowEl(String(row.id)));
      if (isNew) place(row);
      fill(row);
      setText(error, rest);
      if (tree) refreshCash();
    } catch (e) {
      setText(error, e instanceof ApiError ? e.message : "The change could not be saved.");
    } finally {
      saving = false;
      gate();
    }
  };
  save.addEventListener("click", () => void submit());
  fieldsBox.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && e.target instanceof HTMLInputElement && e.target.type === "text") {
      e.preventDefault();
      void submit();
    }
  });

  let loaded = false;
  const load = async () => {
    table.setBusy(true);
    try {
      const rows = await listAll(ctx.api, m);
      if (tree) depth = depthOf(rows);
      table.setRows(rows);
      for (const tr of listHost.querySelectorAll("tbody tr[data-key]")) decorate(tr);
      table.setError("");
      loaded = true;
    } catch (e) {
      table.setError(e instanceof ApiError ? e.message : "The list could not be read.");
    } finally {
      table.setBusy(false);
    }
  };

  return {
    show() {
      gate();
      syncBase();
      if (loaded) return;
      void load();
      if (tree) loadCash();
    },
    refresh() {
      void load();
      if (tree) loadCash();
    },
  };
}

export const views: ViewDef[] = MASTERS.map((m) => {
  let mounted: { show(): void; refresh(): void } | null = null;
  return {
    id: m.id,
    title: m.title,
    group: "Setup",
    nav: true,
    icon: ICONS[m.id] ?? "logo",
    mount(host, ctx, actions) {
      mountExport(actions, { name: m.id, can: () => ctx.can("reports.read") });
      mounted = mountMaster(m, host, ctx);
    },
    show() {
      mounted?.show();
    },
    refresh() {
      mounted?.refresh();
    },
  };
});
