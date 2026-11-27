import type { Engine, Health } from "../engine";
import { delayedIndicator, ref, setAttr, setText } from "./dom";
import { dismissToast, toast } from "./toast";
import { mountAccount } from "./account";
import { mountViews } from "./views";

const SERVER_TOAST = "server-health";

function statusText(health: Health): string {
  switch (health.phase) {
    case "ok":
      return "Server answers";
    case "degraded":
      return "Server answers with an error";
    case "down":
      return "Server does not answer";
    default:
      return "";
  }
}

function bindStatus(engine: Engine): void {
  const line = ref("status");
  const text = ref("status-text");
  const version = ref("status-version");
  let settled = false;
  let wasOk = false;

  const endIndicator = delayedIndicator(
    () => {
      if (!settled) setText(text, "Checking the server");
    },
    () => undefined,
  );

  engine.state.watch("health", (health) => {
    if (health.phase === "idle") return;
    if (!settled) {
      settled = true;
      endIndicator();
    }
    setAttr(line, "data-phase", health.phase);
    setText(text, statusText(health));
    setText(version, health.version ? `v${health.version.replace(/^v/, "")}` : "");
    if (health.phase === "ok") {
      if (!wasOk) dismissToast(SERVER_TOAST);
      wasOk = true;
    } else if (wasOk) {
      wasOk = false;
      toast({ id: SERVER_TOAST, tone: "warning", message: "The server stopped answering. Retrying.", durationMs: 0 });
    }
  });
}

function bindNav(engine: Engine): void {
  const home = ref<HTMLAnchorElement>("nav-home");
  home.addEventListener("click", (e) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
    e.preventDefault();
    engine.commands.run("nav.home");
  });
  engine.state.watch(
    "route",
    (route) => {
      setAttr(document.documentElement, "data-route", route);
      setAttr(home, "aria-current", route === "home" ? "page" : null);
    },
    { immediate: true },
  );
}

export function mountApp(engine: Engine): void {
  bindNav(engine);
  bindStatus(engine);
  mountAccount(engine);
  mountViews(engine);
}
