import {
  Button,
  ConfirmDialog,
  type ConfirmDialogHandle,
  type ConfirmRequest,
  ControlsProvider,
} from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { Activity, createRef, StrictMode } from "react";
import { describe, expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

function deferredAction() {
  let resolve!: () => void;
  let reject!: (error: Error) => void;
  const promise = new Promise<void>((pass, fail) => {
    resolve = pass;
    reject = fail;
  });
  return { promise, resolve, reject };
}

describe("ConfirmDialog", () => {
  setupControlsHarness();

  function fixture() {
    const host = createRef<ConfirmDialogHandle>();
    const fallback = createRef<HTMLButtonElement>();
    const scene = (showOpener: boolean) => (
      <ControlsProvider>
        {showOpener && <Button>Open confirmation</Button>}
        <Button ref={fallback}>Back to results</Button>
        <ConfirmDialog ref={host} fallbackFocus={fallback} />
      </ControlsProvider>
    );
    const view = render(scene(true));
    const opener = screen.getByRole("button", { name: "Open confirmation" });
    opener.focus();
    function request(options: ConfirmRequest) {
      const dialog = host.current;
      if (!dialog) throw new Error("expected mounted confirmation host");
      let result = Promise.resolve(false);
      act(() => {
        result = dialog.request(options);
      });
      return result;
    }
    return { request, opener, fallback, removeOpener: () => view.rerender(scene(false)), unmount: view.unmount };
  }

  it("ConfirmDialog: a second request waits while the first is busy", async () => {
    const { request, opener } = fixture();
    const work = deferredAction();
    const firstAction = vi.fn(() => work.promise);
    const secondAction = vi.fn();
    const thirdAction = vi.fn();
    const first = request({ title: "First request", onConfirm: firstAction });
    const firstPanel = await screen.findByRole("alertdialog", { name: "First request" });
    const confirm = within(firstPanel).getByRole("button", { name: "Confirm" });
    fireEvent.click(confirm);
    const second = request({ title: "Second request", onConfirm: secondAction });
    const third = request({ title: "Third request", onConfirm: thirdAction });
    await waitFor(() => expect(within(firstPanel).getByRole("status").textContent).toBe("Working…"));
    const cancel = within(firstPanel).getByRole<HTMLButtonElement>("button", { name: "Cancel" });
    expect(cancel.disabled).toBe(true);
    expect((confirm as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByRole("alertdialog", { name: "First request" })).toBe(firstPanel);
    expect(document.activeElement).toBe(firstPanel);
    fireEvent.keyDown(firstPanel, { key: "Escape" });
    fireEvent.click(confirm);
    expect(firstAction).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("alertdialog", { name: "Second request" })).toBeNull();
    expect(secondAction).not.toHaveBeenCalled();

    await act(async () => work.resolve());
    await expect(first).resolves.toBe(true);
    const secondPanel = await screen.findByRole("alertdialog", { name: "Second request" });
    const secondCancel = within(secondPanel).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(secondCancel));
    fireEvent.click(secondCancel);
    await expect(second).resolves.toBe(false);
    expect(secondAction).not.toHaveBeenCalled();
    const thirdPanel = await screen.findByRole("alertdialog", { name: "Third request" });
    fireEvent.click(within(thirdPanel).getByRole("button", { name: "Confirm" }));
    await expect(third).resolves.toBe(true);
    expect(thirdAction).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(document.activeElement).toBe(opener));
  });

  it("ConfirmDialog: an error stays and the dialog stays open", async () => {
    const { request } = fixture();
    const failed = deferredAction();
    const action = vi
      .fn<() => void | Promise<void>>()
      .mockReturnValueOnce(failed.promise)
      .mockImplementationOnce(() => {
        throw new Error("The export is in use.");
      });
    const result = request({
      title: "Remove export",
      description: "This removes the local export.",
      confirmLabel: "Remove",
      onConfirm: action,
    });
    const queued = request({ title: "Next export", onConfirm: vi.fn() });
    const panel = await screen.findByRole("alertdialog", {
      name: "Remove export",
      description: "This removes the local export.",
    });
    const remove = within(panel).getByRole("button", { name: "Remove" });
    fireEvent.click(remove);
    await act(async () => failed.reject(new Error("The export is in use.")));
    expect(within(panel).getByRole("alert").textContent).toBe("The export is in use.");
    expect(screen.getByRole("alertdialog", { name: "Remove export" })).toBe(panel);
    expect(screen.queryByRole("alertdialog", { name: "Next export" })).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(within(panel).getByRole("button", { name: "Cancel" })));

    fireEvent.click(remove);
    expect(within(panel).getByRole("alert").textContent).toBe("The export is in use.");
    await waitFor(() => expect(document.activeElement).toBe(within(panel).getByRole("button", { name: "Cancel" })));
    fireEvent.click(remove);
    await expect(result).resolves.toBe(true);
    const next = await screen.findByRole("alertdialog", { name: "Next export" });
    expect(within(next).getByRole("alert").textContent).toBe("");
    fireEvent.click(within(next).getByRole("button", { name: "Cancel" }));
    await expect(queued).resolves.toBe(false);
    expect(action).toHaveBeenCalledTimes(3);
  });

  it("ConfirmDialog: Escape and Enter on open choose cancel", async () => {
    const { request, opener } = fixture();
    const action = vi.fn();
    for (const key of ["Escape", "Enter"]) {
      const result = request({ title: "Remove item", onConfirm: action });
      const panel = await screen.findByRole("alertdialog", { name: "Remove item" });
      const cancel = within(panel).getByRole("button", { name: "Cancel" });
      await waitFor(() => expect(document.activeElement).toBe(cancel));
      fireEvent.keyDown(cancel, { key });
      if (key === "Enter") {
        // Happy DOM does not generate the button click from a synthetic key.
        // The live gallery sends trusted Enter and checks the actual result.
        fireEvent.click(cancel);
      }
      await expect(result).resolves.toBe(false);
      await waitFor(() => expect(document.activeElement).toBe(opener));
    }
    expect(action).not.toHaveBeenCalled();
  });

  it("returns focus when a settled request immediately starts another", async () => {
    const { request, opener } = fixture();
    const first = request({ title: "Remove first", onConfirm: vi.fn() });
    const second = first.then(() => request({ title: "Remove second", onConfirm: vi.fn() }));
    await screen.findByRole("alertdialog", { name: "Remove first" });
    fireEvent.click(screen.getByRole("button", { name: "Confirm" }));
    const next = await screen.findByRole("alertdialog", { name: "Remove second" });
    fireEvent.click(within(next).getByRole("button", { name: "Cancel" }));
    await expect(second).resolves.toBe(false);
    await waitFor(() => expect(document.activeElement).toBe(opener));
  });

  it.each(["Cancel", "Escape"])("keeps focus in an immediate request after %s", async (dismissal) => {
    const { request, opener, fallback } = fixture();
    const action = vi.fn();
    const result = (async () => {
      if (!(await request({ title: "Remove first", onConfirm: action }))) {
        return request({ title: "Remove second", onConfirm: action });
      }
      return true;
    })();
    const first = await screen.findByRole("alertdialog", { name: "Remove first" });
    const cancel = within(first).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(cancel));
    const backgroundFocus = vi.fn();
    opener.addEventListener("focus", backgroundFocus, { once: true });
    fallback.current?.addEventListener("focus", backgroundFocus, { once: true });

    if (dismissal === "Escape") fireEvent.keyDown(cancel, { key: dismissal });
    else fireEvent.click(cancel);

    const second = await screen.findByRole("alertdialog", { name: "Remove second" });
    const secondCancel = within(second).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(secondCancel));
    expect(backgroundFocus).not.toHaveBeenCalled();
    fireEvent.click(secondCancel);
    await expect(result).resolves.toBe(false);
    await waitFor(() => expect(document.activeElement).toBe(opener));
    expect(backgroundFocus).toHaveBeenCalledTimes(1);
    expect(action).not.toHaveBeenCalled();
  });

  it.each(["Cancel", "Escape", "Confirm"])("restores the original opener after an async %s handoff", async (action) => {
    const { request, opener } = fixture();
    const confirm = vi.fn();
    const result = (async () => {
      const confirmed = await request({ title: "Remove first", onConfirm: confirm });
      expect(confirmed).toBe(action === "Confirm");
      await Promise.resolve();
      return request({ title: "Remove second", onConfirm: confirm });
    })();
    const first = await screen.findByRole("alertdialog", { name: "Remove first" });
    const cancel = within(first).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(cancel));
    if (action === "Escape") fireEvent.keyDown(cancel, { key: action });
    else fireEvent.click(within(first).getByRole("button", { name: action }));

    const second = await screen.findByRole("alertdialog", { name: "Remove second" });
    const secondCancel = within(second).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(secondCancel));
    fireEvent.click(secondCancel);
    await expect(result).resolves.toBe(false);
    await waitFor(() => expect(document.activeElement).toBe(opener));
    expect(confirm).toHaveBeenCalledTimes(action === "Confirm" ? 1 : 0);
  });

  it("returns focus to a mounted alternative when the opener is gone", async () => {
    const { request, removeOpener, fallback } = fixture();
    const pending = request({ title: "Remove item", onConfirm: vi.fn() });
    await screen.findByRole("alertdialog");
    removeOpener();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await expect(pending).resolves.toBe(false);
    await waitFor(() => expect(document.activeElement).toBe(fallback.current));
  });

  function activityFixture() {
    const host = createRef<ConfirmDialogHandle>();
    const scene = (visible: boolean) => (
      <StrictMode>
        <ControlsProvider>
          <Button>Browse items</Button>
          <Activity mode={visible ? "visible" : "hidden"}>
            <ConfirmDialog ref={host} />
          </Activity>
        </ControlsProvider>
      </StrictMode>
    );
    const view = render(scene(true));
    const opener = screen.getByRole("button", { name: "Browse items" });
    opener.focus();
    return {
      opener,
      setVisible: (visible: boolean) => view.rerender(scene(visible)),
      request(options: ConfirmRequest) {
        const dialog = host.current;
        if (!dialog) throw new Error("expected visible confirmation host");
        let result = Promise.resolve(false);
        act(() => {
          result = dialog.request(options);
        });
        return result;
      },
      unmount: view.unmount,
    };
  }

  it("keeps open requests pending across Activity hide and reveal", async () => {
    const { request, setVisible, opener } = activityFixture();
    const action = vi.fn();
    for (const dismissal of ["Escape", "Cancel"]) {
      const result = request({ title: "Remove item", onConfirm: action });
      const settled = vi.fn();
      void result.then(settled);
      const panel = await screen.findByRole("alertdialog");
      await waitFor(() => expect(document.activeElement).toBe(within(panel).getByRole("button", { name: "Cancel" })));

      await act(async () => setVisible(false));
      expect(screen.queryByRole("alertdialog")).toBeNull();
      expect(settled).not.toHaveBeenCalled();

      setVisible(true);
      const revealed = await screen.findByRole("alertdialog", { name: "Remove item" });
      const cancel = within(revealed).getByRole("button", { name: "Cancel" });
      await waitFor(() => expect(document.activeElement).toBe(cancel));
      if (dismissal === "Escape") fireEvent.keyDown(cancel, { key: dismissal });
      else fireEvent.click(cancel);
      await expect(result).resolves.toBe(false);
      await waitFor(() => {
        expect(screen.queryByRole("alertdialog")).toBeNull();
        expect(document.activeElement).toBe(opener);
      });
    }
    expect(action).not.toHaveBeenCalled();
  });

  it("advances a busy queue while hidden and cancels it on real unmount", async () => {
    const { request, setVisible, unmount } = activityFixture();
    const work = deferredAction();
    const nextAction = vi.fn();
    const first = request({ title: "Remove first", onConfirm: () => work.promise });
    const second = request({ title: "Remove second", onConfirm: nextAction });
    const panel = await screen.findByRole("alertdialog", { name: "Remove first" });
    fireEvent.click(within(panel).getByRole("button", { name: "Confirm" }));

    setVisible(false);
    await act(async () => work.resolve());
    await expect(first).resolves.toBe(true);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    setVisible(true);
    const next = await screen.findByRole("alertdialog", { name: "Remove second" });
    const cancel = within(next).getByRole("button", { name: "Cancel" });
    await waitFor(() => expect(document.activeElement).toBe(cancel));

    setVisible(false);
    const settled = vi.fn();
    await act(async () => {
      void second.then(settled);
    });
    expect(settled).not.toHaveBeenCalled();
    unmount();
    await expect(second).resolves.toBe(false);
    expect(nextAction).not.toHaveBeenCalled();
  });

  it("clears pending requests on unmount without reviving the queue on late settlement", async () => {
    const { request, unmount } = fixture();
    const work = deferredAction();
    const nextAction = vi.fn();
    const first = request({ title: "Remove first", onConfirm: () => work.promise });
    const second = request({ title: "Remove second", onConfirm: nextAction });
    await screen.findByRole("alertdialog");
    fireEvent.click(screen.getByRole("button", { name: "Confirm" }));
    unmount();
    await expect(first).resolves.toBe(false);
    await expect(second).resolves.toBe(false);
    await act(async () => work.reject(new Error("Late failure")));
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(nextAction).not.toHaveBeenCalled();
  });

  it("keeps a named accessible alert dialog in idle, busy and error states", async () => {
    const { request } = fixture();
    const work = deferredAction();
    request({ title: "Remove item", description: "This action is permanent.", onConfirm: () => work.promise });
    const panel = await screen.findByRole("alertdialog", {
      name: "Remove item",
      description: "This action is permanent.",
    });
    expect(panel.closest("[data-frostui-portals]")).toBeTruthy();
    expect(panel.getAttribute("aria-modal")).toBe("true");
    const verify = async () => {
      const result = await scanAccessibility({ runOnly: [...controlRules, "aria-dialog-name"] });
      expect(result.violations).toEqual([]);
      expect(result.incomplete).toEqual([]);
      expect(result.passes).toContainEqual(expect.objectContaining({ id: "aria-dialog-name" }));
    };
    await verify();
    fireEvent.click(within(panel).getByRole("button", { name: "Confirm" }));
    await waitFor(() => expect(within(panel).getByRole("status").textContent).toBe("Working…"));
    await verify();
    await act(async () => work.reject(new Error("Try again.")));
    expect(within(panel).getByRole("alert").textContent).toBe("Try again.");
    await verify();
  });
});
