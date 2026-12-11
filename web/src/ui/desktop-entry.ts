import { toast } from "./toast";

export interface EntryStatus { outcome: string; appimage: boolean; enabled: boolean; path: string }

type Invoke = (cmd: string, args?: Record<string, unknown>) => Promise<unknown>;

function shell(): Invoke | null {
  const internals = (window as unknown as { __TAURI_INTERNALS__?: { invoke?: Invoke } }).__TAURI_INTERNALS__;
  return typeof internals?.invoke === "function" ? internals.invoke : null;
}

let asked: Promise<EntryStatus | null> | null = null;
let known: EntryStatus | null = null;

export function entryStatus(): Promise<EntryStatus | null> {
  asked ??= (async () => {
    const invoke = shell();
    if (!invoke) return null;
    try {
      known = (await invoke("desktop_entry_status")) as EntryStatus;
    } catch {
      known = null;
    }
    return known;
  })();
  return asked;
}

export const entryKnown = (): EntryStatus | null => known;

export async function setEntry(on: boolean): Promise<boolean> {
  const invoke = shell();
  if (!invoke) return false;
  try {
    await invoke("desktop_entry_set", { on });
    if (known) known = { ...known, enabled: on };
    document.dispatchEvent(new CustomEvent("formledger:desktop-entry", { detail: { on } }));
    return true;
  } catch {
    return false;
  }
}

export function noticeEntry(): void {
  void entryStatus().then((s) => {
    if (s?.outcome !== "added") return;
    toast({
      id: "desktop-entry",
      message: "FormLedger was added to your applications menu. You can remove it now or turn this off at any time in Preferences.",
      durationMs: 15000,
      action: {
        label: "Remove",
        run: () =>
          void setEntry(false).then((ok) =>
            toast({
              id: "desktop-entry",
              tone: ok ? "info" : "danger",
              message: ok ? "FormLedger was removed from your applications menu. You can add it again in Preferences." : "FormLedger could not change its applications menu entry. Try again in Preferences.",
            }),
          ),
      },
    });
  });
}
