import { boolValue, buildBody, cell, create, fieldText, listAll, MASTERS, update, type Field, type Master, type Raw, type Row } from "../../engine/masters";
import { ApiError } from "../../engine/session";
import { h, setAttr, setText } from "../dom";
import type { IconName } from "../icons";
import { mountTable, type TableHandle } from "../parts/table";
import type { ViewContext, ViewDef } from "../views";

const ICONS: Record<string, IconName> = { customers: "user", suppliers: "user" };

function mountMaster(m: Master, host: HTMLElement, ctx: ViewContext): { show(): void } {
  const root = h("div", { class: "masters" });
  const listHost = h("div", { class: "masters__list" });
  root.append(listHost);
  host.append(root);

  const table: TableHandle<Row> = mountTable<Row>(listHost, {
    label: m.title,
    columns: m.columns.map((c) => ({ key: c.key, label: c.label, width: c.width, align: c.end ? "end" : "start", text: (r: Row) => cell(r, c.key) })),
    rowKey: (r) => String(r.id),
    empty: `No ${m.title.toLowerCase()} yet.`,
    onOpen: (r) => fill(r),
  });

  const mode = h("p", { class: "masters__mode" });
  const fieldsBox = h("div", { class: "masters__fields" });
  const error = h("p", { class: "form__error", attrs: { role: "alert" } });
  const save = h("button", { class: "btn btn--primary", text: "Save", attrs: { type: "button" } });
  const fresh = h("button", { class: "btn", text: "New", attrs: { type: "button" } });
  const panel = h(
    "div",
    { class: "panel masters__form" },
    mode,
    fieldsBox,
    error,
    h("div", { class: "masters__actions" }, h("span"), h("span", {}, fresh, " ", save)),
  );
  root.append(panel);

  const inputs = new Map<string, { field: Field; input: HTMLInputElement | HTMLSelectElement; wrap: HTMLElement }>();
  for (const f of m.fields) {
    const boolean = f.kind === "bool";
    let input: HTMLInputElement | HTMLSelectElement;
    if (f.kind === "select") {
      input = h("select", { class: "input", attrs: { id: `${m.id}-${f.key}` } });
      for (const o of f.options ?? []) input.append(h("option", { text: o, attrs: { value: o } }));
    } else {
      input = h("input", { class: boolean ? "" : "input", attrs: { id: `${m.id}-${f.key}`, type: boolean ? "checkbox" : "text", autocomplete: "off" } });
    }
    const label = h("label", { class: "field__label", text: f.label, attrs: { for: `${m.id}-${f.key}` } });
    const wrap = h("div", { class: boolean ? "masters__field masters__field--bool" : "masters__field" }, ...(boolean ? [input, label] : [label, input]));
    inputs.set(f.key, { field: f, input, wrap });
    fieldsBox.append(wrap);
  }

  let current: Row | null = null;
  const fill = (row: Row | null) => {
    current = row;
    for (const { field, input } of inputs.values()) {
      if (input instanceof HTMLInputElement && input.type === "checkbox") {
        const on = boolValue(field, row);
        if (input.checked !== on) input.checked = on;
      } else if (input.value !== fieldText(field, row)) {
        input.value = fieldText(field, row);
      }
      const locked = Boolean(row) && field.createOnly === true;
      if (input.disabled !== locked) input.disabled = locked;
    }
    setText(mode, row ? `Editing ${String(row.code ?? row.name ?? "")}` : `New ${m.singular}`);
    setText(error, "");
    for (const tr of listHost.querySelectorAll<HTMLElement>("tr[data-selected]")) setAttr(tr, "data-selected", null);
    if (row) {
      const tr = listHost.querySelector<HTMLElement>(`tr[data-key="${CSS.escape(String(row.id))}"]`);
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
      const row = current ? await update(ctx.api, m, String(current.id), built.body) : await create(ctx.api, m, built.body);
      table.patchRow(row);
      if (isNew) place(row);
      fill(row);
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
      table.setRows(await listAll(ctx.api, m));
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
      if (!loaded) void load();
    },
  };
}

export const views: ViewDef[] = MASTERS.map((m) => {
  let mounted: { show(): void } | null = null;
  return {
    id: m.id,
    title: m.title,
    group: "Setup",
    nav: true,
    icon: ICONS[m.id] ?? "logo",
    mount(host, ctx) {
      mounted = mountMaster(m, host, ctx);
    },
    show() {
      mounted?.show();
    },
  };
});
