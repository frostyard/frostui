import { Button, Tooltip } from "@frostyard/frostui/controls";
import { useRef } from "react";

export function TooltipExample({ showTrigger }) {
  const fallback = useRef(null);
  return (
    <section aria-labelledby="tooltip-title">
      <h2 id="tooltip-title">Tooltip</h2>
      <div className="states">
        <Button id="tooltip-before">Back</Button>
        {showTrigger && (
          <Tooltip
            trigger={<Button id="tooltip-trigger">Sync status</Button>}
            content="Shows the current sync state."
            fallbackFocus={fallback}
          />
        )}
        <Button id="tooltip-after" ref={fallback}>Next</Button>
      </div>
    </section>
  );
}

export function checkTooltipKeys({ showTooltip, frames, monitor }) {
  const trigger = () => document.getElementById("tooltip-trigger");
  const before = () => document.getElementById("tooltip-before");
  const after = () => document.getElementById("tooltip-after");
  const popup = () => document.querySelector('[data-frostui-portals] [role="tooltip"]');
  const described = () => popup() && trigger()?.getAttribute("aria-describedby") === popup().id;
  const closed = () => !popup() && !trigger()?.hasAttribute("aria-describedby");
  function correctlyPlaced() {
    if (!described()) return false;
    const anchor = trigger().getBoundingClientRect();
    const box = popup().getBoundingClientRect();
    return box.left >= 0 && box.right <= innerWidth && box.top >= 0 &&
      Math.abs(box.bottom - anchor.top + 4) <= 2;
  }
  function paint() {
    const box = popup().getBoundingClientRect();
    const color = getComputedStyle(popup()).backgroundColor.match(/\d+/g).slice(0, 3)
      .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
    return `tooltip-focused ${Math.floor(box.right - 5)} ${Math.floor(box.top + box.height / 2)} ${color}`;
  }
  const steps = [
    ["t", "tooltip-ready", () => closed() && document.activeElement === before(), () => { showTooltip(true); before().focus(); }],
    ["Tab", paint, () => correctlyPlaced() && document.activeElement === trigger()],
    ["Escape", "tooltip-dismissed", () => closed() && document.activeElement === trigger()],
    ["Tab", () => {
      const box = trigger().getBoundingClientRect();
      return `tooltip-approach ${Math.floor(box.left + box.width / 2)} ${Math.floor(box.top + box.height / 2)}`;
    }, () => closed() && document.activeElement === after()],
    ["Shift+Tab", "tooltip-refocused", () => correctlyPlaced() && document.activeElement === trigger()],
    ["Delete", "tooltip-fallback-focused", () => !popup() && !trigger() && document.activeElement === after(), () => showTooltip(false)],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    const name = event.code === "Tab" ? "Tab" : event.key;
    if (!event.isTrusted || (event.shiftKey ? `Shift+${name}` : name) !== step?.[0]) return;
    ++next;
    const [key, label, settle, setup] = step;
    if (key === "t" || key === "Delete") event.preventDefault();
    setup?.();
    do { await frames(); } while (!settle() && monitor.violations.length === 0);
    if (!monitor.violations.length) monitor.report(typeof label === "function" ? label() : label);
  }, true);
  for (const [eventName, label, settle] of [
    ["pointerover", "tooltip-hovered", () => correctlyPlaced() && document.activeElement === after()],
    ["pointerout", "tooltip-unhovered", closed],
  ]) {
    document.addEventListener(eventName, async (event) => {
      if (!event.isTrusted || event.target !== trigger() || next !== 4) return;
      do { await frames(); } while (!settle() && monitor.violations.length === 0);
      if (!monitor.violations.length) monitor.report(label);
    });
  }
}
