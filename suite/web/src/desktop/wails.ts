import type { Call } from "@wailsio/runtime";
import type { Chrome, Desktop, DialogAnswer } from "./index.js";

const service = "github.com/frostyard/frostui/suite/desktop.pageDesktop.";
const methods = {
  chrome: "Chrome",
  window: "Window",
  popupMenu: "PopupMenu",
  print: "Print",
  openFile: "OpenFile",
  saveFile: "SaveFile",
  ask: "Ask",
  warn: "Warn",
} as const;

export const runtimeReady = "wails:runtime-config-ready";

export function isWailsWindow() {
  return (
    typeof window !== "undefined" &&
    window.top === window &&
    "_wails" in window &&
    typeof window._wails === "object" &&
    window._wails !== null &&
    "environment" in window._wails &&
    typeof window._wails.environment === "object" &&
    window._wails.environment !== null &&
    "OS" in window._wails.environment &&
    typeof window._wails.environment.OS === "string" &&
    "invoke" in window._wails &&
    typeof window._wails.invoke === "function"
  );
}

type Runtime = { Call: { ByName: (...args: Parameters<typeof Call.ByName>) => Promise<unknown> } };

// Wails serves its build of @wailsio/runtime here, so a browser-only app
// need not install the optional peer or bundle a second copy of the runtime.
const runtimeURL = "/wails/runtime.js";

export function createWailsDesktop(
  browser: Desktop,
  load = (): Promise<Runtime> => import(/* @vite-ignore */ runtimeURL),
) {
  if (!isWailsWindow()) return browser;
  let runtime: Promise<Runtime> | undefined;
  async function call<T>(method: keyof typeof methods, ...args: unknown[]): Promise<T> {
    runtime ??= load();
    const { Call } = await runtime;
    return (await Call.ByName(`${service}${methods[method]}`, ...args)) as T;
  }

  let snapshot = browser.chrome();
  const listeners = new Set<() => void>();
  let pending = false;
  let changed = false;
  async function refresh() {
    changed = true;
    if (pending) return;
    pending = true;
    try {
      while (changed && listeners.size > 0) {
        changed = false;
        const next = await call<Chrome>("chrome");
        if (JSON.stringify(next) !== JSON.stringify(snapshot)) {
          snapshot = next;
          for (const listener of listeners) listener();
        }
      }
    } catch (error) {
      console.error("Could not read the desktop chrome", error);
    } finally {
      pending = false;
    }
  }

  return {
    ...browser,
    isDesktop: () => true,
    chrome: () => snapshot,
    onChromeChange(listener) {
      listeners.add(listener);
      if (listeners.size === 1) {
        window.addEventListener("frostui:chrome-change", refresh);
        void refresh();
      }
      return () => {
        listeners.delete(listener);
        if (listeners.size === 0) window.removeEventListener("frostui:chrome-change", refresh);
      };
    },
    window: (command) => call<void>("window", command),
    popupMenu: (request) => call<string | null>("popupMenu", request),
    async print() {
      if (!(await call<boolean>("print"))) await browser.print();
    },
    openFile: (request = {}) => call<string | null>("openFile", request),
    saveFile: (request = {}) => call<string | null>("saveFile", request),
    ask: (request) => call<DialogAnswer>("ask", request),
    warn: (request) => call<DialogAnswer>("warn", request),
  } satisfies Desktop;
}

function luminance(color: string) {
  const rgb = Number.parseInt(color.slice(1), 16);
  const linear = (shift: number) => {
    const s = ((rgb >> shift) & 255) / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(16) + 0.7152 * linear(8) + 0.0722 * linear(0);
}

export function applyDesktopAppearance(root: HTMLElement, { accent, scheme }: Chrome) {
  const previousScheme = root.getAttribute("data-theme");
  if (scheme) root.dataset.theme = scheme;
  const previousColors = new Map<string, [string, string]>();
  if (accent && /^#[\da-f]{6}$/i.test(accent)) {
    const light = luminance(accent) + 0.05;
    const contrast = 1.05 / light >= 4.5 ? "#ffffff" : light / (luminance("#02131f") + 0.05) >= 4.5 ? "#02131f" : null;
    if (contrast) {
      for (const [token, value] of Object.entries({
        "--accent": accent,
        "--accent-contrast": contrast,
        "--focus-ring": accent,
      })) {
        previousColors.set(token, [root.style.getPropertyValue(token), root.style.getPropertyPriority(token)]);
        root.style.setProperty(token, value);
      }
    }
  }
  return () => {
    if (scheme && root.dataset.theme === scheme) {
      if (previousScheme === null) delete root.dataset.theme;
      else root.dataset.theme = previousScheme;
    }
    for (const [token, [value, priority]] of previousColors) root.style.setProperty(token, value, priority);
  };
}
