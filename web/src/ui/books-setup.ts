import type { Engine } from "../engine";
import { missingBooks, nextYear, setUpBooks, type Missing } from "../engine/fiscal";
import { today } from "../engine/format";
import { h, setText } from "./dom";
import { toast } from "./toast";

function field(label: string, input: HTMLInputElement): HTMLElement {
  return h("label", { class: "field" }, h("span", { class: "field__label", text: label }), input);
}

function lead(m: Missing): string {
  const year = "a fiscal year, with one period for each month, that says which dates can be posted";
  if (m.accounts && m.year) return `Nothing can be posted yet. Books need accounts to post to, and ${year}. This adds FormLedger's starter chart of accounts and your first fiscal year. More of both can be added under Setup; an account keeps its currency for good.`;
  if (m.accounts) return "Nothing can be posted yet: the books have a fiscal year and no accounts. This adds FormLedger's starter chart of accounts. More can be added under Setup; an account keeps its currency for good.";
  return `Nothing can be posted yet: the books have accounts and need ${year}. More years can be added under Setup.`;
}

const READY_KEY = "formledger.booksReady";

export function booksWereReady(): boolean {
  try {
    return localStorage.getItem(READY_KEY) === "1";
  } catch {
    return true;
  }
}

function keepReady(): void {
  try {
    localStorage.setItem(READY_KEY, "1");
  } catch {
    return;
  }
}

export function booksSetup(engine: Engine, needed: (yes: boolean) => void): { el: HTMLElement; check(): void } {
  const text = h("p", { class: "card__lead" });
  const start = h("input", { class: "input", attrs: { type: "date", required: "" } });
  const end = h("input", { class: "input", attrs: { type: "date", required: "" } });
  const currency = h("input", { class: "input", attrs: { type: "text", maxlength: "3", autocomplete: "off", spellcheck: "false" } });
  const startField = field("First day of the fiscal year", start);
  const endField = field("Last day", end);
  const currencyField = field("Currency of the accounts", currency);
  const go = h("button", { class: "btn btn--primary", attrs: { type: "submit" }, text: "Set up the books" });
  const error = h("p", { class: "form__error", attrs: { role: "alert" } });
  const form = h("form", { class: "form books-setup__form", attrs: { novalidate: "" } }, startField, endField, currencyField, go, error);
  const el = h("section", { class: "home-section", attrs: { "aria-labelledby": "books-setup-title", hidden: "" } }, h("div", { class: "panel" }, h("h2", { class: "panel__title", attrs: { id: "books-setup-title" }, text: "Set up the books" }), text, form));
  const { startDate, endDate } = nextYear([], today());
  start.value = startDate;
  end.value = endDate;
  currency.value = "USD";

  let ready = false;
  let seq = 0;
  const allowed = () => engine.state.get("me")?.can.includes("ledger.post") ?? false;
  const show = (m: Missing) => {
    ready = !m.accounts && !m.year;
    if (ready) keepReady();
    if (!ready) setText(text, lead(m));
    startField.hidden = endField.hidden = !m.year;
    currencyField.hidden = !m.accounts;
    el.hidden = ready;
    needed(!ready);
  };
  const check = () => {
    if (ready) return;
    if (!allowed()) {
      needed(false);
      return;
    }
    const mine = ++seq;
    void missingBooks(engine.api).then(
      (m) => mine === seq && show(m),
      () => el.hidden && needed(false),
    );
  };

  form.addEventListener("submit", (e) => {
    e.preventDefault();
    if (go.disabled) return;
    go.disabled = true;
    setText(error, "");
    setUpBooks(engine.api, start.value, end.value, currency.value)
      .then((done) => {
        toast({ id: "books-setup", tone: "success", message: `The books are ready: ${[done.accounts ? `${done.accounts} accounts` : "", done.year ? `the fiscal year ${done.year}` : ""].filter(Boolean).join(" and ")} added. Next, add a customer under Setup.` });
        document.dispatchEvent(new CustomEvent("formledger:live", { detail: { by: "window", area: "accounts" } }));
      })
      .catch((err: unknown) => setText(error, err instanceof Error ? err.message : String(err)))
      .finally(() => {
        go.disabled = false;
        check();
      });
  });
  return { el, check };
}
