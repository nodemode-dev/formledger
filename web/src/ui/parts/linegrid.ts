import { h } from "../dom";
import type { ViewContext } from "../views";

export interface GridLine {
  itemId: string;
  description: string;
  qtyMilli: number;
  unitPrice: number;
  taxRateId: string;
}

export interface GridLineTotals {
  subtotal: number;
  tax: number;
  total: number;
}

export interface GridTotals {
  lines: GridLineTotals[];
  subtotal: number;
  tax: number;
  total: number;
}

export interface LineGridOptions {
  family: "sales" | "purchase";
  currency: string;
  readOnly: boolean;
  onChange(lines: GridLine[]): void;
}

export interface LineGridHandle {
  root: HTMLElement;
  getLines(): GridLine[];
  setLines(lines: GridLine[]): void;
  setTotals(totals: GridTotals): void;
  setReadOnly(readOnly: boolean): void;
  setLineError(index: number, message: string): void;
  focusFirst(): void;
}

export function mountLineGrid(host: HTMLElement, _ctx: ViewContext, _o: LineGridOptions): LineGridHandle {
  const root = h("div", { class: "grid" });
  host.append(root);
  let lines: GridLine[] = [];
  return {
    root,
    getLines: () => lines,
    setLines: (next) => {
      lines = next;
    },
    setTotals: () => undefined,
    setReadOnly: () => undefined,
    setLineError: () => undefined,
    focusFirst: () => undefined,
  };
}
