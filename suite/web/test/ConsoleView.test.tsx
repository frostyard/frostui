import { type ConsoleLine, ConsoleView } from "@frostyard/frostui/controls";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

setupControlsHarness();

const lines: readonly ConsoleLine[] = [
  { id: 1, level: "command", text: "sync files", time: "09:20:00" },
  { id: 2, level: "error", text: "Permission denied", source: "Sync", time: "09:20:01" },
  { id: 3, level: "error", text: "Disk full", time: "09:20:02" },
  { id: 4, level: "debug", text: "Sync trace", time: "09:20:03" },
];

function shown() {
  return within(screen.getByRole("region", { name: "Console output" }))
    .queryAllByRole("listitem")
    .map((row) => row.textContent);
}

it("ConsoleView: filters by level and text", () => {
  render(<ConsoleView lines={lines} onClear={() => {}} />);
  const filter = screen.getByRole("searchbox", { name: "Filter lines" });
  expect(shown()).toEqual(["09:20:00Command$ sync files", "09:20:01ErrorPermission denied", "09:20:02ErrorDisk full"]);
  fireEvent.change(filter, { target: { value: "  SYNC " } });
  expect(shown()).toEqual(["09:20:00Command$ sync files", "09:20:01ErrorPermission denied"]);
  const command = screen.getByRole("button", { name: "Command" });
  fireEvent.click(command);
  expect(command.getAttribute("aria-pressed")).toBe("false");
  expect(shown()).toEqual(["09:20:01ErrorPermission denied"]);
  fireEvent.click(screen.getByRole("button", { name: "Debug" }));
  expect(shown()).toEqual(["09:20:01ErrorPermission denied", "09:20:03DebugSync trace"]);
  fireEvent.change(filter, { target: { value: "missing" } });
  expect(shown()).toEqual([]);
  expect(screen.getByText("No matching lines")).toBeTruthy();
});

it("ConsoleView: follows shown output until paused and resumes at the newest line", () => {
  const { rerender } = render(<ConsoleView lines={lines.slice(0, 1)} onClear={() => {}} />);
  const output = screen.getByRole("region", { name: "Console output" });
  Object.defineProperty(output, "scrollHeight", { get: () => shown().length * 100 });
  expect(output.tabIndex).toBe(0);
  output.focus();
  expect(document.activeElement).toBe(output);

  rerender(<ConsoleView lines={lines.slice(0, 2)} onClear={() => {}} />);
  expect(output.scrollTop).toBe(200);
  const follow = screen.getByRole("button", { name: "Follow" });
  expect(follow.getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(follow);
  output.scrollTop = 20;
  rerender(<ConsoleView lines={lines} onClear={() => {}} />);
  expect(output.scrollTop).toBe(20);
  expect(follow.getAttribute("aria-pressed")).toBe("false");
  fireEvent.click(follow);
  expect(output.scrollTop).toBe(300);
});

function App({ copy, clear }: { copy: (text: string) => void; clear: () => void }) {
  const [current, setCurrent] = useState(lines);
  return (
    <ConsoleView
      lines={current}
      offeredLevels={["command", "error"]}
      onCopy={copy}
      onClear={() => {
        clear();
        setCurrent([]);
      }}
    />
  );
}

it("ConsoleView: copies shown lines and clears all app-owned output", async () => {
  const copy = vi.fn();
  const clear = vi.fn();
  render(<App copy={copy} clear={clear} />);
  expect(screen.queryByRole("button", { name: "Debug" })).toBeNull();
  fireEvent.change(screen.getByRole("searchbox", { name: "Filter lines" }), { target: { value: "sync" } });
  const copyButton = screen.getByRole<HTMLButtonElement>("button", { name: "Copy shown lines" });
  fireEvent.click(copyButton);
  expect(copy).toHaveBeenCalledWith("09:20:00  Command  sync files\n09:20:01  Error  [Sync] Permission denied\n");
  await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Console copied"));
  expect((await scanAccessibility()).violations).toEqual([]);
  const clearButton = screen.getByRole<HTMLButtonElement>("button", { name: "Clear output" });
  fireEvent.click(clearButton);
  expect(clear).toHaveBeenCalledOnce();
  expect(shown()).toEqual([]);
  expect(screen.getByText("Nothing yet")).toBeTruthy();
  expect(copyButton.disabled).toBe(true);
  expect(clearButton.disabled).toBe(true);
});
