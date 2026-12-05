import { Toolbar } from "@frostyard/frostui/controls";
import { useId, useState } from "react";

const actions = [
  { id: "new", label: "New", variant: "primary" },
  { id: "open", label: "Open" },
  { id: "save", label: "Save" },
  { id: "share", label: "Share" },
  { id: "archive", label: "Archive", disabled: true },
];

export function ToolbarExample() {
  const [selected, setSelected] = useState("");
  const [width, setWidth] = useState(560);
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
