import { Field, SearchField, Tabs, ToggleGroup } from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { createRef, useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const options = [
  { value: "current", label: "Current" },
  { value: "unavailable", label: "Unavailable", disabled: true },
  { value: "archived", label: "Archived" },
];
const tabs = options.map((option) => ({ ...option, content: `${option.label} files` }));

function ControlledSearch({ change }: { change: (value: string) => void }) {
  const [query, setQuery] = useState("report");
  return (
    <SearchField
      aria-label="Find files"
      clearLabel="Clear file filter"
      value={query}
      onValueChange={(next) => {
        change(next);
        setQuery(next);
      }}
    />
  );
}

describe("tabs and search", () => {
  setupControlsHarness();

  it("Tabs: arrow keys move and activate", async () => {
    render(<Tabs aria-label="File views" defaultValue="current" tabs={tabs} />);
    const list = screen.getByRole("tablist", { name: "File views" });
    const current = within(list).getByRole("tab", { name: "Current", selected: true });
    const archived = within(list).getByRole("tab", { name: "Archived", selected: false });
    const unavailable = within(list).getByRole("tab", { name: "Unavailable" });
    expect(unavailable.getAttribute("aria-disabled")).toBe("true");

    act(() => current.focus());
    await act(async () => fireEvent.keyDown(current, { key: "ArrowRight" }));
    expect(document.activeElement).toBe(unavailable);
    expect(current.getAttribute("aria-selected")).toBe("true");
    await act(async () => fireEvent.keyDown(unavailable, { key: "ArrowRight" }));
    expect(document.activeElement).toBe(archived);
    expect(archived.getAttribute("aria-selected"), "ArrowRight activates the focused tab").toBe("true");
    expect(current.getAttribute("aria-selected")).toBe("false");
    const panel = screen.getByRole("tabpanel", { name: "Archived" });
    expect(archived.getAttribute("aria-controls")).toBe(panel.id);
    expect(panel.textContent).toBe("Archived files");

    await act(async () => fireEvent.keyDown(archived, { key: "ArrowLeft" }));
    await act(async () => fireEvent.keyDown(unavailable, { key: "ArrowLeft" }));
    expect(document.activeElement).toBe(current);
    expect(current.getAttribute("aria-selected")).toBe("true");
  });

  it("Tabs: controlled vertical tabs request selection", async () => {
    const select = vi.fn();
    const view = render(
      <Tabs aria-label="File views" orientation="vertical" tabs={tabs} value="current" onValueChange={select} />,
    );
    const current = screen.getByRole("tab", { name: "Current", selected: true });
    act(() => current.focus());
    await act(async () => fireEvent.keyDown(current, { key: "ArrowDown" }));
    await act(async () => fireEvent.keyDown(document.activeElement as HTMLElement, { key: "ArrowDown" }));
    expect(select).toHaveBeenCalledExactlyOnceWith("archived", expect.objectContaining({ reason: "none" }));
    expect(current.getAttribute("aria-selected")).toBe("true");
    view.rerender(
      <Tabs aria-label="File views" orientation="vertical" tabs={tabs} value="archived" onValueChange={select} />,
    );
    expect(screen.getByRole("tabpanel", { name: "Archived" }).textContent).toBe("Archived files");
  });

  it("ToggleGroup: one or many by prop", () => {
    render(
      <>
        <ToggleGroup aria-label="Single" options={options} defaultValue={["current"]} />
        <ToggleGroup aria-label="Multiple" options={options} defaultValue={["current"]} multiple />
      </>,
    );
    const single = within(screen.getByRole("group", { name: "Single" }));
    const multiple = within(screen.getByRole("group", { name: "Multiple" }));

    fireEvent.click(single.getByRole("button", { name: "Archived", pressed: false }));
    expect(
      single.getByRole("button", { name: "Current" }).getAttribute("aria-pressed"),
      "Single selection replaces the previously pressed item",
    ).toBe("false");
    expect(single.getByRole("button", { name: "Archived", pressed: true })).toBeTruthy();
    fireEvent.click(single.getByRole("button", { name: "Archived", pressed: true }));
    expect(single.queryAllByRole("button", { pressed: true })).toHaveLength(0);

    fireEvent.click(multiple.getByRole("button", { name: "Archived", pressed: false }));
    expect(
      multiple.getAllByRole("button", { pressed: true }),
      "Multiple selection preserves the previously pressed item",
    ).toHaveLength(2);
    fireEvent.click(multiple.getByRole("button", { name: "Unavailable" }));
    expect(multiple.getByRole("button", { name: "Unavailable", pressed: false })).toBeTruthy();
    fireEvent.click(multiple.getByRole("button", { name: "Current", pressed: true }));
    expect(multiple.getAllByRole("button", { pressed: true })).toHaveLength(1);
  });

  it("ToggleGroup: controlled pressed state follows value", () => {
    const change = vi.fn();
    const view = render(
      <ToggleGroup aria-label="Views" options={options} value={["current"]} onValueChange={change} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Archived", pressed: false }));
    expect(change).toHaveBeenCalledExactlyOnceWith(["archived"], expect.objectContaining({ reason: "none" }));
    expect(screen.getByRole("button", { name: "Current", pressed: true })).toBeTruthy();
    view.rerender(<ToggleGroup aria-label="Views" options={options} value={["archived"]} onValueChange={change} />);
    expect(screen.getByRole("button", { name: "Archived", pressed: true })).toBeTruthy();
  });

  it("SearchField: clear empties and keeps focus", () => {
    const change = vi.fn();
    const submit = vi.fn();
    const ref = createRef<HTMLInputElement>();
    render(
      <form onSubmit={submit}>
        <Field label="Find files" description="Search by name">
          <SearchField ref={ref} name="query" defaultValue="draft" onValueChange={change} />
        </Field>
      </form>,
    );
    const input = screen.getByRole<HTMLInputElement>("searchbox", {
      name: "Find files",
      description: "Search by name",
    });
    expect(ref.current).toBe(input);
    expect(input.value).toBe("draft");
    fireEvent.input(input, { target: { value: "report" } });
    const clear = screen.getByRole("button", { name: "Clear search" });
    act(() => clear.focus());
    fireEvent.click(clear);

    expect(input.value, "Clear empties the query").toBe("");
    expect(document.activeElement, "Clear returns focus to the search input").toBe(input);
    expect(change.mock.calls).toEqual([["report"], [""]]);
    expect(submit).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "Clear search" })).toBeNull();
  });

  it("SearchField: controlled text is cleared through onValueChange", () => {
    const change = vi.fn();
    render(<ControlledSearch change={change} />);
    const input = screen.getByRole<HTMLInputElement>("searchbox", { name: "Find files" });
    act(() => input.focus());
    const clear = screen.getByRole("button", { name: "Clear file filter" });
    expect(fireEvent.mouseDown(clear)).toBe(false);
    fireEvent.click(clear);

    expect(change).toHaveBeenCalledExactlyOnceWith("");
    expect(input.value).toBe("");
    expect(document.activeElement).toBe(input);
  });

  it("SearchField: disabled and read-only values cannot be cleared", () => {
    const view = render(<SearchField aria-label="Find files" defaultValue="report" disabled />);
    expect(screen.queryByRole("button", { name: "Clear search" })).toBeNull();
    view.rerender(<SearchField aria-label="Find files" defaultValue="report" readOnly />);
    expect(screen.queryByRole("button", { name: "Clear search" })).toBeNull();
  });

  it("tabs and search pass the shared accessibility checks", async () => {
    render(
      <>
        <Tabs aria-label="File views" defaultValue="current" tabs={tabs} />
        <ToggleGroup aria-label="Filters" options={options} />
        <SearchField aria-label="Find files" defaultValue="report" />
      </>,
    );
    expect((await scanAccessibility()).violations).toEqual([]);
  });
});
