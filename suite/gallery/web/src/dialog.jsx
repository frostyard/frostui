import { Button, ControlsProvider, Dialog } from "@frostyard/frostui/controls";

export function DialogExample() {
  return (
    <section aria-labelledby="dialog-title">
      <h2 id="dialog-title">Modal dialog</h2>
      <Dialog
        title="Export report"
        description="Download a local copy of this report."
        trigger={<Button id="gallery-dialog-trigger" variant="primary">Export report</Button>}
        disablePointerDismissal
      >
        <Button id="gallery-dialog-action">Download</Button>
      </Dialog>
      <Button id="gallery-dialog-outside" onClick={() => window.galleryMonitor.report("invalid background action")}>
        Return to reports
      </Button>
      {["flex", "grid"].map((layout) => (
        <div key={layout} className={`portal-layout-probe portal-layout-${layout}`} aria-hidden="true">
          <ControlsProvider><span /><span /></ControlsProvider>
        </div>
      ))}
    </section>
  );
}

export function checkDialogKeys({ showDialog, frames, monitor }) {
  const byId = (id) => document.getElementById(`gallery-dialog-${id}`);
  const popup = () => document.querySelector('[data-frostui-portals] [role="dialog"]');
  const actionFocused = () => document.activeElement === byId("action");
  const closeFocused = () => document.activeElement?.textContent === "Close" && popup()?.contains(document.activeElement);
  const outsideHidden = () => byId("outside")?.closest('[aria-hidden="true"], [inert]');
  const open = () => popup()?.getBoundingClientRect().height > 0 && outsideHidden();
  const closed = () => !popup() && document.activeElement === byId("trigger") && !outsideHidden();
  const checkLayout = () => ["flex", "grid"].every((layout) => {
    const row = document.querySelector(`.portal-layout-${layout}`);
    if (!row || row.children.length !== 3) return false;
    const [first, last, container] = row.children;
    const bounds = row.getBoundingClientRect();
    return !container.hasChildNodes() && container.getClientRects().length === 0 &&
      first.getBoundingClientRect().left === bounds.left &&
      last.getBoundingClientRect().right === bounds.right &&
      first.getBoundingClientRect().width === last.getBoundingClientRect().width;
  });
  const steps = [
    ["d", "dialog-ready", () => closed(), () => { showDialog(); byId("trigger")?.focus(); }],
    ["Enter", "dialog-open", () => open() && actionFocused()],
    ["Tab", "dialog-advance", () => open() && closeFocused()],
    ["Tab", "dialog-wrap", () => open() && actionFocused()],
    ["Shift+Tab", "dialog-reverse", () => open() && closeFocused()],
    ["Escape", "dialog-closed", closed],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!step || !event.isTrusted) return;
    const [key, acknowledgement, ready, prepare] = step;
    // GTK can report the reverse Tab keysym as ISO_Left_Tab.
    const name = event.code === "Tab" ? "Tab" : event.key;
    if ((event.shiftKey ? `Shift+${name}` : name) !== key) return;
    next += 1;
    if (key === "d") {
      event.preventDefault();
      event.stopPropagation();
    }
    prepare?.();
    do { await frames(); } while (!ready() && monitor.violations.length === 0);
    if (monitor.violations.length !== 0) return;
    if (key === "d" && !checkLayout()) {
      monitor.report("invalid flex or grid portal geometry");
      return;
    }
    if (key === "Enter") {
      const rect = byId("outside").getBoundingClientRect();
      const x = Math.round(rect.x + rect.width / 2);
      const y = Math.round(rect.y + rect.height / 2);
      if (document.elementFromPoint(x, y) === byId("outside")) {
        monitor.report("invalid modal hit test");
        return;
      }
      monitor.report(`${acknowledgement} ${x} ${y}`);
    } else {
      monitor.report(acknowledgement);
    }
  }, true);
  document.addEventListener("click", async (event) => {
    if (!event.isTrusted || next !== 2 || !open()) return;
    await frames();
    monitor.report(open() && actionFocused()
      ? "dialog-outside-blocked"
      : `invalid modal outside click (focus: ${document.activeElement?.id || document.activeElement?.tagName})`);
  }, true);
}
