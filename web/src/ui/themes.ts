export type ThemePref = "dark" | "light" | "auto";

export interface Accent {
  id: string;
  label: string;
}

export const THEME_KEY = "formledger.theme";
export const ACCENT_KEY = "formledger.accent";

export const THEME_CHOICES: ReadonlyArray<readonly [ThemePref, string]> = [
  ["dark", "Dark"],
  ["light", "Light"],
  ["auto", "Match the system"],
];

export const ACCENTS: readonly Accent[] = [
  { id: "violet", label: "Violet" },
  { id: "orange", label: "Orange" },
  { id: "blue", label: "Blue" },
  { id: "green", label: "Green" },
  { id: "rose", label: "Rose" },
  { id: "amber", label: "Amber" },
];

const LIGHT_META = "#f3f1ed";
const DARK_META = "#08080a";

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

export function readTheme(): ThemePref {
  const v = read(THEME_KEY);
  return v === "dark" || v === "light" || v === "auto" ? v : "auto";
}

export function readAccent(): string {
  const v = read(ACCENT_KEY);
  return ACCENTS.some((a) => a.id === v) ? (v as string) : "violet";
}

const systemLight = (): boolean => matchMedia("(prefers-color-scheme: light)").matches;

function setAttrIfChanged(el: Element, name: string, value: string): void {
  if (el.getAttribute(name) !== value) el.setAttribute(name, value);
}

export function applyTheme(pref: ThemePref = readTheme(), accent: string = readAccent()): void {
  const d = document.documentElement;
  const light = pref === "light" || (pref === "auto" && systemLight());
  setAttrIfChanged(d, "data-theme", light ? "light" : "dark");
  setAttrIfChanged(d, "data-theme-pref", pref);
  setAttrIfChanged(d, "data-accent", accent);
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
  if (meta && meta.content !== (light ? LIGHT_META : DARK_META)) meta.content = light ? LIGHT_META : DARK_META;
  document.querySelectorAll<HTMLElement>("[data-theme-choice]").forEach((b) => setAttrIfChanged(b, "aria-checked", b.dataset.themeChoice === pref ? "true" : "false"));
  document.dispatchEvent(new CustomEvent("formledger:appearance", { detail: { theme: pref, accent } }));
}

export function setTheme(pref: ThemePref): void {
  write(THEME_KEY, pref);
  applyTheme(pref, readAccent());
}

export function setAccent(id: string): void {
  if (!ACCENTS.some((a) => a.id === id)) return;
  write(ACCENT_KEY, id);
  applyTheme(readTheme(), id);
}

let watching = false;

export function followSystem(): void {
  if (watching) return;
  watching = true;
  matchMedia("(prefers-color-scheme: light)").addEventListener("change", () => {
    if (readTheme() === "auto") applyTheme("auto", readAccent());
  });
}
