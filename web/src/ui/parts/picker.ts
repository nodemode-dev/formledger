import { h } from "../dom";
import type { ViewContext } from "../views";

export type PickKind = "customer" | "supplier" | "item" | "tax-rate" | "account" | "warehouse";

export interface Picked {
  id: string;
  code: string;
  name: string;
  record: Record<string, unknown>;
}

export interface PickerOptions {
  kind: PickKind;
  label: string;
  value?: Picked | null;
  required?: boolean;
  accept?(candidate: Picked): boolean;
  onPick(picked: Picked | null): void;
}

export interface PickerHandle {
  root: HTMLElement;
  get(): Picked | null;
  set(picked: Picked | null): void;
  setById(id: string): Promise<void>;
  setDisabled(disabled: boolean): void;
  focus(): void;
}

export function mountPicker(host: HTMLElement, _ctx: ViewContext, o: PickerOptions): PickerHandle {
  const root = h("div", { class: "picker", attrs: { "data-kind": o.kind } });
  host.append(root);
  let value = o.value ?? null;
  return {
    root,
    get: () => value,
    set: (picked) => {
      value = picked;
    },
    setById: async () => undefined,
    setDisabled: () => undefined,
    focus: () => undefined,
  };
}
