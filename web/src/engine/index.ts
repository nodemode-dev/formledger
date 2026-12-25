import { Commands } from "./commands";
import { HealthMonitor, initialHealth, type FetchFn, type Health } from "./health";
import { State } from "./state";

import { Api, ApiError, inviteTokenOf, INVITE_ROLES, type AuthState, type Created, type Invite, type InviteInfo, type Me, type Screen } from "./session";

export type Route = string;

export interface AppState {
  route: Route;
  health: Health;
  checking: boolean;
  screen: Screen;
  auth: AuthState | null;
  me: Me | null;
  invite: InviteInfo | null;
  inviteError: string;
  invites: Invite[];
  created: Created | null;
  tokens: AppToken[];
  newToken: AppToken | null;
}

export interface AppToken {
  id: string;
  name: string;
  prefix: string;
  scope: "read" | "write";
  agent: boolean;
  createdAt: number;
  lastUsedAt: number;
  token?: string;
}

export interface EngineOptions {
  fetch: FetchFn;
  now: () => number;
  location: { pathname: string; search: string };
}

export interface Engine {
  state: State<AppState>;
  commands: Commands;
  api: Api;
  start(): void;
  stop(): void;
}

export function createEngine(options: EngineOptions): Engine {
  const state = new State<AppState>({
    route: "home",
    health: initialHealth,
    checking: false,
    screen: "pending",
    auth: null,
    me: null,
    invite: null,
    inviteError: "",
    invites: [],
    created: null,
    tokens: [],
    newToken: null,
  });
  const commands = new Commands();
  const api = new Api(options.fetch);
  const can = (action: string) => state.get("me")?.can.includes(action) ?? false;
  const str = (p: Record<string, unknown> | undefined, k: string) => String(p?.[k] ?? "");

  const loadInvites = async () => {
    if (!can("users.manage") || state.get("me")?.claimRequired) return state.set("invites", []);
    const out = await api.call<{ invites: Invite[] }>("GET", "/api/invites").catch(() => null);
    if (out) state.set("invites", out.invites ?? []);
  };

  const loadTokens = async () => {
    if (!state.get("me")) return state.set("tokens", []);
    const out = await api.call<{ tokens: AppToken[] }>("GET", "/api/me/tokens").catch(() => null);
    if (out) state.set("tokens", out.tokens ?? []);
  };

  const enter = (me: Me) => {
    state.set("me", me);
    state.set("screen", "app");
    void loadInvites();
    void loadTokens();
  };

  const resolve = async () => {
    const auth = await api.call<AuthState>("GET", "/api/auth/state").catch(() => null);
    state.set("auth", auth);
    const token = inviteTokenOf(options.location.pathname);
    if (token) {
      try {
        const info = await api.call<Omit<InviteInfo, "token">>("GET", `/api/invites/${encodeURIComponent(token)}`);
        state.set("invite", { ...info, token });
      } catch (e) {
        state.set("inviteError", e instanceof Error ? e.message : "This invitation cannot be opened.");
      }
      state.set("screen", "invite");
      return;
    }
    if (new URLSearchParams(options.location.search).get("unlock") === "1" && auth?.appLock && !auth.signedIn) {
      state.set("screen", "unlock");
      return;
    }
    if (auth?.setupRequired) {
      state.set("screen", "setup");
      return;
    }
    const me = await api.call<Me>("GET", "/api/me").catch(() => null);
    if (me) enter(me);
    else state.set("screen", "signin");
  };

  commands.register({
    id: "session.setup",
    label: () => "Create the owner",
    group: () => "Account",
    params: { email: { type: "string", required: true }, name: { type: "string", required: true }, password: { type: "string", required: true } },
    run: async (p) => enter(await api.call<Me>("POST", "/api/setup", { email: str(p, "email"), name: str(p, "name"), password: str(p, "password") })),
  });

  commands.register({
    id: "session.login",
    label: () => "Sign in",
    group: () => "Account",
    params: { email: { type: "string", required: true }, password: { type: "string", required: true } },
    run: async (p) => enter(await api.call<Me>("POST", "/api/auth/login", { email: str(p, "email"), password: str(p, "password") })),
  });

  commands.register({
    id: "session.unlock",
    label: () => "Unlock",
    group: () => "Account",
    params: { password: { type: "string", required: true } },
    run: async (p) => enter(await api.call<Me>("POST", "/api/desktop/unlock", { password: str(p, "password") })),
  });

  commands.register({
    id: "invite.accept",
    label: () => "Accept the invitation",
    group: () => "Account",
    params: { email: { type: "string", required: true }, name: { type: "string", required: true }, password: { type: "string", required: true } },
    run: async (p) => {
      const token = state.get("invite")?.token;
      if (!token) throw new ApiError(404, "invite_gone", "This invitation is no longer open.");
      enter(await api.call<Me>("POST", `/api/invites/${encodeURIComponent(token)}/accept`, { email: str(p, "email"), name: str(p, "name"), password: str(p, "password") }));
      state.set("invite", null);
    },
  });

  commands.register({
    id: "session.logout",
    label: () => "Sign out",
    group: () => "Account",
    enabled: () => state.get("screen") === "app" && !state.get("me")?.claimRequired,
    run: async () => {
      await api.call<void>("POST", "/api/auth/logout");
      state.set("me", null);
      state.set("invites", []);
      state.set("created", null);
      state.set("tokens", []);
      state.set("newToken", null);
      state.set("route", "home");
      state.set("screen", "signin");
    },
  });

  commands.register({
    id: "account.claim",
    label: () => "Claim this copy",
    group: () => "Account",
    enabled: () => state.get("me")?.claimRequired === true,
    params: { email: { type: "string", required: true }, name: { type: "string" }, password: { type: "string", required: true } },
    run: async (p) => enter(await api.call<Me>("POST", "/api/account/claim", { email: str(p, "email"), name: str(p, "name"), password: str(p, "password") })),
  });

  commands.register({
    id: "account.lock",
    label: () => "Set the app lock",
    group: () => "Account",
    enabled: () => can("settings.manage") && state.get("me")?.desktop === true,
    params: { enabled: { type: "boolean", required: true } },
    run: async (p) => enter(await api.call<Me>("POST", "/api/account/lock", { enabled: p?.enabled === true })),
  });

  commands.register({
    id: "invites.create",
    label: () => "Invite someone",
    group: () => "People",
    enabled: () => can("users.manage"),
    params: { email: { type: "string" }, role: { type: "string", required: true, enum: INVITE_ROLES } },
    run: async (p) => {
      const email = str(p, "email").trim();
      const out = await api.call<Created>("POST", "/api/invites", { ...(email ? { email } : {}), role: str(p, "role") });
      state.set("created", out);
      await loadInvites();
      return out;
    },
  });

  commands.register({
    id: "invites.revoke",
    label: () => "Withdraw an invitation",
    group: () => "People",
    enabled: () => can("users.manage"),
    params: { id: { type: "string", required: true } },
    run: async (p) => {
      const id = str(p, "id");
      await api.call<void>("DELETE", `/api/invites/${encodeURIComponent(id)}`);
      if (state.get("created")?.invite.id === id) state.set("created", null);
      await loadInvites();
    },
  });

  commands.register({
    id: "tokens.create",
    label: () => "Make an app token",
    group: () => "Account",
    enabled: () => state.get("screen") === "app",
    params: { name: { type: "string", required: true }, scope: { type: "string", required: true, enum: ["read", "write", "agent"] } },
    run: async (p) => {
      const out = await api.call<AppToken>("POST", "/api/me/tokens", { name: str(p, "name"), scope: str(p, "scope") });
      state.set("newToken", out);
      await loadTokens();
      return { id: out.id, name: out.name, scope: out.scope };
    },
  });

  commands.register({
    id: "tokens.revoke",
    label: () => "Revoke an app token",
    group: () => "Account",
    enabled: () => state.get("screen") === "app",
    params: { id: { type: "string", required: true } },
    run: async (p) => {
      const id = str(p, "id");
      await api.call<void>("DELETE", `/api/me/tokens/${encodeURIComponent(id)}`);
      if (state.get("newToken")?.id === id) state.set("newToken", null);
      await loadTokens();
    },
  });

  commands.register({
    id: "nav.account",
    label: () => "Account",
    group: () => "Navigation",
    mutates: false,
    enabled: () => state.get("screen") === "app",
    run: () => {
      state.set("route", "account");
      void loadTokens();
    },
  });
  const health = new HealthMonitor(
    options.fetch,
    {
      get: () => state.get("health"),
      set: (value) => state.set("health", value),
      setChecking: (value) => state.set("checking", value),
    },
    options.now,
  );

  commands.register({
    id: "nav.home",
    label: () => "Home",
    group: () => "Navigation",
    mutates: false,
    run: () => state.set("route", "home"),
  });

  commands.register({
    id: "server.check",
    label: () => "Check the server",
    group: () => "Server",
    mutates: false,
    run: () => health.check(),
  });

  return {
    state,
    commands,
    api,
    start: () => {
      health.start();
      void resolve();
    },
    stop: () => health.stop(),
  };
}

export { Api, ApiError, INVITE_ROLES } from "./session";
export type { Me, Invite, InviteRole, Screen } from "./session";

export type { Health, HealthPhase } from "./health";
export type { Command, CommandSpec } from "./commands";
