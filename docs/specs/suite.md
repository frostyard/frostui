# Spec: The suite module

This contract governs `github.com/frostyard/frostui/suite`, the Go side of
the kit for frostyard's apps on Wails v3
([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)):
its module boundary, imports, exported API, job queue and release tag. Its web half is `suite/web`, pinned by [its own spec](suite-web.md); apps
consume the module through their go.mod ([the design](../design/suite.md)).
The web package's [desktop contract](suite-web.md#desktop) includes a
browser adapter that runs independently of this Go module.

## Interface

### The module

| Item | Value |
| --- | --- |
| Module path | `github.com/frostyard/frostui/suite` |
| Direct requirements | None for the jobs queue. Wails v3 and godbus are the only permitted direct requirements. Each becomes direct with its first import in the suite module. |
| Tags | `suite/vMAJOR.MINOR.PATCH` |
| Targets | linux, windows and darwin on amd64 and arm64, and js/wasm; Linux with cgo for the desktop integration |
| API pin | `suite/api.txt`, including `suite/jobs` |

### Jobs

`jobs.New(options)` makes a serial FIFO queue. `Enqueue` adds values to the
batch already running or creates a new batch. `State.Batch` is in enqueue
order and `BatchDone` counts all terminal results, including cancellation.
`Current` holds the running job ID or zero. When the batch drains, it resets
and `OnIdle` receives the completed batch. `History` keeps the last 200
terminal jobs, oldest first by completion. A running job's `Done` callback
can enqueue work in the same batch before the next job starts.

`CancelAll` drops pending jobs with `context.Canceled`. It cancels the
running job's context unless `Unstoppable` is set, in which case `Stopping`
remains true until that job returns. In both cases, the running job's own
result determines the terminal state. A recovered `Run` panic becomes a
failed job's error. `Progress.Set` reports the fraction and status and
`Progress.Log` appends leveled lines under the job's source. Late reports
are ignored. The console keeps the newest `LineLimit` lines (1000 by
default). `ClearConsole` removes them and leaves line IDs increasing.

