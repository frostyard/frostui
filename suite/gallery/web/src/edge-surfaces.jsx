import { Button, Drawer, Sheet } from "@frostyard/frostui/controls";
import { useRef, useState } from "react";

export function EdgeSurfaces() {
  const drawerAction = useRef(null);
  const [closeReason, setCloseReason] = useState("");
  const recordDismissal = (open, { reason }) => setCloseReason(open ? "" : reason);
  return (
    <section id="edge-examples" aria-labelledby="edge-title" data-close-reason={closeReason}>
      <h2 id="edge-title">Sheets and drawers</h2>
      <div className="states">
        <Sheet
          title="Report filters"
          description="Choose which records to include."
          trigger={<Button id="gallery-sheet-trigger" variant="primary">Open filters</Button>}
          onOpenChange={recordDismissal}
        >
          <Button id="gallery-sheet-action" className="self-start">Reset filters</Button>
        </Sheet>
        <Drawer
          initialFocus={drawerAction}
          title="Report actions"
          description="Choose an action for this report."
          trigger={<Button id="gallery-drawer-trigger">Open actions</Button>}
          onOpenChange={recordDismissal}
        >
          <Button ref={drawerAction} id="gallery-drawer-action" className="self-start">Download</Button>
        </Drawer>
      </div>
    </section>
  );
}

export function checkEdgeKeys({ showEdges, frames, monitor }) {
  const element = (id) => document.getElementById(id);
  const trigger = (kind) => element(`gallery-${kind}-trigger`);
  const dialog = () => document.querySelector('[data-frostui-portals] [role="dialog"]');
  const reason = () => element("edge-examples")?.dataset.closeReason;
  const active = () => document.activeElement;
  const closed = (kind) => !dialog() && active() === trigger(kind);
  const ready = (kind) => {
    const panel = dialog();
    if (!panel || !panel.hasAttribute("data-open") || active() !== element(`gallery-${kind}-action`)) return false;
    const box = panel.getBoundingClientRect();
    const style = getComputedStyle(panel);
    const motion = matchMedia("(prefers-reduced-motion: reduce)").matches;
    return box.width > 0 && box.height > 0 && (kind === "sheet" ? box.right : box.bottom) ===
      (kind === "sheet" ? innerWidth : innerHeight) &&
      (motion ? style.transitionProperty === "none" : style.transitionProperty.includes("translate"));
  };
  const closeFocused = () => active()?.textContent === "Close" && dialog()?.contains(active());
  const waitFor = async (condition, success) => {
    do { await frames(); } while (!condition() && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(typeof success === "function" ? success() : success);
  };
  const paint = (label, node, edge) => {
    const box = node.getBoundingClientRect();
    const style = getComputedStyle(node);
    const channels = style[`border${edge}Color`].match(/\d+/g).slice(0, 3);
    const color = channels.map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
    const x = Math.floor(edge === "Right" ? box.right - 1 : box.left + box.width / 2);
    const y = Math.floor(edge === "Bottom" ? box.bottom - 1 : edge === "Top" ? box.top : box.top + box.height / 2);
    return `${label} ${x} ${y} ${color}`;
  };
  const gripCoordinates = () => {
    const box = dialog().querySelector('[data-slot="drawer-grip"]').getBoundingClientRect();
    return `drawer-for-swipe ${Math.floor(box.x + box.width / 2)} ${Math.floor(box.y + box.height / 2)}`;
  };

  const steps = [
    ["e", () => closed("sheet"), () => paint("edge-ready", trigger("drawer"), "Top"), () => { showEdges(); trigger("sheet")?.focus(); }],
    ["Enter", () => ready("sheet"), () => paint("sheet-open", dialog(), "Right")],
    ["Tab", closeFocused, "sheet-tab"],
    ["Escape", () => closed("sheet") && reason() === "escape-key", "sheet-restored"],
    ["Enter", () => ready("sheet"), "sheet-for-outside"],
    ["Tab", () => closed("drawer"), "edge-drawer-focus"],
    ["Enter", () => ready("drawer"), () => paint("drawer-open", dialog(), "Bottom")],
    ["Tab", closeFocused, "drawer-tab"],
    ["Escape", () => closed("drawer") && reason() === "escape-key", "drawer-restored"],
    ["Enter", () => ready("drawer"), gripCoordinates],
  ];
  let next = 0;
  let dragStart;
  let dragStep = 0;
  document.addEventListener("keydown", (event) => {
    const step = steps[next];
    if (!step || !event.isTrusted || (event.code === "Tab" ? "Tab" : event.key) !== step[0]) return;
    next += 1;
    if (event.key === "e") {
      event.preventDefault();
      event.stopPropagation();
    }
    step[3]?.();
    void waitFor(step[1], step[2]);
  }, true);
  document.addEventListener("pointerdown", (event) => {
    if (!event.isTrusted) return;
    if (next === 5 && dialog() && !dialog().contains(event.target)) {
      void waitFor(() => closed("sheet") && reason() === "outside-press", "sheet-outside-restored");
    }
    if (next === steps.length && dialog()) {
      if (!event.target.closest('[data-slot="drawer-grip"]')) {
        monitor.report("invalid drawer grip hit test");
        return;
      }
      dragStart = event.clientY;
      monitor.report("drawer-grip-pressed");
      void waitFor(() => closed("drawer") && reason() === "swipe", "drawer-swipe-restored");
    }
  }, true);
  document.addEventListener("pointermove", async (event) => {
    if (!event.isTrusted || event.buttons !== 1 || dragStart === undefined) return;
    const distance = event.clientY - dragStart;
    if (dragStep === 0 && distance >= 8) {
      dragStep += 1;
      monitor.report("drawer-drag-start");
    } else if (dragStep === 1 && distance >= 30) {
      dragStep += 1;
      await frames();
      const panel = dialog();
      const bottom = panel?.getBoundingClientRect().bottom;
      if (!panel?.hasAttribute("data-swiping") || !(bottom > innerHeight && bottom <= innerHeight + distance + 1)) {
        monitor.report(`invalid drawer movement (bottom=${bottom}, translate=${panel && getComputedStyle(panel).translate})`);
        return;
      }
      monitor.report("drawer-grip-moved");
    } else if (dragStep === 2 && event.clientY >= innerHeight - 1) {
      dragStep += 1;
      monitor.report("drawer-drag-end");
    }
  }, true);
}
