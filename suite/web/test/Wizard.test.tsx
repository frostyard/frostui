import { DesktopProvider, type Step, Wizard, type WizardProps } from "@frostyard/frostui/controls";
import { createBrowserDesktop, type Desktop } from "@frostyard/frostui/desktop";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import { setupControlsHarness } from "./controls-harness.js";
import { blocks, read } from "./css.js";

setupControlsHarness();

const railSteps = [
  { id: "details", label: "Details", state: "done" },
  { id: "review", label: "Review", state: "waiting" },
  { id: "apply", label: "Apply", state: "running" },
  { id: "check", label: "Check", state: "failed" },
  { id: "notify", label: "Notify", state: "skipped" },
] as const satisfies readonly Step[];
const steps = railSteps.map((step) => (step.state === "running" ? { ...step, state: "waiting" as const } : step));

const labels = { steps: "Setup steps", progress: "Page progress", back: "Back", next: "Next", cancel: "Cancel" };
const footerActions = ["Back", "Next", "Cancel"] as const;

type Decision = { kind: "allow" } | { kind: "refuse"; reason?: string };
type TestWizardProps = Partial<WizardProps> & {
  canAdvance?: () => Decision | Promise<Decision>;
  canCancel?: () => Decision | Promise<Decision>;
  runningReason?: string;
};

function renderWizard(props: TestWizardProps = {}, desktop: Desktop = createBrowserDesktop()) {
  const fixture = (updates: TestWizardProps = {}) => (
    <DesktopProvider desktop={desktop}>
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
        {...updates}
      >
        <input aria-label="Device name" />
      </Wizard>
    </DesktopProvider>
  );
  const view = render(fixture());
  return { update: (updates: TestWizardProps) => view.rerender(fixture(updates)), unmount: view.unmount };
}

function action(name: "Back" | "Next" | "Cancel") {
  return screen.getByRole<HTMLButtonElement>("button", { name });
}

function deferredDecision() {
  let settle: (decision: Decision) => void = () => {};
  let reject: (error: Error) => void = () => {};
  const promise = new Promise<Decision>((resolve, fail) => {
    settle = resolve;
    reject = fail;
  });
  return { promise, settle, reject, answer: (decision: Decision) => act(async () => settle(decision)) };
}

const wizardTransitions = [
  { change: "page", props: { activeStepId: "review", title: "Review" }, heading: "Review", running: false },
  { change: "running state", props: { steps: railSteps }, heading: "Details", running: true },
];

function expectWizardState(heading: string, running: boolean) {
  expect(screen.getByRole("heading", { name: heading })).toBeTruthy();
  const rail = within(screen.getByRole("list", { name: labels.steps }));
  expect(rail.queryByText("Running") !== null).toBe(running);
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
  renderWizard({ steps: railSteps });
  const rail = within(screen.getByRole("list", { name: labels.steps }));
  const rows = rail.getAllByRole("listitem");
  expect(rows.map((row) => row.dataset.state)).toEqual(railSteps.map((step) => step.state));
  expect(rows.map((row) => Array.from(row.children, (part) => part.textContent))).toEqual([
    ["Details", "Done"],
    ["Review", "Waiting"],
    ["Apply", "Running"],
    ["Check", "Failed"],
    ["Notify", "Skipped"],
  ]);
});

it("Wizard: Next waits for validation and shows its reason", async () => {
  const first = deferredDecision();
  const second = deferredDecision();
  const stale = deferredDecision();
  const allow = deferredDecision();
  const canAdvance = vi
    .fn()
    .mockReturnValueOnce(first.promise)
    .mockReturnValueOnce(second.promise)
    .mockReturnValueOnce(stale.promise)
    .mockReturnValueOnce(allow.promise);
  const onNext = vi.fn();
  const view = renderWizard({ canAdvance, onNext });
  const next = action("Next");

  fireEvent.click(next);
  fireEvent.click(next);
  expect(canAdvance).toHaveBeenCalledOnce();
  expect(onNext).not.toHaveBeenCalled();
  await first.answer({ kind: "refuse", reason: "Enter a device name." });
  expect(screen.getByRole("alert").textContent).toBe("Enter a device name.");
  expect(onNext).not.toHaveBeenCalled();

  fireEvent.click(next);
  expect(screen.getByRole("alert").textContent).toBe("");
  view.update({ activeStepId: "review" });
  view.update({ activeStepId: "details" });
  fireEvent.click(next);
  await second.answer({ kind: "allow" });
  expect(onNext).not.toHaveBeenCalled();
  expect(next.disabled).toBe(true);
  view.update({ activeStepId: "review" });
  await stale.answer({ kind: "refuse", reason: "Stale validation." });
  expect(screen.getByRole("alert").textContent).toBe("");

  fireEvent.click(next);
  await allow.answer({ kind: "allow" });
  expect(onNext).toHaveBeenCalledOnce();
});

it.each(wizardTransitions)("Wizard: a $change change clears an existing validation reason", async (transition) => {
  const validation = deferredDecision();
  const view = renderWizard({ canAdvance: () => validation.promise });

  fireEvent.click(action("Next"));
  await validation.answer({ kind: "refuse", reason: "Device name is required." });
  expect(screen.getByRole("alert").textContent).toBe("Device name is required.");

  view.update(transition.props);
  expectWizardState(transition.heading, transition.running);
  expect(screen.getByRole("alert").textContent).toBe("");
});

