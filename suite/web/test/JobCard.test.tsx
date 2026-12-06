import { JobCard, type JobView } from "@frostyard/frostui/controls";
import { render, screen, within } from "@testing-library/react";
import { expect, it } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();

const running: JobView = {
  id: 1,
  title: "Copy files",
  source: "Storage",
  state: "running",
  unstoppable: false,
  fraction: 0.42,
  status: "Copying images",
};

it("JobCard shows a running job's progress", async () => {
  render(<JobCard job={running} />);
  const card = screen.getByRole("group", { name: "Copy files" });
  expect(within(card).getByRole("progressbar", { name: "Copy files progress" }).getAttribute("aria-valuenow")).toBe(
    "42",
  );
  expect(within(card).getByRole("status").textContent).toContain("Copying images");
  await scanAccessibility();
});

it("JobCard makes unknown progress and a later failure accessible", () => {
  const { rerender } = render(<JobCard job={{ ...running, fraction: -1 }} />);
  expect(screen.getByRole("progressbar").hasAttribute("aria-valuenow")).toBe(false);
  rerender(<JobCard job={{ ...running, state: "failed", error: "Storage is full" }} />);
  expect(screen.queryByRole("progressbar")).toBeNull();
  expect(screen.getByRole("status").textContent).toContain("Storage is full");
});
