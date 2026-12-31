# 0027 — Remove the retired suite kit

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

[ADR-0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md) kept
ChairLift and the Firn GUI installer on the root MyGo module and deferred
suite retirement until Frostmail owned its web parts. That move merged:
Frostmail stays on Wails and no longer depends on the suite kit.
Frostmarks, Frostnotes, Lodge and Porter are [retired](https://frostyard.org/retired/)
and all four pin the web package to `suite/v0.8.0`, not `main`. No known
consumer uses the suite Go module from `main`.

## Decision

Remove `suite/`, including the Go module, `suite/web` and the gallery,
from `main`. Remove the suite's make targets, hosted jobs, release tooling,
dependency updates, risk paths and live documentation. The maintainer
removes `suite` and `suite-live` from `main`'s required checks before merging.
Keep `verify` required and keep the supplemental `cross-build` matrix.

Keep all existing tags and published versions unchanged. The suite series
ends at `suite/v0.12.0`; this change publishes nothing. Leave the root
module, its API and its Linux and browser checks unchanged. WorkspaceUI
is outside this decision.

## Consequences

- `main` no longer supplies either half of the suite kit, and the kit
  gets no more fixes, including security fixes. Existing release pins,
  including the four `suite/v0.8.0` pins, still resolve from their tags.
- The root checks run without building the suite or capturing its gallery.
  ChairLift and the Firn GUI installer keep using the root module only.
  Neither they nor Frostmail need a dependency change.

## Alternatives considered

- **Keep the suite on `main` without developing it:** CI and dependency
  updates would continue running for an unmaintained kit with no known
  consumer following `main`. The tagged versions already serve pinned users.

## References

- Shapes: [root design](../design/frostui.md) and [organization rules](../org-adrs.md).
- Builds on: [ADR-0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md)
  and [ADR-0025](0025-target-linux-desktops-and-browsers.md).
- Supersedes the remaining suite-specific rules of
  [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](0016-the-suite-draws-the-web-looks-palette.md),
  [ADR-0017](0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md) and
  [ADR-0018](0018-give-every-web-view-a-proxy-that-sends-nothing-on.md);
  [ADR-0020](0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md)
  no longer applies. Supersedes the interim suite retention in ADR-0024,
  the remaining suite check requirements in ADR-0025 and decision 5 of
  [ADR-0026](0026-remove-workspaceui-and-the-unused-mygo-parts.md).
