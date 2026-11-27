import { DOC_LISTS, STATUSES, isStatus, loadPage, type DocListSpec, type DocRow, type DocStatus } from "../../engine/doclists";
import { money } from "../../engine/format";
import { h, setAttr, setText } from "../dom";
import { mountTable, type TableHandle } from "../parts/table";
import type { ViewContext, ViewDef } from "../views";

const SVG = "http://www.w3.org/2000/svg";

function plusIcon(): SVGSVGElement {
  const svg = document.createElementNS(SVG, "svg");
  for (const [k, v] of Object.entries({ class: "icon", viewBox: "0 0 24 24", width: "16", height: "16", fill: "none", stroke: "currentColor", "stroke-width": "1.75", "stroke-linecap": "round", "aria-hidden": "true", focusable: "false" })) svg.setAttribute(k, v);
  const path = document.createElementNS(SVG, "path");
  path.setAttribute("d", "M12 5.5v13M5.5 12h13");
  svg.append(path);
  return svg;
}

const STATUS_LABEL: Record<DocStatus, string> = { draft: "Draft", posted: "Posted", cancelled: "Cancelled" };

function countText(shown: number, more: boolean): string {
  if (!shown) return "";
  return `${shown} shown${more ? ", more to load" : ""}`;
}

function listView(spec: DocListSpec): ViewDef {
  let ctx: ViewContext;
  let table: TableHandle<DocRow>;
  let filter: HTMLSelectElement;
  let more: HTMLButtonElement;
  let count: HTMLElement;
  let status: DocStatus | null = null;
  let cursor = "";
  let shown = 0;
  let seq = 0;

  const run = async (append: boolean) => {
    const mine = ++seq;
    table.setBusy(true);
    setAttr(more, "disabled", "");
    try {
      const page = await loadPage(ctx.api, spec, status, append ? cursor : "");
      if (mine !== seq) return;
      if (append) for (const row of page.rows) table.patchRow(row);
      else table.setRows(page.rows);
      shown = append ? shown + page.rows.length : page.rows.length;
      cursor = page.next;
      table.setError("");
    } catch (e) {
      if (mine !== seq) return;
      table.setError(e instanceof Error ? e.message : "The list could not be read.");
    } finally {
      if (mine === seq) {
        table.setBusy(false);
        setAttr(more, "disabled", cursor ? null : "");
        setText(count, countText(shown, cursor !== ""));
      }
    }
  };

  return {
    id: spec.id,
    title: spec.title,
    group: spec.group,
    nav: true,
    mount(host, c) {
      ctx = c;
      const root = h("div", { class: "dl" });
      filter = h("select", { class: "input dl__filter", attrs: { id: `dl-status-${spec.id}` } },h("option", { attrs: { value: "" }, text: "All statuses" }), ...STATUSES.map((s) => h("option", { attrs: { value: s }, text: STATUS_LABEL[s] })));
      filter.addEventListener("change", () => ctx.go(spec.id, filter.value ? { status: filter.value } : {}));
      const bar = h("div", { class: "dl__bar" }, h("label", { class: "dl__label", attrs: { for: `dl-status-${spec.id}` }, text: "Status" }), filter, h("span", { class: "dl__gap" }));
      if (spec.newAction && ctx.can(spec.newAction)) {
        const add = h("button", { class: "btn btn--primary dl__new", attrs: { type: "button" } }, plusIcon(), h("span", { text: "New" }));
        add.addEventListener("click", () => ctx.go(spec.form, { kind: spec.kind }));
        bar.append(add);
      }
      root.append(bar);
      const tableHost = h("div", { class: "dl__table" });
      root.append(tableHost);
      table = mountTable<DocRow>(tableHost, {
        label: spec.title,
        rowKey: (r) => r.id,
        empty: `No ${spec.title.toLowerCase()} yet.`,
        onOpen: (r) => ctx.go(spec.form, { id: r.id }),
        columns: [
          { key: "number", label: "Number", width: "var(--dl-col-number)", text: (r) => r.number || "Draft", tone: (r) => (r.number ? "" : "muted") },
          { key: "date", label: "Date", width: "var(--dl-col-date)", text: (r) => r.date },
          { key: "party", label: spec.party === "customer" ? "Customer" : "Supplier", width: "auto", text: (r) => r.party },
          { key: "status", label: "Status", width: "var(--dl-col-status)", text: (r) => STATUS_LABEL[r.status] ?? r.status, tone: (r) => r.status },
          { key: "total", label: spec.totalLabel, width: "var(--dl-col-total)", align: "end", text: (r) => (r.currency ? `${money(r.total)} ${r.currency}` : money(r.total)) },
        ],
      });
      count = h("span", { class: "dl__count", attrs: { "aria-live": "polite" } });
      more = h("button", { class: "btn btn--quiet dl__more", attrs: { type: "button", disabled: "" }, text: "Load more" });
      more.addEventListener("click", () => void run(true));
      bar.insertBefore(count, bar.querySelector(".dl__gap"));
      if (spec.paged) bar.insertBefore(more, bar.querySelector(".dl__gap"));
      host.append(root);
    },
    show(params) {
      const raw = params.get("status");
      const next = isStatus(raw) ? raw : null;
      if (filter.value !== (next ?? "")) filter.value = next ?? "";
      status = next;
      void run(false);
    },
  };
}

export const views: ViewDef[] = DOC_LISTS.map(listView);
