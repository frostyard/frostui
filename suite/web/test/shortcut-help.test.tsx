import { Button, ControlsProvider, ShortcutHelp } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const bindings = [
  { id: "search", group: "Navigation", label: "Search", chord: "Mod+F" },
  { id: "save", group: "Documents", label: "Save", chord: "Mod+Shift+S" },
  { id: "next", group: "Navigation", label: "Next page", chord: "PageDown" },
];

describe("ShortcutHelp", () => {
  setupControlsHarness();

  it("lists the app's bindings by group", async () => {
    render(
      <ControlsProvider>
        <ShortcutHelp title="Keyboard shortcuts" platform="macos" bindings={bindings} defaultOpen />
      </ControlsProvider>,
    );

    const dialog = await screen.findByRole("dialog", { name: "Keyboard shortcuts" });
    expect(dialog.closest("[data-frostui-portals]")).toBeTruthy();
    const groups = within(dialog).getAllByRole("heading", { level: 3 });
    expect(groups.map((heading) => heading.textContent)).toEqual(["Navigation", "Documents"]);
    expect(
      [...dialog.querySelectorAll("dl")].map((list) =>
        [...list.querySelectorAll("div")].map((row) => [
          row.querySelector("dt")?.textContent,
          [...row.querySelectorAll("kbd")].map((cap) => cap.textContent),
        ]),
      ),
    ).toEqual([
      [
        ["Search", ["Cmd", "F"]],
        ["Next page", ["PageDown"]],
      ],
      [["Save", ["Shift", "Cmd", "S"]]],
    ]);
    const results = await scanAccessibility({ runOnly: [...controlRules, "aria-dialog-name"] });
    expect(results.violations).toEqual([]);
    expect(results.passes).toContainEqual(expect.objectContaining({ id: "aria-dialog-name" }));
  });

  it("moves focus into the dialog and returns it after Escape", async () => {
    render(
      <ControlsProvider>
        <ShortcutHelp
          title="Keyboard shortcuts"
          platform="linux"
          bindings={bindings}
          trigger={<Button>Show shortcuts</Button>}
        />
      </ControlsProvider>,
    );

    const trigger = screen.getByRole("button", { name: "Show shortcuts" });
    trigger.focus();
    fireEvent.click(trigger);
    const close = await screen.findByRole("button", { name: "Close" });
    await waitFor(() => expect(document.activeElement).toBe(close));
    fireEvent.keyDown(close, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement).toBe(trigger);
    });
  });

  it("returns focus to the fallback after the trigger unmounts", async () => {
    const fallback = createRef<HTMLButtonElement>();
    const scene = (showTrigger: boolean) => (
      <ControlsProvider>
        <Button ref={fallback}>Back to results</Button>
        <ShortcutHelp
          title="Keyboard shortcuts"
          platform="linux"
          bindings={bindings}
          trigger={showTrigger ? <Button>Show shortcuts</Button> : undefined}
          fallbackFocus={fallback}
        />
      </ControlsProvider>
    );

    const view = render(scene(true));
    const trigger = screen.getByRole("button", { name: "Show shortcuts" });
    trigger.focus();
    fireEvent.click(trigger);
    const close = await screen.findByRole("button", { name: "Close" });
    await waitFor(() => expect(document.activeElement).toBe(close));
    view.rerender(scene(false));
    expect(trigger.isConnected).toBe(false);
    fireEvent.keyDown(close, { key: "Escape" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement, "Escape must focus the supplied fallback").toBe(fallback.current);
    });
  });
});
