import type { Engine, Me } from "../engine";
import { h, setAttr, setText } from "./dom";
import type { IconName } from "./icons";
import { ACCENTS, readAccent, readTheme, setAccent, setTheme, themeIsOwn, THEMES } from "./themes";
import { entryKnown, entryStatus, setEntry } from "./desktop-entry";
import { readScale, setScale, syncScale, UI_SCALE_EVENT, UI_SCALE_MAX, UI_SCALE_MIN, UI_SCALE_PRESETS } from "./ui-scale";
import { desktopTitlebar, setDesktopTitlebar, TITLEBAR_EVENT, titlebarSettingShown } from "./titlebar";
import { assistantPrefs } from "./prefs-assistant";
import { companyPrefs } from "./prefs-company";
import { setDockTourSeen } from "../dock-tour";
import "../styles/prefs.css";

export interface DockControl {
  toggle(): void;
  open(): void;
  close(): void;
  install(kind: string): void;
  guide(): void;
}

let dock: DockControl | null = null;

export function dockShown(): boolean {
  return document.documentElement.getAttribute("data-ft-dock") === "open";
}

export function attachDock(control: DockControl): void {
  dock = control;
}

export function toggleDock(): void {
  dock?.toggle();
}

export function installAgent(kind: string): void {
  dock?.install(kind);
}

export function setDockShown(on: boolean): void {
  if (on) dock?.open();
  else dock?.close();
}

export interface Section {
  id: string;
  title: string;
  icon: IconName;
  body: HTMLElement[];
  hidden?: boolean;
}

function group(label: string, ...content: HTMLElement[]): HTMLElement {
  return h("section", { class: "prefs__group" }, h("h3", { class: "prefs__label", text: label }), ...content);
}

function note(text: string): HTMLElement {
  return h("p", { class: "prefs__note", text });
}

function switchRow(text: string, change: (on: boolean) => void): { el: HTMLElement; box: HTMLInputElement } {
  const box = h("input", { attrs: { type: "checkbox", role: "switch" } });
  box.addEventListener("change", () => change(box.checked));
  const el = h("label", { class: "switch prefs__switch" }, box, h("span", { class: "switch__text", text }));
  return { el, box };
}

function appearance(): HTMLElement[] {
  const themes = h("select", { class: "input prefs__theme", attrs: { "aria-label": "Theme" } });
  const option = (id: string, label: string): HTMLOptionElement => h("option", { text: label, attrs: { value: id } });
  themes.append(
    option("auto", "Match the system (FormLedger Dark or Light)"),
    h("optgroup", { attrs: { label: "Dark" } }, ...THEMES.filter((t) => !t.light && !themeIsOwn(t)).map((t) => option(t.id, t.label))),
    h("optgroup", { attrs: { label: "Light" } }, ...THEMES.filter((t) => t.light && !themeIsOwn(t)).map((t) => option(t.id, t.label))),
    h("optgroup", { attrs: { label: "More looks" } }, ...THEMES.filter(themeIsOwn).map((t) => option(t.id, t.label))),
  );
  themes.value = readTheme();
  themes.addEventListener("change", () => setTheme(themes.value));
  const accents = h("div", { class: "prefs__swatches", attrs: { role: "radiogroup", "aria-label": "Accent" } });
  const swatches = ACCENTS.map((a) => {
    const b = h("button", { class: "prefs__swatch", attrs: { type: "button", role: "radio", title: a.label, "aria-label": a.label, "data-accent-swatch": a.id, "aria-checked": String(a.id === readAccent()) } });
    b.addEventListener("click", () => setAccent(a.id));
    accents.append(b);
    return b;
  });
  const accentName = h("span", { class: "prefs__value", text: ACCENTS.find((a) => a.id === readAccent())?.label ?? "" });
  document.addEventListener("formledger:appearance", () => {
    if (themes.value !== readTheme()) themes.value = readTheme();
    const now = readAccent();
    for (const s of swatches) setAttr(s, "aria-checked", String(s.dataset.accentSwatch === now));
    setText(accentName, ACCENTS.find((a) => a.id === now)?.label ?? "");
  });
  return [
    group("Theme", themes, note("26 themes, 20 dark and 6 light, and FormLedger's own two under More looks. FORM-DARK is the Form apps' own black theme and AMOLED Black is true black throughout. Match the system follows the light or dark appearance of this computer as it changes.")),
    group("Accent", h("div", { class: "prefs__row" }, accents, accentName), note("The accent marks the selected screen, links, focus and primary buttons. Debit, credit and chart colours stay as they are.")),
    note("Theme and accent are kept on this device and apply from the first frame the window draws."),
    interfaceSize(),
    desktopEntry(),
  ];
}

