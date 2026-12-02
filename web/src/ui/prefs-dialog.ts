import type { Engine } from "../engine";
import { h, setAttr } from "./dom";
import { iconNode } from "./icons";
import { prefSections } from "./prefs";
import "../styles/prefs-dialog.css";

const SVG = "http://www.w3.org/2000/svg";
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
  const rail = h("div", { class: "cv-prefs-rail" }, nav);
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
    const card = h("section", { class: "cv-prefs-sec", attrs: { id: `prefs-${s.id}`, role: "tabpanel", "aria-labelledby": `prefs-tab-${s.id}` } }, h("h3", { class: "cv-prefs-sechead" }, h("span", { class: "cv-prefs-secicon" }, iconNode(s.icon)), h("span", { class: "cv-prefs-seclabel", text: s.title })), h("div", { class: "cv-prefs-secbody" }, ...s.body));
    card.hidden = true;
    tab.addEventListener("click", () => show(s.id));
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

  function show(id: string): void {
    if (!cards.has(id)) return;
    if (current !== id) {
      current = id;
      for (const [key, card] of cards) {
        const on = key === id;
        if (card.hidden === on) card.hidden = !on;
      }
      for (const [key, tab] of tabs) {
        const on = key === id;
        if (tab.classList.contains("is-active") !== on) tab.classList.toggle("is-active", on);
        setAttr(tab, "aria-selected", String(on));
        setAttr(tab, "tabindex", on ? "0" : "-1");
      }
      if (pages.scrollTop !== 0) pages.scrollTop = 0;
    }
    redraw();
  }

  const press = () => {
    const on = String(dialog.open);
    for (const g of gears()) setAttr(g, "aria-expanded", on);
  };

  const shut = () => {
    if (dialog.open) dialog.close();
  };

  nav.addEventListener("keydown", (e) => {
    if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
    const list = [...tabs.values()];
    const at = list.indexOf(document.activeElement as HTMLButtonElement);
    if (at < 0) return;
    e.preventDefault();
    const next = list[(at + (e.key === "ArrowDown" ? 1 : list.length - 1)) % list.length];
    if (!next) return;
    next.focus();
    for (const [key, tab] of tabs) if (tab === next) show(key);
  });
  dialog.addEventListener("keydown", (e) => {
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
  window.addEventListener("resize", redraw);
  engine.state.watch("route", shut);
  engine.state.watch("screen", (screen) => {
    if (screen !== "app") shut();
  });

  const first = sections[0]?.id ?? "";
  show(first);

  return {
    open(section) {
      if (!dialog.open) dialog.showModal();
      show(section && cards.has(section) ? section : current || first);
      press();
      tabs.get(current)?.focus();
      redraw();
    },
    close: shut,
    isOpen: () => dialog.open,
  };
}
