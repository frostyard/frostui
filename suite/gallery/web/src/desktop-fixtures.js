import { createBrowserDesktop } from "@frostyard/frostui/desktop";
import { chromeLayouts } from "../../../testdata/chrome-layouts.ts";

export function fixtureDesktop(name) {
  if (!Object.hasOwn(chromeLayouts, name)) return undefined;
  const layout = chromeLayouts[name];
  const browser = createBrowserDesktop();
  const chrome = { platform: "linux", layout, maximized: false, doubleClick: "toggleMaximize", windowMenu: true };
  return { ...browser, chrome: () => chrome };
}
