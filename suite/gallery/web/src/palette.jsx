import { Button, Combobox, CommandPalette } from "@frostyard/frostui/controls";
import { useEffect, useMemo, useRef, useState } from "react";

const options = [
  { value: "brighton", label: "Brighton" },
  { value: "bristol", label: "Bristol" },
  { value: "durham", label: "Durham", disabled: true },
];

export function PaletteExample({ failSource, hideTrigger, hideCombobox }) {
  const fallbackFocus = useRef(null);
  const delayed = useRef(null);
  const [ran, setRan] = useState("");
  const [city, setCity] = useState(null);
  const commands = [
    { id: "open", title: "Open project", group: "Project", run: () => setRan("Opened project") },
    { id: "save", title: "Save project", group: "Project", run: () => setRan("Saved project") },
    { id: "export", title: "Export report", group: "File", disabled: true, run: () => {} },
  ];
  const sources = useMemo(() => [{
    id: "documents",
    title: "Documents",
    query(request) {
      if (request.text === "z") delayed.current = request;
      else request.reply(request.text === "q" ? [] : [{
        id: "reading", title: "Reading list", detail: "Personal", run: () => setRan("Opened reading list"),
      }]);
    },
  }], []);
  useEffect(() => {
    if (failSource) delayed.current?.fail("Search is unavailable");
  }, [failSource]);

  return (
    <section id="palette-example" aria-labelledby="palette-heading">
      <h2 id="palette-heading">Command palette and autocomplete</h2>
      <CommandPalette
        commands={commands}
        sources={sources}
        fallbackFocus={fallbackFocus}
        trigger={hideTrigger ? undefined : <Button id="palette-opener">Open command palette</Button>}
      />
      <Button id="palette-fallback" ref={fallbackFocus} variant="quiet" onClick={() => setRan("")}>
        Clear command history
      </Button>
      <div className="mt-ui-pad-x w-64">
        <label htmlFor="destination">Destination city</label>
        {!hideCombobox && (
          <Combobox id="destination" label="Destination city" placeholder="Type a city" options={options}
            value={city} onValueChange={setCity} fallbackFocus={fallbackFocus} />
        )}
      </div>
      <p id="palette-result" role="status">{ran}</p>
    </section>
  );
}

export function checkPaletteKeys({ showPalette, frames, monitor }) {
  const dialog = () => document.querySelector('[role="dialog"]');
  const search = () => dialog()?.querySelector('[role="combobox"]');
  const focus = () => document.activeElement?.id;
  const highlights = () => dialog()?.querySelector('[aria-selected="true"]')?.textContent;
  const status = () => dialog()?.querySelector('[role="status"]')?.textContent ?? "";
  const city = () => document.getElementById("destination");
  const cityList = () => document.querySelector('[data-slot="combobox-content"]');
  const cityHighlight = () => document.getElementById(city()?.getAttribute("aria-activedescendant"))?.textContent;
  const steps = [
    ["F4", "palette-ready", () => document.getElementById("palette-example"), () => showPalette({})],
    ["Tab", "palette-trigger-focused", () => focus() === "palette-opener"],
    ["Enter", "palette-grouped", () => document.activeElement === search() && dialog()?.getAttribute("aria-modal") === "true" &&
      highlights() === "Open project" && dialog().querySelectorAll("[cmdk-group]").length === 3],
    ["ArrowDown", "palette-moved", () => highlights() === "Save project"],
    ["Enter", "palette-chosen", () => !dialog() && focus() === "palette-opener" &&
      document.getElementById("palette-result")?.textContent === "Saved project"],
    ["Enter", "palette-reopened", () => document.activeElement === search() && search()?.value === ""],
    ["s", "palette-ranked", () => highlights() === "Save project" && !dialog()?.querySelector("[cmdk-group]")],
    ["Backspace", "palette-cleared", () => highlights() === "Open project"],
    ["z", "palette-loading", () => status().includes("Searching")],
    ["F6", "palette-error", () => status().includes("Search is unavailable"), () => showPalette({ failSource: true })],
    ["Backspace", "palette-cleared", () => highlights() === "Open project"],
    ["q", "palette-empty", () => status().includes("No results") && status().includes("No commands match")],
    ["Escape", "palette-dismissed", () => !dialog() && focus() === "palette-opener"],
    ["Enter", "palette-reopened-for-removal", () => document.activeElement === search() && search()?.value === ""],
    ["F5", "palette-trigger-removed", () => !document.getElementById("palette-opener") && document.activeElement === search(),
      () => showPalette({ hideTrigger: true })],
    ["Escape", "palette-fallback-focused", () => !dialog() && focus() === "palette-fallback"],
    ["Tab", "combobox-focused", () => focus() === "destination"],
    ["b", "combobox-open", () => city()?.value === "b" && cityHighlight() === "Brighton" &&
      cityList()?.querySelectorAll('[role="option"]').length === 2],
    ["ArrowDown", "combobox-moved", () => cityHighlight() === "Bristol"],
    ["Enter", "combobox-chosen", () => !cityList() && city()?.value === "Bristol" && focus() === "destination"],
    ["ArrowDown", "combobox-reopened", () => cityList()],
    ["Escape", "combobox-dismissed", () => !cityList() && focus() === "destination"],
    ["z", "combobox-empty", () => cityList()?.textContent.includes("No options match")],
    ["F5", "combobox-fallback-focused", () => !cityList() && focus() === "palette-fallback",
      () => showPalette({ hideTrigger: true, hideCombobox: true })],
  ];
  let step = 0;
  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted || event.key !== steps[step]?.[0]) return;
    const [, label, ready, change] = steps[step++];
    if (change) {
      event.preventDefault();
      change();
    }
    do { await frames(); } while (!ready() && monitor.violations.length === 0);
    if (monitor.violations.length === 0) monitor.report(label);
  }, true);
}
