# 0024 — Keep native tools on MyGo and Frostmail on Wails

- **Status:** Accepted; native Windows/macOS rules superseded by [0025](0025-target-linux-desktops-and-browsers.md) and interim suite retention superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-24

## Context

[ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md) set a
course toward Wails for all desktop apps. ChairLift and the Firn GUI
installer still use the root MyGo kit. They have no web UI to share, and
Wails would add a web view to the system tools and installer media.
Frostmail already uses Wails for its HTML reader and rich composer.
The December 24 toolkit probes found higher memory use with the Wails
harness, but were not a production comparison. ChairLift worked with
keyboard activation in the probe, but its buttons lacked AT-SPI actions;
the probe did not establish whether an Orca user could complete a task.
MyGo's 1.0 API is still in beta and has already required a breaking change
in the kit ([ADR-0022](0022-move-the-kit-to-mygo-1-0s-retained-signals.md)).

## Decision

The maintainer made this decision on December 24, 2026.

- Native system tools use the root MyGo kit. ChairLift and the Firn GUI
  installer stay on MyGo; do not port either to Wails. Their MyGo kit and
  themes are not on a retirement path.
- Frostmail stays on Wails and owns its web parts and desktop shell,
  including the reader protections. It takes the web parts it uses into
  its own repository in delivery item 022, **Frostmail: own the shared web
  parts**, instead of moving its shell onto the suite kit.
- Retire WorkspaceUI from active development, adopting the retirement
  proposed in [ADR-0023](0023-retire-workspaceui.md). Retire the suite kit
  (`suite/`, including `suite/web`) only after delivery item 022 merges.
  Add no new features to either kit, including while the suite waits for 022.

Reopen the toolkit decision if **any** of these happens:

- MyGo has no final 1.0 release by June 30, 2027, or goes 90 days without
  a release.
- One MyGo upgrade changes more than 1,500 lines in total across
  ChairLift, Firn and the root kit.
- An Orca user cannot complete a ChairLift task.
- Wails upgrades break Frostmail's reader protections twice within a year.

When a trigger is met, GTK 4 with libadwaita is the likely alternative
for native system tools to evaluate. A trigger reopens the decision; it
is not approval to port any app.

## Consequences

- Close the unfinished shared-kit rollout and feature work without
  claiming it shipped. Keep the plans, existing code, checks and tags.
- The retained suite code still follows ADR-0015's package layout and
  contracts (decisions 1–3), app-neutral code rules (decision 4), paired
  tag and version rules (decision 5), existing platform behavior and
  gates (decision 6), and import rules (decision 7). In particular, the
  maintainer-approved exception for `suite-windows` and `suite-macos`
  still applies: those jobs run on their native CI hosts, not in Linux
  `make ci`. This decision adds no exception and removes no check.
- Keep the existing Windows behavior and reader protections. ADR-0019's
  decision 4 still requires `suite-windows-live` to pass before a Wails
  bump or a change to the kit's Windows web-view code can merge.
- WorkspaceUI users can keep their pins. Before any later removal,
  recheck production and known downstream consumers, verify pinned versions
  resolve, and give known users advance notice. Removing code or changing
  support commitments requires a separate decision. The suite's other
  pinned consumers are not migrated by this decision.

## Alternatives considered

- **Wails everywhere:** adds web view and packaging costs to native tools
  without sharing an existing web UI there.
- **MyGo everywhere:** would replace working Frostmail reader and composer
  integration without a demonstrated benefit that justifies the port.
- **GTK 4 with libadwaita now:** a candidate for the native tools, but not
  enough evidence to justify switching now.

## References

- Supersedes the shared-kit rollout and retirement plan in
  [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  the native-to-suite migration and MyGo retirement in
  [ADR-0016](0016-the-suite-draws-the-web-looks-palette.md), and the further
  rollout in [ADR-0019](0019-take-windows-from-frostmails-wails-client.md),
  including Frostmail's move and new platform work. Existing suite
  palette and reader contracts are unchanged.
- Resolves [ADR-0023](0023-retire-workspaceui.md); builds on
  [ADR-0022](0022-move-the-kit-to-mygo-1-0s-retained-signals.md).
- Shapes: [MyGo kit design](../design/frostui.md),
  [suite design](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md), [WorkspaceUI design](../design/workspaceui.md),
  [suite plan](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md), [WorkspaceUI plan](../plans/workspaceui.md).
