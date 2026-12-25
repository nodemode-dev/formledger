import { ApiError, type AppToken, type Engine, type Invite } from "../engine";
import { h, ref, setAttr, setText } from "./dom";
import { iconNode } from "./icons";

function formOf(name: string): HTMLFormElement {
  const el = document.querySelector<HTMLFormElement>(`form[data-form="${name}"]`);
  if (!el) throw new Error(`missing form ${name}`);
  return el;
}

function messageOf(e: unknown): string {
  if (e instanceof ApiError || e instanceof Error) return e.message;
  return "Something went wrong.";
}

function bindForm(name: string, submit: (data: FormData) => Promise<unknown>, after?: () => void): HTMLFormElement {
  const form = formOf(name);
  const error = form.querySelector<HTMLElement>("[data-error]")!;
  let busy = false;
  const setBusy = (on: boolean) => {
    busy = on;
    form.querySelectorAll<HTMLButtonElement | HTMLInputElement>("button, input[type=checkbox]").forEach((b) => (b.disabled = on));
    setAttr(form, "aria-busy", on ? "true" : null);
  };
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    if (busy) return;
    setText(error, "");
    const data = new FormData(form);
    setBusy(true);
    submit(data)
      .then(() => {
        form.querySelectorAll<HTMLInputElement>("input[type=password]").forEach((p) => (p.value = ""));
        after?.();
      })
      .catch((err: unknown) => setText(error, messageOf(err)))
      .finally(() => setBusy(false));
  });
  return form;
}

const field = (d: FormData, k: string) => String(d.get(k) ?? "");

function toRoot(): void {
  if (location.pathname !== "/" || location.search) history.replaceState(null, "", "/");
}

function bindGates(engine: Engine): void {
  const c = engine.commands;
  bindForm("setup", (d) => c.invoke("session.setup", { email: field(d, "email"), name: field(d, "name"), password: field(d, "password") }), toRoot);
  bindForm("signin", (d) => c.invoke("session.login", { email: field(d, "email"), password: field(d, "password") }), toRoot);
  bindForm("unlock", (d) => c.invoke("session.unlock", { password: field(d, "password") }), toRoot);
  const inviteForm = bindForm("invite", (d) => c.invoke("invite.accept", { email: field(d, "email"), name: field(d, "name"), password: field(d, "password") }), toRoot);
  const lead = ref("invite-lead");
  const inviteError = inviteForm.querySelector<HTMLElement>("[data-error]")!;
  const inviteSubmit = inviteForm.querySelector<HTMLButtonElement>("button[type=submit]")!;
  const renderInvite = () => {
    const info = engine.state.get("invite");
    const err = engine.state.get("inviteError");
    if (info) {
      setText(lead, `You are invited to join as ${info.role}. Choose a name and a password.`);
      const email = inviteForm.elements.namedItem("email") as HTMLInputElement;
      if (info.email && !email.value) email.value = info.email;
    } else if (err) {
      setText(lead, "This invitation cannot be used.");
      setText(inviteError, err);
      inviteSubmit.disabled = true;
    }
  };
  engine.state.watch("invite", renderInvite);
  engine.state.watch("inviteError", renderInvite);

  engine.state.watch(
    "screen",
    (screen) => {
      setAttr(document.documentElement, "data-screen", screen);
      const first = document.querySelector<HTMLInputElement>(`.gate--${screen} input:not([value])`);
      first?.focus({ preventScroll: true });
    },
    { immediate: true },
  );
}

