import { createEngine } from "./engine";
import { mountApp } from "./ui/app";

const engine = createEngine({
  fetch: (input, init) => fetch(input, init),
  now: () => performance.now(),
});

mountApp(engine);
engine.start();
