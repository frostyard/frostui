import { Input as InputPrimitive } from "@base-ui/react/input";
import { type ComponentPropsWithRef, useRef, useState } from "react";
import { Button } from "./Button.js";
import { classes } from "./form-classes.js";

export type SearchFieldProps = Omit<
  ComponentPropsWithRef<"input">,
  "type" | "value" | "defaultValue" | "onChange" | "children"
> & {
  value?: string;
  defaultValue?: string;
  onValueChange?: (value: string) => void;
  clearLabel?: string;
};

export function SearchField({
  value,
  defaultValue = "",
  onValueChange,
  clearLabel = "Clear search",
  className,
  disabled,
  readOnly,
  ref,
  ...props
}: SearchFieldProps) {
  const input = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState(defaultValue);
  const query = value ?? draft;

  function updateQuery(next: string) {
    if (value === undefined) setDraft(next);
    onValueChange?.(next);
  }

  return (
    <div
      data-slot="search-field"
      className={classes(
        `group/search flex w-full min-w-0 items-center rounded-ui-control border border-ui-field bg-ui-background text-ui-foreground
        has-[input:focus-visible]:outline-solid has-[input:focus-visible]:outline-ui-ring
        has-[input[aria-invalid=true]]:border-ui-destructive has-[input:disabled]:opacity-50`,
        className,
      )}
    >
      <InputPrimitive
        {...props}
        ref={input}
        render={<input ref={ref} />}
        data-slot="search-input"
        type="search"
        value={query}
        disabled={disabled}
        readOnly={readOnly}
        onValueChange={updateQuery}
        className="h-ui-control-h min-w-0 flex-1 px-ui-pad-x text-sidebar-row outline-none placeholder:text-ui-muted [&::-webkit-search-cancel-button]:hidden"
      />
      {query !== "" && !readOnly && !disabled && (
        <div
          data-slot="input-group-addon"
          className="shrink-0 px-[calc(var(--ui-pad-x)/2)] group-has-[input:disabled]/search:hidden"
        >
          <Button
            variant="icon"
            aria-label={clearLabel}
            onMouseDown={(event) => event.preventDefault()}
            onClick={() => {
              if (!input.current || input.current.matches(":disabled")) return;
              input.current.focus();
              updateQuery("");
            }}
          >
            <span aria-hidden="true">×</span>
          </Button>
        </div>
      )}
    </div>
  );
}
