// @vitest-environment node
import { join } from "node:path";
import { build, normalizePath, type Plugin } from "vite";
import { expect, it, vi } from "vitest";

const root = join(import.meta.dirname, "../fixtures/look-only");
const entry = normalizePath(join(root, "main.ts"));
const kit = normalizePath(join(root, "../../src"));
const allowedSources = new Set([
  entry,
  normalizePath(join(root, "index.html")),
  ...["theme.ts", "tokens.css", "theme.css", "accents.css", "base.css", "fonts.css"].map((file) => `${kit}/${file}`),
  "\0vite/modulepreload-polyfill.js",
  "\0vite/preload-helper.js",
]);

function allowedSource(id: string): boolean {
  return (
    allowedSources.has(normalizePath(id)) ||
    /\/node_modules\/@fontsource-variable\/inter\/(?:index\.css|files\/inter-[\w-]+\.woff2?)$/.test(normalizePath(id))
  );
}

async function buildLook(plugins: Plugin[] = []) {
  const unexpected = new Set<string>();
  const workerFiles = new Set<string>();
  const audit = (worker: boolean): Plugin => ({
    name: "audit-look-only",
    moduleParsed(module) {
      if (!allowedSource(module.id)) unexpected.add(module.id);
    },
    generateBundle(_options, output) {
      const chunks = Object.values(output).filter((file) => file.type === "chunk");
      const names = new Set(chunks.map((chunk) => chunk.fileName));
      for (const chunk of chunks) {
        if (worker) workerFiles.add(chunk.fileName);
        for (const id of Object.keys(chunk.modules)) {
          if (!allowedSource(id)) unexpected.add(id);
        }
        for (const id of [...chunk.imports, ...chunk.dynamicImports]) {
          if (!names.has(id)) unexpected.add(id);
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
      plugins: [...plugins, audit(false)],
      worker: { plugins: () => [audit(true)] },
      build: { write: false, minify: true },
    });
    const output = (Array.isArray(result) ? result : [result]).flatMap((report) =>
      "output" in report ? report.output : [],
    );
    for (const file of output) {
      if (file.type === "asset" && !/\.(?:html|css|woff2?)$/.test(file.fileName) && !workerFiles.has(file.fileName)) {
        unexpected.add(file.fileName);
      }
    }
    return { output, unexpected: [...unexpected], workerFiles };
  } finally {
    vi.unstubAllEnvs();
  }
}

it("look-only bundle has no react, base-ui or wails code", async () => {
  const { output, unexpected } = await buildLook();
  const chunks = output.filter((file) => file.type === "chunk");
  expect(chunks.some((chunk) => chunk.isEntry && chunk.code.length > 0)).toBe(true);
  const moduleIds = chunks.flatMap((chunk) => Object.keys(chunk.modules));
  expect(moduleIds).toEqual(expect.arrayContaining([entry, `${kit}/theme.ts`]));
  expect(
    output.some(
      (file) =>
        file.type === "asset" &&
        file.fileName.endsWith(".css") &&
        typeof file.source === "string" &&
        file.source.includes("--bg-window"),
    ),
  ).toBe(true);
  expect(unexpected).toEqual([]);
});

it.each([
  ["local generated bindings", "./bindings/app.js", /\/bindings\/app\.js$/],
  ["vendored runtime", "./vendor/desktop.js", /\/vendor\/desktop\.js$/],
  ["external Wails runtime", "/wails/runtime.js", /^\/wails\/runtime\.js$/],
  ["Base UI", "@base-ui/react/csp-provider", /\/node_modules\/@base-ui\/react\//],
  ["resizable panels", "react-resizable-panels", /\/node_modules\/react-resizable-panels\//],
  ["React", "react", /\/node_modules\/react\//],
] as const)("rejects %s in real production output", async (_name, source, expected) => {
  const localPath = normalizePath(join(root, source));
  const { unexpected } = await buildLook([
    {
      name: "contaminate-look",
      resolveId(id) {
        if (id === "/wails/runtime.js") return { id, external: true };
        if (source.startsWith("./") && id === source) return localPath;
        return null;
      },
      load(id) {
        if (id === localPath) return 'export const probe = "fixture";';
        return null;
      },
      transform(contents, id) {
        if (id !== entry) return;
        return `${contents}\nimport * as probe from ${JSON.stringify(source)}; console.log(probe);`;
      },
    },
  ]);
  expect(unexpected).toEqual(expect.arrayContaining([expect.stringMatching(expected)]));
});

it("rejects React in emitted worker JavaScript", async () => {
  const worker = normalizePath(join(import.meta.dirname, "fixtures/look-react-worker.ts"));
  const { output, unexpected, workerFiles } = await buildLook([
    {
      name: "include-worker",
      transform(contents, id) {
        if (id === entry) return `${contents}\nimport Worker from "${worker}?worker"; new Worker();`;
        return null;
      },
    },
  ]);
  expect(
    output.some(
      (file) =>
        file.type === "asset" &&
        workerFiles.has(file.fileName) &&
        file.fileName.endsWith(".js") &&
        file.source.length > 0,
    ),
  ).toBe(true);
  expect(unexpected).toEqual(expect.arrayContaining([expect.stringMatching(/\/node_modules\/react\//)]));
});
