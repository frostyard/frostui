import { readFileSync } from "node:fs";
import { Button, DesktopProvider, TitleBar } from "@frostyard/frostui/controls";
import { type Chrome, createBrowserDesktop, type Desktop, type WindowCommand } from "@frostyard/frostui/desktop";
import { fireEvent, render, screen, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, it, vi } from "vitest";
import { chromeLayouts } from "../../testdata/chrome-layouts.js";
import { setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();

// Happy DOM's CSS parser needs single-line selector functions.
const controlsCSS = readFileSync("src/controls.css", "utf8").replace(/\s*\n\s*/g, " ");

// Happy DOM omits inherited drag and pointer properties from computed style.
function inheritedStyle(element: Element, property: string): string {
  const value = getComputedStyle(element).getPropertyValue(property).trim();
  return value || (element.parentElement ? inheritedStyle(element.parentElement, property) : "");
}

function fixture(layout: Chrome["layout"], options?: Partial<Chrome>) {
  const chrome: Chrome = {
    platform: "linux",
    layout,
    maximized: false,
    doubleClick: "toggleMaximize",
    windowMenu: true,
    ...options,
  };
  return {
    ...createBrowserDesktop(),
    isDesktop: () => true,
    chrome: () => chrome,
    window: vi.fn<Desktop["window"]>(),
  };
}

function scene(desktop: Desktop, children: ReactNode = "Documents") {
  return (
    <DesktopProvider desktop={desktop}>
      <style>{controlsCSS}</style>
      <TitleBar>{children}</TitleBar>
    </DesktopProvider>
  );
}

it("TitleBar: buttons follow the chrome layout", () => {
  const cases: {
    name: keyof typeof chromeLayouts;
    side: "left" | "right";
    labels: string[];
    commands: WindowCommand["kind"][];
  }[] = [
    { name: "close-only", side: "right", labels: ["Close"], commands: ["close"] },
    {
      name: "right",
      side: "right",
      labels: ["Minimize", "Maximize", "Close"],
      commands: ["minimize", "toggleMaximize", "close"],
    },
    {
      name: "left",
      side: "left",
      labels: ["Close", "Minimize", "Restore"],
      commands: ["close", "minimize", "toggleMaximize"],
    },
  ];
  const browser = createBrowserDesktop();
  const view = render(scene(browser));
  const bar = screen.getByRole("banner");
  expect(within(bar).queryByRole("button")).toBeNull();

  for (const { name, side, labels, commands } of cases) {
    const desktop = fixture(chromeLayouts[name], { maximized: name === "left" });
    view.rerender(scene(desktop));
    const content = within(bar).getByText("Documents");
    const group = side === "left" ? content.previousElementSibling : content.nextElementSibling;
    expect(group?.getAttribute("data-side"), `${name}: caption buttons must be on the ${side}`).toBe(side);
    expect(within(bar).getAllByRole("button")).toEqual(
      labels.map((label, index) => {
        const button = within(bar).getByRole("button", { name: label });
        expect(button.parentElement).toBe(group);
        fireEvent.click(button);
        expect(desktop.window).toHaveBeenNthCalledWith(index + 1, { kind: commands[index] });
        return button;
      }),
    );
    expect(desktop.window).toHaveBeenCalledTimes(commands.length);
  }

  view.rerender(scene(browser));
  expect(within(bar).queryByRole("button")).toBeNull();
});

it("TitleBar: Windows uses caption buttons and sends a right click on the bar to the system menu", () => {
  const desktop = fixture(chromeLayouts.right, { platform: "windows", maximized: true });
  render(scene(desktop, <Button>Search</Button>));
  const bar = screen.getByRole("banner");
  const buttons = within(bar).getByRole("group", { name: "Window controls" });
  expect(
    within(buttons)
      .getAllByRole("button")
      .map((button) => button.getAttribute("aria-label")),
  ).toEqual(["Minimize", "Restore", "Close"]);
  fireEvent.click(within(buttons).getByRole("button", { name: "Restore" }));
  expect(fireEvent.contextMenu(bar, { button: 2, clientX: 45, clientY: 10 })).toBe(false);
  fireEvent.contextMenu(within(bar).getByRole("button", { name: "Search" }), { button: 2 });
  fireEvent.contextMenu(within(buttons).getByRole("button", { name: "Close" }), { button: 2 });
  expect(desktop.window.mock.calls).toEqual([[{ kind: "toggleMaximize" }], [{ kind: "windowMenu", x: 45, y: 10 }]]);
});

it.each([
  { name: "close only", layout: chromeLayouts["close-only"], left: [], right: ["Close"] },
  { name: "left Close", layout: { left: ["close"], right: [] }, left: ["Close"], right: [] },
  {
    name: "custom order",
    layout: { left: ["maximize"], right: ["close", "minimize"] },
    left: ["Maximize"],
    right: ["Close", "Minimize"],
  },
] satisfies { name: string; layout: Chrome["layout"]; left: string[]; right: string[] }[])(
  "TitleBar: Windows honors the $name layout",
  ({ layout, left, right }) => {
    render(scene(fixture(layout, { platform: "windows" })));
    const bar = screen.getByRole("banner");
    const content = within(bar).getByText("Documents");
    for (const [side, expected, group] of [
      ["left", left, content.previousElementSibling],
      ["right", right, content.nextElementSibling],
    ] as const) {
      if (expected.length === 0) {
        expect(group).toBeNull();
        continue;
      }
      expect(group?.getAttribute("data-side")).toBe(side);
      expect(
        within(group as HTMLElement)
          .getAllByRole("button")
          .map((button) => button.getAttribute("aria-label")),
      ).toEqual(expected);
    }
  },
);

it("TitleBar: the drag region excludes controls", () => {
  const content = (
    <>
      <span>Documents</span>
      <Button variant="quiet">
        <span>Search</span>
      </Button>
      <input aria-label="Filter" />
      <a href="#help">Help</a>
      <div data-title-bar-no-drag="">
        <span>Custom control surface</span>
      </div>
    </>
  );
  const desktop = fixture(chromeLayouts["close-only"]);
  const view = render(scene(desktop, content));
  const bar = screen.getByRole("banner");
  const title = within(bar).getByText("Documents");
  const dragRegion = (element: Element) => inheritedStyle(element, "--wails-draggable");
  expect(dragRegion(bar)).toBe("drag");
  expect(dragRegion(title)).toBe("drag");
  expect(inheritedStyle(title, "pointer-events")).toBe("none");

  for (const control of [
    within(bar).getByText("Search"),
    within(bar).getByRole("textbox", { name: "Filter" }),
    within(bar).getByRole("link", { name: "Help" }),
    within(bar).getByText("Custom control surface"),
    within(bar).getByRole("button", { name: "Close" }),
  ]) {
    expect(dragRegion(control), "controls must opt out of native drag").toBe("no-drag");
    expect(inheritedStyle(control, "pointer-events")).toBe("auto");
    fireEvent.doubleClick(control);
  }
  expect(desktop.window).not.toHaveBeenCalled();
  fireEvent.doubleClick(title);
  expect(desktop.window).toHaveBeenCalledExactlyOnceWith({ kind: "toggleMaximize" });

  const minimize = fixture(chromeLayouts["close-only"], { doubleClick: "minimize" });
  view.rerender(scene(minimize, content));
  fireEvent.doubleClick(bar);
  expect(minimize.window).toHaveBeenCalledExactlyOnceWith({ kind: "minimize" });

  const native = fixture(chromeLayouts.right, { nativeDoubleClick: true });
  view.rerender(scene(native, content));
  fireEvent.doubleClick(bar);
  expect(native.window).not.toHaveBeenCalled();
  fireEvent.click(within(bar).getByRole("button", { name: "Maximize" }));
  expect(native.window).toHaveBeenCalledExactlyOnceWith({ kind: "toggleMaximize" });

  const disabled = fixture(chromeLayouts["close-only"], { doubleClick: null });
  view.rerender(scene(disabled, content));
  fireEvent.doubleClick(bar);
  expect(disabled.window).not.toHaveBeenCalled();

  const browser = createBrowserDesktop();
  const browserWindow = vi.spyOn(browser, "window");
  view.rerender(scene(browser, content));
  expect(dragRegion(bar)).toBe("");
  expect(dragRegion(title)).toBe("");
  fireEvent.doubleClick(bar);
  expect(browserWindow).not.toHaveBeenCalled();
});
