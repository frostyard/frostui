# 0018 — Give every web view a proxy that sends nothing on

- **Status:** Superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-04

## Context

- **The kit's page policy has 4 rules** today
  ([ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  decision 6; [design](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration)): the CSP,
  navigation on the app's origin, refused new windows, and the opener's
  check after a press. Frostmail's Wails client held the same 4 when the
  kit's plan was written, and the plan moves its policy into the kit
  (Phase 5).
- **A web view connects before any of the 4 is asked.** Frostmail's
  observer, run on 2026-12-03 on WebKitGTK 2.54.0 and WebView2
  158.0.4370.45, recorded these
  ([frostmail ADR-0071](https://github.com/frostyard/frostmail/blob/main/docs/adr/0071-give-every-web-view-a-proxy-that-sends-nothing-on.md)):
  - a press on a link opened a connection to the link's host, on both
    engines, while the navigation policy refused the navigation and the
    opener got the link. On WebView2 the button's going down was enough;
  - a `preconnect` hint opened a connection with no press, on both
    engines, with the CSP on. `prerender` did the same on WebView2;
  - WebView2's runtime asked for a name of its own
    (`config.edge.skype.com`).

  A connection carries no request for a handler to refuse. It tells the
  host the user's address and the time, and for `https` the host's name.
- **Each engine takes a proxy for every address.** WebKitGTK takes it on a
  web view's network session, and WebView2 from its browser arguments,
  with `<-loopback>` in the bypass list for loopback addresses. With a
  proxy that closes every connection, the observer's canary got none, and
  the app's own pages loaded.
- **Frostmail decided to give every web view such a proxy** (its ADR-0071,
  Accepted 2026-12-03), in `sink.go`, which the kit's Phase 5 moves.

## Decision

1. **Every web view of a kit app has the sink as its proxy, for every
   address, loopback included.** The sink is a listener of the app's own
   at a loopback port the system picks. It closes each connection and
   sends nothing on.
2. **The platform's native side sets it before a window's first page:**
   - Linux: on the web view's network session (WebKitGTK's custom proxy
     mode, no host left out);
   - Windows: in WebView2's browser arguments (`--proxy-server`, and
     `--proxy-bypass-list=<-loopback>`);
   - macOS: its native side finds WKWebView's way before the platform's
     refusal lifts.
3. **`desktop.New` opens the sink before any window, and returns an error
   when it cannot.** With the development URL set, it opens none, since
   the pages then come from the developer's server.
4. **The sink is the page policy's fifth rule.** An app adds to the policy
   and never removes from it, so no option takes a web view off the sink
   or names a host it lets through. A platform's fail-closed refusal
   (ADR-0015, decision 6) lifts only when all 5 rules are shown in a real
   web view of that platform with the shipped code.
5. **The live tests observe it.** `desktop.New` takes the observer that a
   test gives the sink, which records what each connection asked before
   it closes it.

This adds a rule to ADR-0015's decision 6, which listed 4.

## Consequences

- A link's host hears from the user's browser alone, after the opener's
  check, when the press is whole. A page's hint reaches nobody.
- No page of a kit app can load from the network. A feature that wants an
  address loaded goes through the app's Go side or its daemon.
- A loopback port is open while the app runs. Any program of the machine
  can connect to it, and gets the connection closed.
- Each platform's policy proof grows by a live test: a link's press and a
  `preconnect` hint give a canary no connection, and the sink's observer
  sees the request instead.
- What WebView2's runtime does without its own name's answer is not
  known. In frostmail's runs its pages loaded and its tests passed.
- **Not shown by any run** (frostmail ADR-0071): a name's lookup with no
  connection, anything that is not TCP, the app inside a Flatpak, an
  engine whose proxy is set by an administrator's policy, and other
  engine versions.

## Alternatives considered

- **Keep the 4 rules:** a link's press and a page's hint still reach the
  host, which the kit's apps promise not to let happen for untrusted
  content.
- **Strip hints from pages:** it covers a sanitizer's fault for hints, and
  not a link's press.
- **Leave the sink to each app:** an app that forgets it ships web views
  that reach the network, and the kit's fail-closed refusal would lift
  for a policy that does not hold.

## References

- [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  decision 6
- [ADR-0019](0019-take-windows-from-frostmails-wails-client.md)
- [Design: desktop integration](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration)
- [Plan: the suite kit](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md), steps P5-S2 and P5-S3b
- [frostmail ADR-0071](https://github.com/frostyard/frostmail/blob/main/docs/adr/0071-give-every-web-view-a-proxy-that-sends-nothing-on.md)
