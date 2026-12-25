import type { Engine } from "../engine";
import { ACCOUNT_TYPES, accountChoices, loadCompany, type AccountChoice, type CompanyField, type CompanySettings } from "../engine/company";
import { h, setText } from "./dom";

export const PREFS_OPEN_EVENT = "formledger:prefs-open";

type AccountField = keyof typeof ACCOUNT_TYPES;

const group = (label: string, ...content: HTMLElement[]): HTMLElement => h("section", { class: "prefs__group" }, h("h3", { class: "prefs__label", text: label }), ...content);
const note = (text: string): HTMLElement => h("p", { class: "prefs__note", text });
const field = (label: string, control: HTMLElement): HTMLElement => h("label", { class: "field prefs__field prefs__field--wide" }, h("span", { class: "field__label", text: label }), control);

function accountSelect(): { el: HTMLSelectElement; paint(list: AccountChoice[], code: string): void } {
  const el = h("select", { class: "input" });
  const options = new Map<string, HTMLOptionElement>();
  return {
    el,
    paint(list, code) {
      const texts = new Map(list.map((a) => [a.code, `${a.code} ${a.name}`]));
      if (code && !texts.has(code)) texts.set(code, `${code} (not in the chart)`);
      for (const [c, o] of options) if (!texts.has(c)) { o.remove(); options.delete(c); }
      for (const [c, text] of texts) {
        let o = options.get(c);
        if (!o) {
          o = h("option", { attrs: { value: c } });
          options.set(c, o);
          el.append(o);
        }
        setText(o, text);
      }
      if (el.value !== code) el.value = code;
    },
  };
}

export function companyPrefs(engine: Engine): HTMLElement[] {
  const name = h("input", { class: "input", attrs: { type: "text", maxlength: "80", autocomplete: "organization", placeholder: "Not set" } });
  const accounts: Record<AccountField, ReturnType<typeof accountSelect>> = { incomeAccount: accountSelect(), expenseAccount: accountSelect(), grniAccount: accountSelect() };
  const nameSaid = h("p", { class: "prefs__note prefs__said", attrs: { role: "status", "aria-live": "polite" } });
  const accountsSaid = h("p", { class: "prefs__note prefs__said prefs__said--long", attrs: { role: "status", "aria-live": "polite" } });
  const say = (f: CompanyField, text: string): void => {
    setText(nameSaid, f === "name" ? text : "");
    setText(accountsSaid, f === "name" ? "" : text);
  };
  const rule = note("Only the owner of these books can change these.");
  rule.hidden = true;

  let shown: CompanySettings | null = null;
  let choices: Record<string, AccountChoice[]> = {};
  let busy = false;

  const lock = (): void => {
    const may = engine.state.get("me")?.can.includes("settings.manage") === true;
    const off = !may || !shown;
    name.readOnly = off;
    for (const a of Object.values(accounts)) a.el.disabled = off;
    rule.hidden = may;
  };
  const paint = (): void => {
    if (!shown) return;
    if (document.activeElement !== name && name.value !== shown.name) name.value = shown.name;
    for (const [f, a] of Object.entries(accounts) as [AccountField, ReturnType<typeof accountSelect>][]) a.paint(choices[ACCOUNT_TYPES[f]] ?? [], shown[f]);
  };
  const load = async (): Promise<void> => {
    if (busy || !engine.state.get("me")) return;
    try {
      const [now, list] = await Promise.all([loadCompany(engine.api), accountChoices(engine.api)]);
      if (busy) return;
      shown = now;
      choices = list;
      paint();
      lock();
    } catch (e) {
      say("name", e instanceof Error ? e.message : String(e));
    }
  };
  const put = async (f: CompanyField, value: string): Promise<void> => {
    if (!shown || value === shown[f]) return;
    busy = true;
    say(f, "");
    try {
      shown = (await engine.commands.invoke("company.set", { [f]: value })) as CompanySettings;
      say(f, "Saved.");
      if (f === "name") name.value = shown.name;
    } catch (e) {
      say(f, e instanceof Error ? e.message : String(e));
    } finally {
      busy = false;
      if (f !== "name") paint();
    }
  };
  let last = Promise.resolve();
  const save = (f: CompanyField, value: string): void => {
    last = last.then(() => put(f, value));
  };

  name.addEventListener("change", () => save("name", name.value.trim()));
  for (const [f, a] of Object.entries(accounts) as [AccountField, ReturnType<typeof accountSelect>][]) a.el.addEventListener("change", () => save(f, a.el.value));
  document.addEventListener(PREFS_OPEN_EVENT, () => {
    say("name", "");
    void load();
  });
  document.addEventListener("formledger:live", () => {
    if (shown && name.closest("dialog")?.open) void load();
  });
  engine.state.watch("me", (me) => {
    if (!me) shown = null;
    lock();
  }, { immediate: true });

  return [
    rule,
    group("Company name", field("Name", name), note("Printed at the top of quotes, orders, invoices, purchase documents and statements, and kept in a snapshot. While it is empty those pages name no company."), nameSaid),
    group("Usual accounts",
      field("Sales without an item", accounts.incomeAccount.el),
      field("Purchases", accounts.expenseAccount.el),
      field("Goods received, not invoiced yet", accounts.grniAccount.el),
      accountsSaid,
      note("New lines post to these accounts unless they name another one. Lines and documents already written keep theirs. A supplier in another currency needs a goods received account in that currency."),
    ),
  ];
}
