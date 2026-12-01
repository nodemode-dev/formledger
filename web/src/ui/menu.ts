export interface MenuCommand {
  id: string;
  label: string;
  keys?: string;
  check?: boolean;
  on?: "mac" | "other" | "native" | "window";
}
export interface SubMenu {
  label: string;
  items: MenuItem[];
}
export type MenuItem = MenuCommand | "-" | SubMenu;
export interface MenuDef {
  label: string;
  items: MenuItem[] | (() => MenuItem[]);
}
export interface MenuHost {
  run(id: string): void;
  enabled(id: string): boolean;
  checked(id: string): boolean;
}

export const isSub = (i: MenuItem): i is SubMenu => typeof i === "object" && "items" in i;
export const isCommand = (i: MenuItem): i is MenuCommand => typeof i === "object" && "id" in i;

export const MAC = /Mac|iPhone|iPad/.test(navigator.platform);

const MENU_SHARE = 0.75;
const MENU_PAD = 4;
const menuCap = (top: number): number =>
  Math.max(0, Math.min(Math.floor(window.innerHeight * MENU_SHARE), Math.floor(window.innerHeight - top - MENU_PAD)));
const barFloor = (): number => {
  const r = document.querySelector(".fl-menubar")?.getBoundingClientRect();
  return r && r.height > 0 ? r.bottom + MENU_PAD : MENU_PAD;
};

const CHECK = '<svg viewBox="0 0 14 14" width="14" height="14" aria-hidden="true"><path d="M3 7.5 5.75 10 11 4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>';
const CHEVRON = '<svg viewBox="0 0 12 12" width="12" height="12" aria-hidden="true"><path d="M4.5 2.5 8 6l-3.5 3.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>';
const MORE = '<svg viewBox="0 0 12 8" aria-hidden="true"><path d="M1.5 1.5 6 6l4.5-4.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>';

function el<T extends HTMLElement>(html: string): T {
  const t = document.createElement("template");
  t.innerHTML = html.trim();
  return t.content.firstElementChild as T;
}

function q<T extends HTMLElement = HTMLElement>(root: ParentNode, sel: string): T {
  const n = root.querySelector<T>(sel);
  if (!n) throw new Error(`missing ${sel}`);
  return n;
}

function setClass(n: Element, cls: string, on: boolean): void {
  if (n.classList.contains(cls) !== on) n.classList.toggle(cls, on);
}

function setText(n: Element, text: string): void {
  if (n.textContent !== text) n.textContent = text;
}

const anyDialogOpen = (): boolean => !!document.querySelector('[aria-modal="true"]:not([hidden]), dialog[open]');

const MAC_KEYS: Record<string, string> = { Mod: "⌘", Shift: "⇧", Alt: "⌥", Ctrl: "⌃" };
const MAC_ORDER = ["Ctrl", "Alt", "Shift", "Mod"];

export function keyParts(combo: string): string[] {
  return combo.endsWith("++") ? [...combo.slice(0, -2).split("+"), "Plus"] : combo.split("+");
}

export function keyLabel(combo: string | undefined): string {
  if (!combo) return "";
  const parts = keyParts(combo);
  const key = parts[parts.length - 1] ?? "";
  const mods = parts.slice(0, -1);
  const shown = key === "Plus" ? "+" : key.length === 1 ? key.toUpperCase() : key;
  if (MAC) return MAC_ORDER.filter((m) => mods.includes(m)).map((m) => MAC_KEYS[m]).join("") + shown;
  return [...mods.map((m) => (m === "Mod" ? "Ctrl" : m)), shown].join("+");
}

export function shows(item: MenuItem, native: boolean): boolean {
  if (!isCommand(item) || !item.on) return true;
  if (item.on === "mac") return MAC;
  if (item.on === "other") return !MAC;
  if (item.on === "native") return native;
  return !native;
}

export function trimMenu(items: MenuItem[], native: boolean): MenuItem[] {
  const out: MenuItem[] = [];
  for (const i of items) {
    if (i === "-") {
      if (out.length && out[out.length - 1] !== "-") out.push(i);
      continue;
    }
    if (isSub(i)) {
      const inner = trimMenu(i.items, native);
      if (inner.some((x) => x !== "-")) out.push({ label: i.label, items: inner });
      continue;
    }
    if (shows(i, native)) out.push(i);
  }
  while (out.length && out[out.length - 1] === "-") out.pop();
  return out;
}

