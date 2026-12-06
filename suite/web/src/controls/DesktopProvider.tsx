import { createContext, type ReactNode, type RefObject, useContext, useMemo, useSyncExternalStore } from "react";
import { createBrowserDesktop, type Desktop } from "../desktop/index.js";
import type { ConfirmDialogHandle } from "./ConfirmDialog.js";

const DesktopContext = createContext<Desktop | null>(null);

export type DesktopProviderProps = {
  children: ReactNode;
  desktop?: Desktop;
  /** Ref to the app's mounted ConfirmDialog, used by the default browser adapter. */
  confirmDialog?: RefObject<ConfirmDialogHandle | null>;
};

export function DesktopProvider({ children, desktop, confirmDialog }: DesktopProviderProps) {
  const value = useMemo(
    () =>
      desktop ??
      createBrowserDesktop({
        confirm: (request) =>
          confirmDialog?.current?.request({ ...request, onConfirm: () => {} }) ?? Promise.resolve(false),
      }),
    [desktop, confirmDialog],
  );

  return <DesktopContext.Provider value={value}>{children}</DesktopContext.Provider>;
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
