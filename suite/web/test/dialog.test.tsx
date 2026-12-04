import { Button, ControlsProvider, Dialog } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";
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
