import {
  ConnectingScreen,
  ConnectionStatus,
  StatusBar,
  StatusBarItem,
  type Step,
  StepList,
} from "@frostyard/frostui/controls";
import { act, render, screen, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();

const steps: readonly Step[] = [
  { id: "one", label: "Prepare", state: "done", elapsedMs: 65_000 },
  { id: "two", label: "Verify", state: "running" },
  { id: "three", label: "Publish", state: "waiting" },
  { id: "four", label: "Report", state: "failed", elapsedMs: 3000 },
  { id: "five", label: "Archive", state: "skipped" },
];

it("StepList: a running step shows its elapsed time", () => {
  vi.useFakeTimers({ now: 0 });
  const waiting = { id: "two", label: "Verify", state: "waiting" } satisfies Step;
  const running = { ...waiting, state: "running", startedAt: 1000 } satisfies Step;
  const view = render(<StepList label="Steps" steps={[waiting]} />);
  expect(vi.getTimerCount()).toBe(0);

  view.rerender(<StepList label="Steps" steps={[running]} />);
  expect(screen.getByText("Running")).toBeTruthy();
  expect(screen.getByText("0:00").getAttribute("datetime")).toBe("PT0S");
  expect(vi.getTimerCount()).toBe(1);
  act(() => vi.advanceTimersByTime(4000));
  const elapsed = screen.getByText("0:03");
  expect(elapsed.getAttribute("datetime")).toBe("PT3S");
  expect(elapsed.closest("[aria-live], [role=status], [role=alert]")).toBeNull();

  const done = { ...running, state: "done", elapsedMs: 4000 } satisfies Step;
  view.rerender(<StepList label="Steps" steps={[done]} />);
  expect(vi.getTimerCount()).toBe(0);
  act(() => vi.advanceTimersByTime(5000));
  expect(screen.getByText("0:04")).toBeTruthy();

  const retry = { ...running, startedAt: 9000 };
  view.rerender(<StepList label="Steps" steps={[retry, { ...retry, id: "six", label: "Sync" }]} />);
  expect(vi.getTimerCount()).toBe(1);
  act(() => vi.advanceTimersByTime(1000));
  expect(screen.getAllByText("0:01")).toHaveLength(2);
  view.unmount();
  expect(vi.getTimerCount()).toBe(0);
});

it("ConnectionStatus: offline and reconnecting are announced", () => {
  const view = render(<ConnectionStatus state="connected" />);
  const live = screen.getByRole("status");
  expect(live.getAttribute("aria-live")).toBe("polite");
  expect(live.getAttribute("aria-atomic")).toBe("true");
  expect(live.textContent).toBe("Connected");

  for (const [state, text] of [
    ["offline", "Offline"],
    ["reconnecting", "Reconnecting"],
    ["connecting", "Connecting"],
    ["connected", "Connected"],
  ] as const) {
    view.rerender(<ConnectionStatus state={state} />);
    expect(screen.getByRole("status")).toBe(live);
    expect(live.textContent).toBe(text);
  }
});

it("renders the app's ordered states, connecting screen and passive status items and passes axe", async () => {
  const fixture = (theme: string, value: string) => (
    <section data-theme={theme}>
      <button type="button">Before</button>
      <StepList label="Export steps" steps={steps} />
      <ConnectingScreen label="Opening session" description="Waiting for a response." />
      <StatusBar label="Session status">
        <ConnectionStatus state="connecting" labels={{ connecting: "Opening connection" }} />
        <StatusBarItem label="Queue" value={value} />
        <StatusBarItem label="Worker" value="Ready" />
      </StatusBar>
      <button type="button">After</button>
    </section>
  );

  const view = render(fixture("light", "3 pending"));
  const list = screen.getByRole("list", { name: "Export steps" });
  expect(
    within(list)
      .getAllByRole("listitem")
      .map((item) => item.dataset.state),
  ).toEqual(["done", "running", "waiting", "failed", "skipped"]);
  expect(within(list).getByText("1:05")).toBeTruthy();
  expect(within(list).getByText("0:03")).toBeTruthy();
  expect(screen.getByText("Opening session").closest("[role=status]")).toBeTruthy();
  expect(screen.getByText("Waiting for a response.")).toBeTruthy();
  const bar = screen.getByRole("group", { name: "Session status" });
  expect(within(bar).getByRole("status").textContent).toBe("Opening connection");
  expect(within(bar).getByText("3 pending")).toBeTruthy();
  expect(within(bar).getByText("Ready")).toBeTruthy();
  expect([...view.container.querySelectorAll("button, [tabindex], a[href]")]).toEqual(screen.getAllByRole("button"));
  const rules = { runOnly: [...controlRules, "list", "listitem"] };
  expect((await scanAccessibility(rules)).violations).toEqual([]);
  view.rerender(fixture("dark", "0 pending"));
  expect(within(bar).getByText("0 pending")).toBeTruthy();
  expect((await scanAccessibility(rules)).violations).toEqual([]);
});
