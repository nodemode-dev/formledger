import type { Engine } from "../engine";
import type { Me } from "../engine/session";
import { byId, h, setText } from "./dom";

export interface KeyState {
  encrypted: boolean;
  madeHere: boolean;
  path?: string;
  backedUp: boolean;
}

type KeyMe = Me & { key?: KeyState };

export function keyOf(me: Me | null | undefined): KeyState | null {
  if (!me || me.user.role !== "owner") return null;
  return (me as KeyMe).key ?? null;
}

const PANEL =
  "position:fixed;inset-block-end:var(--space-6);inset-inline-start:var(--space-6);z-index:var(--z-popover);inline-size:min(28rem,calc(100vw - 2 * var(--space-6)));" +
  "padding:var(--space-4);background:var(--surface);border:1px solid var(--border-strong);border-inline-start:3px solid var(--warning);border-radius:var(--radius);" +
  "display:grid;gap:var(--space-2);font-size:var(--text-sm);color:var(--text)";

export function mountKeyNotice(engine: Engine): void {
  const path = h("code", { attrs: { style: "overflow-wrap:anywhere;font-size:var(--text-xs)" } });
  const confirm = h("button", { class: "btn btn--primary", attrs: { type: "button", style: "justify-self:start" }, text: "I have backed up the key" });
  const panel = h(
    "aside",
    { attrs: { role: "region", "aria-label": "Back up your encryption key", "data-ref": "key-notice", style: PANEL, hidden: "" } },
    h("strong", { text: "Your books are encrypted. Back up the key." }),
    h("span", { text: "FormLedger made this key and keeps it in:" }),
    path,
    h("span", { text: "Losing the key loses the books: without it nobody can read this ledger, not even you." }),
    h("span", {
      attrs: { style: "color:var(--text-muted)" },
      text: "Copy that file to a password manager (open it in a text editor and save the one line as a secure note) or to an offline drive kept apart from this computer.",
    }),
    confirm,
  );
  byId("overlay-root").append(panel);
  const show = (me: Me | null) => {
    const k = keyOf(me);
    const on = engine.state.get("screen") === "app" && !!k && k.encrypted && k.madeHere && !k.backedUp;
    if (k?.path) setText(path, k.path);
    panel.hidden = !on;
  };
  confirm.addEventListener("click", async () => {
    confirm.disabled = true;
    try {
      const me = await engine.api.call<Me>("POST", "/api/me/key-backed-up");
      engine.state.set("me", me);
    } catch {
      confirm.disabled = false;
    }
  });
  engine.state.watch("me", show, { immediate: true });
  engine.state.watch("screen", () => show(engine.state.get("me")));
}

export function keyFacts(engine: Engine): HTMLElement {
  const row = (label: string, value: HTMLElement) => h("div", { attrs: { style: "display:contents" } }, h("dt", { attrs: { style: "color:var(--text-muted)" }, text: label }), value);
  const enc = h("dd", { attrs: { style: "margin:0" } });
  const where = h("dd", { attrs: { style: "margin:0;overflow-wrap:anywhere" } });
  const backed = h("dd", { attrs: { style: "margin:0" } });
  const box = h(
    "section",
    { attrs: { "aria-label": "Encryption", "data-ref": "key-facts", style: "margin-block-start:var(--space-6);display:grid;gap:var(--space-2);font-size:var(--text-sm)" } },
    h("strong", { text: "Encryption" }),
    h("dl", { attrs: { style: "display:grid;grid-template-columns:max-content 1fr;gap:var(--space-1) var(--space-4);margin:0" } }, row("Books", enc), row("Key file", where), row("Backed up", backed)),
  );
  engine.state.watch(
    "me",
    (me) => {
      const k = keyOf(me);
      box.hidden = !k;
      if (!k) return;
      setText(enc, k.encrypted ? "Encrypted at rest" : "Not encrypted");
      setText(where, k.path ?? "No key");
      setText(backed, !k.path ? "Not applicable" : k.madeHere ? (k.backedUp ? "Yes, confirmed by the owner" : "Not yet confirmed") : "Your own key file; keep your own backup");
    },
    { immediate: true },
  );
  return box;
}
