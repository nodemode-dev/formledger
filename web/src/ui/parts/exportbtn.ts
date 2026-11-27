import { h, setAttr } from "../dom";
import { iconNode } from "../icons";
import { toast } from "../toast";

export interface ExportSpec {
  name: string;
  params?: () => Record<string, string>;
  can?: () => boolean;
}

function fileName(res: Response, name: string): string {
  const m = /filename="([^"]+)"/.exec(res.headers.get("content-disposition") ?? "");
  return m?.[1] ?? `${name}.csv`;
}

async function failure(res: Response): Promise<string> {
  const data = (await res.json().catch(() => null)) as { error?: { message?: string } } | null;
  const msg = data?.error?.message;
  if (res.status === 401) return "Your session has ended. Sign in again to export.";
  if (res.status === 403) return "Your role cannot export this list.";
  return msg ? `Export failed: ${msg}` : `Export failed: the server answered ${res.status}.`;
}

export function exportUrl(name: string, params: Record<string, string> = {}): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v) q.set(k, v);
  const s = q.toString();
  return `/api/export/${encodeURIComponent(name)}.csv${s ? `?${s}` : ""}`;
}

export function mountExport(actions: HTMLElement, spec: ExportSpec): HTMLButtonElement {
  const btn = h("button", { class: "btn btn--quiet exportbtn", attrs: { type: "button", title: "Download what this screen shows as a CSV file", "data-export": spec.name } }, iconNode("trayIn"), h("span", { text: "Export CSV" }));
  btn.style.cssText = "display:inline-flex;align-items:center;gap:var(--space-1);white-space:nowrap;flex:none";
  if (spec.can && !spec.can()) btn.hidden = true;
  let busy = false;
  btn.addEventListener("click", async () => {
    if (busy) return;
    busy = true;
    btn.disabled = true;
    setAttr(btn, "aria-busy", "true");
    try {
      let res: Response;
      try {
        res = await fetch(exportUrl(spec.name, spec.params?.() ?? {}), { credentials: "same-origin", cache: "no-store" });
      } catch {
        toast({ id: "export", tone: "danger", message: "The server does not answer. Try the export again in a moment." });
        return;
      }
      if (!res.ok) {
        toast({ id: "export", tone: "danger", message: await failure(res) });
        return;
      }
      const url = URL.createObjectURL(await res.blob());
      const a = h("a", { attrs: { href: url, download: fileName(res, spec.name), hidden: "" } });
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } finally {
      busy = false;
      btn.disabled = false;
      setAttr(btn, "aria-busy", null);
    }
  });
  actions.prepend(btn);
  return btn;
}