The queue serializes state changes and delivers events in sequence order.
`Snapshot`, each event and each idle callback get independent state copies.
`Emitter`, `Done` and `OnIdle` run outside the queue lock. The Wails adapter
in [rule 2](#rules) publishes under `jobs.EventName` (`suite:jobs`). The app
supplies a page binding that returns `Queue.Snapshot()`. The snapshot's
sequence includes all earlier updates. Subsequent events advance it by one.
An event replaces state, appends lines or clears the console. The
[web source](suite-web.md#jobs) uses the same format.

### The imports

Every file of the module, subpackages and tests included, imports only the
standard library, the suite's own packages, Wails v3
(`github.com/wailsapp/wails/v3/...`) and godbus (`github.com/godbus/dbus/v5`,
for the desktop's portals on Linux). Never MyGo, NSGo, the root module or
`workspaceui`, and none imports the suite. A module that only shares a
prefix, such as `github.com/frostyard/frostui/suite-extras`, is another.

### The release tag

| Item | Value |
| --- | --- |
| Tag name | `suite/vX.Y.Z`, annotated, for both halves of `suite/` |
| First tag | named explicitly: `make bump-suite VERSION=suite/v0.8.0` |
| Later tags | `svu next --config .svu-suite.yml` (svu v3), over the `suite/v*` tags and the commits under `suite/` only |
| Version parity | the tag's version equals `suite/web/package.json`'s top-level `version` and the version of `suite/web/CHANGELOG.md`'s first release heading |
| Who tags | the maintainer; agents never run `make bump-suite`, create a tag or push a tag |
| Root and NSGo series | unchanged: `v*` (make bump) and `workspaceui/v*` (make bump-workspaceui) |

`make bump-suite` refuses unless every one of these holds, in this order:

1. `git status --porcelain` succeeded and is empty.
2. `HEAD` equals `origin/main`.
3. `VERSION` is canonical `suite/vMAJOR.MINOR.PATCH`, equals `package.json`'s
   version and the first release heading of `CHANGELOG.md`, and no tag of
   that name exists. Without `VERSION`, a `suite/v*` tag must exist and svu
   names the next version.
4. `make suite-check` passes.

It then rereads the tree, `HEAD` and `origin/main` and refuses if any moved,
so the annotated tag names the commit that was validated; only then does it
push. Freshness is the local `origin/main` ref as last fetched: the script
never fetches, and the maintainer refreshes it first. The manifest is read
with a JSON parser, not a text pattern.

## Rules

1. Every file of the module, subpackages and tests included, imports only
   the standard library, Wails v3, godbus and its own packages
   (`TestKitImportsOnlyWailsAndGodbus`). The walk skips `testdata`, `vendor`,
   a nested module and `node_modules`, and reads a build-tagged file.
2. `suite/jobs` takes the app's `app.Event.Emit` callback through
   `jobs.WailsEmitter`. The callback has the Wails v3 method signature
   `func(string, ...any) bool`. Pass the job event as one data argument
   so the page receives the payload directly. Wails returns true when
   a hook cancels the event. The jobs step keeps `suite/go.mod`
   free of requirements, as checked by `TestModuleRequiresNothingYet`.
   When suite code first imports an allowed module, the same PR updates
   the manifest and its guard to match the direct requirements used at
   that revision. Dependencies marked indirect by `go mod tidy` are
   accounted for separately. Imports in the nested gallery module count
   only toward the gallery's own manifest.
3. `suite/api.txt` pins every export in every package, one declaration per
   line, sorted, each qualified by its package's path from the module root
   (`suite`, `suite/desktop`), so 2 packages cannot collide; test
   declarations are not pinned (`TestSuiteExportedAPIIsUnchanged`). An added
   line is a minor version; a removed or changed line needs a major version,
   or a minor one while the module is v0, with this spec updated in the same
   change. Rewrite the file only with
   `cd suite && go test -run TestSuiteExportedAPIIsUnchanged -update`.
4. `suite/web/package.json`'s top-level version and the whole first word of
   `suite/web/CHANGELOG.md`'s first `##` heading are equal and canonical
   `MAJOR.MINOR.PATCH` (`TestSuiteVersionParity`). A prerelease such as
   `0.8.0-rc.1`, a partial version or a plain heading is refused; an older
   release below it is never taken in its place.
5. `make bump-suite` refuses a tree that is dirty or whose `git status`
   failed, a `HEAD` that is not `origin/main`, a version that differs from
   `package.json` or the changelog or is not canonical, a missing first
   `VERSION` while no `suite/v*` tag exists, and a failing `make suite-check`.
   A failed check reaches neither `git tag -a` nor `git push`, and the tag
   takes the validated commit (`TestBumpSuiteRefusesToTag`,
   `TestBumpSuiteTagsAndPushesAfterChecks`,
   `TestBumpSuiteDerivesTheNextVersion`).
6. `make suite-check` runs `suite-web-check`, then tidy, vet, the pinned
   lint and `CGO_ENABLED=1 go test -race ./...` in both `SUITE_MODULES`
   modules (`suite` and `suite/gallery`). `make suite-cross` vets them for
   windows/amd64 and windows/arm64. The `suite` job runs both. The
   `suite-live` job runs `make suite-live` for the real-window gallery.
   `make suite-ci` runs all three suite targets locally. The explicit
   `CGO_ENABLED=1` beats the Makefile's file-wide 0, which makes `-race`
   exit before testing (`TestSuiteRaceTestForcesCGO`).
7. `make ci` has no recipe and directly lists `ci-legacy`, `suite-check`,
   `suite-cross` and `suite-live` so Core's B12 coverage check can match
   each prerequisite to a workflow step (`TestMakeCIRuleHasNoRecipe`).
   Each prerequisite runs once in its owning CI job
   (`TestCIJobsRunEveryMakeCIPart`). Both local aggregates serialize their
   prerequisites, including the two targets that share the frozen
   `suite/web` install.
8. The root's `CGO_ENABLED=0`, js/wasm and cross-build loops and
   `TestCrossTargetsAreListedEverywhere` keep their modules: `suite` is not
   in `MODULES` or `CROSS_TARGETS`.
9. CI's `suite-windows` and `suite-macos` jobs run the
   [native gallery gate](../../suite/gallery/README.md#native-builds-and-tests).
   It reads `SUITE_MODULES` from the Makefile, vets and tests each module,
   and checks for a production Wails executable and Vite bundle built with
   frozen installs. Windows uses `CGO_ENABLED=0`. macOS uses
   `CGO_ENABLED=1`. The jobs use SHA-pinned actions, `permissions: {}`
   and `persist-credentials: false`. They are the platform exception
   outside `make ci`
   ([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
   decision 6). Only Linux's real-window gate exercises page policy in a
   web view.

## References

- Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
- Context: [design/suite.md](../design/suite.md)
- Plan: [the suite kit](../plans/suite.md), P1-S2
- The web half: [the suite web package](suite-web.md)
