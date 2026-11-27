import { Commands } from "./commands";
import { HealthMonitor, initialHealth, type FetchFn, type Health } from "./health";
import { State } from "./state";

export type Route = "home";

export interface AppState {
  route: Route;
  health: Health;
  checking: boolean;
}

export interface EngineOptions {
  fetch: FetchFn;
  now: () => number;
}

export interface Engine {
  state: State<AppState>;
  commands: Commands;
  start(): void;
  stop(): void;
}

export function createEngine(options: EngineOptions): Engine {
  const state = new State<AppState>({ route: "home", health: initialHealth, checking: false });
  const commands = new Commands();
  const health = new HealthMonitor(
    options.fetch,
    {
      get: () => state.get("health"),
      set: (value) => state.set("health", value),
      setChecking: (value) => state.set("checking", value),
    },
    options.now,
  );

  commands.register({
    id: "nav.home",
    label: () => "Home",
    group: () => "Navigation",
    mutates: false,
    run: () => state.set("route", "home"),
  });

  commands.register({
    id: "server.check",
    label: () => "Check the server",
    group: () => "Server",
    mutates: false,
    run: () => health.check(),
  });

  return {
    state,
    commands,
    start: () => health.start(),
    stop: () => health.stop(),
  };
}

export type { Health, HealthPhase } from "./health";
export type { Command, CommandSpec } from "./commands";
