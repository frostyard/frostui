import { CommandCenter, type CommandCenterProps, ControlsProvider, DesktopProvider } from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();
afterEach(() => vi.restoreAllMocks());

function Shell({
  shortcuts,
  onSelectPage = () => {},
  onMenu = () => {},
}: {
  shortcuts?: CommandCenterProps["shortcuts"];
  onSelectPage?: (id: string) => void;
  onMenu?: (id: string) => void;
}) {
  return (
    <ControlsProvider>
      <DesktopProvider>
        <CommandCenter
          brand={<span>Example app</span>}
          palette={{ commands: [{ id: "sync", title: "Sync files", run: () => {} }] }}
          actions={{ label: "App actions", actions: [{ id: "new", label: "New file", onSelect: () => {} }] }}
          menu={{ label: "Main menu", items: [{ id: "about", label: "About" }], onSelect: onMenu }}
          rail={{
            label: "Pages",
            sections: [{ id: "views", label: "Views", items: [{ id: "home", label: "Home", count: 3 }] }],
            selectedId: "home",
            onSelectionChange: onSelectPage,
          }}
          railFooter={<button type="button">Preferences</button>}
          console={{ lines: [], onClear: () => {} }}
          status={{ label: "App status", children: "Ready" }}
          {...(shortcuts && { shortcuts })}
        >
          <input aria-label="Edit page name" />
          <button type="button">Page action</button>
        </CommandCenter>
      </DesktopProvider>
    </ControlsProvider>
  );
}

const paletteTrigger = () => screen.getByRole("button", { name: "Search or run a command" });

async function dismissPalette() {
  const dialog = await screen.findByRole("dialog", { name: "Command palette" });
  fireEvent.keyDown(dialog, { key: "Escape" });
  await waitFor(() => {
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(paletteTrigger());
  });
}

it("CommandCenter: Ctrl+K opens the palette and the app can rebind it", async () => {
  const { rerender } = render(<Shell />);
  const editor = screen.getByRole("textbox", { name: "Edit page name" });
  expect(fireEvent.keyDown(editor, { key: "k", ctrlKey: true })).toBe(true);
  expect(fireEvent.keyDown(document.body, { key: "k", ctrlKey: true, isComposing: true })).toBe(true);
  expect(fireEvent.keyDown(document.body, { key: "k", ctrlKey: true, keyCode: 229 })).toBe(true);
  expect(fireEvent.keyDown(document.body, { key: "k", ctrlKey: true, repeat: true })).toBe(true);
  const claimed = new KeyboardEvent("keydown", { key: "k", ctrlKey: true, bubbles: true, cancelable: true });
  claimed.preventDefault();
  fireEvent(document.body, claimed);
  expect(screen.queryByRole("dialog")).toBeNull();

  expect(fireEvent.keyDown(document.body, { key: "k", ctrlKey: true })).toBe(false);
  await screen.findByRole("option", { name: "Sync files" });
  await dismissPalette();

  rerender(<Shell shortcuts={{ palette: "Mod+Shift+P", platform: "macos" }} />);
  expect(paletteTrigger().getAttribute("aria-keyshortcuts")).toBe("Shift+Meta+P");
  expect(fireEvent.keyDown(document.body, { key: "k", ctrlKey: true })).toBe(true);
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(fireEvent.keyDown(document.body, { key: "P", shiftKey: true, metaKey: true })).toBe(false);
  const search = await screen.findByRole("combobox");
  await waitFor(() => expect(document.activeElement).toBe(search));
  await dismissPalette();
});

