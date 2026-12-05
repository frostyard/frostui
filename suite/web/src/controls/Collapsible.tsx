import { Collapsible as CollapsiblePrimitive } from "@base-ui/react/collapsible";
import type { ReactNode } from "react";
import { classes, fieldFocus } from "./form-classes.js";

const tightGap = "gap-[calc(var(--ui-pad-x)/2)]";

export interface CollapsibleProps {
  /** The trigger's visible text. */
  label: ReactNode;
  description?: ReactNode;
  children: ReactNode;
  open?: boolean;
  defaultOpen?: boolean;
  onOpenChange?: (open: boolean, details: CollapsiblePrimitive.Root.ChangeEventDetails) => void;
  disabled?: boolean;
  className?: string;
}

/**
 * A disclosure with a native button trigger. Enter and Space toggle it, the
 * trigger exposes `aria-expanded` and controls its panel, and the closed
 * panel stays mounted but hidden.
 */
export function Collapsible({ label, description, children, className, ...props }: CollapsibleProps) {
  return (
    <CollapsiblePrimitive.Root
      {...props}
      data-slot="collapsible"
      className={classes("min-w-0 rounded-ui-control border border-ui-border bg-ui-background", className)}
    >
      <CollapsiblePrimitive.Trigger
        data-slot="collapsible-trigger"
        className={`group flex w-full min-w-0 items-center justify-between gap-ui-pad-x px-ui-pad-x py-ui-pad-x
          text-start text-sidebar-row text-ui-foreground enabled:hover:bg-ui-hover disabled:pointer-events-none
          disabled:opacity-50 ${fieldFocus}`}
      >
        <span className={classes("grid min-w-0", tightGap)}>
          <span data-slot="collapsible-label" className="font-semibold">
            {label}
          </span>
          {description != null && (
            <span data-slot="collapsible-description" className="text-list-preview text-ui-muted">
              {description}
            </span>
          )}
        </span>
        <span
          aria-hidden="true"
          data-slot="collapsible-indicator"
          className="shrink-0 text-ui-muted motion-safe:transition-transform motion-reduce:transition-none group-data-[panel-open]:rotate-90"
        >
          ›
        </span>
      </CollapsiblePrimitive.Trigger>
      <CollapsiblePrimitive.Panel
        keepMounted
        data-slot="collapsible-panel"
        className="border-t border-ui-border px-ui-pad-x py-[calc(var(--ui-pad-x)/2)] text-sidebar-row text-ui-foreground"
      >
        {children}
      </CollapsiblePrimitive.Panel>
    </CollapsiblePrimitive.Root>
  );
}
