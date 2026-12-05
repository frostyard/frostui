import { Combobox as ComboboxPrimitive } from "@base-ui/react/combobox";
import { type RefObject, useMemo, useRef } from "react";
import type { Choice } from "./Choices.js";
import { classes, fieldFocus } from "./form-classes.js";
import { useControlsPortalContainer } from "./portal.js";

export type ComboboxProps = Pick<
  ComboboxPrimitive.Root.Props<string, false, Choice>,
  "disabled" | "name" | "form" | "required" | "open" | "onOpenChange" | "onValueChange"
> & {
  options: readonly Choice[];
  value: string | null;
  label: string;
  id?: string;
  placeholder?: string;
  emptyText?: string;
  className?: string;
  fallbackFocus?: RefObject<HTMLElement | null>;
};

export function Combobox({
  options,
  label,
  id,
  placeholder,
  emptyText = "No options match",
  className,
  fallbackFocus,
  disabled,
  value,
  onValueChange,
  ...props
}: ComboboxProps) {
  const portal = useControlsPortalContainer();
  const input = useRef<HTMLInputElement>(null);
  const { contains } = ComboboxPrimitive.useFilter();
  const items = useMemo(
    () =>
      ComboboxPrimitive.createItems(options, {
        getValue: (option) => option.value,
        getLabel: (option) => option.label,
      }),
    [options],
  );
  return (
    <ComboboxPrimitive.Root<string, false, Choice>
      {...props}
      disabled={disabled}
      items={items}
      // WebKitGTK's default C locale can compare uppercase and lowercase as distinct.
      filter={(option, query) => contains(option.label.toLocaleLowerCase(), query.toLocaleLowerCase())}
      value={options.some((option) => option.value === value) ? value : null}
      onValueChange={onValueChange}
      autoHighlight
    >
      <div
        data-slot="combobox-field"
        className={classes(
          "flex min-w-0 items-center rounded-ui-control border border-ui-field bg-ui-background text-ui-foreground has-[input:focus-visible]:outline-solid has-[input:focus-visible]:outline-ui-ring has-[input:disabled]:opacity-50",
          className,
        )}
      >
        <ComboboxPrimitive.Input
          ref={input}
          id={id}
          aria-label={label}
          placeholder={placeholder}
          data-slot="combobox-input"
          className="h-ui-control-h min-w-0 flex-1 bg-transparent px-ui-pad-x text-sidebar-row outline-none placeholder:text-ui-muted"
        />
        <ComboboxPrimitive.Trigger
          aria-label={`Show ${label} options`}
          data-slot="combobox-trigger"
          className={`h-ui-control-h shrink-0 rounded-ui-control px-ui-pad-x ${fieldFocus}`}
        >
          <span aria-hidden="true">▾</span>
        </ComboboxPrimitive.Trigger>
      </div>
      {portal && (
        <ComboboxPrimitive.Portal container={portal}>
          <ComboboxPrimitive.Positioner align="start" sideOffset={4} className="isolate z-50">
            <ComboboxPrimitive.Popup
              data-slot="combobox-content"
              finalFocus={(interaction) => {
                if (!input.current?.isConnected) return fallbackFocus?.current;
                return interaction === "keyboard" ? input.current : false;
              }}
              className="flex max-h-(--available-height) w-(--anchor-width) max-w-(--available-width) flex-col overflow-hidden rounded-ui-control border border-ui-field bg-ui-background text-ui-foreground shadow-popover"
            >
              <ComboboxPrimitive.Empty className="flex min-h-ui-control-h items-center px-ui-pad-x text-sidebar-row text-ui-muted empty:hidden">
                {emptyText}
              </ComboboxPrimitive.Empty>
              <ComboboxPrimitive.List aria-label={label} className="overflow-y-auto overscroll-contain">
                {(option: Choice) => (
                  <ComboboxPrimitive.Item
                    key={option.value}
                    value={option.value}
                    disabled={option.disabled}
                    data-slot="combobox-item"
                    className="flex min-h-ui-control-h cursor-default items-center justify-between gap-ui-pad-x px-ui-pad-x text-sidebar-row select-none outline-none data-highlighted:bg-ui-hover data-disabled:opacity-50"
                  >
                    {option.label}
                    <ComboboxPrimitive.ItemIndicator aria-hidden="true">✓</ComboboxPrimitive.ItemIndicator>
                  </ComboboxPrimitive.Item>
                )}
              </ComboboxPrimitive.List>
            </ComboboxPrimitive.Popup>
          </ComboboxPrimitive.Positioner>
        </ComboboxPrimitive.Portal>
      )}
    </ComboboxPrimitive.Root>
  );
}