export class PopupMenu {
  readonly panel: HTMLElement;
  private readonly list: HTMLElement;
  private rows: Array<{ item: MenuCommand; node: HTMLButtonElement }> = [];
  private subs: Array<{ sub: SubMenu; node: HTMLButtonElement; menu: PopupMenu }> = [];
  private key = "";
  private openSub: PopupMenu | null = null;
  private subTop = 0;
  private floor: number | null = null;
  onClose: (() => void) | null = null;

  constructor(
    private readonly host: MenuHost,
    private readonly parent: PopupMenu | null = null,
    standalone = false,
  ) {
    this.panel = el<HTMLElement>(
      `<div class="fl-menu" role="menu" hidden><div class="fl-menu-list" role="none"></div><div class="fl-menu-more" aria-hidden="true">${MORE}</div></div>`,
    );
    this.list = q(this.panel, ".fl-menu-list");
    (document.getElementById("overlay-root") ?? document.body).appendChild(this.panel);
    this.panel.addEventListener("contextmenu", (e) => e.preventDefault());
    this.panel.addEventListener("pointerdown", (e) => {
      if ((e.target as Element).closest(".fl-menu-item")) e.preventDefault();
    });
    this.list.addEventListener(
      "scroll",
      () => {
        if (this.list.scrollTop !== this.subTop) this.closeSub();
        this.showMore();
      },
      { passive: true },
    );
    if (standalone)
      document.addEventListener(
        "pointerdown",
        (e) => {
          if (this.isOpen && !this.contains(e.target as Node)) this.close();
        },
        true,
      );
  }

  get isOpen(): boolean {
    return !this.panel.hidden;
  }

  contains(t: Node): boolean {
    return this.panel.contains(t) || !!this.openSub?.contains(t);
  }

  setItems(items: MenuItem[]): void {
    const key = JSON.stringify(items);
    if (key === this.key) return;
    this.key = key;
    this.closeSub();
    for (const s of this.subs) s.menu.panel.remove();
    this.list.replaceChildren();
    this.rows = [];
    this.subs = [];
    for (const item of items) {
      if (item === "-") {
        this.list.appendChild(el<HTMLElement>('<div class="fl-menu-sep" role="separator"></div>'));
        continue;
      }
      if (isSub(item)) {
        const node = el<HTMLButtonElement>(
          `<button class="fl-menu-item fl-menu-sub" role="menuitem" aria-haspopup="menu" type="button"><span class="fl-menu-check"></span><span class="fl-menu-label"></span><span class="fl-menu-keys">${CHEVRON}</span></button>`,
        );
        setText(q(node, ".fl-menu-label"), item.label);
        const menu = new PopupMenu(this.host, this);
        menu.setItems(item.items);
        node.addEventListener("pointerenter", () => this.showSub(menu, node));
        node.addEventListener("click", () => this.showSub(menu, node));
        this.subs.push({ sub: item, node, menu });
        this.list.appendChild(node);
        continue;
      }
      const node = el<HTMLButtonElement>(
        `<button class="fl-menu-item" role="menuitem" type="button"><span class="fl-menu-check">${CHECK}</span><span class="fl-menu-label"></span><span class="fl-menu-keys"></span></button>`,
      );
      setText(q(node, ".fl-menu-label"), item.label);
      setText(q(node, ".fl-menu-keys"), keyLabel(item.keys));
      node.addEventListener("pointerenter", () => this.closeSub());
      node.addEventListener("click", () => {
        this.root().close();
        this.host.run(item.id);
      });
      this.rows.push({ item, node });
      this.list.appendChild(node);
    }
  }

  private root(): PopupMenu {
    let m: PopupMenu = this;
    while (m.parent) m = m.parent;
    return m;
  }

  items(): HTMLButtonElement[] {
    return Array.from(this.list.children).filter((n): n is HTMLButtonElement => n instanceof HTMLButtonElement && !n.disabled);
  }

  deepest(): PopupMenu {
    let m: PopupMenu = this;
    while (m.openSub?.isOpen) m = m.openSub;
    return m;
  }

  openSubAt(row: HTMLElement): PopupMenu | null {
    const s = this.subs.find((x) => x.node === row);
    if (!s) return null;
    this.showSub(s.menu, row);
    return s.menu;
  }

