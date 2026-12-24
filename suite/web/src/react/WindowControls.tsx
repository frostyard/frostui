// The window's three buttons, Minimize, Maximize (or Restore) and Close, for
// an app that draws its own title bar on the desktop (a browser draws its
// own). From frostnotes' features/chrome/WindowControls.tsx and frostmail's
// features/toolbar/Toolbar.tsx, which drew the same three IconButtons
// (docs/specs/ui-package.md, WindowControls).
import { Copy, Minus, Square, X } from "lucide-react";
import { cx } from "./cx.js";
import { IconButton } from "./IconButton.js";

/** WindowCommand is what a window button asks for; an app's own command type may hold these kinds too. */
export type WindowCommand = { kind: "minimize" } | { kind: "toggleMaximize" } | { kind: "close" };

/** Legacy platform input accepted by WindowControls. */
export type WindowPlatform = "linux" | "windows";

export interface WindowControlsProps {
  /** The window is maximized, so the second button restores it. */
  maximized: boolean;
  onWindow: (command: WindowCommand) => void;
  /** @deprecated All platforms draw the same IconButtons. */
  platform?: WindowPlatform;
  /** Classes for the group, after the package's own. */
  className?: string;
}

/** Navigator input retained for source compatibility. */
export interface PlatformHints {
  userAgent?: string;
  userAgentData?: { platform?: string };
}

/** @deprecated Always returns "linux". */
export function windowPlatform(_nav?: PlatformHints): WindowPlatform {
  return "linux";
}

/** WindowControls draws Minimize, Maximize or Restore, and Close. */
export function WindowControls(props: WindowControlsProps) {
  const { maximized, onWindow, className } = props;
  const toggleLabel = maximized ? "Restore" : "Maximize";
  const ToggleIcon = maximized ? Copy : Square;

  return (
    // biome-ignore lint/a11y/useSemanticElements: a fieldset draws a border and a legend; this is a row of buttons.
    <div role="group" aria-label="Window controls" className={cx("flex shrink-0 items-center gap-1", className)}>
      <IconButton label="Minimize" icon={Minus} onClick={() => onWindow({ kind: "minimize" })} />
      <IconButton label={toggleLabel} icon={ToggleIcon} onClick={() => onWindow({ kind: "toggleMaximize" })} />
      <IconButton label="Close" icon={X} onClick={() => onWindow({ kind: "close" })} />
    </div>
  );
}
