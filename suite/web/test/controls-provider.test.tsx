import { Dialog } from "@base-ui/react/dialog";
import { ScrollArea } from "@base-ui/react/scroll-area";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ControlsProvider, useControlsPortalContainer } from "../src/controls/index.js";
import { blocks, read } from "./css.js";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  delete document.documentElement.dataset.theme;
});

function PortalProbe() {
  const container = useControlsPortalContainer();
  if (!container) return null;
  return (
    <Dialog.Root defaultOpen modal={false}>
      <Dialog.Portal container={container}>
        <div data-testid="portal-content" />
      </Dialog.Portal>
    </Dialog.Root>
  );
}

it("controls: Base UI injects no style elements", () => {
  const scrollArea = <ScrollArea.Root />;
  const view = render(<ControlsProvider>{scrollArea}</ControlsProvider>);
  expect(document.querySelector("style")).toBeNull();
  view.rerender(scrollArea);
  // React 19 hoists this style to the document head and keeps it after unmount.
  const style = document.head.querySelector("style");
  expect(style?.textContent).toContain("scrollbar-width");
  style?.remove();
});

it("controls: open portals track the document theme and keep their container", async () => {
  const root = document.documentElement;
  root.dataset.theme = "light";
  render(
    <ControlsProvider>
      <PortalProbe />
    </ControlsProvider>,
  );
  const content = screen.getByTestId("portal-content");
  const portal = content.closest("[data-frostui-portals]");
  expect(portal?.ownerDocument).toBe(document);
  expect(portal?.getAttribute("data-theme")).toBe("light");

  root.dataset.theme = "dark";
  await waitFor(() => expect(portal?.getAttribute("data-theme")).toBe("dark"));
  expect(screen.getByTestId("portal-content")).toBe(content);
  expect(content.closest("[data-frostui-portals]")).toBe(portal);
});

it("controls: an auto-themed portal follows its window preference", () => {
  const query = "(prefers-color-scheme: dark)";
  const matchMedia = window.matchMedia.bind(window);
  const media = matchMedia(query);
  const matches = vi.spyOn(media, "matches", "get").mockReturnValue(false);
  vi.spyOn(window, "matchMedia").mockImplementation((value) => (value === query ? media : matchMedia(value)));
  render(
    <ControlsProvider>
      <PortalProbe />
    </ControlsProvider>,
  );
  const portal = screen.getByTestId("portal-content").closest("[data-frostui-portals]");
  expect(portal?.getAttribute("data-theme")).toBe("light");

  matches.mockReturnValue(true);
  media.dispatchEvent(new Event("change"));
  expect(portal?.getAttribute("data-theme")).toBe("dark");
});

it("controls: portal aliases resolve the local theme tokens", () => {
  document.documentElement.dataset.theme = "dark";
  const style = document.createElement("style");
  // happy-dom does not implement Tailwind at-rules. Use the bridge's actual
  // selector and declarations and a variable-consuming rule as the probe.
  const bridge = blocks(read("controls.css"), /:where\(:root, \[data-theme\]\)\s*\{/);
  style.textContent = `${read("tokens.css")}
    :where(:root, [data-theme]) {${bridge.join("")}}
    .app-theme { --accent: #84502c; --bg-window: #ffffff; }
    [data-testid="portal-content"] { color: var(--ui-primary); background-color: var(--ui-background); }`;
  document.head.append(style);

  try {
    const view = render(
      <section className="app-theme" data-theme="light">
        <ControlsProvider>
          <PortalProbe />
        </ControlsProvider>
      </section>,
    );
    const content = screen.getByTestId("portal-content");
    const scope = view.container.querySelector("section");
    expect(scope?.contains(content)).toBe(true);
    expect(content.closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe("light");
    expect(getComputedStyle(content).color).toBe("#84502c");
    expect(getComputedStyle(content).backgroundColor).toBe("#ffffff");
  } finally {
    style.remove();
  }
});
