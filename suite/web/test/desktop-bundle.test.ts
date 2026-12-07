// @vitest-environment node
import { join } from "node:path";
import { runInNewContext } from "node:vm";
import { build, normalizePath, type Plugin } from "vite";
import { expect, it, vi } from "vitest";

const root = join(import.meta.dirname, "..");
const entry = normalizePath(join(root, "test/fixtures/desktop-browser.ts"));
const adapter = normalizePath(join(root, "src/desktop/index.ts"));
const runtime = "@wailsio/runtime";
const runtimeModule = "\0fixture-wails-runtime";

async function buildDesktop(plugins: Plugin[] = []) {
  const unexpected = new Set<string>();
  const reached = new Set<string>();
  const audit = (): Plugin => ({
    name: "audit-browser-desktop",
    enforce: "pre",
    resolveId(source) {
      if (source === runtime || source.startsWith(`${runtime}/`)) unexpected.add(source);
      return null;
    },
    moduleParsed(module) {
      const id = normalizePath(module.id);
      reached.add(id);
      if (id !== entry && id !== "\0vite/preload-helper.js" && !id.startsWith(`${root}/src/desktop/`)) {
        unexpected.add(id);
      }
    },
    generateBundle(_options, output) {
      for (const chunk of Object.values(output)) {
        if (chunk.type !== "chunk") continue;
        for (const id of [...chunk.imports, ...chunk.dynamicImports]) {
          if (!Object.hasOwn(output, id)) unexpected.add(id);
        }
      }
    },
  });
  vi.stubEnv("NODE_ENV", "production");
  try {
    const result = await build({
      root,
      configFile: false,
      envFile: false,
      publicDir: false,
      mode: "production",
      logLevel: "silent",
      plugins: [audit(), ...plugins],
      worker: { plugins: () => [audit()] },
      build: { write: false, minify: true, rolldownOptions: { input: entry } },
    });
    const output = (Array.isArray(result) ? result : [result]).flatMap((report) =>
      "output" in report ? report.output : [],
    );
    return { output, unexpected: [...unexpected], reached };
  } finally {
    vi.unstubAllEnvs();
  }
}

async function browserBundle() {
  const { output, unexpected, reached } = await buildDesktop();
  expect(reached).toContain(adapter);
  expect(unexpected).toEqual([]);
  const chunk = output.find((file) => file.type === "chunk" && file.isEntry);
  if (chunk?.type !== "chunk") throw new Error("expected a browser entry chunk");
  const document = { body: { textContent: "" } };
  const window = { top: {}, _wails: { invoke: () => {} } };
  window.top = window;
  runInNewContext(chunk.code, { document, window });
  expect(JSON.parse(document.body.textContent)).toEqual({ isDesktop: false, layout: { left: [], right: [] } });
}

it("./desktop loads no @wailsio/runtime", browserBundle);
it("./desktop does not load @wailsio/runtime in a browser", browserBundle);

it.each([
  ["split", `globalThis.runtimeProbe = () => import("${runtime}");`],
  ["externalized", `import * as probe from "${runtime}"; globalThis.runtimeProbe = probe;`],
  ["tree-shaken", `import { probe } from "${runtime}";`],
])("detects a %s runtime dependency in production", async (mode, injection) => {
  const { output, unexpected } = await buildDesktop([
    {
      name: "add-runtime-probe",
      enforce: "pre",
      resolveId(id) {
        if (id !== runtime) return null;
        return mode === "externalized" ? { id, external: true } : { id: runtimeModule, moduleSideEffects: false };
      },
      load(id) {
        return id === runtimeModule ? 'export const probe = "runtime-probe";' : null;
      },
      transform(code, id) {
        return id === adapter ? `${code}\n${injection}` : null;
      },
    },
  ]);
  expect(unexpected).toContain(runtime);
  const chunks = output.filter((file) => file.type === "chunk");
  if (mode === "split") expect(chunks.some((chunk) => chunk.isDynamicEntry)).toBe(true);
  if (mode === "externalized") expect(chunks.flatMap((chunk) => chunk.imports)).toContain(runtime);
  if (mode === "tree-shaken") {
    expect(chunks.every((chunk) => !chunk.code.includes("runtime-probe") && !chunk.code.includes(runtime))).toBe(true);
  }
});
