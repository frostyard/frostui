# frostui

frostui is frostyard's desktop UI kit, a Go library on
[MyGo](https://github.com/egoist/mygo) (`github.com/egoist/mygo/ui`): the
command-center shell (top bar with a command palette, left rail, console,
status bar), a serial job queue, dialogs, cards, rows and visualizations,
and desktop integration. ChairLift and the Firn GUI installer build their
windows from it. It came out of ChairLift's `internal/frostui`
([ADR-0004](docs/adr/0004-extract-the-ui-kit-into-its-own-module.md)). Start
at [docs/design/frostui.md](docs/design/frostui.md), then
[docs/README.md](docs/README.md).

[ADR-0024](docs/adr/0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md) is the toolkit decision.
Do not port ChairLift or the Firn GUI installer to Wails. Frostmail stays on
Wails and owns its web parts. WorkspaceUI is retired from active development;
retire the suite kit only after Frostmail's web-parts move (delivery item 022)
merges. Add no new features to either kit. Keep existing code, checks and tags.

The repository holds 2 more Go modules: `workspaceui/`
(`github.com/frostyard/frostui/workspaceui`), the kit for frostyard's apps
on [NSGo](https://github.com/nsgo-dev/nsgo)
([ADR-0014](docs/adr/0014-hold-the-nsgo-kit-as-a-second-module.md),
[design](docs/design/workspaceui.md), [spec](docs/specs/workspaceui.md),
[plan](docs/plans/workspaceui.md)), and `suite/`
(`github.com/frostyard/frostui/suite`), the Go side of the kit for apps on
Wails v3, released with the web package in `suite/web` under 1 tag
([ADR-0015](docs/adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[design](docs/design/suite.md), [spec](docs/specs/suite.md),
[plan](docs/plans/suite.md)). The web package includes the
[`PaneWorkspace`](docs/specs/suite-web.md#paneworkspace) and
[`CommandCenter`](docs/specs/suite-web.md#commandcenter) shells and the
[`Wizard`](docs/specs/suite-web.md#wizard) for app-owned pages, navigation
decisions and running-step close policy.
The [jobs package](docs/specs/suite.md#jobs) supplies the serial queue and
console stream for the web package's [job controls](docs/specs/suite-web.md#jobs).
The [desktop package](docs/specs/suite.md#desktop) supplies Wails role
windows, single-instance argument forwarding, kept window size and asset
content policy. On Linux with GTK 4 its page service supplies native window
chrome, menus, confirmation, notifications, opt-in file drops and
allow-listed desktop entry launch, with a browser print fallback and
WebKitGTK page policy enforcement. The Go app can configure a hosted tray,
close-to-tray roles and an app-wide color scheme override. Opted-in
roles can refuse a close or quit through their own page. Linux system quit
uses the session portal independently of the window lock. Quit waits for
every eligible window and any owed Query End answer. Logout holds are
best-effort requests.
The [bridge package](docs/specs/suite.md#bridge) relays Wails streams from
role windows to app-dialed daemon connections.
The modules share no code. In this file "the
kit" is the MyGo kit at the root, and a rule is the root module's unless it
names `workspaceui` or `suite`.

This file (`AGENTS.md`) is the CANONICAL agent instructions — `CLAUDE.md`,
`GEMINI.md`, `.cursorrules`, and `.github/copilot-instructions.md` are symlinks
to it, and `.claude/skills` symlinks to `.agents/skills/`
([ADR-0002](docs/adr/0002-agent-portable-instruction-surface.md)). Edit only
the canonical paths; keep content tool-agnostic.

## Build, test, lint

The Makefile's `MODULES` lists the root, `workspaceui` and
`workspaceui/gallery`, and every `go` and lint step below runs in each.
`suite` is deliberately not in it: it has its own targets (`make
suite-check`, `make suite-cross`, `make suite-ci`), so the root's
`CGO_ENABLED=0`, js/wasm and cross-build loops keep the older kits' scope.
A `go` command you run yourself at the root stops at a nested go.mod: run
it again in that module's directory.

- `make gallery` opens the NSGo kit's gallery in a window; `make
  gallery-live` runs its picture tours in a real GTK 4 window under Xvfb,
  and `make gallery-pictures` takes the kept pictures again
  (`workspaceui/gallery/comparison/linux`). A change of the kit's look runs
  `make gallery-pictures` and commits the changed PNGs. An NSGo upgrade
  that changes them commits 2 sets on its branch, the pre-bump baseline
  retaken first and the new set second, each from the same runner, so the
  upgrade's change is reviewable on its own. `make
  gallery-pictures-web` takes the same pictures in a headless Chromium,
  to look at; git ignores them. A real-window run
  goes through these targets, which set `GDK_BACKEND=x11`: `xvfb-run` alone
  opens GTK's windows on a Wayland desktop.

- `mise install` — installs Go from `go.mod`'s `go` line and golangci-lint
  and Node from `mise.toml`'s pins. `mise.lock` records the resolved versions
  and checksums for all three. Change a pin only with `mise lock`, in a
  commit of its own.
- `make test` — every test, headless (`env -u DISPLAY -u WAYLAND_DISPLAY`,
  `CGO_ENABLED=0`). MyGo's Tester needs Pango and cairo, no display, no GTK.
- `make verify` — the gate that leaves `git status` unchanged: `go mod tidy
  -diff`, `go vet`, the gofmt check, the pinned golangci-lint (as linux,
  windows, darwin and js/wasm), the template gate (`scripts/check-template.mjs`
  and `test/*.test.mjs`, Node 22 or later), then `make test`.
- `make check` — `make fmt`, then `make verify`.
- `make ci` — the whole gate, with `ci-legacy`, `suite-check`,
  `suite-cross` and `suite-live` as direct prerequisites. CI runs these
  targets across separate jobs ([core
  ADR-0073](https://github.com/frostyard/core/blob/main/docs/adr/0073-let-ci-run-the-make-ci-targets-as-separate-jobs.md)),
  and the required-check ruleset names the 6 jobs `verify`, `suite`,
  `suite-live`, `suite-windows`, `suite-macos` and `suite-windows-live`; the `cross-build`
  matrix is supplemental, not a required check. The `verify` job runs
  `make ci-legacy`: `make verify`, the corrections check against `BASE`,
  `make test-wasm`, `make race` and `make cross` (build and vet every
  `CROSS_TARGETS` pair). Locally, `make suite-ci` runs the three suite gates.
  The `suite` job runs `make suite-check` (web checks, tidy, vet, lint,
  race tests in the suite modules and a production-tag desktop race run)
  and `make suite-cross` (vet for windows/amd64 and windows/arm64). The
  `suite-live` job runs the same `make suite-live` gate as local CI. The
  target captures the real gallery, writes a manifest and runs the offline
  verifier on the pictures and manifest. It uses disposable storage by
  default. The hosted job keeps the verified artifact for upload. See the
  [capture evidence recipe](suite/gallery/README.md#capture-evidence-and-the-hosted-artifact).
  Run `make ci BASE=origin/main` before you push.
- The Linux `suite` and `suite-live` jobs use `ubuntu-26.04` with
  `libgtk-4-dev`, `libwebkitgtk-6.0-dev` and `libx11-dev`. The live job
  also installs `xvfb`, `xauth`, `dbus`, `openbox`, `xdotool`,
  `x11-utils`, `imagemagick` and `fonts-dejavu-core`. See the
  [gallery recipe](suite/gallery/README.md) for local runs and captures.
- The `suite-windows` and `suite-macos` jobs use the
  [native gallery gate](suite/gallery/README.md#native-builds-and-tests).
  It vets and tests every `SUITE_MODULES` module and checks the production
  gallery executable and frozen Vite bundle. The 2 jobs run on their own
  systems: `windows-2025-vs2026` (x64, `CGO_ENABLED=0`) runs the Windows
  tests, and `macos-26` (arm64, cgo) builds and tests macOS, so `make ci`
  on a Linux host does not run them. They are the platform exception to
  `make ci` in
  [ADR-0015](docs/adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
  decision 6. `make suite-cross` vets both modules for Windows on Linux.
  Gallery real-window and CSP checks run in `suite-live` on Linux.
  The `suite-windows-live` job runs the WebView2 reader in a real Windows
  window. Its [local script](suite/gallery/live-windows.ps1) is also
  outside `make ci` under ADR-0015 decision 6.
- `make snapshot` — the examples' frames as PNGs in `build/snapshots`
  (`FROSTUI_SNAPSHOT_DIR`); copy `commandcenter.png`, `threepane.png` and
  `sourcelist.png` to `docs/images/` to refresh the docs' pictures.
- `go run ./examples/commandcenter`, `go run ./examples/threepane` and
  `go run ./examples/sourcelist` — the example windows (need GTK 4.14 or
  later on Linux).

## Skills (follow these for common tasks)

Step-by-step procedures live in [.agents/skills/](.agents/skills/); follow
them rather than improvising, whichever agent you are. frostyard/core syncs
its skills there (core ADR-0026); start a repo-local one from
`.agents/skills/TEMPLATE/SKILL.md`.

- *(no repo-local skill yet)*

## Code conventions (live — the code exists)

- **Imports.** Every file of the kit, tests included, imports only the
  standard library, MyGo (`github.com/egoist/mygo/...`), purego
  (`github.com/ebitengine/purego`) and the kit's own packages; `frostuitest`
  imports the standard library only. The kit never imports `internal/` or
  `examples/`. go.mod requires MyGo and purego directly and nothing else.
  Guards: `internal/repocheck.TestKitImportsOnlyMyGoAndPurego` (with
  fixtures) and `TestModuleRequiresOnlyMyGoAndPurego`.
- **`workspaceui`'s imports.** Every file of `workspaceui/`, tests
  included, imports only the standard library and NSGo
  (`github.com/nsgo-dev/nsgo/...`), and its go.mod requires NSGo directly
  and nothing else: never MyGo, never the root module. The root module
  never imports `workspaceui`. Guards: `workspaceui/imports_test.go`
  (`TestKitImportsOnlyNSGo`, `TestModuleRequiresOnlyNSGo`). The root's
  guards skip a directory with its own go.mod, and `api.txt` does not pin
  `workspaceui`'s API ([spec](docs/specs/workspaceui.md)).
- **`suite`'s imports.** The guard walks the suite module and skips a
  directory with its own go.mod (`suite/gallery`), a directory whose name
  starts with `.` or `_`, and `testdata`, `vendor` and `node_modules`. Every
  file it reaches, in subpackages and tests included, imports only the
  standard library, Wails v3
  (`github.com/wailsapp/wails/v3/...`), godbus
  (`github.com/godbus/dbus/v5`, for the desktop's portals on Linux) and the
  suite's own packages. Never MyGo, NSGo, the root module or `workspaceui`,
  and none of them imports the suite. The gallery is a separate module
  outside that walk. Record its direct imports in `suite/gallery/go.mod`.
  In `suite/go.mod`, add Wails v3
  and godbus as direct requirements for role windows and the Linux
  appearance portal. When the dependency policy changes, check both the guard's
  failure message and its comment against the spec. The jobs adapter takes
  the app's event callback. Guards:
  `suite/imports_test.go` (`TestKitImportsOnlyWailsAndGodbus`,
  `TestModuleRequiresOnlyWailsAndGodbus`). `TestWailsPinsMatch` runs in the
  required suite job and keeps both Go modules and the web lockfile on the
  same Wails release. The root's guards skip the suite's
  go.mod, and the suite's API is pinned in `suite/api.txt`
  ([spec](docs/specs/suite.md)).
- **`workspaceui`'s tests** run headless on NSGo's `nsgotest`, by test id,
  label and frame. A measure in its spec changes with the test that holds
  it.
- **The right control.** A need takes NSGo's control for it, by the
  [control map](docs/specs/workspaceui.md#the-control-map); the kit adds a
  part only where NSGo's `ui` has none. A new part is drawn in the gallery
  (`workspaceui/gallery`, a module of its own that imports the kit and
  NSGo only) and accepted there before it enters the kit.
- **Cross-platform builds.** The module builds and vets with
  `CGO_ENABLED=0` for linux, windows and darwin on amd64 and arm64, and for
  js/wasm ([ADR-0005](docs/adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)).
  A freedesktop or Linux-only call goes in a `*_linux.go` file, with a
  fallback in a `*_other.go` file (`//go:build !linux`); the exported
  function stays in the untagged file (`appid.go` + `appid_linux.go` +
  `appid_other.go` is the model). A platform file exports nothing. Guards:
  `TestKitCrossCompiles`, `TestPlatformFilesExportNothing`,
  `TestCrossTargetsAreListedEverywhere` (the test's, the Makefile's and
  CI's targets agree).
- **API stability and semver.** `internal/repocheck/testdata/api.txt` pins
  every exported declaration (`TestExportedAPIIsUnchanged`); the suite's
  exports are pinned the same way in `suite/api.txt`
  (`TestSuiteExportedAPIIsUnchanged`). Adding is a
  minor change (`feat:`). Removing or changing a line breaks every app: it
  needs a major version, or a minor one while the module is v0, a `feat!:`
  commit or `BREAKING CHANGE:` footer, and an entry under "API changes" in
  `docs/design/frostui.md` ([spec](docs/specs/api-stability.md)). Rewrite
  the file with `go test ./internal/repocheck -run
  TestExportedAPIIsUnchanged -update` in the same commit, never by hand.
  The entry gives each break its old and new form, and every name it lists
  is checked against both signatures: the last release's
  (`git show <tag>:internal/repocheck/testdata/api.txt`) and the new
  `api.txt`. A list of what changed one way names only the declarations
  that changed that way, as a parameter dropped from the call, not from a
  callback it returns.
- **No app-specific code.** Nothing here names or serves one app: no
  ChairLift, Frostmail or Frostnotes wording in code, comments or default
  strings, no app configuration, no command tracer. A helper any app could
  use belongs here; one that is about one app stays in it.
- **UI thread.** Views and every model (`Shell`, `PaneShell`, `Panes`,
  `Jobs`, `Palette`, `Dialogs`, `ConsoleView`, `CommandTable`, `SourceList`,
  `Settings`, `DiffView`, `Tray`) belong to the UI thread; only `Console.Add`, `Addf`, `Writer`,
  `Progress.Set`, `Progress.Log`, `Waker.Wake`, `PaletteQuery.Context` and
  `Opener` are safe from any goroutine. Workers hand results back through
  the post function the app gives `NewJobs` (MyGo's `Window.Update`); a
  model's tracked `Rev` moves when a post lands. Coalesce bursts (`Waker`).
- **MyGo's rules.** A view runs once and follows signals: `Adapt` runs once
  at the top of the root view (`Shell.View` does it), parts that change
  are funcs or signals, and a part rebuilt by `ui.Dynamic` is made anew
  with all it holds. State (signals, `ScrollState`, dialog and palette
  state, parsed SVGs) lives in structs, never in a rebuilt part; a list a
  `Dynamic` rebuilds keeps its scroll only through a `ScrollState` made
  outside it (`.TrackScroll`). Never make a watch, memo, effect, `Show`,
  `For`, `Dynamic` or `Shortcut` in a handler (an `OnClick`, a `Post`,
  `After` or `Update` function, a goroutine): it has no view to go with
  and runs until the window closes
  (`internal/repocheck.TestKitMakesNoScopeInAHandler`, with fixtures).
  A state style (`s.Hover`, `s.Pressed`, `s.Focused`, `s.Disabled`) takes
  only constants: MyGo panics on a function or signal there. Take MyGo's
  own behavior and look where it has them, and keep a custom layer only
  for keyboard use, screen readers or the 7:1 high-contrast floor. Never
  load a UI library in an `init` function or a package-level variable.
  After a MyGo bump, read its source in `GOMODCACHE` (signals and their
  equality, `Dynamic`, `Window.Update`, the Tester's hit test) before
  merging.
- **Dependency API adoption.** Use the pinned MyGo API explicitly. Do not
  probe for future dependency methods with type assertions: a later bump must
  not silently change the kit's behavior. Adopt new methods in the bump PR,
  with tests for the kit's existing semantics (including idempotent changes).
- **Tests run headless.** Views are tested with `ui.NewTester`; a test that
  stands in for the UI thread posts to a `frostuitest.Loop`. No test
  needs a display, a network or a real desktop app; `LaunchDesktopApp` is
  tested against a temporary desktop entry, `Opener` through its
  `Launch` and `LaunchFile` fields, and `Tray` through a fake icon and an
  injected watcher check.
- Run `make verify` before you call any change done, and `make ci` before
  you push. CI job `verify` runs `make ci-legacy`, which also checks the
  corrections records in `.memory/corrections/` against the PR base: no
  record removed or renamed, only an empty `promoted_to` filled, and the old
  single corrections file does not come back. Run `make ci BASE=origin/main`
  for the same check locally.

**Test reliability.** No sleeps for timing (wait on a condition or inject a
clock). No network and no wall clock in unit tests (inject them). A timed UI
state claimed to persist is checked again after the injected clock advances
past the relevant delay. A flaky test gets an issue, then a fix or a quarantine
(skip with the issue link) in the same PR. Never retry a job or a test until it
is green.

**Blocker to guard.** When a review (agent cross-review, owner review, or a
human) finds a blocking point, the PR that fixes it also adds a guard: a
targeted test that fails without the fix (preferred), or an `AGENTS.md` rule
when no test can catch it. The same PR adds 1 record file under
`.memory/corrections/` (name `<date>-pr-<N>-<words>.json`; `evidence`: the PR
and the review; `promoted_to`: the test or the rule). See `.memory/README.md`.

**CommandCenter fit.** For changes to narrow CommandCenter layout, measure
actual browser bounds at 316–332 CSS pixels, around 410 CSS pixels with
three right caption buttons, and on both sides of the compact-to-field
transition. Check that the brand and palette stay visible, the console
and main menu are reachable and fully inside the title-bar content, and
neither overlaps the caption buttons. Happy DOM has no layout engine.

**Risk paths.** `.github/risk-paths.json` is a level list (schema version 2):
every glob carries a level, and a PR that touches one gets that level label from
`.github/workflows/risk-paths.yml` (`level:L1` read every line, `level:L2` read
the diff, `level:L3` skim, `level:L4` title and CI), plus `risk:high` at L1 and
L2, which declares tier 3. Here go.mod, go.sum, `workspaceui`'s go.mod,
go.sum and `imports_test.go`, `suite`'s go.mod, go.sum, `imports_test.go`
and `api.txt`, the guards (`internal/repocheck/**`, with `api.txt`),
`.golangci.yml`, `appid_linux.go`, `launch_linux.go` and `tray_linux.go` are
L2, and `.svu.yml`, `.svu-suite.yml`, `scripts/bump-suite.sh` and the tool pins are
L1. Add a path
when you add a file of that kind (signing, auth, publish, secrets,
destructive operations, CI, native code). The `why` of an L1 or L2 entry
starts with 1 category of core's
[risk-path spec, rule B](https://github.com/frostyard/core/blob/main/docs/specs/risk-paths.md#b-categories)
and a colon, such as `auth:` or `governance:`; core's check rejects any
other word (for example `security` or `native code`). The gate
requires schema version 2.

**GTK file lists.** Release the `GSList` container returned by
`gdk_file_list_get_files()` with `g_slist_free()`. Its `GFile` elements
remain owned by the boxed file list.

**Vendored files.** `scripts/lib/risk-paths.mjs` and
`scripts/check-corrections.mjs` are copies from frostyard/core; never edit them
by hand (`make verify` checks their hashes).

## Repository boundary

- **Releases.** Tags are `vMAJOR.MINOR.PATCH`; svu derives the next one from
  the Conventional Commits since the last tag (`.svu.yml`: prefix `v`, `v0:
  true`). The maintainer (Brian) runs `make bump`. `workspaceui` has tags of
  its own, `workspaceui/vMAJOR.MINOR.PATCH`, and the maintainer runs `make
  bump-workspaceui`. The suite, the Go module in `suite/` and the web
  package in `suite/web` together, has 1 series, `suite/vMAJOR.MINOR.PATCH`;
  the maintainer runs `make bump-suite`, naming the first tag with
  `VERSION=suite/v0.8.0`, and svu derives later ones from the `suite/v*`
  tags and the commits under `suite/`. Agents never run any of the 3,
  create or push a tag, or cut a release; an agent that finds a release due
  proposes `svu next` and asks.
- **A library, not a product.** No binaries are published: no GoReleaser,
  no packages, no `dev` prerelease. `examples/` holds programs that show
  the kit, never an app.
- **License.** MIT, as Frostmail and Frostnotes, which import the kit. The
  kit's code came from ChairLift (GPL-3.0-or-later), whose author relicensed
  it. Code copied in must be MIT-compatible: never copy from a GPL source.
  The icons in `icons/` are Lucide's, under ISC: keep `icons/LICENSE` and
  `NOTICE`, and add only MIT, ISC or Apache-2.0 icons, never GPL, LGPL or
  CC-BY-SA ([ADR-0007](docs/adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md)).
  The fonts in `fonts/` are Inter, under the SIL Open Font License 1.1:
  keep `fonts/OFL.txt` and `NOTICE`, and add only OFL-1.1 fonts.
  `workspaceui/fonts/` holds a copy of the upright file with its own
  `OFL.txt`, since a module embeds only files under its own directory
  ([ADR-0011](docs/adr/0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md)).
- No secrets, credentials or personal data anywhere in the repository.

## Releases and dependencies

The facts that recurring repository checks read. The release rules are the
**Releases** bullet of [Repository boundary](#repository-boundary); they are
not repeated here.

- Tag format: 3 series. `vMAJOR.MINOR.PATCH` (for example `v0.6.0`) is the
  root module's. `workspaceui/vMAJOR.MINOR.PATCH` (for example
  `workspaceui/v0.2.0`) is the `workspaceui` module's (ADR-0014).
  `suite/vMAJOR.MINOR.PATCH` (for example `suite/v0.8.0`) is the suite's, 1
  tag for the Go module in `suite/` and the web package in `suite/web`
  (ADR-0015, [spec](docs/specs/suite.md)).
- How a release starts: `make bump` tags the root's next version and pushes
  the tag; `make bump-workspaceui` does the same for `workspaceui`
  (`VERSION=workspaceui/vX.Y.Z` names a version; without it, svu derives
  the next one). `make bump-suite` tags the suite: it refuses a tree that is
  not clean and equal to `origin/main`, a version that differs from
  `suite/web/package.json`'s and `suite/web/CHANGELOG.md`'s first release
  heading, and a failing `make suite-check`; `VERSION=suite/vX.Y.Z` names
  the first tag. No release workflow runs and no GitHub release is made:
  each module is a library, and the Go module proxy serves the tag.
- Who tags: the maintainer. Agents never tag, push a tag or release.
- Version rule: `svu next` from the Conventional Commits since the last tag
  (`.svu.yml`). `make bump` passes `--pattern 'v*'`, since svu stops on a
  `workspaceui/v*` or `suite/v*` tag otherwise; `make bump-workspaceui`
  counts only the commits that touched `workspaceui/`, and `make
  bump-suite` counts only the commits under `suite/` over the `suite/v*`
  tags. A commit under `workspaceui/` or `suite/` also counts toward the
  root's next version.
- Internal dependencies: none. go.mod directly requires only MyGo
  (`github.com/egoist/mygo`) and purego, which frostyard does not own; after
  a MyGo bump, follow **MyGo's rules** under Code conventions.
  `workspaceui/go.mod` directly requires only NSGo
  (`github.com/nsgo-dev/nsgo` v0.5.0), which frostyard does not own.
  `suite/go.mod` directly requires Wails v3 (v3.1.0) for `suite/desktop`
  and `suite/bridge`, and godbus (v5.2.2) for the Linux appearance portal.
- Who uses this repository:
  - Go modules: `frostyard/chairlift` uses the root and suite modules in
    `go.mod`. `frostyard/firn` uses the root module in `gui/go.mod`.
  - Suite web package (`suite/web`): `frostyard/chairlift`
    (`cmd/chairlift-wails/_web/package.json`), `frostyard/frostmail`
    (`cmd/frostmail-wails/frontend/package.json`), `frostyard/frostmarks`
    (`web/package.json`), `frostyard/frostnotes` (`app/package.json`),
    `frostyard/lodge` (`shell/package.json`), and `frostyard/porter`
    (`web/package.json`). Frostnotes removed its NSGo client
    (frostnotes ADR-0050) and uses the suite web package.
  - `workspaceui`: no Frostyard production consumer found in the scoped
    check. `Dwsy/apksim-gui` pins `v0.6.0` but uses a vendored copy; see
    [ADR-0023](docs/adr/0023-retire-workspaceui.md) for scope and evidence.

## Documentation rules (enforced)

When planning suite release notes, check changes to existing controls
as well as new public APIs. If a disclosure test spans promotion of a
pending entry, require CI fixtures for both its pending and dated
headings and for a missing section.

For a plan step that relies on an external service to hold or
acknowledge something (a portal, a session or a bus peer), specify the
delayed, failed and unavailable replies, the deadline the kit keeps in
each, and what the kit claims when it cannot prove the effect. Say when
each request is released, including a replacement that fails and a reply
that arrives after its deadline. Name the locks the kit's reply may wait
on: a reply with an outside deadline waits on no lock that window or file
work can hold, and its stop condition has a test that holds such a lock
for real. That test asserts at a checkpoint of its fixture (a fake clock
advanced past the deadline), so a missed reply fails an assertion rather
than hanging, and it releases the lock on failure too. When an early
result can end a round, say what happens to the reply the round still
owes. Every way a round ends, a teardown of the connection included
(a full queue, a lost peer, the app's end), retires the pending reply
through the same path, serialized with the reply's write, before the
round is cleared or the connection closed. Its stop condition holds the
reply at a pending-write checkpoint under the fixture's control, triggers
that end, and asserts the order retire, clear, close and that the reply
never completes after retirement, without relying on what the peer sees;
reverting only the production path fails that assertion, not a timeout.
Every list of what retires an owed reply, in the ADR and in each
dependent step, names the same ends. A reply written in pieces is
complete only when its last byte is written; before each further piece it
checks retirement again under the retirement lock, and that lock is never
held while it waits for the socket. Each of these has a test on the real
write path. A new external integration of that kind gets an ADR first.

For a plan step that adds code which must stay dormant in production, its
guard covers every way the framework can call into it, not only the
constructor: a lifecycle hook (such as a Wails `ServiceStartup`) on a
registered type can start it from `App.Run`. The dormant code's file
declares no method on a type declared elsewhere, and the guard's fixture
shows the exact mutant failing on an assertion. The guard names each
exception the passing baseline keeps (such as an adapter that only
declares the connection) and forbids call sites that start the code.

For a plan step that ports code from a pinned source, the step takes
each helper, test helpers included, with its first exercised caller: its
size-table row lists only what the step's own acceptance runs, found by
following the calls in the source, not by a line range. A ported test
drops the assertions on state that a later step installs, and that step
adds them back. A test that calls a package's unexported code lives in
that package as a test-only file, built and run the way the existing
live fixtures are (`go test -c` of the package), never through a bridge
in a non-test file. A helper that a step's tests reach while production does
not stays dormant under the dormant-code rule above; its guard rejects
any reference outside the helper's declaration (a call, a function or
method value, a callback registration), with a direct and an indirect
mutant in its fixture. The step that brings its first production caller
narrows that guard
(`.memory/corrections/2026-12-08-pr-259-helpers-come-with-their-callers.json`).

For a plan step that lifts a platform's refusal of untrusted content,
read when that platform puts the page policy on a web view. Where it
comes after the window has a web view, or again after a web view is
replaced, the step admits untrusted routes by window: refused before
the first install, from a failure until the replacement has the policy,
and for good after an install fails, each with a test that holds or
fails the install. Those tests drive the window's real navigations (its
first page and the page a rebuild restores), not only a fetch, and the
step says how a page refused while pending recovers once the policy is
on. The retry belongs to the refused document itself, never a reload of
whatever document is current, so an install that finishes before the
refused navigation does, or a newer navigation, cannot misdirect it; a
live test lets the install finish between the refusal and the refused
navigation's end. Content that cannot retry itself (a frame without
scripts) is loaded only after its page reads the window's current
admission, never on a one-time event that the page may miss. Admission is tested with 2 known windows at once, one admitted and
one not, so that 1 state for the whole app fails the test. A rule that
relies on a user's own press names the
platform's source of that press, with evidence from a real window, or
says the platform has none and what the request does then
(`.memory/corrections/2026-12-08-pr-264-untrusted-routes-wait-for-the-policy.json`,
`.memory/corrections/2026-12-08-pr-264-a-press-needs-a-source.json`,
`.memory/corrections/2026-12-08-pr-264-a-refused-page-reloads.json`,
`.memory/corrections/2026-12-08-pr-264-admission-tested-with-two-windows.json`,
`.memory/corrections/2026-12-08-pr-264-the-refused-document-retries-itself.json`,
`.memory/corrections/2026-12-08-pr-264-a-scriptless-frame-reads-the-state.json`,
`.memory/corrections/2026-12-08-pr-264-pending-and-failed-answers-differ.json`).

For a plan step that makes a user's own press the grant for a call
(a press source, its drag or time check), the row says four things. Each
path that can act on one gesture (a runtime call and a native request, for
example) takes the same grant. The live test covers both orders: it
observes both dispatches in the order asserted, shows the native event was
eligible (a user-initiated flag true), names the winner, and counts the
opener's calls for the winner's address. A run that sees only the first
dispatch fails. A check that samples a value at the call says
what it samples and when, and how that differs from the property it
stands for. A negative live test proves the call arrived (it counts the
asks) before it asserts nothing opened, since a drag need not fire a click.
A claim about an input kind (keyboard, touch, pen) rests on a probe of
that kind in the real fixture, or the row and the spec make no promise for
it
(`.memory/corrections/2026-12-09-pr-266-one-grant-for-both-paths.json`,
`.memory/corrections/2026-12-09-pr-266-a-sample-is-not-the-release.json`,
`.memory/corrections/2026-12-09-pr-266-no-promise-for-an-unprobed-input.json`,
`.memory/corrections/2026-12-09-pr-266-both-dispatches-are-observed.json`).

For a plan step that gives a response for each state of a window, a
policy or a retry (served, held, refused), the row states the responses
once, as a list, and each test in the row asserts that list: a test that
expects another response for a state the list names is a contradiction, and
the row is not ready for an implementer
(`.memory/corrections/2026-12-09-pr-266-one-response-per-state.json`).

For a plan step that retries or recovers a page by a browser operation
(a reload, a replace, an assignment), the row names the operation by what
the HTML Standard says it does for each address shape the page can have (a
fragment, an empty fragment, a query, none), and a live test runs the shapes
that differ in a real web view of each platform. A navigation to the page's
own address with a non-null fragment (an empty one, a trailing `#`, included)
is a move inside the same document and makes no request. The row quotes the
standard's condition exactly, and its live cases list each shape that
condition names: no fragment, an empty one, one with text, and a query kept
through the retry. A case's address reaches the web view as the row says: a
shape that a library drops on the way (Go's URL drops a trailing `#`) is
set from the browser side, and the test asserts the document's own
serialized address shows the shape before it acts
(`.memory/corrections/2026-12-09-p6-s3b-a-retry-names-its-address-shapes.json`,
`.memory/corrections/2026-12-09-pr-267-quote-the-condition-exactly.json`,
`.memory/corrections/2026-12-09-pr-267-the-case-reaches-the-web-view.json`).

For a plan step in which the kit serves a page of its own before a policy is
in place (a holding page, its script and its questions), the row names the
one policy that page carries. A browser enforces every policy a response
names, so an app's added policy (`AdditionalCSP`) can only narrow the page
and could leave it stuck: the kit's page carries its own policy and the
app's or the route's is never added to it, and a test sets the most
restrictive accepted `AdditionalCSP` and shows the page still works
(`.memory/corrections/2026-12-09-p6-s3b-the-kits-page-has-its-own-policy.json`).

For a plan step in which a contract exempts a class of case by a missing
capability (a frame that cannot run the recovery), the row names every
capability the protocol needs (scripts and the page's own origin), and the
live test configures each way to lack one: a sandboxed frame without
`allow-scripts` and one without `allow-same-origin` are 2 cases, and a frame
with both is the control
(`.memory/corrections/2026-12-09-pr-267-every-needed-capability.json`).

For a plan step that changes an existing control, read its code, tests
and styles first. Name each existing test, style rule and other reader
(the gallery's tours and capture loops included: search the repository
for the attribute or selector) that the change alters, and how it
carries over; never claim the tests pass unchanged
when the change moves what they assert. Mark behavior the control does
not have today (such as moving focus) as new, and give its fallback
for each missing, disabled or absent target. Every new state an API
exposes (disabled, pending) gets a test that it blocks the action. A lock
on the control's own buttons and a refusal of a window close are
separate rules: name which states hold each, and keep the existing one
unless the step scopes and tests the change.

For a plan step that adds hosted gallery evidence, name each capture and
the per-scene omission test that would catch its absence. For keyboard
behavior, specify the live state the page checks before acknowledging
the action and the runner test that rejects a missing acknowledgement.

Docs live in `docs/` in four categories. **Every new doc starts from its
category's `TEMPLATE.md`** and follows its structure:

- `docs/adr/` — why we decided. Immutable once Accepted; reversals are new
  ADRs that mark the old one Superseded. This includes ADRs 0001 to 0003
  that came with the template: never edit their decision or consequences.
  A new org-wide rule goes in a core ADR listed in `docs/org-adrs.md`; a new
  project rule goes in a new ADR.
- `docs/design/` — how it fits together. Living; updated in place to match
  reality. `docs/design/frostui.md` is the entry point, and
  `docs/design/workspaceui.md` is `workspaceui`'s.
- `docs/specs/` — exact contracts. Change only alongside implementing code.
- `docs/plans/` — order of work. Phases with "Done when" outcomes.

After a change to the kit, update `docs/design/frostui.md`, `README.md` and
this file where they describe it; Then check a current-state claim against the
source, never against an old document. A claim that tests cover a part
needs those tests read and run, not their file names alone.

### Cross-linking is mandatory

A doc without its required links is incomplete — do not finish a docs change
until they exist, in both directions:

- **ADR** → links every design doc/spec it shapes, and prior ADRs it builds on.
- **Design doc** → links the ADR(s) providing its rationale, the spec(s)
  pinning its contracts, and the roadmap phase that builds it.
- **Spec** → links its motivating ADR(s) and the design doc showing where it
  fits.
- **Plan** → every phase links the design docs/specs it implements; resolved
  open questions become ADRs.

When you touch a doc, verify its links still hold (targets exist, section
anchors valid) and add the back-links on the targets. Use relative paths.

### Housekeeping

- When documenting a shared contract, name the helpers it covers if nearby
  prose lists a different group. Check each named helper against the source.
- Before opening a PR, check its proposed body against
  [the PR template](.github/pull_request_template.md): keep the section
  headings, declare the risk tier, and include evidence for each applicable
  verification item. Delete checklist rows that do not apply.
- New doc ⇒ add a line to the index in [docs/README.md](docs/README.md).
- New significant decision ⇒ new ADR *first*, then update the affected design
  docs/specs in the same change.
- Convert relative dates ("next weekend") to absolute dates in all docs.
- A claim about go.mod's requirements says "directly" when it means the
  direct ones: go.mod also lists indirect requirements (`// indirect`).
