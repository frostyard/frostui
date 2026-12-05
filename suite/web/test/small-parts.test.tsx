import { Avatar, Badge, CodeBlock, Empty, Loading, Problem, Progress, Spinner } from "@frostyard/frostui/controls";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { controlRules, scanAccessibility, setupControlsHarness } from "./controls-harness.js";

describe("states and small parts", () => {
  setupControlsHarness();
  afterEach(() => vi.restoreAllMocks());

  it("Progress: determinate has aria-valuenow", () => {
    const view = render(<Progress label="Files copied" min={10} max={30} value={15} />);
    const bar = screen.getByRole("progressbar", { name: "Files copied" });
    expect(bar.getAttribute("aria-valuenow")).toBe("15");
    expect(bar.getAttribute("aria-valuemin")).toBe("10");
    expect(bar.getAttribute("aria-valuemax")).toBe("30");
    expect(bar.querySelector<HTMLElement>("[data-slot=progress-indicator]")?.style.width).toBe("25%");
    view.rerender(<Progress label="Files copied" min={10} max={30} value={30} />);
    expect(bar.getAttribute("aria-valuenow")).toBe("30");
    expect(bar.querySelector<HTMLElement>("[data-slot=progress-indicator]")?.style.width).toBe("100%");
    view.rerender(<Progress label="Files copied" value={null} />);
    expect(bar.hasAttribute("aria-valuenow")).toBe(false);
  });

  it("CodeBlock: Copy copies the text and announces it", async () => {
    const text = "  <script>\n\n  echo & ready\n";
    const write = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    const { container } = render(<CodeBlock text={text} />);
    const copy = screen.getByRole("button", { name: "Copy" });
    const status = screen.getByRole("status");
    expect(status.textContent).toBe("");
    expect(container.querySelector("pre > code")?.textContent).toBe(text);
    expect(container.querySelector("script")).toBeNull();

    act(() => copy.focus());
    fireEvent.click(copy);
    await waitFor(() => expect(status.textContent).toBe("Copied"));
    expect(write).toHaveBeenCalledExactlyOnceWith(text);
    expect(document.activeElement).toBe(copy);
    expect(screen.getByRole("status")).toBe(status);
  });

  it("CodeBlock: a rejected copy is announced and can be retried", async () => {
    const write = vi.spyOn(navigator.clipboard, "writeText").mockRejectedValueOnce(new Error("Denied"));
    write.mockResolvedValue();
    render(<CodeBlock text="echo ready" />);
    const copy = screen.getByRole("button", { name: "Copy" });
    act(() => copy.focus());
    fireEvent.click(copy);
    await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Could not copy"));
    expect(document.activeElement).toBe(copy);
    fireEvent.click(copy);
    await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Copied"));
  });

  it("Avatar: falls back to initials", () => {
    const view = render(<Avatar name="  Áine Marie Quinn  " />);
    const avatar = screen.getByRole("img", { name: "Áine Marie Quinn" });
    expect(within(avatar).getByText("ÁQ").getAttribute("aria-hidden")).toBe("true");
    view.rerender(<Avatar name="Sable" />);
    expect(screen.getByRole("img", { name: "Sable" }).textContent).toBe("S");
  });

  it("small parts expose their names and pass axe in both schemes", async () => {
    const view = (theme: string) => (
      <section data-theme={theme}>
        <Empty title="No results" description="Try a different search." />
        <Loading label="Fetching results" />
        <Loading label="Loading preview" skeleton />
        <Problem title="Could not load" description="The file is unavailable." />
        <Spinner label="Checking" />
        <Progress label="Sending" value={40} />
        <Progress label="Waiting" value={null} />
        <Badge>Draft</Badge>
        <Avatar name="Áine Quinn" />
        <CodeBlock text="echo ready" />
      </section>
    );
    const { rerender } = render(view("light"));
    expect(screen.getByText("No results")).toBeTruthy();
    expect(screen.getByText("Fetching results").closest("[role=status]")).toBeTruthy();
    expect(screen.getByText("Loading preview").closest("[role=status]")).toBeTruthy();
    expect(screen.getByRole("status", { name: "Checking" })).toBeTruthy();
    expect(screen.getByRole("alert", { name: "Could not load" }).getAttribute("aria-describedby")).toBe(
      screen.getByText("The file is unavailable.").id,
    );
    expect(screen.getByText("Draft").tabIndex).toBe(-1);
    const rules = { runOnly: [...controlRules, "aria-progressbar-name", "image-alt", "role-img-alt"] };
    expect((await scanAccessibility(rules)).violations).toEqual([]);
    rerender(view("dark"));
    expect((await scanAccessibility(rules)).violations).toEqual([]);
  });
});