function interfaceSize(): HTMLElement {
  const sizes = h("div", { class: "seg prefs__seg", attrs: { role: "radiogroup", "aria-label": "Interface size" } });
  const buttons = UI_SCALE_PRESETS.map((p) => {
    const b = h("button", { class: "seg__btn", text: `${Math.round(p * 100)}%`, attrs: { type: "button", role: "radio", "data-scale": String(p), "aria-checked": "false" } });
    b.addEventListener("click", () => void setScale(p));
    sizes.append(b);
    return b;
  });
  const custom = h("input", { class: "input prefs__scale", attrs: { type: "number", min: String(UI_SCALE_MIN * 100), max: String(UI_SCALE_MAX * 100), step: "1", inputmode: "numeric", "aria-label": "Custom interface size in percent" } });
  const apply = (): void => {
    const n = Number(custom.value);
    if (custom.value.trim() === "" || !Number.isFinite(n)) return;
    void setScale(n / 100);
  };
  custom.addEventListener("change", apply);
  custom.addEventListener("keydown", (e) => {
    if (e.key === "Enter") apply();
  });
  const paint = (scale: number): void => {
    for (const b of buttons) setAttr(b, "aria-checked", String(Number(b.dataset.scale) === scale));
    const shown = String(Math.round(scale * 100));
    if (document.activeElement !== custom && custom.value !== shown) custom.value = shown;
  };
  paint(readScale());
  document.addEventListener(UI_SCALE_EVENT, (e) => paint((e as CustomEvent<{ scale: number }>).detail?.scale ?? readScale()));
  void syncScale().then(paint);
  const customRow = h("label", { class: "prefs__row prefs__scale-row" }, h("span", { class: "prefs__value", text: "Custom" }), custom, h("span", { class: "prefs__value", text: "%" }));
  return group("Interface size", sizes, customRow, note("Makes all of FormLedger larger or smaller, from 50 to 200%. Ctrl or Cmd with plus, minus and 0, and View, Zoom In, Zoom Out and Actual Size, change it too. It is kept between starts."));
}

function desktopEntry(): HTMLElement {
  const fail = note("FormLedger could not change its applications menu entry. Try again.");
  fail.hidden = true;
  const row = switchRow("Add to the applications menu (AppImage)", (on) => {
    fail.hidden = true;
    void setEntry(on).then((ok) => {
      if (ok) return;
      row.box.checked = !on;
      fail.hidden = false;
    });
  });
  const el = group("Applications menu", row.el, note("When FormLedger runs as an AppImage on Linux, it adds itself to your applications menu with its icon. Turn this off to remove it."), fail);
  const paint = (): void => {
    const s = entryKnown();
    el.hidden = !s?.appimage;
    if (row.box.checked !== (s?.enabled ?? true)) row.box.checked = s?.enabled ?? true;
  };
  paint();
  void entryStatus().then(paint);
  document.addEventListener("formledger:desktop-entry", paint);
  return el;
}

function titlebar(): HTMLElement[] {
  const fail = note("FormLedger could not change its titlebar. Try again.");
  fail.hidden = true;
  const row = switchRow("Use the desktop's titlebar", (on) => {
    fail.hidden = true;
    void setDesktopTitlebar(on).then((ok) => {
      if (ok) return;
      row.box.checked = !on;
      fail.hidden = false;
    });
  });
  row.box.checked = desktopTitlebar();
  document.addEventListener(TITLEBAR_EVENT, () => {
    if (row.box.checked !== desktopTitlebar()) row.box.checked = desktopTitlebar();
  });
  return [group("Titlebar", row.el, note("FormLedger draws its own titlebar with the menus, the title and the window buttons. With this on, your desktop draws the titlebar and the menus sit in a row under it. FormLedger remembers the choice and uses it each time the window opens."), fail)];
}

