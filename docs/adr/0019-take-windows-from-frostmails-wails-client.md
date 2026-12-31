# 0019 — Take Windows from Frostmail's Wails client, before Frostmail moves onto the kit

- **Status:** Superseded by [0025](0025-target-linux-desktops-and-browsers.md)
- **Date:** 2026-12-04

## Context

- **The kit's plan put Windows last.** Its Phase 6 started with a spike
  to find which Wails APIs hold the page policy on WebView2 and WKWebView
  ([ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  decision 6). Frostmail's client moved onto the kit before that (Phase 5),
  on a tag that refuses app routes for untrusted content on any platform
  but Linux.
- **Frostmail went first on Windows.** Its plan 0022 made the Wails client
  its Windows desktop app, and was done or closed in all 6 phases on
  2026-12-04
  ([frostmail plan 0022](https://github.com/frostyard/frostmail/blob/main/docs/plans/0022-the-wails-client-on-windows.md)).
  The kit's planner had agreed on 2026-12-03 that the kit takes its code.
  - **The policy has no Wails API.** The client reads a window's web view
    out of Wails' window by reflection, 3 field names and only a read, and
    sets the policy with WebView2's COM calls from pure Go
    ([frostmail ADR-0070](https://github.com/frostyard/frostmail/blob/main/docs/adr/0070-read-the-web-view-out-of-wails-window-on-windows.md)).
    On WebView2 the policy has one more part: a request that is not the
    app's own is answered in the app, since WebView2 sends a refused
    navigation's request.
  - **Its evidence is from a real WebView2 window:** plan 0022's Phase 1
    record and Phase 2 proof, and CI's job "Windows app (native window)",
    which runs the live tests in a WebView2 window on a hosted runner.
  - **The code is in `*_windows.go` files that export nothing:**
    `native_windows.go`, `desktop_windows.go` and `badge.go`.
  - **The owner's choices** (2026-12-04): `window.json` stays size only on
    Windows, and menus at a point stay the page's own there. Plan 0022's
    Phase 3 also cut a text field's menu to editing and spelling.
- **The plan's order would break Frostmail on Windows.** Once Frostmail's
  client builds on `desktop.New`, a Linux-only tag refuses its mail on
  Windows, where it ships today.

## Decision

1. **The kit's Windows column is taken from Frostmail's client,** with its
   tests, in its own `*_windows.go` files that export nothing. The kit
   reads the web view the way frostmail ADR-0070 does, and adopts its
   rules: the read is 3 names and only a read, a Wails that keeps the web
   view elsewhere is an error that names the field, and the read goes
   when Wails gives a supported way.
2. **Frostmail's evidence replaces the spike for WebView2.** The kit shows
   its own code in a real WebView2 window, in a CI job that opens one, as
   frostmail's does. The 5 rules of the page policy
   ([ADR-0018](0018-give-every-web-view-a-proxy-that-sends-nothing-on.md))
   pass there before Windows' refusal lifts.
3. **Windows comes before Frostmail's move.** The kit tags Windows first,
   and Frostmail's client moves onto that tag, so it never builds on a
   kit that refuses its mail on a platform it ships on.
4. **A Wails bump, or a change of the kit's Windows web view code, merges
   only with the Windows live job green.**
5. **macOS keeps the spike,** in a phase that starts after the Windows
   tag and runs beside Frostmail's move, which it does not wait for.
6. **Frostmail's choices hold in the kit:** the window state is size only
   on Windows, a menu at a point is the page's (`DropdownMenu`), and a
   text field's menu holds editing and spelling alone.

This amends ADR-0015's decision 6 for Windows: there, Windows used
Wails' own options first and began with finding out.

## Consequences

- Frostmail's client moves onto the kit later, after the Windows tag, by
  6 steps of the kit's.
- The kit depends on a field layout that Wails does not promise. A Wails
  bump can break it, and the live job catches that before the merge.
- The kit carries Frostmail's Windows tests. Frostmail keeps its own live
  tests, and takes the kit's code in place of its own when it moves
  (frostmail#533).
- The kit's Windows column stops using Wails' context menus for a menu at
  a point, which the design's platform table said.

## Alternatives considered

- **Frostmail keeps its own Windows code until the kit's Windows phase:**
  `desktop.New` would need a hook for an app's own platform policy, which
  adds an export that no other app needs, and 2 Windows paths for a while.
- **Frostmail waits for Windows and macOS:** the longest wait, for a
  platform Frostmail does not ship on.
- **A spike of the kit's own on WebView2:** it repeats a proof that
  Frostmail made in a real window, on the code the kit takes.

## References

- [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  decision 6
- [ADR-0018](0018-give-every-web-view-a-proxy-that-sends-nothing-on.md)
- [Design: desktop integration](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration)
- [Plan: the suite kit](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md), Phases 6 and 7
- [frostmail plan 0022](https://github.com/frostyard/frostmail/blob/main/docs/plans/0022-the-wails-client-on-windows.md),
  [frostmail ADR-0070](https://github.com/frostyard/frostmail/blob/main/docs/adr/0070-read-the-web-view-out-of-wails-window-on-windows.md),
  [frostmail#533](https://github.com/frostyard/frostmail/issues/533)
