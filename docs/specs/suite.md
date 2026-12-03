# Spec: The suite module

This contract governs `github.com/frostyard/frostui/suite`, the Go side of
the kit that frostyard's apps on Wails v3 build their windows from
([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)):
its module boundary, its imports, its exported API and its release tag. The
web half of the same release is `suite/web`, pinned by
[its own spec](suite-web.md). Apps consume the module through their go.mod;
[the design](../design/suite.md) shows where it fits.

## Interface

### The module

| Item | Value |
| --- | --- |
| Module path | `github.com/frostyard/frostui/suite` |
| Package | `suite` |
| Direct requirements | none yet, while the module is empty; the first part to move in adds Wails v3 and godbus, and no other |
| Tags | `suite/vMAJOR.MINOR.PATCH` |
| Targets | linux, windows and darwin on amd64 and arm64, and js/wasm; Linux with cgo for the desktop integration |
| API pin | `suite/api.txt`, empty until the module exports something |
| Spec of the web half | [the suite web package](suite-web.md) |

### The imports

Every file of the module, tests included, imports only:

| Allowed | Examples |
| --- | --- |
| The standard library | `context`, `os/exec` |
| The suite's own packages | `github.com/frostyard/frostui/suite/desktop` |
| Wails v3 | `github.com/wailsapp/wails/v3/pkg/application` |
| godbus, for the desktop's portals on Linux | `github.com/godbus/dbus/v5` |

Never MyGo (`github.com/egoist/mygo/...`), NSGo
(`github.com/nsgo-dev/nsgo/...`), the root module
(`github.com/frostyard/frostui` itself) or `workspaceui`
(`github.com/frostyard/frostui/workspaceui`), and none of them imports the
suite. A module that only shares a prefix, such as
`github.com/frostyard/frostui/suite-extras`, is another module.

### The release tag

| Item | Value |
| --- | --- |
| Tag name | `suite/vX.Y.Z`, annotated, for both halves of `suite/` |
| First tag | named explicitly: `make bump-suite VERSION=suite/v0.8.0` |
| Later tags | `svu next` over the `suite/v*` tags, counting only the commits under `suite/` |
| Version parity | the tag's version equals `suite/web/package.json`'s `version` and the version of `suite/web/CHANGELOG.md`'s first release heading |
| Who tags | the maintainer; agents never run `make bump-suite`, create a tag or push a tag |
| Root and NSGo series | unchanged: `v*` (make bump) and `workspaceui/v*` (make bump-workspaceui) |

`make bump-suite` refuses unless every one of these holds, in this order:

1. `git status --porcelain` is empty.
2. `HEAD` equals `origin/main`.
3. `VERSION` is `suite/vMAJOR.MINOR.PATCH`, equals `package.json`'s version
   and the first release heading of `CHANGELOG.md`, and no tag of that name
   exists. Without `VERSION`, a `suite/v*` tag must exist and svu names the
   next version.
4. `make suite-check` passes.

Only then does it create the annotated tag and push it.

## Rules

1. Every file of the module, in the module's packages and subpackages and
   tests included, imports only the standard library, Wails v3, godbus and
   the suite's own packages (`TestKitImportsOnlyWailsAndGodbus`). The walk
   skips `testdata`, `vendor`, a nested module and `node_modules`, and still
   reads a file that a build tag leaves out of the build.
2. go.mod requires no module until the first part moves in; that part adds
   Wails v3 and godbus as the only direct requirements
   (`TestModuleRequiresNothingYet`).
3. `suite/api.txt` pins every export in every package of the module, one
   declaration per line, sorted, each qualified by its package's path from
   the module root (`suite`, `suite/desktop`), so 2 packages cannot collide
   (`TestSuiteExportedAPIIsUnchanged`). Test declarations are not pinned. An
   added line is a minor version; a removed or changed line needs a major
   version, or a minor one while the module is v0, with this spec updated in
   the same change. The file is rewritten only with
   `go test ./suite -run TestSuiteExportedAPIIsUnchanged -update`.
4. `suite/web/package.json`'s top-level version and the whole first word of
   `suite/web/CHANGELOG.md`'s first `##` heading are equal, and both are
   canonical `MAJOR.MINOR.PATCH` (`TestSuiteVersionParity`). A prerelease
   such as `0.8.0-rc.1`, a partial version or a plain heading is refused; an
   older release below it is never taken in its place. The bump script reads
   the manifest with Node.js's JSON parser, not a text pattern.
5. `make bump-suite` refuses a tree that is dirty or whose `git status`
   failed, a `HEAD` that is not `origin/main`, a version that differs from
   `package.json` or the changelog or is not canonical, a missing first
   `VERSION` while no `suite/v*` tag exists, and a failing `make
   suite-check`. After the checks it reads the tree, `HEAD` and
   `origin/main` again and refuses if any moved, so the tag names the commit
   that was validated. A failed check reaches neither `git tag -a` nor `git
   push` (`TestBumpSuiteRefusesToTag`, `TestBumpSuiteTagsAndPushesAfterChecks`,
   `TestBumpSuiteDerivesTheNextVersion`).
6. `make suite-check` runs `suite-web-check`, then tidy, vet, the pinned
   golangci-lint and `go test -race ./...` in each module of
   `SUITE_MODULES` (`suite` only today). `make suite-cross` vets those
   modules for windows/amd64 and windows/arm64. `make suite-ci` runs both,
   and CI's `suite` job runs `make suite-ci`.
7. `make ci` still lists only its 2 prerequisites, `ci-legacy` and
   `suite-ci` (`TestMakeCIRuleHasNoRecipe`), and each half runs in exactly 1
   CI job (`TestCIJobsRunEveryMakeCIPart`).
8. The root's `CGO_ENABLED=0`, js/wasm and cross-build loops and
   `TestCrossTargetsAreListedEverywhere` keep their modules: `suite` is not
   in `MODULES` or `CROSS_TARGETS`.
9. CI's `suite-windows` and `suite-macos` jobs vet and test the suite on
   their platforms, SHA-pinned, with `permissions: {}` and
   `persist-credentials: false`. They are the only checks outside `make ci`,
   the exception of [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
   decision 6.
10. The root's guards already skip a directory with its own go.mod, and
    `workspaceui`'s guard reads only its own directory, so the 2 older kits
    need no change; the suite's guard holds its side of the separation.

## Derived artifacts

| Artifact | Derivation |
| --- | --- |
| `suite/api.txt` | the module's non-test Go files, in every package, parsed for exported declarations |
| `suite/v*` tag | `scripts/bump-suite.sh`, after `make suite-check` and the version parity checks |

## References

- Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
- Context: [design/suite.md](../design/suite.md)
- Plan: [the suite kit](../plans/suite.md), P1-S2
- The web half: [the suite web package](suite-web.md)
