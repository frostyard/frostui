import { type ReactElement, type ReactNode, type RefObject, useRef } from "react";

export type ModalContentProps = {
  title: string;
  description?: string;
  children: ReactNode;
  /** Render a native button, forwarding its ref and props. */
  trigger?: ReactElement | undefined;
  /** A mounted focusable element to use if there is no connected trigger. */
  fallbackFocus?: RefObject<HTMLElement | null>;
  initialFocus?: RefObject<HTMLElement | null>;
  closeLabel?: string;
};

export function useModalFocus(fallback?: ModalContentProps["fallbackFocus"]) {
  const triggerRef = useRef<HTMLButtonElement>(null);
  return {
    triggerRef,
    finalFocus: () => {
      if (triggerRef.current?.isConnected) return triggerRef.current;
      return fallback?.current?.isConnected ? fallback.current : true;
    },
  };
}

export const modalBackdrop = "fixed inset-0 z-50 bg-ui-backdrop";
export const modalSurface =
  "z-50 flex min-w-0 flex-col gap-ui-pad-x overflow-auto border border-ui-border bg-ui-background p-ui-pad-x text-ui-foreground shadow-popover outline-none";
