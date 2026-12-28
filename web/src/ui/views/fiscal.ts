import { addYear, listPeriods, listYears, nextYear, setPeriodLock, yearName, type FiscalYear, type Period } from "../../engine/fiscal";
import { today } from "../../engine/format";
import { h, setAttr, setText, syncOptions } from "../dom";
import { mountTable } from "../parts/table";
import type { ViewContext, ViewDef } from "../views";

const say = (e: unknown) => (e instanceof Error ? e.message : String(e));

function mountFiscal(host: HTMLElement, ctx: ViewContext): () => void {
  host.parentElement?.classList.add("page--fill");
  const may = ctx.can("ledger.post");

  const pick = h("select", { class: "input fy__year", attrs: { id: "fy-year" } });
  const unlock = h("button", { class: "btn fy__lock", attrs: { type: "button" }, text: "Unlock" });
  const lock = h("button", { class: "btn fy__lock", attrs: { type: "button" }, text: "Lock" });
  const bar = h("div", { class: "bar" }, h("label", { class: "cashrule__label", text: "Fiscal year", attrs: { for: "fy-year" } }), pick, h("span", { class: "bar__grow" }), unlock, lock);
  const listHost = h("div", { class: "masters__list" }, bar);
  const table = mountTable<Period>(listHost, {
    label: "Periods",
    columns: [
      { key: "name", label: "Period", width: "12ch", mono: true, text: (p) => p.name },
      { key: "start", label: "First day", width: "auto", text: (p) => p.startDate },
      { key: "end", label: "Last day", width: "auto", text: (p) => p.endDate },
      { key: "status", label: "Status", width: "11ch", text: (p) => (p.status === "open" ? "Open" : "Locked"), tone: (p) => (p.status === "open" ? "ok" : "locked") },
    ],
    rowKey: (p) => p.id,
    empty: { title: "No fiscal year yet", line: "Nothing can be posted without one. Add the first year in the form at the right." },
    grow: true,
  });

  const name = h("input", { class: "input", attrs: { id: "fy-name", type: "text", maxlength: "64", autocomplete: "off", "aria-required": "true" } });
  const start = h("input", { class: "input", attrs: { id: "fy-start", type: "date", "aria-required": "true" } });
  const end = h("input", { class: "input", attrs: { id: "fy-end", type: "date", "aria-required": "true" } });
  const add = h("button", { class: "btn btn--primary", attrs: { type: "button" }, text: "Add fiscal year" });
  const error = h("p", { class: "form__error", attrs: { role: "alert" } });
  const field = (label: string, input: HTMLInputElement) => h("div", { class: "field masters__field", attrs: { "data-span": input === name ? "4" : "2" } }, h("label", { class: "field__label", text: label, attrs: { for: input.id } }), input);
  const panel = h(
    "section",
    { class: "panel masters__form", attrs: { "aria-label": "New fiscal year" } },
    h("h2", { class: "masters__title", text: "New fiscal year" }),
    h(
      "div",
      { class: "masters__scroll" },
      h("div", { class: "masters__fields" }, field("Name", name), field("First day", start), field("Last day", end)),
      h("p", { class: "card__lead", text: "A year gets one period for each month and is at most 18 months long. Its dates cannot be changed afterwards." }),
      h("p", { class: "card__lead", text: "A locked period takes no postings. Periods are locked from the first month on and unlocked from the last locked one back." }),
      error,
    ),
    h("div", { class: "form__actions masters__actions" }, add),
  );
  host.append(h("div", { class: "masters fy" }, listHost, panel));

  let years: FiscalYear[] = [];
  let periods: Period[] = [];
  let seq = 0;
  let suggested = "";
  let working = false;

  const nextOpen = () => periods.find((p) => p.status === "open");
  const lastLocked = () => [...periods].reverse().find((p) => p.status === "locked");
  const buttons = () => {
    const [a, b] = [nextOpen(), lastLocked()];
    setText(lock, a ? `Lock ${a.name}` : "Lock");
    setText(unlock, b ? `Unlock ${b.name}` : "Unlock");
    lock.disabled = !may || working || !a;
    unlock.disabled = !may || working || !b;
    add.disabled = !may || working;
    for (const i of [name, start, end]) i.disabled = !may;
  };

  const suggest = () => {
    if (JSON.stringify([name.value, start.value, end.value]) !== suggested && suggested) return;
    const n = nextYear(years, today());
    start.value = n.startDate;
    end.value = n.endDate;
    rename();
    suggested = JSON.stringify([name.value, start.value, end.value]);
  };
  let named = "";
  function rename(): void {
    if (name.value !== named) return;
    named = yearName(start.value, end.value, years.map((y) => y.name));
    name.value = named;
  }
  for (const i of [start, end]) i.addEventListener("input", rename);

  const showPeriods = async () => {
    const mine = ++seq;
    const list = pick.value ? await listPeriods(ctx.api, pick.value) : [];
    if (mine !== seq) return;
    periods = list;
    table.setRows(periods);
    buttons();
  };

  const load = async (choose = "") => {
    table.setBusy(true);
    try {
      const was = choose || pick.value;
      years = await listYears(ctx.api);
      syncOptions(pick, years.map((y) => ({ value: y.id, text: y.name })));
      const now = today();
      const at = years.find((y) => y.id === was) ?? years.find((y) => y.startDate <= now && now <= y.endDate) ?? years[years.length - 1];
      pick.value = at?.id ?? "";
      pick.disabled = !years.length;
      suggest();
      await showPeriods();
      table.setError("");
    } catch (e) {
      table.setError(say(e));
    } finally {
      table.setBusy(false);
      buttons();
    }
  };

  const work = async (step: () => Promise<string>) => {
    if (working) return;
    working = true;
    buttons();
    setText(error, "");
    try {
      await load(await step());
    } catch (e) {
      setText(error, say(e));
    } finally {
      working = false;
      buttons();
    }
  };

  pick.addEventListener("change", () => void showPeriods().catch((e: unknown) => table.setError(say(e))));
  add.addEventListener("click", () =>
    void work(async () => {
      const y = await addYear(ctx.api, name.value.trim(), start.value, end.value);
      suggested = "";
      name.value = named;
      return y.id;
    }),
  );
  const turn = (locked: boolean) => () =>
    void work(async () => {
      const p = locked ? nextOpen() : lastLocked();
      if (p) await setPeriodLock(ctx.api, p.id, locked);
      return pick.value;
    });
  lock.addEventListener("click", turn(true));
  unlock.addEventListener("click", turn(false));
  setAttr(unlock, "title", "Open the last locked period again");
  setAttr(lock, "title", "Close the first open period to postings");
  buttons();
  return () => void load();
}

export const views: ViewDef[] = [
  (() => {
    let load: () => void = () => undefined;
    return {
      id: "fiscal-years",
      title: "Fiscal years and periods",
      group: "Setup",
      nav: true,
      icon: "calendar",
      mount(host: HTMLElement, ctx: ViewContext) {
        load = mountFiscal(host, ctx);
      },
      show() {
        load();
      },
    } satisfies ViewDef;
  })(),
];
