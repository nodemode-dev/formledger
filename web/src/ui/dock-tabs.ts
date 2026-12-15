import { termuxAllow, termuxCheck, termuxRun, termuxState } from "../android";
import type { CommandParam, Commands } from "../engine/commands";
import { providersApi, type ProvidersState, type Tool, type Turn } from "../engine/providers";
import type { DockAppTab } from "../dock/adapter";
import { dockIcon } from "../dock/icons";
import { h, setText } from "./dom";
import { PROVIDERS_EVENT, providersChanged } from "./prefs-assistant";

const mark = (id: string, name: string): string => `<span class="fl-own-mark" data-own-tab="${id}">${dockIcon(name, 14)}</span>`;

export function openOwnTab(id: string): void {
  requestAnimationFrame(() => document.querySelector<HTMLElement>(`.ft-dock-tab [data-own-tab="${id}"]`)?.closest<HTMLButtonElement>(".ft-dock-tab")?.click());
}

const LEFT_OUT = /^(edit\.|window\.|dock\.install\.|session\.|tokens\.|invite\.|account\.|prefs\.set$|app\.quit$|app\.reload$|view\.assistant$|view\.desktop-titlebar$)/;
const MAX_ROUNDS = 6;
const toolName = (id: string): string => id.replace(/[^A-Za-z0-9_-]/g, "_").slice(0, 64);

function schema(params: Record<string, CommandParam> | undefined): unknown {
  const properties: Record<string, unknown> = {};
  const required: string[] = [];
  for (const [name, p] of Object.entries(params ?? {})) {
    properties[name] = { type: p.type, ...(p.description ? { description: p.description } : {}), ...(p.enum ? { enum: p.enum } : {}), ...(p.min !== undefined ? { minimum: p.min } : {}), ...(p.max !== undefined ? { maximum: p.max } : {}) };
    if (p.required) required.push(name);
  }
  return { type: "object", properties, ...(required.length ? { required } : {}) };
}

function offered(commands: Commands): { tools: Tool[]; byName: Map<string, string> } {
  const byName = new Map<string, string>();
  const tools = commands.list()
    .filter((c) => !LEFT_OUT.test(c.id) && c.enabled?.() !== false && c.hidden?.() !== true)
    .slice(0, 120)
    .map((c) => {
      const name = toolName(c.id);
      byName.set(name, c.id);
      const said = [c.label().replace(/\.\.\.$/, ""), c.description, c.when, c.mutates === false ? "" : "Changes the books; the person approves it first."].filter(Boolean).join(". ");
      return { name, description: said, parameters: schema(c.params) };
    });
  return { tools, byName };
}

export interface AssistantHost { commands: Commands; openSettings(): void }

