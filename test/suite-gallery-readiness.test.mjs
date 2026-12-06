import assert from "node:assert/strict";
import { test } from "node:test";
import { visibleInWindow, waitForLayout } from "../suite/gallery/web/src/readiness.js";

const ready = { width: 800, height: 380, scale: 1, box: { x: 10, y: 20, width: 50, height: 28 }, font: true };

test("gallery readiness waits through repeated 0x0 frames", async () => {
  let layout = { ...ready, width: 0, height: 0 };
  let advance;
  let reported;
  const result = waitForLayout(
    () => layout,
    () => new Promise((resolve) => { advance = resolve; }),
  ).then((event) => { reported = event; });

  assert.equal(typeof advance, "function", "the first 0x0 sample must request another frame");
  advance();
  await Promise.resolve();
  assert.equal(reported, undefined, "a second 0x0 frame must stay pending");

  layout = ready;
  advance();
  await result;
  assert.equal(reported, "layout 35 34");
});

test("gallery readiness rejects invalid geometry with a populated viewport", async () => {
  for (const [layout, diagnostic] of [
    [{ ...ready, height: 0 }, "800x0 scale=1 button=28 font=true"],
    [{ ...ready, width: 799 }, "799x380 scale=1 button=28 font=true"],
    [{ ...ready, scale: 2 }, "800x380 scale=2 button=28 font=true"],
    [{ ...ready, box: { ...ready.box, height: 27 } }, "800x380 scale=1 button=27 font=true"],
    [{ ...ready, font: false }, "800x380 scale=1 button=28 font=false"],
  ]) {
    const event = await waitForLayout(() => layout, () => assert.fail("invalid layout is terminal"));
    assert.equal(event, `invalid layout ${diagnostic}`);
  }
});

const bounds = { left: 20, top: 30, right: 60, bottom: 50, width: 40, height: 20 };
const child = {};
const cover = {};

for (const { name, rect, hit, expected, points } of [
  { name: "rejects a clipped element", rect: { ...bounds, right: 810, width: 790 }, hit: () => child,
    expected: false, points: [] },
  { name: "rejects a covered element", rect: bounds, hit: (_x, y) => y === 49 ? cover : child,
    expected: false, points: [[40, 31], [40, 49]] },
  { name: "rejects a null element", rect: null, hit: () => child,
    expected: false, points: [] },
  { name: "accepts a visible element", rect: bounds, hit: () => child,
    expected: true, points: [[40, 31], [40, 49]] },
]) {
  test(`gallery visibility ${name}`, (t) => {
    const sampled = [];
    const globals = {
      innerWidth: 800,
      innerHeight: 380,
      document: {
        elementFromPoint(x, y) {
          sampled.push([x, y]);
          return hit(x, y);
        },
      },
    };
    for (const [key, value] of Object.entries(globals)) {
      const original = Object.getOwnPropertyDescriptor(globalThis, key);
      t.after(() => {
        if (original) Object.defineProperty(globalThis, key, original);
        else delete globalThis[key];
      });
      Object.defineProperty(globalThis, key, { configurable: true, value });
    }
    const element = rect && {
      getBoundingClientRect: () => rect,
      contains: (target) => target === child,
    };

    assert.equal(visibleInWindow(element), expected, name);
    assert.deepEqual(sampled, points);
  });
}
