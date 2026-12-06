#!/usr/bin/env node
// The hosted capture evidence contract of the suite gallery (issue #141).
//
// live.sh records every run it completes and every PNG it captures in a
// captures file. `check` says whether that record is complete: every run
// captured the required scenes, every captured file exists and no produced
// PNG is unrecorded. `manifest` copies the PNGs and writes manifest.json
// beside them: the checkout and run identity plus the display stack, so a
// hosted capture can be compared with a local one. `verify` reads an
// extracted CI artifact and rejects an old one (pictures without a
// manifest), a missing metadata field, a missing scene and a picture that
// no longer matches its recorded digest.
//
// Usage:
//   node suite/gallery/evidence.mjs check --captures FILE [--source DIR]
//   node suite/gallery/evidence.mjs manifest --captures FILE --pictures DIR \
//     --out FILE [--source DIR] [--checkout-rev SHA]
//   node suite/gallery/evidence.mjs verify --artifact DIR
import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  writeFileSync,
} from "node:fs";
import { basename, dirname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

export const SCHEMA_VERSION = 1;
// The minimum a successful run must capture. Optional scenes are still recorded.
export const REQUIRED_SCENES = [
  "main", "forms", "select-open", "shortcut-help-closed", "shortcut-help-open",
  "status-connected", "status-offline", "status-reconnecting", "status-connecting",
  "palette-grouped", "palette-ranked", "palette-loading", "palette-error", "palette-empty",
  "combobox-open", "combobox-chosen", "combobox-empty",
  "settings-page", "settings-results", "settings-empty",
  "tabs-search-initial", "tabs-search-archived", "tabs-search-grid", "tabs-search-file-types", "tabs-search-cleared",
  "command-center-job", "command-center-recovered",
  "wizard-page-1", "wizard-page-2", "wizard-page-3", "wizard-page-4", "pane-workspace",
];
export const REQUIRED_DISPLAY = [
  "os_id",
  "os_version_id",
  "gtk",
  "webkitgtk",
  "xvfb",
  "openbox",
  "imagemagick",
  "fonts_dejavu_core",
  "scene_scale",
  "scene_size",
];
export const REQUIRED_IDENTITY = ["checkout_sha", "generated_utc"];
export const HOSTED_IDENTITY = ["run_id", "run_attempt", "workflow", "job"];
const POLICIES = ["frostmail", "lodge"];
const SCHEMES = ["light", "dark"];
const SCENE_SIZE = "800x380";
const LOCAL = "local";
const UNAVAILABLE = "unavailable";

export class EvidenceError extends Error {
  constructor(message) {
    super(message);
    this.name = "EvidenceError";
  }
}

const fail = (message) => {
  throw new EvidenceError(message);
};

function defaultRun(command, args) {
  return execFileSync(command, args, {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "ignore"],
  });
}

// parseCaptures reads the TSV live.sh writes: a `run` line at the start of
// each policy/scheme pass and a `capture` line for each PNG it kept.
export function parseCaptures(text) {
  const runs = [];
  const captures = [];
  const runKeys = new Set();
  const captureKeys = new Set();
  text.split("\n").forEach((line, index) => {
    if (line.trim() === "") return;
    const where = `captures line ${index + 1}`;
    const fields = line.split("\t");
    if (fields[0] === "run") {
      if (fields.length !== 3) fail(`${where}: a run is <run> <policy> <scheme>, got ${fields.length} fields`);
      const [, policy, scheme] = fields;
      if (!POLICIES.includes(policy)) fail(`${where}: unknown policy ${JSON.stringify(policy)}`);
      if (!SCHEMES.includes(scheme)) fail(`${where}: unknown scheme ${JSON.stringify(scheme)}`);
      const key = `${policy}/${scheme}`;
      if (runKeys.has(key)) fail(`${where}: run ${key} is recorded twice`);
      runKeys.add(key);
      runs.push({ policy, scheme });
      return;
    }
    if (fields[0] === "capture") {
      if (fields.length !== 5) {
        fail(`${where}: a capture is <capture> <policy> <scheme> <scene> <file>, got ${fields.length} fields`);
      }
      const [, policy, scheme, scene, file] = fields;
      if (!POLICIES.includes(policy)) fail(`${where}: unknown policy ${JSON.stringify(policy)}`);
      if (!SCHEMES.includes(scheme)) fail(`${where}: unknown scheme ${JSON.stringify(scheme)}`);
      if (!/^[a-z0-9][a-z0-9-]*$/.test(scene)) fail(`${where}: invalid scene name ${JSON.stringify(scene)}`);
      if (basename(file) !== file || !file.endsWith(".png")) {
        fail(`${where}: capture file ${JSON.stringify(file)} must be a PNG in the capture directory`);
      }
      if (!runKeys.has(`${policy}/${scheme}`)) {
        fail(`${where}: capture ${file} is for ${policy}/${scheme}, which has no completed run`);
      }
      const key = `${policy}/${scheme}/${scene}`;
      if (captureKeys.has(key)) fail(`${where}: ${key} is captured twice`);
      captureKeys.add(key);
      captures.push({ policy, scheme, scene, file });
      return;
    }
    fail(`${where}: unknown record ${JSON.stringify(fields[0])}`);
  });
  return { runs, captures };
}

