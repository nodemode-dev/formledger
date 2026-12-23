import { createEngine } from "./engine";
import { mountApp } from "./ui/app";
import { hideBrowserMenu } from "./ui/browser-menu";
import { revealApp } from "./ui/dom";
import { noticeEntry } from "./ui/desktop-entry";
import { bootScale, syncScale } from "./ui/ui-scale";

hideBrowserMenu();
bootScale();
void syncScale();

const engine = createEngine({
  fetch: (input, init) => fetch(input, init),
  now: () => performance.now(),
  location: { pathname: location.pathname, search: location.search },
});

mountApp(engine);
engine.start();
revealApp();
noticeEntry();
