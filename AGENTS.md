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
Wails and owns its web parts. [ADR-0027](docs/adr/0027-remove-the-retired-suite-kit.md)
removed the suite kit after Frostmail moved off it.
[ADR-0026](docs/adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md)
removed WorkspaceUI and the MyGo parts no maintained app used. Keep existing tags and
the Linux and browser code and checks; [ADR-0025](docs/adr/0025-target-linux-desktops-and-browsers.md)
ends native Windows and macOS support.

This file (`AGENTS.md`) is the CANONICAL agent instructions — `CLAUDE.md`,
`GEMINI.md`, `.cursorrules`, and `.github/copilot-instructions.md` are symlinks
to it, and `.claude/skills` symlinks to `.agents/skills/`
([ADR-0002](docs/adr/0002-agent-portable-instruction-surface.md)). Edit only
the canonical paths; keep content tool-agnostic.

## Build, test, lint

The Makefile's `MODULES` lists the root, and every `go` and lint step below
runs in it.

- `mise install` — installs Go from `go.mod`'s `go` line and golangci-lint
  and Node from `mise.toml`'s pins. `mise.lock` records the resolved versions
  and checksums for all three. Change a pin only with `mise lock`, in a
  commit of its own.
- `make test` — every test, headless (`env -u DISPLAY -u WAYLAND_DISPLAY`,
  `CGO_ENABLED=0`). MyGo's Tester needs Pango and cairo, no display, no GTK.
- `make verify` — the gate that leaves `git status` unchanged: `go mod tidy
  -diff`, `go vet`, the gofmt check, the pinned golangci-lint (on Linux and for js/wasm), the template gate (`scripts/check-template.mjs`
  and `test/*.test.mjs`, Node 22 or later), then `make test`.
