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
