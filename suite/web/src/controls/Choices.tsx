import { Checkbox as CheckboxPrimitive } from "@base-ui/react/checkbox";
import { Field as FieldPrimitive } from "@base-ui/react/field";
import { Radio as RadioPrimitive } from "@base-ui/react/radio";
import { RadioGroup as RadioGroupPrimitive } from "@base-ui/react/radio-group";
import { Switch as SwitchPrimitive } from "@base-ui/react/switch";
import { type ComponentPropsWithRef, useContext, useId } from "react";
import { FieldContext } from "./Field.js";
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

export function RadioGroup({ className, options, value, ...props }: RadioGroupProps) {
  const insideField = useContext(FieldContext);
  const groupId = useId();
  // Base UI tracks arrow focus internally. Tab re-entry follows the caller’s value.
  const tabValue = (
    options.find((option) => !option.disabled && option.value === value) ?? options.find((option) => !option.disabled)
  )?.value;
  return (
    <RadioGroupPrimitive
      {...props}
      value={value}
      data-slot="radio-group"
      className={classes("flex flex-wrap gap-ui-pad-x", className)}
    >
      {options.map(({ value, label, disabled }, index) => {
        const id = `${groupId}-${index}`;
        const optionLabel = `${id}-label`;
        const radio = (
          <RadioPrimitive.Root
            key={value}
            {...(!insideField && { id, "aria-labelledby": optionLabel })}
            value={value}
            disabled={disabled}
            render={(item, state) => <span {...item} tabIndex={state.disabled || value !== tabValue ? -1 : 0} />}
            data-slot="radio-item"
            className={`size-ui-control-h rounded-full ${choiceSurface}`}
          >
            <RadioPrimitive.Indicator aria-hidden="true" className="size-ui-pad-x rounded-full bg-current" />
          </RadioPrimitive.Root>
        );
        return insideField ? (
          <FieldPrimitive.Item key={value} disabled={disabled}>
            <FieldPrimitive.Label className="flex items-center gap-ui-pad-x">
              {radio}
              {label}
            </FieldPrimitive.Label>
          </FieldPrimitive.Item>
        ) : (
          <div key={value} className="flex items-center gap-ui-pad-x">
            {radio}
            <label id={optionLabel} htmlFor={id}>
              {label}
            </label>
          </div>
        );
      })}
    </RadioGroupPrimitive>
  );
}
