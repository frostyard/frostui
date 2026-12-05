import { Button, Input, ShortcutHelp } from "@frostyard/frostui/controls";
import { findBinding } from "@frostyard/frostui/keymap";
import { useState } from "react";

const bindings = [
  { id: "help", group: "Window", label: "Show keyboard shortcuts", chord: "Mod+Shift+K" },
  { id: "reset", group: "Window", label: "Clear the example", chord: "F8" },
  { id: "clear", group: "Editor", label: "Clear the text field", chord: "F8", scope: "editor" },
];

export function ShortcutHelpExample() {
  const platform = /Mac/i.test(navigator.platform) ? "macos" : "other";
  const [open, setOpen] = useState(false);
  const [text, setText] = useState("");
  const [status, setStatus] = useState("");

  function onKeyDown(event) {
    if (open || event.defaultPrevented) return;
    const scope = event.target.closest("[data-shortcut-editor]") ? "editor" : "window";
    const binding = findBinding(event.nativeEvent, bindings, platform, scope);
    if (!binding) return;
    event.preventDefault();
    if (binding.id === "help") {
      setOpen(true);
    } else {
      setText("");
      setStatus(binding.id === "clear" ? "Editor shortcut ran." : "Window shortcut ran.");
    }
  }

  return (
    <section aria-labelledby="shortcut-help-title" onKeyDown={onKeyDown}>
      <h2 id="shortcut-help-title">Shortcut help</h2>
      <ShortcutHelp
        title="Keyboard shortcuts"
        bindings={bindings}
        platform={platform}
        open={open}
        onOpenChange={setOpen}
        trigger={<Button>Show keyboard shortcuts</Button>}
      />
      <label>
        Editor
        <Input data-shortcut-editor value={text} onChange={(event) => setText(event.target.value)} />
      </label>
      <p role="status">{status}</p>
    </section>
  );
}