- `make check` — `make fmt`, then `make verify`.
- `make ci` — the whole gate, with `ci-legacy` as its direct prerequisite
  ([core ADR-0073](https://github.com/frostyard/core/blob/main/docs/adr/0073-let-ci-run-the-make-ci-targets-as-separate-jobs.md)).
  The required `verify` job runs `make ci-legacy`: `make verify`, the
  corrections check against `BASE`, `make test-wasm`, `make race` and
  `make cross` (build and vet every `CROSS_TARGETS` pair). The hosted
  `cross-build` matrix is supplemental. Run `make ci BASE=origin/main`
  before you push.
- `make snapshot` — the examples' frames as PNGs in `build/snapshots`
  (`FROSTUI_SNAPSHOT_DIR`); copy `commandcenter.png` to `docs/images/` to
  refresh the docs' picture.
- `go run ./examples/commandcenter` — the example window (needs GTK 4.14 or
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
- **Cross-platform builds.** The module builds and vets with
  `CGO_ENABLED=0` for Linux on amd64 and arm64 and for js/wasm
  ([ADR-0025](docs/adr/0025-target-linux-desktops-and-browsers.md)). Windows and macOS desktop
  builds are not supported.
  A freedesktop or Linux-only call goes in a `*_linux.go` file, with a
  fallback in a `*_other.go` file (`//go:build !linux`); the exported
  function stays in the untagged file (`appid.go` + `appid_linux.go` +
  `appid_other.go` is the model). A platform file exports nothing. Guards:
  `TestKitCrossCompiles`, `TestPlatformFilesExportNothing`,
  `TestCrossTargetsAreListedEverywhere` (the test's, the Makefile's and
  CI's targets agree).
- **API stability and semver.** `internal/repocheck/testdata/api.txt` pins
  every exported declaration (`TestExportedAPIIsUnchanged`). Adding is a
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
- **UI thread.** Views and every model (`Shell`, `Jobs`,
  `Palette`, `Dialogs`, `ConsoleView`, `CommandTable`) belong to the UI thread; only `Console.Add`, `Addf`, `Writer`,
  `Progress.Set`, `Progress.Log`, `Waker.Wake` and `PaletteQuery.Context`
  are safe from any goroutine. Workers hand results back through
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
  for keyboard use, screen readers or the 7:1 high-contrast floor. Inset
  MyGo's focus ring on disclosure headers and the full `JobCard` status text
  so the card or dialog scroll view does not clip it. Fit `JobCard` titles
  within the existing rail width, using the current text size in the same
  layout frame rather than reacting to a title cut in a previous frame.
  Never load a UI library in an `init` function or a package-level variable.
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
  tested against a temporary desktop entry.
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

**Risk paths.** `.github/risk-paths.json` is a level list (schema version 2):
every glob carries a level, and a PR that touches one gets that level label from
`.github/workflows/risk-paths.yml` (`level:L1` read every line, `level:L2` read
the diff, `level:L3` skim, `level:L4` title and CI), plus `risk:high` at L1 and
L2, which declares tier 3. Here go.mod, go.sum, the guards (`internal/repocheck/**`, with `api.txt`),
`.golangci.yml`, `appid_linux.go` and `launch_linux.go` are
L2, and `.svu.yml` and the tool pins are L1. Add a path
when you add a file of that kind (signing, auth, publish, secrets,
destructive operations, CI, native code). The `why` of an L1 or L2 entry
starts with 1 category of core's
[risk-path spec, rule B](https://github.com/frostyard/core/blob/main/docs/specs/risk-paths.md#b-categories)
and a colon, such as `auth:` or `governance:`; core's check rejects any
other word (for example `security` or `native code`). The gate
requires schema version 2.

**Vendored files.** `scripts/lib/risk-paths.mjs` and
`scripts/check-corrections.mjs` are copies from frostyard/core; never edit them
by hand (`make verify` checks their hashes).

## Repository boundary

- **Releases.** Tags are `vMAJOR.MINOR.PATCH`; svu derives the next one from
  the Conventional Commits since the last tag (`.svu.yml`: prefix `v`, `v0:
  true`). The maintainer (Brian) runs `make bump`. Agents never run it,
  create or push a tag, or cut a release; an agent that finds a release due
  proposes `svu next` and asks.
- **A library, not a product.** No binaries are published: no GoReleaser,
  no packages, no `dev` prerelease. `examples/` holds programs that show
  the kit, never an app.
- **License.** MIT. The kit's code came from ChairLift (GPL-3.0-or-later),
  whose author relicensed it. Code copied in must be MIT-compatible: never copy from a GPL source.
  The icons in `icons/` are Lucide's, under ISC: keep `icons/LICENSE` and
  `NOTICE`, and add only MIT, ISC or Apache-2.0 icons, never GPL, LGPL or
  CC-BY-SA ([ADR-0007](docs/adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md)).
  The fonts in `fonts/` are Inter, under the SIL Open Font License 1.1:
  keep `fonts/OFL.txt` and `NOTICE`, and add only OFL-1.1 fonts
  ([ADR-0011](docs/adr/0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md)).
- No secrets, credentials or personal data anywhere in the repository.

## Releases and dependencies

The facts that recurring repository checks read. The release rules are the
**Releases** bullet of [Repository boundary](#repository-boundary); they are
not repeated here.

- Tag format: `vMAJOR.MINOR.PATCH` (for example `v0.6.0`) for the root
  module, the only active series. Existing `workspaceui/v*` and `suite/v*`
  tags and published versions stay. Those series end at `workspaceui/v0.6.0`
  and `suite/v0.12.0` ([ADR-0026](docs/adr/0026-remove-workspaceui-and-the-unused-mygo-parts.md),
  [ADR-0027](docs/adr/0027-remove-the-retired-suite-kit.md)).
- How a release starts: `make bump` tags the root's next version and pushes
  the tag. No release workflow runs and no GitHub release is made: the Go
  module proxy serves the tag.
- Who tags: the maintainer. Agents never tag, push a tag or release.
- Version rule: `svu next` from the Conventional Commits since the last tag
  (`.svu.yml`). `make bump` passes `--pattern 'v*'` so svu ignores tags from
  the retired series.
- Internal dependencies: none. go.mod directly requires only MyGo
  (`github.com/egoist/mygo`) and purego, which frostyard does not own; after
  a MyGo bump, follow **MyGo's rules** under Code conventions.
- Who uses this repository:
  - `frostyard/chairlift` (`go.mod`) and `frostyard/firn` (`gui/go.mod`)
    use the root module only.
  - Frostmail stays on Wails, owns its web parts and does not use this kit.
  - The former suite web consumers are retired and stay pinned to
    `suite/v0.8.0`: `frostyard/frostmarks` (`web/package.json`),
    `frostyard/frostnotes` (`app/package.json`), `frostyard/lodge`
    (`shell/package.json`) and `frostyard/porter` (`web/package.json`).

## Documentation rules (enforced)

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
constructor: a lifecycle hook on a registered type can start it when
the app runs. The dormant code's file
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
that package as a test-only file, never through a bridge in a non-test
file. A helper that a step's tests reach while production does
not stays dormant under the dormant-code rule above; its guard rejects
any reference outside the helper's declaration (a call, a function or
method value, a callback registration), with a direct and an indirect
mutant in its fixture. The step that brings its first production caller
narrows that guard
(`.memory/corrections/2026-12-08-pr-259-helpers-come-with-their-callers.json`).

For a plan step that changes an existing control, read its code, tests
and styles first. Name each existing test, style rule and other reader
(search for the attribute or selector) that the change alters, and how
it carries over; never claim the tests pass unchanged
when the change moves what they assert. Mark behavior the control does
not have today (such as moving focus) as new, and give its fallback
for each missing, disabled or absent target. Every new state an API
exposes (disabled, pending) gets a test that it blocks the action. A lock
on the control's own buttons and a refusal of a window close are
separate rules: name which states hold each, and keep the existing one
unless the step scopes and tests the change.

Docs live in `docs/` in four categories. **Every new doc starts from its
category's `TEMPLATE.md`** and follows its structure:

- `docs/adr/` — why we decided. Immutable once Accepted; reversals are new
  ADRs that mark the old one Superseded. This includes ADRs 0001 to 0003
  that came with the template: never edit their decision or consequences.
  A new org-wide rule goes in a core ADR listed in `docs/org-adrs.md`; a new
  project rule goes in a new ADR.
- `docs/design/` — how it fits together. Living; updated in place to match
  reality. `docs/design/frostui.md` is the entry point.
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
