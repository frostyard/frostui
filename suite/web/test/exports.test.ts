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
};
const snapshot = JSON.parse(readFileSync(join(root, "test", "api-snapshot.json"), "utf8")) as {
  exports: Record<string, string | { types: string; default: string }>;
  reactApi: Record<string, string>;
  packedFiles: string[];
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
    expect(reactDeclarations()).toEqual(snapshot.reactApi);
  });

  it("keep every 0.7.0 export path", () => {
    expect(pkg.exports).toEqual({
      ...snapshot.exports,
      "./controls.css": "./src/controls.css",
      "./controls": { types: "./src/controls/index.tsx", default: "./src/controls/index.tsx" },
    });
    for (const target of Object.values(pkg.exports)) {
      for (const file of typeof target === "string" ? [target] : [target.types, target.default]) {
        expect(existsSync(join(root, file)), `${file} is missing`).toBe(true);
      }
    }
  });

  it("ship the suite's 0.7.0 paths and the controls bridge files", () => {
    expect(packedFiles()).toEqual(
      [
        ...snapshot.packedFiles,
        "LICENSE",
        "NOTICE",
        "LICENSES/base-ui.txt",
        "LICENSES/shadcn-ui.txt",
        "src/controls.css",
        "src/controls/UPSTREAM.md",
        "src/controls/Alert.tsx",
        "src/controls/Avatar.tsx",
        "src/controls/Badge.tsx",
        "src/controls/Button.tsx",
        "src/controls/Choices.tsx",
        "src/controls/CodeBlock.tsx",
        "src/controls/ConfirmDialog.tsx",
        "src/controls/Dialog.tsx",
        "src/controls/Drawer.tsx",
        "src/controls/Sheet.tsx",
        "src/controls/modal.ts",
        "src/controls/Field.tsx",
        "src/controls/Menus.tsx",
        "src/controls/Progress.tsx",
        "src/controls/Select.tsx",
        "src/controls/States.tsx",
        "src/controls/TextEntry.tsx",
        "src/controls/Toast.tsx",
        "src/controls/Tooltip.tsx",
        "src/controls/form-classes.ts",
        "src/controls/portal.tsx",
        "src/controls/index.tsx",
      ].sort(),
    );
  });
});