export function assistantTab(host: AssistantHost): DockAppTab {
  return {
    id: "assistant",
    label: "Assistant",
    icon: mark("assistant", "providers"),
    mount: (pane) => {
      const now = h("p", { class: "field__hint", attrs: { "aria-live": "polite" } });
      const settings = h("button", { class: "btn", text: "Assistant settings", attrs: { type: "button" } });
      const log = h("div", { class: "fl-own-log", attrs: { role: "log" } });
      const input = h("textarea", { class: "input", attrs: { rows: "2", spellcheck: "true", placeholder: "Ask the assistant, for example: open the unpaid sales invoices", "aria-label": "Message to the assistant" } });
      const send = h("button", { class: "btn btn--primary", text: "Send", attrs: { type: "submit" } });
      const form = h("form", { class: "fl-own-ask" }, input, send);
      pane.append(h("div", { class: "fl-own" }, now, h("div", { class: "fl-own-buttons" }, settings), log, form));
      settings.addEventListener("click", () => host.openSettings());
      const turns: Turn[] = [];
      let busy = false;
      let ready = false;
      const line = (who: "you" | "model" | "did" | "fail", text: string): HTMLElement => {
        const p = h("p", { class: `fl-own-line is-${who}`, text });
        log.append(p);
        log.scrollTop = log.scrollHeight;
        return p;
      };
      const approve = (label: string): Promise<boolean> => new Promise((resolve) => {
        const yes = h("button", { class: "btn btn--primary", text: "Run it", attrs: { type: "button" } });
        const no = h("button", { class: "btn", text: "Skip", attrs: { type: "button" } });
        const row = h("div", { class: "fl-own-approve" }, h("span", { text: `The assistant wants to run ${label}.` }), yes, no);
        log.append(row);
        log.scrollTop = log.scrollHeight;
        const done = (ok: boolean): void => {
          row.remove();
          resolve(ok);
        };
        yes.addEventListener("click", () => done(true), { once: true });
        no.addEventListener("click", () => done(false), { once: true });
      });
      const paint = (s: ProvidersState): void => {
        const e = s.providers.list.find((x) => x.id === s.providers.active);
        ready = s.assistant.enabled && !!e && !!e.model;
        setText(now, !s.assistant.enabled ? "The assistant is off. Turn it on in Assistant settings."
          : !e ? "No provider is chosen yet. Choose one in Assistant settings."
            : !e.model ? "The provider has no model chosen yet. Choose one in Assistant settings."
              : `Answers come from ${e.name} (${e.model}).`);
        form.hidden = !s.assistant.enabled;
        send.disabled = busy || !ready;
      };
      document.addEventListener(PROVIDERS_EVENT, (ev) => paint((ev as CustomEvent<ProvidersState>).detail));
      providersApi.get().then(paint).catch((err: unknown) => setText(now, err instanceof Error ? err.message : String(err)));
      const ask = async (text: string): Promise<void> => {
        turns.push({ role: "user", content: text });
        line("you", text);
        for (let round = 0; round < MAX_ROUNDS; round++) {
          const { tools, byName } = offered(host.commands);
          const reply = await providersApi.turn(turns, tools);
          turns.push({ role: "assistant", content: reply.text, ...(reply.tool_calls.length ? { tool_calls: reply.tool_calls } : {}) });
          if (reply.text) line("model", reply.text);
          if (!reply.tool_calls.length) return;
          for (const call of reply.tool_calls) {
            const id = byName.get(call.name) ?? "";
            const cmd = host.commands.get(id);
            let result = "not available now";
            if (cmd) {
              const label = cmd.label().replace(/\.\.\.$/, "");
              let args: Record<string, unknown> = {};
              try {
                const parsed: unknown = call.arguments.trim() ? JSON.parse(call.arguments) : {};
                if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) args = parsed as Record<string, unknown>;
              } catch {
                args = {};
              }
              if (cmd.mutates !== false && !(await approve(label))) {
                result = "the person declined";
                line("fail", `Skipped ${label}.`);
              } else {
                try {
                  const out = await host.commands.invoke(id, args);
                  result = JSON.stringify(out ?? { ok: true }).slice(0, 8000);
                  line("did", `Ran ${label}.`);
                } catch (err) {
                  result = err instanceof Error ? err.message : String(err);
                  line("fail", `Could not run ${label}: ${result}`);
                }
              }
            }
            turns.push({ role: "tool", tool_call_id: call.id, content: result });
          }
        }
      };
      form.addEventListener("submit", (ev) => {
        ev.preventDefault();
        const text = input.value.trim();
        if (!text || busy || !ready) return;
        input.value = "";
        busy = true;
        send.disabled = true;
        void ask(text)
          .catch((err: unknown) => line("fail", err instanceof Error ? err.message : String(err)))
          .finally(() => {
            busy = false;
            send.disabled = !ready;
          });
      });
      input.addEventListener("keydown", (ev) => {
        if (ev.key === "Enter" && !ev.shiftKey) {
          ev.preventDefault();
          form.requestSubmit();
        }
      });
    },
  };
}