  leave(): boolean {
    const p = this.parent;
    if (!p) return false;
    const row = p.subs.find((x) => x.menu === this)?.node;
    p.closeSub();
    row?.focus();
    return true;
  }

  private showSub(menu: PopupMenu, row: HTMLElement): void {
    if (this.openSub === menu && menu.isOpen) return;
    this.closeSub();
    this.openSub = menu;
    this.subTop = this.list.scrollTop;
    setClass(row, "is-open", true);
    menu.onClose = () => setClass(row, "is-open", false);
    menu.openBeside(row.getBoundingClientRect());
  }

  private closeSub(): void {
    const s = this.openSub;
    this.openSub = null;
    s?.close();
  }

  openAt(x: number, y: number): void {
    this.floor = barFloor();
    this.refresh();
    this.panel.style.visibility = "hidden";
    this.panel.hidden = false;
    this.panel.style.maxHeight = `${menuCap(this.floor)}px`;
    this.list.scrollTop = 0;
    const { width: w, height: h } = this.panel.getBoundingClientRect();
    const fitsRight = x + w <= window.innerWidth - MENU_PAD;
    const fitsBelow = y + h <= window.innerHeight - MENU_PAD;
    const left = Math.max(MENU_PAD, Math.min(fitsRight ? x : x - w, window.innerWidth - w - MENU_PAD));
    const top = Math.max(this.floor, Math.min(fitsBelow ? y : y - h, window.innerHeight - h - MENU_PAD));
    this.panel.style.left = `${Math.round(left)}px`;
    this.panel.style.top = `${Math.round(top)}px`;
    this.showMore(true);
    this.panel.style.visibility = "";
  }

  openUnder(x: number, y: number): void {
    this.floor = y;
    this.refresh();
    this.panel.style.visibility = "hidden";
    this.panel.hidden = false;
    this.panel.style.maxHeight = `${menuCap(y)}px`;
    this.list.scrollTop = 0;
    const w = this.panel.offsetWidth;
    const left = Math.max(MENU_PAD, Math.min(x, window.innerWidth - w - MENU_PAD));
    this.panel.style.left = `${Math.round(left)}px`;
    this.panel.style.top = `${Math.round(y)}px`;
    this.showMore(true);
    this.panel.style.visibility = "";
  }

  private openBeside(row: DOMRect): void {
    this.refresh();
    this.panel.style.visibility = "hidden";
    this.panel.hidden = false;
    const floor = this.root().floor;
    this.panel.style.maxHeight = floor === null ? "" : `${menuCap(floor)}px`;
    this.list.scrollTop = 0;
    const w = this.panel.offsetWidth;
    const h = this.panel.offsetHeight;
    const right = row.right - 2;
    const left = row.left - w + 2;
    const x = right + w <= window.innerWidth - MENU_PAD ? right : Math.max(MENU_PAD, left);
    const y = Math.max(floor ?? MENU_PAD, Math.min(row.top - MENU_PAD, window.innerHeight - h - MENU_PAD));
    this.panel.style.left = `${Math.round(x)}px`;
    this.panel.style.top = `${Math.round(y)}px`;
    this.showMore(true);
    this.panel.style.visibility = "";
  }

  private showMore(instant = false): void {
    const l = this.list;
    const more = this.root().floor !== null && !this.panel.hidden && l.scrollHeight - l.clientHeight - l.scrollTop > 1;
    if (instant) setClass(this.panel, "no-fade", true);
    setClass(this.panel, "has-more", more);
    if (instant) {
      void getComputedStyle(this.panel.lastElementChild ?? this.panel).opacity;
      setClass(this.panel, "no-fade", false);
    }
  }

  private refresh(): void {
    for (const r of this.rows) {
      const off = !this.host.enabled(r.item.id);
      if (r.node.disabled !== off) r.node.disabled = off;
      const on = this.host.checked(r.item.id);
      setClass(r.node, "is-checked", on);
      if (r.node.getAttribute("role") !== (on ? "menuitemcheckbox" : "menuitem")) r.node.setAttribute("role", on ? "menuitemcheckbox" : "menuitem");
    }
  }

  close(): void {
    this.closeSub();
    if (this.panel.hidden) return;
    this.panel.hidden = true;
    this.onClose?.();
  }
}

