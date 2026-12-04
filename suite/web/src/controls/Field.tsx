import { Field as FieldPrimitive } from "@base-ui/react/field";
import { createContext, type ReactNode } from "react";

export const FieldContext = createContext(false);

export interface FieldProps {
  label: ReactNode;
  description?: ReactNode;
  error?: string;
  invalid?: boolean;
  disabled?: boolean;
  /** Use group semantics for a RadioGroup. */
  group?: boolean;
  children: ReactNode;
}

export function Field({
  label,
  description,
  error,
  invalid = Boolean(error),
  disabled,
  group = false,
  children,
}: FieldProps) {
  return (
    <FieldPrimitive.Root data-slot="field" invalid={invalid} disabled={disabled} className="grid justify-items-start">
      <FieldPrimitive.Label
        nativeLabel={!group}
        render={group ? <span /> : undefined}
        data-slot="field-label"
        className="select-none font-semibold text-ui-foreground"
      >
        {label}
      </FieldPrimitive.Label>
      <FieldContext.Provider value={true}>{children}</FieldContext.Provider>
      {description != null && (
        <FieldPrimitive.Description data-slot="field-description" className="text-list-preview text-ui-muted">
          {description}
        </FieldPrimitive.Description>
      )}
      <div aria-live="polite" aria-atomic="true">
        {invalid && error && (
          <FieldPrimitive.Error match data-slot="field-error" className="text-list-preview text-ui-destructive">
            {error}
          </FieldPrimitive.Error>
        )}
      </div>
    </FieldPrimitive.Root>
  );
}