function bindFrame(engine: Engine): void {
  const name = ref("who-name");
  const role = ref("who-role");
  const signout = ref<HTMLButtonElement>("signout");
  const title = ref("topbar-title");
  const navAccount = ref<HTMLAnchorElement>("nav-account");
  const acct = { name: ref("acct-name"), email: ref("acct-email"), role: ref("acct-role") };
  const claim = ref("claim");
  const lock = ref("lock");
  const people = ref("people");
  const lockBox = formOf("lock").elements.namedItem("enabled") as HTMLInputElement;

  navAccount.addEventListener("click", (e) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
    e.preventDefault();
    engine.commands.run("nav.account");
  });
  engine.state.watch(
    "route",
    (route) => {
      if (route === "home" || route === "account") setText(title, route === "account" ? "Account" : "Home");
      setAttr(navAccount, "aria-current", route === "account" ? "page" : null);
    },
    { immediate: true },
  );

  signout.addEventListener("click", () => {
    signout.disabled = true;
    engine.commands
      .invoke("session.logout")
      .then(toRoot)
      .catch(() => undefined)
      .finally(() => (signout.disabled = false));
  });

  engine.state.watch(
    "me",
    (me) => {
      const can = (a: string) => me?.can.includes(a) ?? false;
      const display = me ? me.user.name || me.user.email || "Owner" : "";
      setText(name, display);
      setText(role, me?.user.role ?? "");
      setText(acct.name, me?.user.name || "Not set");
      setText(acct.email, me?.user.email || "Not set");
      setText(acct.role, me?.user.role ?? "");
      setAttr(signout, "data-off", !me || me.claimRequired ? "" : null);
      signout.disabled = !me || me.claimRequired;
      claim.hidden = !me?.claimRequired;
      lock.hidden = !(me && me.desktop && !me.claimRequired && can("settings.manage"));
      people.hidden = !(me && !me.claimRequired && can("users.manage"));
      lockBox.checked = me?.appLock ?? false;
    },
    { immediate: true },
  );
}

function bindAccountForms(engine: Engine): void {
  const c = engine.commands;
  bindForm("claim", (d) => c.invoke("account.claim", { email: field(d, "email"), name: field(d, "name"), password: field(d, "password") }));
  const lockForm = formOf("lock");
  const lockBox = lockForm.elements.namedItem("enabled") as HTMLInputElement;
  lockBox.addEventListener("change", () => lockForm.requestSubmit());
  bindForm("lock", () =>
    c.invoke("account.lock", { enabled: lockBox.checked }).catch((e: unknown) => {
      lockBox.checked = engine.state.get("me")?.appLock ?? false;
      throw e;
    }),
  );
  const newForm = bindForm("invite-new", (d) => c.invoke("invites.create", { email: field(d, "email"), role: field(d, "role") }));

  const link = ref<HTMLInputElement>("invite-link");
  const copy = ref<HTMLButtonElement>("invite-copy");
  engine.state.watch("created", (created) => {
    link.value = created ? new URL(created.url, location.origin).href : "";
    copy.disabled = !created;
    if (created) (newForm.elements.namedItem("email") as HTMLInputElement).value = "";
  });
  copy.addEventListener("click", () => {
    link.select();
    void navigator.clipboard?.writeText(link.value).catch(() => document.execCommand("copy"));
    setText(copy, "Copied");
    setTimeout(() => setText(copy, "Copy link"), 1500);
  });

  const list = ref<HTMLUListElement>("invites");
  const empty = ref("invites-empty");
  const rows = new Map<string, HTMLLIElement>();
  const gone = new Set<string>();
  const rowFor = (inv: Invite) => {
    const btn = h("button", { class: "btn btn--quiet", attrs: { type: "button" }, text: "Withdraw" });
    const li = h("li", { class: "invite-row" }, h("span", { class: "invite-row__email", text: inv.email || "Anyone with the link" }), h("span", { class: "invite-row__role", text: inv.role }), btn);
    btn.addEventListener("click", () => {
      btn.disabled = true;
      gone.add(inv.id);
      c.invoke("invites.revoke", { id: inv.id })
        .then(() => {
          setAttr(li, "data-gone", "");
          setText(btn, "Withdrawn");
        })
        .catch(() => {
          gone.delete(inv.id);
          btn.disabled = false;
        });
    });
    return li;
  };
  engine.state.watch("invites", (invites) => {
    const ids = new Set(invites.map((i) => i.id));
    for (const [id, li] of rows) {
      if (!ids.has(id) && !gone.has(id)) {
        li.remove();
        rows.delete(id);
      }
    }
    for (const inv of invites) {
      if (rows.has(inv.id)) continue;
      const li = rowFor(inv);
      rows.set(inv.id, li);
      list.append(li);
    }
    empty.hidden = rows.size > 0;
  });
  engine.state.watch("me", (me) => {
    if (me) return;
    for (const li of rows.values()) li.remove();
    rows.clear();
    gone.clear();
    empty.hidden = false;
    link.value = "";
    copy.disabled = true;
  });
}

