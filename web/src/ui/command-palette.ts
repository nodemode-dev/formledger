import type { Engine } from "../engine";
import type { Command } from "../engine/commands";
import { byId, h, setAttr, setText } from "./dom";
import { iconNode } from "./icons";
import "../styles/palette.css";

const ROWS = 12;
const RECENT_KEY = "formledger.palette.recent";
const RECENT_MAX = 5;
const HIDDEN = new Set(["palette.open"]);
const GROUP_ORDER = ["New", "Selling", "Buying", "Stock", "Ledger", "Setup", "Go to", "File", "View", "Navigation", "Help"];

type Row = { kind: "head"; label: string } | { kind: "cmd"; command: Command };

function readRecent(): string[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(RECENT_KEY) ?? "[]");
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string").slice(0, RECENT_MAX) : [];
  } catch {
    return [];
  }
}

function remember(id: string): void {
  const next = [id, ...readRecent().filter((x) => x !== id)].slice(0, RECENT_MAX);
  try {
    localStorage.setItem(RECENT_KEY, JSON.stringify(next));
  } catch {
    return;
  }
}

function fuzzy(word: string, hay: string): boolean {
  if (hay.includes(word)) return true;
  let at = 0;
  for (const ch of word) {
    at = hay.indexOf(ch, at);
    if (at < 0) return false;
    at += 1;
  }
  return true;
}

