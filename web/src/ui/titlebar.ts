import { h, setAttr } from "./dom";

type Win = Window & { __FORMLEDGER_TITLEBAR?: string; __FORMLEDGER_TITLEBAR_SETTING?: boolean };
const w = window as Win;

export const TITLEBAR_EVENT = "formledger:titlebar";

export const desktopTitlebar = (): boolean => w.__FORMLEDGER_TITLEBAR === "desktop";

export const titlebarSettingShown = (): boolean => w.__FORMLEDGER_TITLEBAR_SETTING === true;

export async function setDesktopTitlebar(on: boolean): Promise<boolean> {
  if (!titlebarSettingShown()) return false;
  try {
    const { invoke } = await import("@tauri-apps/api/core");
    const got = await invoke<{ desktop: boolean }>("titlebar_set", { desktop: on });
    w.__FORMLEDGER_TITLEBAR = got.desktop ? "desktop" : "own";
    setAttr(document.documentElement, "data-titlebar", w.__FORMLEDGER_TITLEBAR);
    document.dispatchEvent(new CustomEvent(TITLEBAR_EVENT));
    return got.desktop === on;
  } catch {
    return false;
  }
}

const SVG = (body: string): string => `<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true">${body}</svg>`;
const MIN = SVG('<path d="M3.5 8.5h9"/>');
const MAX = SVG('<rect x="3.5" y="3.5" width="9" height="9" rx="0.5"/>');
const RESTORE = SVG('<rect x="3.5" y="5.5" width="7" height="7" rx="0.5"/><path d="M5.5 5.5v-2h7v7h-2"/>');
const CLOSE = SVG('<path d="M4 4l8 8M12 4l-8 8"/>');
const EDGES = ["North", "South", "East", "West", "NorthEast", "NorthWest", "SouthEast", "SouthWest"] as const;

type TauriWindow = import("@tauri-apps/api/window").Window;

function button(kind: string, label: string, icon: string): HTMLButtonElement {
  const b = h("button", { class: `fl-titlebar__btn fl-titlebar__btn--${kind}`, attrs: { type: "button", title: label, "aria-label": label } });
  b.innerHTML = icon;
  return b;
}

export function mountTitlebar(host: HTMLElement): void {
  const mode = document.documentElement.getAttribute("data-titlebar");
  if (mode !== "own" && mode !== "desktop") return;
  const icon = h("img", { class: "fl-titlebar__icon", attrs: { src: "/favicon.png", alt: "", width: "16", height: "16", "data-tauri-drag-region": "" } });
  const title = h("span", { class: "fl-titlebar__title", text: "FormLedger", attrs: { "data-tauri-drag-region": "" } });
  const min = button("min", "Minimize", MIN);
  const max = button("max", "Maximize", MAX);
  const close = button("close", "Close", CLOSE);
  const controls = h("div", { class: "fl-titlebar__controls", attrs: { role: "group", "aria-label": "Window" } }, min, max, close);
  host.prepend(icon);
  host.append(title, controls);
  setAttr(host, "data-tauri-drag-region", "");
  const edges = h("div", { class: "fl-titlebar-edges", attrs: { "aria-hidden": "true" } }, ...EDGES.map((d) => h("div", { class: "fl-titlebar-edge", attrs: { "data-dir": d } })));
  document.body.append(edges);

  const win = import("@tauri-apps/api/window").then((m) => m.getCurrentWindow());
  const act = (fn: (x: TauriWindow) => Promise<unknown>) => (): void => void win.then(fn).catch(() => undefined);
  let maximized = false;
  const paint = (): void => {
    void win.then((x) => x.isMaximized()).then((on) => {
      if (on === maximized) return;
      maximized = on;
      max.innerHTML = on ? RESTORE : MAX;
      const label = on ? "Restore" : "Maximize";
      setAttr(max, "title", label);
      setAttr(max, "aria-label", label);
      setAttr(document.documentElement, "data-maximized", on ? "" : null);
    }).catch(() => undefined);
  };
  min.addEventListener("click", act((x) => x.minimize()));
  max.addEventListener("click", act((x) => x.toggleMaximize()));
  close.addEventListener("click", act((x) => x.close()));
  for (const edge of edges.children) {
    edge.addEventListener("pointerdown", (e) => {
      if ((e as PointerEvent).button !== 0) return;
      const dir = (edge as HTMLElement).dataset.dir as Parameters<TauriWindow["startResizeDragging"]>[0];
      void win.then((x) => x.startResizeDragging(dir)).catch(() => undefined);
    });
  }
  window.addEventListener("resize", paint, { passive: true });
  paint();
}
