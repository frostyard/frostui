import { Field as FieldPrimitive } from "@base-ui/react/field";
import { Input as InputPrimitive } from "@base-ui/react/input";
import type { ComponentPropsWithRef } from "react";
import { classes, textEntry } from "./form-classes.js";

export function Input({ className, ...props }: ComponentPropsWithRef<"input">) {
  return <InputPrimitive {...props} data-slot="input" className={classes(`h-ui-control-h ${textEntry}`, className)} />;
}

export function TextArea({
  className,
  value,
  defaultValue,
  disabled,
  name,
  id,
  "aria-describedby": describedBy,
  ...props
}: ComponentPropsWithRef<"textarea">) {
  return (
    <FieldPrimitive.Control
      render={<textarea {...props} rows={props.rows ?? 2} />}
      id={id}
      aria-describedby={describedBy}
      name={name}
      value={value}
      defaultValue={defaultValue}
      disabled={disabled}
      data-slot="textarea"
      className={classes(`min-h-ui-row-h resize-y ${textEntry}`, className)}
    />
  );
}
