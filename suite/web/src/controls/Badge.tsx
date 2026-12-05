import type { ComponentPropsWithRef } from "react";
import { classes } from "./form-classes.js";

export type BadgeProps = ComponentPropsWithRef<"span">;

/** A passive pill, tag or count. */
export function Badge({ className, ...props }: BadgeProps) {
  return (
    <span
      {...props}
      data-slot="badge"
      className={classes(
        "inline-flex w-fit shrink-0 items-center whitespace-nowrap rounded-full bg-ui-badge px-ui-pad-x text-list-preview font-semibold text-ui-foreground",
        className,
      )}
    />
  );
}
