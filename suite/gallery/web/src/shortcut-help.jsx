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
      <div className="states">
        <ShortcutHelp
          title="Keyboard shortcuts"
          bindings={bindings}
          platform={platform}
          open={open}
          onOpenChange={setOpen}
          trigger={<Button id="shortcut-help-trigger">Show keyboard shortcuts</Button>}
        />
        <label className="example">
          Editor
          <Input data-shortcut-editor value={text} onChange={(event) => setText(event.target.value)} />
        </label>
      </div>
      <p role="status">{status}</p>
    </section>
  );
}

export function checkShortcutHelpKeys({ showShortcutHelp, frames, monitor }) {
  const opener = () => document.getElementById("shortcut-help-trigger");
  const editor = () => document.querySelector("[data-shortcut-editor]");
  const popup = () => document.querySelector('[data-frostui-portals] [role="dialog"]');
  const close = () => popup()?.querySelector("button");
  const status = () => opener()?.closest("section").querySelector("[role=status]")?.textContent;
  const focused = (element) => element === document.activeElement && element?.matches(":focus-visible");
  const opened = () => popup()?.getBoundingClientRect().height > 0 && focused(close());
  const dismissed = () => !popup() && focused(opener());
  // With one tabbable control, Tab traverses the focus guard and re-enters Close.
  let closeVisits = 0;
  document.addEventListener("focusin", (event) => {
    if (event.target === close()) closeVisits++;
  });

  const steps = [
    ["F2", "shortcut-help-ready", () => opener()?.getBoundingClientRect().width > 0 && !popup()],
    ["Tab", "shortcut-help-trigger-focused", dismissed],
    ["Ctrl+Shift+K", "shortcut-help-shortcut-open", opened],
    ["Tab", "shortcut-help-tab", (before) => opened() && closeVisits > before],
    ["Escape", "shortcut-help-shortcut-dismissed", dismissed],
    ["Enter", "shortcut-help-trigger-open", opened],
    ["Escape", "shortcut-help-trigger-dismissed", dismissed],
    ["F8", "shortcut-help-window-f8", () => dismissed() && status() === "Window shortcut ran."],
    ["Tab", "shortcut-help-editor-focused", () => !popup() && focused(editor())],
    ["a", "shortcut-help-editor-typed", () => focused(editor()) && editor().value === "a"],
    ["F8", "shortcut-help-editor-f8", () => !popup() && focused(editor()) &&
      editor().value === "" && status() === "Editor shortcut ran."],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!event.isTrusted || !step) return;
    const [wanted, label, ready] = step;
    const key = event.ctrlKey && event.shiftKey && event.key.toLowerCase() === "k" ? "Ctrl+Shift+K" : event.key;
    if (key !== wanted) return;
    const before = closeVisits;
    next++;
    if (key === "F2") {
      event.preventDefault();
      event.stopPropagation();
      showShortcutHelp();
    }
    do { await frames(); } while (!ready(before) && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(label);
  }, true);
}
