import { readFileSync } from "node:fs";
import { join } from "node:path";
import { ControlsProvider, Toolbar } from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { contentWidth, fitItems } from "../src/controls/toolbar-fit.js";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

// Geometry is mocked, never measured: Happy DOM has no layout engine. Each
// measuring button reports the width keyed by its `data-measure` value, and
// the toolbar reports the container width the test sets.
let actionWidths = [60, 70, 80, 90];
const overflowWidth = 100;
const gap = 10;
let containerWidth = 0;
const observers: FakeResizeObserver[] = [];

class FakeResizeObserver {
  connected = true;
  observed: Element[] = [];
  private readonly callback: ResizeObserverCallback;
  constructor(callback: ResizeObserverCallback) {
    this.callback = callback;
    observers.push(this);
  }
  observe(target: Element) {
    this.observed.push(target);
  }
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

function slot(element: Element | null): string | undefined {
  return element instanceof HTMLElement ? element.dataset.slot : undefined;
}

/** Fire only the observers of one slot, as a real ResizeObserver reports. */
function fireOn(target: string) {
  act(() => {
    for (const observer of observers) {
      if (observer.observed.some((element) => slot(element) === target)) observer.fire();
    }
  });
}

function resize(width: number) {
  containerWidth = width;
  fireOn("toolbar");
}

function refitFromMeasurement() {
  fireOn("toolbar-measure-row");
}

const actions = [
  { id: "new", label: "New" },
  { id: "open", label: "Open" },
  { id: "save", label: "Save", disabled: true },
  { id: "share", label: "Share" },
];

const orderedActions = [
  { id: "alpha", label: "Alpha" },
  { id: "bravo", label: "Bravo" },
  { id: "charlie", label: "Charlie" },
  { id: "delta", label: "Delta", disabled: true },
  { id: "echo", label: "Echo" },
];

function labels(): (string | null)[] {
  return screen.getAllByRole("button").map((button) => button.textContent);
}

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

function renderOrdered(onSelect = vi.fn()) {
  return render(
    <ControlsProvider>
      <Toolbar label="Order actions" actions={orderedActions.map((action) => ({ ...action, onSelect }))} />
    </ControlsProvider>,
  );
}

async function openOverflow() {
  fireEvent.click(screen.getByRole("button", { name: "More actions" }));
  const menu = await screen.findByRole("menu", { name: "More actions" });
  const items = within(menu).getAllByRole("menuitem");
  return {
    labels: items.map((item) => item.textContent),
    disabled: items.map((item) => item.getAttribute("aria-disabled")),
    close: () => fireEvent.keyDown(menu, { key: "Escape" }),
  };
}

beforeAll(() => {
  vi.stubGlobal("ResizeObserver", FakeResizeObserver);
});

beforeEach(() => {
  observers.length = 0;
  containerWidth = 0;
  actionWidths = [60, 70, 80, 90];
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    if (this.dataset.slot === "toolbar") return box(containerWidth);
    const key = this.dataset.measure;
    if (key === "overflow") return box(overflowWidth);
    if (key !== undefined) return box(actionWidths[Number(key)] ?? 0);
    return box(0);
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe("fitItems", () => {
  const widths = [60, 70, 80, 90];

  it("shows everything before the container is measured", () => {
    expect(fitItems(0, widths, overflowWidth, gap)).toBe(4);
    expect(fitItems(-1, widths, overflowWidth, gap)).toBe(4);
  });

  it("keeps every action when all of them and their gaps fit", () => {
    expect(fitItems(330, widths, overflowWidth, gap)).toBe(4);
  });

  it("keeps the longest leading run that fits beside the overflow button", () => {
    expect(fitItems(311, widths, overflowWidth, gap)).toBe(2);
    expect(fitItems(250, widths, overflowWidth, gap)).toBe(2);
    expect(fitItems(249, widths, overflowWidth, gap)).toBe(1);
    expect(fitItems(170, widths, overflowWidth, gap)).toBe(1);
    expect(fitItems(169, widths, overflowWidth, gap)).toBe(0);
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

describe("contentWidth", () => {
  const inset = { paddingLeft: "12px", paddingRight: "12px", borderLeftWidth: "2px", borderRightWidth: "2px" };
  const none = { paddingLeft: "", paddingRight: "", borderLeftWidth: "", borderRightWidth: "" };

  it("removes padding and borders from the border box", () => {
    expect(contentWidth(340, inset)).toBe(312);
  });

  it("treats absent lengths as zero and never goes negative", () => {
    expect(contentWidth(340, none)).toBe(340);
    expect(contentWidth(10, inset)).toBe(0);
  });
});

describe("toolbar", () => {
  setupControlsHarness();

  it("measures the content box, so padding and borders remove actions that do not fit", () => {
    containerWidth = 340;
    const original = globalThis.getComputedStyle;
    const computed: Record<string, string> = { ...insetStyle(), columnGap: "10px" };
    vi.spyOn(globalThis, "getComputedStyle").mockImplementation((element: Element, pseudo?: string | null) => {
      const style = original.call(globalThis, element, pseudo);
      if (element instanceof HTMLElement && element.dataset.slot === "toolbar") {
        return new Proxy(style, { get: (target, key) => computed[String(key)] ?? Reflect.get(target, key, target) });
      }
      return style;
    });
    renderToolbar();
    // 340 outer - 28 of padding and border = 312: all four need 330, three with
    // the overflow button need 340, and two with it need 250.
    expect(labels()).toEqual(["New", "Open", "More actions"]);
  });

  it("refits at a fixed width when the shipped face widens the labels", () => {
    renderToolbar();
    resize(250);
    expect(labels()).toEqual(["New", "Open", "More actions"]);
    // The container never changes size; only the intrinsic measurement row does.
    const targets = observers.flatMap((observer) => observer.observed.map(slot));
    expect(targets).toContain("toolbar");
    expect(targets).toContain("toolbar-measure-row");

    actionWidths = [90, 100, 110, 120];
    refitFromMeasurement();
    expect(labels()).toEqual(["New", "More actions"]);
  });

  it("Toolbar: actions overflow into a menu as the width shrinks", async () => {
    renderToolbar();
    resize(400);
    expect(labels()).toEqual(["New", "Open", "Save", "Share"]);
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();

    resize(250);
    // The leading actions stay; the tail, never the head, becomes the menu.
    expect(labels()).toEqual(["New", "Open", "More actions"]);
    const overflow = await openOverflow();
    expect(overflow.labels).toEqual(["Save", "Share"]);
    expect(overflow.disabled).toEqual(["true", null]);
    expect(["New", "Open", ...overflow.labels]).toEqual(["New", "Open", "Save", "Share"]);
    expect(overflow.labels).not.toEqual(["New", "Open"]);
    expect((await scanAccessibility()).violations).toEqual([]);
    overflow.close();
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
  });

  it("Toolbar: the overflow menu keeps their order", async () => {
    actionWidths = [50, 60, 70, 80, 90];
    renderOrdered();
    resize(400);
    expect(labels()).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);

    resize(300);
    expect(labels()).toEqual(["Alpha", "Bravo", "More actions"]);
    const first = await openOverflow();
    expect(first.labels).toEqual(["Charlie", "Delta", "Echo"]);
    expect(first.disabled).toEqual([null, "true", null]);
    expect(["Alpha", "Bravo", ...first.labels]).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);
    first.close();
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());

    resize(180);
    expect(labels()).toEqual(["Alpha", "More actions"]);
    const second = await openOverflow();
    expect(second.labels).toEqual(["Bravo", "Charlie", "Delta", "Echo"]);
    expect(second.labels).not.toEqual([...second.labels].reverse());
    expect(["Alpha", ...second.labels]).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);
    second.close();
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());

    resize(400);
    expect(labels()).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);
  });

  it("opens, moves, chooses and dismisses the overflow menu from the keyboard alone", async () => {
    const select = vi.fn();
    const four = [
      { id: "a", label: "Alpha" },
      { id: "b", label: "Bravo" },
      { id: "c", label: "Charlie" },
      { id: "d", label: "Delta" },
    ];
    render(
      <ControlsProvider>
        <Toolbar label="Keyboard actions" actions={four.map((action) => ({ ...action, onSelect: select }))} />
      </ControlsProvider>,
    );
    resize(260);
    expect(labels()).toEqual(["Alpha", "Bravo", "More actions"]);
    const trigger = screen.getByRole("button", { name: "More actions" });
    trigger.focus();
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    const menu = await screen.findByRole("menu", { name: "More actions" });
    const items = within(menu).getAllByRole("menuitem");
    expect(items.map((item) => item.textContent)).toEqual(["Charlie", "Delta"]);
    const first = items[0] as HTMLElement;
    const second = items[1] as HTMLElement;
    await waitFor(() => expect(document.activeElement).toBe(first));
    fireEvent.keyDown(first, { key: "ArrowDown" });
    await waitFor(() => expect(document.activeElement).toBe(second));
    fireEvent.keyDown(second, { key: "ArrowUp" });
    await waitFor(() => expect(document.activeElement).toBe(first));
    fireEvent.keyDown(first, { key: "Enter" });
    await waitFor(() => expect(select).toHaveBeenCalledExactlyOnceWith("c"));
    await waitFor(() => expect(document.activeElement).toBe(trigger));

    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    const reopened = await screen.findByRole("menu", { name: "More actions" });
    fireEvent.keyDown(reopened, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(trigger));
  });

  it("keeps focus in the toolbar when widening removes an open overflow menu", async () => {
    renderToolbar();
    resize(250);
    const trigger = screen.getByRole("button", { name: "More actions" });
    trigger.focus();
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    await screen.findByRole("menu", { name: "More actions" });
    const toolbar = screen.getByRole("toolbar", { name: "Document actions" });
    expect(toolbar.getAttribute("tabindex")).toBe("-1");

    resize(400);
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    expect(document.activeElement).toBe(toolbar);
  });

  it("does not take focus from another control when widening removes the overflow", async () => {
    const outside = document.createElement("button");
    outside.textContent = "Outside";
    document.body.append(outside);
    // Hold the fallback frame so the assertion runs after teardown and the claim.
    const pending: FrameRequestCallback[] = [];
    const raf = vi.spyOn(window, "requestAnimationFrame").mockImplementation((callback) => {
      pending.push(callback);
      return pending.length;
    });
    vi.spyOn(window, "cancelAnimationFrame").mockImplementation(() => {});
    try {
      renderToolbar();
      resize(250);
      fireEvent.click(screen.getByRole("button", { name: "More actions" }));
      await screen.findByRole("menu", { name: "More actions" });
      outside.focus();
      expect(document.activeElement).toBe(outside);

      resize(400);
      // Base UI restores focus in a microtask; the toolbar claims on its frame.
      await act(async () => {
        await Promise.resolve();
      });
      expect(document.activeElement).not.toBe(outside);
      act(() => {
        for (const callback of pending.splice(0)) callback(0);
      });
      expect(document.activeElement).toBe(outside);
    } finally {
      outside.remove();
      raf.mockRestore();
    }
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
    expect(labels()).toEqual(["More actions"]);
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    expect(
      within(await screen.findByRole("menu", { name: "More actions" }))
        .getAllByRole("menuitem")
        .map((item) => item.textContent),
    ).toEqual(["New", "Open", "Save", "Share"]);
    fireEvent.keyDown(screen.getByRole("menu", { name: "More actions" }), { key: "Escape" });

    resize(250);
    resize(250);
    expect(labels()).toEqual(["New", "Open", "More actions"]);

    resize(400);
    await waitFor(() => expect(labels()).toEqual(["New", "Open", "Save", "Share"]));
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();
    expect(screen.getByRole("toolbar", { name: "Document actions" })).not.toBeNull();
    expect(screen.getByRole("button", { name: "New" }).className).toContain("bg-ui-primary");
    await waitFor(async () => expect((await scanAccessibility()).violations).toEqual([]));
  });

  it("Toolbar: keeps every action in overflow at a measured zero width", async () => {
    actionWidths = [50, 60, 70, 80, 90];
    renderOrdered();
    // Before the first measurement the row still shows everything: the
    // unmeasured fallback keeps its own behaviour.
    expect(labels()).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);

    resize(1);
    expect(labels()).toEqual(["More actions"]);

    // A measured zero is not an absent measurement: every action stays in the
    // menu, in order, rather than returning to a row that cannot hold them.
    resize(0);
    expect(labels()).toEqual(["More actions"]);
    const overflow = await openOverflow();
    expect(overflow.labels).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);
    expect(overflow.disabled).toEqual([null, null, null, "true", null]);
    overflow.close();
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());

    resize(400);
    await waitFor(() => expect(labels()).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]));
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();
  });

  it("Toolbar: a new actions identity at a measured zero keeps the open overflow", async () => {
    actionWidths = [50, 60, 70, 80, 90];
    const onSelect = vi.fn();
    // A fresh array and fresh objects on each render, as an owner's state
    // update produces: the same toolbar, new action identities.
    const row = () => (
      <ControlsProvider>
        <Toolbar label="Order actions" actions={orderedActions.map((action) => ({ ...action, onSelect }))} />
      </ControlsProvider>
    );
    const { rerender } = render(row());
    resize(1);
    resize(0);
    expect(labels()).toEqual(["More actions"]);
    const overflow = await openOverflow();
    expect(overflow.labels).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);

    // The refit for the new identities must keep the measured zero, not read
    // it as "not measured yet" and bring every action back into the row.
    rerender(row());
    expect(labels()).toEqual(["More actions"]);
    const menu = screen.getByRole("menu", { name: "More actions" });
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((item) => item.textContent),
    ).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]);
    overflow.close();
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());

    // The measurement still restores the row once there is room again.
    resize(400);
    await waitFor(() => expect(labels()).toEqual(["Alpha", "Bravo", "Charlie", "Delta", "Echo"]));
    expect(screen.queryByRole("button", { name: "More actions" })).toBeNull();
  });
});

