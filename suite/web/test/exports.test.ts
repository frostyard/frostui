// The package's exports against lodge-ui 0.7.0 (docs/specs/suite-web.md,
// Exports): the React API's names and types, every export path, the shipped
// files, and the notices in the actual pack. The snapshot in
// test/api-snapshot.json is lodge ui/v0.7.0's (tag
// 6217d07b950f1a44517495711a56493fed766976); the imported bytes are the
// later approved cut.
import { execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, relative, sep } from "node:path";
import { describe, expect, it } from "vitest";

const root = process.cwd();
const pkg = JSON.parse(readFileSync(join(root, "package.json"), "utf8")) as {
  exports: Record<string, string | { types: string; default: string }>;
  peerDependencies: Record<string, string>;
  peerDependenciesMeta: Record<string, { optional?: boolean }>;
};
const snapshot = JSON.parse(readFileSync(join(root, "test", "api-snapshot.json"), "utf8")) as {
  exports: Record<string, string | { types: string; default: string }>;
  peerDependencies: Record<string, string>;
  peerDependenciesMeta: Record<string, { optional?: boolean }>;
  reactApi: Record<string, string>;
  packedFiles: string[];
  controlsPackedFiles: string[];
  keymapPackedFiles: string[];
  desktopExport: { types: string; default: string };
  desktopPackedFiles: string[];
};

/** declarationFiles returns every .d.ts below dir, keyed by its slash path. */
function declarationFiles(dir: string): Record<string, string> {
  const files: Record<string, string> = {};
  for (const entry of readdirSync(dir, { withFileTypes: true, recursive: true })) {
    if (!entry.isFile() || !entry.name.endsWith(".d.ts")) continue;
    const path = join(entry.parentPath, entry.name);
    files[relative(dir, path).split(sep).join("/")] = readFileSync(path, "utf8");
  }
  return files;
}

/** reactDeclarations compiles ./react and returns its declarations. */
function reactDeclarations(): Record<string, string> {
  const out = mkdtempSync(join(tmpdir(), "frostui-api-"));
  try {
    execFileSync(
      join(root, "node_modules", ".bin", "tsc"),
      [
        "--ignoreConfig",
        "src/react/index.ts",
        "--declaration",
        "--emitDeclarationOnly",
        "--outDir",
        out,
        "--module",
        "esnext",
        "--moduleResolution",
        "bundler",
        "--target",
        "ES2022",
        "--jsx",
        "react-jsx",
        "--strict",
        "--skipLibCheck",
        "--verbatimModuleSyntax",
        "--isolatedModules",
      ],
      { cwd: root },
    );
    return declarationFiles(out);
  } finally {
    rmSync(out, { recursive: true, force: true });
  }
}

/** packedFiles is the path list npm would pack from this package. */
function packedFiles(): string[] {
  const json = execFileSync("npm", ["pack", "--dry-run", "--json", "--ignore-scripts"], {
    cwd: root,
    encoding: "utf8",
  });
  const report = JSON.parse(json) as { files: { path: string }[] }[];
  return report[0]?.files.map((file) => file.path).sort() ?? [];
}

describe("the exports", () => {
  it("exports: ./react's API equals lodge-ui 0.7.0's", () => {
    const declarations = reactDeclarations();
    // TitleBar and WindowControls share this private implementation.
    delete declarations["internal/WindowsCaptionButtons.d.ts"];
    expect(declarations).toEqual(snapshot.reactApi);
  });

  it("keep every 0.7.0 export path", () => {
    expect(pkg.exports).toEqual({
      ...snapshot.exports,
      "./keymap": { types: "./src/keymap.ts", default: "./src/keymap.ts" },
      "./desktop": snapshot.desktopExport,
      "./controls.css": "./src/controls.css",
      "./controls": { types: "./src/controls/index.tsx", default: "./src/controls/index.tsx" },
    });
    for (const target of Object.values(pkg.exports)) {
      for (const file of typeof target === "string" ? [target] : [target.types, target.default]) {
        expect(existsSync(join(root, file)), `${file} is missing`).toBe(true);
      }
    }
  });

  it("ship the suite's 0.7.0 paths and the added controls, key map and desktop adapter", () => {
    expect(packedFiles()).toEqual(
      [
        ...snapshot.packedFiles,
        ...snapshot.controlsPackedFiles,
        ...snapshot.keymapPackedFiles,
        ...snapshot.desktopPackedFiles,
      ].sort(),
    );
  });

  // The published peer ranges are the package's own declaration, not a copy
  // of itself: test/api-snapshot.json holds the expected maps, and comparing
  // each whole map catches an added, removed or reworded peer and a changed
  // optional flag alike.
  it("publish the expected peer ranges", () => {
    expect(pkg.peerDependencies).toStrictEqual(snapshot.peerDependencies);
  });

  it("mark every peer optional", () => {
    expect(pkg.peerDependenciesMeta).toStrictEqual(snapshot.peerDependenciesMeta);
  });
});
