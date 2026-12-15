export interface FormPlatform { os: string; form: "desktop" | "tablet" | "phone" }

interface Bridge {
  termuxState(token: string): void;
  termuxAllow(token: string): void;
  termuxCheck(token: string): void;
  termuxRun(token: string, program: string): void;
  saveFile(token: string, name: string, mime: string, data: string): void;
  print(token: string): void;
}

type Win = Window & {
  __FORM_PLATFORM__?: FormPlatform;
  FormledgerAndroid?: Bridge;
  __formledgerAndroidDone?: (token: string, label: string) => void;
};
const w = window as Win;

export function platform(): FormPlatform | null {
  const p = w.__FORM_PLATFORM__;
  return p && p.os === "android" ? p : null;
}

export const onAndroid = (): boolean => platform() !== null;

export function markForm(): void {
  const paint = (): void => {
    const p = platform();
    const root = document.documentElement;
    if (!p) return;
    if (root.dataset.os !== "android") root.dataset.os = "android";
    if (root.dataset.form !== p.form) root.dataset.form = p.form;
  };
  paint();
  window.addEventListener("form-platform", paint);
}

const pending = new Map<string, (label: string) => void>();
let seq = 0;

w.__formledgerAndroidDone = (token, label) => {
  const done = pending.get(token);
  pending.delete(token);
  done?.(label);
};

function call(start: (b: Bridge, token: string) => void): Promise<string> {
  const b = w.FormledgerAndroid;
  if (!b) return Promise.resolve("");
  const token = `t${++seq}`;
  return new Promise((resolve) => {
    pending.set(token, resolve);
    start(b, token);
  });
}

export async function termuxState(): Promise<{ installed: boolean; permission: boolean }> {
  const said = await call((b, token) => b.termuxState(token));
  try {
    const raw = JSON.parse(said || "{}") as { installed?: boolean; permission?: boolean };
    return { installed: raw.installed === true, permission: raw.permission === true };
  } catch {
    return { installed: false, permission: false };
  }
}

export const termuxAllow = (): Promise<boolean> => call((b, token) => b.termuxAllow(token)).then((said) => said === "yes");

export async function termuxCheck(): Promise<{ ok: boolean; found: string[] }> {
  const said = await call((b, token) => b.termuxCheck(token));
  try {
    const raw = JSON.parse(said) as { ok?: boolean; found?: string[] };
    return { ok: raw.ok === true, found: Array.isArray(raw.found) ? raw.found : [] };
  } catch {
    return { ok: false, found: [] };
  }
}

export const termuxRun = (program: string): Promise<boolean> => call((b, token) => b.termuxRun(token, program)).then((said) => said === "ok");

export const printOnAndroid = (): Promise<boolean> => call((b, token) => b.print(token)).then((said) => said === "ok");

export const SAVE_LIMIT = 50 * 1024 * 1024;

function base64(bytes: Uint8Array): string {
  let out = "";
  for (let i = 0; i < bytes.length; i += 0x8000) out += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(out);
}

export async function saveOnAndroid(blob: Blob, name: string): Promise<"saved" | "cancelled" | "failed"> {
  if (blob.size > SAVE_LIMIT) return "failed";
  const data = base64(new Uint8Array(await blob.arrayBuffer()));
  const said = await call((b, token) => b.saveFile(token, name, blob.type || "application/octet-stream", data));
  return said === "saved" ? "saved" : said === "cancelled" ? "cancelled" : "failed";
}
