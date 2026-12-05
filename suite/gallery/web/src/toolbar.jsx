import { Toolbar } from "@frostyard/frostui/controls";
import { useId, useState } from "react";

const actions = [
  { id: "new", label: "New", variant: "primary" },
  { id: "open", label: "Open" },
  { id: "save", label: "Save" },
  { id: "share", label: "Share" },
  { id: "archive", label: "Archive", disabled: true },
];

export function ToolbarExample({ width: initialWidth = 560 }) {
  const [selected, setSelected] = useState("");
  const [width, setWidth] = useState(initialWidth);
  const slider = useId();
  return (
    <section id="toolbar" aria-labelledby="toolbar-title" data-selection={selected}>
      <h2 id="toolbar-title">Toolbar</h2>
      <p className="caption">Drag the width down to move actions into the overflow menu, then back up.</p>
      <label className="toolbar-width" htmlFor={slider}>
        Toolbar width: {width}px
        <input
          id={slider}
          type="range"
          min="120"
          max="640"
          step="20"
          value={width}
          onChange={(event) => setWidth(Number(event.target.value))}
        />
      </label>
      <div className="toolbar-frame" style={{ width }}>
        <Toolbar
          label="Document actions"
          actions={actions.map((action) => ({ ...action, onSelect: setSelected }))}
        />
      </div>
      <p className="caption">Selected: {selected || "none"}</p>
    </section>
  );
}

// The live gate drives the real layout: y shows the wide row, n narrows it to
// 260px, o opens its overflow menu and Escape dismisses it. Each event reports
// the labels read from the DOM so the gate can assert their actual order.
export function checkToolbarKeys({ showToolbar, frames, monitor }) {
  const scene = () => document.getElementById("toolbar");
  const bar = () => scene()?.querySelector('[role="toolbar"]');
  const buttons = () => [...(bar()?.children ?? [])].filter((element) => element.tagName === "BUTTON");
  const trigger = () => buttons().find((element) => element.textContent === "More actions");
  const labels = () => buttons().filter((element) => element !== trigger()).map((element) => element.textContent);
  const menu = () => document.querySelector('[data-slot="dropdown-menu-content"]');
  const items = () => [...(menu()?.querySelectorAll('[role="menuitem"]') ?? [])].map((item) => item.textContent);

  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted) return;
    if (event.key === "y" || (event.key === "n" && scene())) {
      event.preventDefault();
      const narrow = event.key === "n";
      showToolbar(narrow);
      await frames();
      // 560 and 260 are the frame widths; its padding and border leave 538 and 238.
      const wanted = narrow ? 238 : 538;
      if (!bar() || bar().getBoundingClientRect().width !== wanted) {
        monitor.report("toolbar layout width differs from the requested frame");
        return;
      }
      monitor.report(`toolbar-${narrow ? "narrow" : "wide"}-labels ${labels().join(" ")}`);
    } else if (event.key === "o" && scene() && trigger()) {
      event.preventDefault();
      trigger().focus();
      trigger().click();
      for (let frame = 0; frame < 30 && !menu(); frame++) await frames();
      if (!menu() || document.activeElement?.getAttribute("role") !== "menuitem") {
        monitor.report("toolbar overflow menu did not open with focus on an item");
        return;
      }
      monitor.report(`toolbar-menu-labels ${items().join(" ")}`);
    } else if (event.key === "Escape" && scene() && trigger()) {
      await frames();
      monitor.report(!menu() && document.activeElement === trigger() ? "toolbar-menu-closed" : "toolbar menu did not return focus");
    }
  }, true);
}
