import { AlertDialog } from "@base-ui/react/alert-dialog";
import {
  type Ref,
  type RefObject,
  useImperativeHandle,
  useInsertionEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { Button } from "./Button.js";
import { modalBackdrop, modalSurface } from "./modal.js";
import { useControlsPortalContainer } from "./portal.js";

export type ConfirmRequest = {
  title: string;
  description?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  onConfirm: () => void | Promise<void>;
};

export type ConfirmDialogHandle = {
  /** Resolves true after the action succeeds, or false when canceled. */
  request: (request: ConfirmRequest) => Promise<boolean>;
};

export type ConfirmDialogProps = {
  ref?: Ref<ConfirmDialogHandle>;
  /** A mounted focus target when the queue's opener is gone. */
  fallbackFocus?: RefObject<HTMLElement | null>;
};

type QueuedRequest = {
  id: number;
  request: ConfirmRequest;
  opener: HTMLElement | null;
  resolve: (confirmed: boolean) => void;
};

/** Hosts a FIFO queue of confirmations in the nearest controls portal. */
export function ConfirmDialog({ ref, fallbackFocus }: ConfirmDialogProps) {
  const container = useControlsPortalContainer();
  const queue = useRef<QueuedRequest[]>([]);
  const nextId = useRef(0);
  const popup = useRef<HTMLDivElement>(null);
  const lastOpener = useRef<HTMLElement | null>(null);
  const draining = useRef<QueuedRequest | undefined>(undefined);
  const mounted = useRef(false);
  const [active, setActive] = useState<QueuedRequest>();

  useLayoutEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  // Activity disconnects layout and passive effects while keeping the host alive.
  // This cleanup only settles promises and never schedules a React update itself.
  useInsertionEffect(() => {
    return () => {
      draining.current = undefined;
      for (const entry of queue.current.splice(0)) entry.resolve(false);
    };
  }, []);

  useImperativeHandle(
    ref,
    () => ({
      request(request) {
        if (!mounted.current) return Promise.resolve(false);
        const first = queue.current[0];
        const doc = container?.ownerDocument;
        const focused = doc?.activeElement;
        const win = doc?.defaultView;
        const focusedOpener = win && focused instanceof win.HTMLElement && focused !== doc?.body ? focused : null;
        const previous = first ?? draining.current;
        // The outgoing popup can still hold focus after the drain microtask.
        const opener = previous
          ? previous.opener
          : popup.current?.contains(focusedOpener)
            ? lastOpener.current
            : focusedOpener;
        lastOpener.current = opener;
        draining.current = undefined;
        return new Promise((resolve) => {
          const entry = { id: nextId.current++, request, opener, resolve };
          queue.current.push(entry);
          if (!first) setActive(entry);
        });
      },
    }),
    [container],
  );

  if (!container || !active) return null;
  return (
    <Confirmation
      key={active.id}
      container={container}
      popup={popup}
      request={active.request}
      isActive={() => queue.current[0] === active}
      finish={(confirmed) => {
        if (queue.current[0] !== active) return;
        queue.current.shift();
        const next = queue.current[0];
        if (next) {
          setActive(next);
          active.resolve(confirmed);
          return;
        }
        // Let a direct await continuation enqueue before the outgoing popup
        // unmounts and Base UI schedules focus restoration.
        draining.current = active;
        active.resolve(confirmed);
        queueMicrotask(() => {
          if (draining.current !== active) return;
          draining.current = undefined;
          setActive(undefined);
        });
      }}
      finalFocus={() => {
        if (queue.current.length) return false;
        if (active.opener?.isConnected) return active.opener;
        return fallbackFocus?.current?.isConnected ? fallbackFocus.current : true;
      }}
    />
  );
}

function Confirmation({
  container,
  popup,
  request,
  isActive,
  finish,
  finalFocus,
}: {
  container: HTMLElement;
  popup: RefObject<HTMLDivElement | null>;
  request: ConfirmRequest;
  isActive: () => boolean;
  finish: (confirmed: boolean) => void;
  finalFocus: () => boolean | HTMLElement;
}) {
  const cancel = useRef<HTMLButtonElement>(null);
  const inFlight = useRef(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<{ message: string } | null>(null);

  useLayoutEffect(() => {
    if (error) cancel.current?.focus();
  }, [error]);

  async function confirm() {
    if (inFlight.current || !isActive()) return;
    inFlight.current = true;
    popup.current?.focus();
    setError(null);
    setBusy(true);
    try {
      await request.onConfirm();
      finish(true);
    } catch (failure) {
      if (!isActive()) return;
      inFlight.current = false;
      setError({
        message: failure instanceof Error && failure.message ? failure.message : "The action did not complete.",
      });
      setBusy(false);
    }
  }

  return (
    <AlertDialog.Root
      open
      onOpenChange={(open, details) => {
        if (open) return;
        if (inFlight.current) details.cancel();
        else finish(false);
      }}
    >
      <AlertDialog.Portal container={container}>
        <AlertDialog.Backdrop forceRender className={modalBackdrop} onMouseDown={(event) => event.preventDefault()} />
        <AlertDialog.Popup
          ref={popup}
          aria-modal="true"
          className={`${modalSurface} fixed top-1/2 left-1/2 max-h-full w-3/4 -translate-x-1/2 -translate-y-1/2 rounded-ui-control sm:w-1/2`}
          initialFocus={cancel}
          finalFocus={finalFocus}
        >
          <AlertDialog.Title className="font-semibold">{request.title}</AlertDialog.Title>
          <div>
            {request.description && (
              <AlertDialog.Description className="text-ui-muted">{request.description}</AlertDialog.Description>
            )}
            <p role="status" className="text-ui-muted">
              {busy ? "Working…" : null}
            </p>
            <p role="alert" className="border-l border-ui-destructive pl-ui-pad-x text-ui-destructive">
              {error?.message}
            </p>
          </div>
          <div className="flex flex-wrap justify-end gap-ui-pad-x">
            <AlertDialog.Close ref={cancel} disabled={busy} render={<Button />}>
              {request.cancelLabel ?? "Cancel"}
            </AlertDialog.Close>
            <Button variant="danger" disabled={busy} onClick={confirm}>
              {request.confirmLabel ?? "Confirm"}
            </Button>
          </div>
        </AlertDialog.Popup>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}
