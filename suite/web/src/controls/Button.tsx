import { Button as ButtonPrimitive } from "@base-ui/react/button";
import type { ComponentPropsWithRef } from "react";

const quietClasses = "border-transparent bg-transparent text-ui-foreground enabled:hover:bg-ui-hover";

const variantClasses = {
  default: "border-ui-border bg-ui-background text-ui-foreground enabled:hover:bg-ui-hover",
  primary: "border-transparent bg-ui-primary text-ui-primary-foreground enabled:hover:bg-ui-primary/90",
  quiet: quietClasses,
  danger: "border-transparent bg-ui-destructive text-ui-destructive-foreground enabled:hover:bg-ui-destructive/90",
  icon: `size-ui-control-h ${quietClasses}`,
} as const;

type Variant = keyof typeof variantClasses;
// `string` also admits "", so the type cannot guarantee the nonempty name the
// control needs. Callers must check their label at run time or in development.
type IconName = { "aria-label": string } | { "aria-labelledby": string };

export type ButtonProps = ComponentPropsWithRef<"button"> &
  ({ variant?: Exclude<Variant, "icon"> } | ({ variant: "icon" } & IconName));

/**
 * A native action button. Icon-only buttons need a nonempty `aria-label` that
 * describes the action, or `aria-labelledby` pointing to visible text. The
 * `string` type admits an empty value, so the caller supplies and checks it.
 */
export function Button({ className, type = "button", variant = "default", ...props }: ButtonProps) {
  return (
    <ButtonPrimitive
      {...props}
      data-slot="button"
      nativeButton
      focusableWhenDisabled={false}
      type={type}
      className={[
        "inline-flex shrink-0 items-center justify-center gap-ui-pad-x whitespace-nowrap rounded-ui-control border text-sidebar-row select-none",
        "focus-visible:[outline-width:var(--focus-ring-width)] focus-visible:outline-solid focus-visible:outline-ui-ring focus-visible:[outline-offset:var(--focus-ring-offset)] disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
        variant === "icon" ? "" : "h-ui-control-h px-ui-pad-x",
        variantClasses[variant],
        className,
      ]
        .filter(Boolean)
        .join(" ")}
    />
  );
}
