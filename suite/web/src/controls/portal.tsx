import { CSPProvider } from "@base-ui/react/csp-provider";
import { createContext, type ReactNode, useContext, useLayoutEffect, useState } from "react";
import type { Scheme } from "../theme.js";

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
      const next = schemeFor(container, media);
      if (container.dataset.theme !== next) container.dataset.theme = next;
    };
    let ancestry: HTMLElement[] = [];
    const subscribe = () => {
      const next: HTMLElement[] = [];
      for (let scope = container.parentElement; scope; scope = scope.parentElement) next.push(scope);
      if (next.length !== ancestry.length || next.some((scope, index) => scope !== ancestry[index])) {
        ancestry = next;
        observer.disconnect();
        // A detached root may reappear anywhere in this document.
        observer.observe(container.ownerDocument, { childList: true, subtree: !container.isConnected });
        for (const scope of ancestry) {
          observer.observe(scope, { attributes: true, attributeFilter: ["data-theme"], childList: true });
        }
      }
      syncTheme();
    };
    const observer = new win.MutationObserver(subscribe);
    media.addEventListener("change", syncTheme);
    subscribe();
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
