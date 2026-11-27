import { createEngine } from "./engine";
import { mountApp } from "./ui/app";

const engine = createEngine({
  fetch: (input, init) => fetch(input, init),
  now: () => performance.now(),
  location: { pathname: location.pathname, search: location.search },
});

mountApp(engine);
engine.start();
