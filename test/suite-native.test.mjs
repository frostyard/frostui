import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const repo = fileURLToPath(new URL("../", import.meta.url));
const nativeScript = "suite/gallery/native.sh";

function run(t, options = {}) {
  const {
    platform = "windows",
    arch = "amd64",
    cgo = "0",
    skip = "",
    output = "job output",
    prepare,
  } = options;
  const observedPlatform = options.observedPlatform ?? platform;
  const observedArch = options.observedArch ?? arch;
  const root = mkdtempSync(join(tmpdir(), "suite-native-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  for (const dir of ["bin", "suite/web", "suite/gallery/web", "suite/other"]) {
    mkdirSync(join(root, dir), { recursive: true });
  }
  copyFileSync(resolve(repo, nativeScript), join(root, nativeScript));
  writeFileSync(join(root, "Makefile"), "SUITE_MODULES := suite suite/gallery suite/other\n");

  writeFileSync(join(root, "bin", "go"), `#!/bin/bash
set -eu
if [[ $1 != env ]]; then
  printf '%s %s %s\\n' "\${PWD#"$FIXTURE"/}" go "$*" >> "$CALLS"
fi
case "$1" in
  env)
    case "$2" in
      GOOS) printf '%s\\n' "$TARGET" ;;
      GOARCH) printf '%s\\n' "$ARCH" ;;
      CGO_ENABLED) printf '%s\\n' "$CGO" ;;
    esac
    ;;
  version)
    if [[ $SKIP == invalid-binary ]]; then
      printf 'not a Go executable\\n' >&2
      exit 1
    fi
    bgoos=$TARGET
    bgoarch=$ARCH
    bcgo=$CGO
    if [[ $SKIP == wrong-platform ]]; then bgoos=linux; bgoarch=amd64; fi
    if [[ $SKIP == wrong-binary-arch ]]; then
      if [[ $ARCH == amd64 ]]; then bgoarch=arm64; else bgoarch=amd64; fi
    fi
    if [[ $SKIP == wrong-cgo ]]; then
      if [[ $CGO == 0 ]]; then bcgo=1; else bcgo=0; fi
    fi
    printf '%s:\\n' "$3"
    printf '\\tpath\\tfixture\\n'
    printf '\\tbuild\\tCGO_ENABLED=%s\\n' "$bcgo"
    printf '\\tbuild\\tGOARCH=%s\\n' "$bgoarch"
    printf '\\tbuild\\tGOOS=%s\\n' "$bgoos"
    ;;
  build)
    if [[ $SKIP != binary ]]; then printf 'binary' > "$6"; fi
    ;;
  vet)
    if [[ $SKIP == go-vet ]]; then
      printf 'fixture Go vet failed\\n' >&2
      exit 1
    fi
    ;;
  test)
    if [[ $SKIP == go-test ]]; then
      printf 'fixture Go test failed\\n' >&2
      exit 1
    fi
    ;;
esac
`, { mode: 0o755 });
  writeFileSync(join(root, "bin", "corepack"), `#!/bin/bash
set -eu
printf '%s %s %s\\n' "\${PWD#"$FIXTURE"/}" corepack "$*" >> "$CALLS"
if [[ $2 == run ]]; then
  mkdir -p "$5/assets"
  if [[ $SKIP != no-html ]]; then
    if [[ $SKIP == empty-html ]]; then : > "$5/index.html"; else printf 'html' > "$5/index.html"; fi
  fi
  if [[ $SKIP != no-js ]]; then
    if [[ $SKIP == empty-js ]]; then : > "$5/assets/index-fixture.js"; else printf 'js' > "$5/assets/index-fixture.js"; fi
  fi
  if [[ $SKIP != no-css ]]; then
    if [[ $SKIP == empty-css ]]; then : > "$5/assets/index-fixture.css"; else printf 'css' > "$5/assets/index-fixture.css"; fi
  fi
fi
`, { mode: 0o755 });

  if (prepare) prepare(root);

  const calls = join(root, "calls");
  const outputPath = output.startsWith("/") ? output : `${root}/${output}`;
  const result = spawnSync("bash", [nativeScript, outputPath], {
    cwd: root,
    encoding: "utf8",
    env: {
      ...process.env,
      PATH: join(root, "bin") + delimiter + process.env.PATH,
      CALLS: calls,
      FIXTURE: root,
      TARGET: observedPlatform,
      ARCH: observedArch,
      CGO: cgo,
      SKIP: skip,
      SUITE_NATIVE_GOOS: platform,
      SUITE_NATIVE_GOARCH: arch,
    },
  });
  assert.ifError(result.error);
  const logged = existsSync(calls) ? readFileSync(calls, "utf8").split("\n") : [];
  return { ...result, calls: logged };
}

function assertFailure(result, pattern) {
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, pattern);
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
  assert.match(result.calls[9], /^suite\/gallery go build -mod=readonly -tags production -o .*\/gallery\.exe \.$/);
  assert.match(result.calls[10], /go version -m .*\/gallery\.exe$/);
  assert.match(result.stdout, /target windows\/amd64 cgo=0/);
  assert.match(result.stdout, /1 Vite js bundle/);
  assert.match(result.stdout, /1 Vite css bundle/);
  assert.match(result.stdout, /built .*\/gallery\.exe \(windows\/amd64, cgo=0\) and .*\/dist \(3 modules\)/);
  assert.match(result.calls[6], /\/job output\/frostui-suite-gallery\.[A-Za-z0-9]+\/store$/);
});

