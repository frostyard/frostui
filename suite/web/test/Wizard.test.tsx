import { DesktopProvider, type Step, Wizard, type WizardProps } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import { setupControlsHarness } from "./controls-harness.js";
import { blocks, read } from "./css.js";

setupControlsHarness();

const steps = [
  { id: "details", label: "Details", state: "done" },
  { id: "review", label: "Review", state: "waiting" },
  { id: "apply", label: "Apply", state: "running" },
  { id: "check", label: "Check", state: "failed" },
  { id: "notify", label: "Notify", state: "skipped" },
] as const satisfies readonly Step[];

const labels = { steps: "Setup steps", progress: "Page progress", back: "Back", next: "Next", cancel: "Cancel" };

function renderWizard(props: Partial<WizardProps> = {}) {
  render(
    <DesktopProvider>
      <Wizard
        windowTitle="Setup"
        title="Details"
        steps={steps}
        activeStepId="details"
        labels={labels}
        onBack={() => {}}
        onNext={() => {}}
        onCancel={() => {}}
        {...props}
      >
        <input aria-label="Device name" />
      </Wizard>
    </DesktopProvider>,
  );
}

function Setup() {
  const [reviewing, setReviewing] = useState(false);
  const [name, setName] = useState("");
  return (
    <DesktopProvider>
      <Wizard
        windowTitle="Setup"
        title={reviewing ? "Review" : "Details"}
        description={reviewing ? "Check your settings." : "Name the device."}
        hero={reviewing ? undefined : <p>Find this device by name on your network.</p>}
        steps={steps}
        activeStepId={reviewing ? "review" : "details"}
        labels={labels}
        onBack={() => setReviewing(false)}
        onNext={() => setReviewing(true)}
        onCancel={() => {}}
      >
        {reviewing ? (
          <p>Device: {name}</p>
        ) : (
          <input aria-label="Device name" value={name} onChange={(event) => setName(event.currentTarget.value)} />
        )}
      </Wizard>
    </DesktopProvider>
  );
}

it("Wizard: the TitleBar holds the window title separately from the page heading", () => {
  renderWizard({ windowTitle: "Device setup", title: "Connection details" });
  const heading = screen.getByRole("heading", { name: "Connection details" });
  const titleBar = heading.closest('[data-slot="wizard"]')?.querySelector('[data-slot="title-bar"]');
  expect(titleBar?.textContent).toBe("Device setup");
  expect(titleBar?.contains(heading)).toBe(false);
});

it("Wizard: the rail stacks above the page at frame widths of 599px or less", () => {
  const narrowBody = blocks(
    read("controls.css"),
    /@container\s*\(\s*width\s*<=\s*599px\s*\)\s*\{\s*\.frostui-wizard-body\s*\{/,
  );
  expect(narrowBody).toHaveLength(1);
  expect(narrowBody[0]).toMatch(/(?:^|;)\s*grid-template-columns:\s*minmax\(\s*0\s*,\s*1fr\s*\)\s*;/);
});

it("Wizard: Back keeps entered values", () => {
  render(<Setup />);
  const details = screen.getByRole("textbox", { name: "Device name" });
  expect(screen.getByText("Name the device.")).toBeTruthy();
  expect(screen.getByText("Find this device by name on your network.")).toBeTruthy();
  fireEvent.change(details, { target: { value: "Workshop" } });
  fireEvent.click(screen.getByRole("button", { name: "Next" }));

  expect(screen.getByRole("heading", { name: "Review" })).toBeTruthy();
  expect(screen.getByText("Device: Workshop")).toBeTruthy();
  expect(screen.queryByRole("textbox")).toBeNull();
  const dots = screen.getByRole("list", { name: labels.progress });
  expect(
    within(dots)
      .getAllByRole("listitem")
      .map((dot) => dot.getAttribute("aria-current")),
  ).toEqual([null, "step", null, null, null]);

  fireEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(screen.getByRole("heading", { name: "Details" })).toBeTruthy();
  expect(screen.getByDisplayValue("Workshop")).not.toBe(details);
  expect(within(dots).getAllByRole("listitem")[0]?.getAttribute("aria-current")).toBe("step");
});

it("Wizard: keyboard moves through the footer", () => {
  const onCancel = vi.fn();
  renderWizard({ onCancel });
  // The live WebKit fixture presses Tab and Shift+Tab. Happy DOM checks
  // the native focusable controls and DOM order that the browser uses.
  const footer = screen.getByRole("contentinfo");
  const buttons = within(footer).getAllByRole("button") as HTMLButtonElement[];
  expect(buttons.map((button) => [button.tagName, button.textContent, button.tabIndex, button.disabled])).toEqual([
    ["BUTTON", "Back", 0, false],
    ["BUTTON", "Next", 0, false],
    ["BUTTON", "Cancel", 0, false],
  ]);
  expect(footer.querySelectorAll(":is(a[href], button, input, select, textarea, [tabindex])")).toHaveLength(3);
  fireEvent.click(within(footer).getByRole("button", { name: "Cancel" }));
  expect(onCancel).toHaveBeenCalledOnce();
});

it("Wizard: the rail shows each step's state", () => {
  renderWizard();
  const rail = within(screen.getByRole("list", { name: labels.steps }));
  const rows = rail.getAllByRole("listitem");
  expect(rows.map((row) => row.dataset.state)).toEqual(steps.map((step) => step.state));
  expect(rows.map((row) => Array.from(row.children, (part) => part.textContent))).toEqual([
    ["Details", "Done"],
    ["Review", "Waiting"],
    ["Apply", "Running"],
    ["Check", "Failed"],
    ["Notify", "Skipped"],
  ]);
});
