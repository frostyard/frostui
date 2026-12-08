// @vitest-environment node
import { join } from "node:path";
import { runInNewContext } from "node:vm";
import { build, normalizePath, type Plugin } from "vite";
import { expect, it, vi } from "vitest";

const root = join(import.meta.dirname, "..");
const entry = normalizePath(join(root, "test/fixtures/desktop-browser.ts"));
const adapter = normalizePath(join(root, "src/desktop/index.ts"));
const runtime = "@wailsio/runtime";
const servedRuntime = "/wails/runtime.js";
const runtimeModule = "\0fixture-wails-runtime";
const wailsAdapter = normalizePath(join(root, "src/desktop/wails.ts"));

async function buildDesktop(plugins: Plugin[] = []) {
  const unexpected = new Set<string>();
  const reached = new Set<string>();
  const audit = (): Plugin => ({
    name: "audit-browser-desktop",
    enforce: "pre",
    resolveId(source) {
      if (source === runtime || source.startsWith(`${runtime}/`) || source === servedRuntime) unexpected.add(source);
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

async function browserBundle(plugins?: Plugin[]) {
  const { output, unexpected, reached } = await buildDesktop(plugins);
  expect(reached).toContain(adapter);
  expect(unexpected).toEqual([]);
  const chunk = output.find((file) => file.type === "chunk" && file.isEntry);
  if (chunk?.type !== "chunk") throw new Error("expected a browser entry chunk");
  const document = { body: { textContent: "" } };
  const window = { top: {}, _wails: { invoke: () => {} } };
  window.top = window;
  const attempts = vi.fn(async (_url: string) => ({}));
  // Redirect the emitted dynamic import operation, not the adapter's loader.
  // Static dependencies were already audited by the bundle plugin.
  expect(chunk.code).toContain(servedRuntime);
  const instrumented = chunk.code.replace(/\bimport\s*\(/g, "__import(");
  expect(instrumented).not.toBe(chunk.code);
  await runInNewContext(instrumented, { document, window, __import: attempts });
  expect(JSON.parse(document.body.textContent)).toEqual({ isDesktop: false, layout: { left: [], right: [] } });
  return attempts.mock.calls;
}

it("./desktop does not load @wailsio/runtime in a browser", async () => {
  expect(await browserBundle()).toEqual([]);
});

it("detects an eager call to the actual Wails loader in the browser branch", async () => {
  const attempts = await browserBundle([
    {
      name: "eager-runtime-probe",
      enforce: "pre",
      transform(code, id) {
        return id === wailsAdapter
          ? code.replace(
              "if (os === undefined) return browser;",
              "if (os === undefined) { void load(); return browser; }",
            )
          : null;
      },
    },
  ]);
  expect(attempts).toEqual([[servedRuntime]]);
});

it.each([
  ["split", `globalThis.runtimeProbe = () => import("${runtime}");`],
  ["externalized", `import * as probe from "${runtime}"; globalThis.runtimeProbe = probe;`],
  ["tree-shaken", `import { probe } from "${runtime}";`],
  ["served URL", `import * as probe from "${servedRuntime}"; globalThis.runtimeProbe = probe;`],
])("detects a %s runtime dependency in production", async (mode, injection) => {
  const source = mode === "served URL" ? servedRuntime : runtime;
  const { output, unexpected } = await buildDesktop([
    {
      name: "add-runtime-probe",
      enforce: "pre",
      resolveId(id) {
        if (id !== source) return null;
        return mode === "externalized" || mode === "served URL"
          ? { id, external: true }
          : { id: runtimeModule, moduleSideEffects: false };
      },
      load(id) {
        return id === runtimeModule ? 'export const probe = "runtime-probe";' : null;
      },
      transform(code, id) {
        return id === adapter ? `${code}\n${injection}` : null;
      },
    },
  ]);
  expect(unexpected).toContain(source);
  const chunks = output.filter((file) => file.type === "chunk");
  if (mode === "split") expect(chunks.some((chunk) => chunk.isDynamicEntry)).toBe(true);
  if (mode === "externalized" || mode === "served URL") {
    expect(chunks.flatMap((chunk) => chunk.imports)).toContain(source);
  }
  if (mode === "tree-shaken") {
    expect(chunks.every((chunk) => !chunk.code.includes("runtime-probe") && !chunk.code.includes(runtime))).toBe(true);
  }
});
