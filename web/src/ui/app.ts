import type { Engine, Health } from "../engine";
import { delayedIndicator, ref, setAttr, setText } from "./dom";
import { openPalette } from "./command-palette";
import { writeSnapshot } from "./snapshot-action";
import { dismissToast, toast } from "./toast";
import { mountAccount } from "./account";
import { mountKeyNotice } from "./key-notice";
import { mountHome } from "./home";
import { attachDock, installAgent, toggleDock } from "./prefs";
import { desktopTitlebar, mountTitlebar, setDesktopTitlebar, titlebarSettingShown } from "./titlebar";
import { applyTheme, followSystem, setMode } from "./themes";
import { hashFor, mountViews } from "./views";
import { SHELL_COMMANDS, type ShellCommandId } from "../engine/commands";
import { mountMenus } from "./menus";
import { mountDock, openAssistant, reserveDock } from "../dock-adapter";
import { mountPrefsDialog, type PrefsDialog } from "./prefs-dialog";
import { mountSelectMenus } from "./select-menu";
import { mountSidebar, toggleSidebar } from "./sidebar";
import { watchTrafficLights } from "./traffic-lights";
import { mountAgentBridge } from "./agent-bridge";
import { scaleChord } from "./ui-scale";
import { markForm, onAndroid, printOnAndroid } from "../android";

const SERVER_TOAST = "server-health";

let prefsDialog: PrefsDialog | null = null;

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

function bindUserMenu(engine: Engine): void {
  const chip = ref<HTMLButtonElement>("user-chip");
  const menu = ref("user-menu");
  const avatar = ref("user-avatar");
  const close = () => {
    menu.classList.remove("is-visible");
    menu.hidden = true;
    setAttr(chip, "aria-expanded", "false");
  };
  const open = () => {
    menu.hidden = false;
    const r = chip.getBoundingClientRect();
    menu.style.insetInlineStart = `${r.left}px`;
    menu.style.insetBlockEnd = `${window.innerHeight - r.top + 4}px`;
    menu.style.inlineSize = `${Math.max(r.width, 220)}px`;
    setAttr(chip, "aria-expanded", "true");
    requestAnimationFrame(() => menu.classList.add("is-visible"));
  };
  chip.addEventListener("click", () => (menu.hidden ? open() : close()));
  menu.addEventListener("click", (e) => {
    const choice = (e.target as HTMLElement).closest<HTMLElement>("[data-theme-choice]")?.dataset.themeChoice;
    if (choice === "light" || choice === "dark" || choice === "auto") setMode(choice);
    close();
  });
  document.addEventListener("pointerdown", (e) => {
    if (!menu.hidden && !menu.contains(e.target as Node) && !chip.contains(e.target as Node)) close();
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !menu.hidden) {
      close();
      chip.focus();
    }
  });
  followSystem();
  applyTheme();
  engine.state.watch(
    "me",
    (me) => {
      const n = me ? me.user.name || me.user.email || "Owner" : "";
      const parts = n.split(/[\s@.]+/).filter(Boolean);
      setText(avatar, ((parts[0]?.[0] ?? "") + (parts[1]?.[0] ?? "")).toUpperCase());
    },
    { immediate: true },
  );
}

