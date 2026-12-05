import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import {
  Button,
  Combobox,
  CommandPalette,
  ControlsProvider,
  type PaletteItem,
  type PaletteQuery,
  type PaletteSource,
} from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createRef, useState } from "react";
import { parseSync } from "vite";
import { describe, expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const item = (id: string, title: string, group?: string): PaletteItem => ({
  id,
  title,
  ...(group === undefined ? {} : { group }),
  run: vi.fn(),
});
const first = item("first", "Refresh feed", "Edit");
const second = item("second", "Find folder", "Navigate");
const third = item("third", "Reset filters", "Edit");
const search = () => screen.getByRole("combobox", { name: "Search commands" });
const labels = () => screen.getAllByRole("option").map((option) => option.textContent);
const selected = () => screen.getByRole("option", { selected: true });

function source(id: string, items: readonly PaletteItem[]): PaletteSource {
  return {
    id,
    title: id,
    query: ({ reply }) => {
      reply(items);
    },
  };
}

const options = [
  { value: "br", label: "Brighton" },
  { value: "bl", label: "Bristol" },
  { value: "bp", label: "Bridport", disabled: true },
];
function City() {
  const [value, setValue] = useState<string | null>(null);
  return <Combobox label="City" options={options} value={value} onValueChange={setValue} />;
}

describe("palette and combobox", () => {
  setupControlsHarness();

  it("palette: an empty query groups by first appearance", () => {
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen commands={[first, second, third]} />
      </ControlsProvider>,
    );
    expect(
      screen.getAllByRole("group").map((group) =>
        group
          .getAttribute("aria-labelledby")
          ?.split(" ")
          .map((id) => document.getElementById(id)?.textContent)
          .join(),
      ),
    ).toEqual(["Edit", "Navigate"]);
    expect(labels()).toEqual(["Refresh feed", "Reset filters", "Find folder"]);
  });

  it("palette keeps the active descendant when groups flatten", async () => {
    const commands = [item("open", "Open report", "File"), item("close", "Close folder", "Navigate")];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen commands={commands} />
      </ControlsProvider>,
    );
    const input = search();
    await waitFor(() => expect(document.activeElement).toBe(input));
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(selected().textContent).toBe("Close folder");
    fireEvent.keyDown(input, { key: "ArrowUp" });
    const activeId = selected().id;
    expect(input.getAttribute("aria-activedescendant")).toBe(activeId);
    fireEvent.change(input, { target: { value: "o" } });
    expect(labels()).toEqual(["Open report", "Close folder"]);
    expect(screen.queryAllByRole("group")).toEqual([]);
    expect(document.getElementById(input.getAttribute("aria-activedescendant") ?? "")).toBe(selected());
    expect(selected().id).toBe(activeId);
    expect((await scanAccessibility()).violations).toEqual([]);
  });

  it("palette: ties keep source then item order", () => {
    const sources = [
      source("A", [item("a1", "X ab A"), item("a2", "X ab B")]),
      source("B", [item("b1", "X ab C"), item("b2", "ab")]),
    ];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    fireEvent.change(search(), { target: { value: "ab" } });
    expect(labels()).toEqual(["ab", "X ab A", "X ab B", "X ab C"]);
    expect(screen.queryAllByRole("group")).toEqual([]);
  });

  it("palette: a duplicate ID keeps the first source's item", () => {
    const sources = [source("A", [item("duplicate", "X ab")]), source("B", [item("duplicate", "ab")])];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    fireEvent.change(search(), { target: { value: "ab" } });
    expect(labels()).toEqual(["X ab"]);
  });

  it("palette: a stale answer is dropped", () => {
    const requests: PaletteQuery[] = [];
    const sources: PaletteSource[] = [
      {
        id: "notes",
        title: "Notes",
        query: (request) => {
          requests.push(request);
        },
      },
    ];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    expect(screen.getByText("Notes — Searching…")).toBeTruthy();
    fireEvent.change(search(), { target: { value: " a " } });
    const [before, current] = requests;
    if (!before || !current) throw new Error("expected two source requests");
    expect(current.text).toBe("a");
    expect(current.sourceId).toBe("notes");
    expect(current.id).toBeGreaterThan(before.id);
    let staleAccepted: boolean | undefined;
    act(() => {
      expect(current.reply([item("new", "A fresh note")])).toBe(true);
      staleAccepted = before.reply([item("old", "A stale note")]);
    });
    expect(labels()).toEqual(["A fresh note"]);
    expect(staleAccepted).toBe(false);
    expect(before.signal.aborted).toBe(true);
    fireEvent.keyDown(search(), { key: "Escape" });
    expect(current.signal.aborted).toBe(true);
    expect(current.fail("Late failure")).toBe(false);
  });

  it("palette reports empty replies and deferred errors", async () => {
    let reject: (error: Error) => void = () => {};
    const pending = new Promise<void>((_, fail) => {
      reject = fail;
    });
    const sources = [source("Files", []), { id: "notes", title: "Notes", query: () => pending }];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    expect(screen.getByRole("status").textContent).toBe("Files — No resultsNotes — Searching…");
    await act(async () => {
      reject(new Error("Unavailable"));
    });
    expect(screen.getByText("Notes — Unavailable")).toBeTruthy();
    expect(screen.getByText("No commands match")).toBeTruthy();
  });

  it("palette shares one query ID across sources", () => {
    const requests: [string, number][] = [];
    const sources = ["files", "notes"].map((id) => ({
      id,
      title: id,
      query: ({ sourceId, id: queryId }: PaletteQuery) => {
        requests.push([sourceId, queryId]);
      },
    }));
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    fireEvent.change(search(), { target: { value: "x" } });
    expect(requests.map(([sourceId]) => sourceId)).toEqual(["files", "notes", "files", "notes"]);
    expect(requests[0]?.[1]).toBe(requests[1]?.[1]);
    expect(requests[2]?.[1]).toBe(requests[3]?.[1]);
  });

  it("palette reports a synchronous source failure", () => {
    const sources = [
      {
        id: "files",
        title: "Files",
        query: () => {
          throw new Error("Unavailable");
        },
      },
    ];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen sources={sources} />
      </ControlsProvider>,
    );
    expect(screen.getByRole("status").textContent).toContain("Files — Unavailable");
  });

  it("palette skips disabled matching choices", () => {
    const commands = [
      item("open", "Open report"),
      { ...item("old", "Open archive"), disabled: true },
      item("recent", "Open recent"),
    ];
    render(
      <ControlsProvider>
        <CommandPalette defaultOpen commands={commands} />
      </ControlsProvider>,
    );
    fireEvent.change(search(), { target: { value: "open" } });
    expect(labels()).toEqual(commands.map(({ title }) => title));
    fireEvent.keyDown(search(), { key: "ArrowDown" });
    expect(selected().textContent).toBe("Open recent");
    expect(screen.getByRole("option", { name: "Open archive" }).getAttribute("aria-disabled")).toBe("true");
  });

  it("palette calls run after the controlled dialog closes", () => {
    const run = vi.fn(() => screen.queryByRole("combobox", { name: "Search commands" }));
    const onOpenChange = vi.fn();
    const commands = [{ ...first, run }];
    const scene = (open: boolean) => (
      <ControlsProvider>
        <CommandPalette open={open} onOpenChange={onOpenChange} commands={commands} />
      </ControlsProvider>
    );
    const view = render(scene(true));
    fireEvent.keyDown(search(), { key: "Enter" });
    expect(onOpenChange).toHaveBeenCalledWith(false, expect.anything());
    expect(run).not.toHaveBeenCalled();
    view.rerender(scene(false));
    expect(run).toHaveBeenCalledOnce();
    expect(run).toHaveReturnedWith(null);
  });

  it("palette: Enter runs the highlighted command", async () => {
    const open = () => screen.getByRole("button", { name: "Open palette" });
    const run = vi.fn();
    const commands = [
      { ...first, run: vi.fn() },
      { ...second, run },
    ];
    render(
      <ControlsProvider>
        <CommandPalette trigger={<Button>Open palette</Button>} commands={commands} />
      </ControlsProvider>,
    );
    open().focus();
    fireEvent.click(open());
    await waitFor(() => expect(selected().textContent).toBe(first.title));
    await waitFor(() => expect(document.activeElement).toBe(search()));
    fireEvent.keyDown(search(), { key: "ArrowDown" });
    expect(selected().textContent).toBe(second.title);
    fireEvent.keyDown(search(), { key: "Enter" });
    expect(run).toHaveBeenCalledOnce();
    await waitFor(() => expect(document.activeElement).toBe(open()));
    expect(commands[0]?.run).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("palette: Escape restores focus to the fallback after its trigger disappears", async () => {
    const fallbackFocus = createRef<HTMLButtonElement>();
    const scene = (show: boolean) => (
      <ControlsProvider>
        <Button ref={fallbackFocus}>Back</Button>
        <CommandPalette
          {...(show && { trigger: <Button>Open palette</Button> })}
          fallbackFocus={fallbackFocus}
          commands={[first]}
        />
      </ControlsProvider>
    );
    const view = render(scene(true));
    fireEvent.click(screen.getByRole("button", { name: "Open palette" }));
    view.rerender(scene(false));
    fireEvent.keyDown(search(), { key: "Escape" });
    await waitFor(() => expect(document.activeElement).toBe(fallbackFocus.current));
  });

  it("Combobox: typeahead and keyboard choose", async () => {
    render(
      <ControlsProvider>
        <City />
      </ControlsProvider>,
    );
    const input = screen.getByRole<HTMLInputElement>("combobox", { name: "City" });
    input.focus();
    fireEvent.input(input, { target: { value: "bri" }, inputType: "insertText", data: "bri" });
    expect(labels()).toEqual(["Brighton", "Bristol", "Bridport"]);
    fireEvent.click(screen.getByRole("option", { name: "Bridport" }));
    expect(input.value).toBe("bri");
    await waitFor(() =>
      expect(input.getAttribute("aria-activedescendant")).toBe(screen.getByRole("option", { name: "Brighton" }).id),
    );
    fireEvent.keyDown(input, { key: "ArrowDown" });
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() => expect(input.value).toBe("Bristol"));
    expect(document.activeElement).toBe(input);
    expect(screen.queryByRole("listbox")).toBeNull();
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(screen.getByRole("listbox")).toBeTruthy();
    fireEvent.keyDown(input, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("listbox")).toBeNull());
    expect(document.activeElement).toBe(input);
  });

  it("Combobox keeps a typed query when fresh options use the same values", () => {
    const states = [
      { value: "ca", label: "California" },
      { value: "al", label: "Alabama" },
    ];
    const scene = (value: string) => (
      <ControlsProvider>
        <Combobox label="State" value={value} options={states.map((state) => ({ ...state }))} />
      </ControlsProvider>
    );
    const view = render(scene("ca"));
    const input = screen.getByRole<HTMLInputElement>("combobox", { name: "State" });
    expect(input.value).toBe("California");
    input.focus();
    fireEvent.input(input, { target: { value: "al" }, inputType: "insertText", data: "al" });
    view.rerender(scene("ca"));
    expect(input.value).toBe("al");
    view.rerender(scene("al"));
    expect(input.value).toBe("Alabama");
  });

  it("Combobox: removing the open input uses fallbackFocus", async () => {
    const fallbackFocus = createRef<HTMLButtonElement>();
    const scene = (show: boolean) => (
      <ControlsProvider>
        <Button ref={fallbackFocus}>Back</Button>
        {show && <Combobox label="City" options={options} value={null} fallbackFocus={fallbackFocus} />}
      </ControlsProvider>
    );
    const view = render(scene(true));
    const input = screen.getByRole("combobox");
    input.focus();
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(screen.getByRole("listbox")).toBeTruthy();
    view.rerender(scene(false));
    await waitFor(() => expect(document.activeElement).toBe(fallbackFocus.current));
  });

  it.each(["light", "dark"])("axe checks both named controls in the %s scheme", async (scheme) => {
    const view = render(
      <section data-theme={scheme}>
        <ControlsProvider>
          <CommandPalette defaultOpen commands={[first]} />
        </ControlsProvider>
      </section>,
    );
    expect(screen.getByRole("dialog").closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe(scheme);
    expect((await scanAccessibility({ runOnly: [...controlRules, "aria-dialog-name"] })).violations).toEqual([]);
    view.rerender(
      <section data-theme={scheme}>
        <ControlsProvider>
          <City />
        </ControlsProvider>
      </section>,
    );
    const city = screen.getByRole("combobox", { name: "City" });
    city.focus();
    fireEvent.keyDown(city, { key: "ArrowDown" });
    expect(screen.getByRole("listbox").closest("[data-frostui-portals]")?.getAttribute("data-theme")).toBe(scheme);
    expect((await scanAccessibility()).violations).toEqual([]);
  });
});

it("cmdk's Dialog is not imported", () => {
  const controls = "src/controls";
  const allowed = ["CommandGroup", "CommandInput", "CommandItem", "CommandList", "CommandRoot"];
  const used: string[] = [];
  for (const name of readdirSync(controls).filter((file) => /\.tsx?$/.test(file))) {
    const { program, errors } = parseSync(name, readFileSync(join(controls, name), "utf8"));
    expect(errors).toEqual([]);
    for (const statement of program.body) {
      if (statement.type !== "ImportDeclaration" || statement.source.value !== "cmdk") continue;
      for (const binding of statement.specifiers) {
        expect(binding.type).toBe("ImportSpecifier");
        if (binding.type !== "ImportSpecifier") continue;
        const imported = binding.imported.type === "Identifier" ? binding.imported.name : binding.imported.value;
        expect(allowed).toContain(imported);
        used.push(imported);
      }
    }
  }
  expect(used.sort()).toEqual(allowed);
});
