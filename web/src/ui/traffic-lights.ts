const ATTR = "data-fl-lights";

export function watchTrafficLights(): void {
  const root = document.documentElement;
  if (!root.hasAttribute(ATTR)) return;
  let asked = 0;
  const check = (): void => {
    const turn = ++asked;
    void import("@tauri-apps/api/window")
      .then(({ getCurrentWindow }) => getCurrentWindow().isFullscreen())
      .then((full) => {
        if (turn !== asked) return;
        const want = full ? "full" : "inset";
        if (root.getAttribute(ATTR) !== want) root.setAttribute(ATTR, want);
      })
      .catch(() => undefined);
  };
  window.addEventListener("resize", check, { passive: true });
  check();
}