// validateEvidence is the evidence contract itself: a gallery run that
// passed but kept no picture of a required scene is a failure, and so is a
// PNG that no record claims.
export function validateEvidence({ runs, captures }, { source } = {}) {
  if (runs.length === 0) fail("no completed gallery run was recorded");
  for (const { policy, scheme } of runs) {
    const scenes = new Set(
      captures.filter((c) => c.policy === policy && c.scheme === scheme).map((c) => c.scene),
    );
    const missing = REQUIRED_SCENES.filter((scene) => !scenes.has(scene));
    if (missing.length > 0) {
      fail(`missing evidence: ${policy}/${scheme} did not capture scene(s) ${missing.join(", ")}`);
    }
  }
  if (source === undefined) return;
  const recorded = new Set(captures.map((c) => c.file));
  for (const capture of captures) {
    if (!existsSync(join(source, capture.file))) {
      fail(`missing evidence: ${capture.file} was recorded but is not in ${source}`);
    }
  }
  for (const file of readdirSync(source)) {
    if (file.endsWith(".png") && !recorded.has(file)) {
      fail(`unrecorded capture: ${file} was written but never recorded, so the artifact would be incomplete`);
    }
  }
}

export function sha256File(path) {
  return createHash("sha256").update(readFileSync(path)).digest("hex");
}

export function imageSize(path, run = defaultRun) {
  for (const [command, args] of [
    ["identify", ["-format", "%wx%h", path]],
    ["magick", ["identify", "-format", "%wx%h", path]],
  ]) {
    try {
      const out = run(command, args).trim();
      if (/^[0-9]+x[0-9]+$/.test(out)) return out;
    } catch {
      // The other ImageMagick entry point, or none: verify reports it.
    }
  }
  return UNAVAILABLE;
}

function osRelease({ readFile = readFileSync, path = "/etc/os-release" } = {}) {
  const values = {};
  let text = "";
  try {
    text = readFile(path, "utf8");
  } catch {
    return values;
  }
  for (const line of text.split("\n")) {
    const match = /^([A-Z_]+)=(.*)$/.exec(line);
    if (match) values[match[1]] = match[2].replace(/^"(.*)"$/, "$1");
  }
  return values;
}

function packageVersion(run, name, fallback) {
  const found = (command, args) => {
    try {
      const out = run(command, args).trim().split("\n")[0];
      return out === "" ? "" : out;
    } catch {
      return "";
    }
  };
  return found("dpkg-query", ["-W", "-f=${Version}", name]) || (fallback ? found(...fallback) : "") || UNAVAILABLE;
}

// collectMetadata records only what a reader needs to compare a hosted
// render with a local one: the image or distro, the display stack's
// packages with their versions, and the scene's scale.
export function collectMetadata({ env = process.env, run = defaultRun, readFile = readFileSync } = {}) {
  const os = osRelease({ readFile });
  return {
    os_id: os.ID || UNAVAILABLE,
    os_version_id: os.VERSION_ID || UNAVAILABLE,
    os_pretty_name: os.PRETTY_NAME || UNAVAILABLE,
    runner_image: runnerImage(env, os.PRETTY_NAME),
    gtk: packageVersion(run, "libgtk-4-1", ["pkg-config", "--modversion", "gtk4"]),
    webkitgtk: packageVersion(run, "libwebkitgtk-6.0-4", ["pkg-config", "--modversion", "webkitgtk-6.0"]),
    xvfb: packageVersion(run, "xvfb", ["Xvfb", "-version"]),
    openbox: packageVersion(run, "openbox"),
    imagemagick: packageVersion(run, "imagemagick", ["magick", "-version"]),
    fonts_dejavu_core: packageVersion(run, "fonts-dejavu-core"),
    // live.sh pins the viewport and the scale; the size is read back from
    // the kept pictures in createManifest.
    scene_scale: env.GDK_SCALE || "1",
    scene_size: SCENE_SIZE,
  };
}

