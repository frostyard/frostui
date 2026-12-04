import { Button, ControlsProvider, Dialog } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

describe("Dialog", () => {
  setupControlsHarness();

  it("Dialog: focus returns when the trigger unmounts", async () => {
    const fallback = createRef<HTMLButtonElement>();
    const scene = (showTrigger: boolean) => (
      <ControlsProvider>
        <Button ref={fallback}>Back to results</Button>
        <Dialog
          title="Preview"
          trigger={showTrigger ? <Button>Open preview</Button> : undefined}
          fallbackFocus={fallback}
        >
          <Button>Details</Button>
        </Dialog>
      </ControlsProvider>
    );
    const view = render(scene(true));
    const trigger = screen.getByRole("button", { name: "Open preview" });
    trigger.focus();
    fireEvent.click(trigger);
    const inside = await screen.findByRole("button", { name: "Details" });
    await waitFor(() => expect(document.activeElement).toBe(inside));
    view.rerender(scene(false));
    expect(trigger.isConnected).toBe(false);
    fireEvent.keyDown(inside, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement).toBe(fallback.current);
    });
  });

  it("Dialog: nested Escape closes one layer per key and restores each trigger", async () => {
    render(
      <ControlsProvider>
        <Dialog title="Outer" trigger={<Button>Open outer</Button>}>
          <Dialog title="Inner" trigger={<Button>Open inner</Button>}>
            <Button>Inner action</Button>
          </Dialog>
        </Dialog>
      </ControlsProvider>,
    );
    const outerTrigger = screen.getByRole("button", { name: "Open outer" });
    outerTrigger.focus();
    fireEvent.click(outerTrigger);
    const innerTrigger = await screen.findByRole("button", { name: "Open inner" });
    await waitFor(() => expect(document.activeElement).toBe(innerTrigger));
    fireEvent.click(innerTrigger);
    const action = await screen.findByRole("button", { name: "Inner action" });
    await waitFor(() => expect(document.activeElement).toBe(action));
    fireEvent.keyDown(action, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Inner" })).toBeNull();
      expect(screen.getByRole("dialog", { name: "Outer" })).toBeTruthy();
      expect(document.activeElement).toBe(innerTrigger);
    });
    fireEvent.keyDown(innerTrigger, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement).toBe(outerTrigger);
    });
  });

  it("Dialog: the nested kit backdrop dismisses only the inner dialog", async () => {
    const outerClose = vi.fn();
    const innerClose = vi.fn();
    const { container } = render(
      <ControlsProvider>
        <Dialog defaultOpen title="Outer" onOpenChange={outerClose}>
          <Dialog title="Inner" trigger={<Button>Open inner</Button>} onOpenChange={innerClose}>
            <Button>Inner action</Button>
          </Dialog>
        </Dialog>
      </ControlsProvider>,
    );
    const innerTrigger = await screen.findByRole("button", { name: "Open inner" });
    innerTrigger.focus();
    fireEvent.click(innerTrigger);
    const inner = await screen.findByRole("dialog", { name: "Inner" });
    const innerAction = screen.getByRole("button", { name: "Inner action" });
    await waitFor(() => expect(document.activeElement).toBe(innerAction));
    const backdrops = [...container.querySelectorAll('[class~="bg-ui-backdrop"]')];
    expect(backdrops).toHaveLength(2);
    const backdrop = backdrops[1];
    expect(backdrop?.parentElement).toBe(inner.parentElement);
    if (!backdrop) throw new Error("missing inner backdrop");
    fireEvent.pointerDown(backdrop, { button: 0, pointerType: "mouse" });
    fireEvent.mouseDown(backdrop, { button: 0 });
    fireEvent.pointerUp(backdrop, { button: 0, pointerType: "mouse" });
    fireEvent.mouseUp(backdrop, { button: 0 });
    fireEvent.click(backdrop, { button: 0, detail: 1 });
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Inner" })).toBeNull();
      expect(screen.getByRole("dialog", { name: "Outer" })).toBeTruthy();
    });
    expect(outerClose).not.toHaveBeenCalled();
    expect(innerClose).toHaveBeenLastCalledWith(false, expect.objectContaining({ reason: "outside-press" }));
  });

  it.each(["light", "dark"])("Dialog: axe checks the named %s portal", async (scheme) => {
    render(
      <section data-theme={scheme}>
        <ControlsProvider>
          <Dialog defaultOpen title="Export report" description="Choose an export action.">
            <Button>Download</Button>
          </Dialog>
        </ControlsProvider>
      </section>,
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Export report",
      description: "Choose an export action.",
    });
    expect(dialog.closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe(scheme);
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    const results = await scanAccessibility({ runOnly: [...controlRules, "aria-dialog-name"] });
    expect(results.violations).toEqual([]);
    expect(results.incomplete).toEqual([]);
    expect(results.passes).toContainEqual(expect.objectContaining({ id: "aria-dialog-name" }));
  });
});
