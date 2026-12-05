// The suite gallery's cards and rows view: its section name resolves, the
// disclosure is reached with Tab rather than a script focus, and the spec
// keeps the controlled and uncontrolled state wording apart.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const read = (path) => readFileSync(fileURLToPath(new URL(path, import.meta.url)), "utf8");
const gallery = read("../suite/gallery/web/src/cards-and-rows.jsx");
const spec = read("../docs/specs/suite-web.md");

test("cards and rows: every aria-labelledby names an element in the view", () => {
  const ids = new Set([...gallery.matchAll(/\bid="([^"]+)"/g)].map(([, id]) => id));
  const refs = [...gallery.matchAll(/aria-labelledby="([^"]+)"/g)].flatMap(([, value]) => value.split(/\s+/));
  const unresolved = refs.filter((ref) => !ids.has(ref));
  assert.deepEqual(unresolved, [], `unresolved aria-labelledby: ${unresolved.join(", ")}`);
});

test("cards and rows: the section has a direct accessible name", () => {
  assert.match(gallery, /<section aria-label="Cards and rows"/);
});

test("cards and rows: the disclosure is reached with Tab, not a script focus", () => {
  assert.doesNotMatch(gallery, /trigger\(\)\??\.focus\(\)/);
  assert.match(gallery, /before === compact[\s\S]*collapsible-ready/);
});

test("cards and rows: disabled command and disclosure fixtures stay in the view", () => {
  assert.match(gallery, /<Collapsible label="Developer options" disabled>/);
  assert.match(gallery, /<CommandRow label="Clear downloads" disabled \/>/);
  assert.match(gallery, /invalid disabled fixtures/);
  assert.match(gallery, /disabledTrigger\.matches\(":disabled"\)/);
  assert.match(gallery, /inside\(disabledCommand\)/);
});

test("cards and rows: the spec separates controlled and uncontrolled state", () => {
  const start = spec.indexOf("### Cards and rows");
  const end = spec.indexOf("### Button");
  assert.ok(start >= 0 && end > start, "the cards and rows contract is present");
  const section = spec.slice(start, end);
  assert.doesNotMatch(section, /kit holds no content or state of its own/);
  assert.match(section, /uncontrolled `defaultChecked`/);
  assert.match(section, /`defaultOpen`/);
});
