import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { ControlsProvider, Resizable, SourceList } from "../src/controls/index.js";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

const sections = [
  { id: "current", label: "Current", items: [{ id: "inbox", label: "Inbox", count: 0 }] },
  {
    id: "saved",
    label: "Saved",
    items: [
      { id: "archive", label: "Archive" },
      { id: "old", label: "Old", disabled: true },
    ],
  },
];

function panes(left: number) {
  return [
    { id: "sources", size: left, minSize: 30, children: "Sources", resizeLabel: "Resize sources" },
    { id: "detail", size: 100 - left, minSize: 25, children: "Detail", resizeLabel: "Resize detail" },
  ];
}

function App({ size, report }: { size: number; report: (sizes: Record<string, number>) => void }) {
  const [accepted, setAccepted] = useState<number>();
  return (
    <Resizable
      panes={panes(accepted ?? size)}
      onSizesChange={(sizes) => {
        report(sizes);
        setAccepted(sizes.sources);
      }}
    />
  );
}

describe("Panes and source list", () => {
  setupControlsHarness();

  it("Resizable: keyboard resize and min sizes from props", () => {
    // Happy DOM has no layout. Give the two flexible panels measurable widths
    // so the actual library registers a laid-out group and handles the keys.
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const report = vi.fn();
      const { rerender, unmount } = render(<App size={50} report={report} />);
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      expect(handle.getAttribute("aria-valuenow")).toBe("50");
      expect(report).not.toHaveBeenCalled();
      rerender(<App size={60} report={report} />);
      expect(handle.getAttribute("aria-valuenow"), "app size is applied after mount").toBe("60");
      expect(report).not.toHaveBeenCalled();
      handle.focus();
      fireEvent.keyDown(handle, { key: "ArrowLeft" });
      expect(report).toHaveBeenCalledOnce();
      expect(Number(handle.getAttribute("aria-valuenow"))).toBeLessThan(60);
      fireEvent.keyDown(handle, { key: "Home" });
      expect(handle.getAttribute("aria-valuenow"), "keyboard resize honors the first pane minimum").toBe("30");
      expect(report).toHaveBeenLastCalledWith({ sources: 30, detail: 70 });
      fireEvent.keyDown(handle, { key: "Home" });
      expect(report).toHaveBeenCalledTimes(2);
      fireEvent.keyDown(handle, { key: "End" });
      expect(handle.getAttribute("aria-valuenow"), "keyboard resize honors the second pane minimum").toBe("75");
      expect(report).toHaveBeenLastCalledWith({ sources: 75, detail: 25 });
      expect(report).toHaveBeenCalledTimes(3);
      expect(document.activeElement).toBe(handle);
      unmount();
    } finally {
      width.mockRestore();
    }
  });

  it("Resizable: a declined resize restores the app layout", () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const request = vi.fn();
      const { unmount } = render(<Resizable panes={panes(50)} onSizesChange={request} />);
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      for (let attempt = 0; attempt < 2; attempt++) {
        fireEvent.keyDown(handle, { key: "Home" });
        expect(handle.getAttribute("aria-valuenow"), "declined resize restores the app size").toBe("50");
      }
      expect(request.mock.calls).toEqual([[{ sources: 30, detail: 70 }], [{ sources: 30, detail: 70 }]]);
      unmount();
    } finally {
      width.mockRestore();
    }
  });

  it("SourceList: selection is controlled", () => {
    const request = vi.fn();
    const { rerender } = render(
      <SourceList label="Collections" sections={sections} selectedId="inbox" onSelectionChange={request} />,
    );
    const inbox = screen.getByRole("button", { name: "Inbox", description: "0" });
    const archive = screen.getByRole("button", { name: "Archive" });
    expect(screen.getByRole("list", { name: "Saved" }).contains(archive)).toBe(true);
    expect((screen.getByRole("button", { name: "Old" }) as HTMLButtonElement).disabled).toBe(true);
    archive.focus();
    fireEvent.click(archive);
    expect(request.mock.calls).toEqual([["archive"]]);
    expect(inbox.getAttribute("aria-current"), "declined selection keeps the app's current item").toBe("true");
    expect(archive.hasAttribute("aria-current")).toBe(false);
    expect(document.activeElement).toBe(archive);

    rerender(<SourceList label="Collections" sections={sections} selectedId="archive" onSelectionChange={request} />);
    expect(inbox.hasAttribute("aria-current")).toBe(false);
    expect(archive.getAttribute("aria-current")).toBe("true");
    expect(document.activeElement).toBe(archive);
    expect(request).toHaveBeenCalledOnce();
  });

  it("exposes named controls and does not inject styles", async () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const styles = document.querySelectorAll("style").length;
      const sheets = document.adoptedStyleSheets.length;
      const { unmount } = render(
        <ControlsProvider>
          <Resizable panes={panes(50)} onSizesChange={() => {}} />
          <SourceList label="Collections" sections={sections} selectedId="inbox" onSelectionChange={() => {}} />
        </ControlsProvider>,
      );
      expect(document.querySelectorAll("style")).toHaveLength(styles);
      expect(document.adoptedStyleSheets).toHaveLength(sheets);
      expect((await scanAccessibility()).violations).toEqual([]);
      unmount();
    } finally {
      width.mockRestore();
    }
  });
});
