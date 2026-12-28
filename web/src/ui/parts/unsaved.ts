import { dismissToast, toast } from "../toast";

export interface Unsaved<T> {
  put(slot: string, state: T): void;
  take(slot: string): T | undefined;
}

export function unsavedStates<T>(dirty: () => boolean): Unsaved<T> {
  const kept = new Map<string, T[]>();
  window.addEventListener("beforeunload", (e) => {
    if (dirty() || kept.size) e.preventDefault();
  });
  return {
    put(slot, state) {
      kept.set(slot, [...(kept.get(slot) ?? []), state]);
    },
    take(slot) {
      const list = kept.get(slot);
      const state = list?.pop();
      if (list && !list.length) kept.delete(slot);
      return state;
    },
  };
}

export function sayUnsaved(message: string, action?: { label: string; run: () => void }): void {
  dismissToast("unsaved");
  toast({ id: "unsaved", tone: "info", message, ...(action ? { action } : {}) });
}
