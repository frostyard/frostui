import { Field, SearchField, Tabs, ToggleGroup } from "@frostyard/frostui/controls";
import { useState } from "react";

const views = [
  { value: "current", label: "Current", content: <p>Files you are working on.</p> },
  { value: "archived", label: "Archived", content: <p>Files you have archived.</p> },
];
const layouts = [{ value: "list", label: "List" }, { value: "grid", label: "Grid" }];
const kinds = [{ value: "documents", label: "Documents" }, { value: "images", label: "Images" }];

export function TabsSearchExample() {
  const [query, setQuery] = useState("report");
  return (
    <section aria-labelledby="tabs-search-title">
      <h2 id="tabs-search-title">Tabs and search</h2>
      <div className="grid max-w-md gap-ui-pad-x">
        <Tabs aria-label="File views" defaultValue="current" tabs={views} />
        <ToggleGroup aria-label="Layout" defaultValue={["list"]} options={layouts} />
        <ToggleGroup aria-label="File types" multiple defaultValue={["documents"]} options={kinds} />
        <Field label="Search files">
          <SearchField value={query} onValueChange={setQuery} />
        </Field>
      </div>
    </section>
  );
}

export function checkTabsSearchKeys({ showTabsSearch, frames, monitor }) {
  const example = () => document.getElementById("tabs-search-title")?.closest("section");
  const tab = (label) => [...example().querySelectorAll('[role="tab"]')]
    .find((element) => element.textContent === label);
  const panel = (label) => document.getElementById(tab(label)?.getAttribute("aria-controls"));
  const selected = (label) => {
    const linkedPanel = panel(label);
    return tab(label)?.getAttribute("aria-selected") === "true" &&
      linkedPanel?.matches('[role="tabpanel"]') && linkedPanel.checkVisibility({ visibilityProperty: true });
  };
  const group = (label) => example().querySelector(`[role="group"][aria-label="${label}"]`);
  const toggle = (label, item) => [...group(label).querySelectorAll("button")]
    .find((element) => element.textContent === item);
  const pressed = (label, ...items) => {
    const buttons = [...group(label).querySelectorAll('[aria-pressed="true"]')];
    return buttons.length === items.length && items.every((item) => buttons.includes(toggle(label, item)));
  };
  const search = () => example().querySelector('input[type="search"]');
  const clear = () => example().querySelector('button[aria-label="Clear search"]');
  const focused = (element) => document.activeElement === element;
  const steps = [
    ["F12", "tabs-search-initial", () => focused(tab("Current")) && selected("Current") &&
      pressed("Layout", "List") && pressed("File types", "Documents") && search()?.value === "report"],
    ["ArrowRight", "tabs-search-archived", () => focused(tab("Archived")) && selected("Archived")],
    ["Tab", "tabs-search-panel-focused", () => focused(panel("Archived"))],
    ["Tab", "tabs-search-list-focused", () => focused(toggle("Layout", "List"))],
    ["ArrowRight", "tabs-search-grid-focused", () => focused(toggle("Layout", "Grid"))],
    [" ", "tabs-search-grid", () => pressed("Layout", "Grid")],
    ["Tab", "tabs-search-documents-focused", () => focused(toggle("File types", "Documents"))],
    ["ArrowRight", "tabs-search-images-focused", () => focused(toggle("File types", "Images"))],
    [" ", "tabs-search-file-types", () => pressed("File types", "Documents", "Images")],
    ["Tab", "tabs-search-input-focused", () => focused(search())],
    ["Tab", "tabs-search-clear-focused", () => focused(clear())],
    ["Enter", "tabs-search-cleared", () => search()?.value === "" && focused(search())],
  ];
  let step = 0;
  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted || event.key !== steps[step]?.[0]) return;
    const [, label, ready] = steps[step++];
    if (label === "tabs-search-initial") {
      event.preventDefault();
      showTabsSearch();
      tab("Current")?.focus();
    }
    await frames();
    monitor.report(ready() ? label : `invalid ${label}: focus=${document.activeElement?.outerHTML}`);
  }, true);
}
