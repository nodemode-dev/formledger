export interface ProviderEntry { id: string; kind: "preset" | "custom"; name: string; base_url: string; model: string; key_ref: string }
export interface Preset { id: string; name: string; base_url: string; local: boolean }
export interface ProvidersState {
  providers: { active: string; list: ProviderEntry[] };
  assistant: { enabled: boolean };
  presets: Preset[];
  keys: { store: string; backend: string };
  has_key: Record<string, boolean>;
  key_last4?: Record<string, string>;
  error: string;
}
export interface ToolCall { id: string; name: string; arguments: string }
export interface Turn { role: "user" | "assistant" | "tool"; content: string; tool_calls?: ToolCall[]; tool_call_id?: string }
export interface Tool { name: string; description: string; parameters?: unknown }
export interface Reply { text: string; tool_calls: ToolCall[]; provider: string; model: string }

export class ProviderError extends Error {}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = body === undefined
    ? { method, credentials: "same-origin" }
    : { method, credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
  const res = await fetch(path, init);
  const said = (await res.json().catch(() => ({}))) as { error?: { message?: unknown } };
  if (!res.ok) throw new ProviderError(typeof said.error?.message === "string" ? said.error.message : `${path}: ${res.status}`);
  return said as T;
}

export const providersApi = {
  get: () => call<ProvidersState>("GET", "/api/providers"),
  save: (providers: ProvidersState["providers"], assistant: ProvidersState["assistant"]) => call<ProvidersState>("PUT", "/api/providers", { providers, assistant }),
  setKey: (id: string, key: string) => call<ProvidersState>("PUT", `/api/providers/${encodeURIComponent(id)}/key`, { key }),
  models: (id: string) => call<{ models: Array<{ id: string; messages: boolean }> }>("GET", `/api/providers/${encodeURIComponent(id)}/models`),
  turn: (messages: Turn[], tools: Tool[]) => call<Reply>("POST", "/api/assistant", { messages, tools }),
};
