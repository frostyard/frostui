import { Button as ButtonPrimitive } from "@base-ui/react/button";
import type { ComponentPropsWithRef, ReactNode } from "react";
import { useId } from "react";
import { Switch } from "./Choices.js";
import { classes, fieldFocus } from "./form-classes.js";

const tightGap = "gap-[calc(var(--ui-pad-x)/2)]";

export interface SwitchRowProps
  extends Omit<
    ComponentPropsWithRef<typeof Switch>,
    "className" | "children" | "aria-labelledby" | "aria-describedby"
  > {
  /** The switch's visible name, also its accessible name. */
  label: ReactNode;
  description?: ReactNode;
  className?: string;
}

/**
 * A labelled row for a mode that is on or off. The switch keeps its `switch`
 * role and takes the row's visible label as its accessible name.
 */
export function SwitchRow({ label, description, className, ...props }: SwitchRowProps) {
  const labelId = useId();
  const descriptionId = useId();
  return (
    <div
      data-slot="switch-row"
      className={classes(
        "flex min-w-0 items-center justify-between gap-ui-pad-x border-t border-ui-border py-ui-pad-x first:border-t-0",
        className,
      )}
    >
      <div className={classes("grid min-w-0", tightGap)}>
        <span id={labelId} data-slot="switch-row-label" className="font-semibold text-ui-foreground">
          {label}
        </span>
        {description != null && (
          <span id={descriptionId} data-slot="switch-row-description" className="text-list-preview text-ui-muted">
            {description}
          </span>
        )}
      </div>
      <Switch
        {...props}
        aria-labelledby={labelId}
        aria-describedby={description != null ? descriptionId : undefined}
        className="shrink-0"
      />
    </div>
  );
}

export interface CommandRowProps extends Omit<ComponentPropsWithRef<"button">, "className" | "children"> {
  label: ReactNode;
  description?: ReactNode;
  /** A formatted shortcut, shown as a decorative hint. */
  shortcut?: ReactNode;
  className?: string;
}

/**
 * A full-width action row with a native button root, so Enter and Space run
 * the command and a disabled row leaves the tab order.
 */
export function CommandRow({ label, description, shortcut, className, type = "button", ...props }: CommandRowProps) {
  return (
    <ButtonPrimitive
      {...props}
      nativeButton
      focusableWhenDisabled={false}
      data-slot="command-row"
      type={type}
      className={classes(
        `flex w-full min-w-0 items-center justify-between gap-ui-pad-x rounded-ui-control border border-transparent
        px-ui-pad-x py-ui-pad-x text-start text-sidebar-row text-ui-foreground enabled:hover:bg-ui-hover
        disabled:pointer-events-none disabled:opacity-50 ${fieldFocus}`,
        className,
      )}
    >
      <span className={classes("grid min-w-0", tightGap)}>
        <span data-slot="command-row-label" className="font-semibold">
          {label}
        </span>
        {description != null && (
          <span data-slot="command-row-description" className="text-list-preview text-ui-muted">
            {description}
          </span>
        )}
      </span>
      {shortcut != null && (
        <span
          aria-hidden="true"
          data-slot="command-row-shortcut"
          className="shrink-0 rounded-ui-menu-row border border-ui-border px-ui-pad-x text-list-preview text-ui-muted"
        >
          {shortcut}
        </span>
      )}
    </ButtonPrimitive>
  );
}