test("native suite gate builds the macOS arm64 path", (t) => {
  const result = run(t, { platform: "darwin", arch: "arm64", cgo: "1" });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.calls[9], /-o .*\/gallery \.$/);
  assert.match(result.stdout, /target darwin\/arm64 cgo=1/);
  assert.match(result.stdout, /built .*\/gallery \(darwin\/arm64, cgo=1\)/);
});

test("native suite gate rejects a build that emitted no binary", (t) => {
  assertFailure(run(t, { skip: "binary" }), /missing gallery executable/);
});

test("native suite gate rejects a missing HTML bundle", (t) => {
  assertFailure(run(t, { skip: "no-html" }), /missing or empty Vite HTML bundle/);
});

test("native suite gate rejects an empty HTML bundle", (t) => {
  assertFailure(run(t, { skip: "empty-html" }), /missing or empty Vite HTML bundle/);
});

test("native suite gate rejects a missing JavaScript bundle", (t) => {
  assertFailure(run(t, { skip: "no-js" }), /missing Vite js bundle/);
});

test("native suite gate rejects an empty JavaScript bundle", (t) => {
  assertFailure(run(t, { skip: "empty-js" }), /empty Vite js bundle/);
});

test("native suite gate rejects a missing CSS bundle", (t) => {
  assertFailure(run(t, { platform: "darwin", arch: "arm64", cgo: "1", skip: "no-css" }), /missing Vite css bundle/);
});

test("native suite gate rejects an empty CSS bundle", (t) => {
  assertFailure(run(t, { skip: "empty-css" }), /empty Vite css bundle/);
});

test("native suite gate rejects an invalid executable", (t) => {
  assertFailure(run(t, { skip: "invalid-binary" }), /invalid gallery executable/);
});

test("native suite gate rejects an executable built for another platform", (t) => {
  assertFailure(run(t, { platform: "darwin", arch: "arm64", cgo: "1", skip: "wrong-platform" }), /not built for darwin/);
});

test("native suite gate rejects an executable built without the pinned CGO value", (t) => {
  assertFailure(run(t, { skip: "wrong-cgo" }), /different CGO_ENABLED than 0/);
});

test("native suite gate rejects a failing Go test", (t) => {
  assertFailure(run(t, { skip: "go-test" }), /go test failed in suite$/m);
});

test("native suite gate rejects a host OS that differs from the pinned target", (t) => {
  const result = run(t, { platform: "windows", arch: "amd64", observedPlatform: "linux" });
  assertFailure(result, /host GOOS is linux, want windows/);
});

test("native suite gate rejects a host GOARCH that differs from the pinned target", (t) => {
  const result = run(t, { platform: "windows", arch: "amd64", observedArch: "arm64" });
  assertFailure(result, /host GOARCH is arm64, want amd64/);
});

test("native suite gate rejects an executable built for another architecture", (t) => {
  const result = run(t, { skip: "wrong-binary-arch" });
  assertFailure(result, /gallery executable is not built for amd64/);
});

test("native suite gate stops on a failing Go vet before tests or builds", (t) => {
  const result = run(t, { skip: "go-vet" });
  assertFailure(result, /go vet failed in suite$/m);
  assert.deepEqual(result.calls.filter(Boolean), ["suite go vet ./..."]);
});

for (const suffix of ["", "/", "/.", "/./"]) {
  test(`native suite gate rejects a symlinked output directory with suffix ${JSON.stringify(suffix)}`, (t) => {
    const result = run(t, {
      output: `linked output${suffix}`,
      prepare(root) {
        mkdirSync(join(root, "real output"));
        symlinkSync(join(root, "real output"), join(root, "linked output"), "dir");
      },
    });
    assertFailure(result, /output directory must not be a symlink/);
  });
}

test("native suite gate accepts an ancestor symlink such as macOS /var", (t) => {
  const result = run(t, {
    output: join("alias root", "job output"),
    prepare(root) {
      mkdirSync(join(root, "real root"));
      symlinkSync(join(root, "real root"), join(root, "alias root"), "dir");
    },
  });
  assert.equal(result.status, 0, result.stderr);
});
