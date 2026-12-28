# 0023 — Retire WorkspaceUI

- **Status:** Superseded by [0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md)
- **Date:** 2026-12-24

## Context

WorkspaceUI (`github.com/frostyard/frostui/workspaceui`) is FrostUI's kit
for NSGo apps. The December 24, 2026 check read tracked `go.mod` and
`package.json` files at the remote default-branch tips of all 32
repositories with an `origin` in the development machine's `~/src`
directory. It found no Frostyard production consumer. Frostmail removed
its NSGo client on December 4 in `fb0ab51`. FrostUI's gallery uses the
local module; it is not a production consumer.

The checkout list set the scope, not repository visibility or archive
status. The scan does not account for private, archived, or other
repositories outside that set. Separately, the public repository
[`Dwsy/apksim-gui`](https://github.com/Dwsy/apksim-gui/blob/dedf4ba/go.mod)
requires WorkspaceUI `v0.6.0` at `dedf4ba` but replaces it with a vendored
copy, so that checkout does not need to fetch WorkspaceUI from FrostUI.
Other consumers may exist.

## Decision

Propose retiring WorkspaceUI from active development. While this is under
review, recommend that NSGo apps avoid taking a new dependency on it.
Existing users can keep using their pinned versions. No support promise has
changed, including security support, and existing `workspaceui/v*` tags
continue to resolve.

Before any later retirement, recheck Frostyard production consumers and
known downstreams, verify that published versions still resolve, and give
known users advance notice and a chance to flag dependencies or migration
needs. Removing the module or gallery from the default branch requires
separate approval and a separate change that preserves the published tags.
This proposal does not authorize removal or any support change.

## Consequences

Consumers get guidance before they take on a new dependency and know they
can keep their current pins. The module, gallery, CI gates, and dependency
update checks stay in place while the proposal is reviewed. Retirement
still takes verification, notice, and review; the absence of in-fleet use
alone is not enough to remove the module.

## Alternatives considered

- **Keep recommending WorkspaceUI for new projects:** this gives new users
  no warning that its future is under review.
- **Remove it now:** the scoped check does not rule out downstream use,
  and downstreams would have no warning or chance to respond.

## References

- Builds on [ADR-0014](0014-hold-the-nsgo-kit-as-a-second-module.md), which
  established the NSGo module and its tag series and remains accepted.
- Current architecture: [WorkspaceUI design](../design/workspaceui.md).
- Consumer notice: [WorkspaceUI README](https://github.com/frostyard/frostui/blob/18f3764/workspaceui/README.md).
