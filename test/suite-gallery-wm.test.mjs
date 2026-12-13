import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("../suite/gallery/live.sh", import.meta.url));

function runSession(t, mode, activation = "ready", nativeDrop, nativeAdmission = "selected") {
  const dir = mkdtempSync(join(tmpdir(), "suite-gallery-wm-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const bin = join(dir, "bin");
  mkdirSync(bin);
  const writeCommand = (file, body) =>
    writeFileSync(file, `#!/usr/bin/env bash\nset -eu\n${body}\n`, { mode: 0o755 });

  writeCommand(join(bin, "openbox"), "exit 0");
  if (nativeDrop !== undefined) {
    writeCommand(join(dir, "native-tests"), `
pattern=\${5:2:-2}
IFS='|' read -ra tests <<< "$pattern"
printf -- '--- PASS: %s (0.00s)\\n' "\${tests[@]}"
`);
    writeCommand(join(dir, "native-fixture"), `
case "$NATIVE_DROP:$5" in
  'selected:^TestNativeFileDropWiring$') printf -- '--- PASS: TestNativeFileDropWiring (0.00s)\\n' ;;
  'skipped:^TestNativeFileDropWiring$') printf -- '--- SKIP: TestNativeFileDropWiring (0.00s)\\n' ;;
  selected:*TestAnUntrustedRolePageWithAFragmentOpensAfterTheInstall*)
    printf -- '--- PASS: TestAnUntrustedRolePageWithAFragmentOpensAfterTheInstall (0.00s)\\n'
    if [[ $NATIVE_ADMISSION != missing-overtake ]]; then
      printf -- '--- PASS: TestAnInstallThatOvertakesTheRefusalRetriesOnce (0.00s)\\n'
    fi
    if [[ $NATIVE_ADMISSION != missing-frame ]]; then
      printf -- '--- PASS: TestAFrameThatCannotRecoverWaitsForAdmission (0.00s)\\n'
    fi
    ;;
  *) printf 'testing: warning: no tests to run\\n' ;;
esac
printf 'PASS\\n'
`);
  }
  writeCommand(join(dir, "gallery"), `
while [[ $1 != -events ]]; do shift; done
printf 'armed\\nlayout 40 50\\nfocus primary solid 2 2 618AA0 3.72 1.76\\nfocus danger solid 2 2 618AA0 3.72 1.89\\ninvalid fixture reached capture verification\\n' > "$2"
`);
  writeCommand(join(bin, "xprop"), `
case "$1" in
  -spy) printf 'root property changed\\n' ;;
  -root)
    printf 'root\\n' >> "$WM_CALLS"
    if [[ $WM_MODE == delayed ]] && [[ $(wc -l < "$WM_CALLS") == 1 ]]; then
      printf '_NET_SUPPORTING_WM_CHECK: not found.\\n'
      exit 0
    fi
    printf '_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x123\\n'
    if [[ $WM_MODE == partial ]]; then
      printf '_NET_SUPPORTED(ATOM) = _NET_ACTIVE_WINDOW_EXTRA\\n'
    else
      printf '_NET_SUPPORTED(ATOM) = _NET_CLOSE_WINDOW, _NET_ACTIVE_WINDOW, _NET_WM_NAME\\n'
    fi
    ;;
  -id)
    if [[ $WM_MODE == stale ]]; then
      printf '_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x456\\n'
    else
      printf '_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x123\\n'
    fi
    ;;
  *) exit 2 ;;
esac
`);
  // Skip elapsed waits in the fixture. Exit 124 models a command that
  // consumed the remaining activation budget.
  writeCommand(join(bin, "sleep"), 'printf "%s\\n" "$*" >> "$BACKOFF_CALLS"');
  writeCommand(join(bin, "xdotool"), `
printf '%s\\n' "$*" >> "$INPUT_CALLS"
case "$1" in
  search) printf '42\\n' ;;
  getactivewindow)
    reads=$(grep -c '^getactivewindow$' "$INPUT_CALLS")
    case "$ACTIVATION:$reads" in
      delayed:1) printf 'XGetWindowProperty[_NET_ACTIVE_WINDOW] failed (code=1)\\n' >&2; exit 1 ;;
      delayed:2) printf '420\\n' ;;
      stuck:3)
        printf 'XGetWindowProperty[_NET_ACTIVE_WINDOW] failed (code=1)\\n' >&2
        exit 124
        ;;
      stuck:*) printf '420\\n' ;;
      *) printf '42\\n' ;;
    esac
    ;;
  windowactivate)
    if [[ $ACTIVATION == delayed && $(grep -c '^windowactivate' "$INPUT_CALLS") == 1 ]]; then
      printf 'window activation request failed\\n' >&2
      exit 23
    fi
    ;;
  key)
    if [[ $ACTIVATION == input-failure ]]; then exit 23; fi
    ;;
  mousemove) ;;
  *) exit 2 ;;
esac
`);

  const calls = join(dir, "input-calls");
  const backoff = join(dir, "backoff");
  writeFileSync(calls, "");
  writeFileSync(backoff, "");
  const result = spawnSync("bash", [script, "--session", dir, ...(nativeDrop === undefined ? [] : ["--native-tests"])], {
    encoding: "utf8",
    env: {
      ...process.env,
      PATH: bin + delimiter + process.env.PATH,
      WM_MODE: mode,
      WM_CALLS: join(dir, "wm-calls"),
      INPUT_CALLS: calls,
      BACKOFF_CALLS: backoff,
      ACTIVATION: activation,
      NATIVE_DROP: nativeDrop ?? "",
      NATIVE_ADMISSION: nativeAdmission,
      SUITE_LIVE_COUNT: "1",
      SUITE_LIVE_NATIVE_PATTERN: "",
      SUITE_LIVE_POLICY: "frostmail",
      SUITE_LIVE_PROBE: "",
      SUITE_LIVE_TIMEOUT: "3",
    },
  });
  assert.ifError(result.error);
  const lines = (file) => readFileSync(file, "utf8").trim().split("\n").filter(Boolean);
  return { ...result, calls: lines(calls), backoff: lines(backoff) };
}

test("gallery rejects a similarly named activation atom and a stale supporting window", (t) => {
  for (const mode of ["partial", "stale"]) {
    const result = runSession(t, mode);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Openbox not ready/);
    assert.deepEqual(result.calls, []);
  }
});

test("gallery retries a late active-window property and failed activation before sending keyboard input", (t) => {
  const result = runSession(t, "delayed", "delayed");
  assert.match(result.stderr, /invalid fixture reached capture verification/);
  assert.deepEqual(result.calls, [
    result.calls[0],
    "getactivewindow",
    "windowactivate 42",
    "getactivewindow",
    "windowactivate 42",
    "getactivewindow",
    "key Tab",
    "key Tab",
    "mousemove --window 42 40 50",
  ]);
  assert.match(result.calls[0], /^search --sync --onlyvisible --pid [0-9]+$/);
  assert.deepEqual(result.backoff, ["0.05", "0.1"]);
});

test("gallery reports the last active-window error with context and sends no input on expiry", (t) => {
  const result = runSession(t, "ready", "stuck");
  assert.equal(result.status, 1);
  assert.match(
    result.stderr,
    /suite-live: frostmail\/light: gallery window 42 did not become active within 3s.*getactivewindow exited 124: XGetWindowProperty\[_NET_ACTIVE_WINDOW\] failed \(code=1\)/,
  );
  assert.deepEqual(result.calls.slice(1), [
    "getactivewindow", "windowactivate 42", "getactivewindow", "windowactivate 42", "getactivewindow",
  ]);
  assert.deepEqual(result.backoff, ["0.05", "0.1"]);
});

test("gallery does not resend input after activation succeeds", (t) => {
  const result = runSession(t, "ready", "input-failure");
  assert.equal(result.status, 1);
  assert.match(result.stderr, /could not send primary keyboard focus/);
  assert.deepEqual(result.calls.slice(1), ["getactivewindow", "key Tab"]);
  assert.deepEqual(result.backoff, []);
});

test("gallery requires a named native drop PASS even when the binary exits zero", (t) => {
  const passed = runSession(t, "ready", "ready", "selected");
  assert.match(passed.stdout, /native drop tests passed 1\/1/);
  assert.match(passed.stderr, /invalid fixture reached capture verification/);
  const zeroMatch = runSession(t, "ready", "ready", "zero-match");
  assert.equal(zeroMatch.status, 1);
  assert.match(zeroMatch.stdout, /no tests to run/);
  assert.match(zeroMatch.stdout, /native drop tests passed 0\/1/);
  assert.match(zeroMatch.stderr, /missing successful native test result: TestNativeFileDropWiring/);
  assert.doesNotMatch(zeroMatch.stderr, /invalid fixture reached capture verification/);
});

test("gallery rejects a named native drop SKIP even when the binary exits zero", (t) => {
  const skipped = runSession(t, "ready", "ready", "skipped");
  assert.match(skipped.stdout, /^--- SKIP: TestNativeFileDropWiring \(0\.00s\)\nPASS$/m);
  // Reaching capture can also exit 1, so check the native gate first.
  assert.match(skipped.stdout, /native drop tests passed 0\/1/);
  assert.equal(skipped.status, 1);
  assert.match(skipped.stderr, /missing successful native test result: TestNativeFileDropWiring/);
  assert.doesNotMatch(skipped.stderr, /invalid fixture reached capture verification/);
  assert.deepEqual(skipped.calls, []);
});

test("gallery requires all native admission tests to pass", (t) => {
  for (const [mode, missing] of [
    ["missing-frame", "TestAFrameThatCannotRecoverWaitsForAdmission"],
    ["missing-overtake", "TestAnInstallThatOvertakesTheRefusalRetriesOnce"],
  ]) {
    const result = runSession(t, "ready", "ready", "selected", mode);
    assert.equal(result.status, 1);
    assert.match(result.stdout, /native admission tests passed 2\/3/);
    assert.ok(result.stderr.includes(`missing successful native test result: ${missing}`));
    assert.doesNotMatch(result.stderr, /invalid fixture reached capture verification/);
  }
});
