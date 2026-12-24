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
import { followLodge, type Scheme } from "@frostyard/frostui/theme";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRef, useEffect } from "react";
import { describe, expect, it, vi } from "vitest";
import { applyDesktopAppearance } from "../src/controls/DesktopProvider.js";
import { loadWailsRuntime } from "../src/desktop/runtime.js";
import { createWailsDesktop } from "../src/desktop/wails.js";
import { setupControlsHarness } from "./controls-harness.js";

vi.mock("../src/desktop/runtime.js", () => ({ loadWailsRuntime: vi.fn() }));
const serviceName = "github.com/frostyard/frostui/suite/desktop.pageDesktop.";
const wailsHost = { environment: { OS: "linux" }, invoke: () => {} };

it.each(["windows", "darwin"])("uses the browser adapter in an unsupported Wails host (%s)", async (OS) => {
  vi.stubGlobal("_wails", { ...wailsHost, environment: { OS } });
  const load = vi.fn(async () => ({ Call: { ByName: vi.fn().mockResolvedValue("copy") } }));
  try {
    const browser = createBrowserDesktop();
    const desktop = createWailsDesktop(browser, load);
    expect(desktop).toBe(browser);
    await expect(desktop.popupMenu({ x: 13, y: 24, items: [{ id: "copy", label: "Copy" }] })).resolves.toBeNull();
    expect(load).not.toHaveBeenCalled();
  } finally {
    vi.unstubAllGlobals();
  }
});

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
    expect(screen.queryByRole("alertdialog", { name: "Discard changes?" })).toBeNull();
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

  it("ask: cancel is the default and Escape cancels", async () => {
    const host = createRef<ConfirmDialogHandle>();
    const onAnswer = vi.fn<(result: Promise<DialogAnswer>) => void>();
    render(
      <ControlsProvider>
        <DesktopProvider confirmDialog={host}>
          <OpenDialog onAnswer={onAnswer} />
          <ConfirmDialog ref={host} />
        </DesktopProvider>
      </ControlsProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    const panel = await screen.findByRole("alertdialog", { name: "Discard changes?" });
    const cancel = within(panel).getByRole("button", { name: "Keep editing" });
    await waitFor(() => expect(document.activeElement).toBe(cancel));
    await act(async () => fireEvent.keyDown(panel, { key: "Escape" }));
    expect(screen.queryByRole("alertdialog", { name: "Discard changes?" })).toBeNull();
    await expect(onAnswer.mock.lastCall?.[0]).resolves.toBe("cancel");
  });
});

it("accent: picks the contrast color at 4.5:1 or keeps the kit's accent", () => {
  const root = document.createElement("main");
  const chrome = createBrowserDesktop().chrome();
  for (const [accent, foreground] of [
    ["#767676", "#ffffff"],
    ["#777777", ""],
    ["#888888", "#02131f"],
  ] as const) {
    const restore = applyDesktopAppearance(root, { ...chrome, accent, scheme: "dark" });
    expect(root.style.getPropertyValue("--accent")).toBe(foreground ? accent : "");
    expect(root.style.getPropertyValue("--accent-contrast")).toBe(foreground);
    expect(root.style.getPropertyValue("--focus-ring")).toBe(foreground ? accent : "");
    expect(root.dataset.theme).toBe("dark");
    restore();
    expect(root.style.getPropertyValue("--accent")).toBe("");
    expect(root.dataset.theme).toBeUndefined();
  }
});

it("print: uses window.print when the desktop shows no dialog", async () => {
  vi.stubGlobal("_wails", wailsHost);
  const print = vi.fn();
  vi.stubGlobal("print", print);
  const byName = vi.fn().mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  const load = vi.fn(async () => ({ Call: { ByName: byName } }));
  try {
    const desktop = createWailsDesktop(createBrowserDesktop(), load);
    expect(load).not.toHaveBeenCalled();
    await expect(desktop.print()).resolves.toBeUndefined();
    expect(byName).toHaveBeenCalledWith("github.com/frostyard/frostui/suite/desktop.pageDesktop.Print");
    expect(print).toHaveBeenCalledTimes(1);
    await desktop.print();
    expect(print).toHaveBeenCalledTimes(1);
    expect(load).toHaveBeenCalledTimes(1);
  } finally {
    vi.unstubAllGlobals();
  }
});

