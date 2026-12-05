import {
  Alert,
  Button,
  ControlsProvider,
  Toast,
  type ToastHandle,
  type ToastNotice,
} from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRef, StrictMode } from "react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const title = "Draft saved";

function mountToast() {
  const host = createRef<ToastHandle>();
  const fallbackFocus = createRef<HTMLButtonElement>();
  const scene = (showOpener = true) => (
    <StrictMode>
      <ControlsProvider>
        {showOpener && <Button>Save draft</Button>}
        <Button ref={fallbackFocus}>Back to drafts</Button>
        <Toast ref={host} fallbackFocus={fallbackFocus} />
      </ControlsProvider>
    </StrictMode>
  );
  const view = render(scene());
  return {
    ...view,
    show(notice: Partial<ToastNotice> = {}) {
      act(() => host.current?.show({ title, ...notice }));
      return screen.getByRole("dialog", { name: notice.title ?? title });
    },
    removeOpener: () => view.rerender(scene(false)),
  };
}

describe("Toast and Alert", () => {
  setupControlsHarness();

  it("Toast: countdown pauses on hover and focus", () => {
    vi.useFakeTimers({ now: 0 });
    const time = (ms: number) => act(() => vi.advanceTimersByTime(ms));
    const view = mountToast();
    const toast = view.show({ duration: 1000, action: { label: "Undo", run: vi.fn() } });
    const dismiss = screen.getByRole("button", { name: "Dismiss" });
    const undo = screen.getByRole("button", { name: "Undo" });
    const outside = screen.getByRole("button", { name: "Back to drafts" });

    time(200);
    fireEvent.mouseOver(toast);
    time(1200);
    expect(toast.hasAttribute("data-ending-style")).toBe(false);
    act(() => undo.focus());
    fireEvent.mouseOut(toast, { relatedTarget: outside });
    time(1200);
    expect(toast.hasAttribute("data-ending-style")).toBe(false);
    act(() => dismiss.focus());
    fireEvent.mouseOver(toast);
    act(() => outside.focus());
    time(1200);
    expect(toast.hasAttribute("data-ending-style")).toBe(false);
    fireEvent.mouseOut(toast, { relatedTarget: outside });
    const viewport = screen.getByRole("region", { name: "Notifications" });
    fireEvent.keyDown(outside, { key: "F6" });
    expect(document.activeElement).toBe(viewport);
    time(1200);
    expect(toast.hasAttribute("data-ending-style")).toBe(false);
    act(() => dismiss.focus());
    const exitGuard = viewport.querySelector<HTMLElement>("[data-base-ui-focus-guard]:last-child");
    expect(exitGuard).not.toBeNull();
    act(() => exitGuard?.focus());
    expect(document.activeElement).toBe(outside);
    time(799);
    expect(toast.hasAttribute("data-ending-style")).toBe(false);
    time(1);
    expect(
      toast.hasAttribute("data-ending-style") || !toast.isConnected,
      "countdown resumes when the focus guard returns focus",
    ).toBe(true);

    view.show({ duration: 1000 });
    time(100);
    const count = vi.getTimerCount();
    view.unmount();
    expect(vi.getTimerCount()).toBeLessThan(count);
  });

  it("Toast: viewport focus and hover pause sibling countdowns", () => {
    vi.useFakeTimers({ now: 0 });
    const time = (ms: number) => act(() => vi.advanceTimersByTime(ms));
    const view = mountToast();
    const oldest = view.show({ title: "Oldest", duration: 0 });
    const middle = view.show({ title: "Middle", duration: 1000 });
    const action = vi.fn();
    const newest = view.show({ title: "Newest", duration: 3000, action: { label: "Undo", run: action } });
    const undo = within(newest).getByRole("button", { name: "Undo" });
    const outside = screen.getByRole("button", { name: "Back to drafts" });
    // Simulate the browser's keyboard focus indicator for Base UI's focus management.
    const matches = undo.matches.bind(undo);
    vi.spyOn(undo, "matches").mockImplementation((selector) => selector === ":focus-visible" || matches(selector));

    time(200);
    act(() => undo.focus());
    time(3100);
    expect(document.activeElement, "Undo retains focus while a sibling countdown is paused").toBe(undo);
    expect(middle.hasAttribute("data-ending-style")).toBe(false);
    expect(newest.hasAttribute("data-ending-style")).toBe(false);

    fireEvent.mouseOver(oldest);
    act(() => outside.focus());
    time(3100);
    fireEvent.mouseOut(oldest, { relatedTarget: newest });
    time(3100);
    expect(middle.hasAttribute("data-ending-style")).toBe(false);
    expect(newest.hasAttribute("data-ending-style")).toBe(false);

    fireEvent.mouseOut(newest, { relatedTarget: outside });
    time(799);
    expect(middle.hasAttribute("data-ending-style")).toBe(false);
    time(1);
    expect(middle.hasAttribute("data-ending-style") || !middle.isConnected).toBe(true);
    time(1999);
    expect(newest.hasAttribute("data-ending-style")).toBe(false);
    fireEvent.click(undo);
    fireEvent.click(undo);
    expect(action).toHaveBeenCalledOnce();
  });

  it("Toast: action runs once", async () => {
    const view = mountToast();
    const opener = screen.getByRole("button", { name: "Save draft" });
    act(() => opener.focus());
    let button: HTMLElement;
    const action = vi.fn(() => {
      if (action.mock.calls.length === 1) button.click();
    });
    view.show({ duration: 0, action: { label: "Undo", run: action } });
    button = screen.getByRole("button", { name: "Undo" });
    act(() => button.focus());
    fireEvent.click(button);
    expect(action).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(document.activeElement).toBe(opener));
    await waitFor(() => expect(screen.queryByRole("dialog", { name: title })).toBeNull());
  });

  it("Toast: is announced politely", async () => {
    const view = mountToast();
    const region = screen.getByRole("region", { name: "Notifications" });
    expect(region.getAttribute("aria-live")).toBe("polite");
    expect(region.textContent).not.toContain(title);
    const opener = screen.getByRole("button", { name: "Save draft" });
    act(() => opener.focus());
    const toast = view.show({ duration: 0, description: "Available offline." });
    expect(within(region).getByRole("dialog", { name: title, description: "Available offline." })).toBe(toast);
    expect(region.closest("[data-frostui-portals]")).not.toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(document.activeElement).toBe(opener);
    const result = await scanAccessibility();
    expect(result.violations).toEqual([]);
    expect(result.incomplete).toEqual([]);

    view.removeOpener();
    act(() => screen.getByRole("button", { name: "Dismiss" }).focus());
    fireEvent.keyDown(document.activeElement as HTMLElement, { key: "Escape" });
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Back to drafts" })));
  });

  it("Alert: Retry is a button and is announced", async () => {
    const retry = { label: "Retry", run: vi.fn() };
    const view = render(<Alert variant="inline" />);
    const live = screen.getByRole("alert");
    expect(live.textContent).toBe("");
    expect(live.getAttribute("aria-atomic")).toBe("true");
    view.rerender(<Alert variant="inline" message="Changes could not be saved." retry={retry} />);
    expect(screen.getByRole("alert")).toBe(live);
    expect(live.textContent).toBe("Changes could not be saved. Retry");
    const button = screen.getByRole("button", { name: "Retry", description: "Changes could not be saved." });
    expect(button.tagName).toBe("BUTTON");
    expect(button.getAttribute("type")).toBe("button");
    fireEvent.click(button);
    expect(retry.run).toHaveBeenCalledOnce();
    const result = await scanAccessibility();
    expect(result.violations).toEqual([]);
    expect(result.incomplete).toEqual([]);
    view.rerender(<Alert title="Sync" message="Changes are saved locally." />);
    expect(screen.getByRole("alert").textContent).toBe("SyncChanges are saved locally.");
    expect(screen.queryByRole("button", { name: "Retry" })).toBeNull();
  });
});
