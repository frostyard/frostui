import { Drawer as DrawerPrimitive } from "@base-ui/react/drawer";
import { Button } from "./Button.js";
import { type ModalContentProps, modalBackdrop, modalSurface, useModalFocus } from "./modal.js";
import { useControlsPortalContainer } from "./portal.js";

export type DrawerProps = ModalContentProps &
  Pick<DrawerPrimitive.Root.Props, "open" | "defaultOpen" | "onOpenChange" | "disablePointerDismissal">;

/** A bottom modal with a downward swipe dismissal. */
export function Drawer({
  trigger,
  title,
  description,
  children,
  initialFocus,
  fallbackFocus,
  closeLabel = "Close",
  ...root
}: DrawerProps) {
  const container = useControlsPortalContainer();
  const { triggerRef, finalFocus } = useModalFocus(fallbackFocus);
  return (
    <DrawerPrimitive.Root {...root} swipeDirection="down">
      {trigger && <DrawerPrimitive.Trigger ref={triggerRef} render={trigger} />}
      {container && (
        <DrawerPrimitive.Portal container={container}>
          <DrawerPrimitive.Backdrop
            // Nested drawers need their own backdrop above the parent popup.
            forceRender
            className={modalBackdrop}
            onMouseDown={(event) => event.preventDefault()}
          />
          <DrawerPrimitive.Viewport className="pointer-events-none fixed inset-0 z-50">
            <DrawerPrimitive.Popup
              aria-modal="true"
              className={`${modalSurface} pointer-events-auto fixed inset-x-0 bottom-0 max-h-3/4 rounded-t-ui-control data-starting-style:translate-y-full data-ending-style:translate-y-full motion-safe:transition-transform motion-reduce:transition-none data-swiping:transition-none`}
              initialFocus={initialFocus}
              finalFocus={finalFocus}
            >
              <div
                data-slot="drawer-grip"
                aria-hidden="true"
                className="flex h-ui-pad-x shrink-0 touch-none items-center justify-center"
              >
                <span className="w-ui-row-h border-t border-ui-field" />
              </div>
              <DrawerPrimitive.Content className="flex min-h-0 flex-col gap-ui-pad-x overflow-auto overscroll-contain">
                <DrawerPrimitive.Title className="font-semibold">{title}</DrawerPrimitive.Title>
                {description && (
                  <DrawerPrimitive.Description className="text-ui-muted">{description}</DrawerPrimitive.Description>
                )}
                {children}
                <DrawerPrimitive.Close render={<Button variant="quiet" className="self-start" />}>
                  {closeLabel}
                </DrawerPrimitive.Close>
              </DrawerPrimitive.Content>
            </DrawerPrimitive.Popup>
          </DrawerPrimitive.Viewport>
        </DrawerPrimitive.Portal>
      )}
    </DrawerPrimitive.Root>
  );
}
