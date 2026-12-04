// The token contract (docs/specs/suite-web.md, Tokens): one light block per
// scheme, both dark blocks in step, and the values unchanged from the apps
// the package took them from.
import { describe, expect, it } from "vitest";
import { blocks, merge, read, readRoot, union } from "./css.js";
import { frostmail, frostnotes } from "./fixtures/tokens.js";

const tokensCSS = read("tokens.css");
const accentsCSS = read("accents.css");

// The blocks are found by their preludes as the files write them: the light
// block at the start of a line, the media block indented inside its @media,
// and the attribute blocks at the start of a line.
const tokenLight = merge(blocks(tokensCSS, /^:root \{/m));
const accentLight = merge(blocks(accentsCSS, /^:root \{/m));
const light = union(tokenLight, accentLight);
const darkMedia = merge([
  ...blocks(tokensCSS, /^ {2}:root:not\(\[data-theme="light"\]\) \{/m),
  ...blocks(accentsCSS, /^ {2}:root:not\(\[data-theme="light"\]\) \{/m),
]);
const dark = merge([
  ...blocks(tokensCSS, /^:root\[data-theme="dark"\] \{/m),
  ...blocks(accentsCSS, /^:root\[data-theme="dark"\] \{/m),
]);
const coarse = merge(blocks(tokensCSS, /^ {2}:root \{/m));

// The density tokens are sizes, not colours: the dark blocks do not set
// them, and must not.
const density = ["--control-h", "--row-h", "--pad-x"];
const schemeIndependent = [
  ...density,
  "--focus-ring-width",
  "--focus-ring-offset",
  "--radius-control",
  "--radius-menu-row",
];

const rootScopes = {
  light: /^:root \{/m,
  mediaDark: /@media \(prefers-color-scheme: dark\)\s*\{\s*:root:not\(\[data-theme="light"\]\)\s*\{/,
  explicitDark: /^:root\[data-theme="dark"\]\s*\{/m,
};
const releaseScopes = {
  "tokens.css": {
    ...rootScopes,
    coarse: /@media \(pointer: coarse\)\s*\{\s*:root\s*\{/,
  },
  "accents.css": rootScopes,
  "theme.css": { inline: /^@theme inline \{/m, defaults: /^@theme \{/m },
};

it("tokens: no 0.8.0 token changes its value", () => {
  // Extracted from each defining scope at the peeled suite/v0.8.0 commit.
  // The other two released stylesheets, base.css and fonts.css, define no custom properties.
  const baseline = JSON.parse(readRoot("test/fixtures/suite-v0.8.0-tokens.json")) as {
    files: Record<string, Record<string, Record<string, string>>>;
  };
  for (const [file, scopes] of Object.entries(releaseScopes)) {
    const css = read(file);
    for (const [scope, opener] of Object.entries(scopes)) {
      const expected = baseline.files[file]?.[scope];
      if (!expected || Object.keys(expected).length === 0)
        throw new Error(`Missing release values for ${file} ${scope}`);
      const current = merge(blocks(css, opener));
      for (const [name, value] of Object.entries(expected)) {
        expect(current.get(name), `${file} ${scope}: ${name}`).toBe(value);
      }
    }
  }
});

describe("tokens.css and accents.css", () => {
  it("sets every colour of the light block in both dark blocks, with one value", () => {
    const colours = [...light.keys()].filter((name) => !schemeIndependent.includes(name));
    expect(colours.length).toBeGreaterThan(0);
    for (const name of colours) {
      expect(darkMedia.get(name), `${name} in the media dark block`).toBeDefined();
      expect(dark.get(name), `${name} in the data-theme dark block`).toBeDefined();
      expect(darkMedia.get(name), `${name} agrees between the dark blocks`).toBe(dark.get(name));
    }
  });

  it("carries frostmail's colours unchanged", () => {
    for (const [name, value] of Object.entries(frostmail)) {
      expect(light.get(name), `${name} is in the light block`).toBe(value.light);
      // frostmail does not override every token in the dark; a token it
      // leaves alone keeps its light value, written out here so that both
      // dark blocks are complete.
      const expected = value.dark ?? value.light;
      expect(darkMedia.get(name), `${name} in the media dark block`).toBe(expected);
      expect(dark.get(name), `${name} in the data-theme dark block`).toBe(expected);
    }
  });

  it("carries frostnotes' generic extras unchanged", () => {
    for (const [name, value] of Object.entries(frostnotes)) {
      expect(light.get(name), `${name} is in the light block`).toBe(value.light);
      expect(darkMedia.get(name), `${name} in the media dark block`).toBe(value.dark);
      expect(dark.get(name), `${name} in the data-theme dark block`).toBe(value.dark);
    }
  });

  it("keeps the domain tokens apart, in accents.css only", () => {
    for (const name of ["--flag-1", "--quote-1", "--avatar-0"]) {
      expect(tokenLight.has(name), `${name} is not in tokens.css`).toBe(false);
      expect(accentLight.has(name), `${name} is in accents.css`).toBe(true);
    }
  });

  it("takes the default control radius from rounded-md in every scheme and pointer mode", () => {
    expect(tokenLight.get("--radius-control")).toBe("0.375rem");
    for (const overrides of [darkMedia, dark, coarse]) {
      expect(overrides.has("--radius-control")).toBe(false);
    }
  });

  it("sets the density tokens, and raises them for a coarse pointer", () => {
    for (const name of density) {
      expect(light.get(name), `${name} is in the light block`).toBeDefined();
      expect(coarse.get(name), `${name} is in the coarse block`).toBeDefined();
      expect(coarse.get(name), `${name} is larger for a finger`).not.toBe(light.get(name));
    }
    // Nothing else lives in the coarse block.
    expect([...coarse.keys()].sort()).toEqual([...density].sort());
  });
});
