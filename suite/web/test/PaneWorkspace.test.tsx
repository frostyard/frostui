import {
  Button,
  ControlsProvider,
  DesktopProvider,
  PaneWorkspace,
  type PaneWorkspacePane,
  SourceList,
} from "@frostyard/frostui/controls";
import { NARROW_QUERY } from "@frostyard/frostui/theme";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();
afterEach(() => vi.restoreAllMocks());

function narrowWindow(initial: boolean) {
  const matchMedia = window.matchMedia.bind(window);
  const query = matchMedia(NARROW_QUERY);
  const matches = vi.spyOn(query, "matches", "get").mockReturnValue(initial);
  vi.spyOn(window, "matchMedia").mockImplementation((value) => (value === NARROW_QUERY ? query : matchMedia(value)));

  return (narrow: boolean) =>
    act(() => {
      matches.mockReturnValue(narrow);
      query.dispatchEvent(new Event("change"));
    });
}

const sidebar: PaneWorkspacePane = {
  id: "sources",
  label: "Dossiers",
  size: 25,
  minSize: 20,
  resizeLabel: "Redimensionner les dossiers",
  children: (
    <SourceList
      label="Liste des dossiers"
      sections={[{ id: "folders", label: "Courrier", items: [{ id: "inbox", label: "Boîte de réception" }] }]}
      selectedId={null}
      onSelectionChange={() => {}}
    />
  ),
};

const messages: PaneWorkspacePane = {
  id: "messages",
  label: "Messages",
  size: 35,
  resizeLabel: "Redimensionner les messages",
  children: <input aria-label="Filtrer les messages" />,
};

const details: PaneWorkspacePane = {
  id: "preview",
  label: "Aperçu",
  size: 40,
  resizeLabel: "Redimensionner l’aperçu",
  children: <input aria-label="Rechercher dans l’aperçu" />,
};

function Workspace({
  panes = [messages, details],
  onSizesChange = () => {},
}: {
  panes?: readonly PaneWorkspacePane[];
  onSizesChange?: (sizes: Record<string, number>) => void;
}) {
  return (
    <ControlsProvider>
      <DesktopProvider>
        <PaneWorkspace
          toolbar={<Button>Nouveau message</Button>}
          sidebar={sidebar}
          panes={panes}
          onSizesChange={onSizesChange}
          closeLabel="Fermer"
        />
      </DesktopProvider>
    </ControlsProvider>
  );
}

it("PaneWorkspace: narrow turns panes into sheets", async () => {
  const setNarrow = narrowWindow(false);
  vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
  const onSizesChange = vi.fn();
  const { rerender } = render(<Workspace onSizesChange={onSizesChange} />);
  const titleBar = screen.getByRole("banner");
  const toolbarAction = within(titleBar).getByRole("button", { name: "Nouveau message" });
  const handle = screen.getByRole("separator", { name: sidebar.resizeLabel });
  expect(handle.getAttribute("aria-valuenow")).toBe("25");
  fireEvent.keyDown(handle, { key: "Home" });
  expect(onSizesChange).toHaveBeenCalledWith({ sources: 20, messages: 40, preview: 40 });
  expect(within(screen.getByRole("complementary", { name: sidebar.label })).getByRole("navigation")).toBeTruthy();
  expect(screen.getByRole("region", { name: messages.label })).toBeTruthy();
  expect(screen.getByRole("region", { name: details.label })).toBeTruthy();
  expect(within(titleBar).queryByRole("button", { name: details.label })).toBeNull();

  setNarrow(true);
  expect(screen.queryAllByRole("separator"), "inline resize handles disappear in narrow mode").toHaveLength(0);
  expect(screen.queryByRole("complementary", { name: sidebar.label })).toBeNull();
  expect(screen.queryByRole("region", { name: details.label })).toBeNull();
  expect(screen.queryByLabelText("Rechercher dans l’aperçu")).toBeNull();
  expect(within(titleBar).getByRole("button", { name: "Nouveau message" })).toBe(toolbarAction);
  expect(within(titleBar).getByRole("button", { name: sidebar.label })).toBeTruthy();
  expect(within(titleBar).getByRole("button", { name: messages.label })).toBeTruthy();
  fireEvent.click(within(titleBar).getByRole("button", { name: details.label }));
  const sheet = await screen.findByRole("dialog", { name: details.label });
  const body = within(sheet).getByRole("textbox", { name: "Rechercher dans l’aperçu" });
  expect(screen.getAllByLabelText("Rechercher dans l’aperçu")).toEqual([body]);
  expect(screen.queryByLabelText("Filtrer les messages")).toBeNull();
  expect(sheet.closest("[data-frostui-portals]")).toBeTruthy();

  setNarrow(false);
  const region = screen.getByRole("region", { name: details.label });
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(screen.getAllByLabelText("Rechercher dans l’aperçu")).toEqual([
    within(region).getByRole("textbox", { name: "Rechercher dans l’aperçu" }),
  ]);
  await waitFor(() => {
    expect(screen.getByRole("separator", { name: sidebar.resizeLabel }).getAttribute("aria-valuenow")).toBe("25");
  });
  expect(onSizesChange).toHaveBeenCalledOnce();

  setNarrow(true);
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(screen.queryByLabelText("Rechercher dans l’aperçu")).toBeNull();
  fireEvent.click(within(titleBar).getByRole("button", { name: details.label }));
  await screen.findByRole("dialog", { name: details.label });
  rerender(<Workspace panes={[{ ...messages, size: 75 }]} />);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<Workspace />);
  expect(within(titleBar).getByRole("button", { name: details.label })).toBeTruthy();
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("PaneWorkspace: a sheet returns focus to its pane's trigger", async () => {
  narrowWindow(true);
  render(<Workspace />);
  const titleBar = screen.getByRole("banner");
  const toolbarAction = within(titleBar).getByRole("button", { name: "Nouveau message" });

  for (const [pane, bodyLabel] of [
    [messages, "Filtrer les messages"],
    [details, "Rechercher dans l’aperçu"],
  ] as const) {
    const trigger = within(titleBar).getByRole("button", { name: pane.label });
    // Leave focus on another toolbar action during the simulated pointer click.
    // The sheet must find its trigger even when it was not the previous focus.
    toolbarAction.focus();
    fireEvent.click(trigger);
    const sheet = await screen.findByRole("dialog", { name: pane.label });
    await waitFor(() => expect(sheet.contains(document.activeElement)).toBe(true));
    const body = within(sheet).getByRole("textbox", { name: bodyLabel });
    body.focus();
    expect(document.activeElement).toBe(body);
    if (pane === messages) {
      fireEvent.keyDown(body, { key: "Escape" });
    } else {
      fireEvent.click(within(sheet).getByRole("button", { name: "Fermer" }));
    }
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(document.activeElement, `focus returns to the ${pane.label} trigger`).toBe(trigger);
    });
  }
});
