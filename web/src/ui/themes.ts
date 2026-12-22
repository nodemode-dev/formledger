export type ThemePref = string;

export interface Accent {
  id: string;
  label: string;
}

export interface Theme {
  id: string;
  label: string;
  light: boolean;
}

export const THEME_KEY = "formledger.theme";
export const ACCENT_KEY = "formledger.accent";
export const DEFAULT_THEME = "form-dark";
export const DEFAULT_ACCENT = "violet";

export const THEMES: readonly Theme[] = [
  { id: "form-dark", label: "FORM-DARK", light: false },
  { id: "studio", label: "Studio Dark", light: false },
  { id: "nodemode-dark", label: "NodeMode Dark", light: false },
  { id: "family-light", label: "Light", light: true },
  { id: "github-dark", label: "GitHub Dark", light: false },
  { id: "midnight", label: "Midnight Blue", light: false },
  { id: "forest", label: "Forest", light: false },
  { id: "ember", label: "Ember", light: false },
  { id: "violet", label: "Violet Haze", light: false },
  { id: "slate", label: "Slate", light: false },
  { id: "mono", label: "Mono Ink", light: false },
  { id: "sand", label: "Sand", light: true },
  { id: "ocean", label: "Deep Ocean", light: false },
  { id: "rose", label: "Rose Noir", light: false },
  { id: "terminal", label: "Terminal Green", light: false },
  { id: "contrast", label: "High Contrast", light: false },
  { id: "amoled", label: "AMOLED Black", light: false },
  { id: "paper", label: "Paper", light: true },
  { id: "mist", label: "Mist", light: true },
  { id: "sage", label: "Sage", light: true },
  { id: "blossom", label: "Blossom", light: true },
  { id: "graphite", label: "Graphite", light: false },
  { id: "dusk", label: "Dusk", light: false },
  { id: "fjord", label: "Fjord", light: false },
  { id: "aurora", label: "Aurora", light: false },
  { id: "cocoa", label: "Cocoa", light: false },
  { id: "dark", label: "FormLedger Dark", light: false },
  { id: "light", label: "FormLedger Light", light: true },
];

const OWN = new Set(["dark", "light"]);
export const themeIsOwn = (t: Theme): boolean => OWN.has(t.id);

export const THEME_CHOICES: ReadonlyArray<readonly [ThemePref, string]> = [["auto", "Match the system"], ...THEMES.map((t) => [t.id, t.label] as const)];

export function isThemePref(v: unknown): v is ThemePref {
  return v === "auto" || THEMES.some((t) => t.id === v);
}

export function themeIsLight(pref: ThemePref): boolean {
  return pref === "auto" ? systemLight() : THEMES.find((t) => t.id === pref)?.light === true;
}

export function accentInk(hex: string): "#000000" | "#ffffff" {
  const h = hex.trim().replace("#", "");
  const full = h.length === 3 ? h.split("").map((c) => c + c).join("") : h.slice(0, 6);
  const n = parseInt(full, 16);
  if (Number.isNaN(n)) return "#ffffff";
  const lin = (c: number): number => {
    const s = c / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  const lum = 0.2126 * lin((n >> 16) & 255) + 0.7152 * lin((n >> 8) & 255) + 0.0722 * lin(n & 255);
  return (lum + 0.05) / 0.05 >= 1.05 / (lum + 0.05) ? "#000000" : "#ffffff";
}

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
  return isThemePref(v) ? v : DEFAULT_THEME;
}

export function readAccent(): string {
  const v = read(ACCENT_KEY);
  return ACCENTS.some((a) => a.id === v) ? (v as string) : DEFAULT_ACCENT;
}

function systemLight(): boolean {
  return matchMedia("(prefers-color-scheme: light)").matches;
}

function setAttrIfChanged(el: Element, name: string, value: string | null): void {
  if (value === null) {
    if (el.hasAttribute(name)) el.removeAttribute(name);
  } else if (el.getAttribute(name) !== value) el.setAttribute(name, value);
}

export function applyTheme(pref: ThemePref = readTheme(), accent: string = readAccent()): void {
  const d = document.documentElement;
  const light = themeIsLight(pref);
  const mode = light ? "light" : "dark";
  setAttrIfChanged(d, "data-theme", mode);
  setAttrIfChanged(d, "data-skin", pref === "auto" || OWN.has(pref) ? null : pref);
  setAttrIfChanged(d, "data-theme-pref", pref);
  setAttrIfChanged(d, "data-accent", accent);
  const styles = getComputedStyle(d);
  const ink = accentInk(styles.getPropertyValue("--accent"));
  if (d.style.getPropertyValue("--accent-contrast") !== ink) d.style.setProperty("--accent-contrast", ink);
  const ground = styles.getPropertyValue("--ground").trim() || (light ? LIGHT_META : DARK_META);
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
  if (meta && meta.content !== ground) meta.content = ground;
  document.querySelectorAll<HTMLElement>("[data-theme-choice]").forEach((b) => {
    const choice = b.dataset.themeChoice;
    const on = choice === "auto" ? pref === "auto" : pref !== "auto" && choice === mode;
    setAttrIfChanged(b, "aria-checked", on ? "true" : "false");
  });
  document.dispatchEvent(new CustomEvent("formledger:appearance", { detail: { theme: pref, accent } }));
}

export function setTheme(pref: ThemePref): void {
  if (!isThemePref(pref)) return;
  write(THEME_KEY, pref);
  applyTheme(pref, readAccent());
}

export function setMode(mode: "dark" | "light" | "auto"): void {
  const pref = readTheme();
  if (mode === "auto") setTheme("auto");
  else if (pref === "auto" || themeIsLight(pref) !== (mode === "light")) setTheme(mode === "light" ? "light" : DEFAULT_THEME);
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
