import { Button, ControlsProvider, DropdownMenu, TitleBar, useDesktop } from "@frostyard/frostui/controls";
import { useState } from "react";

const actions = [{ id: "preview", label: "Preview" }, { id: "details", label: "Show details" }];

export function WindowsWindowExample() {
  const desktop = useDesktop();
  const [open, setOpen] = useState(false);
  const [selected, setSelected] = useState("");

  async function popup(event) {
    event.preventDefault();
    const selection = await desktop.popupMenu({ x: event.clientX, y: event.clientY, items: actions });
    if (selection === null) setOpen(true);
    else setSelected(selection);
  }

  return (
    <ControlsProvider>
      <TitleBar>Suite Controls Gallery</TitleBar>
      <section>
        <DropdownMenu
          label="File actions"
          items={actions}
          onSelect={setSelected}
          open={open}
          onOpenChange={setOpen}
          trigger={<Button onContextMenu={popup}>File actions</Button>}
        />
        {selected && <output>{actions.find(({ id }) => id === selected)?.label}</output>}
      </section>
    </ControlsProvider>
  );
}
