import { useId } from "react";
import { Button } from "./Button.js";

export interface AlertProps {
  /** Leave empty until there is a message to announce. */
  message?: string;
  title?: string;
  variant?: "banner" | "inline";
  retry?: { label: string; run: () => void };
}

/** A banner or inline error with a persistent live region. */
export function Alert({ message, title, variant = "banner", retry }: AlertProps) {
  const id = useId();
  return (
    <div
      data-slot="alert"
      data-variant={variant}
      data-visible={message ? "" : undefined}
      className={
        variant === "banner"
          ? "data-visible:flex data-visible:items-start data-visible:gap-ui-pad-x data-visible:rounded-ui-control data-visible:border data-visible:border-ui-border data-visible:bg-ui-background data-visible:p-ui-pad-x"
          : "data-visible:flex data-visible:flex-wrap data-visible:items-center data-visible:gap-ui-pad-x"
      }
    >
      <div
        role="alert"
        aria-atomic="true"
        className={variant === "inline" ? "text-ui-destructive" : "text-ui-foreground"}
      >
        {message && (
          <>
            {title && <div className="font-semibold">{title}</div>}
            <div id={id} className="text-list-preview">
              {message}
            </div>
            {retry && <span className="sr-only"> {retry.label}</span>}
          </>
        )}
      </div>
      {message && retry && (
        <Button aria-describedby={id} onClick={retry.run}>
          {retry.label}
        </Button>
      )}
    </div>
  );
}
