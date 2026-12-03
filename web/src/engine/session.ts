import type { FetchFn } from "./health";

export type Role = "owner" | "accountant" | "sales" | "purchasing" | "stock" | "viewer";
export type InviteRole = Exclude<Role, "owner">;
export const INVITE_ROLES: readonly InviteRole[] = ["accountant", "sales", "purchasing", "stock", "viewer"];

export type Screen = "pending" | "setup" | "signin" | "unlock" | "invite" | "app";

export interface User {
  userId: string;
  email: string;
  name: string;
  role: Role;
  appToken?: string;
  readOnly?: boolean;
}

export interface Me {
  user: User;
  can: string[];
  desktop: boolean;
  claimRequired: boolean;
  appLock: boolean;
}

export interface AuthState {
  setupRequired: boolean;
  desktop: boolean;
  claimRequired: boolean;
  appLock: boolean;
  signedIn: boolean;
}

export interface Invite {
  id: string;
  email: string;
  role: InviteRole;
  createdBy: string;
  createdAt: string;
  expiresAt: string;
}

export interface InviteInfo {
  token: string;
  email: string;
  role: InviteRole;
  expiresAt: string;
}

export interface Created {
  invite: Invite;
  token: string;
  url: string;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

export const WINDOW_ID = `w${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;

export class Api {
  constructor(private readonly fetchFn: FetchFn) {}

  async call<T>(method: string, path: string, body?: unknown): Promise<T> {
    let res: Response;
    try {
      res = await this.fetchFn(path, {
        method,
        cache: "no-store",
        credentials: "same-origin",
        headers: body === undefined ? { "x-formledger-window": WINDOW_ID } : { "content-type": "application/json", "x-formledger-window": WINDOW_ID },
        body: body === undefined ? null : JSON.stringify(body),
      });
    } catch {
      throw new ApiError(0, "network", "The server does not answer. Try again in a moment.");
    }
    if (res.status === 204) return undefined as T;
    const data = (await res.json().catch(() => null)) as (T & { error?: { code?: string; message?: string } }) | null;
    if (!res.ok) {
      const err = data?.error;
      throw new ApiError(res.status, err?.code ?? "error", err?.message ?? (res.status === 429 ? "Too many attempts. Wait a minute and try again." : `The server answered ${res.status}.`));
    }
    return data as T;
  }
}

export function inviteTokenOf(pathname: string): string | null {
  const m = /^\/invite\/([^/]+)\/?$/.exec(pathname);
  return m?.[1] ? decodeURIComponent(m[1]) : null;
}
