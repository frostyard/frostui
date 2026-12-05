import { act, fireEvent, render, screen } from "@testing-library/react";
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

function panes(left: number, minSize = 30) {
  return [
    { id: "sources", size: left, minSize, children: "Sources", resizeLabel: "Resize sources" },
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

  it("Resizable: keyboard resize and min sizes from props", async () => {
    // Happy DOM has no layout. Give the two flexible panels measurable widths
    // so the actual library registers a laid-out group and handles the keys.
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const report = vi.fn();
      const { rerender, unmount } = render(<App size={50} report={report} />);
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      expect(handle.getAttribute("aria-valuenow")).toBe("50");
      expect(report).not.toHaveBeenCalled();
      await act(async () => rerender(<App size={60} report={report} />));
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

  it("Resizable: a declined resize restores the app layout", async () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const request = vi.fn();
      const { unmount } = render(<Resizable panes={panes(50)} onSizesChange={request} />);
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      for (let attempt = 0; attempt < 2; attempt++) {
        await act(async () => {
          fireEvent.keyDown(handle, { key: "Home" });
        });
        expect(handle.getAttribute("aria-valuenow"), "declined resize restores the app size").toBe("50");
      }
      expect(request.mock.calls).toEqual([[{ sources: 30, detail: 70 }], [{ sources: 30, detail: 70 }]]);
      unmount();
    } finally {
      width.mockRestore();
    }
  });

  it("Resizable: applies app sizes after removal with surviving focus and state", async () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const report = vi.fn();
      const editor = <input aria-label="Draft" defaultValue="Original" />;
      const current = [
        { id: "sources", size: 40, resizeLabel: "Resize sources", children: editor },
        { id: "detail", size: 35, resizeLabel: "Resize detail", children: "Detail" },
        { id: "preview", size: 25, resizeLabel: "Resize preview", children: "Preview" },
      ] as const;
      const { rerender } = render(<Resizable panes={current} onSizesChange={report} />);
      const draft = screen.getByRole("textbox", { name: "Draft" }) as HTMLInputElement;
      draft.focus();
      fireEvent.change(draft, { target: { value: "In progress" } });

      await expect(
        act(async () =>
          rerender(
            <Resizable
              panes={[
                { ...current[0], size: 52 },
                { ...current[1], size: 48 },
              ]}
              onSizesChange={report}
            />,
          ),
        ),
        "removing a pane applies the app layout without an invalid panel layout error",
      ).resolves.toBeUndefined();
      expect(screen.queryByText("Preview")).toBeNull();
      expect(screen.getByRole("separator", { name: "Resize sources" }).getAttribute("aria-valuenow")).toBe("52");
      expect(screen.getByRole("textbox", { name: "Draft" })).toBe(draft);
      expect(document.activeElement).toBe(draft);
      expect(draft.value).toBe("In progress");
      expect(report).not.toHaveBeenCalled();
    } finally {
      width.mockRestore();
    }
  });

  it("Resizable: applies a new size with a lower minimum from the same render", async () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const report = vi.fn();
      const { rerender } = render(<Resizable panes={panes(47, 40)} onSizesChange={report} />);
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      handle.focus();

      await act(async () => rerender(<Resizable panes={panes(20, 10)} onSizesChange={report} />));
      expect(handle.getAttribute("aria-valuenow"), "applies the new size with the new minimum").toBe("20");
      expect(handle.getAttribute("aria-valuemin")).toBe("10");
      expect(document.activeElement).toBe(handle);
      expect(report).not.toHaveBeenCalled();
    } finally {
      width.mockRestore();
    }
  });

  it("Resizable: reintroduced IDs take app sizes over the cached layout", async () => {
    const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(200);
    try {
      const report = vi.fn();
      const { rerender } = render(<Resizable panes={panes(45)} onSizesChange={report} />);
      await act(async () => rerender(<Resizable panes={panes(46)} onSizesChange={report} />));
      expect(screen.getByRole("separator", { name: "Resize sources" }).getAttribute("aria-valuenow")).toBe("46");
      await act(async () =>
        rerender(
          <Resizable
            panes={panes(35).map((pane) => (pane.id === "detail" ? { ...pane, id: "other", children: "Other" } : pane))}
            onSizesChange={report}
          />,
        ),
      );
      await act(async () => rerender(<Resizable panes={panes(52)} onSizesChange={report} />));

      const handle = screen.getByRole("separator", { name: "Resize sources" });
      expect(handle.getAttribute("aria-valuenow"), "applies the app size rather than the cached layout").toBe("52");
      expect(report).not.toHaveBeenCalled();
    } finally {
      width.mockRestore();
    }
  });

  it("Resizable: retries an unmeasured layout even when the library restores the same cached size", async () => {
    let measurable = true;
    const width = vi
      .spyOn(HTMLElement.prototype, "offsetWidth", "get")
      .mockImplementation(() => (measurable ? 200 : 0));
    const measurements = new Map<ResizeObserver, () => void>();
    // Happy DOM cannot deliver geometry changes. Emit a group measurement on demand.
    vi.stubGlobal(
      "ResizeObserver",
      class implements ResizeObserver {
        constructor(onResize: ResizeObserverCallback) {
          this.onResize = onResize;
        }

        private onResize: ResizeObserverCallback;

        observe(target: Element) {
          if (target.hasAttribute("data-group")) {
            measurements.set(this, () => this.onResize([{ target } as ResizeObserverEntry], this));
          }
        }

        unobserve() {
          this.disconnect();
        }

        disconnect() {
          measurements.delete(this);
        }
      },
    );

    try {
      const report = vi.fn();
      const { rerender, unmount } = render(<Resizable panes={panes(45)} onSizesChange={report} />);
      await act(async () => rerender(<Resizable panes={panes(46)} onSizesChange={report} />));
      measurable = false;
      await act(async () => rerender(<Resizable panes={panes(52, 15)} onSizesChange={report} />));

      measurable = true;
      await act(async () => {
        for (const measure of [...measurements.values()]) measure();
      });
      const handle = screen.getByRole("separator", { name: "Resize sources" });
      expect(handle.getAttribute("aria-valuenow"), "applies the pending size when the group can be measured").toBe(
        "52",
      );
      expect(report).not.toHaveBeenCalled();
      unmount();
    } finally {
      vi.unstubAllGlobals();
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
