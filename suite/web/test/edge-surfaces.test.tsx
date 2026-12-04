import { Button, ControlsProvider, Drawer, Sheet } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

describe.each([
  ["Sheet", Sheet, "right-0"],
  ["Drawer", Drawer, "bottom-0"],
] as const)("%s", (name, Surface, edge) => {
  setupControlsHarness();

  it("Escape restores the trigger and the close button restores a mounted fallback", async () => {
    const fallback = createRef<HTMLButtonElement>();
    const initial = createRef<HTMLButtonElement>();
    const scene = (showTrigger: boolean) => (
      <ControlsProvider>
        <Button ref={fallback}>Return to results</Button>
        <Surface
          title={name}
          trigger={showTrigger ? <Button>Open surface</Button> : undefined}
          fallbackFocus={fallback}
          initialFocus={initial}
        >
          <Button ref={initial}>Continue</Button>
        </Surface>
      </ControlsProvider>
    );
    const view = render(scene(true));
    const trigger = screen.getByRole("button", { name: "Open surface" });
    trigger.focus();
    fireEvent.click(trigger);
    const action = await screen.findByRole("button", { name: "Continue" });
    await waitFor(() => expect(document.activeElement).toBe(action));
    fireEvent.keyDown(action, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement).toBe(trigger);
    });

    fireEvent.click(trigger);
    const close = await screen.findByRole("button", { name: "Close" });
    view.rerender(scene(false));
    expect(trigger.isConnected).toBe(false);
    fireEvent.click(close);
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement).toBe(fallback.current);
    });
  });

  it.each(["light", "dark"])("axe checks the named %s portal, with motion opt-out", async (scheme) => {
    render(
      <section data-theme={scheme}>
        <ControlsProvider>
          <Surface title={name} description="A description of this panel." defaultOpen>
            <Button>Continue</Button>
          </Surface>
        </ControlsProvider>
      </section>,
    );
    const dialog = await screen.findByRole("dialog", { name, description: "A description of this panel." });
    expect(dialog.closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe(scheme);
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    expect(dialog.classList).toContain(edge);
    expect(dialog.classList).toContain("motion-safe:transition-transform");
    expect(dialog.classList).toContain("motion-reduce:transition-none");
    const results = await scanAccessibility({ runOnly: [...controlRules, "aria-dialog-name"] });
    expect(results.violations).toEqual([]);
    expect(results.incomplete).toEqual([]);
    expect(results.passes).toContainEqual(expect.objectContaining({ id: "aria-dialog-name" }));
  });
});

it("Drawer: the nested kit backdrop dismisses only the inner drawer", async () => {
  const outerChange = vi.fn();
  const innerChange = vi.fn();
  const view = render(
    <ControlsProvider>
      <Drawer title="Outer drawer" trigger={<Button>Open outer</Button>} onOpenChange={outerChange}>
        <Drawer title="Inner drawer" trigger={<Button>Open inner</Button>} onOpenChange={innerChange}>
          <Button>Inner action</Button>
        </Drawer>
      </Drawer>
    </ControlsProvider>,
  );
  try {
    fireEvent.click(screen.getByRole("button", { name: "Open outer" }));
    fireEvent.click(await screen.findByRole("button", { name: "Open inner" }));
    const inner = await screen.findByRole("dialog", { name: "Inner drawer" });
    const backdrops = [...view.container.querySelectorAll('[class~="bg-ui-backdrop"]')];
    expect(backdrops).toHaveLength(2);
    const backdrop = backdrops[1];
    expect(backdrop?.parentElement).toBe(inner.closest("[data-base-ui-portal]"));
    if (!backdrop) throw new Error("missing inner Drawer backdrop");

    outerChange.mockClear();
    fireEvent.pointerDown(backdrop, { button: 0, pointerType: "mouse" });
    fireEvent.mouseDown(backdrop, { button: 0 });
    fireEvent.pointerUp(backdrop, { button: 0, pointerType: "mouse" });
    fireEvent.mouseUp(backdrop, { button: 0 });
    fireEvent.click(backdrop, { button: 0, detail: 1 });
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Inner drawer" })).toBeNull();
      expect(screen.getByRole("dialog", { name: "Outer drawer" })).toBeTruthy();
    });
    expect(innerChange).toHaveBeenLastCalledWith(false, expect.objectContaining({ reason: "outside-press" }));
    expect(outerChange).not.toHaveBeenCalled();
  } finally {
    view.unmount();
  }
});

it("Drawer focuses its panel by default", async () => {
  const view = render(
    <ControlsProvider>
      <Drawer title="Actions" defaultOpen>
        <Button>Download</Button>
      </Drawer>
    </ControlsProvider>,
  );
  try {
    const dialog = await screen.findByRole("dialog", { name: "Actions" });
    await waitFor(() => expect(document.activeElement).toBe(dialog));
  } finally {
    view.unmount();
  }
});

it.each([
  ["left", "left-0", "-translate-x-full"],
  ["right", "right-0", "translate-x-full"],
  ["top", "top-0", "-translate-y-full"],
  ["bottom", "bottom-0", "translate-y-full"],
] as const)("Sheet: %s placement travels toward that edge", async (side, edge, movement) => {
  const view = render(
    <ControlsProvider>
      <Sheet title="Filter" side={side} defaultOpen>
        Example filters
      </Sheet>
    </ControlsProvider>,
  );
  try {
    const panel = await screen.findByRole("dialog", { name: "Filter" });
    expect(panel.classList).toContain(edge);
    expect(panel.classList).toContain(`data-starting-style:${movement}`);
    expect(panel.classList).toContain(`data-ending-style:${movement}`);
  } finally {
    view.unmount();
  }
});
