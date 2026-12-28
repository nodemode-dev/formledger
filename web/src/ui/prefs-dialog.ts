import type { Engine } from "../engine";
import { h, setAttr } from "./dom";
import { iconNode } from "./icons";
import { prefSections } from "./prefs";
import { PREFS_OPEN_EVENT } from "./prefs-company";
import "../styles/prefs-dialog.css";

const SVG = "http://www.w3.org/2000/svg";
const FOLD = '<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 6l-6 6 6 6M19 6l-6 6 6 6"/></svg>';
const RAIL_KEY = "formledger.prefsRailCollapsed";
const SPOT_KEY = "formledger.prefsSpot";
const SPY_MUTE = 700;
const FOCUSABLE = ":is(button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]):not([tabindex='-1'])";

export interface PrefsDialog {
  open(section?: string): void;
  close(): void;
  isOpen(): boolean;
}

export function mountPrefsDialog(engine: Engine): PrefsDialog {
  const sections = prefSections(engine);
  const close = h("button", { class: "cv-prefs-close", attrs: { type: "button", "aria-label": "Close Preferences", title: "Close" } }, iconNode("close"));
  const head = h("header", { class: "cv-prefs-head" }, h("span", { class: "cv-prefs-headicon" }, iconNode("settings")), h("h2", { class: "cv-prefs-title", text: "Preferences", attrs: { id: "prefs-title" } }), close);
  const pages = h("div", { class: "cv-prefs-pages" });
  const done = h("button", { class: "btn btn--primary", text: "Done", attrs: { type: "button" } });
  const foot = h("footer", { class: "cv-prefs-foot" }, done);
  const nav = h("nav", { class: "cv-prefs-nav", attrs: { role: "tablist", "aria-label": "Preferences sections", "aria-orientation": "vertical" } });
  const foldRail = h("button", { class: "cv-prefs-fold", attrs: { type: "button" } });
  foldRail.innerHTML = FOLD;
  const rail = h("div", { class: "cv-prefs-rail" }, nav, foldRail);
  const wire = document.createElementNS(SVG, "svg");
  wire.setAttribute("class", "cv-prefs-wire");
  wire.setAttribute("aria-hidden", "true");
  const shade = document.createElementNS(SVG, "path");
  shade.setAttribute("class", "cv-prefs-wire-shade");
  const line = document.createElementNS(SVG, "path");
  line.setAttribute("class", "cv-prefs-wire-line");
  wire.append(shade, line);
  const port = h("span", { class: "cv-prefs-port", attrs: { "aria-hidden": "true" } });
  const dialog = h("dialog", { class: "cv-prefs-dlg", attrs: { "aria-labelledby": "prefs-title" } }, rail, head, pages, foot, port);
  dialog.append(wire);

  const tabs = new Map<string, HTMLButtonElement>();
  const cards = new Map<string, HTMLElement>();
  for (const s of sections) {
    const tab = h("button", { class: "cv-prefs-railtab", attrs: { type: "button", role: "tab", id: `prefs-tab-${s.id}`, "aria-controls": `prefs-${s.id}`, "aria-selected": "false", tabindex: "-1", title: s.title } }, h("span", { class: "cv-prefs-tabicon" }, iconNode(s.icon)), h("span", { class: "cv-prefs-tablabel", text: s.title }));
    const card = h("section", { class: "cv-prefs-sec", attrs: { id: `prefs-${s.id}`, role: "tabpanel", "aria-labelledby": `prefs-tab-${s.id}` } }, h("h3", { class: "cv-prefs-secrow" }, h("button", { class: "cv-prefs-sechead", attrs: { type: "button", "aria-expanded": "true" } }, h("span", { class: "cv-prefs-secicon" }, iconNode(s.icon)), h("span", { class: "cv-prefs-seclabel", text: s.title }), iconNode("chevron", "cv-prefs-chev"))), h("div", { class: "cv-prefs-secbody" }, ...s.body));
    card.querySelector(".cv-prefs-sechead")?.addEventListener("click", () => fold(s.id));
    tab.addEventListener("click", () => show(s.id, "smooth"));
    tabs.set(s.id, tab);
    cards.set(s.id, card);
    nav.append(tab);
    pages.append(card);
  }
  document.body.append(dialog);

  let current = "";
  let wireFrame = 0;
  let wireD = "";
  let portY = -1;
  const gears = () => document.querySelectorAll<HTMLElement>("[data-prefs-open][aria-haspopup='dialog']");

  const draw = () => {
    if (!dialog.open) return;
    const tab = tabs.get(current);
    const frame = dialog.getBoundingClientRect();
    if (!tab || !frame.width) return;
    const strip = nav.getBoundingClientRect();
    let at = tab.getBoundingClientRect();
    if (at.top < strip.top || at.bottom > strip.bottom) {
      nav.scrollTop += at.top < strip.top ? at.top - strip.top - 6 : at.bottom - strip.bottom + 6;
      at = tab.getBoundingClientRect();
    }
    const railBox = rail.getBoundingClientRect();
    const headBox = head.getBoundingClientRect();
    const toY = Math.round(headBox.bottom - frame.top);
    const fromX = Math.round(at.right - frame.left);
    const fromY = Math.round(at.top - frame.top + at.height / 2);
    const edge = railBox.right - frame.left;
    const trunk = Math.round(edge - edge * 0.45);
    const dy = toY - fromY;
    const r = 10;
    const dir = dy > 0 ? 1 : -1;
    const d =
      Math.abs(dy) < 2 * r
        ? `M ${fromX} ${fromY} H ${trunk} V ${toY} H -7`
        : `M ${fromX} ${fromY} H ${trunk - r} a ${r} ${r} 0 0 ${dir > 0 ? 1 : 0} ${r} ${dir * r} V ${toY - dir * r} a ${r} ${r} 0 0 ${dir > 0 ? 0 : 1} ${r} ${dir * r} H -7`;
    if (d !== wireD) {
      wireD = d;
      shade.setAttribute("d", d);
      line.setAttribute("d", d);
    }
    if (toY !== portY) {
      portY = toY;
      port.style.transform = `translateY(${toY}px)`;
    }
  };

  const redraw = () => {
    if (wireFrame) return;
    wireFrame = requestAnimationFrame(() => {
      wireFrame = 0;
      draw();
    });
  };

  function mark(id: string): void {
    if (current === id) return;
    current = id;
    for (const [key, card] of cards) if (card.classList.contains("is-current") !== (key === id)) card.classList.toggle("is-current", key === id);
    for (const [key, tab] of tabs) {
      const on = key === id;
      if (tab.classList.contains("is-active") !== on) tab.classList.toggle("is-active", on);
      setAttr(tab, "aria-selected", String(on));
      setAttr(tab, "tabindex", on ? "0" : "-1");
    }
    redraw();
  }

  function fold(id: string): void {
    const card = cards.get(id);
    const body = card?.querySelector<HTMLElement>(".cv-prefs-secbody");
    if (!card || !body) return;
    body.hidden = !body.hidden;
    card.classList.toggle("is-folded", body.hidden);
    setAttr(card.querySelector(".cv-prefs-sechead") as Element, "aria-expanded", String(!body.hidden));
    redraw();
    spy();
  }

  let spyMuted = 0;
  let spyFrame = 0;

  function show(id: string, behavior: ScrollBehavior = "auto"): void {
    const card = cards.get(id);
    if (!card) return;
    mark(id);
    if (card.classList.contains("is-folded")) fold(id);
    if (!dialog.open) return;
    spyMuted = performance.now() + SPY_MUTE;
    const top = card.getBoundingClientRect().top - pages.getBoundingClientRect().top + pages.scrollTop - 12;
    pages.scrollTo({ top, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : behavior });
    redraw();
  }

  function spy(): void {
    if (spyFrame) return;
    spyFrame = requestAnimationFrame(() => {
      spyFrame = 0;
      if (!pages.clientHeight || performance.now() < spyMuted) return;
      const edge = pages.getBoundingClientRect().top + 24;
      const all = [...cards];
      let best = all[0]?.[0] ?? "";
      if (pages.scrollHeight > pages.clientHeight + 4 && pages.scrollTop + pages.clientHeight >= pages.scrollHeight - 2) best = all[all.length - 1]?.[0] ?? best;
      else for (const [key, card] of all) if (card.getBoundingClientRect().top <= edge) best = key;
      if (best) mark(best);
    });
  }

  let offset = { x: 0, y: 0 };
  let kept = { x: 0, y: 0 };
  try {
    const was = JSON.parse(localStorage.getItem(SPOT_KEY) ?? "{}") as { x?: unknown; y?: unknown };
    if (typeof was.x === "number" && typeof was.y === "number") kept = { x: was.x, y: was.y };
  } catch {
    kept = { x: 0, y: 0 };
  }

  function move(x: number, y: number): void {
    const box = dialog.getBoundingClientRect();
    if (!box.width) return;
    const left = box.left - offset.x;
    const top = box.top - offset.y;
    offset = {
      x: Math.min(Math.max(x, 48 - box.width - left), window.innerWidth - 48 - left),
      y: Math.min(Math.max(y, -top), window.innerHeight - 44 - top),
    };
    dialog.style.translate = offset.x || offset.y ? `${offset.x}px ${offset.y}px` : "";
  }

  head.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || (e.target as Element).closest("button")) return;
    const at = { ...offset };
    const drag = (ev: PointerEvent) => move(at.x + ev.clientX - e.clientX, at.y + ev.clientY - e.clientY);
    const drop = () => {
      head.removeEventListener("pointermove", drag);
      head.removeEventListener("pointerup", drop);
      head.removeEventListener("pointercancel", drop);
      kept = { ...offset };
      try {
        localStorage.setItem(SPOT_KEY, JSON.stringify(kept));
      } catch {
        return;
      }
    };
    head.setPointerCapture(e.pointerId);
    head.addEventListener("pointermove", drag);
    head.addEventListener("pointerup", drop);
    head.addEventListener("pointercancel", drop);
  });

  const paintRail = (small: boolean) => {
    dialog.classList.toggle("is-rail-collapsed", small);
    const say = small ? "Expand tabs" : "Collapse tabs";
    setAttr(foldRail, "title", say);
    setAttr(foldRail, "aria-label", say);
    setAttr(foldRail, "aria-expanded", String(!small));
  };
  let small = false;
  try {
    small = localStorage.getItem(RAIL_KEY) === "1";
  } catch {
    small = false;
  }
  paintRail(small);
  foldRail.addEventListener("click", () => {
    small = !small;
    paintRail(small);
    redraw();
    try {
      localStorage.setItem(RAIL_KEY, small ? "1" : "0");
    } catch {
      return;
    }
  });
  pages.addEventListener("scroll", spy, { passive: true });

  const press = () => {
    const on = String(dialog.open);
    for (const g of gears()) setAttr(g, "aria-expanded", on);
  };

  const shut = () => {
    if (dialog.open) dialog.close();
  };

  nav.addEventListener("keydown", (e) => {
    if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    const list = [...tabs.values()];
    const at = list.indexOf(document.activeElement as HTMLButtonElement);
    if (at < 0) return;
    const to = e.key === "ArrowDown" ? at + 1 : e.key === "ArrowUp" ? at - 1 : e.key === "Home" ? 0 : e.key === "End" ? -1 : NaN;
    const next = list[(to + list.length) % list.length];
    if (!next) return;
    e.preventDefault();
    for (const [key, tab] of tabs) if (tab === next) show(key, "smooth");
    next.focus({ preventScroll: true });
  });
  dialog.addEventListener("keydown", (e) => {
    if (e.key === "," && (e.ctrlKey || e.metaKey)) {
      e.preventDefault();
      e.stopPropagation();
      shut();
      return;
    }
    if (e.key !== "Tab") return;
    const list = [...dialog.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => !el.closest("[hidden]") && el.getClientRects().length > 0);
    const first = list[0];
    const last = list[list.length - 1];
    if (!first || !last) return;
    if (e.shiftKey && (document.activeElement === first || !dialog.contains(document.activeElement))) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  });
  dialog.addEventListener("click", (e) => {
    if (e.target === dialog) shut();
  });
  dialog.addEventListener("close", press);
  close.addEventListener("click", shut);
  done.addEventListener("click", shut);
  new ResizeObserver(redraw).observe(dialog);
  window.addEventListener("resize", () => {
    move(offset.x, offset.y);
    redraw();
  });
  engine.state.watch("route", shut);
  engine.state.watch("screen", (screen) => {
    if (screen !== "app") shut();
  });

  const first = sections[0]?.id ?? "";
  mark(first);

  return {
    open(section) {
      if (!dialog.open) {
        dialog.showModal();
        move(kept.x, kept.y);
        document.dispatchEvent(new CustomEvent(PREFS_OPEN_EVENT));
      }
      if (section && cards.has(section)) show(section);
      press();
      tabs.get(current)?.focus({ preventScroll: true });
      redraw();
    },
    close: shut,
    isOpen: () => dialog.open,
  };
}