export class MenuBar {
  private readonly bars: Array<{ btn: HTMLButtonElement; menu: PopupMenu; def: MenuDef }> = [];
  private openIndex = -1;
  private returnTo: HTMLElement | null = null;
  private typed = "";
  private typedAt = 0;
  private altLone = false;
  private barBack: HTMLElement | null = null;

  constructor(host: HTMLElement, menuHost: MenuHost, defs: MenuDef[]) {
    setClass(host, "fl-menubar", true);
    if (host.getAttribute("role") !== "menubar") host.setAttribute("role", "menubar");
    for (const def of defs) {
      const btn = el<HTMLButtonElement>('<button class="fl-menu-btn" type="button" aria-haspopup="menu"></button>');
      setText(btn, def.label);
      host.appendChild(btn);
      const menu = new PopupMenu(menuHost);
      menu.setItems(itemsOf(def));
      const idx = this.bars.length;
      menu.onClose = () => {
        if (this.openIndex !== idx) return;
        const inside = !!document.activeElement?.closest(".fl-menu");
        const back = this.returnTo;
        this.openIndex = -1;
        setClass(btn, "is-open", false);
        this.returnTo = null;
        if (inside && back?.isConnected) back.focus();
      };
      btn.addEventListener("pointerdown", (e) => {
        if (e.button !== 0) return;
        e.preventDefault();
        if (this.openIndex === idx) this.close();
        else this.open(idx);
      });
      btn.addEventListener("pointerenter", () => {
        if (this.openIndex >= 0 && this.openIndex !== idx) this.open(idx);
      });
      this.bars.push({ btn, menu, def });
    }
    document.addEventListener(
      "pointerdown",
      (e) => {
        if (this.openIndex < 0) return;
        const m = this.bars[this.openIndex];
        const t = e.target as Node;
        if (m && !m.menu.contains(t) && !m.btn.contains(t)) this.close();
      },
      true,
    );
    window.addEventListener("blur", () => this.close());
    window.addEventListener("resize", () => this.close());
    document.addEventListener("keydown", (e) => this.key(e), true);
    document.addEventListener("keyup", (e) => this.altUp(e), true);
    document.addEventListener("pointerdown", () => {
      this.altLone = false;
    }, true);
    window.addEventListener("blur", () => {
      this.altLone = false;
      setClass(document.documentElement, "is-menu-mnemonics", false);
    });
  }

  get isOpen(): boolean {
    return this.openIndex >= 0;
  }

  private altUp(e: KeyboardEvent): void {
    if (e.key !== "Alt") return;
    setClass(document.documentElement, "is-menu-mnemonics", false);
    if (!this.altLone) return;
    this.altLone = false;
    const first = this.bars[0];
    if (this.openIndex >= 0 || anyDialogOpen() || !first) return;
    e.preventDefault();
    const from = document.activeElement;
    this.barBack = from instanceof HTMLElement && !this.bars.some((b) => b.btn === from) ? from : this.barBack;
    first.btn.focus();
  }

  private leaveBar(): void {
    const back = this.barBack;
    this.barBack = null;
    if (back?.isConnected && back !== document.body) back.focus();
    else (document.activeElement as HTMLElement | null)?.blur();
  }

