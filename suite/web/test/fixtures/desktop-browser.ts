import { createBrowserDesktop } from "@frostyard/frostui/desktop";

const desktop = createBrowserDesktop();
document.body.textContent = JSON.stringify({
  isDesktop: desktop.isDesktop(),
  layout: desktop.chrome().layout,
});