describe("provenance", () => {
  const source = readFileSync(join(process.cwd(), "src/controls/toolbar-fit.ts"), "utf8");
  const upstream = readFileSync(join(process.cwd(), "test/fixtures/frostmail-fit.ts"), "utf8");
  const doc = readFileSync(join(process.cwd(), "src/controls/UPSTREAM.md"), "utf8");
  const section = doc.slice(doc.indexOf("## Toolbar"), doc.indexOf("## Resizable"));

  function fitDeclaration(text: string): string {
    const start = text.indexOf("export function fitItems");
    expect(start).toBeGreaterThanOrEqual(0);
    const rest = text.slice(start);
    const next = rest.indexOf("\n/**");
    return (next === -1 ? rest : rest.slice(0, next)).trim();
  }

  it("keeps the shipped fitItems identical to the pinned Frostmail copy", () => {
    expect(fitDeclaration(source)).toBe(fitDeclaration(upstream));
    expect(upstream.match(/export /g)).toHaveLength(1);
  });

  it("records only fitItems as the Frostmail copy", () => {
    expect(section).toContain("58d3d67cf84c75abd08f993cec3326af67890262");
    expect(section).toContain("MIT License");
    expect(section).toContain("`fitItems`");
    expect(section).toContain("`pixels`");
    expect(section).toContain("`contentWidth`");
    expect(section).toMatch(/kit code/);
    expect(section).not.toContain("copied at that immutable commit as `suite/web/src/controls/toolbar-fit.ts`");
  });
});

function insetStyle(): Record<string, string> {
  return { paddingLeft: "12px", paddingRight: "12px", borderLeftWidth: "2px", borderRightWidth: "2px" };
}
