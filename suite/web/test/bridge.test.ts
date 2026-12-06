import { describe, expect, it } from "vitest";
import { blocks, declarations, merge, read, readRoot, sources, union } from "./css.js";

const stylesheet = read("controls.css");
const aliases = merge(blocks(stylesheet, /:where\(:root, \[data-theme\]\)\s*\{/));
const utilities = merge(blocks(stylesheet, /@theme inline\s*\{/));
const bridge = declarations(stylesheet);
// Wails reads this scoped TitleBar property for drag hit-testing. The bridge
// checks below still cover every other custom property in controls.css.
const windowDrag = bridge.get("--wails-draggable");
bridge.delete("--wails-draggable");
const copies = sources()
  .filter((name) => name.startsWith("controls/") && /\.(?:css|[jt]sx?)$/.test(name))
  .map((name) => ({ name, source: read(name) }));

const colorUtility = /(?:bg|text|border|ring(?:-offset)?|outline|fill|stroke|decoration|accent|shadow|from|via|to)/;
const spacingUtility =
  /(?:h|w|size|min-[hw]|max-[hw]|[pm][xytrblse]?|(?:gap|inset|space)(?:-[xy])?|translate(?:-[xyz])?)/;
const radiusUtility = /rounded(?:-[trblse]{1,2})?/;

function unmapped(source: string, theme = utilities): string[] {
  const variables = [...source.matchAll(/--ui-[a-z0-9-]+/g)].map(([name]) => name);
  // Check each class against its own Tailwind namespace, including negative spacing.
  const missingClasses = [
    ["color", colorUtility.source],
    ["spacing", `-?${spacingUtility.source}`],
    ["radius", radiusUtility.source],
  ].flatMap(([namespace, classPrefix]) => {
    const pattern = new RegExp(`(?<![\\w-])${classPrefix}-ui-([a-z0-9-]+)`, "g");
    return [...source.matchAll(pattern)]
      .filter(([, suffix]) => !theme.has(`--${namespace}-ui-${suffix}`))
      .map(([name]) => name);
  });
  return [...new Set([...variables.filter((name) => !aliases.has(name)), ...missingClasses])];
}

const semanticColors = new Set(
  (
    "transparent currentcolor current inherit initial unset revert revert-layer none " +
    "accentcolor accentcolortext activetext buttonborder buttonface buttontext canvas canvastext " +
    "field fieldtext graytext highlight highlighttext linktext mark marktext selecteditem selecteditemtext visitedtext"
  ).split(" "),
);

function namedColors(source: string, css: boolean): string[] {
  // Tailwind encodes spaces as underscores. Inspect each word in composites
  // such as a gradient or a shadow, skipping CSS custom-property names.
  const arbitrary = /(?<![\w-])(?:[\w-]+-)?\[([^\]\n]+)\]/g;
  const inline = /(?<![\w-])(?:color|[a-z]+Color|fill|stroke)["']?\s*:\s*(["'])([a-z]+)\1/gi;
  const declaration =
    /(?:^|[;{])\s*(?:--[\w-]+|color|[\w-]*color|background(?:-image)?|(?:box|text)-shadow|border(?:-[\w-]+)?|outline|fill|stroke)\s*:\s*([^;}]+)/gi;
  const words = (value: string) => value.match(/(?:--|[a-z])[a-z\d-]*/gi) ?? [];
  const candidates = [
    ...[...source.matchAll(arbitrary)].flatMap(([match, value]) =>
      words((value ?? "").replaceAll("_", " ")).map((word) => ({ match, value: word })),
    ),
    ...[...source.matchAll(inline)].map(([match, , value]) => ({ match, value })),
    ...(css
      ? [...source.matchAll(declaration)].flatMap(([, value]) =>
          words(value ?? "").map((word) => ({ match: word, value: word })),
        )
      : []),
  ];
  // Use the test DOM's CSS parser to distinguish color names from other single-word values.
  const style = document.createElement("span").style;
  return candidates.flatMap(({ match, value }) => {
    if (!value || semanticColors.has(value.toLowerCase())) return [];
    style.color = "";
    style.color = value;
    return style.color ? [match] : [];
  });
}

function rawValues(source: string, css = false): string[] {
  // Detect literal CSS values and stock Tailwind palette/size utilities.
  const cssLiterals =
    /#[\da-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color|color-mix)\(|-?(?:\d+(?:\.\d+)?|\.\d+)(?:px|r?em|r?(?:lh|ch|ex)|pt|cm|mm|v[wh]|vmin|vmax|[dls]v[wh])\b/gi;
  const stockColors = new RegExp(`(?<![\\w-])${colorUtility.source}-(?:black|white|[a-z]+-(?:50|[1-9]00|950))\\b`, "g");
  const namedScale = /(?:[2-9]?xs|sm|md|base|lg|[2-9]?xl)/;
  const numericSize = /(?:px|[1-9]\d*(?:\.\d+)?|0\.\d+)/;
  const numericUtility = `(?:${spacingUtility.source}|${radiusUtility.source}|top|right|bottom|left|text|leading|border|outline|ring)`;
  const namedUtility = `(?:${radiusUtility.source}|text|(?:min-|max-)?w|size|(?:inset-|drop-)?shadow)`;
  const sizeClasses = [
    `-?${numericUtility}-${numericSize.source}`,
    `${namedUtility}-${namedScale.source}`,
    "max-w-prose",
    "leading-(?:none|tight|snug|normal|relaxed|loose)",
    "tracking-(?:tighter|tight|normal|wide|wider|widest)",
  ];
  // Slash fractions are relative for these namespaces. Keep screening a
  // numeric width with a non-fraction suffix and sizes outside these classes.
  source = source.replace(
    /(?<![\w-])-?(?:[wh]|(?:min|max)-[wh]|size|basis|inset(?:-[xy])?|top|right|bottom|left|translate-[xy])-\d+\/[1-9]\d*(?![\w.%-])/g,
    "",
  );
  const stockSizes = new RegExp(`(?<![\\w-])(?:${sizeClasses.join("|")})(?![\\w.-])`, "g");
  const numericStyle =
    /\b(?:width|height|(?:min|max)(?:Width|Height)|padding\w*|margin\w*|(?:row|column)Gap|gap|fontSize|lineHeight|borderRadius|borderWidth)\s*:\s*-?(?:[1-9]\d*|0?\.\d+)(?![\w.])/g;
  return [
    ...[cssLiterals, stockColors, stockSizes, numericStyle].flatMap((pattern) => source.match(pattern) ?? []),
    ...namedColors(source, css),
  ];
}

describe("controls bridge", () => {
  it("bridge: every --ui variable used by a copy is defined", () => {
    for (const copy of copies) expect(unmapped(copy.source), copy.name).toEqual([]);
    expect(unmapped(readRoot("test/fixtures/bridge-unmapped.txt"))).toEqual([
      "--ui-absent",
      "bg-ui-missing",
      "-mt-ui-missing",
      "rounded-ui-missing",
      "rounded-t-ui-missing",
    ]);
  });

  it("bridge: copies hold no raw color or size", () => {
    for (const copy of copies) expect(rawValues(copy.source, copy.name.endsWith(".css")), copy.name).toEqual([]);
    expect(rawValues(readRoot("test/fixtures/bridge-raw.txt")).sort()).toEqual(
      [
        "#aabbcc",
        "-mt-2",
        "12rem",
        "13px",
        "3px",
        'backgroundColor: "tomato"',
        "bg-[tomato]",
        "bg-[white]",
        "bg-black",
        "bg-red-500",
        'color: "red"',
        "gap-1.5",
        "h-8",
        "leading-none",
        "max-w-lg",
        "p-0.5",
        "padding: 11",
        "rgb(",
        "rounded-lg",
        "rounded-md",
        "shadow-md",
        "size-4",
        "text-[rebeccapurple]",
        "tracking-tight",
        "translate-y-1",
      ].sort(),
    );
  });

  it("bridge: semantic utilities and layout keywords are allowed", () => {
    const source = `<div className="flex w-full min-w-0 bg-ui-primary text-ui-primary-foreground
      hover:bg-ui-hover focus-visible:ring-ui-ring border-ui-border h-ui-control-h
      min-h-ui-row-h px-ui-pad-x -mt-ui-pad-x shadow-popover top-[50%]
      bg-transparent text-current bg-[transparent] text-[currentColor] ring-[current]
      fill-[inherit] stroke-[none] border-[initial] outline-[unset] text-[wrap]"
      style={{ width: "50%", color: "currentColor", backgroundColor: "transparent",
        borderColor: "inherit", outlineColor: "initial", caretColor: "unset", fill: "none" }} />`;
    expect(rawValues(source)).toEqual([]);
    expect(unmapped(source)).toEqual([]);
    const withRadius = new Map([...utilities, ["--radius-ui-example", "var(--ui-example)"]]);
    expect(unmapped("rounded-ui-example rounded-t-ui-example -mt-ui-pad-x", withRadius)).toEqual([]);
    expect(unmapped("rounded-ui-control-h")).toEqual(["rounded-ui-control-h"]);
  });

  it("checks copied CSS and composite arbitrary colors", () => {
    expect(rawValues(readRoot("test/fixtures/bridge-colors.css.txt"), true)).toEqual([
      "bg-[linear-gradient(tomato,var(--ui-primary))]",
      "shadow-[0_0_rebeccapurple]",
      "[background-image:linear-gradient(orange,var(--ui-primary))]",
      "tomato",
      "rebeccapurple",
      "orchid",
    ]);
    expect(rawValues("w-1/2 -translate-x-1/2 top-[50%] bg-[Canvas] text-[CanvasText]")).toEqual([]);
    expect(rawValues("w-1/2 w-6 -translate-x-4")).toEqual(["w-6", "-translate-x-4"]);
  });

  it("bridge: existing utilities keep their meaning", () => {
    const lookTheme = declarations(read("theme.css"));
    const lookTokens = declarations(read("tokens.css"));
    expect(union(lookTheme, bridge).get("--color-primary")).toBe("var(--text-primary)");
    expect(union(lookTokens, bridge).get("--accent")).toBe(lookTokens.get("--accent"));
    expect(lookTokens.has("--accent")).toBe(true);
    for (const name of bridge.keys()) {
      expect(name).toMatch(/^--(?:(?:color|spacing|radius)-)?ui-/);
    }
  });

  it("spec: the bridge table equals controls.css", () => {
    const spec = readRoot("../../docs/specs/suite-web.md");
    const rows = [
      ...spec.matchAll(/^\| `(--ui-[a-z-]+)` \| `(--[a-z-]+)` \| `(--(?:color|spacing|radius)-ui-[a-z-]+)` \|$/gm),
    ];
    const tokens = declarations(read("tokens.css"));
    expect(rows.length).toBeGreaterThan(0);
    expect(rows).toHaveLength(aliases.size);
    expect(rows).toHaveLength(utilities.size);
    expect(windowDrag).toBe("no-drag");
    expect(bridge).toEqual(union(aliases, utilities));
    expect(new Map(rows.map(([, alias, token]) => [alias, `var(${token})`]))).toEqual(aliases);
    expect(new Map(rows.map(([, alias, , utility]) => [utility, `var(${alias})`]))).toEqual(utilities);
    for (const [, , token] of rows) {
      expect(token && tokens.has(token), token).toBe(true);
    }
  });
});
