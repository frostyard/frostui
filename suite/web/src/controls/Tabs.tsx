import { Tabs as TabsPrimitive } from "@base-ui/react/tabs";
import type { ComponentPropsWithRef, ReactNode } from "react";
import { classes, fieldFocus } from "./form-classes.js";

export interface Tab {
  value: string;
  label: ReactNode;
  content: ReactNode;
  disabled?: boolean;
}

export type TabsProps = Omit<
  ComponentPropsWithRef<typeof TabsPrimitive.Root>,
  "children" | "className" | "render" | "value" | "defaultValue" | "onValueChange" | "aria-label" | "aria-labelledby"
> & {
  tabs: readonly Tab[];
  value?: string | null;
  defaultValue?: string | null;
  onValueChange?: (value: string | null, details: TabsPrimitive.Root.ChangeEventDetails) => void;
  className?: string;
  "aria-label"?: string;
  "aria-labelledby"?: string;
};

export function Tabs({ tabs, className, "aria-label": label, "aria-labelledby": labelledBy, ...props }: TabsProps) {
  return (
    <TabsPrimitive.Root
      {...props}
      data-slot="tabs"
      className={classes("flex gap-ui-pad-x data-[orientation=horizontal]:flex-col", className)}
    >
      <TabsPrimitive.List
        activateOnFocus
        aria-label={label}
        aria-labelledby={labelledBy}
        data-slot="tabs-list"
        className="inline-flex w-fit shrink-0 gap-[calc(var(--ui-pad-x)/2)] self-start rounded-ui-control border border-ui-border bg-ui-hover p-[calc(var(--ui-pad-x)/2)] data-[orientation=vertical]:flex-col"
      >
        {tabs.map(({ value, label, disabled }) => (
          <TabsPrimitive.Tab
            key={value}
            value={value}
            disabled={disabled}
            data-slot="tab"
            className={`h-ui-control-h rounded-ui-control px-ui-pad-x text-sidebar-row text-ui-foreground
              data-active:bg-ui-primary data-active:text-ui-primary-foreground data-disabled:opacity-50 ${fieldFocus}`}
          >
            {label}
          </TabsPrimitive.Tab>
        ))}
      </TabsPrimitive.List>
      {tabs.map(({ value, content }) => (
        <TabsPrimitive.Panel key={value} value={value} data-slot="tab-panel" className={`min-w-0 ${fieldFocus}`}>
          {content}
        </TabsPrimitive.Panel>
      ))}
    </TabsPrimitive.Root>
  );
}
