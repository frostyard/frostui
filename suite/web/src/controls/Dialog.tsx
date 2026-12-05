import { Dialog as DialogPrimitive } from "@base-ui/react/dialog";
import { Button } from "./Button.js";
import { classes } from "./form-classes.js";
import { type ModalContentProps, modalBackdrop, modalSurface, useModalFocus } from "./modal.js";
import { useControlsPortalContainer } from "./portal.js";

export type DialogProps = ModalContentProps &
  Pick<DialogPrimitive.Root.Props, "open" | "defaultOpen" | "onOpenChange" | "disablePointerDismissal" | "actionsRef">;

export function Dialog(props: DialogProps) {
  return (
    <DialogSurface
      {...props}
      placement="fixed top-1/2 left-1/2 max-h-full w-3/4 -translate-x-1/2 -translate-y-1/2 rounded-ui-control sm:w-1/2"
    />
  );
}

export function DialogSurface({
  trigger,
  title,
  description,
  children,
  initialFocus,
  fallbackFocus,
  closeLabel = "Close",
  placement,
  ...root
}: DialogProps & { placement: string }) {
  const container = useControlsPortalContainer();
  const { triggerRef, finalFocus } = useModalFocus(fallbackFocus);
  return (
    <DialogPrimitive.Root {...root}>
      {trigger && <DialogPrimitive.Trigger ref={triggerRef} render={trigger} />}
      {container && (
        <DialogPrimitive.Portal container={container}>
          <DialogPrimitive.Backdrop
            // Nested dialogs need their own backdrop above the parent popup.
            forceRender
            className={modalBackdrop}
            // Keep focus inside on a backdrop press, including when dismissal is disabled.
            onMouseDown={(event) => event.preventDefault()}
          />
          <DialogPrimitive.Popup
            aria-modal="true"
            className={classes(modalSurface, placement)}
            initialFocus={initialFocus}
            finalFocus={finalFocus}
          >
            <DialogPrimitive.Title className="font-semibold">{title}</DialogPrimitive.Title>
            {description && (
              <DialogPrimitive.Description className="text-ui-muted">{description}</DialogPrimitive.Description>
            )}
            {children}
            <DialogPrimitive.Close render={<Button variant="quiet" className="self-start" />}>
              {closeLabel}
            </DialogPrimitive.Close>
          </DialogPrimitive.Popup>
        </DialogPrimitive.Portal>
      )}
    </DialogPrimitive.Root>
  );
}
