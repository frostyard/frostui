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

export function NestedDrawerExample() {
  const innerTrigger = useRef(null);
  const innerAction = useRef(null);
  const [reason, setReason] = useState("");
  return (
    <section id="nested-drawer-example" data-close-reason={reason}>
      <Drawer
        title="Report options"
        trigger={<Button id="nested-drawer-trigger">Report options</Button>}
        initialFocus={innerTrigger}
      >
        <Button id="nested-drawer-outer-action" className="self-start" onClick={() => window.galleryMonitor.report("invalid nested drawer click reached outer action")}>
          Reset options
        </Button>
        <ul>
          <li>Choose an export format</li>
          <li>Set the date range</li>
          <li>Review the selected fields</li>
          <li>Confirm the filename</li>
          <li>Review the output location</li>
          <li>Check the file permissions</li>
        </ul>
        <Drawer
          title="Confirm export"
          trigger={<Button id="nested-drawer-inner-trigger" ref={innerTrigger}>Review export</Button>}
          initialFocus={innerAction}
          onOpenChange={(open, details) => setReason(open ? "" : details.reason)}
        >
          <Button id="nested-drawer-inner-action" ref={innerAction} className="self-start">Export</Button>
        </Drawer>
      </Drawer>
    </section>
  );
}

export function checkNestedDrawerKeys({ showEdges, frames, monitor }) {
  const byId = (id) => document.getElementById(`nested-drawer-${id}`);
  const popups = () => [...document.querySelectorAll('[data-frostui-portals] [role="dialog"]')];
  const focused = (id) => document.activeElement === byId(id);
  const settled = (count, focus) => {
    const panels = popups();
    return panels.length === count && focused(focus) &&
      panels.every((panel) => panel.getBoundingClientRect().bottom === innerHeight);
  };
  const waitUntil = async (ready) => {
    do { await frames(); } while (!ready() && monitor.violations.length === 0);
    return monitor.violations.length === 0;
  };
  const steps = [
    ["g", "nested-drawer-ready", () => focused("trigger")],
    ["Enter", "nested-drawer-outer-open", () => settled(1, "inner-trigger")],
    ["Enter", "nested-drawer-open", () => settled(2, "inner-action")],
    ["Escape", "nested-drawer-closed", () => settled(0, "trigger")],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!event.isTrusted || event.key !== step?.[0]) return;
    const [key, label, ready] = step;
    next += 1;
    if (key === "g") {
      event.preventDefault();
      event.stopPropagation();
      showEdges("nested");
      byId("trigger")?.focus();
    }
    if (!await waitUntil(ready)) return;
    if (label !== "nested-drawer-open") {
      monitor.report(label);
      return;
    }
    const action = byId("outer-action").getBoundingClientRect();
    const inner = popups()[1].getBoundingClientRect();
    const x = Math.round(action.x + action.width / 2);
    const y = Math.round(action.y + action.height / 2);
    if (x >= inner.left && x < inner.right && y >= inner.top && y < inner.bottom) {
      monitor.report("invalid nested drawer geometry: outer action is covered by the inner popup");
      return;
    }
    monitor.report(`${label} ${x} ${y}`);
  }, true);
  document.addEventListener("click", async (event) => {
    if (!event.isTrusted || event.detail === 0 || next !== steps.length - 1 || popups().length !== 2) return;
    const inner = popups()[1];
    const hit = document.elementFromPoint(event.clientX, event.clientY);
    if (!hit?.classList.contains("bg-ui-backdrop") || hit.parentElement !== inner.closest("[data-base-ui-portal]")) {
      await frames();
      monitor.report(`invalid nested drawer hit: expected the inner kit backdrop, got ${hit?.closest("button")?.id || hit?.tagName}`);
      return;
    }
    if (!await waitUntil(() => !inner.isConnected)) return;
    monitor.report(settled(1, "inner-trigger") && byId("example").dataset.closeReason === "outside-press"
      ? "nested-drawer-dismissed"
      : "invalid nested drawer dismissal or focus return");
  }, true);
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
    if (next === steps.length && element("edge-examples") && dialog()) {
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