it("CommandCenter: narrow turns the palette field compact", async () => {
  const measure = HTMLElement.prototype.getBoundingClientRect;
  let width = 250;
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    return this.classList.contains("frostui-command-center-palette")
      ? new DOMRect(0, 0, width, 40)
      : measure.call(this);
  });
  const observe = ResizeObserver.prototype.observe;
  let notify: (() => void) | undefined;
  const Observer = ResizeObserver;
  class PaletteObserver extends Observer {
    constructor(callback: ResizeObserverCallback) {
      super(callback);
      this.observe = (target, options) => {
        if (target.classList.contains("frostui-command-center-palette")) notify = () => callback([], this);
        else observe.call(this, target, options);
      };
    }
  }

  vi.stubGlobal("ResizeObserver", PaletteObserver);
  try {
    const onSelectPage = vi.fn();
    const onMenu = vi.fn();
    render(<Shell shortcuts={{ palette: "Alt+P" }} onSelectPage={onSelectPage} onMenu={onMenu} />);
    const banner = screen.getByRole("banner");
    const brand = within(banner).getByText("Example app");
    const action = within(banner).getByRole("button", { name: "New file" });
    const menu = within(banner).getByRole("button", { name: "Main menu" });
    const trigger = paletteTrigger();
    expect(trigger.dataset.paletteTrigger).toBe("field");
    expect(trigger.textContent).toContain("Alt + P");
    fireEvent.click(trigger);
    await dismissPalette();

    width = 179;
    expect(notify).toBeTypeOf("function");
    act(() => notify?.());
    expect(paletteTrigger()).toBe(trigger);
    expect(document.activeElement).toBe(trigger);
    expect(trigger.dataset.paletteTrigger).toBe("compact");
    expect(trigger.textContent).toBe("");
    expect(trigger.getAttribute("aria-keyshortcuts")).toBe("Alt+P");
    expect(within(banner).getByText("Example app")).toBe(brand);
    expect(within(banner).getByRole("button", { name: "New file" })).toBe(action);
    expect(within(banner).getByRole("button", { name: "Main menu" })).toBe(menu);
    expect([...banner.querySelectorAll("button")].filter((node) => [trigger, action, menu].includes(node))).toEqual([
      trigger,
      action,
      menu,
    ]);

    trigger.blur();
    fireEvent.keyDown(document.body, { key: "Tab" });
    trigger.focus();
    expect((await screen.findByRole("tooltip")).textContent).toBe("Command palette (Alt + P)");
    fireEvent.click(trigger); // Native button activation is shared by clicks, Enter and Space.
    await screen.findByRole("dialog", { name: "Command palette" });
    expect((await scanAccessibility()).violations).toEqual([]);
    await dismissPalette();

    const home = within(screen.getByRole("navigation", { name: "Pages" })).getByRole("button", { name: "Home" });
    expect(home.getAttribute("aria-current")).toBe("true");
    expect(document.getElementById(home.getAttribute("aria-describedby") ?? "")?.textContent).toBe("3");
    fireEvent.click(home);
    expect(onSelectPage).toHaveBeenCalledWith("home");
    expect(screen.getByRole("button", { name: "Preferences" })).toBeTruthy();
    expect(screen.getByRole("group", { name: "App status" }).textContent).toBe("Ready");
    fireEvent.keyDown(menu, { key: "ArrowDown" });
    fireEvent.click(await screen.findByRole("menuitem", { name: "About" }));
    expect(onMenu).toHaveBeenCalledWith("about");

    width = 180;
    act(() => notify?.());
    expect(paletteTrigger()).toBe(trigger);
    expect(trigger.dataset.paletteTrigger).toBe("field");
  } finally {
    vi.unstubAllGlobals();
  }
});

it("CommandCenter: Ctrl+J toggles the split and the app can rebind it", async () => {
  vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(400);
  const { rerender } = render(<Shell />);
  const button = screen.getByRole("button", { name: "Console" });
  const editor = screen.getByRole("textbox", { name: "Edit page name" });
  expect(button.getAttribute("aria-expanded")).toBe("false");

  fireEvent.keyDown(document.body, { key: "j", ctrlKey: true });
  const panel = screen.getByRole("region", { name: "Console" });
  const handle = screen.getByRole("separator", { name: "Resize console" });
  expect(handle.getAttribute("aria-orientation")).toBe("horizontal");
  expect(handle.getAttribute("aria-valuenow")).toBe("70");
  fireEvent.keyDown(handle, { key: "Home" });
  await waitFor(() => expect(handle.getAttribute("aria-valuenow")).toBe("20"));
  expect(screen.getByRole("textbox", { name: "Edit page name" })).toBe(editor);
  expect(button.getAttribute("aria-expanded")).toBe("true");
  expect(document.getElementById(button.getAttribute("aria-controls") ?? "")?.contains(panel)).toBe(true);
  const output = screen.getByRole("region", { name: "Console output" });
  output.focus();
  fireEvent.keyDown(output, { key: "j", ctrlKey: true });
  expect(screen.queryByRole("region", { name: "Console" })).toBeNull();
  expect(document.activeElement).toBe(button);

  rerender(<Shell shortcuts={{ console: "Alt+J" }} />);
  expect(button.getAttribute("aria-keyshortcuts")).toBe("Alt+J");
  expect(fireEvent.keyDown(document.body, { key: "j", ctrlKey: true })).toBe(true);
  expect(screen.queryByRole("region", { name: "Console" })).toBeNull();
  expect(fireEvent.keyDown(document.body, { key: "j", altKey: true })).toBe(false);
  expect(screen.getByRole("separator", { name: "Resize console" }).getAttribute("aria-valuenow")).toBe("20");
  const close = screen.getByRole("button", { name: "Close Console" });
  close.focus();
  fireEvent.click(close);
  expect(screen.queryByRole("separator")).toBeNull();
  expect(document.activeElement).toBe(button);
  expect(screen.getByRole("textbox", { name: "Edit page name" })).toBe(editor);
});
