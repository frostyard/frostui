import {
  ConfirmDialog,
  type ConfirmDialogHandle,
  ControlsProvider,
  DesktopProvider,
  useChrome,
  useDesktop,
} from "@frostyard/frostui/controls";
import {
  type Chrome,
  type CloseAnswer,
  createBrowserDesktop,
  type Desktop,
  type DialogAnswer,
} from "@frostyard/frostui/desktop";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import { setupControlsHarness } from "./controls-harness.js";

it("desktop: the browser adapter draws no window buttons", async () => {
  const desktop = createBrowserDesktop();
  const listener = vi.fn();
  const unsubscribe = desktop.onCloseRequest(listener);
  const initial = desktop.chrome();

  expect(desktop.isDesktop()).toBe(false);
  expect(initial.layout).toEqual({ left: [], right: [] });
  expect(initial.doubleClick).toBeNull();
  expect(initial.windowMenu).toBe(false);

  await desktop.window({ kind: "minimize" });
  await desktop.window({ kind: "toggleMaximize" });
  await desktop.window({ kind: "windowMenu", x: 10, y: 20 });
  await desktop.window({ kind: "close" });
  expect(desktop.chrome()).toBe(initial);
  expect(listener).not.toHaveBeenCalled();
  unsubscribe();
  await expect(desktop.popupMenu({ x: 10, y: 20, items: [{ id: "copy", label: "Copy" }] })).resolves.toBeNull();
});

function OpenDialog({
  onAnswer,
  warning = false,
}: {
  onAnswer: (result: Promise<DialogAnswer>) => void;
  warning?: boolean;
}) {
  const desktop = useDesktop();
  return (
    <button
      type="button"
      onClick={() => {
        const request = { title: "Discard changes?", confirmLabel: "Discard", cancelLabel: "Keep editing" };
        onAnswer(warning ? desktop.warn(request) : desktop.ask(request));
      }}
    >
      {warning ? "Show warning" : "Ask"}
    </button>
  );
}

describe("browser confirmation", () => {
  setupControlsHarness();

  it("desktop: ask in a browser uses the app's dialog and never affirms itself", async () => {
    const host = createRef<ConfirmDialogHandle>();
    let answer: ReturnType<Desktop["ask"]> | undefined;
    const settled = vi.fn();
    const onAnswer = (result: Promise<DialogAnswer>) => {
      answer = result;
      void result.then(settled);
    };
    const view = render(
      <ControlsProvider>
        <DesktopProvider confirmDialog={host}>
          <OpenDialog onAnswer={onAnswer} />
          <OpenDialog onAnswer={onAnswer} warning />
          <ConfirmDialog ref={host} />
        </DesktopProvider>
      </ControlsProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    const panel = await screen.findByRole("alertdialog", { name: "Discard changes?" });
    const cancel = within(panel).getByRole("button", { name: "Keep editing" });
    await waitFor(() => expect(document.activeElement).toBe(cancel));
    expect(settled).not.toHaveBeenCalled();
    await act(async () => {
      fireEvent.click(within(panel).getByRole("button", { name: "Discard" }));
    });
    await expect(answer).resolves.toBe("affirm");

    fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    const second = await screen.findByRole("alertdialog", { name: "Discard changes?" });
    await act(async () => {
      fireEvent.click(within(second).getByRole("button", { name: "Keep editing" }));
    });
    await expect(answer).resolves.toBe("cancel");

    fireEvent.click(screen.getByRole("button", { name: "Show warning" }));
    const warning = await screen.findByRole("alertdialog", { name: "Discard changes?" });
    await act(async () => {
      fireEvent.keyDown(warning, { key: "Escape" });
    });
    await expect(answer).resolves.toBe("cancel");

    view.rerender(
      <DesktopProvider confirmDialog={host}>
        <OpenDialog onAnswer={onAnswer} />
      </DesktopProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    await expect(answer).resolves.toBe("cancel");
    await expect(createBrowserDesktop().ask({ title: "Continue?" })).resolves.toBe("cancel");
  });
});

function chromeSource(initial: Chrome) {
  let current = initial;
  const listeners = new Set<() => void>();
  const desktop: Desktop = {
    ...createBrowserDesktop(),
    chrome: () => current,
    onChromeChange(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
  return {
    desktop,
    listeners,
    change(chrome: Chrome) {
      current = chrome;
      for (const listener of listeners) listener();
    },
  };
}

function Layout() {
  const chrome = useChrome();
  return (
    <output>
      {chrome.platform}: {chrome.layout.right.join(", ")}
    </output>
  );
}

it("useChrome: follows the provider's changes", () => {
  const browser = createBrowserDesktop().chrome();
  const linux: Chrome = { ...browser, platform: "linux", layout: { left: [], right: ["close"] } };
  const windows: Chrome = {
    ...browser,
    platform: "windows",
    layout: { left: [], right: ["minimize", "maximize", "close"] },
  };
  const first = chromeSource(browser);
  const second = chromeSource(windows);

  const scene = (desktop: Desktop) => (
    <DesktopProvider desktop={desktop}>
      <Layout />
    </DesktopProvider>
  );
  const view = render(scene(first.desktop));
  expect(screen.getByRole("status").textContent).toBe("browser: ");
  expect(first.listeners.size).toBe(1);

  act(() => first.change(linux));
  expect(screen.getByRole("status").textContent).toBe("linux: close");

  view.rerender(scene(second.desktop));
  expect(screen.getByRole("status").textContent).toBe("windows: minimize, maximize, close");
  expect(first.listeners.size).toBe(0);
  act(() => first.change(browser));
  expect(screen.getByRole("status").textContent).toBe("windows: minimize, maximize, close");

  act(() => second.change(browser));
  expect(screen.getByRole("status").textContent).toBe("browser: ");
  view.unmount();
  expect(second.listeners.size).toBe(0);
});

it("desktop: browser close requests match answers by ID", async () => {
  const desktop = createBrowserDesktop();
  const listener = vi.fn();
  const unsubscribe = desktop.onCloseRequest(listener);
  const title = desktop.requestClose("titleBar");
  const quit = desktop.requestClose("appQuit");
  expect(listener.mock.calls).toEqual([[{ id: 1, kind: "titleBar" }], [{ id: 2, kind: "appQuit" }]]);

  const allow: CloseAnswer = { id: 2, kind: "allow" };
  const refuse: CloseAnswer = { id: 1, kind: "refuse", reason: "Installation is running" };
  desktop.answerClose(allow);
  desktop.answerClose({ id: 2, kind: "refuse" });
  desktop.answerClose(refuse);
  await expect(title).resolves.toEqual(refuse);
  await expect(quit).resolves.toEqual(allow);

  const pending = desktop.requestClose("dependent");
  unsubscribe();
  await expect(pending).resolves.toEqual({ id: 3, kind: "refuse" });
  await expect(desktop.requestClose("systemQuit")).resolves.toEqual({ id: 4, kind: "refuse" });
});