class Palette {
  private readonly scrim: HTMLElement;
  private readonly dialog: HTMLElement;
  private readonly input: HTMLInputElement;
  private readonly rows: HTMLElement[] = [];
  private readonly none: HTMLElement;
  private shown: Row[] = [];
  private all: Command[] = [];
  private at = -1;
  private open = false;
  private returnTo: HTMLElement | null = null;
  private hideTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly engine: Engine) {
    this.input = h("input", {
      class: "cpal__input",
      attrs: { type: "search", role: "combobox", "aria-expanded": "true", "aria-controls": "cpal-list", "aria-autocomplete": "list", autocomplete: "off", spellcheck: "false", placeholder: "Type what you want to do", "aria-label": "Find a command" },
    });
    const head = h("div", { class: "cpal__head" }, h("span", { class: "cpal__glass" }, iconNode("search")), this.input);
    const list = h("div", { class: "cpal__list", attrs: { id: "cpal-list", role: "listbox", "aria-label": "Commands" } });
    this.none = h("p", { class: "cpal__none", text: "No command matches. Try another word." });
    this.none.hidden = true;
    list.append(this.none);
    for (let i = 0; i < ROWS; i++) {
      const row = h("div", { class: "cpal__row", attrs: { id: `cpal-opt-${i}`, role: "option", "aria-selected": "false" } }, h("span", { class: "cpal__label" }), h("span", { class: "cpal__group" }), h("kbd", { class: "cpal__keys" }));
      row.hidden = true;
      row.addEventListener("pointerdown", (e) => {
        e.preventDefault();
        this.pick(i);
      });
      row.addEventListener("pointermove", () => this.highlight(i));
      list.append(row);
      this.rows.push(row);
    }
    this.dialog = h("div", { class: "cpal", attrs: { role: "dialog", "aria-modal": "true", "aria-label": "Find a command", tabindex: "-1" } }, head, list);
    this.scrim = h("div", { class: "cpal-scrim", attrs: { "aria-hidden": "true" } });
    this.scrim.hidden = true;
    this.dialog.hidden = true;
    byId("overlay-root").append(this.scrim, this.dialog);
    this.scrim.addEventListener("pointerdown", () => this.close());
    this.input.addEventListener("input", () => this.filter());
    this.dialog.addEventListener("keydown", (e) => {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        this.move(e.key === "ArrowDown" ? 1 : -1);
      } else if (e.key === "Enter") {
        e.preventDefault();
        this.pick(this.at);
      } else if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        this.close();
      } else if (e.key === "Tab") {
        e.preventDefault();
        this.input.focus();
      }
    });
  }

  show(typed = ""): void {
    this.all = this.engine.commands.list().filter((c) => !HIDDEN.has(c.id) && !c.hidden?.() && !Object.values(c.params ?? {}).some((p) => p.required));
    clearTimeout(this.hideTimer);
    if (!this.open) this.returnTo = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    this.open = true;
    this.input.value = typed;
    this.filter();
    this.scrim.hidden = false;
    this.dialog.hidden = false;
    requestAnimationFrame(() => {
      this.scrim.classList.add("is-visible");
      this.dialog.classList.add("is-visible");
    });
    this.input.focus();
  }

  close(): void {
    if (!this.open) return;
    this.open = false;
    this.scrim.classList.remove("is-visible");
    this.dialog.classList.remove("is-visible");
    clearTimeout(this.hideTimer);
    this.hideTimer = setTimeout(() => {
      this.scrim.hidden = true;
      this.dialog.hidden = true;
    }, 180);
    const back = this.returnTo;
    this.returnTo = null;
    if (back?.isConnected) back.focus();
  }

  private filter(): void {
    const words = this.input.value.trim().toLowerCase().split(/\s+/).filter(Boolean);
    const score = (c: Command): number => {
      const label = c.label().toLowerCase();
      const hay = `${label} ${c.group().toLowerCase()} ${c.id.toLowerCase()}`;
      if (!words.every((w) => fuzzy(w, hay))) return -1;
      return (words.length && label.startsWith(words[0] ?? "") ? 8 : 0) + (words.every((w) => label.includes(w)) ? 4 : 0) + (words.every((w) => hay.includes(w)) ? 2 : 0) + (c.enabled?.() !== false ? 1 : 0);
    };
    const ranked = this.all
      .map((c) => [c, score(c)] as const)
      .filter(([, s]) => s >= 0)
      .sort((a, b) => b[1] - a[1] || a[0].group().localeCompare(b[0].group()) || a[0].label().localeCompare(b[0].label()))
      .map(([c]) => c);
    const rows: Row[] = [];
    if (!words.length) {
      const recent = readRecent()
        .map((id) => this.all.find((c) => c.id === id))
        .filter((c): c is Command => !!c);
      if (recent.length) rows.push({ kind: "head", label: "Recently used" }, ...recent.map((command) => ({ kind: "cmd" as const, command })));
      const rank = (c: Command) => {
        const i = GROUP_ORDER.indexOf(c.group());
        return i < 0 ? GROUP_ORDER.length : i;
      };
      const rest = ranked.filter((c) => !recent.includes(c)).sort((a, b) => rank(a) - rank(b) || a.group().localeCompare(b.group()) || a.label().localeCompare(b.label()));
      let group = "";
      for (const command of rest) {
        if (command.group() !== group) {
          group = command.group();
          rows.push({ kind: "head", label: group });
        }
        rows.push({ kind: "cmd", command });
      }
    } else rows.push(...ranked.map((command) => ({ kind: "cmd" as const, command })));
    this.shown = rows.slice(0, ROWS);
    if (this.shown.at(-1)?.kind === "head") this.shown.pop();
    this.rows.forEach((row, i) => {
      const r = this.shown[i];
      if (row.hidden !== !r) row.hidden = !r;
      if (!r) return;
      const head = r.kind === "head";
      row.classList.toggle("is-head", head);
      setAttr(row, "role", head ? "presentation" : "option");
      setText(row.children[0] as HTMLElement, head ? r.label : r.command.label());
      setText(row.children[1] as HTMLElement, head ? "" : r.command.group());
      setText(row.children[2] as HTMLElement, head ? "" : (KEYS[r.command.id] ?? ""));
      const off = !head && r.command.enabled?.() === false;
      row.classList.toggle("is-off", off);
      setAttr(row, "aria-disabled", off ? "true" : null);
    });
    if (this.none.hidden !== this.shown.length > 0) this.none.hidden = this.shown.length > 0;
    this.highlight(this.next(-1, 1));
  }

  private next(from: number, dir: number): number {
    for (let i = from + dir; i >= 0 && i < this.shown.length; i += dir) if (this.shown[i]?.kind === "cmd") return i;
    return -1;
  }

  private move(dir: number): void {
    const n = this.next(this.at, dir);
    if (n >= 0) this.highlight(n);
  }

  private highlight(i: number): void {
    if (i >= 0 && this.shown[i]?.kind !== "cmd") return;
    this.at = i;
    this.rows.forEach((row, n) => {
      const on = n === i && !row.hidden;
      row.classList.toggle("is-on", on);
      setAttr(row, "aria-selected", on ? "true" : "false");
    });
    setAttr(this.input, "aria-activedescendant", i >= 0 ? `cpal-opt-${i}` : null);
  }

  private pick(i: number): void {
    const r = this.shown[i];
    if (!r || r.kind !== "cmd" || r.command.enabled?.() === false) return;
    const id = r.command.id;
    remember(id);
    this.returnTo = null;
    this.close();
    setTimeout(() => this.engine.commands.run(id), 0);
  }
}

const MAC = /Mac|iPhone|iPad/.test(navigator.platform);

const KEYS: Record<string, string> = {
  "shell.toggleSidebar": MAC ? "⌘\\" : "Ctrl+\\",
  "shell.theme.toggle": MAC ? "⇧⌘L" : "Ctrl+Shift+L",
  "nav.back": MAC ? "⌘[" : "Ctrl+[",
  "nav.forward": MAC ? "⌘]" : "Ctrl+]",
  "file.print": MAC ? "⌥⌘P" : "Ctrl+Alt+P",
  "app.preferences": MAC ? "⌘," : "Ctrl+,",
  "view.dock": MAC ? "⌘J" : "Ctrl+J",
};

let palette: Palette | null = null;

export function openPalette(engine: Engine, typed = ""): void {
  palette ??= new Palette(engine);
  palette.show(typed);
}
