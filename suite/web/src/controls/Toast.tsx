import { Toast as ToastPrimitive } from "@base-ui/react/toast";
import {
  createRef,
  type Ref,
  type RefObject,
  useCallback,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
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

  return (
    <ToastPrimitive.Portal container={container}>
      <ToastPrimitive.Viewport
        aria-label={label}
        data-slot="toast-viewport"
        className="pointer-events-none fixed inset-x-ui-pad-x bottom-ui-pad-x z-50 ms-auto flex max-w-[calc(var(--ui-row-h)*12)] flex-col-reverse gap-ui-pad-x outline-none"
        onFocus={(event) => {
          if (event.target === event.currentTarget) setViewportFocused(true);
        }}
        onBlur={(event) => {
          if (event.target === event.currentTarget) setViewportFocused(false);
        }}
      >
        {toasts.map((toast) => (
          <ToastItem
            key={toast.id}
            toast={toast}
            close={close}
            dismissLabel={dismissLabel}
            viewportFocused={viewportFocused}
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
  viewportFocused,
}: {
  toast: ToastPrimitive.Root.ToastObject<CountdownData>;
  close: (id: string) => void;
  dismissLabel: string;
  viewportFocused: boolean;
}) {
  const { id } = toast;
  const ending = toast.transitionStatus === "ending";
  const { duration, root } = toast.data as CountdownData;
  const remaining = useRef(duration);
  const hovering = useRef(false);
  const focused = useRef(false);
  const clock = useRef<{ timer: ReturnType<typeof setTimeout>; start: number } | null>(null);

  const pause = useCallback(() => {
    if (!clock.current) return;
    clearTimeout(clock.current.timer);
    remaining.current = Math.max(0, remaining.current - (performance.now() - clock.current.start));
    clock.current = null;
  }, []);

  const resume = useCallback(() => {
    if (clock.current || hovering.current || focused.current || viewportFocused || !(duration > 0) || ending) return;
    clock.current = { start: performance.now(), timer: setTimeout(() => close(id), remaining.current) };
  }, [close, duration, ending, id, viewportFocused]);

  // The primitive tracks focus-visible for its viewport; the countdown also
  // pauses for pointer or programmatic focus, independently of hover.
  useLayoutEffect(() => {
    hovering.current = Boolean(root.current?.matches(":hover"));
    focused.current = Boolean(root.current?.contains(root.current.ownerDocument.activeElement));
    resume();
    return pause;
  }, [pause, resume, root]);

  return (
    <ToastPrimitive.Root
      toast={toast}
      ref={root}
      swipeDirection={[]}
      data-slot="toast"
      hidden={ending || toast.limited}
      className="pointer-events-auto rounded-ui-control border border-ui-border bg-ui-background text-ui-foreground shadow-popover focus-visible:outline-solid focus-visible:outline-ui-ring"
      onMouseEnter={() => {
        hovering.current = true;
        pause();
      }}
      onMouseLeave={() => {
        hovering.current = false;
        resume();
      }}
      onFocus={() => {
        focused.current = true;
        pause();
      }}
      onBlur={(event) => {
        if (event.currentTarget.contains(event.relatedTarget)) return;
        focused.current = false;
        resume();
      }}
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