it("Wizard: a rejected validation keeps the page and releases the footer", async () => {
  const validation = deferredDecision();
  const onNext = vi.fn();
  renderWizard({ canAdvance: () => validation.promise, onNext });

  fireEvent.click(action("Next"));
  expect(action("Next").disabled).toBe(true);
  await act(async () => validation.reject(new Error("Validation failed")));

  expect(onNext).not.toHaveBeenCalled();
  expectWizardState("Details", false);
  for (const name of footerActions) expect(action(name).disabled).toBe(false);
});

it("Wizard: a thrown Cancel guard releases the footer for a synchronous allow", async () => {
  const canCancel = vi
    .fn<() => Decision>(() => ({ kind: "allow" }))
    .mockImplementationOnce(() => {
      throw new Error("Cancel policy failed");
    });
  const onCancel = vi.fn();
  renderWizard({ canCancel, onCancel });

  await act(async () => {
    fireEvent.click(action("Cancel"));
  });
  expect(canCancel).toHaveBeenCalledOnce();
  expect(onCancel).not.toHaveBeenCalled();
  expectWizardState("Details", false);
  for (const name of footerActions) expect(action(name).disabled).toBe(false);

  await act(async () => {
    fireEvent.click(action("Cancel"));
  });
  expect(canCancel).toHaveBeenCalledTimes(2);
  expect(onCancel).toHaveBeenCalledOnce();
});

it.each(wizardTransitions)("Wizard: a $change change in the allow batch discards Next", async (transition) => {
  const validation = deferredDecision();
  const onNext = vi.fn();
  const view = renderWizard({ canAdvance: () => validation.promise, onNext });

  fireEvent.click(action("Next"));
  expect(action("Next").disabled).toBe(true);
  await act(async () => {
    validation.settle({ kind: "allow" });
    // Let the awaited guard queue its answer while the outer act still holds the commit.
    await validation.promise;
    view.update(transition.props);
    expectWizardState("Details", false);
    expect(action("Next").disabled).toBe(true);
    expect(onNext).not.toHaveBeenCalled();
  });

  expectWizardState(transition.heading, transition.running);
  expect(action("Next").disabled).toBe(transition.running);
  expect(onNext).not.toHaveBeenCalled();
});

it("Wizard: a running step disables Back, Next and Cancel", async () => {
  const validation = deferredDecision();
  const canAdvance = vi.fn(() => validation.promise);
  const canCancel = vi.fn(() => ({ kind: "allow" }) as const);
  const onBack = vi.fn();
  const onNext = vi.fn();
  const onCancel = vi.fn();
  const view = renderWizard({ canAdvance, canCancel, onBack, onNext, onCancel, steps: railSteps });

  for (const name of footerActions) {
    const button = action(name);
    expect(button.disabled).toBe(true);
    fireEvent.click(button);
  }
  for (const callback of [canAdvance, canCancel, onBack, onNext, onCancel]) {
    expect(callback).not.toHaveBeenCalled();
  }

  view.update({ steps });
  expect(action("Back").disabled).toBe(false);
  fireEvent.click(action("Next"));
  expect(canAdvance).toHaveBeenCalledOnce();
  view.update({ steps: railSteps });
  view.update({ steps });
  await validation.answer({ kind: "allow" });
  expect(onNext).not.toHaveBeenCalled();
  expect(action("Next").disabled).toBe(false);
});

it("Wizard: Cancel does what the app answers", async () => {
  const refusal = deferredDecision();
  const allowance = deferredDecision();
  const abandoned = deferredDecision();
  const canCancel = vi
    .fn()
    .mockReturnValueOnce(refusal.promise)
    .mockReturnValueOnce(allowance.promise)
    .mockReturnValueOnce(abandoned.promise);
  const onCancel = vi.fn();
  const view = renderWizard({ canCancel, onCancel });
  const cancel = action("Cancel");

  fireEvent.click(cancel);
  fireEvent.click(cancel);
  expect(canCancel).toHaveBeenCalledOnce();
  expect(onCancel).not.toHaveBeenCalled();
  await refusal.answer({ kind: "refuse" });
  expect(onCancel).not.toHaveBeenCalled();
  fireEvent.click(cancel);
  await allowance.answer({ kind: "allow" });
  expect(onCancel).toHaveBeenCalledOnce();

  fireEvent.click(cancel);
  expect(canCancel).toHaveBeenCalledTimes(3);
  view.unmount();
  await abandoned.answer({ kind: "allow" });
  expect(onCancel).toHaveBeenCalledOnce();
});

it("Wizard: a close request is refused while a step runs, with the reason", async () => {
  const desktop = createBrowserDesktop();
  const answerClose = vi.spyOn(desktop, "answerClose");
  const runningReason = "Applying settings.";
  const view = renderWizard({ steps: railSteps, runningReason }, desktop);

  const runningClose = desktop.requestClose("titleBar");
  const refusal = { id: 1, kind: "refuse", reason: runningReason };
  expect(answerClose).toHaveBeenNthCalledWith(1, refusal);
  await expect(runningClose).resolves.toEqual(refusal);

  view.update({ steps });
  const idleClose = desktop.requestClose("compositor");
  const allowance = { id: 2, kind: "allow" };
  expect(answerClose).toHaveBeenNthCalledWith(2, allowance);
  await expect(idleClose).resolves.toEqual(allowance);

  view.unmount();
  await expect(desktop.requestClose("appQuit")).resolves.toEqual({ id: 3, kind: "refuse" });
  expect(answerClose).toHaveBeenCalledTimes(2);
});
