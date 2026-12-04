import { cleanup } from "@testing-library/react";
import axe, { type RunOptions } from "axe-core";
import { afterEach, beforeEach, vi } from "vitest";

/** Register the DOM and clock lifecycle for a group of controls tests. */
export function setupControlsHarness({ fakeTimers = false } = {}): void {
  if (fakeTimers) {
    beforeEach(() => {
      vi.useFakeTimers({ now: 0 });
    });
  }
  afterEach(() => {
    try {
      cleanup();
    } finally {
      if (vi.isFakeTimers()) {
        vi.clearAllTimers();
        vi.useRealTimers();
      }
    }
  });
}

/** Scan the app document, including portals mounted outside the render container. */
export function scanAccessibility(options: RunOptions = {}) {
  if (vi.isFakeTimers()) {
    throw new Error("Switch to real timers before the axe scan so its asynchronous checks can finish.");
  }
  return axe.run(document, options);
}
