import { Button } from "@frostyard/frostui/controls";
import { fireEvent, render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

describe("Button", () => {
  setupControlsHarness();

  it("Button: keyboard and focus", () => {
    const onClick = vi.fn();
    const ref = createRef<HTMLButtonElement>();
    render(
      <>
        <Button ref={ref} onClick={onClick}>
          Continue
        </Button>
        <Button disabled onClick={onClick}>
          Unavailable
        </Button>
      </>,
    );
    const button = screen.getByRole<HTMLButtonElement>("button", { name: "Continue" });
    const disabled = screen.getByRole<HTMLButtonElement>("button", { name: "Unavailable" });
    expect(ref.current).toBe(button);
    expect(button.tagName).toBe("BUTTON");
    expect(button.tabIndex).toBe(0);

    button.focus();
    expect(document.activeElement).toBe(button);
    expect(button.classList).toContain("focus-visible:[outline-width:var(--focus-ring-width)]");
    expect(button.classList).toContain("focus-visible:outline-solid");
    expect(button.classList).toContain("focus-visible:outline-ui-ring");
    expect(button.classList).toContain("focus-visible:[outline-offset:var(--focus-ring-offset)]");

    // Happy DOM sends the event handlers, but not the browser's native keyboard click.
    // Standalone buttons must leave Enter and Space to the browser.
    for (const key of ["Enter", " "]) {
      expect(fireEvent.keyDown(button, { key })).toBe(true);
      expect(fireEvent.keyUp(button, { key })).toBe(true);
    }
    expect(onClick).not.toHaveBeenCalled();
    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledTimes(1);

    expect(disabled.disabled).toBe(true);
    disabled.focus();
    expect(document.activeElement).not.toBe(disabled);
    disabled.click();
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("defaults to a non-submit type and preserves explicit form actions", () => {
    render(
      <form>
        <Button>Preview</Button>
        <Button type="submit">Save</Button>
        <Button type="reset">Restore</Button>
      </form>,
    );
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "Preview" }).type).toBe("button");
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "Save" }).type).toBe("submit");
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "Restore" }).type).toBe("reset");
  });

  it("names an icon button with a visible label reference", () => {
    render(
      <>
        <span id="refresh-name">Refresh</span>
        <Button variant="icon" aria-labelledby="refresh-name">
          <span aria-hidden="true">↻</span>
        </Button>
      </>,
    );
    expect(screen.getByRole("button", { name: "Refresh" }).classList).toContain("size-ui-control-h");
  });

  const variants = [
    { variant: "default", name: "Preview", surface: "bg-ui-background", foreground: "text-ui-foreground" },
    { variant: "primary", name: "Save", surface: "bg-ui-primary", foreground: "text-ui-primary-foreground" },
    { variant: "quiet", name: "Cancel", surface: "bg-transparent", foreground: "text-ui-foreground" },
    { variant: "danger", name: "Delete", surface: "bg-ui-destructive", foreground: "text-ui-destructive-foreground" },
    { variant: "icon", name: "Refresh", surface: "bg-transparent", foreground: "text-ui-foreground" },
  ] as const;

  it.each([
    { variant: "default", hover: "enabled:hover:bg-ui-hover" },
    { variant: "primary", hover: "enabled:hover:bg-ui-primary/90" },
    { variant: "quiet", hover: "enabled:hover:bg-ui-hover" },
    { variant: "danger", hover: "enabled:hover:bg-ui-destructive/90" },
    { variant: "icon", hover: "enabled:hover:bg-ui-hover" },
  ] as const)("pins the $variant hover fill and disabled treatment", ({ variant, hover }) => {
    render(
      variant === "icon" ? (
        <Button variant="icon" aria-label="Refresh">
          Refresh
        </Button>
      ) : (
        <Button variant={variant}>{variant}</Button>
      ),
    );
    const button = screen.getByRole("button", { name: variant === "icon" ? "Refresh" : variant });
    expect(button.classList).toContain(hover);
    expect(button.classList).toContain("disabled:pointer-events-none");
    expect(button.classList).toContain("disabled:opacity-50");
  });

  it.each(variants)("axe checks a named $variant button", async ({ variant, name, surface, foreground }) => {
    render(
      variant === "icon" ? (
        <Button variant="icon" aria-label={name}>
          <span aria-hidden="true">↻</span>
        </Button>
      ) : (
        <Button variant={variant}>{name}</Button>
      ),
    );
    const button = screen.getByRole("button", { name });
    expect(button.classList).toContain(surface);
    expect(button.classList).toContain(foreground);
    expect(button.classList).toContain("rounded-ui-control");
    expect(button.classList).toContain(variant === "icon" ? "size-ui-control-h" : "h-ui-control-h");

    // Control-level semantics in Happy DOM. Layout, contrast and target size need the rendered CSS.
    const results = await scanAccessibility();
    expect(results.violations).toEqual([]);
    expect(results.incomplete).toEqual([]);
    expect(results.passes).toContainEqual(expect.objectContaining({ id: "button-name" }));
  });
});
