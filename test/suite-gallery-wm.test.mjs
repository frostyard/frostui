import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("../suite/gallery/live.sh", import.meta.url));

function runSession(t, mode, activation = "success") {
  const dir = mkdtempSync(join(tmpdir(), "suite-gallery-wm-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const bin = join(dir, "bin");
  mkdirSync(bin);
  const writeCommand = (file, body) =>
    writeFileSync(file, `#!/usr/bin/env bash\nset -eu\n${body}\n`, { mode: 0o755 });

  writeCommand(join(bin, "openbox"), "exit 0");
  writeCommand(join(dir, "gallery"), `
while [[ $1 != -events ]]; do shift; done
printf 'armed\\nlayout 40 50\\ninvalid fixture reached capture verification\\n' > "$2"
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
  writeCommand(join(bin, "xdotool"), `
printf '%s\\n' "$*" >> "$INPUT_CALLS"
if [[ $1 == search ]]; then
  printf '42\\n'
elif [[ $ACTIVATION == failure ]]; then
  exit 23
fi
`);

  const calls = join(dir, "input-calls");
  writeFileSync(calls, "");
  const result = spawnSync("bash", [script, "--session", dir], {
    encoding: "utf8",
    env: {
      ...process.env,
      PATH: bin + delimiter + process.env.PATH,
      WM_MODE: mode,
      WM_CALLS: join(dir, "wm-calls"),
      INPUT_CALLS: calls,
      ACTIVATION: activation,
      SUITE_LIVE_POLICY: "frostmail",
      SUITE_LIVE_PROBE: "",
      SUITE_LIVE_TIMEOUT: "3",
    },
  });
  assert.ifError(result.error);
  return { ...result, calls: readFileSync(calls, "utf8").trim().split("\n").filter(Boolean) };
}

test("gallery rejects a similarly named activation atom and a stale supporting window", (t) => {
  for (const mode of ["partial", "stale"]) {
    const result = runSession(t, mode);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Openbox not ready/);
    assert.deepEqual(result.calls, []);
  }
});

test("gallery waits for Openbox, then activates and sends exactly one Tab", (t) => {
  const result = runSession(t, "delayed");
  assert.match(result.stderr, /invalid fixture reached capture verification/);
  assert.equal(result.calls.length, 2);
  assert.equal(result.calls[1], "windowactivate --sync 42 key Tab mousemove --window 42 40 50");
});

test("gallery still reports activation failure after a ready WM", (t) => {
  const result = runSession(t, "ready", "failure");
  assert.notEqual(result.status, 0);
  assert.match(result.stderr, /could not send focus and hover input/);
  assert.equal(result.calls.length, 2);
  assert.equal(result.calls[1], "windowactivate --sync 42 key Tab mousemove --window 42 40 50");
});
