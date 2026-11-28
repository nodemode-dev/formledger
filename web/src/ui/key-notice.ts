import type { Engine } from "../engine";
import type { Me } from "../engine/session";
import { byId, h, setText } from "./dom";
import "../styles/key-notice.css";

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

export function mountKeyNotice(engine: Engine): void {
  const path = h("code", { class: "keynote__path" });
  const confirm = h("button", { class: "btn btn--primary keynote__ok", attrs: { type: "button" }, text: "I have backed up the key" });
  const panel = h(
    "aside",
    { class: "keynote", attrs: { role: "region", "aria-label": "Back up your encryption key", "data-ref": "key-notice", hidden: "" } },
    h("strong", { text: "Your books are encrypted. Back up the key." }),
    h("span", { text: "FormLedger made this key and keeps it in:" }),
    path,
    h("span", { text: "Losing the key loses the books: without it nobody can read this ledger, not even you." }),
    h("span", {
      class: "keynote__how",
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
  const row = (label: string, value: HTMLElement) => h("div", { class: "keyfacts__row" }, h("dt", { class: "keyfacts__label", text: label }), value);
  const enc = h("dd", { class: "keyfacts__value" });
  const where = h("dd", { class: "keyfacts__value" });
  const backed = h("dd", { class: "keyfacts__value" });
  const box = h(
    "section",
    { class: "keyfacts", attrs: { "aria-label": "Encryption", "data-ref": "key-facts" } },
    h("strong", { text: "Encryption" }),
    h("dl", { class: "keyfacts__list" }, row("Books", enc), row("Key file", where), row("Backed up", backed)),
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
