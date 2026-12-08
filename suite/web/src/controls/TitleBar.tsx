import type { MouseEvent, ReactNode } from "react";
import type { WindowButton } from "../desktop/index.js";
import { WindowsCaptionButtons } from "../internal/WindowsCaptionButtons.js";
import { Button } from "./Button.js";
import { useChrome, useDesktop } from "./DesktopProvider.js";

export type TitleBarProps = {
  children: ReactNode;
  className?: string;
};

// Keep this list in sync with the no-drag rule in controls.css.
const controls =
  'button, a[href], input, select, textarea, label, summary, [contenteditable]:not([contenteditable="false"]), [tabindex], [data-title-bar-no-drag]';

/** A title or toolbar with the caption buttons and gestures of the current chrome. */
export function TitleBar({ children, className }: TitleBarProps) {
  const desktop = useDesktop();
  const { platform, layout, maximized, doubleClick, nativeDoubleClick, windowMenu } = useChrome();

  function isBarGesture({ target, currentTarget, defaultPrevented }: MouseEvent<HTMLElement>) {
    return (
      !defaultPrevented &&
      target instanceof Element &&
      currentTarget.contains(target) &&
      !currentTarget.contains(target.closest(controls))
    );
  }

  function onDoubleClick(event: MouseEvent<HTMLElement>) {
    if (doubleClick && event.button === 0 && isBarGesture(event)) {
      void desktop.window({ kind: doubleClick });
    }
  }

  function onContextMenu(event: MouseEvent<HTMLElement>) {
    if (event.button === 2 && isBarGesture(event)) {
      event.preventDefault();
      void desktop.window({ kind: "windowMenu", x: event.clientX, y: event.clientY });
    }
  }

  const buttons = {
    minimize: { label: "Minimize", mark: "M3 8h10", kind: "minimize" },
    maximize: {
      label: maximized ? "Restore" : "Maximize",
      mark: maximized ? "M3 6h7v7H3z M6 6V3h7v7h-3" : "M3 3h10v10H3z",
      kind: "toggleMaximize",
    },
    close: { label: "Close", mark: "M4 4l8 8m0-8-8 8", kind: "close" },
  } as const;

  function captionButtons(side: "left" | "right", order: readonly WindowButton[]) {
    if (platform === "browser" || order.length === 0) return null;
    return (
      <div data-slot="title-bar-buttons" data-side={side} data-title-bar-no-drag="">
        {order.map((button) => {
          const { label, mark, kind } = buttons[button];
          return (
            <Button
              key={button}
              variant="icon"
              aria-label={label}
              title={label}
              data-window-button={button}
              onClick={() => void desktop.window({ kind })}
            >
              <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
                <path d={mark} fill="none" stroke="currentColor" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </Button>
          );
        })}
      </div>
    );
  }

  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: This is an OS window gesture. The window actions also have accessible buttons.
    <header
      className={["frostui-title-bar", className].filter(Boolean).join(" ")}
      data-slot="title-bar"
      data-platform={platform}
      onDoubleClick={platform === "browser" || nativeDoubleClick ? undefined : onDoubleClick}
      onContextMenu={platform === "windows" && windowMenu ? onContextMenu : undefined}
    >
      {platform !== "windows" && captionButtons("left", layout.left)}
      <div data-slot="title-bar-content">{children}</div>
      {platform === "windows"
        ? layout.right.length > 0 && (
            <div data-slot="title-bar-buttons" data-side="right" data-title-bar-no-drag="">
              <WindowsCaptionButtons maximized={maximized} onWindow={(command) => void desktop.window(command)} />
            </div>
          )
        : captionButtons("right", layout.right)}
    </header>
  );
}
