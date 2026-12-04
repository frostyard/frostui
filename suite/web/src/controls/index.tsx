import { CSPProvider } from "@base-ui/react/csp-provider";
import { createContext, type ReactNode, useContext, useLayoutEffect, useState } from "react";
import type { Scheme } from "../theme.js";

export { Button, type ButtonProps } from "./Button.js";

function schemeFor(container: HTMLElement, media: MediaQueryList): Scheme {
  for (let scope = container.parentElement; scope; scope = scope.parentElement) {
    const scheme = scope.dataset.theme;
    if (scheme === "light" || scheme === "dark") return scheme;
  }
  return media.matches ? "dark" : "light";
}

const PortalContainer = createContext<HTMLDivElement | null>(null);

/** The nearest provider's portal target, or null until it mounts. */
export function useControlsPortalContainer(): HTMLDivElement | null {
  return useContext(PortalContainer);
}

/** Mounts a portal target alongside the app content in its own theme scope. */
export function ControlsProvider({ children }: { children: ReactNode }) {
  const [container, setContainer] = useState<HTMLDivElement | null>(null);

  useLayoutEffect(() => {
    const win = container?.ownerDocument.defaultView;
    if (!container || !win) return;

    const media = win.matchMedia("(prefers-color-scheme: dark)");
    const syncTheme = () => {
      container.dataset.theme = schemeFor(container, media);
    };
    const observer = new win.MutationObserver(syncTheme);
    for (let scope = container.parentElement; scope; scope = scope.parentElement) {
      observer.observe(scope, { attributes: true, attributeFilter: ["data-theme"] });
    }
    media.addEventListener("change", syncTheme);
    syncTheme();
    return () => {
      observer.disconnect();
      media.removeEventListener("change", syncTheme);
    };
  }, [container]);

  return (
    <CSPProvider disableStyleElements>
      <PortalContainer.Provider value={container}>
        {children}
        <div ref={setContainer} data-frostui-portals="" />
      </PortalContainer.Provider>
    </CSPProvider>
  );
}
