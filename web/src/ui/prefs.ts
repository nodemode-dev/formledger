import type { Engine, Me } from "../engine";
import { h, setAttr, setText } from "./dom";
import type { IconName } from "./icons";
import { ACCENTS, readAccent, readTheme, setAccent, setTheme, THEME_CHOICES } from "./themes";
import { entryKnown, entryStatus, setEntry } from "./desktop-entry";
import "../styles/prefs.css";

export interface DockControl {
  toggle(): void;
  open(): void;
  close(): void;
  install(kind: string): void;
}

export const MENUS_IN_WINDOW_KEY = "formledger.menusInWindow";

export const IS_MAC = /Mac/.test(navigator.platform);

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    return;
  }
}

export function menusInWindow(): boolean {
  return read(MENUS_IN_WINDOW_KEY) === "1";
}

export function setMenusInWindow(on: boolean): void {
  write(MENUS_IN_WINDOW_KEY, on ? "1" : "0");
  document.dispatchEvent(new CustomEvent("formledger:menus-in-window", { detail: { on } }));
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
  const themes = h("div", { class: "seg prefs__seg", attrs: { role: "radiogroup", "aria-label": "Theme" } });
  const current = readTheme();
  for (const [id, label] of THEME_CHOICES) {
    const b = h("button", { class: "seg__btn", text: label, attrs: { type: "button", role: "radio", "data-theme-choice": id, "aria-checked": String(id === current) } });
    b.addEventListener("click", () => setTheme(id));
    themes.append(b);
  }
  const accents = h("div", { class: "prefs__swatches", attrs: { role: "radiogroup", "aria-label": "Accent" } });
  const swatches = ACCENTS.map((a) => {
    const b = h("button", { class: "prefs__swatch", attrs: { type: "button", role: "radio", title: a.label, "aria-label": a.label, "data-accent-swatch": a.id, "aria-checked": String(a.id === readAccent()) } });
    b.addEventListener("click", () => setAccent(a.id));
    accents.append(b);
    return b;
  });
  const accentName = h("span", { class: "prefs__value", text: ACCENTS.find((a) => a.id === readAccent())?.label ?? "" });
  document.addEventListener("formledger:appearance", () => {
    const now = readAccent();
    for (const s of swatches) setAttr(s, "aria-checked", String(s.dataset.accentSwatch === now));
    setText(accentName, ACCENTS.find((a) => a.id === now)?.label ?? "");
  });
  return [
    group("Theme", themes, note("Match the system follows the light or dark appearance of this computer as it changes.")),
    group("Accent", h("div", { class: "prefs__row" }, accents, accentName), note("The accent marks the selected screen, links, focus and primary buttons. Debit, credit and chart colours stay as they are.")),
    note("Theme and accent are kept on this device and apply from the first frame the window draws."),
    desktopEntry(),
  ];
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

function menus(): HTMLElement[] {
  const row = switchRow("Show the menus in the window instead of the macOS menu bar", (on) => setMenusInWindow(on));
  row.box.checked = menusInWindow();
  document.addEventListener("formledger:menus-in-window", () => {
    if (row.box.checked !== menusInWindow()) row.box.checked = menusInWindow();
  });
  return [group("Menus", row.el, note("FormLedger uses the macOS menu bar at the top of the screen. With this on, the same menus sit at the top of the window instead. The change applies when FormLedger starts again."))];
}

function agents(): HTMLElement[] {
  const row = switchRow("Show the agent dock", (on) => setDockShown(on));
  row.box.checked = dockShown();
  document.addEventListener("formledger:dock", (e) => {
    const open = (e as CustomEvent<{ open?: boolean }>).detail?.open === true;
    if (row.box.checked !== open) row.box.checked = open;
  });
  return [group("Dock", row.el, note("The dock holds the agent terminals beside your books. View, Agent Dock shows or hides it as well."))];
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

export function prefSections(engine: Engine): Section[] {
  const all: Section[] = [
    { id: "appearance", title: "Appearance", icon: "sun", body: appearance() },
    { id: "menus", title: "Menus in Window", icon: "layers", body: menus(), hidden: !IS_MAC },
    { id: "agents", title: "Agents", icon: "monitor", body: agents() },
    { id: "security", title: "Security", icon: "lock", body: security(engine) },
  ];
  return all.filter((s) => !s.hidden);
}
