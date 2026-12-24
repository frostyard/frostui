// WindowControls (docs/specs/ui-package.md, WindowControls): the window's
// three buttons, in the apps' look or in Windows'; and windowPlatform.
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { WindowControls, windowPlatform } from "../src/react/index.js";

afterEach(cleanup);

/** names are the accessible names of the group's buttons, in order. */
function names(): string[] {
  return screen.getAllByRole("button").map((button) => button.getAttribute("aria-label") ?? "");
}

describe("WindowControls", () => {
  it("draws Minimize, Maximize and Close in a named group", () => {
    render(<WindowControls maximized={false} onWindow={vi.fn()} />);
    const group = screen.getByRole("group", { name: "Window controls" });
    expect(names()).toEqual(["Minimize", "Maximize", "Close"]);
    expect(group.querySelectorAll("button").length).toBe(3);
    expect(group.hasAttribute("data-tauri-drag-region")).toBe(false);
  });

  it("draws what the apps drew: a row of three IconButtons with a gap of 4px", () => {
    render(<WindowControls maximized={false} onWindow={vi.fn()} className="ml-2" />);
    const group = screen.getByRole("group", { name: "Window controls" });
    expect(group.className).toBe("flex shrink-0 items-center gap-1 ml-2");
    for (const button of screen.getAllByRole("button")) expect(button.className).toContain("size-7");
  });

  it("says Restore when the window is maximized", () => {
    render(<WindowControls maximized onWindow={vi.fn()} />);
    expect(names()).toEqual(["Minimize", "Restore", "Close"]);
    expect(screen.queryByRole("button", { name: "Maximize" })).toBeNull();
  });

  it("asks for each command", () => {
    const onWindow = vi.fn();
    render(<WindowControls maximized={false} onWindow={onWindow} />);
    fireEvent.click(screen.getByRole("button", { name: "Minimize" }));
    fireEvent.click(screen.getByRole("button", { name: "Maximize" }));
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onWindow.mock.calls).toEqual([[{ kind: "minimize" }], [{ kind: "toggleMaximize" }], [{ kind: "close" }]]);
  });

  it("ignores the legacy platform prop and keeps the default buttons", () => {
    render(<WindowControls maximized onWindow={vi.fn()} platform="windows" />);
    expect(names()).toEqual(["Minimize", "Restore", "Close"]);
    for (const button of screen.getAllByRole("button")) expect(button.className).toContain("size-7");
  });
});

it("windowPlatform keeps accepting an optional hint without selecting native chrome", () => {
  expect(windowPlatform({ userAgentData: { platform: "Windows" } })).toBe("linux");
  expect(windowPlatform()).toBe("linux");
});
