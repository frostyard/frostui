import { Select as SelectPrimitive } from "@base-ui/react/select";
import { type RefObject, useId, useRef } from "react";
import type { Choice } from "./Choices.js";
import { classes, fieldSurface } from "./form-classes.js";
import { useControlsPortalContainer } from "./portal.js";

export type SelectProps = Pick<
  SelectPrimitive.Root.Props<string>,
  "disabled" | "name" | "form" | "required" | "open" | "onOpenChange" | "onValueChange"
> &
  Pick<SelectPrimitive.Trigger.Props, "id" | "aria-label" | "aria-labelledby" | "aria-describedby"> & {
    value: string | null;
    options: readonly Choice[];
    placeholder?: string;
    className?: string;
    /** A mounted, focusable alternative when this Select is removed while open. */
    fallbackFocus?: RefObject<HTMLElement | null>;
  };

export function Select({
  options,
  className,
  placeholder,
  fallbackFocus,
  id,
  "aria-label": label,
  "aria-labelledby": labelledBy,
  "aria-describedby": describedBy,
  value,
  onOpenChange,
  ...props
}: SelectProps) {
  const portal = useControlsPortalContainer();
  const trigger = useRef<HTMLButtonElement>(null);
  const activatingWithKey = useRef(false);
  const keyboardSelection = useRef(false);
  const generatedId = useId();
  const triggerId = id ?? generatedId;
  if (value === "" || options.some((option) => option.value === "")) {
    throw new Error("Select option values must be nonempty. Use null for no selection.");
  }
  return (
    <SelectPrimitive.Root
      {...props}
      value={value}
      items={options}
      modal={false}
      onOpenChange={(open, details) => {
        keyboardSelection.current = !open && details.reason === "item-press" && activatingWithKey.current;
        activatingWithKey.current = false;
        onOpenChange?.(open, details);
        if (details.isCanceled) keyboardSelection.current = false;
      }}
    >
      <SelectPrimitive.Trigger
        ref={trigger}
        id={triggerId}
        aria-label={label}
        aria-labelledby={labelledBy}
        aria-describedby={describedBy}
        data-slot="select-trigger"
        className={classes(
          `flex h-ui-control-h w-full items-center justify-between gap-ui-pad-x px-ui-pad-x text-sidebar-row ${fieldSurface}`,
          className,
        )}
      >
        <SelectPrimitive.Value placeholder={placeholder} className="min-w-0 truncate data-placeholder:text-ui-muted" />
        <SelectPrimitive.Icon aria-hidden="true">▾</SelectPrimitive.Icon>
      </SelectPrimitive.Trigger>
      {portal && (
        <SelectPrimitive.Portal container={portal}>
          <SelectPrimitive.Positioner align="start" alignItemWithTrigger={false} className="isolate z-50">
            <SelectPrimitive.Popup
              data-slot="select-content"
              onKeyDownCapture={(event) => {
                // Base UI turns the activation into an item click. WebKit can
                // run microtasks between the capture and bubble listeners.
                activatingWithKey.current = event.key === "Enter" || event.key === " ";
              }}
              onKeyUpCapture={() => {
                activatingWithKey.current = false;
              }}
              onPointerDownCapture={() => {
                activatingWithKey.current = false;
              }}
              finalFocus={(interaction) => {
                const keyboardClose = interaction === "keyboard" || keyboardSelection.current;
                keyboardSelection.current = false;
                if (!trigger.current?.isConnected) return fallbackFocus?.current ?? true;
                return keyboardClose ? trigger.current : true;
              }}
              className="max-h-(--available-height) w-(--anchor-width) overflow-y-auto rounded-ui-control border border-ui-field bg-ui-background text-ui-foreground shadow-popover"
            >
              <SelectPrimitive.List aria-label={label} aria-labelledby={labelledBy ?? triggerId}>
                {options.map(({ value, label, disabled }) => (
                  <SelectPrimitive.Item
                    key={value}
                    value={value}
                    disabled={disabled}
                    data-slot="select-item"
                    className="flex min-h-ui-control-h cursor-default items-center justify-between gap-ui-pad-x px-ui-pad-x text-sidebar-row select-none outline-none data-highlighted:bg-ui-hover data-disabled:opacity-50"
                  >
                    <SelectPrimitive.ItemText>{label}</SelectPrimitive.ItemText>
                    <SelectPrimitive.ItemIndicator aria-hidden="true">✓</SelectPrimitive.ItemIndicator>
                  </SelectPrimitive.Item>
                ))}
              </SelectPrimitive.List>
            </SelectPrimitive.Popup>
          </SelectPrimitive.Positioner>
        </SelectPrimitive.Portal>
      )}
    </SelectPrimitive.Root>
  );
}
