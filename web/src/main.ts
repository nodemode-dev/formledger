import { createEngine } from "./engine";
import { mountApp } from "./ui/app";
import { revealApp } from "./ui/dom";
import { noticeEntry } from "./ui/desktop-entry";

const engine = createEngine({
  fetch: (input, init) => fetch(input, init),
  now: () => performance.now(),
  location: { pathname: location.pathname, search: location.search },
});

mountApp(engine);
engine.start();
revealApp();
noticeEntry();
