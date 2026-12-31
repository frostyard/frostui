# 0026 — Remove WorkspaceUI and the unused MyGo parts

- **Status:** Accepted; decision 5 (suite retention) superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-28

## Context

[ADR-0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md) keeps
the MyGo kit for ChairLift and the Firn GUI installer, and retired
WorkspaceUI from active development. It left the removal of code to a
separate decision, after a check of the consumers and of the pinned
versions, and after notice to known users.

What the checks found on December 28, 2026, at the default branches:

- **MyGo parts.** `PaneShell`, `Panes`, the connection status, `SourceList`,
  `Settings`, `DiffView`, `Opener`, `Tray` and `SegmentBar` were made for
  the MyGo clients of Frostmail and Frostnotes, which both apps have
  removed. ChairLift (`bc90b30`) and the Firn GUI (`170fbc9`) use none of
  them, and both build against the kit without them. The archived
  frostyard/pocketgo pins an older version and uses some.
- **WorkspaceUI.** No frostyard `go.mod` that was checked requires it,
  except in the archived frostyard/pocket and frostyard/pocketgo, which pin
  `v0.5.1`. The Go module proxy serves every published version, `v0.1.0` to
  `v0.6.0`. Outside frostyard,
  [`Dwsy/apksim-gui`](https://github.com/Dwsy/apksim-gui/blob/dedf4ba/go.mod)
  requires `v0.6.0` but replaces it with a vendored copy. It has not been
  told of the removal.
- **The suite kit.** Frostmarks, Frostnotes, Lodge and Porter import its web
  package, pinned at `suite/v0.8.0`.

The checks cover the repositories the maintainer has checked out. Private
or unknown users outside them are not ruled out.

Every `make verify`, race, js/wasm and cross-build run also ran in
`workspaceui/` and its gallery.

## Decision

1. **Remove WorkspaceUI.** `workspaceui/`, its gallery, its make targets,
   its Dependabot entries and its risk paths leave `main`. The series ends
   at `workspaceui/v0.6.0`, with no more fixes.
2. **Remove the unused MyGo parts** listed above, with `PaletteField`,
   `ConnectingScreen`, `SelectRow`, `TextRow`, `NumberRow`, `DropOn` and
   `SanitizeMailto`, their tests, `examples/threepane`,
   `examples/sourcelist` and the tray in `examples/commandcenter`. The full
   list is under [API changes](../design/frostui.md#api-changes).
3. **Keep what `Shell` uses:** the command table and its key scopes, the
   palette and its sources, the console, the jobs and the compact palette
   field.
4. **Keep every tag.** Published `v*`, `workspaceui/v*` and `suite/v*` tags
   are not moved or deleted.
5. **Keep `suite/`.** Its web package has users, so its removal is a
   decision of its own.

## Consequences

- An app that pins an earlier version keeps building. Taking a newer root
  version breaks an app that uses a removed part. The next root version is
  a minor one, as the module is v0.
- WorkspaceUI users get no fixes, security fixes included.
- An app that wants a tray, a settings dialog or an opener again starts
  from the code at `v0.12.1`.
- The root module's gates run in one module. The CI jobs keep their names,
  so the required checks do not change.
- The deny list and the mailto rule of `Opener` are no longer maintained
  here for Go apps.

## Alternatives considered

- **Keep the code, unused:** each MyGo bump and each gate run goes on
  paying for code that no maintained app runs.
- **Mark the parts deprecated first:** no maintained consumer uses
  them, so a deprecation would warn no maintained app.
- **Remove `suite/` in the same change:** four apps import its web package.
  Their pins would keep working, but a fix to it would then need a branch
  from an old tag.

## References

- Shapes: [design/frostui.md](../design/frostui.md#removed-parts),
  [design/workspaceui.md](../design/workspaceui.md),
  [design/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md),
  [specs/workspaceui.md](../specs/workspaceui.md),
  [plans/workspaceui.md](../plans/workspaceui.md),
  [plans/roadmap.md](../plans/roadmap.md)
- Builds on: [ADR-0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md),
  [ADR-0023](0023-retire-workspaceui.md)
- Supersedes: [ADR-0006](0006-a-frame-without-the-rail.md),
  [ADR-0010](0010-keep-only-a-mailto-links-addressees-subject-and-body.md),
  [ADR-0014](0014-hold-the-nsgo-kit-as-a-second-module.md); and in part
  [ADR-0008](0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md),
  [ADR-0009](0009-the-top-bars-end-belongs-to-the-window.md),
  [ADR-0012](0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)
- API rule: [specs/api-stability.md](../specs/api-stability.md)
