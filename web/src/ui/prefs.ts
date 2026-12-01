import type { Me } from "../engine";
import { h, setAttr, setText } from "./dom";
import { iconNode, type IconName } from "./icons";
import { ACCENTS, readAccent, readTheme, setAccent, setTheme, THEME_CHOICES } from "./themes";
import type { ViewContext, ViewDef } from "./views";
import "../styles/prefs.css";

export interface DockControl {
  toggle(): void;
  open(): void;
  close(): void;
}

export const MENUS_IN_WINDOW_KEY = "formledger.menusInWindow";
export const DOCK_KEY = "formledger.dock";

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
  return read(DOCK_KEY) === "1";
}

export function attachDock(control: DockControl): void {
  dock = control;
  if (dockShown()) control.open();
  document.addEventListener("formledger:dock", (e) => {
    const open = (e as CustomEvent<{ open?: boolean }>).detail?.open;
    if (typeof open !== "boolean" || open === dockShown()) return;
    write(DOCK_KEY, open ? "1" : "0");
    document.dispatchEvent(new CustomEvent("formledger:dock-pref", { detail: { open } }));
  });
}

export function setDockShown(on: boolean): void {
  write(DOCK_KEY, on ? "1" : "0");
  if (on) dock?.open();
  else dock?.close();
  document.dispatchEvent(new CustomEvent("formledger:dock-pref", { detail: { open: on } }));
}

interface Section {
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
  ];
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
  document.addEventListener("formledger:dock-pref", () => {
    if (row.box.checked !== dockShown()) row.box.checked = dockShown();
  });
  return [group("Dock", row.el, note("The dock holds the agent terminals beside your books. View, Agent Dock shows or hides it as well."))];
}

function security(ctx: ViewContext): HTMLElement[] {
  const engine = ctx.engine;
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

export function prefsView(): ViewDef {
  return {
    id: "preferences",
    title: "Preferences",
    group: "Setup",
    nav: false,
    icon: "settings",
    mount(host, ctx) {
      const all: Section[] = [
        { id: "appearance", title: "Appearance", icon: "sun", body: appearance() },
        { id: "menus", title: "Menus in Window", icon: "layers", body: menus(), hidden: !IS_MAC },
        { id: "agents", title: "Agents", icon: "monitor", body: agents() },
        { id: "security", title: "Security", icon: "lock", body: security(ctx) },
      ];
      const sections = all.filter((s) => !s.hidden);
      const nav = h("nav", { class: "prefs__nav", attrs: { role: "tablist", "aria-label": "Preferences sections", "aria-orientation": "vertical" } });
      const pages = h("div", { class: "prefs__pages" });
      const tabs = new Map<string, HTMLButtonElement>();
      const pick = (id: string) => {
        for (const [k, t] of tabs) setAttr(t, "aria-selected", String(k === id));
      };
      for (const [i, s] of sections.entries()) {
        const tab = h("button", { class: "prefs__tab", attrs: { type: "button", role: "tab", id: `prefs-tab-${s.id}`, "aria-controls": `prefs-${s.id}`, "aria-selected": String(i === 0) } }, h("span", { class: "prefs__tabicon" }, iconNode(s.icon)), h("span", { class: "prefs__tablabel", text: s.title }));
        const page = h("section", { class: "prefs__sec", attrs: { id: `prefs-${s.id}`, role: "tabpanel", "aria-labelledby": `prefs-tab-${s.id}`, "data-section": s.id } }, h("h2", { class: "prefs__sechead", text: s.title }), ...s.body);
        tab.addEventListener("click", () => {
          pick(s.id);
          page.scrollIntoView({ block: "start", behavior: "smooth" });
        });
        tabs.set(s.id, tab);
        nav.append(tab);
        pages.append(page);
      }
      nav.addEventListener("keydown", (e) => {
        if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
        const list = [...tabs.values()];
        const at = list.indexOf(document.activeElement as HTMLButtonElement);
        if (at < 0) return;
        e.preventDefault();
        list[(at + (e.key === "ArrowDown" ? 1 : list.length - 1)) % list.length]?.focus();
      });
      host.append(h("div", { class: "prefs" }, nav, pages));
      const scroller = host.closest<HTMLElement>("[data-ref='views']");
      const spy = new IntersectionObserver(
        (entries) => {
          const top = entries.filter((en) => en.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
          const id = (top?.target as HTMLElement | undefined)?.dataset.section;
          if (id) pick(id);
        },
        { root: scroller, rootMargin: "0px 0px -60% 0px" },
      );
      pages.querySelectorAll(".prefs__sec").forEach((p) => spy.observe(p));
    },
  };
}