function agents(): HTMLElement[] {
  const row = switchRow("Show the agent dock", (on) => setDockShown(on));
  row.box.checked = dockShown();
  document.addEventListener("formledger:dock", (e) => {
    const open = (e as CustomEvent<{ open?: boolean }>).detail?.open === true;
    if (row.box.checked !== open) row.box.checked = open;
  });
  const again = h("button", { class: "btn btn--quiet prefs__btn", text: "Show agent dock tour again", attrs: { type: "button" } });
  const said = note("The short tour shows by itself only the first time the agent dock opens.");
  again.addEventListener("click", () => {
    const open = dockShown();
    setDockTourSeen(open);
    setText(said, open ? "The tour starts now." : "The tour starts the next time you open the agent dock.");
    if (!open) return;
    again.closest("dialog")?.close();
    dock?.guide();
  });
  return [group("Dock", row.el, note("The dock holds the agent terminals beside your books. View, Agent Dock shows or hides it as well.")), group("Agent dock tour", again, said)];
}

function security(engine: Engine): HTMLElement[] {
  const row = switchRow("Ask for the owner's password when the window opens", (on) => {
    row.box.disabled = true;
    engine.commands
      .invoke("account.lock", { enabled: on })
      .catch(() => {
        row.box.checked = engine.state.get("me")?.appLock ?? false;
      })
      .finally(() => {
        row.box.disabled = false;
      });
  });
  const off = note("The app lock is set by the owner in the desktop app, once this copy has an owner account.");
  const account = h("button", { class: "btn btn--quiet prefs__btn", text: "Open Account", attrs: { type: "button" } });
  account.addEventListener("click", () => engine.commands.run("nav.account"));
  const sync = (me: Me | null) => {
    const can = !!me && me.desktop && !me.claimRequired && me.can.includes("settings.manage");
    row.el.hidden = !can;
    off.hidden = can;
    if (row.box.checked !== (me?.appLock ?? false)) row.box.checked = me?.appLock ?? false;
  };
  engine.state.watch("me", sync, { immediate: true });
  return [group("App lock", row.el, off), group("Account", note("Your name, email, role and the people invited to these books are on the Account page."), account)];
}

function about(engine: Engine): HTMLElement[] {
  const version = h("span", { class: "prefs__version", attrs: { translate: "no" } });
  engine.state.watch(
    "health",
    (health) => {
      const text = health.version ? `Version v${health.version.replace(/^v/, "")}` : "Version unknown until the server answers";
      if (version.textContent !== text) setText(version, text);
    },
    { immediate: true },
  );
  const brand = h("p", { class: "prefs__brand" }, h("img", { class: "prefs__brand-mark", attrs: { src: "/favicon.png", alt: "", width: "26", height: "26" } }), h("span", { text: "FormLedger" }), h("span", { class: "prefs__brand-by", text: "by nodemode.ai", attrs: { translate: "no" } }));
  return [group("FormLedger", brand, version, note("Books for a small company; sales, purchases, payments and stock in one ledger. Apache-2.0, Copyright 2026 NodeAgentc, Inc."))];
}

export function prefSections(engine: Engine): Section[] {
  const all: Section[] = [
    { id: "appearance", title: "Appearance", icon: "sun", body: appearance() },
    { id: "titlebar", title: "Titlebar", icon: "layers", body: titlebar(), hidden: !titlebarSettingShown() },
    { id: "company", title: "Company", icon: "building", body: companyPrefs(engine) },
    { id: "agents", title: "Agents", icon: "monitor", body: agents() },
    { id: "assistant", title: "Assistant", icon: "quote", body: assistantPrefs() },
    { id: "security", title: "Security", icon: "lock", body: security(engine) },
    { id: "about", title: "About", icon: "info", body: about(engine) },
  ];
  return all.filter((s) => !s.hidden);
}
