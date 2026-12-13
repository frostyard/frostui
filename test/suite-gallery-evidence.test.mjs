import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import {
  SCHEMA_VERSION,
  collectIdentity,
  collectMetadata,
  createManifest,
  parseCaptures,
  validateEvidence,
  verifyArtifact,
} from "../suite/gallery/evidence.mjs";

const evidence = fileURLToPath(new URL("../suite/gallery/evidence.mjs", import.meta.url));
const live = fileURLToPath(new URL("../suite/gallery/live.sh", import.meta.url));

const policies = ["frostmail", "lodge"];
const schemes = ["light", "dark"];
const paletteScenes = [
  "palette-grouped", "palette-ranked", "palette-loading", "palette-error", "palette-empty",
  "combobox-open", "combobox-chosen", "combobox-empty",
];
const settingsScenes = ["settings-page", "settings-results", "settings-empty"];
const tabsSearchScenes = [
  "tabs-search-initial", "tabs-search-archived", "tabs-search-grid", "tabs-search-file-types", "tabs-search-cleared",
];
const shellScenes = [
  "command-center-job", "command-center-recovered",
  "wizard-page-1", "wizard-page-2", "wizard-page-3", "wizard-page-4", "pane-workspace",
];
const shellKeys = ["1", "ctrl+j", "Up", "Up", "Up", "Return", "Return", "Return", "2", "Return", "Return", "Return", "3"];
const shellAcknowledgements = [
  "command-center-ready", "command-center-console-ready", "command-center-console-resized",
  "command-center-job", "command-center-recovered",
  "command-center-complete", "wizard-page-1", "wizard-page-2", "wizard-page-3", "wizard-page-4", "pane-workspace",
];
const scenes = [
  "main", "forms", "select-open", "shortcut-help-closed", "shortcut-help-open",
  "status-connected", "status-offline", "status-reconnecting", "status-connecting",
  ...paletteScenes,
  ...settingsScenes,
  ...tabsSearchScenes,
  ...shellScenes,
];
const shortcutKeys = ["F2", "Tab", "ctrl+shift+k", "Tab", "Escape", "Return", "Escape", "74", "Tab", "a", "74"];

const wizardKeys = ["x", "Tab", "Tab", "Tab", "Tab", "shift+Tab", "shift+Tab"];

function sha256(text) {
  return createHash("sha256").update(text).digest("hex");
}

