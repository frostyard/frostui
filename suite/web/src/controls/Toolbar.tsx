import { useCallback, useLayoutEffect, useRef, useState } from "react";
import { Button } from "./Button.js";
import { DropdownMenu, type MenuAction } from "./Menus.js";
import { contentWidth, fitItems } from "./toolbar-fit.js";

export type ToolbarAction = {
  id: string;
  label: string;
  /** The visible button's style; the overflow menu keeps the labels and state. */
  variant?: "default" | "primary" | "quiet" | "danger" | undefined;
  disabled?: boolean;
  onSelect: (id: string) => void;
};

export type ToolbarProps = {
  /** The toolbar's accessible name. */
  label: string;
  actions: readonly ToolbarAction[];
  /** The overflow button's visible text, which also names its menu. */
  overflowLabel?: string;
  className?: string;
};

/** The suite padding token's value, used only when the computed gap is unreadable. */
const GAP_FALLBACK = 10;

/**
 * A row of actions that fits its width: the longest leading run stays
 * visible and the rest move, in order, into one overflow menu. Widths come
 * from the drawn container and buttons on every resize, and the ported
 * fit keeps its count from oscillating as the container grows or shrinks.
 */
export function Toolbar({ label, actions, overflowLabel = "More actions", className }: ToolbarProps) {
  const container = useRef<HTMLDivElement>(null);
  const measure = useRef<HTMLDivElement>(null);
  const measureRow = useRef<HTMLDivElement>(null);
  const [visibleCount, setVisibleCount] = useState(actions.length);
  const [menuOpen, setMenuOpen] = useState(false);
  const hadOverflow = useRef(false);
  const focusBeforeRemoval = useRef<Element | null>(null);
  // A property of the mounted element, not of one fit: once the row has been
  // measured, a later zero is a real zero. Refits for new actions must not
  // fall back to the unmeasured behaviour.
  const measured = useRef(false);

  const recompute = useCallback((current: readonly ToolbarAction[]) => {
    const box = container.current;
    const layer = measure.current;
    if (!box || !layer) return;
    const style = getComputedStyle(box);
    // A className may add padding and border; only the content box holds actions.
    const borderBox = box.getBoundingClientRect().width;
    const available = contentWidth(borderBox, style);
    const widths: number[] = [];
    let overflowWidth = 0;
    for (const child of layer.querySelectorAll<HTMLElement>("[data-measure]")) {
      const key = child.dataset.measure;
      const width = child.getBoundingClientRect().width;
      if (key === "overflow") overflowWidth = width;
      else if (key !== undefined) widths[Number(key)] = width;
    }
    const gap = Number.parseFloat(style.columnGap);
    // The fit treats a non-positive width as unmeasured and returns every
    // action, which is right before the first measurement. A measured zero is
    // not that: the row has no room, so every action belongs in the menu.
    // A drawn border box is itself evidence of a real measurement.
    const sampled = measured.current || borderBox > 0;
    const next =
      sampled && available <= 0
        ? 0
        : fitItems(available, widths, overflowWidth, Number.isFinite(gap) ? gap : GAP_FALLBACK);
    // The measured row and the props can differ for one render after a change.
    const fitted = Math.min(next, current.length);
    setVisibleCount((shown) => (shown === fitted ? shown : fitted));
  }, []);

  useLayoutEffect(() => {
    recompute(actions);
    const box = container.current;
    const Observer = box?.ownerDocument.defaultView?.ResizeObserver ?? globalThis.ResizeObserver;
    if (!box || !Observer) return;
    const observer = new Observer(() => {
      measured.current = true;
      recompute(actions);
    });
    observer.observe(box);
    // The row's intrinsic size follows its buttons, so a font metric change at
    // a fixed container width still refits the row.
    if (measureRow.current) observer.observe(measureRow.current);
    return () => observer.disconnect();
  }, [recompute, actions]);

  const shown = actions.slice(0, visibleCount);
  const overflowing: MenuAction[] = actions
    .slice(visibleCount)
    .map(({ id, label: text, disabled }) => ({ id, label: text, disabled: Boolean(disabled) }));

  // Record an outside owner before the commit lets Base UI's teardown restore
  // focus into the row; the frame below may not see it any more.
  if (hadOverflow.current && overflowing.length === 0 && menuOpen) {
    const active = container.current?.ownerDocument.activeElement ?? null;
    const inToolbar = active instanceof HTMLElement && Boolean(container.current?.contains(active));
    const inMenu = active instanceof HTMLElement && Boolean(active.closest('[data-slot="dropdown-menu-content"]'));
    focusBeforeRemoval.current = active && !inToolbar && !inMenu ? active : null;
  }

  // A widening row drops the whole overflow menu. Return focus to the toolbar
  // only when the menu or its gone trigger held it, never from another control.
  useLayoutEffect(() => {
    const hasOverflow = overflowing.length > 0;
    const box = container.current;
    const had = hadOverflow.current;
    hadOverflow.current = hasOverflow;
    if (!had || hasOverflow || !menuOpen || !box) return;
    // Base UI restores focus after its own menu teardown, so claim it on the
    // next frame and only from the toolbar or the page body, never another control.
    const win = box.ownerDocument.defaultView ?? globalThis;
    const claim = () => {
      const doc = box.ownerDocument;
      const active = doc.activeElement;
      const outside = focusBeforeRemoval.current;
      if (outside instanceof win.HTMLElement && outside.isConnected) {
        // Keep the outside owner unless focus has deliberately moved elsewhere.
        const moved = Boolean(active && active !== outside && active !== doc.body && !box.contains(active));
        if (!moved) outside.focus();
      } else {
        const inToolbar = active instanceof win.HTMLElement && box.contains(active);
        if (!active || active === doc.body || inToolbar) box.focus();
      }
      focusBeforeRemoval.current = null;
      setMenuOpen(false);
    };
    const frame = win.requestAnimationFrame(claim);
    return () => win.cancelAnimationFrame(frame);
  }, [overflowing.length, menuOpen]);

  return (
    <div
      ref={container}
      role="toolbar"
      aria-label={label}
      data-slot="toolbar"
      tabIndex={-1}
      className={["relative flex w-full min-w-0 items-center gap-ui-pad-x", className].filter(Boolean).join(" ")}
    >
      {shown.map((action) => (
        <Button
          key={action.id}
          variant={action.variant ?? "default"}
          disabled={Boolean(action.disabled)}
          onClick={() => action.onSelect(action.id)}
        >
          {action.label}
        </Button>
      ))}
      {overflowing.length > 0 && (
        <DropdownMenu
          label={overflowLabel}
          trigger={<Button variant="quiet">{overflowLabel}</Button>}
          items={overflowing}
          fallbackFocus={container}
          onOpenChange={setMenuOpen}
          onSelect={(id) => actions.find((action) => action.id === id)?.onSelect(id)}
        />
      )}
      <div
        ref={measure}
        aria-hidden="true"
        data-slot="toolbar-measure"
        className="pointer-events-none invisible absolute top-0 left-0 h-0 w-0 overflow-hidden"
      >
        <div ref={measureRow} data-slot="toolbar-measure-row" className="flex w-max gap-ui-pad-x">
          {actions.map((action, index) => (
            <Button
              key={action.id}
              data-measure={index}
              tabIndex={-1}
              variant={action.variant ?? "default"}
              disabled={Boolean(action.disabled)}
            >
              {action.label}
            </Button>
          ))}
          <Button data-measure="overflow" tabIndex={-1} variant="quiet">
            {overflowLabel}
          </Button>
        </div>
      </div>
    </div>
  );
}
