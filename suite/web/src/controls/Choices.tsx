import { Checkbox as CheckboxPrimitive } from "@base-ui/react/checkbox";
import { Radio as RadioPrimitive } from "@base-ui/react/radio";
import { RadioGroup as RadioGroupPrimitive } from "@base-ui/react/radio-group";
import { Switch as SwitchPrimitive } from "@base-ui/react/switch";
import { type ComponentPropsWithRef, useId } from "react";
import { choiceSurface, classes } from "./form-classes.js";

type CheckboxProps = Omit<ComponentPropsWithRef<typeof CheckboxPrimitive.Root>, "className" | "render" | "children"> & {
  className?: string;
};
type SwitchProps = Omit<ComponentPropsWithRef<typeof SwitchPrimitive.Root>, "className" | "render" | "children"> & {
  className?: string;
};

export interface Choice {
  value: string;
  label: string;
  disabled?: boolean;
}

export function Checkbox({ className, indeterminate, ...props }: CheckboxProps) {
  return (
    <CheckboxPrimitive.Root
      {...props}
      indeterminate={indeterminate}
      data-slot="checkbox"
      className={classes(
        `size-ui-control-h rounded-ui-control data-indeterminate:border-ui-primary
        data-indeterminate:bg-ui-primary data-indeterminate:text-ui-primary-foreground ${choiceSurface}`,
        className,
      )}
    >
      <CheckboxPrimitive.Indicator aria-hidden="true">{indeterminate ? "−" : "✓"}</CheckboxPrimitive.Indicator>
    </CheckboxPrimitive.Root>
  );
}

export function Switch({ className, ...props }: SwitchProps) {
  return (
    <SwitchPrimitive.Root
      {...props}
      data-slot="switch"
      className={classes(`h-ui-control-h w-ui-row-h grid-cols-2 rounded-full ${choiceSurface}`, className)}
    >
      <SwitchPrimitive.Thumb
        data-slot="switch-thumb"
        className="pointer-events-none col-start-1 row-start-1 size-ui-pad-x rounded-full bg-current data-checked:col-start-2"
      />
    </SwitchPrimitive.Root>
  );
}

export type RadioGroupProps = Omit<
  RadioGroupPrimitive.Props<string>,
  "children" | "className" | "render" | "defaultValue"
> & {
  value: string;
  options: readonly Choice[];
  className?: string;
};

export function RadioGroup({ className, options, ...props }: RadioGroupProps) {
  const groupId = useId();
  return (
    <RadioGroupPrimitive
      {...props}
      data-slot="radio-group"
      className={classes("flex flex-wrap gap-ui-pad-x", className)}
    >
      {options.map(({ value, label, disabled }, index) => (
        <div key={value} className="inline-flex items-center gap-ui-pad-x">
          <RadioPrimitive.Root
            id={`${groupId}-${index}`}
            aria-labelledby={`${groupId}-${index}-label`}
            value={value}
            disabled={disabled}
            data-slot="radio-item"
            className={`size-ui-control-h rounded-full ${choiceSurface}`}
          >
            <RadioPrimitive.Indicator aria-hidden="true" className="size-ui-pad-x rounded-full bg-current" />
          </RadioPrimitive.Root>
          <label id={`${groupId}-${index}-label`} htmlFor={`${groupId}-${index}`}>
            {label}
          </label>
        </div>
      ))}
    </RadioGroupPrimitive>
  );
}
