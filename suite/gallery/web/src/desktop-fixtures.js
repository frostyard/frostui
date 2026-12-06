import { createBrowserDesktop } from "@frostyard/frostui/desktop";

const layouts = new Map([
  ["close-only", { left: [], right: ["close"] }],
  ["right", { left: [], right: ["minimize", "maximize", "close"] }],
  ["left", { left: ["close", "minimize", "maximize"], right: [] }],
]);

export function fixtureDesktop(name) {
  const layout = layouts.get(name);
  if (!layout) return undefined;
  const browser = createBrowserDesktop();
  const chrome = { platform: "linux", layout, maximized: false, doubleClick: "toggleMaximize", windowMenu: true };
  return { ...browser, chrome: () => chrome };
}