const toBase = (typed: string): string => {
  let a = typed.trim().replace(/\/+$/, "");
  if (a && !/^https?:\/\//i.test(a)) a = `http://${a}`;
  return a && !/\/v1$/.test(a) ? `${a}/v1` : a;
};
const shown = (base: string): string => base.replace(/\/v1$/, "");

export function ollamaTab(openSettings: () => void): DockAppTab {
  return {
    id: "ollama-address",
    label: "Ollama",
    icon: mark("ollama-address", "ollama"),
    mount: (pane) => {
      const address = h("input", { class: "input", attrs: { id: "fl-ollama-address", type: "url", inputmode: "url", autocomplete: "off", spellcheck: "false", dir: "ltr", placeholder: "http://192.168.1.20:11434" } });
      const show = h("button", { class: "btn", text: "Show its models", attrs: { type: "submit" } });
      const form = h("form", { class: "fl-own-address" }, h("label", { text: "Server address", attrs: { for: "fl-ollama-address" } }), address, show);
      const say = h("p", { class: "field__hint", text: "Ollama on a computer on your network, or in Termux on this device, is reached by its address.", attrs: { "aria-live": "polite" } });
      const list = h("div", { class: "fl-own-list" });
      const settings = h("button", { class: "btn", text: "Assistant settings", attrs: { type: "button" } });
      pane.append(h("div", { class: "fl-own" }, form, say, list, h("div", { class: "fl-own-buttons" }, settings)));
      settings.addEventListener("click", openSettings);
      const rows = new Map<string, HTMLButtonElement>();
      let state: ProvidersState | null = null;
      const paint = (models: string[]): void => {
        const keep = new Set(models);
        for (const [m, use] of rows) if (!keep.has(m)) { use.parentElement?.remove(); rows.delete(m); }
        const e = state?.providers.list.find((x) => x.id === "ollama");
        for (const m of models) {
          let use = rows.get(m);
          if (!use) {
            const b = h("button", { class: "btn", attrs: { type: "button" } });
            b.addEventListener("click", () => void choose(m));
            list.append(h("div", { class: "fl-own-row" }, h("span", { class: "fl-own-name", text: m }), b));
            rows.set(m, b);
            use = b;
          }
          const on = state?.providers.active === "ollama" && e?.model === m;
          setText(use, on ? "In use" : "Use");
          use.disabled = on;
        }
      };
      const save = async (change: (s: ProvidersState) => ProvidersState["providers"], enable = false): Promise<void> => {
        const s = state ?? (await providersApi.get());
        const next = await providersApi.save(change(s), enable ? { enabled: true } : s.assistant);
        state = next;
        providersChanged(next);
      };
      const choose = async (model: string): Promise<void> => {
        try {
          await save((s) => ({ active: "ollama", list: s.providers.list.map((x) => (x.id === "ollama" ? { ...x, model } : x)) }), true);
          paint([...rows.keys()]);
          setText(say, `The assistant now answers with ${model}.`);
        } catch (err) {
          setText(say, err instanceof Error ? err.message : String(err));
        }
      };
      const check = async (): Promise<void> => {
        const base = toBase(address.value);
        if (!base) return;
        show.disabled = true;
        setText(say, `Asking Ollama at ${shown(base)}.`);
        try {
          await save((s) => ({ ...s.providers, list: s.providers.list.map((x) => (x.id === "ollama" ? { ...x, base_url: base } : x)) }));
          const models = (await providersApi.models("ollama")).models.map((m) => m.id);
          address.value = shown(base);
          paint(models);
          setText(say, models.length ? "Choose the model the assistant uses." : `Ollama at ${shown(base)} has no models yet. Run ollama pull there, then show its models again.`);
        } catch {
          setText(say, `Nothing answers at ${shown(base)}. Start Ollama there, or change the address.`);
        } finally {
          show.disabled = false;
        }
      };
      form.addEventListener("submit", (ev) => {
        ev.preventDefault();
        void check();
      });
      providersApi.get().then((s) => {
        state = s;
        const e = s.providers.list.find((x) => x.id === "ollama");
        if (e && !address.value) address.value = shown(e.base_url);
      }).catch(() => undefined);
    },
  };
}

const TERMUX_AGENTS: ReadonlyArray<{ bin: string; label: string }> = [
  { bin: "claude", label: "Claude Code" },
  { bin: "codex", label: "Codex" },
  { bin: "opencode", label: "OpenCode" },
  { bin: "grok", label: "Grok Build" },
];

export function termuxTab(): DockAppTab {
  return {
    id: "termux",
    label: "Termux agents",
    icon: mark("termux", "termux"),
    mount: (pane) => {
      const say = h("p", { class: "field__hint", attrs: { "aria-live": "polite" } });
      const allow = h("button", { class: "btn", text: "Allow", attrs: { type: "button" } });
      const steps = h("ol", { class: "fl-own-steps" },
        h("li", {}, h("span", { text: "Allow FormLedger to run commands in Termux." }), " ", allow),
        h("li", {}, h("span", { text: "In Termux, run this line once, then check again:" }), " ", h("code", { text: "echo allow-external-apps=true >> ~/.termux/termux.properties && termux-reload-settings" })),
      );
      steps.hidden = true;
      const list = h("div", { class: "fl-own-list" });
      const rows = TERMUX_AGENTS.map((a) => {
        const start = h("button", { class: "btn", text: "Start", attrs: { type: "button" } });
        start.addEventListener("click", () => {
          void termuxRun(a.bin).then((ok) => {
            if (!ok) setText(say, `${a.label} could not be started in Termux.`);
          });
        });
        const row = h("div", { class: "fl-own-row" }, h("span", { class: "fl-own-name", text: a.label }), start);
        row.hidden = true;
        list.append(row);
        return { a, row };
      });
      const again = h("button", { class: "btn", text: "Check again", attrs: { type: "button" } });
      pane.append(h("div", { class: "fl-own" }, say, steps, list, h("div", { class: "fl-own-buttons" }, again)));
      const check = async (): Promise<void> => {
        setText(say, "Looking for Termux.");
        const st = await termuxState();
        if (!st.installed) {
          steps.hidden = true;
          for (const { row } of rows) row.hidden = true;
          setText(say, "Claude Code, Codex, OpenCode and Grok Build run on this device inside Termux. Install Termux from F-Droid or GitHub, then check again.");
          return;
        }
        allow.disabled = st.permission;
        if (!st.permission) {
          steps.hidden = false;
          setText(say, "Termux is installed. Two steps let FormLedger start agents in it:");
          return;
        }
        setText(say, "Asking Termux which agents it has.");
        const got = await termuxCheck();
        if (!got.ok) {
          steps.hidden = false;
          setText(say, "Termux did not answer. The second step below may be missing.");
          return;
        }
        steps.hidden = true;
        for (const { a, row } of rows) {
          const hide = !got.found.includes(a.bin);
          if (row.hidden !== hide) row.hidden = hide;
        }
        setText(say, got.found.length ? "Agents start in a new Termux session. Each one asks you to sign in the first time." : "Termux has none of Claude Code, Codex, OpenCode or Grok Build yet. Install one inside Termux, then check again.");
      };
      allow.addEventListener("click", () => void termuxAllow().then(() => check()));
      again.addEventListener("click", () => void check());
      void check();
    },
  };
}
