import { cx } from "../react/cx.js";
import type { WindowControlsProps } from "../react/WindowControls.js";

// Shared with TitleBar so the controls entry does not load the optional icon
// package used by the standalone Linux WindowControls.
export function WindowsCaptionButtons({
  maximized,
  onWindow,
  className,
  order = ["minimize", "maximize", "close"],
}: Pick<WindowControlsProps, "maximized" | "onWindow" | "className"> & {
  order?: readonly ("minimize" | "maximize" | "close")[];
}) {
  const buttons = {
    minimize: { label: "Minimize", kind: "minimize", mark: "M3 8h10" },
    maximize: {
      label: maximized ? "Restore" : "Maximize",
      kind: "toggleMaximize",
      mark: maximized ? "M3 6h7v7H3z M6 6V3h7v7h-3" : "M3 3h10v10H3z",
    },
    close: { label: "Close", kind: "close", mark: "M3 3l10 10m0-10L3 13" },
  } as const;

  return (
    // biome-ignore lint/a11y/useSemanticElements: A fieldset draws its own border and legend.
    <div
      role="group"
      aria-label="Window controls"
      dir="ltr"
      className={cx("flex h-full max-w-full shrink-0 items-stretch justify-end overflow-hidden", className)}
    >
      {order.map((name) => {
        const { label, kind, mark } = buttons[name];
        return (
          <button
            key={name}
            type="button"
            aria-label={label}
            title={label}
            data-window-button={name}
            onClick={() => onWindow({ kind })}
            className={cx(
              "flex h-full w-[46px] max-w-full shrink-0 items-center justify-center rounded-none text-secondary",
              name === "close" ? "hover:bg-[#c42b1c] hover:text-white" : "hover:bg-selection-inactive",
            )}
          >
            <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
              <path d={mark} fill="none" stroke="currentColor" />
            </svg>
          </button>
        );
      })}
    </div>
  );
}
