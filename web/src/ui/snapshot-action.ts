import { ApiError, type Engine } from "../engine";
import { toast } from "./toast";

interface Written {
  file: string;
  folder: string;
  path: string;
  tables: { name: string; rows: number }[];
  rows: number;
}

const ID = "snapshot";
let running = false;

const count = (n: number, one: string, many: string): string => `${n.toLocaleString("en-US")} ${n === 1 ? one : many}`;

export async function writeSnapshot(engine: Engine): Promise<void> {
  if (running) return;
  running = true;
  toast({ id: ID, tone: "info", message: "Writing a snapshot of the ledger...", durationMs: 60000 });
  try {
    const w = await engine.api.call<Written>("POST", "/api/snapshot");
    toast({
      id: ID,
      tone: "success",
      message: `Snapshot written to ${w.path}. It holds ${count(w.tables.length, "table", "tables")} and ${count(w.rows, "row", "rows")}.`,
      durationMs: 12000,
    });
  } catch (e) {
    const message = e instanceof ApiError && e.status === 403 ? "Only the owner can write a snapshot." : e instanceof Error ? e.message : "The snapshot was not written.";
    toast({ id: ID, tone: "danger", message, durationMs: 8000 });
  } finally {
    running = false;
  }
}
