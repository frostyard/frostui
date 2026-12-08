import type { Chrome, CloseKind, Desktop, DialogAnswer } from "./index.js";
import { loadWailsRuntime } from "./runtime.js";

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
  launch: "Launch",
  notify: "Notify",
  setScheme: "SetScheme",
  answerClose: "AnswerClose",
} as const;

const closeKinds: ReadonlySet<unknown> = new Set<CloseKind>([
  "titleBar",
  "compositor",
  "dependent",
  "appQuit",
  "systemQuit",
]);

export const runtimeReady = "wails:runtime-config-ready";

function wailsOS() {
  if (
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
  ) {
    return window._wails.environment.OS;
  }
  return undefined;
}

export function isWailsWindow() {
  return wailsOS() !== undefined;
}

export function createWailsDesktop(browser: Desktop, load = loadWailsRuntime) {
  const os = wailsOS();
  if (os === undefined) return browser;
  let runtime: ReturnType<typeof loadWailsRuntime> | undefined;
  const getRuntime = () => (runtime ??= load());
  async function call<T>(method: keyof typeof methods, ...args: unknown[]): Promise<T> {
    const { Call } = await getRuntime();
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
    onCloseRequest(listener) {
      const receive = (event: Event) => {
        if (!(event instanceof CustomEvent)) return;
        const detail: unknown = event.detail;
        if (
          typeof detail !== "object" ||
          detail === null ||
          !("id" in detail) ||
          typeof detail.id !== "number" ||
          !Number.isSafeInteger(detail.id) ||
          detail.id <= 0 ||
          !("kind" in detail) ||
          !isCloseKind(detail.kind)
        )
          return;
        listener(Object.freeze({ id: detail.id, kind: detail.kind }));
      };
      window.addEventListener("frostui:close-request", receive);
      void getRuntime().catch((error) => console.error("Could not start desktop close requests", error));
      return () => window.removeEventListener("frostui:close-request", receive);
    },
    answerClose: (answer) => call<void>("answerClose", answer),
    popupMenu: async (request) => (os === "windows" ? null : call<string | null>("popupMenu", request)),
    async print() {
      if (!(await call<boolean>("print"))) await browser.print();
    },
    openFile: (request = {}) => call<string | null>("openFile", request),
    saveFile: (request = {}) => call<string | null>("saveFile", request),
    ask: (request) => call<DialogAnswer>("ask", request),
    warn: (request) => call<DialogAnswer>("warn", request),
    onFileDrop(listener) {
      const receive = (event: Event) => {
        if (!(event instanceof CustomEvent)) return;
        const detail: unknown = event.detail;
        if (
          typeof detail !== "object" ||
          detail === null ||
          !("paths" in detail) ||
          !Array.isArray(detail.paths) ||
          detail.paths.length === 0 ||
          !detail.paths.every((path: unknown) => typeof path === "string" && path.length > 0)
        )
          return;
        listener({ paths: detail.paths });
      };
      window.addEventListener("frostui:file-drop", receive);
      // Wails queues window JavaScript until the runtime sends its ready message.
      void getRuntime().catch((error) => console.error("Could not start desktop file drops", error));
      return () => window.removeEventListener("frostui:file-drop", receive);
    },
    launch: (id) => call<void>("launch", id),
    notify: (request) => call<void>("notify", request),
    setScheme: (scheme) => call<void>("setScheme", scheme),
  } satisfies Desktop;
}

function isCloseKind(kind: unknown): kind is CloseKind {
  return closeKinds.has(kind);
}

function luminance(color: string) {
  const rgb = Number.parseInt(color.slice(1), 16);
  const linear = (shift: number) => {
    const s = ((rgb >> shift) & 255) / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(16) + 0.7152 * linear(8) + 0.0722 * linear(0);
}

export function applyDesktopAccent(root: HTMLElement, { accent }: Chrome) {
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
    for (const [token, [value, priority]] of previousColors) root.style.setProperty(token, value, priority);
  };
}