  private key(e: KeyboardEvent): void {
    const stop = (): void => {
      e.preventDefault();
      e.stopPropagation();
    };
    if (e.key === "Alt") {
      if (!e.repeat && !MAC && this.openIndex < 0 && !anyDialogOpen() && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
        this.altLone = true;
        setClass(document.documentElement, "is-menu-mnemonics", true);
      }
      return;
    }
    this.altLone = false;
    const n = this.bars.length;
    if (!n) return;
    if (this.openIndex < 0) {
      if (anyDialogOpen() || e.ctrlKey || e.metaKey) return;
      const at = this.bars.findIndex((b) => b.btn === document.activeElement);
      if (at >= 0 && !e.altKey && !e.shiftKey) {
        const focus = (i: number): void => this.bars[(i + n) % n]?.btn.focus();
        if (e.key === "ArrowRight") return stop(), focus(at + 1);
        if (e.key === "ArrowLeft") return stop(), focus(at - 1);
        if (e.key === "Home") return stop(), focus(0);
        if (e.key === "End") return stop(), focus(-1);
        if (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Enter" || e.key === " ") return stop(), this.open(at, true);
        if (e.key === "Escape") return stop(), this.leaveBar();
        if (e.key.length === 1 && /\S/.test(e.key)) {
          const hit = this.bars.findIndex((b) => (b.btn.textContent ?? "").trim().charAt(0).toLowerCase() === e.key.toLowerCase());
          if (hit >= 0) {
            stop();
            this.open(hit, true);
          }
          return;
        }
      }
      if (e.key === "F10" && !e.altKey && !e.shiftKey) return stop(), this.open(0, true);
      if (!e.altKey || e.shiftKey || MAC || !/^Key[A-Z]$/.test(e.code)) return;
      const letter = e.code.slice(3).toLowerCase();
      const hit = this.bars.findIndex((b) => (b.btn.textContent ?? "").trim().charAt(0).toLowerCase() === letter);
      if (hit < 0) return;
      stop();
      this.open(hit, true);
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const bar = this.bars[this.openIndex];
    if (!bar) return;
    const cur = bar.menu.deepest();
    const items = cur.items();
    const at = items.findIndex((x) => x === document.activeElement);
    const go = (i: number): void => {
      if (items.length) items[(i + items.length) % items.length]?.focus();
    };
    if (e.key === "ArrowDown") {
      stop();
      go(at + 1);
    } else if (e.key === "ArrowUp") {
      stop();
      go(at < 0 ? -1 : at - 1);
    } else if (e.key === "Home") {
      stop();
      go(0);
    } else if (e.key === "End") {
      stop();
      go(-1);
    } else if (e.key === "ArrowRight") {
      stop();
      const row = items[at];
      const sub = row ? cur.openSubAt(row) : null;
      if (sub) sub.items()[0]?.focus();
      else this.open((this.openIndex + 1) % n, true);
    } else if (e.key === "ArrowLeft") {
      stop();
      if (!cur.leave()) this.open((this.openIndex + n - 1) % n, true);
    } else if ((e.key === "Enter" || e.key === " ") && at >= 0) {
      stop();
      const row = items[at];
      if (!row) return;
      const sub = cur.openSubAt(row);
      if (sub) sub.items()[0]?.focus();
      else row.click();
    } else if (e.key === "Escape") {
      stop();
      if (!cur.leave()) this.close();
    } else if (e.key === "Tab") {
      stop();
      this.close();
    } else if (e.key.length === 1 && /\S/.test(e.key) && !e.shiftKey) {
      stop();
      const now = performance.now();
      const word = now - this.typedAt < 700 ? this.typed + e.key.toLowerCase() : e.key.toLowerCase();
      this.typed = word;
      this.typedAt = now;
      const starts = (x: HTMLElement): boolean => (x.querySelector(".fl-menu-label")?.textContent ?? "").trim().toLowerCase().startsWith(word);
      const from = word.length === 1 ? at + 1 : Math.max(0, at);
      for (let k = 0; k < items.length; k++) {
        const x = items[(from + k) % items.length];
        if (x && starts(x)) {
          x.focus();
          break;
        }
      }
    }
  }

  open(i: number, keyboard = false): void {
    const from = document.activeElement;
    const keep = this.returnTo;
    this.shut();
    this.returnTo = keep ?? (keyboard && from instanceof HTMLElement && !from.closest(".fl-menu") ? from : null);
    const b = this.bars[i];
    if (!b) return;
    b.menu.setItems(itemsOf(b.def));
    this.openIndex = i;
    setClass(b.btn, "is-open", true);
    const r = b.btn.getBoundingClientRect();
    b.menu.openUnder(r.left, r.bottom + MENU_PAD);
    if (keyboard) b.menu.items()[0]?.focus();
  }

  private shut(): void {
    if (this.openIndex < 0) return;
    const b = this.bars[this.openIndex];
    this.openIndex = -1;
    if (!b) return;
    setClass(b.btn, "is-open", false);
    b.menu.close();
  }

  close(): void {
    const inside = !!document.activeElement?.closest(".fl-menu");
    this.shut();
    const back = this.returnTo;
    this.returnTo = null;
    if (inside && back && back.isConnected) back.focus();
  }
}

const itemsOf = (def: MenuDef): MenuItem[] => trimMenu(typeof def.items === "function" ? def.items() : def.items, false);
