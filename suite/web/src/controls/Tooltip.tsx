import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import { cloneElement, type ReactElement, type RefObject, useCallback, useId, useState } from "react";
import { useControlsPortalContainer } from "./portal.js";

export type TooltipProps = Pick<TooltipPrimitive.Root.Props, "disabled" | "open" | "onOpenChange"> & {
  /** A focusable element that forwards the primitive's props and ref. */
  trigger: ReactElement<{ "aria-describedby"?: string | undefined }>;
  /** Supplementary text. The trigger supplies its own accessible name. */
  content: string;
  /** Hover delay in milliseconds. Keyboard focus opens immediately. */
  delay?: number;
  fallbackFocus?: RefObject<HTMLElement | null>;
};

export function Tooltip({ trigger, content, delay = 0, fallbackFocus, open, onOpenChange, disabled }: TooltipProps) {
  const portal = useControlsPortalContainer();
  const contentId = useId();
  const [internalOpen, setInternalOpen] = useState(false);
  const visible = open ?? internalOpen;
  const describedBy = [trigger.props["aria-describedby"], portal && visible ? contentId : null]
    .filter(Boolean)
    .join(" ");
  const restoreOnRemoval = useCallback(
    (node: HTMLElement | null) => {
      if (!node || !fallbackFocus) return;
      return () => {
        const doc = node.ownerDocument;
        if (doc.activeElement !== node) return;
        // Ref cleanup runs before DOM removal. Honor focus that already moved.
        queueMicrotask(() => {
          if (!node.isConnected && doc.activeElement === doc.body && fallbackFocus.current?.isConnected) {
            fallbackFocus.current.focus();
          }
        });
      };
    },
    [fallbackFocus],
  );

  return (
    <TooltipPrimitive.Root
      disabled={disabled}
      open={visible}
      onOpenChange={(next, details) => {
        onOpenChange?.(next, details);
        if (!details.isCanceled && open === undefined) setInternalOpen(next);
      }}
    >
      <TooltipPrimitive.Trigger
        ref={restoreOnRemoval}
        render={cloneElement(trigger, { "aria-describedby": describedBy || undefined })}
        delay={delay}
      />
      {portal && (
        <TooltipPrimitive.Portal container={portal}>
          <TooltipPrimitive.Positioner side="top" sideOffset={4} className="isolate z-50">
            <TooltipPrimitive.Popup
              id={contentId}
              role="tooltip"
              data-slot="tooltip-content"
              className="max-w-(--available-width) rounded-ui-control bg-ui-foreground px-ui-pad-x py-ui-pad-x text-sidebar-row text-ui-background shadow-popover"
            >
              {content}
            </TooltipPrimitive.Popup>
          </TooltipPrimitive.Positioner>
        </TooltipPrimitive.Portal>
      )}
    </TooltipPrimitive.Root>
  );
}
