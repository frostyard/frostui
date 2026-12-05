import {
  Card,
  Collapsible,
  CommandRow,
  KeyValues,
  PageHeader,
  SectionHeader,
  SwitchRow,
} from "@frostyard/frostui/controls";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const items = [
  { label: "Repository", value: "frostui" },
  { label: "Branch", value: "feat/suite-cards-and-rows" },
];

function ControlledSwitchRow({ checked, change }: { checked: boolean; change: (next: boolean) => void }) {
  return (
    <SwitchRow label="Sync on launch" description="Uses the local cache." checked={checked} onCheckedChange={change} />
  );
}

describe("cards and rows", () => {
  setupControlsHarness();

  it("Card: a titled surface keeps its content and footer", () => {
    render(
      <Card
        title="Project"
        description="The shared web look"
        actions={<button type="button">Edit</button>}
        footer="2 files"
      >
        <p>Body copy</p>
      </Card>,
    );
    const card = document.querySelector("[data-slot=card]");
    expect(card?.getAttribute("data-size")).toBe("default");
    expect(screen.getByText("Project")).toBeTruthy();
    expect(screen.getByText("The shared web look")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Edit" })).toBeTruthy();
    expect(screen.getByText("Body copy")).toBeTruthy();
    expect(screen.getByText("2 files")).toBeTruthy();
  });

  it("PageHeader and SectionHeader: heading levels follow their props", () => {
    render(
      <>
        <PageHeader title="Settings" description="This app" actions={<button type="button">Save</button>} />
        <SectionHeader title="Appearance" level={3} description="Colors and type" />
      </>,
    );
    expect(screen.getByRole("heading", { level: 1, name: "Settings" })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 3, name: "Appearance" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Save" })).toBeTruthy();
    expect(screen.getByText("Colors and type")).toBeTruthy();
  });

  it("KeyValues: rows are definition pairs", () => {
    render(<KeyValues aria-label="Repository details" items={items} />);
    const list = screen.getAllByRole("definition")[0]?.closest("dl");
    expect(list?.getAttribute("aria-label")).toBe("Repository details");
    expect(list?.querySelectorAll("dt")).toHaveLength(2);
    expect(list?.querySelectorAll("dd")).toHaveLength(2);
    expect(screen.getByText("Branch").tagName).toBe("DT");
    expect(screen.getByText("feat/suite-cards-and-rows").tagName).toBe("DD");
  });

  it("SwitchRow: role switch, label and state updates", () => {
    const change = vi.fn();
    render(<SwitchRow label="Notifications" description="Show desktop alerts" onCheckedChange={change} />);
    const control = screen.getByRole("switch", { name: "Notifications" });
    expect(control.getAttribute("role")).toBe("switch");
    expect(control.getAttribute("aria-checked")).toBe("false");
    const description = document.getElementById(control.getAttribute("aria-describedby") ?? "");
    expect(description?.textContent).toBe("Show desktop alerts");

    fireEvent.click(control);
    expect(change).toHaveBeenCalledExactlyOnceWith(true, expect.anything());
    expect(control.getAttribute("aria-checked")).toBe("true");

    fireEvent.keyDown(control, { key: " " });
    fireEvent.keyUp(control, { key: " " });
    expect(change).toHaveBeenLastCalledWith(false, expect.anything());
    expect(control.getAttribute("aria-checked")).toBe("false");
  });

  it("SwitchRow: a controlled row follows its value and a disabled row ignores input", () => {
    const change = vi.fn();
    const view = render(<ControlledSwitchRow checked={false} change={change} />);
    const control = screen.getByRole("switch", { name: "Sync on launch" });
    fireEvent.click(control);
    expect(change).toHaveBeenCalledExactlyOnceWith(true, expect.anything());
    expect(control.getAttribute("aria-checked")).toBe("false");
    view.rerender(<ControlledSwitchRow checked change={change} />);
    expect(control.getAttribute("aria-checked")).toBe("true");

    view.rerender(<SwitchRow label="Sync on launch" checked disabled />);
    const disabled = screen.getByRole("switch", { name: "Sync on launch" });
    fireEvent.click(disabled);
    expect(change).toHaveBeenCalledOnce();
    expect(disabled.getAttribute("aria-checked")).toBe("true");
    expect(disabled.hasAttribute("data-disabled")).toBe(true);
  });

  it("CommandRow: a native button runs a command", () => {
    const run = vi.fn();
    render(<CommandRow label="Open logs" description="Recent app activity" shortcut="Ctrl L" onClick={run} />);
    const command = screen.getByRole("button", { name: "Open logs Recent app activity" });
    expect(command.tagName).toBe("BUTTON");
    expect(command.getAttribute("type")).toBe("button");
    command.focus();
    expect(document.activeElement).toBe(command);
    fireEvent.click(command);
    expect(run).toHaveBeenCalledOnce();
    expect(screen.getByText("Ctrl L").getAttribute("aria-hidden")).toBe("true");
  });

  it("Collapsible: Tab reaches the trigger, and Enter and Space toggle it", () => {
    render(
      <Collapsible label="Advanced" description="More options">
        <p>Hidden detail</p>
      </Collapsible>,
    );
    const trigger = screen.getByRole("button", { name: "Advanced More options" });
    const panel = document.querySelector("[data-slot=collapsible-panel]");
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(panel?.hasAttribute("hidden"), "a closed panel is hidden").toBe(true);
    expect(trigger.tabIndex).toBe(0);

    trigger.focus();
    expect(document.activeElement).toBe(trigger);
    // A native button turns Enter and Space into a click; the control relies on
    // that activation, and make suite-live sends the trusted keys.
    fireEvent.keyDown(trigger, { key: "Enter" });
    fireEvent.click(trigger);
    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    expect(trigger.getAttribute("aria-controls")).toBe(panel?.id);
    expect(panel?.hasAttribute("hidden")).toBe(false);
    expect(panel?.textContent).toBe("Hidden detail");

    fireEvent.keyDown(trigger, { key: " " });
    fireEvent.click(trigger);
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(panel?.hasAttribute("hidden")).toBe(true);
    expect(document.activeElement).toBe(trigger);
  });

  it("Collapsible: the indicator follows the trigger's open state", () => {
    render(
      <Collapsible label="Advanced">
        <p>Hidden detail</p>
      </Collapsible>,
    );
    const trigger = screen.getByRole("button", { name: "Advanced" });
    const indicator = document.querySelector("[data-slot=collapsible-indicator]");
    const classes = indicator?.getAttribute("class")?.split(/\s+/) ?? [];
    expect(trigger.classList.contains("group"), "the trigger is the group that owns its open state").toBe(true);
    expect(classes).toContain("group-data-[panel-open]:rotate-90");
    expect(classes, "the indicator must not watch its own attributes").not.toContain("data-[panel-open]:rotate-90");
  });

  it("Collapsible: controlled open follows its prop", () => {
    const change = vi.fn();
    const view = render(
      <Collapsible label="Advanced" open={false} onOpenChange={change}>
        <p>Hidden detail</p>
      </Collapsible>,
    );
    const trigger = screen.getByRole("button", { name: "Advanced" });
    fireEvent.click(trigger);
    expect(change).toHaveBeenCalledExactlyOnceWith(true, expect.anything());
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    view.rerender(
      <Collapsible label="Advanced" open onOpenChange={change}>
        <p>Hidden detail</p>
      </Collapsible>,
    );
    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Hidden detail")).toBeTruthy();
  });

  it("cards and rows pass the shared accessibility checks", async () => {
    render(
      <Card title="Project" description="The shared web look" footer="2 files">
        <PageHeader title="Settings" description="This app" />
        <SectionHeader title="Appearance" level={3} />
        <KeyValues items={items} />
        <SwitchRow label="Notifications" description="Show desktop alerts" defaultChecked />
        <CommandRow label="Open logs" shortcut="Ctrl L" />
        <Collapsible label="Advanced">
          <p>Hidden detail</p>
        </Collapsible>
      </Card>,
    );
    expect((await scanAccessibility()).violations).toEqual([]);
  });
});
