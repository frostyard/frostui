import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const repo = fileURLToPath(new URL("../", import.meta.url));
const nativeScript = "suite/gallery/native.sh";

function run(t, { platform = "windows", skip = "" } = {}) {
  const root = mkdtempSync(join(tmpdir(), "suite-native-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  for (const dir of ["bin", "suite/web", "suite/gallery/web", "suite/other"]) {
    mkdirSync(join(root, dir), { recursive: true });
  }
  copyFileSync(resolve(repo, nativeScript), join(root, nativeScript));
  writeFileSync(join(root, "Makefile"), "SUITE_MODULES := suite suite/gallery suite/other\n");

  writeFileSync(join(root, "bin", "go"), `#!/bin/bash
set -eu
printf '%s %s %s\\n' "\${PWD#"$FIXTURE"/}" go "$*" >> "$CALLS"
case "$1" in
  env) printf '%s\\n' "$TARGET" ;;
  build) if [[ $SKIP != binary ]]; then printf 'binary' > "$6"; fi ;;
esac
`, { mode: 0o755 });
  writeFileSync(join(root, "bin", "corepack"), `#!/bin/bash
set -eu
printf '%s %s %s\\n' "\${PWD#"$FIXTURE"/}" corepack "$*" >> "$CALLS"
if [[ $2 == run ]]; then
  mkdir -p "$5/assets"
  printf 'html' > "$5/index.html"
  printf 'js' > "$5/assets/index-fixture.js"
  if [[ $SKIP != css ]]; then printf 'css' > "$5/assets/index-fixture.css"; fi
fi
`, { mode: 0o755 });

  const calls = join(root, "calls");
  const result = spawnSync("bash", [nativeScript, join(root, "job output")], {
    cwd: root,
    encoding: "utf8",
    env: {
      ...process.env, PATH: join(root, "bin") + delimiter + process.env.PATH,
      CALLS: calls, FIXTURE: root, TARGET: platform, SKIP: skip,
    },
  });
  assert.ifError(result.error);
  return { ...result, calls: readFileSync(calls, "utf8").split("\n") };
}

test("native suite gate checks every listed module and builds both gallery outputs", (t) => {
  const result = run(t);
  assert.equal(result.status, 0, result.stderr);
  assert.deepEqual(result.calls.slice(0, 6), [
    "suite go vet ./...", "suite go test ./...",
    "suite/gallery go vet ./...", "suite/gallery go test ./...",
    "suite/other go vet ./...", "suite/other go test ./...",
  ]);
  assert.match(result.calls[6], /^suite\/web corepack pnpm install --frozen-lockfile --store-dir /);
  assert.match(result.calls[7], /^suite\/gallery\/web corepack pnpm install --frozen-lockfile --store-dir /);
  assert.match(result.calls[8], /^suite\/gallery\/web corepack pnpm run build --outDir .*\/dist$/);
  assert.match(result.calls[10], /^suite\/gallery go build -mod=readonly -tags production -o .*\/gallery\.exe \.$/);
  assert.match(result.stdout, /built .*\/gallery\.exe and .*\/dist/);
});

test("native suite gate rejects a build that emitted no binary", (t) => {
  const result = run(t, { skip: "binary" });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /missing gallery binary/);
});

test("native suite gate rejects a partial Vite build", (t) => {
  const result = run(t, { platform: "darwin", skip: "css" });
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /missing Vite css bundle/);
});
