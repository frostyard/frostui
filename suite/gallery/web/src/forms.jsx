import { Button, Checkbox, Field, Input, RadioGroup, Select, Switch, TextArea } from "@frostyard/frostui/controls";
import { useRef, useState } from "react";

const schedule = [
  { value: "daily", label: "Daily" },
  { value: "weekly", label: "Weekly" },
  { value: "paused", label: "Paused", disabled: true },
];
const formatOptions = [
  { value: "summary", label: "Summary" },
  { value: "full", label: "Full" },
];

export function Forms({ hideSelect }) {
  const fallback = useRef(null);
  const [frequency, setFrequency] = useState("daily");
  const [format, setFormat] = useState("summary");
  const [email, setEmail] = useState("sample@");
  const [notes, setNotes] = useState("Include the weekly highlights.");
  const [copy, setCopy] = useState(false);
  const [digest, setDigest] = useState(true);
  const [archive, setArchive] = useState(true);
  const [reminders, setReminders] = useState(false);
  const invalid = !email.includes(".");
  function reset() {
    setFrequency("daily");
    setFormat("summary");
    setEmail("sample@");
    setNotes("Include the weekly highlights.");
    setCopy(false);
    setDigest(true);
    setArchive(true);
    setReminders(false);
  }

  return (
    <section aria-labelledby="form-title" id="form-examples">
      <h2 id="form-title">Form controls</h2>
      <div className="form-grid">
        <Field label="Reply address" description="Receives a copy of the digest." error={invalid ? "Enter a complete address." : undefined}>
          <Input id="gallery-email" type="email" value={email} onChange={(event) => setEmail(event.target.value)} />
        </Field>
        {hideSelect ? <div /> : (
          <Field label="Frequency">
            <Select id="gallery-select" value={frequency} onValueChange={setFrequency} options={schedule} fallbackFocus={fallback} />
          </Field>
        )}
        <Field label="Notes">
          <TextArea id="gallery-notes" value={notes} onChange={(event) => setNotes(event.target.value)} />
        </Field>
        <Field label="Format" group>
          <RadioGroup value={format} onValueChange={setFormat} options={formatOptions} />
        </Field>
        <div className="form-toggles">
          <Field label="Send copy"><Checkbox checked={copy} onCheckedChange={setCopy} /></Field>
          <Field label="Digest enabled"><Switch checked={digest} onCheckedChange={setDigest} /></Field>
          <Field label="Archive copy"><Checkbox data-gallery-state="archive" checked={archive} onCheckedChange={setArchive} /></Field>
        </div>
        <div className="form-toggles">
          <Field label="Inherited copies" disabled><Checkbox indeterminate /></Field>
          <Field label="Sync unavailable" disabled><Switch checked={false} /></Field>
          <Field label="Reminders"><Switch data-gallery-state="reminders" checked={reminders} onCheckedChange={setReminders} /></Field>
        </div>
        <Button id="gallery-reset" ref={fallback} onClick={reset}>Reset example</Button>
      </div>
    </section>
  );
}

export function checkFormKeys({ showForms, frames, monitor }) {
  const trigger = () => document.getElementById("gallery-select");
  const reset = () => document.getElementById("gallery-reset");
  const list = () => document.querySelector('[data-frostui-portals] [role="listbox"]');
  const expanded = () => trigger()?.getAttribute("aria-expanded") === "true";
  const openList = () => expanded() && list()?.getBoundingClientRect().height > 0;
  const selected = () => list()?.querySelector('[aria-selected="true"]')?.textContent;
  const highlighted = () => list()?.querySelector("[data-highlighted]")?.textContent;
  const closedOnTrigger = () => !expanded() && document.activeElement === trigger();
  const focused = () => {
    if (!trigger()?.matches(":focus-visible")) return false;
    const outline = getComputedStyle(trigger());
    return outline.outlineStyle === "solid" && Number.parseFloat(outline.outlineWidth) > 0;
  };
  const examplesReady = () => {
    const archive = document.querySelector('[data-gallery-state="archive"]');
    const reminders = document.querySelector('[data-gallery-state="reminders"]');
    const notes = document.getElementById("gallery-notes");
    return archive?.getAttribute("aria-checked") === "true" &&
      reminders?.getAttribute("aria-checked") === "false" && reminders.tabIndex === 0 &&
      notes instanceof HTMLTextAreaElement && notes.getAttribute("aria-invalid") !== "true";
  };
  const captureReady = () => {
    const input = document.getElementById("gallery-email");
    const bounds = document.getElementById("form-examples").getBoundingClientRect();
    return examplesReady() && closedOnTrigger() && focused() && input?.getAttribute("aria-invalid") === "true" &&
      bounds.bottom <= innerHeight && document.documentElement.scrollHeight <= innerHeight && monitor.violations.length === 0;
  };
  const moved = () => openList() && highlighted()?.includes("Weekly");
  const steps = [
    ["F10", "form-ready", () => examplesReady() && !!trigger() && focused(), () => { showForms(false); trigger()?.focus(); }],
    ["Return", "form-open", () => openList() && selected()?.includes("Daily") && highlighted()?.includes("Daily")],
    ["ArrowDown", "form-move", moved],
    ["F6", "form-options-verified", moved],
    ["Return", "form-chosen", () => closedOnTrigger() && trigger().textContent.includes("Weekly")],
    ["space", "form-reopen", () => openList() && selected()?.includes("Weekly")],
    ["Escape", "form-dismissed", () => closedOnTrigger() && focused() && trigger().textContent.includes("Weekly")],
    ["space", "form-open-for-removal", () => openList() && selected()?.includes("Weekly")],
    ["F8", "form-recovered", () => !trigger() && !list() && document.activeElement === reset(), () => showForms(true)],
    ["F7", "form-capture", captureReady, () => { showForms(false); trigger()?.focus(); }],
    ["F6", "form-verified", captureReady],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!step || !event.isTrusted) return;
    const [key, acknowledgement, ready, prepare] = step;
    const actual = { Enter: "Return", " ": "space" }[event.key] ?? event.key;
    if (actual !== key) return;
    next += 1;
    if (key.startsWith("F")) event.preventDefault();
    prepare?.();
    // The shell owns the deadline. WebKit and Base UI can settle across frames.
    do { await frames(); } while (!ready() && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(acknowledgement);
  }, true);
}
