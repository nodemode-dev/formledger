import { providersApi, type ProviderEntry, type ProvidersState } from "../engine/providers";
import { h, setText } from "./dom";

export const PROVIDERS_EVENT = "formledger:providers";

export function providersChanged(s: ProvidersState): void {
  document.dispatchEvent(new CustomEvent<ProvidersState>(PROVIDERS_EVENT, { detail: s }));
}

const group = (label: string, ...content: HTMLElement[]): HTMLElement => h("section", { class: "prefs__group" }, h("h3", { class: "prefs__label", text: label }), ...content);
const note = (text: string): HTMLElement => h("p", { class: "prefs__note", text });
const field = (label: string, control: HTMLElement): HTMLElement => h("label", { class: "field prefs__field" }, h("span", { class: "field__label", text: label }), control);

function setValue(input: HTMLInputElement, value: string): void {
  if (document.activeElement !== input && input.value !== value) input.value = value;
}

function setDisabled(el: HTMLButtonElement | HTMLInputElement | HTMLSelectElement, off: boolean): void {
  if (el.disabled !== off) el.disabled = off;
}

const message = (err: unknown): string => (err instanceof Error ? err.message : String(err));

export function assistantPrefs(): HTMLElement[] {
  let state: ProvidersState | null = null;

  const enabled = h("input", { attrs: { type: "checkbox", role: "switch" } });
  const enabledRow = h("label", { class: "switch prefs__switch" }, enabled, h("span", { class: "switch__text", text: "Turn on the assistant" }));

  const active = h("select", { class: "input", attrs: { "aria-label": "Provider" } });
  const none = h("option", { text: "None chosen", attrs: { value: "" } });
  active.append(none);
  const options = new Map<string, HTMLOptionElement>();
  const base = h("input", { class: "input", attrs: { type: "url", autocomplete: "off", spellcheck: "false", dir: "ltr" } });
  const model = h("input", { class: "input", attrs: { type: "text", autocomplete: "off", spellcheck: "false", list: "prefs-models" } });
  const modelList = h("datalist", { attrs: { id: "prefs-models" } });
  const listModels = h("button", { class: "btn prefs__btn", text: "Show models", attrs: { type: "button" } });
  const key = h("input", { class: "input", attrs: { type: "password", autocomplete: "off", spellcheck: "false" } });
  const saveKey = h("button", { class: "btn prefs__btn", text: "Save key", attrs: { type: "button" } });
  const dropKey = h("button", { class: "btn btn--quiet prefs__btn", text: "Remove key", attrs: { type: "button" } });
  const dropOwn = h("button", { class: "btn btn--quiet prefs__btn", text: "Remove this provider", attrs: { type: "button" } });
  const keyState = h("p", { class: "prefs__note", attrs: { "aria-live": "polite" } });
  const said = h("p", { class: "prefs__note", attrs: { role: "status", "aria-live": "polite" } });
  const where = note("");
  const detail = h("div", { class: "prefs__stack" },
    field("Base URL", base),
    h("div", { class: "prefs__row" }, field("Model", model), listModels, modelList),
    h("div", { class: "prefs__row" }, field("Key", key), saveKey, dropKey),
    keyState,
    dropOwn,
  );

  const ownName = h("input", { class: "input", attrs: { type: "text", autocomplete: "off", maxlength: "80" } });
  const ownBase = h("input", { class: "input", attrs: { type: "url", autocomplete: "off", spellcheck: "false", dir: "ltr", placeholder: "https://example.com/v1" } });
  const ownModel = h("input", { class: "input", attrs: { type: "text", autocomplete: "off", spellcheck: "false" } });
  const ownAdd = h("button", { class: "btn prefs__btn", text: "Add provider", attrs: { type: "button" } });

  const chosen = (): ProviderEntry | undefined => state?.providers.list.find((e) => e.id === active.value);
  const local = (e: ProviderEntry): boolean => e.kind === "custom" || (state?.presets.find((p) => p.id === e.id)?.local ?? false);

  const paint = (s: ProvidersState): void => {
    state = s;
    if (enabled.checked !== s.assistant.enabled) enabled.checked = s.assistant.enabled;
    const keep = new Set(s.providers.list.map((e) => e.id));
    for (const [id, opt] of options) if (!keep.has(id)) { opt.remove(); options.delete(id); }
    for (const e of s.providers.list) {
      let opt = options.get(e.id);
      if (!opt) {
        opt = h("option", { attrs: { value: e.id } });
        options.set(e.id, opt);
        active.append(opt);
      }
      setText(opt, e.name);
    }
    if (document.activeElement !== active && active.value !== s.providers.active) active.value = s.providers.active;
    const e = chosen();
    detail.hidden = !e;
    if (e) {
      setValue(base, e.base_url);
      setDisabled(base, !local(e));
      setValue(model, e.model);
      dropOwn.hidden = e.kind !== "custom";
      const has = s.has_key[e.id] === true;
      const end = s.key_last4?.[e.id] ?? "";
      setText(keyState, has ? (end ? `A key is saved for this provider, ends ${end}.` : "A key is saved for this provider.") : local(e) ? "No key is saved. Ollama and LM Studio on this computer need none." : "No key is saved for this provider yet.");
      setDisabled(dropKey, !has);
    }
    setText(where, s.keys.store === "none"
      ? `Keys cannot be saved in this run: ${s.error || "the key store did not open"}.`
      : `Keys are kept in the ${s.keys.backend}, never in the books, never in a log, and are sent only to the provider they belong to.`);
    if (s.error && s.keys.store !== "none") setText(said, s.error);
  };

  const save = async (change: (s: ProvidersState) => Pick<ProvidersState, "providers" | "assistant">): Promise<void> => {
    try {
      const now = state ?? (await providersApi.get());
      const next = change(now);
      providersChanged(await providersApi.save(next.providers, next.assistant));
      setText(said, "");
    } catch (err) {
      setText(said, message(err));
      if (state) paint(state);
    }
  };
  const editChosen = (patch: Partial<ProviderEntry>): void => {
    const id = active.value;
    void save((s) => ({ assistant: s.assistant, providers: { active: s.providers.active, list: s.providers.list.map((e) => (e.id === id ? { ...e, ...patch } : e)) } }));
  };

  enabled.addEventListener("change", () => void save((s) => ({ providers: s.providers, assistant: { enabled: enabled.checked } })));
  active.addEventListener("change", () => void save((s) => ({ assistant: s.assistant, providers: { ...s.providers, active: active.value } })));
  base.addEventListener("change", () => editChosen({ base_url: base.value.trim() }));
  model.addEventListener("change", () => editChosen({ model: model.value.trim() }));
  listModels.addEventListener("click", () => {
    const id = active.value;
    if (!id) return;
    setDisabled(listModels, true);
    setText(said, "Asking the provider for its models.");
    providersApi.models(id)
      .then((r) => {
        modelList.replaceChildren(...r.models.map((m) => h("option", { attrs: { value: m.id } })));
        setText(said, r.models.length ? `${r.models.length} models. Type or pick one in Model.` : "The provider lists no models.");
      })
      .catch((err: unknown) => setText(said, message(err)))
      .finally(() => setDisabled(listModels, false));
  });
  const storeKey = (value: string): void => {
    const id = active.value;
    if (!id) return;
    setDisabled(saveKey, true);
    providersApi.setKey(id, value)
      .then((s) => {
        key.value = "";
        providersChanged(s);
        setText(said, value ? "The key is saved." : "The key is removed.");
      })
      .catch((err: unknown) => setText(said, message(err)))
      .finally(() => setDisabled(saveKey, false));
  };
  saveKey.addEventListener("click", () => {
    if (key.value.trim()) storeKey(key.value.trim());
  });
  key.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && key.value.trim()) storeKey(key.value.trim());
  });
  dropKey.addEventListener("click", () => storeKey(""));
  dropOwn.addEventListener("click", () => {
    const id = active.value;
    void providersApi.setKey(id, "").catch(() => undefined).finally(() =>
      void save((s) => ({ assistant: s.assistant, providers: { active: s.providers.active === id ? "" : s.providers.active, list: s.providers.list.filter((e) => e.id !== id) } })));
  });
  ownAdd.addEventListener("click", () => {
    const name = ownName.value.trim();
    const url = ownBase.value.trim();
    if (!name || !url) {
      setText(said, "A provider of your own needs a name and a base URL.");
      return;
    }
    const taken = new Set(state?.providers.list.map((e) => e.id) ?? []);
    let n = 1;
    while (taken.has(`custom-${n}`)) n++;
    const id = `custom-${n}`;
    const entry: ProviderEntry = { id, kind: "custom", name, base_url: url, model: ownModel.value.trim(), key_ref: `provider:${id}` };
    void save((s) => ({ assistant: s.assistant, providers: { active: id, list: [...s.providers.list, entry] } })).then(() => {
      ownName.value = "";
      ownBase.value = "";
      ownModel.value = "";
    });
  });

  document.addEventListener(PROVIDERS_EVENT, (e) => paint((e as CustomEvent<ProvidersState>).detail));
  detail.hidden = true;
  providersApi.get().then(paint).catch((err: unknown) => setText(said, message(err)));

  return [
    group("Assistant", enabledRow, note("The assistant answers in the Assistant tab of the agent dock and works through FormLedger's own commands, the same ones in the menus. It is off until you turn it on, and only the owner can use it. Posting, cancelling and deleting still wait for your approval.")),
    group("Provider", active, detail, said, where),
    group("Your own provider", note("Any OpenAI-compatible service: a name, its base URL and, if you know it, a model."), field("Name", ownName), field("Base URL", ownBase), field("Model", ownModel), ownAdd),
  ];
}