function runnerImage(env, fallback) {
  if (env.GITHUB_ACTIONS !== "true") return LOCAL;
  // The runner's image variables identify the hosted stack; a runner that
  // publishes neither still names its distro.
  return [env.ImageOS, env.ImageVersion].filter(Boolean).join("-") || fallback || UNAVAILABLE;
}

export function collectIdentity({
  env = process.env,
  checkoutRev,
  now = new Date(),
  run = defaultRun,
} = {}) {
  const hosted = env.GITHUB_ACTIONS === "true";
  let head = checkoutRev;
  if (head === undefined) {
    try {
      head = run("git", ["rev-parse", "HEAD"]).trim();
    } catch {
      head = UNAVAILABLE;
    }
  }
  const hostedValue = (value) => (hosted ? value || UNAVAILABLE : LOCAL);
  return {
    checkout_sha: head,
    checkout_ref: env.GITHUB_HEAD_REF || env.GITHUB_REF_NAME || LOCAL,
    github_sha: env.GITHUB_SHA || LOCAL,
    github_actions: hosted,
    run_id: hostedValue(env.GITHUB_RUN_ID),
    run_attempt: hostedValue(env.GITHUB_RUN_ATTEMPT),
    workflow: hostedValue(env.GITHUB_WORKFLOW),
    job: hostedValue(env.GITHUB_JOB),
    runner_image: runnerImage(env),
    generated_utc: now.toISOString().replace(/\.\d{3}Z$/, "Z"),
  };
}

// createManifest validates the record, copies each recorded PNG into the
// artifact's picture directory and writes the manifest beside it. An
// unrecorded PNG fails the run, so a scene added later cannot be dropped
// from the artifact silently.
export function createManifest({
  capturesText,
  source,
  pictures,
  artifact,
  identity,
  display,
  imageSize: sizeOf = imageSize,
}) {
  const parsed = parseCaptures(capturesText);
  validateEvidence(parsed, { source });
  mkdirSync(pictures, { recursive: true });
  const prefix = relative(artifact, pictures);
  const entries = parsed.captures.map((capture) => {
    const from = join(source, capture.file);
    const to = join(pictures, capture.file);
    if (resolve(from) !== resolve(to)) copyFileSync(from, to);
    return {
      scene: capture.scene,
      policy: capture.policy,
      scheme: capture.scheme,
      file: prefix === "" ? capture.file : `${prefix.split(sep).join("/")}/${capture.file}`,
      size: sizeOf(to),
      sha256: sha256File(to),
    };
  });
  const base = entries.find((entry) => entry.scene === "main");
  const manifest = {
    schema_version: SCHEMA_VERSION,
    identity,
    display: { ...display, scene_size: base ? base.size : UNAVAILABLE },
    runs: parsed.runs,
    captures: entries,
  };
  mkdirSync(artifact, { recursive: true });
  writeFileSync(join(artifact, "manifest.json"), `${JSON.stringify(manifest, null, 2)}\n`);
  return manifest;
}

function requireFields(group, value, keys, where) {
  const missing = keys.filter((key) => typeof value[key] !== "string" || value[key] === "");
  if (missing.length > 0) fail(`${where} is missing ${missing.join(", ")}`);
}

