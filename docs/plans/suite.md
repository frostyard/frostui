# Plan: The suite kit for apps on Wails

This plan builds the suite kit in `suite/`
([design](../design/suite.md),
[ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
[ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md),
[ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md),
[ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md),
[ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md)).
It serves the org's priority of moving the GUI apps to one toolkit, now
Wails v3.

It runs in this order:
1. it moves lodge's UI package here, and lodge, frostnotes, frostmarks,
   Porter and Frostmail re-pin to it
   ([lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md));
2. it builds the controls on shadcn/ui and Base UI, and then the 3 shells;
3. it builds Linux's desktop integration;
4. it takes Windows from Frostmail's Wails client
   ([ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md));
5. Frostmail's Wails client moves onto it, on Linux and Windows together;
6. it adds macOS.

Porting ChairLift and the Firn GUI, and each app's move from its own
controls to the kit's, are plans and work of their own.

**Rules for every step:**
- **Gates:** the [gate map](../design/suite.md#versions-and-gates) says
  which local target and which CI job run each check. A step that adds a
  manifest adds its Dependabot directory and its risk-path entries in the
  same PR (core baseline B13 and B6). Manifests and their locks are L2
  with `supply chain:`. Code that decides policy, opens links or launches
  apps is L2 with `auth:`, as the root's `opener.go` is.
- **Specs:** a step that adds an export adds its contract to
  `docs/specs/suite-web.md` (the web package) or `docs/specs/suite.md` (the
  Go module) in the same PR. A step that adds a bridge variable adds its
  row to the spec's bridge table.
- **Size:** each PR stays under 1,500 changed lines as the org's PR gate
  counts them. A step that would pass it is split before it runs.
- **Releases:** each phase ends with a version PR and a tag. The version
  PR sets `suite/web/package.json`'s version and `suite/web/CHANGELOG.md`'s
  top heading, and nothing else. Brian then runs `make bump-suite`. No step
  tags. Since P2-S5, `make bump-suite`'s `make suite-check` builds the
  gallery with cgo, so the machine that tags needs `libgtk-4-dev` and
  `libwebkitgtk-6.0-dev`.
- **The tag check** closes each tag step. In an empty directory outside
  any checkout:
  - `git ls-remote https://github.com/frostyard/frostui 'refs/tags/suite/vX.Y.Z^{}'`
    gives the tag's commit, C;
  - with `GOPROXY=direct`, `go mod download -json github.com/frostyard/frostui/suite@vX.Y.Z`
    shows `Origin.Hash` equal to C, and with the default proxy the version
    resolves;
  - in a new package, `pnpm add 'github:frostyard/frostui#suite/vX.Y.Z&path:suite/web'`
    (quoted) writes a lock whose resolution for `@frostyard/frostui` names
    C.

## Phase 1 — The look moves here (medium)

- `suite/web` is lodge-ui 0.7.0 with its history, as
  `@frostyard/frostui`. The Go module starts with its guards and no API
  ([design: the look](../design/suite.md#the-look),
  [versions and gates](../design/suite.md#versions-and-gates)).
- The 5 users re-pin. Each shows that its built CSS is unchanged.
  lodge's `ui/` ends with a pointer release, and then leaves lodge.
- The phase starts after lodge's docs PR for ADR-0027 has merged.
- **Done when:** the tag check passes for `suite/v0.8.0`, and in each of
  lodge, frostnotes, frostmarks, Porter and Frostmail, the lockfile
  resolves `@frostyard/frostui` at that tag. Each re-pin's PR shows a CSS
  diff that is empty. `git log origin/main -- suite/web` in frostui shows
  lodge's `ui/` commits, each with its `Lodge-Commit` trailer. lodge's
  `main` has no `ui/`, and its required checks no longer name `ui-check`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P1-S1a | frostyard/frostui | **Import the source, with its history.** This is the first of 4 history imports, all from 1 pinned cut: lodge `2829799` (`main` at ADR-0027's merge; `ui/` last changed in 9ec6430).<br>**Procedure,** in a throwaway clone of lodge, never in a working checkout. `git filter-repo` is a pinned release installed only there, and its version is in the PR body:<br>1. **One ref, in a fresh clone:** in a first scratch clone of lodge, `git branch cut 2829799`; then `git clone --no-local --single-branch --no-tags --branch cut` of that clone into a second scratch clone, where filter-repo runs with `--refs refs/heads/cut`. filter-repo refuses a clone that is not fresh, so nothing is checked out or deleted in the second clone first;<br>2. `--path` for this step's files only, and `--path-rename ui/:suite/web/`;<br>3. `--replace-message` maps each name of the public-text list to a role word (commit 9475c12 names one);<br>4. a commit callback adds `Lodge-Commit: <original SHA>` to each message;<br>5. only the rewritten `cut` branch is fetched into a frostui branch and merged with `--allow-unrelated-histories`;<br>6. the PR merges with a merge commit, never squash or rebase, so `main` keeps the commits.<br>**Files:** `ui/src/`, `ui/tsconfig.json`, `ui/biome.json` and `ui/vitest.config.ts`, byte-equal to the cut.<br>**Inert until P1-S1d:** no manifest, so no gate, Dependabot or risk-path change yet. | `make ci` green, and no file outside `suite/web/` changes. pr-gate counts about 1,449 changed lines. The files under `suite/web/` are byte-equal to the cut's. **History, in the PR body:** the public-text grep over every message and every file of the rewritten commits returns nothing; each rewritten commit has its trailer; filter-repo's `commit-map` is attached; every original ID in it is an ancestor of `2829799` (`git merge-base --is-ancestor`); and the set of trailer SHAs contains every SHA of `git rev-list --full-history --no-merges 2829799 -- <this step's paths>`. | S | – |
| P1-S1b | frostyard/frostui | **Import the tests and the changelog, with their history**, as P1-S1a, from the same cut.<br>**Files:** `ui/test/` and `ui/CHANGELOG.md`, byte-equal to the cut. Inert until P1-S1d. | The same evidence as P1-S1a for these files. pr-gate counts about 1,374 changed lines. | S | P1-S1a |
| P1-S1c | frostyard/frostui | **Import the lockfile, with its history**, as P1-S1a, from the same cut.<br>**Files:** `ui/pnpm-lock.yaml` and `ui/pnpm-workspace.yaml`, byte-equal to the cut.<br>**Risk paths:** `suite/web/pnpm-lock.yaml` at L2 (`supply chain:`), in this PR.<br>pr-gate counts a lockfile below the repository root: its `pnpm-lock.yaml` pattern matches the root path only. Inert until P1-S1d. | The same evidence as P1-S1a for these files. pr-gate counts about 1,435 changed lines. | S | P1-S1b |
| P1-S1d | frostyard/frostui | **The package and its gate.**<br>**Import:** `ui/package.json` and `ui/README.md` with their history, as P1-S1a, from the same cut.<br>**Package:** renamed to `@frostyard/frostui`, version `0.8.0`, with lodge-ui's exports and peers unchanged. Its CHANGELOG continues with a 0.8.0 entry ("moved from lodge; no change"). The README's and CHANGELOG's relative links into lodge become `https://github.com/frostyard/lodge/blob/main/...` links.<br>**License:** lodge's `ui/` has no license file of its own. `suite/web/LICENSE` is lodge's MIT text with its copyright line. `suite/web/NOTICE` names Inter (`@fontsource-variable/inter`, OFL-1.1). `files` gains both.<br>**Gate:** `make suite-web-check` installs with `pnpm install --frozen-lockfile` (mise's Node, pnpm from `packageManager`), then runs Biome, tsc and Vitest.<br>**`make ci` splits in 2:** `make ci-legacy` is what `make ci` runs today, and `make suite-ci` holds the suite's checks, starting with `suite-web-check`. `make ci` runs both. The `verify` job keeps its name and its setup, and runs `make ci-legacy BASE="$BASE"`. A new `suite` job, with its own setup (mise's Node, pnpm), runs `make suite-ci`. Both jobs are SHA-pinned, with `permissions: {}` and `persist-credentials: false`.<br>**Guard:** `TestCIJobsRunEveryMakeCIPart` (in `internal/repocheck`) checks that each target that `make ci` runs is run by exactly 1 job of `ci.yml` (baseline B12). It fails on a fixture with a target no job runs.<br>**Repository files:** Dependabot gets an npm entry for `/suite/web` (monthly, 1 group `"*"`). `suite/web/package.json` becomes an L2 risk path.<br>**Spec:** lodge's `docs/specs/ui-package.md` at the cut moves to `docs/specs/suite-web.md`, with its rules unchanged, its links rewritten, and an exports section that lists what the export tests check. It is indexed in `docs/README.md` and linked from the design.<br>**Status:** ADR-0015, ADR-0016 and ADR-0017 become Accepted, dated the merge of this plan's PR.<br>**Must not change:** the root module's gates, or any token value. | **Gates:** `make suite-web-check` and `make ci` green: lodge-ui's tests, the contrast test included. `TestCIJobsRunEveryMakeCIPart` passes and fails on its fixture. The `verify` job's log shows no pnpm or Node package install.<br>**Exports:**<br>- `exports: ./react's API equals lodge-ui 0.7.0's`, against a committed snapshot of its names and types;<br>- `exports: every 0.7.0 export path is kept`;<br>- `exports: the shipped files equal 0.7.0's, apart from LICENSE and NOTICE`;<br>- `package: the packed file list holds LICENSE and NOTICE`.<br>**History:** as P1-S1a, for these files.<br>**Size:** pr-gate counts under 1,500 changed lines (about 850 expected). If it would pass the cap, an inert step lands first with only `LICENSE`, `NOTICE`, the export tests and their committed API snapshot, which nothing runs without `package.json`. `package.json`, the spec, the Make targets and the `suite` job still land together in this step.<br>**After the merge, on `main`:** The set of trailer SHAs across the 4 imports contains every SHA of `git rev-list --full-history --no-merges 2829799 -- ui/`. Every file under `suite/web/` equals the cut's, apart from: the rename, the version, the 0.8.0 entry, the rewritten links, `LICENSE`, `NOTICE`, and the new export tests with their committed API snapshot. | M | P1-S1c |
| P1-S2 | frostyard/frostui | **The Go module `suite/`** (`github.com/frostyard/frostui/suite`): `go.mod` and a `doc.go`.<br>**Guards:**<br>- `suite/imports_test.go` holds ADR-0015 decision 7's import rule, with fixtures;<br>- `suite/api.txt` pins the exported API (empty now), with `TestSuiteExportedAPIIsUnchanged` and a fixture that adds an export and must fail.<br>**Make:**<br>- `SUITE_MODULES` with its own tidy, vet, lint and test loop;<br>- `make suite-check` runs that loop and `make suite-web-check`, and `make suite-ci` runs it;<br>- `make suite-cross` vets `suite` for windows/amd64 and windows/arm64, and `make suite-ci` runs it;<br>- CI's `suite` job still runs `make suite-ci`. `suite-windows` and `suite-macos` jobs run `go vet` and `go test` in `suite` on hosted runners. They are SHA-pinned, with `permissions: {}` and `persist-credentials: false`;<br>- `suite-windows` and `suite-macos` are the only checks outside `make ci`, under ADR-0015 decision 6's exception to core's local gate. AGENTS.md names them and links that decision;<br>- the root's `CGO_ENABLED=0`, js/wasm and cross loops and `TestCrossTargetsAreListedEverywhere` keep their modules.<br>**Tags: `make bump-suite`.** It refuses unless all of these hold:<br>- the tree is clean and equals `origin/main`;<br>- the version equals `suite/web/package.json`'s and the CHANGELOG's top heading;<br>- `make suite-check` passes.<br>VERSION is required for the first tag. After it, the version is `svu next` over `suite/v*`, counting only commits under `suite/`. It pushes an annotated tag. `.svu.yml` and `make bump` stay `v*`-only. `TestSuiteVersionParity` holds `package.json` and the CHANGELOG equal.<br>**Spec:** `docs/specs/suite.md`, with the imports, the API pin and the tags.<br>**Repository files:**<br>- Dependabot: `/suite` joins the gomod entry;<br>- risk paths: `suite/go.mod` and `suite/go.sum` (L2, `supply chain:`), `suite/imports_test.go` and `suite/api.txt` (L2, `governance:`), and the bump script (L1, `publication:`);<br>- AGENTS.md: scope clauses for 3 kits, the gate map and the third tag series;<br>- SECURITY.md: the supported series. | **Gates:** `make ci` green with `suite/` in it, and the legacy loops unchanged: the diff adds no module to them.<br>**Failing fixtures:**<br>- `TestSuiteVersionParity` fails on a mismatched fixture;<br>- `TestSuiteExportedAPIIsUnchanged` fails on its fixture;<br>- a test of `bump-suite` refuses a version that differs from `package.json`, a dirty tree, and a missing VERSION while no `suite/v*` tag exists.<br>**Other platforms:** `suite-windows` and `suite-macos` green on the PR, before the first tag.<br>**Required checks:** Brian is asked to add `suite`, `suite-windows` and `suite-macos` to `main`'s required checks, together with the fix of #108 (baseline B18). His read-back of the rules is in the PR. | M | P1-S1d |
| P1-S3 | frostyard/frostui | Ask Brian to tag `suite/v0.8.0` (`make bump-suite VERSION=suite/v0.8.0`) on `main`. P1-S1d set the version, so no version PR is needed. | The tag check passes for `suite/v0.8.0`. | S | P1-S2 |
| P1-S4 | frostyard/lodge | **lodge's shell re-pins:** `shell/package.json` takes `'github:frostyard/frostui#suite/v0.8.0&path:suite/web'` in place of `link:../ui`, and its imports are renamed. Drop `../ui` from `shell/vite.config.ts`'s file-system allow in this step. `ui/`, `make ui-check` and its CI job stay. | `make shell-check` green, with the raw-token theme-color test passing against the pinned package. `make shell-build`'s CSS is byte-equal to `main`'s, after content-hash names are removed (the diff is in the PR body). The snapshot `.deb` builds. | S | P1-S3 |
| P1-S5 | frostyard/frostnotes | **`app/` re-pins:** the package, its lock and its imports, with `@source` paths renamed where used. | The app's checks green. The built CSS is byte-equal to `main`'s, after content-hash names are removed (the diff is in the PR body). | S | P1-S3 |
| P1-S6 | frostyard/frostmarks | **`web/` re-pins**, as P1-S5. | The same evidence as P1-S5, plus `make ci` green. | S | P1-S3 |
| P1-S7 | frostyard/porter | **`web/` re-pins** (CSS only), as P1-S5. | The same evidence as P1-S5. | S | P1-S3 |
| P1-S8 | frostyard/frostmail | **`cmd/frostmail-wails/frontend` re-pins**: the package, its frozen lock, its imports and its `@source` paths only. No shell code moves. If the Flatpak already holds the Wails client (plan 0020 Phase 4 is done), the UI artifact path of frostmail ADR-0067 runs again: `frontend/dist` from the frozen lock outside the sandbox, then the network-disabled Flatpak build that embeds it. | `make wails-ui-check` green. `make wails-ui`'s CSS is byte-equal to `main`'s, after content-hash names are removed, with the same toolchain. If Phase 4 is done, the Flatpak workflow's offline build passes on the PR. | S | P1-S3 |
| P1-S9 | frostyard/lodge | **The pointer release:** `ui/README.md`, `ui/CHANGELOG.md` (a 0.7.1 entry) and `ui/package.json`'s version, naming the new home. Nothing else in `ui/` changes. Then ask Brian to tag `ui/v0.7.1`. | `make ui-check` green. The diff touches only those 3 files. Tag `ui/v0.7.1` observed. | S | P1-S3 |
| P1-S10 | frostyard/lodge | **Remove `ui/`.** This takes out:<br>- `make ui-check` and its CI job;<br>- `/ui` from Dependabot's npm entry;<br>- `ui/`'s lines in AGENTS.md (the 4 series become 3), the PR template and the Makefile.<br>`docs/specs/ui-package.md` becomes an indexed page that points to frostui's `docs/specs/suite-web.md`. It keeps every heading that a lodge doc links to (`#tokens`, `#rules` and the others), each pointing to its section there. Links to removed `ui/` files are rewritten.<br>**Every description of the old package or its link** is rewritten to what the shell has from P1-S4, `@frostyard/frostui` at a `suite/v*` tag: in AGENTS.md, the opening, the scope list, the layout, the tag-series table, Internal dependencies and Who uses it (both say the shell links `../ui`, and Who uses it gives apps a `lodge#ui/vX.Y.Z` pin); README.md's libraries; SECURITY.md's supported versions; `docs/design/overview.md`'s `ui/` entry; `docs/specs/shell.md`'s Colours and type; `.svu.yml`'s comment on the library tag series; and `docs/README.md`'s index line. The ADRs and `docs/plans/0001-roadmap.md` are history: their statements stay, and only a link of theirs to a removed `ui/` file is repaired, to that file at P1-S9's `ui/v0.7.1` tag (ADR-0021's link to `ui/CHANGELOG.md` becomes `https://github.com/frostyard/lodge/blob/ui/v0.7.1/ui/CHANGELOG.md`). ADR-0018's status names ADR-0027 for its home and tags.<br>**Order:**<br>1. The PR is opened with the `lodge-ui (make ui-check)` job still in place and green.<br>2. Brian removes only that context from both rulesets of `main` (26867205 and 25550793), and reads them back.<br>3. A commit then drops the job, and the PR merges. | **Gates:** `make ci` green. `internal/repocheck` passes: every relative link and fragment resolves.<br>**No user left:** in each of lodge, frostnotes, frostmarks, Porter and Frostmail, `git grep -nE 'lodge-ui\|frostyard/lodge#ui/'` runs over the whole tree of a default-branch checkout at a recorded commit: manifests, lockfiles, imports, build files, and Flatpak and offline-source files. No hit is an active use: a dependency, an import, a build input or a fetched source. Every other hit is listed and classed, such as ADR-0018's and ADR-0027's history, or lodge's own `ui/` and job before this PR merges. The table of commits, hits and classes is in the PR body.<br>**This PR's tree:** `git grep` over the PR's head finds no `ui/` directory, no `ui-check` target or job, and no `/ui` Dependabot directory. `git grep -nE 'lodge-ui\|\.\./ui\|lodge#ui/'` over the PR's head has hits only in `docs/adr/`, `docs/plans/0001-roadmap.md` and the pointer page.<br>**Old tag series:** `git grep -nE 'ui/v\|path:ui'` over the PR's head is classed in the PR body, hit by hit. A current configuration comment or an active reference (such as `.svu.yml`, AGENTS.md's tag table and tag refs, SECURITY.md) is updated. A dated snapshot (such as `docs/design/overview.md`'s state of 2026-10-22), a test fixture or a correction record's evidence stays, with its class.<br>**Preflight:** before the work starts, both greps also run on the PR's base, after P1-S4..S9 have merged and `ui/v0.7.1` is tagged, to list what the work covers. The audits above, on the PR's head, are the ones that close the step.<br>**Rulesets:** Brian's read-back is in the PR before the job's removal merges. It shows `lodge-ui (make ui-check)` gone and every other required context unchanged. | M | P1-S4, P1-S5, P1-S6, P1-S7, P1-S8, P1-S9 |

## Phase 2 — The ground for the controls (medium)

- `controls.css`, the theme bridge, and the `./controls` subpath on Base
  UI. The test harness. The tokens that the controls need. The gallery as
  a Wails app ([design: controls](../design/suite.md#controls)).
- **Done when:** `make suite-live` opens the gallery in a real GTK 4 window
  under Xvfb, showing `Button` in each variant, in both schemes, with
  pictures kept. A look-only fixture app's production bundle holds no
  React, Base UI or Wails code. The tag check passes for `suite/v0.9.0`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P2-S1 | frostyard/frostui | **The bridge, with today's tokens only.**<br>**Bridge:** `suite/web/src/controls.css`, the `--ui-*` namespace and its `@theme inline` map ([design](../design/suite.md#controls)). It maps only tokens that 0.8.0 has, and never redefines an existing utility.<br>**Subpath:** `./controls`, with no control yet. Base UI is pinned, and its CSP provider is set to inject no style element. A portal container carries `data-theme`.<br>**Provenance:** `src/controls/UPSTREAM.md` (shadcn's style and revision) and `LICENSES/` (shadcn MIT, Base UI MIT).<br>**Spec:** [the web spec](../specs/suite-web.md#controls-bridge) gains the bridge table (each `--ui-*` variable and its token) and the `./controls` contract. | `make suite-check` green, with these tests:<br>- `bridge: every --ui variable used by a copy is defined`, which fails on a fixture copy that uses an unmapped variable;<br>- `bridge: copies hold no raw color or size`;<br>- `bridge: existing utilities keep their meaning` (`--color-primary` and `--accent` unchanged);<br>- `spec: the bridge table equals controls.css`;<br>- `exports: ./react's API equals lodge-ui 0.7.0's`, still passing. | M | P1-S3 |
| P2-S2 | frostyard/frostui | **The harness and the look-only check.**<br>**Harness:** Vitest on happy-dom, axe-core (a development dependency) with portal content included, fake timers and reduced motion.<br>**Fixture:** `fixtures/look-only` has no manifest of its own. It imports only the CSS and `./theme`, and is built by `suite/web`'s own Vite. | `make suite-check` green, with `harness: axe catches a known violation`, also inside a portal, and `look-only bundle has no react, base-ui or wails code`. | S | P2-S1 |
| P2-S3 | frostyard/frostui | **New tokens**, none of which changes an existing value:<br>- `--danger`, `--warning` and `--success`, with their `-contrast` pairs;<br>- `--radius-control`, at the radius that today's controls draw;<br>- `--accent-contrast-muted`, for secondary and tertiary text on the accent.<br>`--text-tertiary` keeps its value: no one color reaches 4.5:1 both on the window and on the accent, in either scheme. CHANGELOG entries under "Added". | The contrast test covers each new pair at 4.5:1 or above in both schemes, `--accent-contrast-muted` on `--accent` included. `tokens: no 0.8.0 token changes its value` passes against a fixture of 0.8.0's values. The PR body shows Frostmail's message row on the accent, drawn with the new token, beside today's. Frostmail switches in its own work. | S | P1-S3 |
| P2-S4 | frostyard/frostui | **`Button`** (default, primary, quiet, danger, icon), copied from shadcn's Base UI registry and rewritten to the namespace. The bridge maps `--ui-destructive` from `--danger` and the radius from `--radius-control`, and the spec's table gains those rows. | `make suite-check` green, with `Button: keyboard and focus`, axe in each variant, and the bridge and spec tests. | S | P2-S1, P2-S2, P2-S3 |
| P2-S5 | frostyard/frostui | **The gallery on Linux**, `suite/gallery`: a Wails v3 app and a module of its own, never tagged, with `replace ../` and its web part linked to `../web`. It shows each `./controls` export in both schemes and in its states, with deterministic fonts, scale and input.<br>**`make suite-live`:**<br>- `xvfb-run`, `dbus-run-session`, openbox as the window manager, `GDK_BACKEND=x11`, as Frostmail's `scripts/wails-live.sh`;<br>- it waits for the page's ready event, never a sleep;<br>- its pictures go in `suite/gallery/pictures/linux`.<br>**Make:** `suite/gallery` joins `SUITE_MODULES`, and `make suite-live` joins `make suite-ci`. Xvfb, D-Bus, openbox, GTK 4 and WebKitGTK 6.0 are local prerequisites, as Node is: the target names a missing one and fails.<br>**CI:** the `suite` job installs GTK 4 and WebKitGTK 6.0 on a pinned Ubuntu runner image. `suite-live` gets a job of its own with Xvfb, D-Bus and openbox installed, and `make suite-ci` is split so that each of its targets runs in exactly 1 job. AGENTS.md names the image and the packages.<br>**Repository files:** `/suite/gallery` and the gallery's web directory join Dependabot's gomod and npm entries. The gallery's manifests and locks become L2. | **Real window:** `make suite-live` green in the `suite-live` job, with its pictures committed. The gallery runs under Frostmail's Wails page policy and, in a second run, lodge's app policy, with no violation in WebKitGTK's console.<br>**Gates:** `make ci` green with the gallery in `SUITE_MODULES` and `suite-live` in it.<br>**Required checks:** Brian is asked to require `suite-live`. | M | P2-S4 |
| P2-S6 | frostyard/frostui | **The gallery on Windows and macOS:** the `suite-windows` and `suite-macos` jobs from P1-S2 extend to each module of `SUITE_MODULES`, and build the gallery. `make suite-cross` takes the gallery too. | Both jobs green on the PR, with the gallery built. The design's gate map matches the jobs. | S | P2-S5 |
| P2-S7 | frostyard/frostui | Version PR for 0.9.0, then ask Brian to tag `suite/v0.9.0`. | The tag check passes for `suite/v0.9.0`. | S | P2-S6 |

## Phase 3 — The controls (large)

- Every row of the [controls table](../design/suite.md#controls) except the
  wizard frame, which comes in Phase 4. Each is copied from shadcn's Base
  UI registry where the table names one, rewritten to the namespace,
  recorded in `UPSTREAM.md`, and drawn in the gallery.
- **Each row is its own acceptance:**
  - its contract and bridge rows in the spec;
  - axe tests;
  - its keyboard path (open, move, choose, dismiss);
  - the focus's return, also when the trigger is gone;
  - gallery pictures in both schemes and its states.

  Any real-window case of its own runs in `make suite-live`.
- **Done when:** the gallery's pictures show every control of the table in
  both schemes and their states, under Xvfb. The tag check passes for
  `suite/v0.10.0`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P3-S1 | frostyard/frostui | **Forms:** Input, TextArea, Select, Checkbox, Switch, RadioGroup, and Field (label, description, error, invalid). | Each control's acceptance. `Field: error is announced and linked by aria-describedby`. | M | P2-S7 |
| P3-S2 | frostyard/frostui | **Modal surfaces:** Dialog, Sheet and Drawer. Portals mount in the kit container. | `Dialog: focus returns when the trigger unmounts`, and a nested dialog closes with Escape one at a time. `make suite-live`: a dialog traps focus and makes the page inert in WebKitGTK. | M | P2-S7 |
| P3-S3 | frostyard/frostui | **`ConfirmDialog`**, on Alert Dialog:<br>- a busy state, during which a second request waits in a queue;<br>- an error kept in the dialog;<br>- cancel as the default. | `ConfirmDialog: a second request waits while the first is busy`, `ConfirmDialog: an error stays and the dialog stays open`, `ConfirmDialog: Escape and Enter on open choose cancel`. | S | P3-S2 |
| P3-S4 | frostyard/frostui | **Menus and tooltips:** DropdownMenu and ContextMenu (browser), and Tooltip. | `DropdownMenu: typeahead and arrow keys`, `ContextMenu: opens at the pointer and returns focus`, `Tooltip: shows on focus and hides on Escape`. | M | P2-S7 |
| P3-S5 | frostyard/frostui | **Toasts and alerts:**<br>- Toast, with an action, a countdown that pauses on hover and focus, and an announcement;<br>- Alert as a banner and an inline error with Retry. | `Toast: countdown pauses on hover and focus`, `Toast: action runs once`, `Toast: is announced politely`, `Alert: Retry is a button and is announced`. | M | P2-S7 |
| P3-S6 | frostyard/frostui | **States and small parts:** Empty, Loading and Problem states; Spinner, Progress, Badge, Avatar; CodeBlock (text and Copy, no highlighter). | `Progress: determinate has aria-valuenow`, `CodeBlock: Copy copies the text and announces it`, `Avatar: falls back to initials`. | M | P2-S7 |
| P3-S7 | frostyard/frostui | **Tabs and search:** Tabs, ToggleGroup, and SearchField (an Input Group with clear). | `Tabs: arrow keys move and activate`, `ToggleGroup: one or many by prop`, `SearchField: clear empties and keeps focus`. | M | P2-S7 |
| P3-S8 | frostyard/frostui | **Panes and the source list:**<br>- Resizable, with react-resizable-panels pinned; sizes come from the app and changes go back to it;<br>- SourceList, on Sidebar: sections, items and counts, controlled. | `Resizable: keyboard resize and min sizes from props`, `SourceList: selection is controlled`. Pictures narrow included. | M | P2-S7 |
| P3-S9 | frostyard/frostui | **Shared ranking fixtures:** the root's `palette_rank_test.go` cases move to `testdata/palette-rank.json`, which the Go test reads. Same cases, same order. The root kit's code does not change. | `make ci` green. `TestMatchScoresForRanking`, `TestFilterScoresHintsAndKeepsTies` and `TestRankKeepsTiesAndCutsAfterSorting` read their cases from the file and pass. The diff of the root module is the test and the new file only. | S | P2-S7 |
| P3-S10 | frostyard/frostui | **The palette and the autocomplete.**<br>`CommandPalette`: cmdk's input and list (pinned) inside the kit's Base UI dialog, with `shouldFilter={false}` so that cmdk never re-sorts. Ranking is `match.ts`, a port of the MyGo kit's `Match`, `Filter` and `Rank`.<br>**Sources** follow `PaletteSource`: stable IDs, a query ID, an answer now or later, and loading, error and empty states.<br>**Pinned order:**<br>- an empty query lists every command, grouped, with groups in the order of their first command (as `Filter`);<br>- a query gives 1 ranked list, best first, and ties keep source order, then item order (as `ranked`);<br>- a second item with the same ID is dropped: the first source's wins.<br>`Combobox`: shadcn's Base UI Combobox. | `match: golden fixtures equal the MyGo kit's`, reading `testdata/palette-rank.json`. Also:<br>- `palette: an empty query groups by first appearance`;<br>- `palette: ties keep source then item order`;<br>- `palette: a duplicate ID keeps the first source's item`;<br>- `palette: a stale answer is dropped`;<br>- `palette: Enter runs the highlighted command`;<br>- `Combobox: typeahead and keyboard choose`;<br>- `cmdk's Dialog is not imported` (an import check). | M | P3-S2, P3-S9 |
| P3-S11 | frostyard/frostui | **Cards and rows:** Card, PageHeader, SectionHeader, KeyValues, SwitchRow, CommandRow, Collapsible. | `SwitchRow: role switch and label`, `Collapsible: toggles with Enter and Space and sets aria-expanded`. | M | P3-S1 |
| P3-S12 | frostyard/frostui | **`SettingsLayout`**, with a page list and search over titles, subtitles, keywords and values: whole words, as the MyGo kit's. | `SettingsLayout: a search finds a setting on another page`, `SettingsLayout: whole words only`, `SettingsLayout: no result shows the empty state`. | M | P3-S7, P3-S11 |
| P3-S13 | frostyard/frostui | **`Toolbar`**, which fits its width (from Frostmail's `fit.ts`). Actions that do not fit go into a menu. | `Toolbar: actions overflow into a menu as the width shrinks`, `Toolbar: the overflow menu keeps their order`. | S | P3-S4 |
| P3-S14 | frostyard/frostui | **The key map**, `keymap.ts`:<br>- a pure API that parses, normalizes, formats and matches chords;<br>- `Mod` is Cmd on macOS and Ctrl elsewhere;<br>- named keys and function keys;<br>- scopes, where an editor scope and an input method's composition never fire;<br>- a `ShortcutHelp` dialog over Kbd.<br>Apps install their own handlers. | `keymap: Mod formats as Cmd on macOS and Ctrl elsewhere`, `keymap: no match during composition`, `keymap: an editor scope wins over the window's`, and `ShortcutHelp: lists the app's bindings by group`. | M | P3-S2 |
| P3-S15 | frostyard/frostui | **Status:**<br>- StepList, with steps waiting, running, done, failed and skipped, and timers;<br>- ConnectionStatus and a connecting screen;<br>- StatusBar items. | `StepList: a running step shows its elapsed time` (fake clock), and `ConnectionStatus: offline and reconnecting are announced`. | M | P3-S6 |
| P3-S17 | frostyard/frostui | Add the existing Tabs and search example to the hosted Xvfb tour through a key probe registered in `registerKeyProbes`. The tour must reach the same controls as `?example=tabs-search`. Implement the five captures and checks below. | The coverage PR links the successful hosted `suite-live` artifact for its reviewed head. Inspect the manifest and 20 new PNGs, five for each Frostmail/Lodge and light/dark combination. At the current baseline this gives 200 PNGs. The per-scene omission tests and missing-acknowledgement test below pass. | S | P3-S7 |
| P3-S18 | frostyard/frostui | Complete the pending 0.10.0 notes, including the released Button's focus change in #162. Link user-facing changes to their merged PRs and reconcile the tag range below. Add the disclosure guard and correction record. | In CI, run `TestSuite0100ChangelogDisclosesControls` against the real entry and the heading fixtures below. The complete entry passes in both forms, the panes-only entry and the missing-notice entry fail in both, and an absent 0.10.0 heading fails. Keep the package at 0.9.0 and the real heading pending. | S | P3-S1, P3-S3, P3-S5, P3-S8, P3-S10, P3-S12, P3-S13, P3-S14, P3-S15, P3-S17 |
| P3-S16 | frostyard/frostui | Version PR for 0.10.0, then ask Brian to tag `suite/v0.10.0`. | The tag check passes for `suite/v0.10.0`. | S | P3-S1, P3-S3, P3-S5, P3-S8, P3-S10, P3-S12, P3-S13, P3-S14, P3-S15, P3-S17, P3-S18 |

**P3-S17 gallery checks.** In `suite/gallery/live.sh`, send real keyboard
input with `gallery_key`. For each row, the page probe checks the live
state before acknowledging with the scene ID. The runner waits for that
acknowledgement before capturing the named scene.

| Scene ID | Keyboard action and state the page must confirm |
| --- | --- |
| `tabs-search-initial` | Open the example. Current is the active tab and its panel is visible. Only List and Documents are pressed in their respective groups. The search value is `report`. |
| `tabs-search-archived` | From Current, press Right. Archived has focus, is selected and displays its associated panel. |
| `tabs-search-grid` | Use the keyboard to select Grid in Layout. Grid is the only pressed item. |
| `tabs-search-file-types` | Use the keyboard to add Images in File types. Documents and Images are both pressed. |
| `tabs-search-cleared` | Activate Clear with the keyboard. The search value is empty and `document.activeElement` is the search input. |

Add all five IDs to `REQUIRED_SCENES` in `suite/gallery/evidence.mjs` and
to the tour's expected capture list in `test/suite-gallery-evidence.test.mjs`.
For each ID, the test `Tabs and search requires the <scene> capture`
omits that PNG from one otherwise complete policy/scheme pair and
requires verification to fail naming the pair and scene. The test
`the live runner rejects a missing Tabs and search Clear acknowledgement`
supplies a focus mismatch in place of `tabs-search-cleared` and requires
the runner to fail at that step. Link the hosted pictures and manifest in
the PR body. Use the hosted archive for this step and defer the tracked
Linux picture refresh to the [gallery guide's separate procedure](../../suite/gallery/README.md).

**P3-S18 release-notes checks.** Compare `suite/v0.9.0` with the main
commit used for the notes PR. In the PR body, record both revisions and
map the merged Phase 3 work to changelog entries. Group related changes
for readers. Identify any internal-only changes in the PR body. Check
both the Go and web package surfaces. In `suite/web/CHANGELOG.md`, keep
`**Pending for 0.10.0**` above a `### Added` subsection. Use the
0.9.0 entry's linked PR-number format.

- Cover the forms, dialogs and confirmation, menus and tooltips, toasts
  and alerts, states and small parts, tabs and search, panes and source
  list, palette and autocomplete, cards and rows, settings, toolbar,
  shortcuts and status controls. Link their merged PRs in the notes.
- Check the public exports, including `./keymap`, and name the three new
  design tokens: `--focus-ring-width`, `--focus-ring-offset` and
  `--radius-menu-row`. Document the keyboard focus change to the Button
  shipped in 0.9.0: its outline now uses the 2 px width token and its
  offset moves from zero to the 2 px offset token.
  ([#162](https://github.com/frostyard/frostui/pull/162))
- Check the manifest, lockfile, `NOTICE` and shipped `LICENSES/` files.
  Distinguish install dependencies from opt-in imports. Cover cmdk
  1.1.1, its bundled dependency notices, and react-resizable-panels
  4.27.0 with its license. Verify each notice path against the package.
  Describe the scope of the shipped notices precisely. In particular,
  `detect-node-es@1.1.0` appears in the lockfile and has no named entry
  in `LICENSES/cmdk-dependencies.txt`. Check the bundle and record the
  reason for its exclusion or supply the missing notice if it is retained.
- Add `TestSuite0100ChangelogDisclosesControls` in `suite/version_test.go`.
  Check the actual 0.10.0 section for `./keymap`, all three token names,
  cmdk 1.1.1, react-resizable-panels 4.27.0, and the paths
  `LICENSES/cmdk.txt`, `LICENSES/cmdk-dependencies.txt` and
  `LICENSES/react-resizable-panels.txt`.
- Use the same section check in CI table cases for the literal pending
  marker and a dated heading such as `## 0.10.0 (2026-12-06)`. For each
  form, accept the same complete body and reject both the old panes-only
  body and a complete body with the cmdk dependency-notice path removed.
  Include surrounding releases to prove that text in another entry
  cannot satisfy the check. Reject a fixture with neither 0.10.0 heading.
  Record the original release-review finding and the test in
  `.memory/corrections/<date>-pr-<N>-<words>.json`.

After P3-S18 merges, update the existing P3-S16 branch from main.
Preserve the reviewed notes when promoting the heading. Check that the
version PR diff against its updated base contains only the package
version and top heading changes before resuming release review.

## Phase 4 — The shells (medium)

- `./desktop`'s contract with a browser adapter, the title bar, the pane
  workspace, the command center with its Go job queue, and the wizard
  frame ([design: shells](../design/suite.md#shells),
  [jobs](../design/suite.md#jobs)). The shells draw from a `Desktop` that
  the app provides: the browser adapter here, the Wails one in Phase 5.
- **Done when:** the gallery shows a pane workspace, a command center with
  a job of the Go queue running in its console and status bar over Wails
  events, and a 4-page wizard, each in both schemes, under Xvfb. The tag
  check passes for `suite/v0.11.0`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P4-S1 | frostyard/frostui | **`./desktop`'s contract and the browser adapter.**<br>**Types:** `./desktop` exports the framework-free `Desktop` type: `isDesktop`, `chrome` and its changes, window commands, `popupMenu`, `ask` and `warn`, and close requests.<br>**Browser adapter:** it draws no window buttons, and a window command does nothing. A popup menu returns null, so the caller shows `DropdownMenu`. `ask` goes to the app's `ConfirmDialog`.<br>**In `./controls`:** `DesktopProvider`, `useDesktop` and `useChrome`. The gallery injects fixture chromes through the provider.<br>**Spec:** the contract. | `desktop: the browser adapter draws no window buttons`, `desktop: ask in a browser uses the app's dialog and never affirms itself`, `useChrome: follows the provider's changes`, and `./desktop loads no @wailsio/runtime` (a bundle check). | M | P3-S16 |
| P4-S2 | frostyard/frostui | **[`TitleBar`](../specs/suite-web.md#titlebar)**: the window buttons by `chrome`'s layout, a double click, a drag region except over controls, and no buttons from the browser adapter. | `TitleBar: buttons follow the chrome layout` (fixtures: GNOME's close-only, `:minimize,maximize,close`, left-side), `TitleBar: the drag region excludes controls`. | S | P4-S1 |
| P4-S3 | frostyard/frostui | **[`PaneWorkspace`](../specs/suite-web.md#paneworkspace)**: the title bar is the toolbar, with a sidebar and panes on Resizable, which turn into sheets when narrow. | `PaneWorkspace: narrow turns panes into sheets`, `PaneWorkspace: a sheet returns focus to its pane's trigger`. | M | P4-S2 |
| P4-S4 | frostyard/frostui | **[`CommandCenter`](../specs/suite-web.md#commandcenter)**, after the MyGo kit's shell: the title bar, a top bar (brand, palette field, actions, main menu), a rail with counts and a footer, the page area, a console split, and a status bar. Ctrl+K and Ctrl+J are defaults the app can change. The palette field gives way when narrow (ADR-0009). Includes [`ConsoleView`](../specs/suite-web.md#consoleview): filters by level and text, follow, copy, clear. | `CommandCenter: Ctrl+K opens the palette and the app can rebind it`, `CommandCenter: narrow turns the palette field compact`, and `ConsoleView: filters by level and text`. | M | P4-S2 |
| P4-S5 | frostyard/frostui | **`suite/jobs`** (Go) and its page side.<br>**Go:** a serial queue with the MyGo kit's semantics: batches, `CancelAll` sparing an unstoppable job, a recovered panic, and console lines with levels.<br>**Events:** sent through an `Emitter` the app supplies. `jobs.WailsEmitter` adapts the app's existing `app.Event.Emit` callback. The jobs package uses only the standard library and suite packages. A page that opens gets a snapshot, then events with sequence numbers; a gap asks for a snapshot.<br>**Page:** a `JobsSource` over those events, and `JobCard`. | **Go,** with `-race`: `TestJobsRunInOrder`, `TestCancelAllSparesUnstoppable`, `TestPanicIsTheJobsError`, `TestSnapshotThenSequencedEvents` and `TestGapAsksForSnapshot`. `TestWailsEmitterForwardsJobEvent` verifies a recording callback receives the event name and payload once. `TestModuleRequiresNothingYet` still passes.<br>**Web:** `JobCard shows a running job's progress` and `JobsSource: a gap asks for a snapshot`. | M | P3-S16 |
| P4-S6 | frostyard/frostui | **[`Wizard`](../specs/suite-web.md#wizard), the frame**: a step rail, a page header, a footer with Back, Next and Cancel, step dots and a hero. The values are the app's: controlled. | `Wizard: Back keeps entered values`, `Wizard: keyboard moves through the footer`, `Wizard: the rail shows each step's state`. | M | P4-S2 |
| P4-S7 | frostyard/frostui | **`Wizard`, its behavior:**<br>- **Next:** the app validates each page (`canAdvance`, with the reason shown);<br>- **a running step** disables Back, Next and Cancel;<br>- **Cancel:** asks the app, which allows or refuses;<br>- **close:** the wizard answers `Desktop`'s close requests: refused while a step runs, with the reason. | `Wizard: Next waits for validation and shows its reason`, `Wizard: a running step disables Back, Next and Cancel`, `Wizard: Cancel does what the app answers`, and `Wizard: a close request is refused while a step runs, with the reason` (through the browser adapter's close request). | M | P4-S6 |
| P4-S8 | frostyard/frostui | **The gallery's tours:**<br>- **the command center:** a job of the Go queue (`suite/gallery` directly requires the local suite module and passes `app.Event.Emit` to `jobs.WailsEmitter`), in its console and status bar;<br>- **the wizard:** 4 pages;<br>- **the pane workspace.** | `make suite-live` green with the tours' pictures. In the real window, the console shows the Go queue's lines, and a gap that the test forces brings a new snapshot. | S | P4-S3, P4-S4, P4-S5, P4-S7 |
| P4-S10 | frostyard/frostui | Complete the pending 0.11.0 release notes against the merged Phase 4 changes. Include the TitleBar export and drag-region CSS. | The notes PR links its release-range inventory and passes `TestSuite0110ChangelogDisclosesShells` under both headings as specified below. The package version stays at 0.10.0. | S | P4-S8 |
| P4-S9 | frostyard/frostui | Version PR for 0.11.0, then ask Brian to tag `suite/v0.11.0`. | The tag check passes for `suite/v0.11.0`. | S | P4-S10 |

**P4-S10 release notes.** In the PR body, give the commit for `suite/v0.10.0`
and the main commit used for the notes. Reconcile that range against the Go and
web APIs, existing behavior, styles, dependencies and notices. Link the merged
PRs for consumer changes under `**Pending for 0.11.0**` in
`suite/web/CHANGELOG.md`. Account for internal or gallery-only changes in the
PR body. Keep the browser adapter entry and cover the pane workspace, command
center and console, jobs API and events, and wizard as shipped.

Describe how to import `TitleBar` from `./controls`, how the browser adapter
omits caption buttons, and how the stylesheet marks the desktop bar for drag
and excludes interactive children. Name the `data-title-bar-no-drag` marker
for custom controls. Cite the merged implementation and distinguish its
adapter and CSS tests from any native pointer checks actually run.

In `suite/version_test.go`, test the actual 0.11.0 section for the desktop
entry, `TitleBar`, its controls import and no-drag marker, and the shipped
shell and jobs names. Follow the 0.10.0 disclosure test pattern. Run the
same check in CI on a complete entry under the pending marker and under a
dated `## 0.11.0 (YYYY-MM-DD)` heading. Under each heading, remove the
TitleBar export and drag disclosure separately and require each case to fail
even when the missing text appears in a neighbouring release. A fixture with
neither heading fails. P4-S9 preserves the reviewed body when it promotes
the heading and bumps the package version.

## Phase 5 — Linux's desktop (large)

- `suite/desktop`, `suite/bridge` and `./desktop`'s Wails adapter, from
  Frostmail's Wails client
  ([design: desktop integration](../design/suite.md#desktop-integration),
  [the bridge](../design/suite.md#the-bridge)). The page policy has 5
  rules, the sink among them
  ([ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md)).
  Frostmail's client moves onto the kit in Phase 7, after Windows.
- Phase 5 waits only on Phase 4 of this plan.
- **Done when:** the gallery, built on the phase's tag, shows these in a
  real GTK 4 window under Xvfb, with pictures kept:
  - a GTK popover menu whose choice reaches the page;
  - a double click on the title bar that maximizes;
  - its wizard window refusing to close while a step runs, with its
    reason;
  - a link's press and a `preconnect` hint in its page that reach the
    sink's observer and give a canary no connection.

  The tag check passes for `suite/v0.12.0`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P5-S1 | frostyard/frostui | **`suite/desktop` core.**<br>`desktop.New(Options)`. The options are the ID, labels, CSD on or off, the development URL, WebKit workarounds, the window-state path, roles, quit participants and timeout, and tray and notification callbacks. The kit reads no environment.<br>**Windows by role:** URL, size, one or many, and `closesWith`.<br>**Single instance**, with a second launch's arguments handed to the first.<br>**Kept size:** `windowState{width, height, maximised}`, with the JSON field `maximised`, as Frostmail's `window.json` spells it.<br>Ported from Frostmail's `main.go`, `windows.go` and `windowstate.go`, with their tests. | `TestRoleWindowsOpenOnceOrMany`, `TestClosesWith`, `TestSecondLaunchArgs`, `TestWindowStateReadsFrostmailsFile` and `TestKitReadsNoEnvironment`. `make ci` green. | M | P4-S9 |
| P5-S2 | frostyard/frostui | **Page policy and the opener.**<br>**Policy:**<br>- the CSP from app sources;<br>- navigation on the app's origin, and on the development URL only in a development build;<br>- a new window refused;<br>- app routes mounted with their own policy;<br>- **the sink** ([ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md)): `desktop.New` opens it before any window and returns an error when it cannot, except with the development URL. It takes a test's observer. No option takes a web view off it.<br>**Opener:** `http`, `https` and `mailto`, plus the app's list, only after a press.<br>**Fail closed:** `desktop.New` refuses app routes for untrusted content on a platform whose policy has not been proven. This step leaves every platform refused: its tests use a fixture platform. Linux's refusal lifts at P5-S3b's exit, when P5-S3b's live tests pass in a real WebKitGTK window.<br>Ported from Frostmail's `assets.go` and `sink.go`, and their tests.<br>**Risk paths:** the policy and opener files are L2 (`auth:`), in this PR. | `TestPolicyAddsNeverRemoves`, `TestAppRouteKeepsItsPolicy`, `TestNavigationStaysOnAppOrigin`, `TestNewWindowRefused`, `TestOpenerRefusesUnlistedSchemes`, `TestUntrustedRoutesRefusedWithoutPolicy`, with a fixture platform marked unproven that must refuse. The sink: `TestTheSinkAnswersNothing`, `TestNewFailsWithoutTheSink` and `TestDevelopmentURLOpensNoSink`. | M | P5-S1 |
| P5-S3a | frostyard/frostui | **Linux's window and menus**, cgo in `*_linux.go`:<br>- the client-side frame, and the decoration layout and double-click setting;<br>- the compositor's window menu, and GTK popover menus with their choice and their close;<br>- the settings portal's accent and scheme (godbus);<br>- WebKitGTK's spelling languages.<br>It comes from Frostmail's `native_linux.go` and `chrome.go`, with a `native_other.go` fallback. A platform file exports nothing.<br>**Linux's fail-closed refusal stays in force** at this step's exit: the page policy hook, the sink and the browser dispatch belong to P5-S3b, and no untrusted app route is allowed here.<br>**Risk paths:** the cgo files are L2, as the root's `*_linux.go` entries are.<br>**Live tests:** in the gallery's Go side, with no page binding yet. | **Unit:** `TestButtonsFromLayout`, `TestDoubleClickSetting` and `TestAccentHex`.<br>**`make suite-live`, under openbox:**<br>- `TestNativePopoverReturnsChoice`: the Go side opens a popover, xdotool picks an item, and the Go callback receives it;<br>- `TestDoubleClickMaximizes`: `xprop` shows both `_NET_WM_STATE_MAXIMIZED` atoms.<br>**Refusal:** P5-S2's refusal tests pass unchanged on Linux. | M | P5-S2 |
| P5-S3b | frostyard/frostui | **Linux's page policy**, cgo in `*_linux.go`:<br>- WebKitGTK's navigation-policy hook, which P5-S2's policy drives;<br>- the sink as the proxy of each web view's network session (WebKitGTK's custom proxy mode, no host left out), set before the first page;<br>- **the Wails runtime's browser dispatch** (`(*Desktop).startWails`): the review of P5-S2 found that it reaches the system opener without the kit's press check or scheme allow-list. This step makes every browser-open request from a web view go through P5-S2's opener, so none dispatches around it.<br>**Linux's fail-closed refusal lifts in this PR**, only when the live tests below pass in a real WebKitGTK window.<br>**Risk paths:** the cgo files are L2, as the root's `*_linux.go` entries are.<br>**Live tests:** in the gallery's Go side, with no page binding yet. | **`make suite-live`, under openbox:**<br>- `TestNavigationPolicyHookRefuses`: an off-origin navigation in the web view is refused;<br>- `TestCSPIsEnforced`: an inline script and a remote load that the CSP forbids are blocked in the web view;<br>- `TestAWebViewHasNoRouteOut`: a link's press and a `preconnect` hint in the web view give a loopback canary no connection, and the sink's observer records the request;<br>- `TestBrowserDispatchFollowsOpenerPolicy`: in a real WebKitGTK window with inert fixtures, the system opener's test observer sees no call for a browser-open request without a press or with a scheme off the allow-list, and exactly 1 call for an allowed URL after a press. | M | P5-S3a |
| P5-S4 | frostyard/frostui | **The `Desktop` service and `./desktop`'s Wails adapter.**<br>Methods called by name, with `TestDesktopMethodNames` holding the Go and TS lists together. The calls:<br>- window commands, `chrome` and its changes, `popupMenu`;<br>- `print`: on Linux it answers false, and the page prints with `window.print`;<br>- open and save dialogs;<br>- `ask` and `warn`, typed affirm or cancel, cancel by default.<br>The adapter loads `@wailsio/runtime` only in a Wails window, and `DesktopProvider` picks it there. | `TestDesktopMethodNames`, `ask: cancel is the default and Escape cancels`, `./desktop does not load @wailsio/runtime in a browser` (bundle check), `accent: picks the contrast color at 4.5:1 or keeps the kit's accent`, and `print: uses window.print when the desktop shows no dialog`. `make suite-live`: in the gallery, a GTK popover menu's choice reaches the page. | M | P5-S3b |
| P5-S5a | frostyard/frostui | **Tray and notifications:**<br>- the tray and close-to-tray, with the menu, count and click as callbacks;<br>- notifications, with app IDs and click.<br>Each native route has its own L2 (`auth:`) risk path, in this PR. It starts from the reviewed tray and notification work on branch `feat/suite-p5-s5-desktop-service` (head `91cff457`), with the notification guard's 1-second wall-clock wait replaced by a synchronous barrier. | `TestNoTrayHostMeansCloseQuits` and `TestNotificationClickCarriesAppID`. The notification wiring guard fails on an assertion, not a timeout, for each of its 4 wiring removals, with `-race`, 20 runs out of 20. | M | P5-S4 |
| P5-S5b | frostyard/frostui | **The rest of the service:**<br>- file drop, opt-in per role, as a typed event to that window only;<br>- launch by desktop ID from the app's allow-list (Linux; L2, `auth:`, in this PR);<br>- the scheme override: kept by the app, applied to every window, reset to the desktop's, with lodge's setting winning in its frame.<br>It starts from the same branch's file drop, launch and scheme work, rebased on P5-S5a. | `TestFileDropOnlyToOptedInRole`, `TestLaunchRefusesUnlistedID` and `TestSchemeOverrideReachesEveryWindow`. | M | P5-S5a |
| P5-S6 | frostyard/frostui | **Close and quit.**<br>**Who is asked:** refusal is gated by role, and a role that may not refuse is never asked.<br>**Requests** carry an ID and their kind: title bar, compositor, dependent, app quit or system quit. Linux's route for a system quit is P5-S6b1a, P5-S6b1b and P5-S6b2.<br>**A quit** closes none until all have agreed. A timeout is a refusal, and a gone window has agreed.<br>**Tray:** hiding to the tray asks nothing.<br>`./desktop`'s close requests carry the ID, and the wizard's answer reaches Go. | With `-race`:<br>- `TestQuitClosesNoneUntilAllAgree`, `TestRefusalAfterAnotherAgreedClosesNone`;<br>- `TestTimeoutIsRefusal`, `TestStaleAnswerIgnored`;<br>- `TestRoleThatMayNotRefuseIsNotAsked`;<br>- `TestDependentCloseAsksTheDependent`;<br>- `TestCompositorCloseCarriesItsKind`;<br>- `TestTrayHideAsksNothing`.<br>`make suite-live`: the gallery's wizard window refuses a close while a step runs, and shows its reason. | M | P5-S5a |
| P5-S6b1a | frostyard/frostui | **The session monitor, listening only** ([ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md) decision 1). Each starts from `main`. Branch `feat/suite-p5-s6b1-session-monitor` (head `0d6c7261`, base `0bcc4abf`) is source to port from, not a base: its ingress overflow closed the socket outside the pending write's retirement, and the listener then cleared the round while an answer could still be sent. The branch's correction records travel with the tests they name. Each PR stays under 1,500 gate-counted lines; over 1,400, the owner reports to the planner instead of asking for another round. For this step, branch `feat/suite-p5-s6b1a-session-monitor` at `cd7ffb6bd15e32b7cd51abed1e9a446856fcde3e` (base `b2615493`, 1,094 gate-counted lines) is the nearer source to port from, with its 5 records: its last review found only the dormancy gap that the guard below closes.<br>- **The monitor:** it opens its own bus connection; resolves the portal's owner; requires `org.freedesktop.portal.Inhibit` version 3 or later; creates the monitor and waits for its `Response`. It accepts `StateChanged` only from the portal's owner, for its own session handle, and ends on its session's `Closed`, accepted only from the portal, or on a change of the portal's owner, accepted only from the bus daemon.<br>- **Ingress:** each signal is timestamped on receipt, before any dispatch or registration queue. The queue is bounded, and a full queue ends the monitor; it never drops a signal.<br>- **One teardown:** every end of the monitor (a full ingress queue, a lost connection, its session's `Closed`, an owner change, the app's end) goes through 1 teardown function. No other code closes the connection. In this step the teardown has no answer to retire; P5-S6b1b adds that.<br>- **Dormant:** in this step the monitor answers nothing, so production never starts it: not `desktop.New`, and not a Wails lifecycle hook such as `ServiceStartup` or `ServiceShutdown` on a service that `desktop.New` registers, which Wails calls from `App.Run`. Only the tests create it. P5-S6b1b replaces this guard when it turns the monitor on. No portal, a version below 3 or a failed monitor: no system route.<br>**Risk paths:** the monitor's file is L2 (`auth:`), in this PR. The spec is unchanged. | With `-race`, against a fake bus:<br>- ported: `TestStateChangedOnlyFromThePortal`, `TestNoInhibitPortalMeansNoSystemRoute` (version 2 refused, 3 and 4 accepted), `TestMonitorCreationWaitsForItsPortalResponse` and `TestMonitorTeardownOnlyFromThePortal`, with the records `check-monitor-signal-senders` and `test-portal-version-floor`;<br>- `TestIngressTimestampsBeforeTheQueue`: a signal's receipt time is taken before a queued signal ahead of it is handled (the record `timestamp-portal-ingress`);<br>- `TestEveryEndUsesOneTeardown`: a full ingress queue, a lost connection, `Closed`, an owner change and the app's end each run the teardown exactly once, and nothing else closes the connection. A lost connection and the app's end are also tested while the monitor is idle, and a queued signal is forced through dispatch after an overflow (the record `check-idle-monitor-teardown`);<br>- `TestProductionDoesNotStartTheMonitorYet` (the record `exercise-dormant-monitor-startup`):<br>  - `desktop.New` on Linux, in an isolated `dbus-run-session` child with an inert bus connector, creates no monitor;<br>  - a source guard: no production file outside the monitor's file calls the monitor's constructors or its bus connector, or otherwise names its types, with 1 exception kept from the port source. That exception is the bus adapter in `native_linux.go`: the `connectSystemQuitBus = openSystemQuitBus` alias, and `openSystemQuitBus` naming `sessionPortalBus` and `newPortalConnection` to build the connection. It is a declaration, not a call site that starts the monitor. The guard first collects the types declared in the monitor's file, then rejects any method there whose receiver is not one of them (such as `pageDesktop`), whatever the method's name, before it skips the monitor's function bodies. So no lifecycle hook on a registered service can start the monitor from there;<br>  - the guard's own fixture: the exact reviewed mutant, a `ServiceStartup` method on `pageDesktop` in the monitor's file that starts the monitor, makes the guard fail on its assertion, while the unchanged package passes. No real session action runs. | M | P5-S6 |
| P5-S6b1b | frostyard/frostui | **The answer, and the monitor on in production** ([ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md) decisions 1, 2's timing, and 7), on P5-S6b1a's monitor.<br>- **Query End:** the monitor calls `QueryEndResponse` at once, timed from the signal's receipt. In this step it asks no window and requests no hold, so the session ends the app as it would without the kit.<br>- **Locks:** the monitor keeps its round in its own state, under its own mutex. The listener, the answer's timer and its send never take `Desktop.mu`, nor any lock that window or file work can hold. Window work may take the monitor's mutex while it holds `Desktop.mu`, never the reverse.<br>- **The write:** the answer's socket write is bounded, and the socket enforces the absolute deadline from receipt even when the worker or the timer runs late. Only the answer's write is completed. The commit of a successful nonblocking write and its completion are serialized with retirement, and polling stays outside that lock. A short write is not complete: the answer is complete only when its last byte is written. Before each further piece the write checks again, under the retirement lock, whether its round was retired, and stops if so. That lock is never held while the write waits for the socket to become writable.<br>- **Retirement, the only way a round ends:** Running, Ending and P5-S6b1a's teardown all retire a round the same way. Under the write's serialization, retirement marks the round retired and cuts a pending write before it clears the round. Only then does the teardown close the connection. A write that completed before retirement stands. A write that has not completed may already have put a partial prefix on the socket, but it never completes after retirement: no further byte of it is written. A completed write survives Running without a disconnect, and no deferred timer disconnects the monitor afterwards. **No retired round completes an answer.**<br>- **Production:** `desktop.New` starts the monitor on Linux at the app's start.<br>**Risk paths:** the monitor's file stays L2. The spec is unchanged: nothing a user sees changes yet. | With `-race`, against a fake bus and an injected clock unless named:<br>- **The lock tests' checkpoint:** while the real lock is held, the test delivers Query End, waits on the fixture's barrier for the monitor to finish or block on the signal, advances the fake clock past 1 second from receipt, and then asserts that `QueryEndResponse` was recorded within the deadline and that no disconnect happened. A missing answer fails that assertion, never a test timeout or a hang. A cleanup that runs on failure too releases the lock and drains the fixture.<br>- `TestQueryEndAnswersWhileTheWindowLockIsHeld`: the test holds `Desktop.mu` itself;<br>- `TestWindowStateWriteDoesNotDelayQueryEnd`: the window keeper's file write is blocked by an injected writer, so a resize of a kept-size window holds `Desktop.mu` (a `TryLock` fails);<br>- both run through the production start path and fail on the assertion when the answer waits on `Desktop.mu` (the revert test), with the records `lock-guard-production-wiring` and `recognize-answer-quiescence`;<br>- `TestOverflowDuringAPendingAnswerRetiresFirst`: on a private bus (a socket pair), the fixture controls every step. It holds the answer's write at a pending-send checkpoint after a partial prefix, fills the ingress queue to overflow while the write is held, and then releases the write. The fixture records retirement, the round's clear and the connection's close as they happen. The test asserts the order retire, then clear, then close, and that no byte of the answer is written after retirement. Neither assertion depends on whether the peer sees EOF or a complete frame. With only the production retirement path reverted to branch head `0d6c7261`'s direct abort on overflow, the test fails on the order assertion, not by a timeout (the revert test);<br>- `TestEveryTeardownRetiresThePendingWrite`: each end in P5-S6b1a's list, triggered at the same checkpoint, meets the same order and no-completion assertions;<br>- **The answer's real write**, through the production `writeAnswer` against a fake socket that the fixture controls, each case at a checkpoint rather than a timeout: `TestRetirementDuringAShortSendStopsTheAnswer` (the socket takes part of the frame, then returns `EAGAIN`; the round is retired while the write waits for a writable socket; the remaining bytes are never written, the write is not marked complete, and the bus disconnects); `TestShortSendResumesWhenNotRetired` (the same short send with no retirement; the rest is written once the socket is writable, and only then is the write complete); and `TestRetirementDoesNotWaitOnTheSocketPoll` (retirement finishes while the socket wait stays stalled). Each fails under its mutation: a short write marked complete, a retired round that finishes sending, and retirement that waits on the poll (the revert tests). The branch's repaired lock fixtures are kept as they are;<br>- ported: `TestRetiredQueryEndCannotAcknowledgeItsSuccessor`, `TestStalledPortalWriteDoesNotBlockWindows`, `TestCompletedPortalWriteSurvivesRunning`, `TestPortalSocketBoundsBackpressure`, `TestPortalSocketEnforcesAbsoluteDeadline`, `TestPortalSocketOnlyCompletesTheAnswerWrite` and `TestQueryEndUsesReceiptDeadline`, with their records;<br>- `make suite-live`: the monitor registers through the production start path, on an isolated bus (the record `exercise-monitor-registration`). | M | P5-S6b1a |
| P5-S6b2 | frostyard/frostui | **Windows and holds at Query End**, the rest of [ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md) (decisions 2 to 6), on P5-S6b1b's monitor, its lock order and its retirement:<br>- at Query End the monitor requests a first hold (flag 1, a reason that names `Options.Name`), waits at most 500 ms for its reply, and calls `QueryEndResponse` within 1 second of receipt in every case; neither the hold nor the answer waits on `Desktop.mu`;<br>- the windows are asked with the kind system quit apart from the answer, on work that takes `Desktop.mu`; a vote that starts late still runs, and its result follows the rules below; a quit from the system replaces a pending app quit, whose late answers are rejected;<br>- a hold with a reply is requested, never proven; a failed or late one is not established, and nothing depends on a hold;<br>- **agreement** is latched under `Desktop.mu` together with window admission, as P5-S6's quit commit, and a transport failure does not undo it; an undecided or refused round never quits;<br>- **agreement before the answer** does not retire the answer: the kit answers at once, and closes its holds and quits only after the answer has been sent or has failed for good within its deadline (a failed write or a lost connection); only Running, Ending or the monitor's end retire a round whose answer is still owed. The monitor's end is P5-S6b1b's teardown: a full ingress queue, a lost connection, its session's `Closed`, a change of the portal's owner or the app's end. Agreement never retires the answer, and a retired round never completes one. A retirement by the monitor's end counts as the answer having failed for good, so latched agreement still quits;<br>- **a refusal or a timeout** requests a second hold with the window's reason (its own 500 ms bound); the first closes only after the second returns a handle within that bound; otherwise the first stays until Running or Ending; if neither is established, the refusal is logged as unable to hold logout;<br>- a round ends at agreement, Running, Ending or the monitor's end; a hold handle that arrives late or after its round is closed on arrival, and a window's answer after its round is ignored.<br>The desktop spec gains the route in this PR, and the design, `README.md` and `AGENTS.md` describe it. | With `-race`, against a fake bus and an injected clock, each driving the first hold's reply and the fake timers explicitly:<br>- `TestQueryEndAnswersWhileTheVoteWaitsForTheWindowLock`: P5-S6b1b's checkpoint, with the test holding `Desktop.mu`; for each first-hold reply (prompt, late past 500 ms, an error, never), the test releases that reply, advances the fake clock past 1 second and asserts the answer within the deadline and no disconnect; after the lock's release, the windows are asked with the system kind;<br>- `TestEarlyAgreementStillAnswersQueryEnd`: every window agrees while the first hold's reply is pending; the fake bus records `QueryEndResponse`, then the hold's close, then the quit, in that order; with the answer's write failing, the connection lost or the monitor torn down by a full ingress queue, the app still quits; a skipped answer fails the test apart from a successful quit;<br>- `TestQueryEndAsksWithTheSystemKind`;<br>- `TestQueryEndAnswersWithinOneSecond` (the first hold's reply is prompt, late past 500 ms, an error, or never: `QueryEndResponse` is sent within 1 second each time, and the windows are still asked);<br>- `TestUnestablishedHoldClaimsNothing`;<br>- `TestSystemQuitAgreementReleasesAndQuits`, `TestSystemQuitAdmissionWhileAcknowledgementPending` and `TestDisconnectedMonitorDoesNotQuitWithoutAgreement`;<br>- `TestRefusalReasonTakesASecondHold` (the first closes only after the second's handle; Running closes both) and `TestRefusalKeepsTheFirstHoldWhenTheSecondFails`;<br>- `TestLateHoldHandleIsClosed`, `TestWindowAnswerAfterRunningIsIgnored`, `TestInvalidTeardownSignalsKeepTheRefusalHold` and `TestRetiredQueryEndCannotAcknowledgeItsSuccessor` (Running or Ending before the answer: no answer is sent);<br>- P5-S6b1a's and P5-S6b1b's tests pass unchanged. | M | P5-S6b1b |
| P5-S7 | frostyard/frostui | **`suite/bridge`**: the app's dialer per window, line framing with a maximum, both directions, teardown on close, and no reconnect.<br>**Risk paths:** L2 (`auth:`), in this PR. | With `-race`: `TestBridgeClosesWithWindow`, `TestBridgeRefusesOverlongLine`, `TestBridgeIsolatesWindows` and `TestBridgeDoesNotReconnect`. | M | P5-S1 |
| P5-S8 | frostyard/frostui | Version PR for 0.12.0, then ask Brian to tag `suite/v0.12.0`. | The tag check passes for `suite/v0.12.0`. | S | P5-S5b, P5-S6, P5-S6b2, P5-S7 |

## Phase 6 — Windows, from Frostmail's client (medium)

- Windows' column of the
  [platform table](../design/suite.md#desktop-integration), taken from
  Frostmail's Wails client with its tests
  ([ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md)),
  in `*_windows.go` files of `suite/desktop` that export nothing.
- **The source is pinned:** Frostmail's `cmd/frostmail-wails` at
  `1b75b2ef542ac61ab8210af5a47da1a7f026384e`. Each step names the
  functions and tests it takes, with their line counts there. A later
  change in Frostmail is taken only by a revision of this plan.
- **No spike.** Frostmail's
  [plan 0022](https://github.com/frostyard/frostmail/blob/main/docs/plans/0022-the-wails-client-on-windows.md)
  is the evidence for WebView2: Phase 1's record (the web view is read out
  of Wails' window, since Wails has no API for its policy) and Phase 2's
  proof (the reader and the 4 checks in a real WebView2 window). The kit
  then shows its own code in a real WebView2 window, in its own CI job.
- **Fail closed:** Windows' refusal stays in force through P6-S2. It
  lifts in P6-S3, only when the 5 rules of the page policy pass in a real
  WebView2 window with the shipped code, and `suite-windows-live` is a
  required check of `main`.
- **Frostmail's choices hold:** the window state is size only, a menu at
  a point is the page's, and a text field's menu holds editing and
  spelling alone.
- **Who acts outside the steps:** Brian adds `suite-windows-live` to
  `main`'s required checks after P6-S2 merges and the job is green on
  `main`. The repository's owner checks the effective rules in P6-S3.
- **Also in this phase: the Wizard's footer actions**
  ([#256](https://github.com/frostyard/frostui/issues/256)). [ChairLift's
  release check](https://github.com/frostyard/chairlift/blob/main/docs/plans/0001-wails-port.md)
  found that `suite/v0.12.0`'s Wizard cannot express its
  flow: it renders its own Back, Next and Cancel, its rail has no active
  mark, and focus cannot go to Exit on Done. P6-S0 fixes the frame in
  `suite/web` and needs nothing from Windows. ChairLift's wizard pins
  `suite/v0.13.0`.
- This phase runs off `suite/v0.12.0` (P5-S8).
- **Done when:** `suite-windows-live` is a required check and green on
  `main`, with the 6 policy tests in a real WebView2 window. Brian runs
  the gallery on his own Windows machine and sees these, recorded with
  pictures in P6-S5's PR:
  - the caption buttons on the right, with the close button in view at
    every width;
  - the system menu on a right click of the title bar;
  - the system's accent followed;
  - a link that opens only after the opener's check;
  - a menu at a point that the page draws, and a text field's menu with
    editing and spelling alone;
  - print through the system's dialog;
  - the rest of the platform table's Windows column, as the checklist
    lists it.

  P6-S0's Wizard tests pass on `main`. The tag check passes for
  `suite/v0.13.0`.

**Size of each step**, counted at the pinned source, with the PR gate's
cap of 1,500 changed lines (deleted lines count). The estimates include
the integration into `suite/desktop`, the docs and the gate entries. A
step whose diff passes the cap stops and comes back to the plan.

| Step | Taken from Frostmail (lines) | Estimate |
| --- | --- | --- |
| P6-S1 | `desktop_windows.go` (213), `badge.go` (97), `rgbHex` and `fitWorkArea` of `chrome.go` (about 50); tests: `badge_test.go` (70), `desktop_test.go` (48), and `TestDesktopOptions` and `TestSystemMenuState` of `desktop_windows_test.go` (about 55) | about 700 |
| P6-S2 | `native_windows.go` lines 1-392 (the COM calls and the read: `guid`, `comAs`, `webViewOf`, `environmentOf`, `webViewAt`, `comCall`, the handler tables, `comString`, `utf16String`, `comObject`, `comUint32`, `comBool`); `live_windows_test.go` lines 1-191 (the setup, `browserOf`, `developerTools`, `press`, `pressAt`, `TestTheWebViewIsFound`); `scripts/wails-live.ps1` (87); `TestGUID`; the CI job and the artifact | about 850 |
| P6-S3 | `native_windows.go` lines 393-733 without the menu's handler (`webViewOptions`, `watchWindow`, `awaitPolicy`, `prepareWindow`, `policyOn`, `attachPolicy`, `detachPolicy`, `onFailed`, `onNavigation`, `onRequest`, `refuseRequest`, `onNewWindow`); `allowRequest` of `chrome.go` with `TestOnlyTheAppsRequestsAreSent` of `shell_test.go`; `TestTheNextWebViewRefusesToo`; P5-S3b's live policy tests built for Windows | about 550 |
| P6-S4 | `onContextMenu` and `printPage` of `native_windows.go` (about 75), with the menu handler's line in `attachPolicy`; `menuItem`, `menuKept`, `menuKeeps` and `menuNames` of `chrome.go` (about 55); tests: `chrome_menu_test.go` (44), and `TestATextFieldsMenuIsAMailApps`, `popupMenus`, `TestTheTitleBarsMenuIsTheSystemMenu`, `TestTheWebViewPrintsByTheSystemsDialog`, `registerScheme` and `TestALinkOfARegisteredSchemeStartsNothing` of `live_windows_test.go` (lines 239-514) | about 500 |

P6-S0 takes nothing from Frostmail. Its estimate is about 600 lines:
the control, its tests and the spec.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P6-S0 | frostyard/frostui | **The Wizard's footer actions and the rail's current step** ([#256](https://github.com/frostyard/frostui/issues/256), for ChairLift's wizard), in `suite/web`, with [the spec](../specs/suite-web.md#wizard) updated in the same PR:<br>- **the rail marks the active step:** exactly 1 element has `aria-current="step"`, in the rail, and it is visibly distinct; the dots stay a picture of it; the app supplies each rail state's text (`labels.stepStates`);<br>- **footer actions:** an optional `actions` prop, an ordered list of `{ id, label, onSelect, guard? }`. Given it, the footer renders exactly those native buttons in that order instead of Back, Next and Cancel, and the default handlers and their labels are not required (a type union holds this). A guard's refusal shows its reason as `canAdvance`'s does;<br>- **focus:** an optional `focusActionId`. When the app changes `activeStepId`, focus goes to that action's button, else to the page heading as today;<br>- **kept:** while a step runs or a guard is pending, every footer button is disabled, and a close request is refused with the reason, as P4-S7 and P5-S6 hold.<br>It covers the first 2 items of [#207](https://github.com/frostyard/frostui/issues/207). No Go change. | Vitest, in `suite/web`:<br>- `Wizard: the rail marks the active step` (1 `aria-current="step"`, inside the rail);<br>- `Wizard: the rail's state labels are the app's`;<br>- `Wizard: app actions replace the default footer` (1 footer, the given buttons in order, no default Back, Next or Cancel);<br>- `Wizard: a running step disables the app's actions`;<br>- `Wizard: an action's guard refuses with its reason`;<br>- `Wizard: focus moves to the named action on a page change`;<br>- `Wizard: ChairLift's composition` (#256's reproduction with `actions` and no app `StepList`: 1 rail, 1 footer, the active step marked in the rail, Exit focused on Done, and a removed step gone from the rail);<br>- `Wizard: a close request is refused while a step runs, with app actions`.<br>P4-S6 and P4-S7's Wizard tests pass unchanged. `make ci` green. | M | P5-S8 |
| P6-S1 | frostyard/frostui | **Windows' window**, the P6-S1 slice of the size table:<br>- a frameless window with the system's resize border, its first size fitted to the screen's work area, and its least size;<br>- caption buttons drawn by the page (`WindowControls` `windows`), with the close button in view at every width;<br>- the system menu on a right click of the title bar;<br>- the system's accent and scheme;<br>- the tray's count on the taskbar button;<br>- `popupMenu` answers none, and `./desktop`'s Wails adapter answers null, so the caller shows `DropdownMenu`.<br>The window state stays size only. Frostmail's `TestTheProgramCarriesItsIcon` stays in Frostmail: it is about the app's icon. | The `suite-windows` job runs the moved unit tests: `TestRGBHex`, `TestFitWorkArea`, `TestBadgeLabel`, `TestBadgeImage`, `TestBadgePNG`, `TestDesktopOptions` and `TestSystemMenuState`. `popupMenu: answers null on Windows, and the caller shows DropdownMenu`. The gallery builds. | M | P5-S8 |
| P6-S2 | frostyard/frostui | **The Windows live gate, and the read of the web view**, the P6-S2 slice. The refusal stays in force.<br>**The read** ([ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md)): a window's web view out of Wails' window by reflection, 3 names and only a read, in `suite/desktop/native_windows.go`. A Wails that keeps it elsewhere is an error that names the field.<br>**The entry point:** `suite/gallery/live-windows.ps1`, from Frostmail's `scripts/wails-live.ps1`, run from the repository root on Windows with Go and Node. It builds the frozen gallery bundle (`pnpm install --frozen-lockfile`, then Vite), builds the gallery's live test program with `go test -c -tags integration,production` and `CGO_ENABLED=0`, and runs it in a real WebView2 window, with the app's, WebView2's and the temporary files under `build/suite-live-windows`. It is the local command for a Windows machine, and is not in `make ci` ([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md) decision 6). Linux's targets and jobs do not change: `make suite-live` stays the `suite-live` job's alone (baseline B12).<br>**The job:** `suite-windows-live` in `ci.yml` (job ID and check name the same), on the workflow's triggers (pull requests, pushes to `main`, the merge queue), `runs-on: windows-2025`, `timeout-minutes: 20`, `permissions: {}`, checkout with `persist-credentials: false`, Go from `suite/go.mod` and Node from mise as `suite-windows` does, and `shell: pwsh` for the script. It needs none of Frostmail's other parts (no Rust, no daemon).<br>**The artifact:** the `suite-windows` job uploads the production gallery executable that `suite/gallery/native.sh` builds, on every run (`actions/upload-artifact` pinned by SHA, 30 days). Its name carries the commit the job checked out and built, read with `git rev-parse HEAD` after checkout and printed in the log: `suite-gallery-windows-<that SHA>`. On a pull request that is GitHub's merge commit, not the head; on `main` it is the pushed commit.<br>**Risk paths, in this PR:** `suite/desktop/*_windows.go` at L2 `auth:` (the web view's read, its page policy and its browser options); `suite/gallery/live-windows.ps1` and the Windows live tests' source, `suite/gallery/live_windows_test.go`, at L2 `governance:` (the Windows live verification gate); the workflow under the existing `.github/workflows/**` L2 entry.<br>**Docs:** the design's gate map names the script, the job, its permissions and its triggers. | In `suite-windows-live`, in a real WebView2 window: `TestTheWebViewIsFound`. Unit: `TestGUID`. `TestUntrustedRoutesRefusedWithoutPolicy` still refuses on Windows. `suite-windows`'s run on the PR uploads an artifact whose name carries the SHA that the run's log prints for its checkout. The run is linked in the PR. | M | P6-S1 |
| P6-S3 | frostyard/frostui | **Windows' page policy**, the P6-S3 slice:<br>- **5 handlers on every web view:** navigation starting and frame navigation starting (a refused navigation is cancelled); new window requested (no window, and on a press the target goes to the opener); web resource requested (`allowRequest`: a request that is not the app's own is answered with a 403 and no body); process failed (the policy goes on the next web view);<br>- **the sink** in WebView2's browser arguments (`--proxy-server`, `--proxy-bypass-list=<-loopback>`).<br>P5-S3b's live policy tests run in `suite-windows-live` too. **The fail-closed refusal lifts for Windows in this PR.** | In `suite-windows-live`, in a real WebView2 window with the shipped code: `TestTheNextWebViewRefusesToo`, and the 6 policy tests `TestNavigationStaysOnAppOrigin`, `TestNewWindowRefused`, `TestOpenerRefusesUnlistedSchemes`, `TestCSPIsEnforced`, `TestAWebViewHasNoRouteOut` and `TestBrowserDispatchFollowsOpenerPolicy`. Unit: `TestOnlyTheAppsRequestsAreSent` (from Frostmail's `shell_test.go`).<br>**Before merge:** `gh api repos/frostyard/frostui/rules/branches/main` lists `suite-windows-live` among the required status checks. The repository's owner reads it and pastes the output in the PR. If Brian has not added it, the step waits. | M | P6-S2 |
| P6-S4 | frostyard/frostui | **Menus and print on WebView2**, the P6-S4 slice:<br>- a text field's menu holds editing and spelling alone;<br>- the system menu on a title bar's right click, seen in a real window;<br>- `print` shows the system's print dialog for the calling window's page, and answers true;<br>- a link of a scheme that a program has registered starts nothing. | Unit: `TestMenuKeeps`. In `suite-windows-live`: `TestATextFieldsMenuIsAnEditorsMenu` (from `TestATextFieldsMenuIsAMailApps`: WebView2's menu cut to editing and spelling), `TestTheTitleBarsMenuIsTheSystemMenu`, `TestTheWebViewPrintsByTheSystemsDialog` and `TestALinkOfARegisteredSchemeStartsNothing`. | M | P6-S3 |
| P6-S5 | frostyard/frostui | **Brian's check on Windows:** a checklist in `suite/gallery/README.md` for a real machine, and the PR that records it. The executable is the `suite-gallery-windows-<SHA>` artifact of the `suite-windows` run on `main` at P6-S4's merge commit or later: the PR names that full SHA and links the run. The checklist covers each row of the platform table's Windows column:<br>- the frame and window buttons;<br>- the system menu, a menu at a point, and a text field's menu;<br>- accent and scheme;<br>- spelling (the web view's own);<br>- the tray, its count and notifications;<br>- open, save, ask and warn dialogs;<br>- file drop and the quit rules;<br>- the opener and print.<br>A row that falls back names its fallback. | **Manual check by Brian** on his Windows machine, of the named SHA's artifact: the checklist's items, with pictures added to the PR. | S | P6-S4 |
| P6-S6 | frostyard/frostui | Version PR for 0.13.0, then ask Brian to tag `suite/v0.13.0`. | The tag check passes for `suite/v0.13.0`. | S | P6-S0, P6-S5 |

## Phase 7 — Frostmail on the kit (large)

- Frostmail's Wails client moves onto `suite/v0.13.0`, on Linux and
  Windows together, so it never builds on a kit that refuses its mail on
  a platform it ships on
  ([ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md)).
- This phase needed Frostmail's Flatpak to hold its Wails client
  ([frostmail plan 0020](https://github.com/frostyard/frostmail/blob/main/docs/plans/0020-the-wails-client.md),
  Phase 4). That phase closed on 2026-12-03, on the maintainer's word:
  Frostmail `v0.13.0`'s Flatpak starts the Wails client.
- **Size:** each step is measured against the size cap on Frostmail's
  `main` when P6-S6's tag is out. Frostmail's tree changes until then,
  and the cap counts deleted lines too. That count is a prerequisite of
  offering either step: one that passes the cap is split in a revision of
  this plan first.
- **Done when:** Frostmail's Wails client, built on `suite/v0.13.0`, shows
  plan 0020 Phase 1's observations again in the development machine under
  Xvfb:
  - fixture mail in the reader;
  - a compose window opened as a window with Ctrl+N;
  - a GTK popover menu whose choice acts;
  - a double click on the title bar that maximizes;
  - `TestHostileMailInTheFrame` passing.

  CI's job "Windows app (native window)" is green on `main` with the
  kit's Windows code, and frostmail#533 is closed.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P7-S1 | frostyard/frostmail | **Frostmail's Go side moves to the kit, behind an adapter.**<br>**Pins:** `cmd/frostmail-wails` requires `suite` v0.13.0, and `frontend` pins `'github:frostyard/frostui#suite/v0.13.0&path:suite/web'` in the same PR. It passes its options to `desktop.New`.<br>**Deletes what moved:** the window and role core, the window state, the page policy core with the sink, the native sides of Linux and Windows (`native_linux.go`, `native_windows.go`, `desktop_windows.go`, `badge.go`), chrome, quit coordination, and the bridge's framing. This closes frostmail#533, and a frostmail ADR supersedes ADR-0070 by pointing to the kit's code.<br>**Keeps:** mail parts and their policy, its roles and payloads, its maild dialer, credentials and greeting, notifications' routing, its bound `Shell` for mail methods, and its live tests on Linux and Windows.<br>**Adapter:** `Shell`'s generic methods (window commands, `chrome`, menus, dialogs, `Print`) delegate to the kit's. The events today's page subscribes to, `frostmail:chrome` and `frostmail:files-dropped`, are sent from the kit's. Native file drop stays limited to `!g.Remote && !g.Flatpak`.<br>**Quit shim:** today's page answers a quit with `QuitSaved(ok)`, which names no request. In this PR, `frostmail:quitting` carries the kit's request ID, and the page's reply echoes it: `QuitSaved(id, ok)`. That is the only page change. The adapter drops a reply whose ID is not the open request's.<br>**Quit rules kept:**<br>- a compose window agrees only after a durable save;<br>- a failed or timed-out save refuses the quit, and no window closes early;<br>- an old answer cannot approve a new request;<br>- a compose window's own Close Without Saving, confirmed by the user, stays separate from an app or system quit.<br>**Flatpak, on this PR's commit:** the Go sources are regenerated, the UI artifact is built again from the frozen lock, and the offline build runs. | **Gates:** `make wails-test`, `make wails-ui-check` and `make wails-live` green, `TestHostileMailInTheFrame` and `TestAWebViewHasNoRouteOut` included. CI's job "Windows app (native window)" green, its live tests run on the kit's Windows code.<br>**The adapter:** `TestShellAdapterServesTodaysPage` covers each generic method the page calls today, and the `frostmail:chrome` and `frostmail:files-dropped` events it subscribes to. `TestNativeDropOnlyLocalAndOutsideFlatpak` holds the drop rule.<br>**Quit tests:**<br>- `TestQuitWaitsForEverySave` and `TestQuitIsHeldByAnUnsavedDraft`, unchanged;<br>- new `TestQuitRefusedWhenASaveFails`, `TestQuitRefusedOnTimeoutAndNoWindowCloses` and `TestStaleQuitAnswerIgnored`, with 2 compose windows;<br>- new `TestLateSaveOfATimedOutQuitDoesNotCloseTheNext`: quit A times out, quit B starts, A's save then succeeds, and no window closes because of it. On the page side, `ComposeWindow.quit.test.tsx` shows the reply carries the request's ID;<br>- `TestQuitWaitsForADelayedLodgeSave`, with a delayed fake lodge connection.<br>**Pins:** `TestSuitePinsMatch` checks that `go.mod`'s suite version equals `package.json`'s tag. The built CSS differs from `main`'s only by the tokens that 0.9.0 to 0.13.0's changelogs add.<br>**Flatpak:** its offline build passes. | M | P6-S6 |
| P7-S2 | frostyard/frostmail | **Frostmail's page side moves to the kit, and the adapter goes.** `frontend` takes `./desktop`, `DesktopProvider` and `TitleBar` from the kit, and deletes the moved parts of `src/shell`. `boot.ts`, `role.ts` and the mail command map stay. Its `ask` callers move to the kit's typed `ask`, and the quit reply to the kit's request ID. The P7-S1 adapter is removed.<br>**File drop keeps both of today's modes:**<br>- **native paths:** only when maild is local and the app is outside the Flatpak (`windows.go`, `fileDrop: !g.Remote && !g.Flatpak`). The compose role opts in, and the page takes the kit's file-drop event;<br>- **bytes:** with remote maild, in the Flatpak, or in a browser, the compose window takes the web view's files, and no native interception runs.<br>Each drop is delivered once. A drag inside the page is not a file drop.<br>**Flatpak:** the UI artifact path runs again. | **Gates:** `make wails-ui-check` green.<br>**File drop:** `ComposeDrop.flatpak.test.tsx` and `ComposeDrop.remote.test.tsx` (bytes, no native event) unchanged, and a new `ComposeDrop.native.test.tsx` (paths, through the kit's event, delivered once).<br>**Quit:** `ComposeWindow.quit.test.tsx` answers the kit's request ID, and an old ID is ignored. The P7-S1 quit tests pass with no adapter in the tree.<br>**Real window:** plan 0020 Phase 1's observations, in a development machine under Xvfb: compose opens as a window with Ctrl+N, a popover menu's choice acts, and a double click maximizes. Pictures in the PR body.<br>**Flatpak:** its offline build passes. | M | P7-S1 |

## Phase 8 — macOS (medium)

- First find out, in a real WKWebView, what Wails can hold. Then build
  macOS' column of the
  [platform table](../design/suite.md#desktop-integration).
- **Fail closed:** macOS' refusal lifts only when the 5 rules of the page
  policy pass in a real WKWebView window with the shipped code.
- This phase runs off `suite/v0.13.0` (P6-S6), beside Frostmail's move.
  Its tag does not wait for Phase 7.
- **Done when:** Brian runs the gallery on his own Mac and sees these,
  recorded with pictures in P8-S4's PR:
  - the system's traffic lights;
  - the platform's menus;
  - the system's accent followed;
  - a link that opens only after the opener's check;
  - the rest of the platform table's macOS column, as the checklist
    lists it.

  The tag check passes for `suite/v0.14.0`.

| Step | Repo | Work | Stop condition | Size | Depends on |
| --- | --- | --- | --- | --- | --- |
| P8-S1 | frostyard/frostui | **Spike** (its code is not kept): which pinned Wails v3 APIs hold the page policy on WKWebView? That is navigation on the app's origin, refused new windows, the opener's check, the CSP header, the sink as the web view's proxy, and Wails' own browser dispatch (it must reach the opener's press check and scheme allow-list, not go around it).<br>**Evidence comes from a running web view:** a test page tries each forbidden act, including a browser-open request with no press, with an unlisted scheme and with an allowed URL after a press, and the result is recorded. A hosted runner counts only if it opens a real window. Otherwise Brian runs the spike's binary, a CI artifact, on his Mac.<br>The kit's refusal (P5-S2) stays in force on macOS throughout. | **Report:** in the PR body (then closed): each rule, the API that holds it, and the web view's evidence for it.<br>**If any rule has no API that holds it,** the plan stops here and is revised before P8-S2. | M | P6-S6 |
| P8-S2 | frostyard/frostui | **macOS' window:**<br>- a hidden, inset title bar with the system's traffic lights;<br>- `Mod` as Cmd;<br>- Wails' context menus;<br>- the system's accent and scheme. | The `suite-macos` job runs the unit tests. The gallery builds as a CI artifact. | M | P8-S1 |
| P8-S3 | frostyard/frostui | **macOS' page policy**, as P8-S1 found it, with its own file only where Wails has none. The fail-closed refusal is lifted for macOS only when the 6 policy tests pass in a real WKWebView window with the shipped code. | `TestNavigationStaysOnAppOrigin`, `TestNewWindowRefused`, `TestOpenerRefusesUnlistedSchemes`, `TestCSPIsEnforced`, `TestAWebViewHasNoRouteOut` and `TestBrowserDispatchFollowsOpenerPolicy` pass in a real WKWebView window (as P8-S1's evidence). The run is recorded in the PR. | M | P8-S1 |
| P8-S4 | frostyard/frostui | **Brian's check on macOS:** the checklist of P6-S5, with a macOS column, and the PR that records it, with the CI artifact's link. A row that falls back names its fallback. | **Manual check by Brian** on his Mac: the checklist's items, with pictures added to the PR. | S | P8-S2, P8-S3 |
| P8-S5 | frostyard/frostui | Version PR for 0.14.0, then ask Brian to tag `suite/v0.14.0`. | The tag check passes for `suite/v0.14.0`. | S | P8-S4 |

## Later / ideas

- **Each app moves to `./controls`**, in its own work: Frostmail's own
  controls, frostnotes and frostmarks. Each adoption PR shows before and
  after, and names the differences. Frostmail's message row on the accent
  takes `--accent-contrast-muted` then.
- **Removing `./react`'s deprecated exports** is a breaking tag, once no
  app's `main` imports them.
- **The ports:** ChairLift, onto the command center and the wizard, and
  the Firn GUI, onto the wizard. Each is a plan of its own. Firn's needs
  are a check that WebKitGTK 6.0 and GTK 4 work on the installer media,
  and its kiosk mode.
- **One-app controls join with their app's plan:** a data table, charts,
  a tree, a date picker, a diff view, a find bar, a chat view.
- **A high-contrast block**, `prefers-contrast: more`, as a look change.
- **Retiring `workspaceui`** after Frostmail's NSGo client, its last user,
  is removed, and
  the MyGo kit after ChairLift and Firn move. Each is an ADR.

## Open questions

None. The design's questions were answered before this plan.

## References

- Implements: [design/suite.md](../design/suite.md), `specs/suite-web.md`
  once P1-S1d moves it here, and `specs/suite.md` once P1-S2 writes it
- Decisions: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
  [ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md),
  [ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md),
  [ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md),
  [ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md),
  [lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md)
- Followed: [frostmail plan 0020](https://github.com/frostyard/frostmail/blob/main/docs/plans/0020-the-wails-client.md),
  Phase 4, closed on 2026-12-03
- Taken from: [frostmail plan 0022](https://github.com/frostyard/frostmail/blob/main/docs/plans/0022-the-wails-client-on-windows.md)
  (the Wails client on Windows, done or closed on 2026-12-04), and
  [frostmail#533](https://github.com/frostyard/frostmail/issues/533)
- Coordinates with: frostui #108 (required checks on `main`)
