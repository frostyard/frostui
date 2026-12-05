import { Toggle as TogglePrimitive } from "@base-ui/react/toggle";
import { ToggleGroup as ToggleGroupPrimitive } from "@base-ui/react/toggle-group";
import type { Ref } from "react";
import type { Choice } from "./Choices.js";
import { classes, fieldFocus } from "./form-classes.js";

export type ToggleGroupProps = Omit<ToggleGroupPrimitive.Props, "children" | "className" | "render"> & {
  options: readonly Choice[];
  className?: string;
  ref?: Ref<HTMLDivElement>;
};

export function ToggleGroup({ options, className, ...props }: ToggleGroupProps) {
  return (
    <ToggleGroupPrimitive
      {...props}
      data-slot="toggle-group"
      className={classes(
        "flex w-fit flex-wrap gap-[calc(var(--ui-pad-x)/2)] data-[orientation=vertical]:flex-col",
        className,
      )}
    >
      {options.map(({ value, label, disabled }) => (
        <TogglePrimitive
          key={value}
          value={value}
          disabled={disabled}
          data-slot="toggle-group-item"
          className={`h-ui-control-h rounded-ui-control border border-ui-field bg-ui-background px-ui-pad-x text-sidebar-row
            text-ui-foreground enabled:hover:bg-ui-hover data-pressed:border-transparent data-pressed:bg-ui-primary
            data-pressed:text-ui-primary-foreground data-pressed:hover:bg-ui-primary/90 data-disabled:opacity-50 ${fieldFocus}`}
        >
          {label}
        </TogglePrimitive>
      ))}
    </ToggleGroupPrimitive>
  );
}
