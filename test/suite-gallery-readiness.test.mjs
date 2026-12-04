import assert from "node:assert/strict";
import { test } from "node:test";
import { waitForLayout } from "../suite/gallery/web/src/readiness.js";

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
