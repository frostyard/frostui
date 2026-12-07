import type { Scheme } from "../theme.js";

export type WindowButton = "minimize" | "maximize" | "close";
export type WindowCommand =
  | { kind: "minimize" }
  | { kind: "toggleMaximize" }
  | { kind: "close" }
  | { kind: "windowMenu"; x: number; y: number };

export type Chrome = Readonly<{
  platform: "browser" | "linux" | "windows" | "macos";
  layout: Readonly<{ left: readonly WindowButton[]; right: readonly WindowButton[] }>;
  maximized: boolean;
  doubleClick: "toggleMaximize" | "minimize" | null;
  nativeDoubleClick?: boolean;
  windowMenu: boolean;
  accent?: string;
  scheme?: Scheme;
}>;

export type FileDrop = Readonly<{ paths: readonly string[] }>;
export type NotificationRequest = Readonly<{ id: string; title: string; body?: string }>;

export type PopupMenuRequest = {
  x: number;
  y: number;
  items: ReadonlyArray<{ id: string; label: string; disabled?: boolean }>;
};

export type DialogRequest = {
  title: string;
  description?: string;
  confirmLabel?: string;
  cancelLabel?: string;
};

export type DialogAnswer = "affirm" | "cancel";
export type OpenFileRequest = { title?: string; directory?: string };
export type SaveFileRequest = OpenFileRequest & { filename?: string };

export type CloseKind = "titleBar" | "compositor" | "dependent" | "appQuit" | "systemQuit";
export type CloseRequest = Readonly<{ id: number; kind: CloseKind }>;
export type CloseAnswer =
  | { id: CloseRequest["id"]; kind: "allow" }
  | { id: CloseRequest["id"]; kind: "refuse"; reason?: string };

export interface Desktop {
  isDesktop(): boolean;
  /** The same snapshot until the window's chrome changes. */
  chrome(): Chrome;
  onChromeChange(listener: () => void): () => void;
  window(command: WindowCommand): void | Promise<void>;
  /** A selected item ID, or null so the page can use DropdownMenu. */
  popupMenu(request: PopupMenuRequest): Promise<string | null>;
  print(): void | Promise<void>;
  openFile(request?: OpenFileRequest): Promise<string | null>;
  saveFile(request?: SaveFileRequest): Promise<string | null>;
  ask(request: DialogRequest): Promise<DialogAnswer>;
  warn(request: DialogRequest): Promise<DialogAnswer>;
  onFileDrop(listener: (drop: FileDrop) => void): () => void;
  launch(id: string): Promise<void>;
  notify(request: NotificationRequest): Promise<void>;
  setScheme(scheme: Scheme | null): Promise<void>;
  onCloseRequest(listener: (request: CloseRequest) => void): () => void;
  answerClose(answer: CloseAnswer): void | Promise<void>;
}

export interface BrowserDesktop extends Desktop {
  /** Exercise the page's close policy without closing the browser window. */
  requestClose(kind: CloseKind): Promise<CloseAnswer>;
}

export type BrowserDesktopOptions = {
  /** The app's confirmation surface. True means the user confirmed. */
  confirm?: (request: DialogRequest) => Promise<boolean>;
};

const noButtons = Object.freeze([]);
const browserChrome: Chrome = Object.freeze({
  platform: "browser",
  layout: Object.freeze({ left: noButtons, right: noButtons }),
  maximized: false,
  doubleClick: null,
  windowMenu: false,
});

/** A desktop adapter for a page hosted in a browser or an embedded frame. */
export function createBrowserDesktop({ confirm }: BrowserDesktopOptions = {}): BrowserDesktop {
  const listeners = new Set<(request: CloseRequest) => void>();
  const pending = new Map<number, (answer: CloseAnswer) => void>();
  let nextId = 0;

  async function ask(request: DialogRequest): Promise<DialogAnswer> {
    return (await confirm?.(request)) === true ? "affirm" : "cancel";
  }

  return {
    isDesktop: () => false,
    chrome: () => browserChrome,
    onChromeChange: () => () => {},
    window: () => {},
    popupMenu: async () => null,
    print: () => window.print(),
    openFile: async () => null,
    saveFile: async () => null,
    ask,
    warn: ask,
    onFileDrop: () => () => {},
    launch: async () => {
      throw new Error("Desktop entry launch is unavailable in a browser");
    },
    notify: async () => {
      throw new Error("Desktop notifications are unavailable in a browser");
    },
    setScheme: async () => {},
    onCloseRequest(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
        if (listeners.size > 0) return;
        for (const [id, resolve] of pending) resolve({ id, kind: "refuse" });
        pending.clear();
      };
    },
    answerClose(answer) {
      const resolve = pending.get(answer.id);
      pending.delete(answer.id);
      resolve?.(answer);
    },
    async requestClose(kind) {
      const id = ++nextId;
      if (listeners.size === 0) return { id, kind: "refuse" };
      const request = Object.freeze({ id, kind });
      return new Promise((resolve, reject) => {
        pending.set(id, resolve);
        try {
          for (const listener of listeners) listener(request);
        } catch (error) {
          pending.delete(id);
          reject(error);
        }
      });
    },
  };
}