it("Wails adapter: forwards every desktop call by name and arguments", async () => {
  vi.stubGlobal("_wails", wailsHost);
  const browser = createBrowserDesktop();
  const noFallback = () => {
    throw new Error("called the browser adapter");
  };
  for (const key of [
    "window",
    "popupMenu",
    "print",
    "openFile",
    "saveFile",
    "ask",
    "warn",
    "launch",
    "notify",
    "setScheme",
  ] as const) {
    browser[key] = noFallback;
  }
  const menu = { x: 10, y: 20, items: [{ id: "copy", label: "Copy", disabled: true }] };
  const command = { kind: "windowMenu", x: 7, y: 9 } as const;
  const open = { title: "Open", directory: "/source" };
  const save = { title: "Save", directory: "/target", filename: "notes.txt" };
  const question = { title: "Proceed?", confirmLabel: "Proceed", cancelLabel: "Wait" };
  const warning = { title: "Warning", description: "Read this" };
  const entry = "org.example.App.desktop";
  const notification = { id: "saved", title: "Saved" };
  const missing = new Error("desktop entry not found");
  const byName = vi
    .fn()
    .mockResolvedValue(undefined)
    .mockResolvedValueOnce(undefined)
    .mockResolvedValueOnce("copy")
    .mockResolvedValueOnce(true)
    .mockResolvedValueOnce("/source/a")
    .mockResolvedValueOnce(null)
    .mockResolvedValueOnce("affirm")
    .mockResolvedValueOnce("cancel")
    .mockRejectedValueOnce(missing);
  try {
    const desktop = createWailsDesktop(browser, async () => ({ Call: { ByName: byName } }));
    await desktop.window(command);
    expect(await desktop.popupMenu(menu)).toBe("copy");
    await desktop.print();
    expect(await desktop.openFile(open)).toBe("/source/a");
    expect(await desktop.saveFile(save)).toBeNull();
    expect(await desktop.ask(question)).toBe("affirm");
    expect(await desktop.warn(warning)).toBe("cancel");
    await expect(desktop.launch(entry)).rejects.toBe(missing);
    await desktop.notify(notification);
    await desktop.setScheme("dark");
    await desktop.setScheme(null);
    expect(byName.mock.calls).toEqual([
      [`${serviceName}Window`, command],
      [`${serviceName}PopupMenu`, menu],
      [`${serviceName}Print`],
      [`${serviceName}OpenFile`, open],
      [`${serviceName}SaveFile`, save],
      [`${serviceName}Ask`, question],
      [`${serviceName}Warn`, warning],
      [`${serviceName}Launch`, entry],
      [`${serviceName}Notify`, notification],
      [`${serviceName}SetScheme`, "dark"],
      [`${serviceName}SetScheme`, null],
    ]);
  } finally {
    vi.unstubAllGlobals();
  }
});

it("Wails adapter: delivers native close requests and echoes the ID and refusal reason to Go", async () => {
  vi.stubGlobal("_wails", wailsHost);
  const byName = vi.fn().mockResolvedValue(undefined);
  const load = vi.fn(async () => ({ Call: { ByName: byName } }));
  const listener = vi.fn();
  const desktop = createWailsDesktop(createBrowserDesktop(), load);
  const stop = desktop.onCloseRequest(listener);
  const dispatch = (detail: unknown) => window.dispatchEvent(new CustomEvent("frostui:close-request", { detail }));
  try {
    dispatch({ id: 0, kind: "appQuit" });
    dispatch({ id: 17, kind: "unknown" });
    expect(listener).not.toHaveBeenCalled();
    const request = { id: 17, kind: "systemQuit" } as const;
    dispatch(request);
    expect(listener).toHaveBeenCalledExactlyOnceWith(request);
    const answer = { id: request.id, kind: "refuse", reason: "Applying settings." } as const;
    await desktop.answerClose(answer);
    expect(byName).toHaveBeenCalledExactlyOnceWith(`${serviceName}AnswerClose`, answer);
    expect(load).toHaveBeenCalledTimes(1);
    stop();
    dispatch({ id: 18, kind: "titleBar" });
    expect(listener).toHaveBeenCalledTimes(1);
  } finally {
    stop();
    vi.unstubAllGlobals();
  }
});

it("Wails adapter: loads on the first drop subscription and only delivers typed native file events", () => {
  vi.stubGlobal("_wails", wailsHost);
  const load = vi.fn(async () => ({ Call: { ByName: vi.fn() } }));
  const listener = vi.fn();
  const paths = ["/tmp/one.txt", "/tmp/two.txt"];
  try {
    const desktop = createWailsDesktop(createBrowserDesktop(), load);
    const event = () => new CustomEvent("frostui:file-drop", { detail: { paths } });
    expect(load).not.toHaveBeenCalled();
    const stop = desktop.onFileDrop(listener);
    window.dispatchEvent(new Event("drop"));
    window.dispatchEvent(new CustomEvent("frostui:file-drop", { detail: { paths: [42] } }));
    expect(listener).not.toHaveBeenCalled();
    window.dispatchEvent(event());
    expect(listener).toHaveBeenCalledExactlyOnceWith({ paths });
    stop();
    window.dispatchEvent(event());
    expect(listener).toHaveBeenCalledTimes(1);
    expect(load).toHaveBeenCalledTimes(1);
  } finally {
    vi.unstubAllGlobals();
  }
});

function CaptureDesktop({ capture }: { capture: (desktop: Desktop) => void }) {
  const desktop = useDesktop();
  useEffect(() => capture(desktop), [capture, desktop]);
  return null;
}

