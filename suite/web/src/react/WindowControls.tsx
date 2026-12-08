// The window's three buttons, Minimize, Maximize (or Restore) and Close, for
// an app that draws its own title bar on the desktop (a browser draws its
// own). From frostnotes' features/chrome/WindowControls.tsx and frostmail's
// features/toolbar/Toolbar.tsx, which drew the same three IconButtons
// (docs/specs/ui-package.md, WindowControls).
//
// A macOS platform may come later, with its traffic lights at the left; no
// code is here for it.
import { Copy, Minus, Square, X } from "lucide-react";
import { WindowsCaptionButtons } from "../internal/WindowsCaptionButtons.js";
import { cx } from "./cx.js";
import { IconButton } from "./IconButton.js";

/** WindowCommand is what a window button asks for; an app's own command type may hold these kinds too. */
export type WindowCommand = { kind: "minimize" } | { kind: "toggleMaximize" } | { kind: "close" };

/** WindowPlatform is whose title bar buttons are drawn. */
export type WindowPlatform = "linux" | "windows";

export interface WindowControlsProps {
  /** The window is maximized, so the second button restores it. */
  maximized: boolean;
  onWindow: (command: WindowCommand) => void;
  /** "linux" draws the apps' IconButtons; "windows" draws Windows' flat caption buttons. "linux" by default. */
  platform?: WindowPlatform;
  /** Classes for the group, after the package's own. */
  className?: string;
}

/** The parts of the browser's navigator that windowPlatform reads. */
export interface PlatformHints {
  userAgent?: string;
  userAgentData?: { platform?: string };
}

/** windowPlatform is "windows" when the navigator says Windows, and "linux" otherwise, or with no navigator. */
export function windowPlatform(
  nav: PlatformHints | undefined = typeof navigator === "undefined" ? undefined : navigator,
): WindowPlatform {
  const named = `${nav?.userAgentData?.platform ?? ""} ${nav?.userAgent ?? ""}`;
  return /\bwin(dows|32|64)?\b/i.test(named) ? "windows" : "linux";
}

/** WindowControls draws Minimize, Maximize or Restore, and Close. */
export function WindowControls(props: WindowControlsProps) {
  const { maximized, onWindow, platform = "linux", className } = props;
  const toggleLabel = maximized ? "Restore" : "Maximize";
  const ToggleIcon = maximized ? Copy : Square;

  if (platform === "windows") {
    return <WindowsCaptionButtons {...props} />;
  }

  return (
    // biome-ignore lint/a11y/useSemanticElements: a fieldset draws a border and a legend; this is a row of buttons.
    <div role="group" aria-label="Window controls" className={cx("flex shrink-0 items-center gap-1", className)}>
      <IconButton label="Minimize" icon={Minus} onClick={() => onWindow({ kind: "minimize" })} />
      <IconButton label={toggleLabel} icon={ToggleIcon} onClick={() => onWindow({ kind: "toggleMaximize" })} />
      <IconButton label="Close" icon={X} onClick={() => onWindow({ kind: "close" })} />
    </div>
  );
}
