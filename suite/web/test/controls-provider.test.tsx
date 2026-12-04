import { Dialog } from "@base-ui/react/dialog";
import { ScrollArea } from "@base-ui/react/scroll-area";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ControlsProvider, useControlsPortalContainer } from "../src/controls/index.js";
import { read } from "./css.js";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  delete document.documentElement.dataset.theme;
  document.head.querySelector("[data-bridge-probe]")?.remove();
});

function PortalProbe({ id = "portal-content" } = {}) {
  const container = useControlsPortalContainer();
  if (!container) return null;
  return (
    <Dialog.Root defaultOpen modal={false}>
      <Dialog.Portal container={container}>
        <div data-testid={id} />
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function installBridgeStyles() {
  const style = document.createElement("style");
  style.dataset.bridgeProbe = "";
  // The DOM runner reads the real CSS aliases without compiling Tailwind utilities.
  const [aliases] = read("controls.css").split("@theme inline");
  style.textContent = `${read("tokens.css")}
    ${aliases}
    .app-theme { --accent: #84502c; --bg-window: #ffffff; }
    [data-testid="portal-content"] { color: var(--ui-primary); background-color: var(--ui-background); }`;
  document.head.append(style);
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
  installBridgeStyles();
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
  expect(getComputedStyle(content).color).toBe("#2c6380");
  expect(getComputedStyle(content).backgroundColor).toBe("#ffffff");

  root.dataset.theme = "dark";
  await waitFor(() => expect(portal?.getAttribute("data-theme")).toBe("dark"));
  expect(screen.getByTestId("portal-content")).toBe(content);
  expect(content.closest("[data-frostui-portals]")).toBe(portal);
  expect(getComputedStyle(content).color).toBe("#47b8ef");
  expect(getComputedStyle(content).backgroundColor).toBe("#1e1e1e");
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
  installBridgeStyles();
  const view = render(
    <section className="app-theme" data-theme="light">
      <ControlsProvider>
        <PortalProbe />
      </ControlsProvider>
    </section>,
  );
  const content = screen.getByTestId("portal-content");
  expect(view.container.querySelector("section")?.contains(content)).toBe(true);
  expect(content.closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe("light");
  expect(getComputedStyle(content).color).toBe("#84502c");
  expect(getComputedStyle(content).backgroundColor).toBe("#ffffff");
});

it("controls: nested portals follow local theme changes and a moved root without remounting", async () => {
  document.documentElement.dataset.theme = "light";
  const first = document.createElement("section");
  const second = document.createElement("section");
  const host = document.createElement("div");
  second.dataset.theme = "dark";
  first.append(host);
  document.body.append(first, second);
  try {
    const view = render(
      <ControlsProvider>
        <PortalProbe id="outer-portal" />
        <section data-theme="dark" data-testid="nested-theme">
          <ControlsProvider>
            <PortalProbe id="inner-portal" />
          </ControlsProvider>
        </section>
      </ControlsProvider>,
      { container: host },
    );
    const outer = view.getByTestId("outer-portal");
    const inner = view.getByTestId("inner-portal");
    const target = (node: HTMLElement) => node.closest("[data-frostui-portals]") as HTMLElement;
    expect(target(outer).dataset.theme).toBe("light");
    expect(target(inner).parentElement).toBe(view.getByTestId("nested-theme"));
    expect(target(inner).dataset.theme).toBe("dark");

    const outerTarget = target(outer);
    second.append(host);
    await waitFor(() => expect(outerTarget.dataset.theme).toBe("dark"));
    expect(target(outer)).toBe(outerTarget);
    first.dataset.theme = "light";
    second.dataset.theme = "light";
    view.getByTestId("nested-theme").dataset.theme = "dark";
    await waitFor(() => expect(outerTarget.dataset.theme).toBe("light"));
    expect(target(inner).dataset.theme).toBe("dark");

    view.getByTestId("nested-theme").dataset.theme = "light";
    second.dataset.theme = "dark";
    await waitFor(() => {
      expect(outerTarget.dataset.theme).toBe("dark");
      expect(target(inner).dataset.theme).toBe("light");
    });
    view.unmount();
  } finally {
    first.remove();
    second.remove();
  }
});

it("controls: disconnects theme and preference subscriptions on unmount", () => {
  const disconnect = vi.spyOn(window.MutationObserver.prototype, "disconnect");
  const media = window.matchMedia("(prefers-color-scheme: dark)");
  vi.spyOn(window, "matchMedia").mockReturnValue(media);
  const add = vi.spyOn(media, "addEventListener");
  const remove = vi.spyOn(media, "removeEventListener");
  const view = render(
    <ControlsProvider>
      <span>Content</span>
    </ControlsProvider>,
  );
  const listener = add.mock.calls.find(([type]) => type === "change")?.[1];
  expect(listener).toBeTypeOf("function");
  disconnect.mockClear();
  view.unmount();
  expect(disconnect).toHaveBeenCalledTimes(1);
  expect(remove).toHaveBeenCalledWith("change", listener);
});

it.each(["flex", "grid"])("controls: its portal target generates no %s layout box", (display) => {
  installBridgeStyles();
  const view = render(
    <section style={{ display }}>
      <ControlsProvider>
        <button type="button">Content</button>
      </ControlsProvider>
    </section>,
  );
  const target = view.container.querySelector("[data-frostui-portals]") as HTMLElement;
  expect(target.childNodes).toHaveLength(0);
  expect(getComputedStyle(target).display).toBe("contents");
});
