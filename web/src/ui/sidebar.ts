import { byId, h, setAttr } from "./dom";

const MIN = 180;
const MAX = 420;
const HIDE_UNDER = 120;
const WIDTH_KEY = "formledger.sidebar";
const HIDDEN_KEY = "formledger.sidebarHidden";
const VAR = "--sidebar-w";
const ARROW = '<svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor" aria-hidden="true"><path d="M15.41 7.41L14 6l-6 6 6 6 1.41-1.41L10.83 12z"/></svg>';

const app = (): HTMLElement => byId("app");
const hidden = (): boolean => app().dataset.sidebar === "hidden";
let own: number | null = null;
let seam: HTMLElement;
let tab: HTMLButtonElement;

function save(): void {
  try {
    if (own === null) localStorage.removeItem(WIDTH_KEY);
    else localStorage.setItem(WIDTH_KEY, `${own}px`);
    localStorage.setItem(HIDDEN_KEY, hidden() ? "1" : "0");
  } catch {
    return;
  }
}

function width(): number {
  return own ?? (parseFloat(getComputedStyle(app()).getPropertyValue(VAR)) || 264);
}

function size(to: number | null): void {
  own = to === null ? null : Math.round(Math.max(MIN, Math.min(MAX, to)));
  if (own === null) app().style.removeProperty(VAR);
  else app().style.setProperty(VAR, `${own}px`);
  setAttr(seam, "aria-valuenow", String(width()));
}

function hide(on: boolean): void {
  setAttr(app(), "data-sidebar", on ? "hidden" : null);
  const say = on ? "Show the side panel" : "Hide the side panel";
  setAttr(tab, "title", say);
  setAttr(tab, "aria-label", say);
}

export function toggleSidebar(): void {
  hide(!hidden());
  save();
}

export function mountSidebar(): void {
  seam = h("div", { class: "sidebar-seam", attrs: { role: "separator", "aria-orientation": "vertical", "aria-label": "Resize the side panel", tabindex: "0", "aria-valuemin": String(MIN), "aria-valuemax": String(MAX), title: "Drag to resize, double-click to reset" } });
  tab = h("button", { class: "sidebar-tab", attrs: { type: "button" } });
  tab.innerHTML = ARROW;
  app().append(seam, tab);
  let kept = NaN;
  let shut = false;
  try {
    kept = parseFloat(localStorage.getItem(WIDTH_KEY) ?? "");
    shut = localStorage.getItem(HIDDEN_KEY) === "1";
  } catch {
    kept = NaN;
  }
  size(Number.isFinite(kept) ? kept : null);
  hide(shut);
  tab.addEventListener("click", toggleSidebar);
  seam.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    seam.setPointerCapture(e.pointerId);
    seam.classList.add("is-dragging");
    const was = own;
    const from = width();
    const move = (ev: PointerEvent): void => {
      const to = from + ev.clientX - e.clientX;
      if (to < HIDE_UNDER) {
        size(was);
        hide(true);
        end();
        return;
      }
      size(to);
    };
    const end = (): void => {
      seam.classList.remove("is-dragging");
      seam.removeEventListener("pointermove", move);
      seam.removeEventListener("pointerup", end);
      seam.removeEventListener("pointercancel", end);
      save();
    };
    seam.addEventListener("pointermove", move);
    seam.addEventListener("pointerup", end);
    seam.addEventListener("pointercancel", end);
  });
  seam.addEventListener("dblclick", () => {
    size(null);
    save();
  });
  seam.addEventListener("keydown", (e) => {
    const step = e.shiftKey ? 32 : 8;
    const to = e.key === "ArrowRight" ? width() + step : e.key === "ArrowLeft" ? width() - step : e.key === "Home" ? MIN : e.key === "End" ? MAX : e.key === "Enter" ? null : undefined;
    if (to === undefined) return;
    e.preventDefault();
    size(to);
    save();
  });
}
