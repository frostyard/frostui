// @vitest-environment node
import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { expect, it } from "vitest";

const titles = [
  "desktop: the browser adapter draws no window buttons",
  "desktop: ask in a browser uses the app's dialog and never affirms itself",
  "useChrome: follows the provider's changes",
  "./desktop does not load @wailsio/runtime in a browser",
];

it("P4-S1: exact plan titles select all four desktop cases", () => {
  const vitest = fileURLToPath(new URL("vitest.mjs", import.meta.resolve("vitest/package.json")));
  const alternatives = titles.map((title) => title.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).join("|");
  const selector = `(?:^| > )(?:${alternatives})$`;
  const output = execFileSync(
    process.execPath,
    [vitest, "list", "test/desktop.test.tsx", "test/desktop-bundle.test.ts", "--json", "-t", selector],
    { encoding: "utf8" },
  );
  const selected = JSON.parse(output) as { name: string }[];
  expect(selected.map(({ name }) => name.split(" > ").at(-1)).sort()).toEqual([...titles].sort());
});
