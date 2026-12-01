import { MAC, isCommand, isSub, keyParts, trimMenu, type MenuDef, type MenuHost, type MenuItem } from "./menu";

export const MENUS_IN_WINDOW_KEY = "formledger.menusInWindow";

export const inTauri = (): boolean => "__TAURI_INTERNALS__" in window;

export function menusInWindow(): boolean {
  try {
    return localStorage.getItem(MENUS_IN_WINDOW_KEY) === "1";
  } catch {
    return false;
  }
}

export function setMenusInWindow(on: boolean): void {
  try {
    localStorage.setItem(MENUS_IN_WINDOW_KEY, on ? "1" : "0");
  } catch {
    return;
  }
}

export const nativeMenusPossible = (): boolean => inTauri() && MAC;

export const wantsNativeMenus = (): boolean => nativeMenusPossible() && !menusInWindow();

const NAMES: Record<string, string> = {
  Mod: "CmdOrCtrl",
  Alt: "Alt",
  Shift: "Shift",
  Ctrl: "Ctrl",
  "=": "=",
  "-": "-",
  "[": "[",
  "]": "]",
  ",": ",",
  "\\": "\\",
  Delete: "Delete",
  Backspace: "Backspace",
  Escape: "Escape",
  Enter: "Enter",
  Tab: "Tab",
  Space: "Space",
  Plus: "Plus",
};

export function accelerator(combo: string | undefined): string | null {
  if (!combo) return null;
  const out: string[] = [];
  for (const p of keyParts(combo)) {
    const name = NAMES[p];
    if (name) out.push(name);
    else if (/^[A-Za-z0-9]$/.test(p)) out.push(p.toUpperCase());
    else if (/^F([1-9]|1[0-2])$/.test(p)) out.push(p);
    else return null;
  }
  return out.join("+");
}

export const PREDEFINED: Record<string, string> = {
  "app.about": "About",
  "app.services": "Services",
  "app.hide": "Hide",
  "app.hideOthers": "HideOthers",
  "app.showAll": "ShowAll",
  "app.quit": "Quit",
  "window.close": "CloseWindow",
  "edit.undo": "Undo",
  "edit.redo": "Redo",
  "edit.cut": "Cut",
  "edit.copy": "Copy",
  "edit.paste": "Paste",
  "edit.selectAll": "SelectAll",
  "view.fullscreen": "Fullscreen",
  "window.minimize": "Minimize",
  "window.maximize": "Maximize",
  "window.front": "BringAllToFront",
};

const MINIMAL = new Set(["app.about", "app.services", "app.hide", "app.hideOthers", "app.showAll", "app.quit", "window.close"]);

type Api = typeof import("@tauri-apps/api/menu");
interface Live {
  id: string;
  item: { setEnabled(on: boolean): Promise<void>; setChecked?(on: boolean): Promise<void> };
  check: boolean;
}

export class NativeMenus {
  private live: Live[] = [];
  private building = false;
  private again = false;
  private stateTimer = 0;

  constructor(
    private readonly host: MenuHost,
    private readonly menus: () => MenuDef[],
    private readonly minimal = false,
  ) {
    for (const ev of ["pointerup", "keyup", "focusin", "focusout", "hashchange"] as const)
      window.addEventListener(ev, () => {
        if (this.live.length) this.refresh();
      }, { passive: true });
  }

  async build(): Promise<void> {
    if (this.building) {
      this.again = true;
      return;
    }
    this.building = true;
    try {
      const api: Api = await import("@tauri-apps/api/menu");
      const live: Live[] = [];
      const make = async (spec: MenuItem): Promise<unknown> => {
        if (spec === "-") return api.PredefinedMenuItem.new({ item: "Separator" });
        if (isSub(spec)) {
          const inner = (await Promise.all(spec.items.map(make))).filter(Boolean);
          return api.Submenu.new({ text: spec.label, items: inner as never[] });
        }
        if (!isCommand(spec)) return null;
        const pre = PREDEFINED[spec.id];
        if (pre) {
          if (pre === "About") return api.PredefinedMenuItem.new({ item: { About: { name: "FormLedger", copyright: "Copyright 2026 NodeAgentc, Inc. Apache-2.0", license: "Apache-2.0" } }, text: spec.label });
          return api.PredefinedMenuItem.new({ item: pre as never, text: spec.label });
        }
        const acc = accelerator(spec.keys);
        const check = spec.check === true;
        const opts = {
          text: spec.label,
          enabled: this.host.enabled(spec.id),
          action: () => {
            this.host.run(spec.id);
            this.refresh();
          },
        };
        let item;
        if (check) {
          const copts = { ...opts, checked: this.host.checked(spec.id) };
          try {
            item = await api.CheckMenuItem.new(acc ? { ...copts, accelerator: acc } : copts);
          } catch {
            item = await api.CheckMenuItem.new(copts);
          }
        } else {
          try {
            item = await api.MenuItem.new(acc ? { ...opts, accelerator: acc } : opts);
          } catch {
            item = await api.MenuItem.new(opts);
          }
        }
        live.push({ id: spec.id, item, check });
        return item;
      };
      const top: unknown[] = [];
      for (const def of this.menus()) {
        const raw = typeof def.items === "function" ? def.items() : def.items;
        const list = trimMenu(this.minimal ? keepMinimal(raw) : raw, true);
        if (!list.length) continue;
        const items = (await Promise.all(list.map(make))).filter(Boolean);
        top.push(await api.Submenu.new({ text: def.label, items: items as never[] }));
      }
      const menu = await api.Menu.new({ items: top as never[] });
      await menu.setAsAppMenu();
      this.live = live;
      if (!this.minimal) document.documentElement.classList.add("has-native-menus");
    } finally {
      this.building = false;
      if (this.again) {
        this.again = false;
        void this.build();
      }
    }
  }

  refresh(): void {
    if (this.stateTimer) return;
    this.stateTimer = window.setTimeout(() => {
      this.stateTimer = 0;
      for (const { id, item, check } of this.live) {
        void item.setEnabled(this.host.enabled(id)).catch(() => undefined);
        if (check && item.setChecked) void item.setChecked(this.host.checked(id)).catch(() => undefined);
      }
    }, 150);
  }
}

function keepMinimal(items: MenuItem[]): MenuItem[] {
  const out: MenuItem[] = [];
  for (const i of items) {
    if (i === "-") out.push(i);
    else if (isCommand(i) && (MINIMAL.has(i.id) || (PREDEFINED[i.id] !== undefined && i.on !== "window"))) out.push(i);
  }
  return out;
}