// verifyArtifact is the gate on the extracted artifact: an old artifact
// (pictures only), a metadata field the comparison needs, a scene that was
// not captured, and a picture that changed since the manifest was written
// all fail.
export function verifyArtifact(artifact, { imageSize: sizeOf = imageSize } = {}) {
  const manifestPath = join(artifact, "manifest.json");
  if (!existsSync(manifestPath)) {
    fail(`old artifact: ${artifact} has no manifest.json; re-run the suite-live job and use its upload`);
  }
  let manifest;
  try {
    manifest = JSON.parse(readFileSync(manifestPath, "utf8"));
  } catch (error) {
    fail(`manifest.json is not valid JSON: ${error.message}`);
  }
  if (manifest.schema_version !== SCHEMA_VERSION) {
    fail(`manifest.json schema_version ${JSON.stringify(manifest.schema_version)}, want ${SCHEMA_VERSION}`);
  }
  const { identity = {}, display = {}, captures = [], runs = [] } = manifest;
  requireFields("identity", identity, REQUIRED_IDENTITY, "manifest identity");
  if (!/^[0-9a-f]{40}$/.test(identity.checkout_sha)) {
    fail(`manifest identity.checkout_sha ${JSON.stringify(identity.checkout_sha)} is not a full commit SHA`);
  }
  if (identity.github_actions === true) {
    requireFields("identity", identity, HOSTED_IDENTITY, "the hosted manifest identity");
    for (const key of HOSTED_IDENTITY) {
      if (identity[key] === LOCAL || identity[key] === UNAVAILABLE) {
        fail(`manifest identity.${key} is ${JSON.stringify(identity[key])}, so this hosted run has no unique identity`);
      }
    }
  }
  requireFields("display", display, REQUIRED_DISPLAY, "manifest display");
  if (identity.github_actions === true) {
    const unresolved = REQUIRED_DISPLAY.filter(
      (key) => display[key] === LOCAL || display[key] === UNAVAILABLE,
    );
    if (unresolved.length > 0) {
      fail(`manifest display has no hosted value for ${unresolved.join(", ")}; the runner stack is not pinned enough to compare`);
    }
  }
  if (!Array.isArray(captures) || captures.length === 0) fail("manifest records no captures");
  const recorded = new Set();
  for (const capture of captures) {
    const { file, sha256, size } = capture;
    if (typeof file !== "string" || file.startsWith("/") || file.includes("..")) {
      fail(`manifest capture path ${JSON.stringify(file)} must stay inside the artifact`);
    }
    recorded.add(file);
    const path = join(artifact, file);
    if (!existsSync(path)) fail(`missing evidence: ${file} is in the manifest but not in the artifact`);
    const actual = sha256File(path);
    if (actual !== sha256) fail(`picture ${file} does not match its manifest sha256 (recorded ${sha256}, found ${actual})`);
    if (size !== SCENE_SIZE) fail(`picture ${file} is recorded at ${size}, want ${SCENE_SIZE}`);
    if (sizeOf(path) !== SCENE_SIZE) fail(`picture ${file} is ${sizeOf(path)} on disk, want ${SCENE_SIZE}`);
  }
  const parsed = parseCaptures(
    runs.map((run) => `run\t${run.policy}\t${run.scheme}`).join("\n") +
      "\n" +
      captures.map((c) => `capture\t${c.policy}\t${c.scheme}\t${c.scene}\t${basename(c.file)}`).join("\n"),
  );
  validateEvidence(parsed);
  // The pictures directory is everything the manifest's first capture
  // points into; any PNG there that is unrecorded means the artifact is
  // incomplete.
  const pictures = dirname(join(artifact, captures[0].file));
  for (const file of readdirSync(pictures)) {
    const rel = relative(artifact, join(pictures, file)).split(sep).join("/");
    if (file.endsWith(".png") && !recorded.has(rel)) fail(`unrecorded capture: ${rel} has no manifest entry`);
  }
  return manifest;
}

function options(args) {
  const values = {};
  for (let i = 0; i < args.length; i += 2) {
    const flag = args[i];
    if (!flag.startsWith("--") || i + 1 >= args.length || args[i + 1].startsWith("--")) {
      fail(`usage: unexpected argument ${JSON.stringify(flag)}`);
    }
    values[flag.slice(2)] = args[i + 1];
  }
  return values;
}

function main(argv) {
  const [command, ...rest] = argv;
  if (command === "check") {
    const { captures, source } = options(rest);
    if (!captures) fail("usage: evidence.mjs check --captures FILE [--source DIR]");
    validateEvidence(parseCaptures(readFileSync(captures, "utf8")), { source });
    return;
  }
  if (command === "manifest") {
    const { captures, source, pictures, out, "checkout-rev": checkoutRev } = options(rest);
    if (!captures || !source || !pictures || !out) {
      fail("usage: evidence.mjs manifest --captures FILE --source DIR --pictures DIR --out FILE");
    }
    const artifact = dirname(resolve(out));
    createManifest({
      capturesText: readFileSync(captures, "utf8"),
      source,
      pictures,
      artifact,
      identity: collectIdentity({ checkoutRev }),
      display: collectMetadata(),
    });
    return;
  }
  if (command === "verify") {
    const { artifact } = options(rest);
    if (!artifact) fail("usage: evidence.mjs verify --artifact DIR");
    verifyArtifact(artifact);
    return;
  }
  fail("usage: evidence.mjs <check|manifest|verify> [options]");
}

const invoked = process.argv[1] ? resolve(process.argv[1]) : "";
if (invoked === resolve(fileURLToPath(import.meta.url))) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    if (!(error instanceof EvidenceError)) throw error;
    console.error(`suite-live evidence: ${error.message}`);
    process.exit(1);
  }
}
