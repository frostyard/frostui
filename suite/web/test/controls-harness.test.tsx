import { act, render, screen } from "@testing-library/react";
import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { scanAccessibility, setupControlsHarness } from "./controls-harness.js";

function Buttons({ named }: { named: boolean }) {
  return (
    <>
      <button id="inline-action" type="button">
        {named ? "Inline action" : null}
      </button>
      {createPortal(
        <button id="portal-action" type="button">
          {named ? "Portal action" : null}
        </button>,
        document.body,
      )}
    </>
  );
}

describe("accessibility harness", () => {
  setupControlsHarness();

  it("harness: axe catches a known violation", async () => {
    const view = render(<Buttons named={false} />);
    expect(view.container.querySelector("#inline-action")).not.toBeNull();
    expect(view.container.querySelector("#portal-action")).toBeNull();
    expect(document.body.querySelector("#portal-action")).not.toBeNull();

    const options = { runOnly: ["button-name"] };
    const broken = await scanAccessibility(options);
    expect(broken.violations.map(({ id }) => id)).toEqual(["button-name"]);
    expect(broken.violations.flatMap(({ nodes }) => nodes.map(({ target }) => target)).sort()).toEqual([
      ["#inline-action"],
      ["#portal-action"],
    ]);

    view.rerender(<Buttons named />);
    const fixed = await scanAccessibility(options);
    expect(fixed.violations).toEqual([]);
    expect(fixed.incomplete).toEqual([]);
    expect(fixed.passes.map(({ id }) => id)).toEqual(["button-name"]);
    expect(fixed.passes.flatMap(({ nodes }) => nodes.map(({ target }) => target)).sort()).toEqual([
      ["#inline-action"],
      ["#portal-action"],
    ]);
  });
});

function TimedAction() {
  const [enabled, setEnabled] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setEnabled(true), 100);
    return () => clearTimeout(timer);
  }, []);

  return (
    <button type="button" disabled={!enabled}>
      Timed action
    </button>
  );
}

describe("timed controls", () => {
  afterEach(() => {
    expect(vi.isFakeTimers()).toBe(false);
    expect(document.body.childElementCount).toBe(0);
  });
  setupControlsHarness({ fakeTimers: true });

  it("harness: advances the control clock with reduced motion", async () => {
    expect(window.matchMedia("(prefers-reduced-motion: reduce)").matches).toBe(true);
    expect(Date.now()).toBe(0);
    expect(() => scanAccessibility()).toThrow("Switch to real timers");
    render(
      <>
        <TimedAction />
        <Buttons named />
      </>,
    );
    const action = screen.getByRole<HTMLButtonElement>("button", { name: "Timed action" });
    await act(() => vi.advanceTimersByTimeAsync(99));
    expect(action.disabled).toBe(true);
    await act(() => vi.advanceTimersByTimeAsync(1));
    expect(action.disabled).toBe(false);
  });
});
