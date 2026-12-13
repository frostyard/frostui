import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { runInNewContext } from "node:vm";

const script = readFileSync(new URL("../suite/desktop/holding.js", import.meta.url), "utf8");

test("TestTheRetryDropsTheFragment", async () => {
  for (const [path, want] of [
    ["/route", "/route"],
    ["/route#", "/route"],
    ["/route#section", "/route"],
    ["/route?q=1#section", "/route?q=1"],
  ]) {
    const origin = "https://app.test";
    const replacements = [];
    let questions = 0;
    await runInNewContext(script, {
      URL,
      location: { href: origin + path, replace: (address) => replacements.push(address) },
      fetch: async (address) => {
        assert.equal(address, "/_suite/admission");
        const state = questions++ === 0 ? "pending" : "installed";
        return { ok: true, text: async () => state };
      },
    });
    assert.equal(questions, 2, path);
    assert.deepEqual(replacements, [origin + want], path);
  }
});
