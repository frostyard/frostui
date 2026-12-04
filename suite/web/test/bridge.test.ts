import { describe, expect, it } from "vitest";
import { blocks, declarations, merge, read, readRoot, sources, union } from "./css.js";

const stylesheet = read("controls.css");
const aliases = merge(blocks(stylesheet, /:where\(:root, \[data-theme\]\)\s*\{/));
const utilities = merge(blocks(stylesheet, /@theme inline\s*\{/));
const copies = sources()
  .filter((name) => name.startsWith("controls/") && /\.(?:css|[jt]sx?)$/.test(name))
  .map((name) => ({ name, source: read(name) }));

function unmapped(source: string): string[] {
  const variables = [...source.matchAll(/--ui-[a-z0-9-]+/g)].map(([name]) => name);
  // Also check literal Tailwind classes, such as hover:bg-ui-hover or h-ui-row-h.
  const classes = [
    ...source.matchAll(
      /(?<![\w-])(?:(bg|text|border|ring(?:-offset)?|outline|fill|stroke|decoration|accent|shadow|from|via|to)|(h|w|size|min-[hw]|max-[hw]|[pm][xytrblse]?|gap(?:-[xy])?|inset(?:-[xy])?))-ui-([a-z0-9-]+)/g,
    ),
  ];
  const missingClasses = classes
    .filter(([, color, , suffix]) => !utilities.has(`--${color ? "color" : "spacing"}-ui-${suffix}`))
    .map(([name]) => name);
  return [...new Set([...variables.filter((name) => !aliases.has(name)), ...missingClasses])];
}

function rawValues(source: string): string[] {
  // Detect literal CSS values and stock Tailwind palette/size utilities.
  const cssLiterals =
    /#[\da-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color|color-mix)\(|-?(?:\d+(?:\.\d+)?|\.\d+)(?:px|r?em|r?(?:lh|ch|ex)|pt|cm|mm|v[wh]|vmin|vmax|[dls]v[wh])\b/gi;
  const stockColors =
    /(?<![\w-])(?:bg|text|border|ring(?:-offset)?|outline|fill|stroke|decoration|accent|shadow|from|via|to)-(?:black|white|[a-z]+-(?:50|[1-9]00|950))\b/g;
  const stockSizes =
    /(?<![\w-])(?:[pm][xytrblse]?|gap(?:-[xy])?|size|(?:min-|max-)?[wh]|inset(?:-[xy])?|top|right|bottom|left|rounded(?:-[trblse]{1,2})?|text|leading|border|outline|ring)-(?:px|[1-9]\d*(?:\.\d+)?|0\.\d+)(?![\w-])|(?<![\w-])(?:text|rounded(?:-[trblse]{1,2})?|leading)-(?:xs|sm|base|lg|xl|[2-9]xl)\b/g;
  const numericStyle =
    /\b(?:width|height|(?:min|max)(?:Width|Height)|padding\w*|margin\w*|(?:row|column)Gap|gap|fontSize|lineHeight|borderRadius|borderWidth)\s*:\s*-?(?:[1-9]\d*|0?\.\d+)(?![\w.])/g;
  return [cssLiterals, stockColors, stockSizes, numericStyle].flatMap((pattern) => source.match(pattern) ?? []);
}

describe("controls bridge", () => {
  it("bridge: every --ui variable used by a copy is defined", () => {
    for (const copy of copies) expect(unmapped(copy.source), copy.name).toEqual([]);
    expect(unmapped(readRoot("test/fixtures/bridge-unmapped.txt"))).toEqual(["--ui-absent", "bg-ui-missing"]);
  });

  it("bridge: copies hold no raw color or size", () => {
    for (const copy of copies) expect(rawValues(copy.source), copy.name).toEqual([]);
    expect(rawValues(readRoot("test/fixtures/bridge-raw.txt"))).toEqual([
      "#aabbcc",
      "12rem",
      "rgb(",
      "bg-red-500",
      "h-8",
      "padding: 11",
    ]);
  });

  it("bridge: existing utilities keep their meaning", () => {
    const lookTheme = declarations(read("theme.css"));
    const lookTokens = declarations(read("tokens.css"));
    const bridge = declarations(stylesheet);
    expect(union(lookTheme, bridge).get("--color-primary")).toBe("var(--text-primary)");
    expect(union(lookTokens, bridge).get("--accent")).toBe(lookTokens.get("--accent"));
    expect(lookTokens.has("--accent")).toBe(true);
    for (const name of bridge.keys()) {
      expect(name).toMatch(/^--(?:(?:color|spacing)-)?ui-/);
    }
  });

  it("spec: the bridge table equals controls.css", () => {
    const spec = readRoot("../../docs/specs/suite-web.md");
    const rows = [
      ...spec.matchAll(/^\| `(--ui-[a-z-]+)` \| `(--[a-z-]+)` \| `(--(?:color|spacing)-ui-[a-z-]+)` \|$/gm),
    ];
    const tokens = declarations(read("tokens.css"));
    expect(rows.length).toBeGreaterThan(0);
    expect(rows).toHaveLength(aliases.size);
    expect(rows).toHaveLength(utilities.size);
    expect(declarations(stylesheet)).toEqual(union(aliases, utilities));
    expect(new Map(rows.map(([, alias, token]) => [alias, `var(${token})`]))).toEqual(aliases);
    expect(new Map(rows.map(([, alias, , utility]) => [utility, `var(${alias})`]))).toEqual(utilities);
    for (const [, , token] of rows) {
      expect(token && tokens.has(token), token).toBe(true);
    }
  });
});