function bindHistory(engine: Engine): void {
  const back = ref<HTMLButtonElement>("nav-back");
  const fwd = ref<HTMLButtonElement>("nav-forward");
  const group = ref("topbar-group");
  let depth = 0;
  let max = 0;
  history.replaceState({ ...(history.state as object | null), flDepth: 0 }, "");
  const sync = () => {
    back.disabled = depth <= 0;
    fwd.disabled = depth >= max;
  };
  window.addEventListener("hashchange", () => {
    const st = history.state as { flDepth?: number } | null;
    if (st && typeof st.flDepth === "number") depth = st.flDepth;
    else {
      depth += 1;
      max = depth;
      history.replaceState({ flDepth: depth }, "");
    }
    sync();
  });
  back.addEventListener("click", () => history.back());
  fwd.addEventListener("click", () => history.forward());
  engine.state.watch(
    "route",
    (route) => {
      const eyebrow = document.querySelector(`[data-view="${route}"] .page__eyebrow`);
      setText(group, eyebrow?.textContent ?? "");
    },
    { immediate: true },
  );
  sync();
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

function bindCommands(engine: Engine): void {
  const inApp = () => engine.state.get("screen") === "app";
  const go = (id: string, params?: Record<string, string>) => () => {
    location.hash = hashFor(id, params);
  };
  const add = (id: string, label: string, group: string, run: () => void, mutates = false) =>
    engine.commands.register({ id, label: () => label, group: () => group, mutates, enabled: inApp, run });
  engine.commands.register({ id: "palette.open", label: () => "Find a command", group: () => "Help", mutates: false, run: () => openPalette(engine) });
  add("new.salesInvoice", "New invoice", "New", go("sales-doc", { kind: "invoice" }));
  add("new.quote", "New quote", "New", go("sales-doc", { kind: "quote" }));
  add("new.salesOrder", "New sales order", "New", go("sales-doc", { kind: "order" }));
  add("new.purchaseOrder", "New purchase order", "New", go("purchase-doc", { kind: "order" }));
  add("new.purchaseInvoice", "New purchase invoice", "New", go("purchase-doc", { kind: "invoice" }));
  add("new.paymentIn", "Receive payment", "New", go("payment-in"));
  add("new.paymentOut", "Make payment", "New", go("payment-out"));
  add("file.exportCsv", "Export CSV", "File", () => {
    const btn = document.querySelector<HTMLButtonElement>("[data-view][data-active] [data-export]");
    if (btn && !btn.disabled) btn.click();
    else toast({ tone: "info", message: "This screen has nothing to export. Open a list or a report first." });
  });
  add("file.print", "Print", "File", () => (onAndroid() ? void printOnAndroid() : window.print()));
  add("file.snapshot", "Write snapshot", "File", () => void writeSnapshot(engine));
  add("nav.back", "Back", "View", () => history.back());
  add("nav.forward", "Forward", "View", () => history.forward());
  add("shell.toggleSidebar", "Toggle sidebar", "View", toggleSidebar);
  add("shell.theme.toggle", "Toggle dark mode", "View", () => {
    setMode(document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark");
  });
  const shell: Record<ShellCommandId, () => void> = {
    "app.home": () => engine.commands.run("nav.home"),
    "app.preferences": () => prefsDialog?.open(),
    "view.dock": () => toggleDock(),
    "view.assistant": () => openAssistant(),
    "view.desktop-titlebar": () => {
      const on = !desktopTitlebar();
      void setDesktopTitlebar(on).then((ok) => {
        if (!ok) toast({ tone: "danger", message: "FormLedger could not change its titlebar. Try again." });
      });
    },
  };
  for (const spec of SHELL_COMMANDS) {
    const linuxOnly = spec.id === "view.desktop-titlebar";
    engine.commands.register({
      id: spec.id,
      label: () => spec.label,
      group: () => spec.group,
      mutates: false,
      enabled: () => inApp() && (!linuxOnly || titlebarSettingShown()),
      hidden: () => linuxOnly && !titlebarSettingShown(),
      run: shell[spec.id],
    });
  }
  for (const [kind, name] of [["claude", "Claude Code"], ["codex", "Codex"], ["opencode", "OpenCode"], ["grok", "Grok Build"], ["cursor", "Cursor"], ["antigravity", "Antigravity"], ["ollama", "Ollama"]] as const) {
    engine.commands.register({
      id: `dock.install.${kind}`,
      label: () => `Install ${name}`,
      group: () => "View",
      description: `Runs the maker's install command for ${name} in a new agent dock tab, with the command shown in the tab, and opens ${name} there when it is done.`,
      mutates: true,
      risky: true,
      enabled: inApp,
      run: () => installAgent(kind),
    });
  }
  add("help.about", "About FormLedger", "Help", () => prefsDialog?.open("about"));
  add("shell.showShortcuts", "Keyboard shortcuts", "Help", () =>
    toast({ tone: "info", message: "Search: Ctrl or Cmd+P. Find a command: Ctrl or Cmd+Shift+P. Print: Ctrl or Cmd+Alt+P. Sidebar: Ctrl or Cmd+\\. Dark mode: Ctrl or Cmd+Shift+L. Preferences: Ctrl or Cmd+comma. Back and forward: Ctrl or Cmd+[ and ]." }),
  );
  ref<HTMLButtonElement>("nav-search").addEventListener("click", () => engine.commands.run("palette.open"));
  document.addEventListener("keydown", (e) => {
    const mod = e.metaKey || e.ctrlKey;
    if (!mod) return;
    if (scaleChord(e)) {
      e.preventDefault();
      return;
    }
    const k = e.key.toLowerCase();
    const p = e.code === "KeyP";
    const id = e.altKey ? (p && !e.shiftKey ? "file.print" : null) : p ? "palette.open" : e.shiftKey && k === "l" ? "shell.theme.toggle" : !e.shiftKey && e.key === "\\" ? "shell.toggleSidebar" : !e.shiftKey && e.key === "," ? "app.preferences" : null;
    if (!id || !inApp()) return;
    e.preventDefault();
    engine.commands.run(id);
  });
  (window as unknown as { __formledgerRun?: (id: string) => void }).__formledgerRun = (id) => {
    if (inApp()) engine.commands.run(id);
  };
}

function bindTools(engine: Engine): void {
  const dockBtn = ref<HTMLButtonElement>("dock-toggle");
  dockBtn.addEventListener("click", () => engine.commands.run("view.dock"));
  document.addEventListener("formledger:dock", (e) => {
    const open = String((e as CustomEvent<{ open?: boolean }>).detail?.open === true);
    if (dockBtn.getAttribute("aria-pressed") !== open) dockBtn.setAttribute("aria-pressed", open);
  });
  document.addEventListener("click", (e) => {
    const opener = (e.target as Element | null)?.closest?.("[data-prefs-open]");
    if (!opener) return;
    e.preventDefault();
    engine.commands.run("app.preferences");
  });
}

function mountShell(engine: Engine): void {
  const enabled = (id: string) => {
    const c = engine.commands.get(id);
    return !!c && c.enabled?.() !== false;
  };
  mountMenus(ref("menubar-host"), (id) => void engine.commands.run(id), enabled);
  mountTitlebar(ref("menubar-host"));
  mountSelectMenus();
  attachDock(mountDock(ref("dock-host"), engine.commands, () => prefsDialog?.open("assistant")));
  prefsDialog = mountPrefsDialog(engine);
}

export function mountApp(engine: Engine): void {
  markForm();
  reserveDock();
  watchTrafficLights();
  mountSidebar();
  bindCommands(engine);
  bindTools(engine);
  bindNav(engine);
  bindUserMenu(engine);
  bindHistory(engine);
  bindStatus(engine);
  mountHome(engine);
  mountAccount(engine);
  mountKeyNotice(engine);
  mountViews(engine);
  mountShell(engine);
  mountAgentBridge(engine);
}
