import { listAll, MASTERS, cell, type Master, type Row } from "../../engine/masters";
import { ApiError } from "../../engine/session";
import { h } from "../dom";
import type { IconName } from "../icons";
import { mountTable, type TableHandle } from "../parts/table";
import type { ViewContext, ViewDef } from "../views";

const ICONS: Record<string, IconName> = { customers: "user", suppliers: "user" };

function mountMaster(m: Master, host: HTMLElement, ctx: ViewContext): { show(): void } {
  const root = h("div", { class: "masters" });
  const listHost = h("div", { class: "masters__list" });
  root.append(listHost);
  host.append(root);

  const table: TableHandle<Row> = mountTable<Row>(listHost, {
    label: m.title,
    columns: m.columns.map((c) => ({ key: c.key, label: c.label, width: c.width, align: c.end ? "end" : "start", text: (r: Row) => cell(r, c.key) })),
    rowKey: (r) => String(r.id),
    empty: `No ${m.title.toLowerCase()} yet.`,
  });

  let loaded = false;
  const load = async () => {
    table.setBusy(true);
    try {
      table.setRows(await listAll(ctx.api, m));
      table.setError("");
      loaded = true;
    } catch (e) {
      table.setError(e instanceof ApiError ? e.message : "The list could not be read.");
    } finally {
      table.setBusy(false);
    }
  };

  return {
    show() {
      if (!loaded) void load();
    },
  };
}

export const views: ViewDef[] = MASTERS.map((m) => {
  let mounted: { show(): void } | null = null;
  return {
    id: m.id,
    title: m.title,
    group: "Setup",
    nav: true,
    icon: ICONS[m.id] ?? "logo",
    mount(host, ctx) {
      mounted = mountMaster(m, host, ctx);
    },
    show() {
      mounted?.show();
    },
  };
});
