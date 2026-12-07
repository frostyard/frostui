import { createBrowserDesktop } from "@frostyard/frostui/desktop";
import { createWailsDesktop } from "../../src/desktop/wails.js";

const desktop = createWailsDesktop(createBrowserDesktop());
desktop.onChromeChange(() => {});
document.body.textContent = JSON.stringify({
  isDesktop: desktop.isDesktop(),
  layout: desktop.chrome().layout,
});
