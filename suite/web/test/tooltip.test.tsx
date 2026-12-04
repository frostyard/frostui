import { Button, ControlsProvider, Tooltip } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const description = "Shows the current sync state.";

describe("Tooltip", () => {
  setupControlsHarness();

  it("Tooltip: shows on focus and hides on Escape", async () => {
    render(
      <ControlsProvider>
        <span id="offline-help">Works offline.</span>
        <Tooltip trigger={<Button aria-describedby="offline-help">Sync status</Button>} content={description} />
      </ControlsProvider>,
    );
    const button = screen.getByRole("button", { name: "Sync status" });
    expect(screen.queryByRole("tooltip")).toBeNull();
    fireEvent.keyDown(document, { key: "Tab" });
    button.focus();
    const popup = await screen.findByRole("tooltip", { name: description });
    expect(button.getAttribute("aria-describedby")).toBe(`offline-help ${popup.id}`);
    expect(popup.closest("[data-frostui-portals]")).not.toBeNull();
    expect(document.activeElement).toBe(button);
    const result = await scanAccessibility();
    expect(result.violations).toEqual([]);
    expect(result.incomplete).toEqual([]);
    fireEvent.keyDown(button, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("tooltip")).toBeNull());
    expect(button.getAttribute("aria-describedby")).toBe("offline-help");
    expect(document.activeElement).toBe(button);
  });

  it("focuses the fallback when its focused trigger is removed", async () => {
    const fallbackFocus = createRef<HTMLButtonElement>();
    const scene = (show: boolean) => (
      <ControlsProvider>
        <Button ref={fallbackFocus}>Back to status</Button>
        {show && <Tooltip trigger={<Button>Sync status</Button>} content={description} fallbackFocus={fallbackFocus} />}
      </ControlsProvider>
    );
    const view = render(scene(true));
    fireEvent.keyDown(document, { key: "Tab" });
    screen.getByRole("button", { name: "Sync status" }).focus();
    await screen.findByRole("tooltip");
    view.rerender(scene(false));
    await waitFor(() => expect(document.activeElement).toBe(fallbackFocus.current));
    expect(screen.queryByRole("tooltip")).toBeNull();
  });
});