function bindPasswordToggles(): void {
  for (const pw of document.querySelectorAll<HTMLInputElement>('form[data-form] input[type="password"]')) {
    const shown = h("button", { class: "auth__pw-toggle", attrs: { type: "button", "aria-pressed": "false", "aria-label": "Show password" } }, iconNode("eye"));
    const wrap = h("span", { class: "auth__pw" });
    pw.before(wrap);
    wrap.append(pw, shown);
    shown.addEventListener("click", () => {
      const on = pw.type === "password";
      pw.type = on ? "text" : "password";
      setAttr(shown, "aria-pressed", on ? "true" : "false");
      setAttr(shown, "aria-label", on ? "Hide password" : "Show password");
      shown.replaceChildren(iconNode(on ? "eyeOff" : "eye"));
    });
  }
}

function bindTokens(engine: Engine): void {
  const c = engine.commands;
  const panel = ref("tokens");
  const form = bindForm("token-new", (d) => c.invoke("tokens.create", { name: field(d, "name"), scope: field(d, "scope") }));
  const value = ref<HTMLInputElement>("token-value");
  const copy = ref<HTMLButtonElement>("token-copy");
  const list = ref<HTMLUListElement>("tokens-list");
  const empty = ref("tokens-empty");
  const rows = new Map<string, { li: HTMLLIElement; used: HTMLElement }>();
  const usedText = (t: AppToken) => `${t.scope}${t.agent ? ", for an agent" : ""}, ${t.prefix}..., ${t.lastUsedAt ? `last used ${new Date(t.lastUsedAt).toLocaleString()}` : "not used yet"}`;
  engine.state.watch("me", (me) => (panel.hidden = !me), { immediate: true });
  engine.state.watch("newToken", (t) => {
    value.value = t?.token ?? "";
    copy.disabled = !t?.token;
    if (t) (form.elements.namedItem("name") as HTMLInputElement).value = "";
  });
  copy.addEventListener("click", () => {
    value.select();
    void navigator.clipboard?.writeText(value.value).catch(() => document.execCommand("copy"));
    setText(copy, "Copied");
    setTimeout(() => setText(copy, "Copy token"), 1500);
  });
  engine.state.watch("tokens", (tokens) => {
    const ids = new Set(tokens.map((t) => t.id));
    for (const [id, r] of rows) {
      if (ids.has(id)) continue;
      r.li.remove();
      rows.delete(id);
    }
    for (const t of tokens) {
      const have = rows.get(t.id);
      if (have) {
        setText(have.used, usedText(t));
        continue;
      }
      const btn = h("button", { class: "btn btn--quiet", attrs: { type: "button" }, text: "Revoke" });
      const used = h("span", { class: "invite-row__role", text: usedText(t) });
      const li = h("li", { class: "invite-row" }, h("span", { class: "invite-row__email", text: t.name }), used, btn);
      btn.addEventListener("click", () => {
        btn.disabled = true;
        c.invoke("tokens.revoke", { id: t.id }).catch(() => (btn.disabled = false));
      });
      rows.set(t.id, { li, used });
      list.append(li);
    }
    empty.hidden = rows.size > 0;
  });
}

export function mountAccount(engine: Engine): void {
  bindPasswordToggles();
  bindGates(engine);
  bindFrame(engine);
  bindAccountForms(engine);
  bindTokens(engine);
}
