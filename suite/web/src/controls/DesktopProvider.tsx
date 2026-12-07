import {
  createContext,
  type ReactNode,
  type RefObject,
  useContext,
  useEffect,
  useMemo,
  useSyncExternalStore,
} from "react";
import { type Chrome, createBrowserDesktop, type Desktop } from "../desktop/index.js";
import { applyDesktopAccent, createWailsDesktop, isWailsWindow, runtimeReady } from "../desktop/wails.js";
import { applyScheme } from "../theme.js";
import type { ConfirmDialogHandle } from "./ConfirmDialog.js";

const DesktopContext = createContext<Desktop | null>(null);

export type DesktopProviderProps = {
  children: ReactNode;
  desktop?: Desktop;
  /** Ref to the app's mounted ConfirmDialog, used by the default browser adapter. */
  confirmDialog?: RefObject<ConfirmDialogHandle | null>;
};

export function DesktopProvider({ children, desktop, confirmDialog }: DesktopProviderProps) {
  const host = useSyncExternalStore(
    desktop ? ignoreSubscription : subscribeRuntime,
    desktop ? notWails : isWailsWindow,
    notWails,
  );
  const value = useMemo(() => {
    if (desktop) return desktop;
    const browser = createBrowserDesktop({
      confirm: (request) =>
        confirmDialog?.current?.request({ ...request, onConfirm: () => {} }) ?? Promise.resolve(false),
    });
    return host ? createWailsDesktop(browser) : browser;
  }, [desktop, confirmDialog, host]);

  useEffect(() => {
    if (desktop || !host) return;
    let restore = () => {};
    const update = () => {
      restore();
      restore = applyDesktopAppearance(document.documentElement, value.chrome());
    };
    const unsubscribe = value.onChromeChange(update);
    update();
    return () => {
      unsubscribe();
      restore();
    };
  }, [desktop, host, value]);

  return <DesktopContext.Provider value={value}>{children}</DesktopContext.Provider>;
}

const notWails = () => false;
const ignoreSubscription = () => () => {};
function subscribeRuntime(listener: () => void) {
  window.addEventListener(runtimeReady, listener);
  return () => window.removeEventListener(runtimeReady, listener);
}

export function useDesktop(): Desktop {
  const desktop = useContext(DesktopContext);
  if (!desktop) throw new Error("useDesktop requires a DesktopProvider");
  return desktop;
}

export function useChrome() {
  const desktop = useDesktop();
  const { subscribe, snapshot } = useMemo(
    () => ({
      subscribe: (listener: () => void) => desktop.onChromeChange(listener),
      snapshot: () => desktop.chrome(),
    }),
    [desktop],
  );
  return useSyncExternalStore(subscribe, snapshot, snapshot);
}

export function applyDesktopAppearance(root: HTMLElement, chrome: Chrome) {
  const { scheme, platform } = chrome;
  const previousScheme = root.getAttribute("data-theme");
  const appliesScheme = platform !== "browser" || scheme !== undefined;
  if (appliesScheme) applyScheme(root, scheme ?? null);
  const restoreAccent = applyDesktopAccent(root, chrome);
  return () => {
    if (appliesScheme && root.getAttribute("data-theme") === (scheme ?? null)) {
      if (previousScheme === null) delete root.dataset.theme;
      else root.dataset.theme = previousScheme;
    }
    restoreAccent();
  };
}