it("desktop: a Lodge frame remains on the browser adapter and follows Lodge's scheme", async () => {
  vi.stubGlobal("_wails", wailsHost);
  vi.stubGlobal("top", {});
  const load = vi.mocked(loadWailsRuntime);
  const byName = vi.fn().mockResolvedValue({ ...createBrowserDesktop().chrome(), platform: "linux", scheme: "dark" });
  load.mockResolvedValue({ Call: { ByName: byName } });
  const root = document.documentElement;
  const previous = root.getAttribute("data-theme");
  let update = (_event: { scheme: Scheme }) => {};
  const stop = followLodge({
    theme: "light",
    on: (_type, listener) => {
      update = listener;
      return () => {};
    },
  });
  let desktop: Desktop | undefined;
  const view = render(
    <DesktopProvider>
      <CaptureDesktop
        capture={(value) => {
          desktop = value;
        }}
      />
    </DesktopProvider>,
  );
  try {
    if (!desktop) throw new Error("DesktopProvider did not render the page");
    expect(desktop.isDesktop()).toBe(false);
    await desktop.setScheme("dark");
    expect(root.dataset.theme).toBe("light");
    update({ scheme: "dark" });
    await act(async () => {
      window.dispatchEvent(new Event("wails:runtime-config-ready"));
      window.dispatchEvent(new Event("frostui:chrome-change"));
    });
    await desktop.setScheme(null);
    expect(root.dataset.theme).toBe("dark");
    await expect(desktop.launch("org.example.App.desktop")).rejects.toThrow("unavailable in a browser");
    await expect(desktop.notify({ id: "one", title: "One" })).rejects.toThrow("unavailable in a browser");
    expect(load).not.toHaveBeenCalled();
  } finally {
    view.unmount();
    stop();
    if (previous === null) delete root.dataset.theme;
    else root.dataset.theme = previous;
    load.mockReset();
    vi.unstubAllGlobals();
  }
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

it("DesktopProvider: runtime readiness and native changes refresh chrome and HTML appearance", async () => {
  const load = vi.mocked(loadWailsRuntime);
  const root = document.documentElement;
  const base = createBrowserDesktop().chrome();
  const initial: Chrome = { ...base, platform: "linux", scheme: "light", accent: "#767676" };
  const changed: Chrome = {
    ...initial,
    layout: { left: [], right: ["close"] },
    maximized: true,
    scheme: "dark",
    accent: "#888888",
  };
  const reset = { ...changed, scheme: undefined };
  const byName = vi.fn().mockResolvedValueOnce(initial).mockResolvedValueOnce(changed).mockResolvedValueOnce(reset);
  load.mockResolvedValue({ Call: { ByName: byName } });
  const view = render(
    <DesktopProvider>
      <Layout />
    </DesktopProvider>,
  );
  try {
    expect(screen.getByRole("status").textContent).toBe("browser: ");
    expect(load).not.toHaveBeenCalled();
    vi.stubGlobal("_wails", wailsHost);
    await act(async () => {
      window.dispatchEvent(new Event("wails:runtime-config-ready"));
    });
    expect(screen.getByRole("status").textContent).toBe("linux: ");
    expect(root.dataset.theme).toBe("light");
    expect(root.style.getPropertyValue("--accent")).toBe("#767676");
    expect(root.style.getPropertyValue("--accent-contrast")).toBe("#ffffff");
    await act(async () => {
      window.dispatchEvent(new Event("frostui:chrome-change"));
    });
    expect(screen.getByRole("status").textContent).toBe("linux: close");
    expect(root.dataset.theme).toBe("dark");
    expect(root.style.getPropertyValue("--accent")).toBe("#888888");
    expect(root.style.getPropertyValue("--accent-contrast")).toBe("#02131f");
    expect(root.style.getPropertyValue("--focus-ring")).toBe("#888888");
    await act(async () => {
      window.dispatchEvent(new Event("frostui:chrome-change"));
    });
    expect(root.dataset.theme).toBeUndefined();
    expect(byName.mock.calls).toEqual([[`${serviceName}Chrome`], [`${serviceName}Chrome`], [`${serviceName}Chrome`]]);
    expect(load).toHaveBeenCalledTimes(1);
  } finally {
    view.unmount();
    vi.unstubAllGlobals();
    load.mockReset();
  }
  expect(root.dataset.theme).toBeUndefined();
  expect(root.style.getPropertyValue("--accent")).toBe("");
});

it("useChrome: follows the provider's changes", () => {
  const browser = createBrowserDesktop().chrome();
  const linux: Chrome = { ...browser, platform: "linux", layout: { left: [], right: ["close"] } };
  const otherLayout: Chrome = {
    ...browser,
    platform: "linux",
    layout: { left: [], right: ["minimize", "maximize", "close"] },
  };
  const first = chromeSource(browser);
  const second = chromeSource(otherLayout);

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
  expect(screen.getByRole("status").textContent).toBe("linux: minimize, maximize, close");
  expect(first.listeners.size).toBe(0);
  act(() => first.change(browser));
  expect(screen.getByRole("status").textContent).toBe("linux: minimize, maximize, close");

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
