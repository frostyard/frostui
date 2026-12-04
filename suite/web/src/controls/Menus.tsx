import { ContextMenu as ContextPrimitive } from "@base-ui/react/context-menu";
import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import { type ReactElement, type ReactNode, type RefObject, useCallback, useLayoutEffect, useRef } from "react";
import { classes } from "./form-classes.js";
import { useControlsPortalContainer } from "./portal.js";

export type MenuAction = {
  id: string;
  label: string;
  disabled?: boolean;
};

type BrowserMenu = {
  label: string;
  items: readonly MenuAction[];
  onSelect: (id: string) => void;
  fallbackFocus?: RefObject<HTMLElement | null>;
};

export type DropdownMenuProps = BrowserMenu &
  Pick<MenuPrimitive.Root.Props, "open" | "onOpenChange"> & {
    /** A native button or a component that forwards its button props and ref. */
    trigger?: ReactElement;
  };

export type ContextMenuProps = BrowserMenu &
  Pick<ContextPrimitive.Root.Props, "open" | "onOpenChange"> & {
    children: ReactNode;
    className?: string;
  };

function MenuContents({
  context = false,
  label,
  items,
  onSelect,
  finalFocus,
  popupRef,
}: BrowserMenu & {
  context?: boolean;
  popupRef?: RefObject<HTMLDivElement | null>;
  finalFocus: MenuPrimitive.Popup.Props["finalFocus"];
}) {
  const portal = useControlsPortalContainer();
  if (!portal) return null;
  // The pinned ContextMenu portal, popup and item are the same parts as Menu's.
  const Positioner = context ? ContextPrimitive.Positioner : MenuPrimitive.Positioner;
  return (
    <MenuPrimitive.Portal container={portal}>
      <Positioner align="start" side={context ? "right" : "bottom"} className="isolate z-50">
        <MenuPrimitive.Popup
          ref={popupRef}
          aria-label={label}
          data-slot={context ? "context-menu-content" : "dropdown-menu-content"}
          finalFocus={finalFocus}
          className="max-h-(--available-height) max-w-(--available-width) overflow-auto rounded-ui-control border border-ui-border bg-ui-background p-ui-pad-x text-ui-foreground shadow-popover outline-none"
        >
          {items.map((item) => (
            <MenuPrimitive.Item
              key={item.id}
              label={item.label}
              disabled={item.disabled}
              onClick={() => onSelect(item.id)}
              className="flex min-h-ui-row-h cursor-default items-center rounded-ui-menu-row px-ui-pad-x text-sidebar-row select-none outline-none data-highlighted:bg-ui-hover data-disabled:pointer-events-none data-disabled:opacity-50"
            >
              {item.label}
            </MenuPrimitive.Item>
          ))}
        </MenuPrimitive.Popup>
      </Positioner>
    </MenuPrimitive.Portal>
  );
}

/** A button opens an anchored browser menu of application actions. */
export function DropdownMenu({ trigger, open, onOpenChange, fallbackFocus, ...menu }: DropdownMenuProps) {
  const button = useRef<HTMLButtonElement>(null);
  return (
    <MenuPrimitive.Root open={open} onOpenChange={onOpenChange} modal={false}>
      {trigger && <MenuPrimitive.Trigger ref={button} render={trigger} />}
      <MenuContents
        {...menu}
        finalFocus={() => (button.current?.isConnected ? true : (fallbackFocus?.current ?? true))}
      />
    </MenuPrimitive.Root>
  );
}

/** A focusable region opens a browser menu at the pointer or its keyboard origin. */
export function ContextMenu({ children, className, open, onOpenChange, fallbackFocus, ...menu }: ContextMenuProps) {
  const region = useRef<HTMLDivElement>(null);
  const popup = useRef<HTMLDivElement>(null);
  const opener = useRef<{ element: HTMLElement | null } | null>(null);
  const captureOpener = useCallback(() => {
    const doc = region.current?.ownerDocument;
    const win = doc?.defaultView;
    const focused = doc?.activeElement;
    opener.current = {
      element: win && focused instanceof win.HTMLElement && focused !== doc.body ? focused : region.current,
    };
  }, []);

  // Prop-driven opens skip onOpenChange. Capture before Base UI's deferred initial focus.
  useLayoutEffect(() => {
    if (open) captureOpener();
  }, [open, captureOpener]);

  return (
    <ContextPrimitive.Root
      open={open}
      onOpenChange={(next, details) => {
        if (next && open === undefined) captureOpener();
        onOpenChange?.(next, details);
      }}
    >
      <ContextPrimitive.Trigger
        ref={region}
        aria-label={menu.label}
        aria-haspopup="menu"
        role="group"
        tabIndex={0}
        className={classes("focus-visible:outline-solid focus-visible:outline-ui-ring", className)}
        onKeyDown={(event) => {
          if (
            event.target !== event.currentTarget ||
            (event.key !== "ContextMenu" && !(event.shiftKey && event.key === "F10"))
          )
            return;
          const target = event.currentTarget;
          const win = target.ownerDocument.defaultView;
          if (!win) return;
          event.preventDefault();
          const { left, bottom } = target.getBoundingClientRect();
          target.dispatchEvent(
            new win.MouseEvent("contextmenu", {
              bubbles: true,
              cancelable: true,
              clientX: left,
              clientY: bottom,
              button: 2,
            }),
          );
        }}
      >
        {children}
      </ContextPrimitive.Trigger>
      <MenuContents
        {...menu}
        context
        popupRef={popup}
        finalFocus={() => {
          const session = opener.current;
          // Base UI resolves return focus during layout cleanup, before the popup ref detaches.
          queueMicrotask(() => {
            if (!popup.current && opener.current === session) opener.current = null;
          });
          return session?.element?.isConnected ? session.element : (fallbackFocus?.current ?? true);
        }}
      />
    </ContextPrimitive.Root>
  );
}
