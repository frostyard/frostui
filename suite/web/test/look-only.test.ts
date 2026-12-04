// @vitest-environment node
import { join } from "node:path";
import { build, normalizePath, type Plugin } from "vite";
import { expect, it, vi } from "vitest";

const root = join(import.meta.dirname, "../fixtures/look-only");
const entry = normalizePath(join(root, "main.ts"));

async function buildLook(plugins: Plugin[] = []) {
  // Vitest sets NODE_ENV=test. Pin it for Vite's dependency resolution, too.
  vi.stubEnv("NODE_ENV", "production");
  try {
    const result = await build({
      root,
      configFile: false,
      envFile: false,
      publicDir: false,
      mode: "production",
      logLevel: "silent",
      plugins,
      build: { write: false, minify: true },
    });
    return (Array.isArray(result) ? result : [result]).flatMap((output) => ("output" in output ? output.output : []));
  } finally {
    vi.unstubAllEnvs();
  }
}

type LookOutput = Awaited<ReturnType<typeof buildLook>>;

function forbiddenModules(output: LookOutput): string[] {
  const ids = output.flatMap((file) =>
    file.type === "chunk" ? [...Object.keys(file.modules), ...file.imports, ...file.dynamicImports] : [],
  );
  return [...new Set(ids)].filter((id) => {
    const path = normalizePath(id).replace(/^\0/, "").split("?")[0] ?? "";
    const forbiddenPackage =
      /(?:^|\/node_modules\/)(?:react(?:-dom|-is|-refresh)?|@base-ui|@base-ui-components|@wailsio|@wailsapp|wails(?:-runtime)?)(?:\/|$)/;
    const wailsBindings = /(?:^|\/)(?:wailsjs|bindings\/github\.com\/wailsapp)(?:\/|$)/;
    return forbiddenPackage.test(path) || wailsBindings.test(path);
  });
}

it("look-only bundle has no react, base-ui or wails code", async () => {
  const output = await buildLook();
  const chunks = output.filter((file) => file.type === "chunk");
  expect(chunks.some((chunk) => chunk.isEntry && chunk.code.length > 0)).toBe(true);
  const moduleIds = chunks.flatMap((chunk) => Object.keys(chunk.modules));
  expect(moduleIds).toEqual(expect.arrayContaining([entry, normalizePath(join(root, "../../src/theme.ts"))]));
  expect(
    output.some(
      (file) =>
        file.type === "asset" &&
        file.fileName.endsWith(".css") &&
        typeof file.source === "string" &&
        file.source.includes("--bg-window"),
    ),
  ).toBe(true);
  expect(forbiddenModules(output)).toEqual([]);
});

it("look-only module check detects React in minified production output", async () => {
  const output = await buildLook([
    {
      name: "test-include-react",
      transform(source, id) {
        if (id !== entry) return null;
        return `${source}
import { version } from "react";
document.documentElement.dataset.reactProbe = version;`;
      },
    },
  ]);
  const contaminated = forbiddenModules(output);
  expect(contaminated).toEqual(
    expect.arrayContaining([expect.stringMatching(/\/node_modules\/react\/cjs\/react\.production\.js$/)]),
  );
});
