import type { ConsentChoice, ConsentRequest } from "../dock/adapter";
import type { Engine } from "../engine";
import { registerAgentCommands } from "../engine/agent";
import { WINDOW_ID } from "../engine/session";
import { shellEntries } from "./menus";
import { dockShown, menusInWindow, setDockShown, setMenusInWindow, IS_MAC } from "./prefs";
import { ACCENTS, readAccent, readTheme, setAccent, setTheme, THEME_CHOICES, type ThemePref } from "./themes";
import { toast } from "./toast";

type Add = (request: ConsentRequest) => void;
type Withdraw = (id: string) => void;

const listeners: Array<{ add: Add; withdraw: Withdraw }> = [];
const pending = new Map<string, ConsentRequest>();

function post(path: string, body: unknown): Promise<Response> {
  return fetch(path, { method: "POST", credentials: "same-origin", headers: { "content-type": "application/json" }, body: JSON.stringify(body) });
}

export const consentFeed = {
  subscribe(add: Add, withdraw: Withdraw): void {
    listeners.push({ add, withdraw });
    for (const r of pending.values()) add(r);
  },
  async answer(id: string, choice: ConsentChoice): Promise<void> {
    pending.delete(id);
    await post(`/api/agent/consent/${encodeURIComponent(id)}`, { choice }).catch(() => undefined);
  },
};

function data<T>(e: Event): T | null {
  try {
    return JSON.parse((e as MessageEvent<string>).data) as T;
  } catch {
    return null;
  }
}

const SHELL_GROUP: Record<string, string> = { edit: "Edit", view: "View", window: "Window", app: "FormLedger", help: "Help" };
const SHELL_RISKY = new Set(["app.quit", "window.close", "app.reload"]);

function registerShell(engine: Engine, inApp: () => boolean): void {
  for (const s of shellEntries()) {
    if (engine.commands.get(s.id)) continue;
    engine.commands.register({ id: s.id, label: () => s.label, group: () => SHELL_GROUP[s.id.split(".")[0] ?? ""] ?? "Window", mutates: false, risky: SHELL_RISKY.has(s.id), enabled: () => inApp() && s.enabled(), run: () => s.run() });
  }
  const prefs = () => ({ theme: readTheme(), accent: readAccent(), dock: dockShown(), ...(IS_MAC ? { menusInWindow: menusInWindow() } : {}), themes: THEME_CHOICES.map(([id]) => id), accents: ACCENTS.map((a) => a.id) });
  engine.commands.register({ id: "prefs.get", label: () => "Read the preferences", group: () => "Preferences", mutates: false, run: prefs });
  engine.commands.register({
    id: "prefs.set",
    label: () => "Change the preferences",
    group: () => "Preferences",
    description: "Theme, accent, the agent dock and, on macOS, menus in the window. The app lock is account.lock.",
    mutates: false,
    params: {
      theme: { type: "string", enum: THEME_CHOICES.map(([id]) => id) },
      accent: { type: "string", enum: ACCENTS.map((a) => a.id) },
      dock: { type: "boolean" },
      ...(IS_MAC ? { menusInWindow: { type: "boolean" as const } } : {}),
    },
    run: (p) => {
      if (typeof p?.theme === "string") setTheme(p.theme as ThemePref);
      if (typeof p?.accent === "string") setAccent(p.accent);
      if (typeof p?.dock === "boolean") setDockShown(p.dock);
      if (IS_MAC && typeof p?.menusInWindow === "boolean") setMenusInWindow(p.menusInWindow);
      return prefs();
    },
  });
}

function plain(v: unknown): unknown {
  if (v === undefined) return { ok: true };
  try {
    return JSON.parse(JSON.stringify(v)) as unknown;
  } catch {
    return String(v);
  }
}

export function mountAgentBridge(engine: Engine): void {
  const inApp = () => engine.state.get("screen") === "app";
  registerAgentCommands(engine.commands, engine.api, inApp);
  registerShell(engine, inApp);

  let source: EventSource | null = null;
  let timer = 0;
  let sent = "";
  const push = () => {
    window.clearTimeout(timer);
    timer = window.setTimeout(() => {
      if (!source) return;
      const commands = engine.commands.catalogue().filter((c) => engine.commands.get(c.id)?.hidden?.() !== true).map((c) => ({ ...c, enabled: engine.commands.get(c.id)?.enabled?.() !== false }));
      const body = JSON.stringify({ commands });
      if (body === sent) return;
      sent = body;
      void fetch("/api/agent/window/catalogue", { method: "POST", credentials: "same-origin", headers: { "content-type": "application/json" }, body }).catch(() => {
        sent = "";
      });
    }, 250);
  };
  const before = engine.commands.onChange;
  engine.commands.onChange = () => {
    before?.();
    push();
  };
  engine.state.watch("me", () => push());
  engine.state.watch("route", () => push());

  const live = (detail: unknown) => document.dispatchEvent(new CustomEvent("formledger:live", { detail }));

  const run = async (job: string, id: string, params: Record<string, unknown>) => {
    const c = engine.commands.get(id);
    if (c?.mutates !== false) toast({ id: "agent-run", tone: "info", message: `An agent ran ${c ? c.label() : id}.` });
    try {
      const out = await engine.commands.invoke(id, params);
      await post("/api/agent/window/result", { job, ok: true, result: plain(out) });
      if (c?.mutates !== false) live({ by: "agent", command: id });
    } catch (e) {
      await post("/api/agent/window/result", { job, ok: false, error: e instanceof Error ? e.message : String(e) }).catch(() => undefined);
    }
    push();
  };

  const open = () => {
    if (source) return;
    const es = new EventSource("/api/live?window=1");
    source = es;
    es.addEventListener("hello", () => {
      sent = "";
      push();
    });
    es.addEventListener("change", (e) => {
      const d = data<{ window?: string; by?: string; area?: string }>(e);
      if (!d || d.window === WINDOW_ID) return;
      live(d);
      if (d.by === "agent") toast({ id: "agent-live", tone: "info", message: `An agent changed ${d.area ?? "the books"}.` });
    });
    es.addEventListener("command", (e) => {
      const d = data<{ job: string; id: string; params?: Record<string, unknown> }>(e);
      if (d) void run(d.job, d.id, d.params ?? {});
    });
    es.addEventListener("consent", (e) => {
      const d = data<ConsentRequest>(e);
      if (!d || pending.has(d.id)) return;
      pending.set(d.id, d);
      for (const l of listeners) l.add(d);
    });
    es.addEventListener("consent-closed", (e) => {
      const d = data<{ id: string }>(e);
      if (!d) return;
      pending.delete(d.id);
      for (const l of listeners) l.withdraw(d.id);
    });
  };
  const close = () => {
    source?.close();
    source = null;
    sent = "";
  };
  engine.state.watch("screen", (screen) => (screen === "app" ? open() : close()), { immediate: true });
}
