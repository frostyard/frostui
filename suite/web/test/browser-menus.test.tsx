import { Button, ContextMenu, ControlsProvider, DropdownMenu } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRef, useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const items = [
  { id: "copy", label: "Copy" },
  { id: "rename", label: "Rename" },
  { id: "export", label: "Export" },
  { id: "archive", label: "Archive", disabled: true },
];

function ControlledContextMenu({ onSelect }: { onSelect: (id: string) => void }) {
  const [open, setOpen] = useState(false);
  return (
    <ControlsProvider>
      <ContextMenu label="Draft actions" items={items} onSelect={onSelect} open={open} onOpenChange={setOpen}>
        <Button>Draft</Button>
      </ContextMenu>
      <Button onClick={() => setOpen(true)}>Open externally</Button>
    </ControlsProvider>
  );
}

async function checkAxe() {
  const result = await scanAccessibility();
  expect(result.violations).toEqual([]);
  expect(result.incomplete).toEqual([]);
}

describe("browser menus", () => {
  setupControlsHarness();

  it("DropdownMenu: typeahead and arrow keys", async () => {
    const select = vi.fn();
    render(
      <ControlsProvider>
        <DropdownMenu label="File actions" trigger={<Button>Actions</Button>} items={items} onSelect={select} />
      </ControlsProvider>,
    );
    const trigger = screen.getByRole("button", { name: "Actions" });
    trigger.focus();
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    const menu = await screen.findByRole("menu", { name: "File actions" });
    const copy = within(menu).getByRole("menuitem", { name: "Copy" });
    const rename = within(menu).getByRole("menuitem", { name: "Rename" });
    const exportItem = within(menu).getByRole("menuitem", { name: "Export" });
    await waitFor(() => expect(document.activeElement).toBe(copy));
    fireEvent.keyDown(copy, { key: "ArrowDown" });
    await waitFor(() => expect(document.activeElement).toBe(rename));
    fireEvent.keyDown(rename, { key: "e" });
    await waitFor(() => expect(document.activeElement).toBe(exportItem));
    expect(within(menu).getByRole("menuitem", { name: "Archive" }).getAttribute("aria-disabled")).toBe("true");
    expect(menu.closest("[data-frostui-portals]")).not.toBeNull();
    await checkAxe();
    fireEvent.keyDown(exportItem, { key: "Enter" });
    await waitFor(() => expect(select).toHaveBeenCalledExactlyOnceWith("export"));
    await waitFor(() => expect(document.activeElement).toBe(trigger));
  });

  it("ContextMenu: opens at the pointer and returns focus", async () => {
    const point = vi.spyOn(DOMRect, "fromRect");
    const select = vi.fn();
    render(
      <ControlsProvider>
        <ContextMenu label="Draft actions" items={items} onSelect={select}>
          Draft
        </ContextMenu>
      </ControlsProvider>,
    );
    const trigger = screen.getByRole("group", { name: "Draft actions" });
    trigger.focus();
    fireEvent.contextMenu(trigger, { button: 2, clientX: 127, clientY: 96 });
    const menu = await screen.findByRole("menu", { name: "Draft actions" });
    await waitFor(() => expect(point).toHaveBeenCalledWith(expect.objectContaining({ x: 127, y: 96 })));
    point.mockRestore();
    expect(menu.closest("[data-frostui-portals]")).not.toBeNull();
    await checkAxe();
    fireEvent.keyDown(menu, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    expect(document.activeElement).toBe(trigger);
    expect(select).not.toHaveBeenCalled();

    fireEvent.keyDown(trigger, { key: "F10", shiftKey: true });
    const keyboardMenu = await screen.findByRole("menu", { name: "Draft actions" });
    fireEvent.keyDown(keyboardMenu, { key: "ArrowDown" });
    const copy = within(keyboardMenu).getByRole("menuitem", { name: "Copy" });
    await waitFor(() => expect(document.activeElement).toBe(copy));
    fireEvent.keyDown(copy, { key: "Enter" });
    await waitFor(() => expect(select).toHaveBeenCalledExactlyOnceWith("copy"));
    await waitFor(() => expect(document.activeElement).toBe(trigger));
  });

  it("ContextMenu: restores the opener of each controlled session", async () => {
    const select = vi.fn();
    render(<ControlledContextMenu onSelect={select} />);
    const draft = screen.getByRole("button", { name: "Draft" });
    const external = screen.getByRole("button", { name: "Open externally" });

    draft.focus();
    fireEvent.contextMenu(draft, { button: 2, clientX: 127, clientY: 96 });
    const pointerMenu = await screen.findByRole("menu", { name: "Draft actions" });
    await waitFor(() => expect(pointerMenu.contains(document.activeElement)).toBe(true));
    fireEvent.keyDown(pointerMenu, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(draft));

    external.focus();
    fireEvent.click(external);
    const controlledMenu = await screen.findByRole("menu", { name: "Draft actions" });
    await waitFor(() => expect(controlledMenu.contains(document.activeElement)).toBe(true));
    fireEvent.keyDown(controlledMenu, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(external));
    expect(select).not.toHaveBeenCalled();
  });

  it.each(["dropdown", "context"])("returns focus to the fallback when the %s trigger is removed", async (kind) => {
    const fallback = createRef<HTMLButtonElement>();
    const actions = { label: "Actions", items, onSelect: vi.fn(), fallbackFocus: fallback };
    const scene = (show: boolean) => (
      <ControlsProvider>
        <Button ref={fallback}>Return</Button>
        {kind === "dropdown" ? (
          <DropdownMenu {...actions} {...(show ? { trigger: <Button>Menu</Button> } : {})} />
        ) : (
          show && <ContextMenu {...actions}>Menu</ContextMenu>
        )}
      </ControlsProvider>
    );
    const view = render(scene(true));
    if (kind === "dropdown") fireEvent.click(screen.getByRole("button", { name: "Menu" }));
    else {
      const region = screen.getByRole("group", { name: "Actions" });
      region.focus();
      fireEvent.contextMenu(region, { button: 2, clientX: 20, clientY: 30 });
    }
    const menu = await screen.findByRole("menu");
    view.rerender(scene(false));
    if (kind === "dropdown") fireEvent.keyDown(menu, { key: "Escape" });
    await waitFor(() => expect(document.activeElement).toBe(fallback.current));
  });
});
