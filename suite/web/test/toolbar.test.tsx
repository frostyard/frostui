import { ControlsProvider, Toolbar } from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { fitItems } from "../src/controls/toolbar-fit.js";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

// Geometry is mocked, never measured: Happy DOM has no layout engine. Each
// measuring button reports the width keyed by its `data-measure` value, and
// the toolbar reports the container width the test sets.
const actionWidths = [60, 70, 80, 90];
const overflowWidth = 100;
const gap = 4;
let containerWidth = 0;
const observers: FakeResizeObserver[] = [];

class FakeResizeObserver {
  connected = true;
  private readonly callback: ResizeObserverCallback;
  constructor(callback: ResizeObserverCallback) {
    this.callback = callback;
    observers.push(this);
  }
  observe() {}
  unobserve() {}
  disconnect() {
    this.connected = false;
  }
  fire() {
    if (this.connected) this.callback([], this as unknown as ResizeObserver);
  }
}

function box(width: number): DOMRect {
  return { x: 0, y: 0, width, height: 32, top: 0, left: 0, right: width, bottom: 32, toJSON: () => ({}) } as DOMRect;
}

function resize(width: number) {
  containerWidth = width;
  act(() => {
    for (const observer of observers) observer.fire();
  });
}

const actions = [
  { id: "new", label: "New" },
  { id: "open", label: "Open" },
  { id: "save", label: "Save", disabled: true },
  { id: "share", label: "Share" },
];

function renderToolbar(onSelect = vi.fn()) {
  return render(
    <ControlsProvider>
      <Toolbar
        label="Document actions"
        actions={actions.map((action, index) => ({
          ...action,
          variant: index === 0 ? "primary" : undefined,
          onSelect,
        }))}
      />
    </ControlsProvider>,
  );
}

beforeAll(() => {
  vi.stubGlobal("ResizeObserver", FakeResizeObserver);
});

beforeEach(() => {
  observers.length = 0;
  containerWidth = 0;
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    if (this.dataset.slot === "toolbar") return box(containerWidth);
    const key = this.dataset.measure;
    if (key === "overflow") return box(overflowWidth);
    if (key !== undefined) return box(actionWidths[Number(key)] ?? 0);
    return box(0);
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });
});

describe("fitItems", () => {
  const widths = [60, 70, 80, 90];

  it("shows everything before the container is measured", () => {
    expect(fitItems(0, widths, overflowWidth, gap)).toBe(4);
    expect(fitItems(-1, widths, overflowWidth, gap)).toBe(4);
  });

  it("keeps every action when all of them and their gaps fit", () => {
    expect(fitItems(312, widths, overflowWidth, gap)).toBe(4);
  });

  it("keeps the longest leading run that fits beside the overflow button", () => {
    expect(fitItems(311, widths, overflowWidth, gap)).toBe(2);
    expect(fitItems(238, widths, overflowWidth, gap)).toBe(2);
    expect(fitItems(237, widths, overflowWidth, gap)).toBe(1);
    expect(fitItems(164, widths, overflowWidth, gap)).toBe(1);
    expect(fitItems(163, widths, overflowWidth, gap)).toBe(0);
    expect(fitItems(50, widths, overflowWidth, gap)).toBe(0);
  });

  it("never adds an action when the container shrinks", () => {
    let previous = widths.length;
    for (let available = 700; available >= 1; available -= 7) {
      const count = fitItems(available, widths, overflowWidth, gap);
      expect(count).toBeLessThanOrEqual(previous);
      previous = count;
    }
  });
});

describe("toolbar", () => {
  setupControlsHarness();

  it("overflow menu keeps the order, labels and disabled state as the width shrinks", async () => {
    renderToolbar();
    resize(400);
    expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["New", "Open", "Save", "Share"]);
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();

    resize(250);
    expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["New", "Open", "More actions"]);
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    const menu = await screen.findByRole("menu", { name: "More actions" });
    const items = within(menu).getAllByRole("menuitem");
    expect(items.map((item) => item.textContent)).toEqual(["Save", "Share"]);
    expect(items[0]?.getAttribute("aria-disabled")).toBe("true");
    expect(items[1]?.getAttribute("aria-disabled")).not.toBe("true");
    expect((await scanAccessibility()).violations).toEqual([]);
  });

  it("runs the same callback from the visible row and from the menu, and skips disabled actions", async () => {
    const select = vi.fn();
    renderToolbar(select);
    resize(250);
    fireEvent.click(screen.getByRole("button", { name: "Open" }));
    expect(select).toHaveBeenCalledExactlyOnceWith("open");

    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    const menu = await screen.findByRole("menu", { name: "More actions" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Save" }));
    expect(select).toHaveBeenCalledTimes(1);
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Share" }));
    await waitFor(() => expect(select).toHaveBeenLastCalledWith("share"));
    expect(select).toHaveBeenCalledTimes(2);
  });

  it("restores actions in order when the width grows, without oscillating", async () => {
    renderToolbar();
    resize(50);
    expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["More actions"]);
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    expect(
      within(await screen.findByRole("menu", { name: "More actions" }))
        .getAllByRole("menuitem")
        .map((item) => item.textContent),
    ).toEqual(["New", "Open", "Save", "Share"]);
    fireEvent.keyDown(screen.getByRole("menu", { name: "More actions" }), { key: "Escape" });

    resize(250);
    resize(250);
    expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["New", "Open", "More actions"]);

    resize(400);
    await waitFor(() =>
      expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual([
        "New",
        "Open",
        "Save",
        "Share",
      ]),
    );
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();
    expect(screen.getByRole("toolbar", { name: "Document actions" })).not.toBeNull();
    expect(screen.getByRole("button", { name: "New" }).className).toContain("bg-ui-primary");
    await waitFor(async () => expect((await scanAccessibility()).violations).toEqual([]));
  });
});