function fixture(t, { record = scenes, extraPng = false, omitFile } = {}) {
  const root = mkdtempSync(join(tmpdir(), "suite-gallery-evidence-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const source = join(root, "work");
  mkdirSync(source);
  const lines = [];
  for (const policy of policies) {
    for (const scheme of schemes) {
      lines.push(`run\t${policy}\t${scheme}`);
      for (const scene of scenes) {
        if (!record.includes(scene)) continue;
        const file = scene === "main" ? `${policy}-${scheme}.png` : `${policy}-${scheme}-${scene}.png`;
        if (file === omitFile) continue;
        writeFileSync(join(source, file), `PNG ${file}\n`);
        lines.push(`capture\t${policy}\t${scheme}\t${scene}\t${file}`);
      }
    }
  }
  if (extraPng) writeFileSync(join(source, "extra.png"), "PNG extra\n");
  const captures = join(root, "captures.txt");
  writeFileSync(captures, `${lines.join("\n")}\n`);
  return { root, source, captures };
}

const display = {
  os_id: "ubuntu",
  os_version_id: "26.04",
  os_pretty_name: "Ubuntu 26.04 LTS",
  runner_image: "ubuntu26-20261201",
  gtk: "4.22.4",
  webkitgtk: "2.52.6",
  xvfb: "21.1.22",
  openbox: "3.6.1",
  imagemagick: "7.1.2",
  fonts_dejavu_core: "2.37",
  scene_scale: "1",
  scene_size: "800x380",
};
const identity = {
  checkout_sha: "cafebabecafebabecafebabecafebabecafebabe",
  checkout_ref: "ci/suite-live-capture-evidence",
  github_sha: "0123456789012345678901234567890123456789",
  github_actions: true,
  run_id: "1234",
  run_attempt: "1",
  workflow: "CI",
  job: "suite-live",
  runner_image: display.runner_image,
  generated_utc: "2026-12-04T18:00:00Z",
};

function manifest(t, options = {}) {
  const { root, source, captures } = fixture(t, options);
  const artifact = join(root, "artifact");
  const pictures = join(artifact, "pictures");
  const built = createManifest({
    capturesText: readFileSync(captures, "utf8"),
    source,
    pictures,
    artifact,
    identity,
    display,
    imageSize: () => "800x380",
  });
  return { root, source, captures, artifact, pictures, built };
}

test("a capture of every scene for both policies and schemes makes a complete manifest", (t) => {
  const { artifact, pictures, built } = manifest(t);
  assert.equal(built.schema_version, SCHEMA_VERSION);
  assert.equal(built.captures.length, policies.length * schemes.length * scenes.length);
  for (const capture of built.captures) {
    assert.match(capture.file, /^pictures\/[a-z0-9-]+\.png$/);
    assert.equal(capture.sha256, sha256(readFileSync(join(artifact, capture.file), "utf8")));
    assert.equal(capture.size, "800x380");
  }
  assert.equal(built.display.scene_size, "800x380");
  assert.deepEqual(verifyArtifact(artifact, { imageSize: () => "800x380" }), built);
  assert.ok(pictures.endsWith(join("artifact", "pictures")));
});

test("a successful run that missed a required scene fails", (t) => {
  assert.throws(
    () => manifest(t, { record: ["main", "forms"] }),
    /missing evidence: frostmail\/light did not capture scene\(s\) select-open/,
  );
});

test("a PNG no record claims fails instead of silently missing the artifact", (t) => {
  assert.throws(
    () => manifest(t, { extraPng: true }),
    /unrecorded capture: extra\.png/,
  );
});

test("the captures record rejects an unknown policy, scheme or duplicate", () => {
  assert.throws(() => parseCaptures("run\tsafari\tlight"), /unknown policy "safari"/);
  assert.throws(() => parseCaptures("run\tfrostmail\tsepia"), /unknown scheme "sepia"/);
  assert.throws(() => parseCaptures("run\tfrostmail\tlight\nrun\tfrostmail\tlight"), /recorded twice/);
  assert.throws(
    () => parseCaptures("capture\tfrostmail\tlight\tmain\tfrostmail-light.png"),
    /which has no completed run/,
  );
  assert.throws(
    () => parseCaptures("run\tfrostmail\tlight\ncapture\tfrostmail\tlight\tmain\t../escape.png"),
    /must be a PNG in the capture directory/,
  );
});

test("an old artifact of pictures only is rejected", (t) => {
  const root = mkdtempSync(join(tmpdir(), "suite-gallery-evidence-old-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  mkdirSync(join(root, "pictures"));
  writeFileSync(join(root, "pictures", "frostmail-light.png"), "PNG\n");
  assert.throws(() => verifyArtifact(root), /old artifact: .* has no manifest\.json/);
});

test("a manifest missing a display field or a hosted identity is rejected", (t) => {
  const { artifact } = manifest(t);
  const path = join(artifact, "manifest.json");
  const valid = JSON.parse(readFileSync(path, "utf8"));

  const noGtk = structuredClone(valid);
  delete noGtk.display.gtk;
  writeFileSync(path, JSON.stringify(noGtk));
  assert.throws(() => verifyArtifact(artifact), /manifest display is missing gtk/);

  const localRun = structuredClone(valid);
  localRun.identity.run_id = "local";
  writeFileSync(path, JSON.stringify(localRun));
  assert.throws(() => verifyArtifact(artifact), /identity\.run_id is "local"/);

  const unavailableStack = structuredClone(valid);
  unavailableStack.display.openbox = "unavailable";
  writeFileSync(path, JSON.stringify(unavailableStack));
  assert.throws(() => verifyArtifact(artifact), /no hosted value for openbox/);

  const noSha = structuredClone(valid);
  noSha.identity.checkout_sha = "cacfaa5";
  writeFileSync(path, JSON.stringify(noSha));
  assert.throws(() => verifyArtifact(artifact), /is not a full commit SHA/);
});

test("a missing scene or a changed picture in an existing artifact is rejected", (t) => {
  const { artifact, pictures, built } = manifest(t);
  const path = join(artifact, "manifest.json");
  const valid = JSON.parse(readFileSync(path, "utf8"));

  const dropped = structuredClone(valid);
  dropped.captures = dropped.captures.filter(
    (capture) => !(capture.policy === "lodge" && capture.scheme === "dark" && capture.scene === "forms"),
  );
  writeFileSync(path, JSON.stringify(dropped));
  assert.throws(
    () => verifyArtifact(artifact, { imageSize: () => "800x380" }),
    /missing evidence: lodge\/dark did not capture scene\(s\) forms/,
  );

  writeFileSync(path, JSON.stringify(valid));
  const picture = join(pictures, built.captures[0].file.split("/")[1]);
  writeFileSync(picture, "PNG changed\n");
  assert.throws(
    () => verifyArtifact(artifact, { imageSize: () => "800x380" }),
    /does not match its manifest sha256/,
  );
});

test("the metadata records only the comparison fields", () => {
  const values = {
    "libgtk-4-1": "4.22.4",
    "libwebkitgtk-6.0-4": "2.52.6",
    xvfb: "21.1.22",
    openbox: "3.6.1",
    imagemagick: "7.1.2",
    "fonts-dejavu-core": "2.37",
  };
  const run = (command, args) => {
    assert.equal(command, "dpkg-query");
    return values[args[2]] ?? "";
  };
  const metadata = collectMetadata({
    env: { GITHUB_ACTIONS: "true", ImageOS: "ubuntu26", ImageVersion: "20261201", GDK_SCALE: "1" },
    run,
    readFile: () => 'ID=ubuntu\nVERSION_ID="26.04"\nPRETTY_NAME="Ubuntu 26.04 LTS"\n',
  });
  assert.deepEqual(Object.keys(metadata).sort(), [
    "fonts_dejavu_core",
    "gtk",
    "imagemagick",
    "openbox",
    "os_id",
    "os_pretty_name",
    "os_version_id",
    "runner_image",
    "scene_scale",
    "scene_size",
    "webkitgtk",
    "xvfb",
  ]);
  assert.equal(metadata.runner_image, "ubuntu26-20261201");
  assert.equal(metadata.scene_scale, "1");
  assert.equal(metadata.gtk, "4.22.4");
});

test("identity is local without GitHub and carries the run identity with it", () => {
  const local = collectIdentity({ env: {}, checkoutRev: identity.checkout_sha });
  assert.equal(local.github_actions, false);
  assert.equal(local.run_id, "local");
  assert.equal(local.checkout_sha, identity.checkout_sha);

  const hosted = collectIdentity({
    env: {
      GITHUB_ACTIONS: "true",
      GITHUB_SHA: identity.github_sha,
      GITHUB_RUN_ID: "1234",
      GITHUB_RUN_ATTEMPT: "2",
      GITHUB_WORKFLOW: "CI",
      GITHUB_JOB: "suite-live",
      GITHUB_HEAD_REF: "ci/suite-live-capture-evidence",
      ImageOS: "ubuntu26",
      ImageVersion: "20261201",
    },
    checkoutRev: identity.checkout_sha,
    now: new Date("2026-12-04T18:00:00.123Z"),
  });
  assert.equal(hosted.github_actions, true);
  assert.equal(hosted.run_attempt, "2");
  assert.equal(hosted.generated_utc, "2026-12-04T18:00:00Z");
});

test("the local gallery gate rejects a picture changed after the manifest was written", (t) => {
  const { root, source, captures } = fixture(t);
  const bin = join(root, "bin");
  mkdirSync(bin);
  const command = (name, body) =>
    writeFileSync(join(bin, name), `#!/bin/sh\nset -eu\n${body}\n`, { mode: 0o755 });

  // Replace the build and window session with the same recorded capture set.
  for (const name of ["go", "gcc", "corepack", "pkg-config", "Xvfb", "xauth", "dbus-run-session",
    "openbox", "xdotool", "xprop", "stdbuf", "timeout", "magick"]) command(name, ":");
  command("identify", "echo 800x380");
  command("xvfb-run", `
    while [ "$1" != --session ]; do shift; done
    cp "$SOURCE"/*.png "$2/"
    cp "$CAPTURES" "$2/captures.txt"
  `);
  command("node", `
    "$NODE" "$@"
    if [ "$2" = manifest ] && [ "$CORRUPT" = yes ]; then
      while [ "$1" != --pictures ]; do shift; done
      echo changed >> "$2/frostmail-light.png"
    fi
  `);

  for (const corrupt of ["no", "yes"]) {
    const result = spawnSync("bash", [live], {
      encoding: "utf8",
      env: {
        ...process.env, PATH: bin + delimiter + process.env.PATH, NODE: process.execPath,
        GOCMD: "go", GITHUB_ACTIONS: "false", SOURCE: source, CAPTURES: captures, CORRUPT: corrupt,
        SUITE_LIVE_EVIDENCE: "", SUITE_LIVE_PICTURES: "", SUITE_LIVE_NATIVE_PATTERN: "",
      },
    });
    assert.ifError(result.error);
    if (corrupt === "no") {
      assert.equal(result.status, 0, result.stderr);
    } else {
      assert.equal(result.status, 1, "the local gate accepted a changed picture");
      assert.match(result.stderr, /frostmail-light\.png does not match its manifest sha256/);
    }
  }
});

function runSession(t, {
  shortcutTab = "shortcut-help-tab",
  tabsSearchClear = "tabs-search-cleared",
  wizardBack = "wizard-back",
  omitAcknowledgement,
} = {}) {
  const dir = mkdtempSync(join(tmpdir(), "suite-gallery-live-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const bin = join(dir, "bin");
  mkdirSync(bin);
  const writeCommand = (file, body) =>
    writeFileSync(join(bin, file), `#!/usr/bin/env bash\nset -eu\n${body}\n`, { mode: 0o755 });

  const acknowledgements = shellAcknowledgements.filter((stage) => stage !== omitAcknowledgement);
  if (omitAcknowledgement === shellAcknowledgements.at(-1)) acknowledgements.push("tour-ended");

  writeCommand("openbox", "while :; do sleep 1; done");
  const gallery = join(dir, "gallery");
  writeFileSync(gallery, `#!/usr/bin/env bash
set -eu

while [[ $1 != -events ]]; do shift; done
cat > "$2" <<'EVENTS'
armed
layout 40 50
focus primary solid 2 2 618AA0 3.72 1.76
focus danger solid 2 2 618AA0 3.72 1.89
settled 40 50 A1B2C3 41 51 000000
verified
form-ready
form-open
form-move
form-options-verified
form-chosen
form-reopen
form-dismissed
form-open-for-removal
form-recovered
form-capture
form-verified
dialog-ready
dialog-open 40 50
dialog-outside-blocked
dialog-advance
dialog-wrap
dialog-reverse
dialog-closed
nested-ready
nested-outer-open
nested-open 40 50
nested-dismissed
nested-closed
edge-ready 40 50 A1B2C3
sheet-open 40 50 A1B2C3
sheet-tab
sheet-restored
sheet-for-outside
sheet-outside-restored
edge-drawer-focus
drawer-open 40 50 A1B2C3
drawer-tab
drawer-restored
drawer-for-swipe 40 300
drawer-grip-pressed
drawer-drag-start
drawer-grip-moved
drawer-drag-end
drawer-swipe-restored
nested-drawer-ready
nested-drawer-outer-open
nested-drawer-open 40 50
nested-drawer-dismissed
nested-drawer-closed
confirm-ready
confirm-open 40 50 A1B2C3
confirm-enter-canceled
confirm-reopened
confirm-escape-canceled
confirm-for-action
confirm-action-focused
confirm-busy 40 50 A1B2C3
confirm-busy-retained
confirm-error 40 50 A1B2C3
confirm-queue-advanced
confirm-queue-canceled
confirm-chain-ready
confirm-first-open
confirm-cancel-chain-focused
confirm-cancel-chain-drained
confirm-chain-ready
confirm-first-open
confirm-escape-chain-focused
confirm-escape-chain-drained
menus-ready
dropdown-open 40 50 A1B2C3
dropdown-arrow
dropdown-typeahead
dropdown-selected
context-ready 40 50
context-open 40 50 A1B2C3
context-restored
context-keyboard-open
context-arrow
context-selected
context-controlled-open
context-controlled-restored
tooltip-ready
tooltip-focused 40 50 A1B2C3
tooltip-dismissed
tooltip-approach 40 50
tooltip-hovered
tooltip-unhovered
tooltip-refocused
tooltip-fallback-focused
notifications-ready
toast-open 40 50 A1B2C3
toast-viewport-focused
toast-card-focused
toast-action-focused
toast-action-ran
toast-timer-focused
toast-timer-open 40 50
toast-hover-retained
toast-timer-viewport
toast-timer-card
toast-focus-retained
toast-dismiss-focused
toast-expired
alert-retry-focused
alert-retried
small-parts-ready 40 50 A1B2C3
code-copied 40 50 A1B2C3
code-focused
copy-focused
panes-wide 40 50 A1B2C3
panes-resized
panes-item-focused
panes-item-selected
panes-narrow 40 50 A1B2C3
cards-and-rows-ready 40 50 A1B2C3
switch-off
switch-tab
collapsible-ready
collapsible-open 40 50 A1B2C3
collapsible-closed
command-focused
shortcut-help-ready
shortcut-help-trigger-focused
shortcut-help-shortcut-open
${shortcutTab}
shortcut-help-shortcut-dismissed
shortcut-help-trigger-open
shortcut-help-trigger-dismissed
shortcut-help-window-f8
shortcut-help-editor-focused
shortcut-help-editor-typed
shortcut-help-editor-f8
status-connected
status-next-focused 40 50 !000000
status-offline
status-reconnecting
status-connecting
status-reset-focused
status-reset
palette-ready
palette-trigger-focused
palette-grouped
palette-moved
palette-chosen
palette-reopened
palette-ranked
palette-cleared
palette-loading
palette-error
palette-cleared
palette-empty
palette-dismissed
palette-reopened-for-removal
palette-trigger-removed
palette-fallback-focused
combobox-focused
combobox-open
combobox-moved
combobox-chosen
combobox-reopened
combobox-dismissed
combobox-empty
combobox-fallback-focused
toolbar-wide-labels New Open Save Share Archive
toolbar-narrow-labels New Open
toolbar-menu-labels Save Share Archive
toolbar-menu-closed
settings-ready
settings-page
settings-results
settings-empty
settings-cleared
tabs-search-initial
tabs-search-archived
tabs-search-panel-focused
tabs-search-list-focused
tabs-search-grid-focused
tabs-search-grid
tabs-search-documents-focused
tabs-search-images-focused
tabs-search-file-types
tabs-search-input-focused
tabs-search-clear-focused
${tabsSearchClear}
wizard-frame-ready
wizard-input
${wizardBack}
wizard-next
wizard-cancel
wizard-reverse-next
wizard-reverse-back
${acknowledgements.join("\n")}
EVENTS
`, { mode: 0o755 });
  writeCommand("xprop", `
case "$1" in
  -spy) while :; do sleep 1; done ;;
  -root)
    printf '_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x123\\n'
    printf '_NET_SUPPORTED(ATOM) = _NET_ACTIVE_WINDOW, _NET_WM_NAME\\n'
    ;;
  -id) printf '_NET_SUPPORTING_WM_CHECK(WINDOW): window id # 0x123\\n' ;;
  *) exit 2 ;;
esac
`, { mode: 0o755 });
  writeCommand("xdotool", `
case "$1" in
  search) printf '42\\n' ;;
  getactivewindow) printf '42\\n' ;;
  key) printf '%s\\n' "${'$'}{@:2}" >> "$GALLERY_KEY_LOG" ;;
  windowactivate|mousemove|mousedown|mouseup) : ;;
  *) exit 2 ;;
esac
`);
  writeCommand("sleep", ":");
  writeCommand("magick", `
case "$1" in
  import) out="${'$'}{!#}"; printf 'PNG %s\\n' "$out" > "$out" ;;
  identify)
    format=${'$'}3
    case "$format" in
      *%wx%h*hex:p*) printf '800x380 A1B2C3 D4E5F6\\n' ;;
      *hex:p*) printf 'A1B2C3\\n' ;;
      *) printf '800x380\\n' ;;
    esac
    ;;
  *) exit 2 ;;
esac
`);
  writeFileSync(join(dir, "xprop-calls"), "");

  const result = spawnSync("bash", [live, "--session", dir], {
    encoding: "utf8",
    env: {
      ...process.env,
      PATH: bin + delimiter + process.env.PATH,
      GALLERY_KEY_LOG: join(dir, "key-calls"),
      SUITE_LIVE_POLICY: "frostmail",
      SUITE_LIVE_PROBE: "",
      SUITE_LIVE_TIMEOUT: "3",
    },
  });
  assert.ifError(result.error);
  return { ...result, dir, captures: join(dir, "captures.txt") };
}

test("a passing gallery run records every captured scene for the evidence check", (t) => {
  const result = runSession(t);
  assert.equal(result.status, 0, result.stderr);
  const keys = readFileSync(join(result.dir, "key-calls"), "utf8").trim().split("\n");
  const shortcutPaths = keys.flatMap((key, index) => key === "F2" ? [keys.slice(index, index + shortcutKeys.length)] : []);
  assert.deepEqual(shortcutPaths, Array.from({ length: 4 }, () => shortcutKeys), "runner must drive the ShortcutHelp keyboard path");
  const wizardPaths = keys.flatMap((key, index) => key === "x" ? [keys.slice(index, index + wizardKeys.length)] : []);
  assert.deepEqual(wizardPaths, Array.from({ length: 4 }, () => wizardKeys), "runner must drive the Wizard keyboard path");
  const shellPaths = keys.flatMap((key, index) => key === "1" ? [keys.slice(index, index + shellKeys.length)] : []);
  assert.deepEqual(shellPaths, Array.from({ length: 4 }, () => shellKeys), "runner must drive the shell tours");
  const lines = readFileSync(result.captures, "utf8").trim().split("\n");
  assert.deepEqual(lines, [
    "run\tfrostmail\tlight",
    "capture\tfrostmail\tlight\tmain\tfrostmail-light.png",
    "capture\tfrostmail\tlight\tselect-open\tfrostmail-light-select-open.png",
    "capture\tfrostmail\tlight\tforms\tfrostmail-light-forms.png",
    "capture\tfrostmail\tlight\tdialog-closed\tfrostmail-light-dialog-closed.png",
    "capture\tfrostmail\tlight\tdialog-open\tfrostmail-light-dialog-open.png",
    "capture\tfrostmail\tlight\tedge-surfaces\tfrostmail-light-edge-surfaces.png",
    "capture\tfrostmail\tlight\tsheet-open\tfrostmail-light-sheet-open.png",
    "capture\tfrostmail\tlight\tdrawer-open\tfrostmail-light-drawer-open.png",
    "capture\tfrostmail\tlight\tconfirm-open\tfrostmail-light-confirm-open.png",
    "capture\tfrostmail\tlight\tconfirm-busy\tfrostmail-light-confirm-busy.png",
    "capture\tfrostmail\tlight\tconfirm-error\tfrostmail-light-confirm-error.png",
    "capture\tfrostmail\tlight\tmenus-closed\tfrostmail-light-menus-closed.png",
    "capture\tfrostmail\tlight\tdropdown-menu\tfrostmail-light-dropdown-menu.png",
    "capture\tfrostmail\tlight\tcontext-menu\tfrostmail-light-context-menu.png",
    "capture\tfrostmail\tlight\ttooltip-closed\tfrostmail-light-tooltip-closed.png",
    "capture\tfrostmail\tlight\ttooltip-open\tfrostmail-light-tooltip-open.png",
    "capture\tfrostmail\tlight\tnotifications-alerts\tfrostmail-light-notifications-alerts.png",
    "capture\tfrostmail\tlight\ttoast-open\tfrostmail-light-toast-open.png",
    "capture\tfrostmail\tlight\tnotifications-retried\tfrostmail-light-notifications-retried.png",
    "capture\tfrostmail\tlight\tsmall-parts\tfrostmail-light-small-parts.png",
    "capture\tfrostmail\tlight\tcode-copied\tfrostmail-light-code-copied.png",
    "capture\tfrostmail\tlight\tpanes-wide\tfrostmail-light-panes-wide.png",
    "capture\tfrostmail\tlight\tpanes-narrow\tfrostmail-light-panes-narrow.png",
    "capture\tfrostmail\tlight\tcards-and-rows\tfrostmail-light-cards-and-rows.png",
    "capture\tfrostmail\tlight\tcards-and-rows-open\tfrostmail-light-cards-and-rows-open.png",
    "capture\tfrostmail\tlight\tshortcut-help-closed\tfrostmail-light-shortcut-help-closed.png",
    "capture\tfrostmail\tlight\tshortcut-help-open\tfrostmail-light-shortcut-help-open.png",
    ...scenes.filter((scene) => /^(status|palette|combobox)-/.test(scene)).map(
      (scene) => `capture\tfrostmail\tlight\t${scene}\tfrostmail-light-${scene}.png`,
    ),
    "capture\tfrostmail\tlight\ttoolbar-wide\tfrostmail-light-toolbar-wide.png",
    "capture\tfrostmail\tlight\ttoolbar-narrow\tfrostmail-light-toolbar-narrow.png",
    "capture\tfrostmail\tlight\ttoolbar-menu\tfrostmail-light-toolbar-menu.png",
    ...settingsScenes.map((scene) => `capture\tfrostmail\tlight\t${scene}\tfrostmail-light-${scene}.png`),
    ...tabsSearchScenes.map((scene) => `capture\tfrostmail\tlight\t${scene}\tfrostmail-light-${scene}.png`),
    ...shellScenes.map((scene) => `capture\tfrostmail\tlight\t${scene}\tfrostmail-light-${scene}.png`),
    "run\tfrostmail\tdark",
    "capture\tfrostmail\tdark\tmain\tfrostmail-dark.png",
    "capture\tfrostmail\tdark\tselect-open\tfrostmail-dark-select-open.png",
    "capture\tfrostmail\tdark\tforms\tfrostmail-dark-forms.png",
    "capture\tfrostmail\tdark\tdialog-closed\tfrostmail-dark-dialog-closed.png",
    "capture\tfrostmail\tdark\tdialog-open\tfrostmail-dark-dialog-open.png",
    "capture\tfrostmail\tdark\tedge-surfaces\tfrostmail-dark-edge-surfaces.png",
    "capture\tfrostmail\tdark\tsheet-open\tfrostmail-dark-sheet-open.png",
    "capture\tfrostmail\tdark\tdrawer-open\tfrostmail-dark-drawer-open.png",
    "capture\tfrostmail\tdark\tconfirm-open\tfrostmail-dark-confirm-open.png",
    "capture\tfrostmail\tdark\tconfirm-busy\tfrostmail-dark-confirm-busy.png",
    "capture\tfrostmail\tdark\tconfirm-error\tfrostmail-dark-confirm-error.png",
    "capture\tfrostmail\tdark\tmenus-closed\tfrostmail-dark-menus-closed.png",
    "capture\tfrostmail\tdark\tdropdown-menu\tfrostmail-dark-dropdown-menu.png",
    "capture\tfrostmail\tdark\tcontext-menu\tfrostmail-dark-context-menu.png",
    "capture\tfrostmail\tdark\ttooltip-closed\tfrostmail-dark-tooltip-closed.png",
    "capture\tfrostmail\tdark\ttooltip-open\tfrostmail-dark-tooltip-open.png",
    "capture\tfrostmail\tdark\tnotifications-alerts\tfrostmail-dark-notifications-alerts.png",
    "capture\tfrostmail\tdark\ttoast-open\tfrostmail-dark-toast-open.png",
    "capture\tfrostmail\tdark\tnotifications-retried\tfrostmail-dark-notifications-retried.png",
    "capture\tfrostmail\tdark\tsmall-parts\tfrostmail-dark-small-parts.png",
    "capture\tfrostmail\tdark\tcode-copied\tfrostmail-dark-code-copied.png",
    "capture\tfrostmail\tdark\tpanes-wide\tfrostmail-dark-panes-wide.png",
    "capture\tfrostmail\tdark\tpanes-narrow\tfrostmail-dark-panes-narrow.png",
    "capture\tfrostmail\tdark\tcards-and-rows\tfrostmail-dark-cards-and-rows.png",
    "capture\tfrostmail\tdark\tcards-and-rows-open\tfrostmail-dark-cards-and-rows-open.png",
    "capture\tfrostmail\tdark\tshortcut-help-closed\tfrostmail-dark-shortcut-help-closed.png",
    "capture\tfrostmail\tdark\tshortcut-help-open\tfrostmail-dark-shortcut-help-open.png",
    ...scenes.filter((scene) => /^(status|palette|combobox)-/.test(scene)).map(
      (scene) => `capture\tfrostmail\tdark\t${scene}\tfrostmail-dark-${scene}.png`,
    ),
    "capture\tfrostmail\tdark\ttoolbar-wide\tfrostmail-dark-toolbar-wide.png",
    "capture\tfrostmail\tdark\ttoolbar-narrow\tfrostmail-dark-toolbar-narrow.png",
    "capture\tfrostmail\tdark\ttoolbar-menu\tfrostmail-dark-toolbar-menu.png",
    ...settingsScenes.map((scene) => `capture\tfrostmail\tdark\t${scene}\tfrostmail-dark-${scene}.png`),
    ...tabsSearchScenes.map((scene) => `capture\tfrostmail\tdark\t${scene}\tfrostmail-dark-${scene}.png`),
    ...shellScenes.map((scene) => `capture\tfrostmail\tdark\t${scene}\tfrostmail-dark-${scene}.png`),
  ]);
  const check = spawnSync(
    "node",
    [evidence, "check", "--captures", result.captures, "--source", result.dir],
    { encoding: "utf8" },
  );
  assert.equal(check.status, 0, check.stderr);

  const missing = join(result.dir, "captures-missing.txt");
  writeFileSync(missing, `${lines.filter((line) => !line.endsWith("frostmail-dark-forms.png")).join("\n")}\n`);
  const failed = spawnSync("node", [evidence, "check", "--captures", missing, "--source", result.dir], {
    encoding: "utf8",
  });
  assert.equal(failed.status, 1);
  assert.match(failed.stderr, /missing evidence: frostmail\/dark did not capture scene\(s\) forms/);
});

test("the live runner rejects a missing ShortcutHelp Tab focus acknowledgement", (t) => {
  const result = runSession(t, { shortcutTab: "shortcut-help-focus-outside" });
  assert.equal(result.status, 1, "runner must reject a missing ShortcutHelp Tab focus acknowledgement");
  assert.match(result.stderr, /expected shortcut-help-tab, got shortcut-help-focus-outside/);
});

test("the live runner rejects a missing Tabs and search Clear acknowledgement", (t) => {
  const result = runSession(t, { tabsSearchClear: "tabs-search-focus-mismatch" });
  assert.equal(result.status, 1, "runner must reject a missing Tabs and search Clear acknowledgement");
  assert.match(result.stderr, /expected tabs-search-cleared, got tabs-search-focus-mismatch/);
});

test("the live runner rejects a mismatched Wizard focus acknowledgement", (t) => {
  const result = runSession(t, { wizardBack: "wizard-focus-outside" });
  assert.equal(result.status, 1, "runner must reject a mismatched Wizard focus acknowledgement");
  assert.match(result.stderr, /suite-live: frostmail\/light: expected wizard-back, got wizard-focus-outside/);
});

test("ShortcutHelp captures are required in the evidence manifest", (t) => {
  const { captures } = fixture(t, { record: scenes.filter((scene) => scene !== "shortcut-help-open") });
  assert.throws(
    () => validateEvidence(parseCaptures(readFileSync(captures, "utf8"))),
    /missing evidence: frostmail\/light did not capture scene\(s\) shortcut-help-open/,
  );
});

test("Status captures are required in the evidence manifest", (t) => {
  const { captures } = fixture(t, { record: scenes.filter((scene) => scene !== "status-connecting") });
  assert.throws(
    () => validateEvidence(parseCaptures(readFileSync(captures, "utf8"))),
    /missing evidence: frostmail\/light did not capture scene\(s\) status-connecting/,
  );
});

for (const scene of paletteScenes) {
  test(`palette and combobox require the ${scene} capture`, (t) => {
    const { captures, source } = fixture(t, { omitFile: `frostmail-light-${scene}.png` });
    assert.throws(
      () => validateEvidence(parseCaptures(readFileSync(captures, "utf8")), { source }),
      { message: `missing evidence: frostmail/light did not capture scene(s) ${scene}` },
    );
  });
}

for (const scene of settingsScenes) {
  test(`SettingsLayout requires the ${scene} capture`, (t) => {
    const { captures, source } = fixture(t, { omitFile: `frostmail-light-${scene}.png` });
    const message = `missing evidence: frostmail/light did not capture scene(s) ${scene}`;
    assert.throws(
      () => validateEvidence(parseCaptures(readFileSync(captures, "utf8")), { source }),
      { message },
      message,
    );
  });
}

for (const scene of tabsSearchScenes) {
  test(`Tabs and search requires the ${scene} capture`, (t) => {
    const { captures, source } = fixture(t, { omitFile: `frostmail-light-${scene}.png` });
    const message = `missing evidence: frostmail/light did not capture scene(s) ${scene}`;
    assert.throws(
      () => validateEvidence(parseCaptures(readFileSync(captures, "utf8")), { source }),
      { message },
      message,
    );
  });
}

for (const scene of shellScenes) {
  test(`shell tours require the ${scene} capture`, (t) => {
    const { captures, source } = fixture(t, { omitFile: `frostmail-light-${scene}.png` });
    assert.throws(
      () => validateEvidence(parseCaptures(readFileSync(captures, "utf8")), { source }),
      { message: `missing evidence: frostmail/light did not capture scene(s) ${scene}` },
    );
  });
}

for (const [index, stage] of shellAcknowledgements.entries()) {
  test(`the live runner rejects a missing ${stage} acknowledgement`, (t) => {
    const result = runSession(t, { omitAcknowledgement: stage });
    assert.equal(result.status, 1, result.stderr);
    const received = shellAcknowledgements[index + 1] ?? "tour-ended";
    assert.ok(result.stderr.includes(`expected ${stage}, got ${received}`), result.stderr);
  });
}
