# 0025 — Target Linux desktops and browsers

- **Status:** Accepted; remaining suite check requirements superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-24

## Context

Frostyard's native desktop tools target Linux. The suite web package still
serves browser and Wails consumers during the transition in ADR-0024. Native
Windows and macOS checks cost roughly fourteen runner minutes in a sampled
CI run; the suite had a Windows adapter but no dedicated macOS implementation.

## Decision

Target Linux desktops and browsers. Delete the Windows-specific suite
adapters, chrome and gallery probes and the Windows and macOS native,
cross-build and lint checks. Keep Linux on amd64 and arm64 and the legacy
kits' js/wasm build and tests. Keep the Linux native and fallback paths,
including refusal of untrusted routes where native page policy is unavailable.
Keep the shared Go and web API shapes and browser shortcut handling: `Mod`
is Meta on Apple platforms and Ctrl elsewhere. The former web window-control
platform inputs remain accepted for source compatibility but no longer select
native Windows or macOS behavior.

## Consequences

Windows and macOS native builds are no longer supported or verified. Shared
Go code need not be Linux-tagged just to stop supporting those desktops.
This replaces ADR-0024's maintenance rules for retaining native Windows
and macOS code, behavior and checks, including the native CI exception and
the Windows live requirement for Wails bumps and Windows web-view changes.
ADR-0024's toolkit choices, retirement sequence and other maintenance rules
remain in force, as do existing tags and previously published kits.
Before merging, remove the `suite-windows`, `suite-windows-live` and
`suite-macos` required checks; keep `verify`, `suite` and `suite-live`.
A revert restores code and jobs; the retired check requirements would also
have to be restored to return to the previous gate.

## Alternatives considered

- **Drop hosted jobs only:** leaves unverified native adapter code and
  promises in the kit.
- **Drop all non-Linux paths:** breaks the browser builds and removes useful
  portable fallbacks.

## References

- Shapes: [root design](../design/frostui.md), [suite design](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md),
  [workspaceui design](../design/workspaceui.md), [API stability](../specs/api-stability.md),
  [workspaceui spec](../specs/workspaceui.md), [suite spec](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/specs/suite.md),
  [web spec](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/specs/suite-web.md), [org rules](../org-adrs.md),
  [root roadmap](../plans/roadmap.md)
  and [suite plan](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md).
- Narrows [ADR-0005](0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md),
  [ADR-0014](0014-hold-the-nsgo-kit-as-a-second-module.md) and
  [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md) on target support,
  supersedes [ADR-0019](0019-take-windows-from-frostmails-wails-client.md) and
  [ADR-0021](0021-hear-a-windows-press-from-its-parents-notice.md) on native Windows,
  and supersedes the native Windows/macOS retention rules of
  [ADR-0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md).
