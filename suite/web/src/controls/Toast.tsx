import { Toast as ToastPrimitive } from "@base-ui/react/toast";
import { createRef, type Ref, type RefObject, useImperativeHandle, useLayoutEffect, useRef, useState } from "react";
import { Button } from "./Button.js";
import { useControlsPortalContainer } from "./portal.js";

export interface ToastNotice {
  title: string;
  description?: string;
  /** Milliseconds before dismissal. Zero keeps the toast until it is dismissed. */
  duration?: number;
  action?: { label: string; run: () => void };
}

export interface ToastHandle {
  show: (notice: ToastNotice) => void;
}

export interface ToastProps {
  ref?: Ref<ToastHandle>;
  label?: string;
  dismissLabel?: string;
  fallbackFocus?: RefObject<HTMLElement | null>;
}

type CountdownData = { duration: number; root: RefObject<HTMLDivElement | null> };

/** The scoped notification host. Call show on its mounted ref. */
export function Toast(props: ToastProps) {
  const container = useControlsPortalContainer();
  return (
    container && (
      <ToastPrimitive.Provider timeout={0}>
        <ToastViewport {...props} container={container} />
      </ToastPrimitive.Provider>
    )
  );
}

function ToastViewport({
  ref,
  container,
  label = "Notifications",
  dismissLabel = "Dismiss",
  fallbackFocus,
}: ToastProps & { container: HTMLDivElement }) {
  const { add, close, toasts } = ToastPrimitive.useToastManager<CountdownData>();
  const [viewportHovered, setViewportHovered] = useState(false);
  const [viewportFocused, setViewportFocused] = useState(false);

  useImperativeHandle(
    ref,
    () => ({
      show({ title, description, duration = 5000, action }) {
        const doc = container.ownerDocument;
        const opener = doc.activeElement;
        const root = createRef<HTMLDivElement>();
        let closed = false;
        let acted = false;
        const id = add({
          title,
          description,
          priority: "low",
          data: { duration, root },
          actionProps: action && {
            children: action.label,
            onClick() {
              if (closed || acted) return;
              acted = true;
              try {
                action.run();
              } finally {
                close(id);
              }
            },
          },
          onClose() {
            closed = true;
            const focused = doc.activeElement;
            if (!root.current?.contains(focused)) return;
            queueMicrotask(() => {
              // Let the primitive move focus to another toast or the F6 opener first.
              if (doc.activeElement !== focused && doc.activeElement !== doc.body) return;
              if (opener instanceof HTMLElement && opener !== doc.body && opener.isConnected) opener.focus();
              if (doc.activeElement !== opener || opener === doc.body) fallbackFocus?.current?.focus();
            });
          },
        });
      },
    }),
    [add, close, container, fallbackFocus],
  );

  // Capture focus before Base UI's guards can redirect it.
  return (
    <ToastPrimitive.Portal container={container}>
      <ToastPrimitive.Viewport
        aria-label={label}
        data-slot="toast-viewport"
        className="pointer-events-auto fixed inset-x-ui-pad-x bottom-ui-pad-x z-50 ms-auto flex max-w-[calc(var(--ui-row-h)*12)] flex-col-reverse gap-ui-pad-x outline-none"
        onMouseEnter={() => setViewportHovered(true)}
        onMouseLeave={() => setViewportHovered(false)}
        onFocusCapture={() => setViewportFocused(true)}
        onBlurCapture={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget)) setViewportFocused(false);
        }}
      >
        {toasts.map((toast) => (
          <ToastItem
            key={toast.id}
            toast={toast}
            close={close}
            dismissLabel={dismissLabel}
            paused={viewportHovered || viewportFocused}
          />
        ))}
      </ToastPrimitive.Viewport>
    </ToastPrimitive.Portal>
  );
}

function ToastItem({
  toast,
  close,
  dismissLabel,
  paused,
}: {
  toast: ToastPrimitive.Root.ToastObject<CountdownData>;
  close: (id: string) => void;
  dismissLabel: string;
  paused: boolean;
}) {
  const { id } = toast;
  const ending = toast.transitionStatus === "ending";
  const { duration, root } = toast.data as CountdownData;
  const remaining = useRef(duration);

  useLayoutEffect(() => {
    if (paused || !(duration > 0) || ending) return;
    const started = performance.now();
    const timer = setTimeout(() => close(id), remaining.current);
    return () => {
      clearTimeout(timer);
      remaining.current = Math.max(0, remaining.current - (performance.now() - started));
    };
  }, [close, duration, ending, id, paused]);

  return (
    <ToastPrimitive.Root
      toast={toast}
      ref={root}
      swipeDirection={[]}
      data-slot="toast"
      hidden={ending || toast.limited}
      className="rounded-ui-control border border-ui-border bg-ui-background text-ui-foreground shadow-popover focus-visible:outline-solid focus-visible:outline-ui-ring"
    >
      <ToastPrimitive.Content className="flex flex-wrap items-center gap-ui-pad-x p-ui-pad-x">
        <div className="min-w-0 flex-1 wrap-anywhere">
          <ToastPrimitive.Title className="font-semibold" />
          <ToastPrimitive.Description className="text-list-preview text-ui-muted" />
        </div>
        <ToastPrimitive.Action render={<Button />} />
        <ToastPrimitive.Close aria-hidden={false} render={<Button variant="quiet" />}>
          {dismissLabel}
        </ToastPrimitive.Close>
      </ToastPrimitive.Content>
    </ToastPrimitive.Root>
  );
}
