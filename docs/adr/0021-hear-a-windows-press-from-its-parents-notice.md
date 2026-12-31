# 0021 — Hear a Windows press from the notice its web view's parent gets

- **Status:** Superseded by [0025](0025-target-linux-desktops-and-browsers.md)
- **Date:** 2026-12-09

## Context

- **A link opens only after a user's own press.** Wails' `Browser.OpenURL`
  reaches the kit's browser dispatch, which opens the link only when the
  window that asks holds a one-shot press, at most 500 ms old
  (`consumePress` in `suite/desktop/browser.go`). Only Linux writes one:
  `browser_input` in `native_linux.c` stores it on the primary button's
  release, and only when the pointer moved less than GTK's drag threshold
  between press and release. A keyboard activation stores none.
- **WebView2 gives the app no press of its own.** It reports a user's own
  press only on a new-window request (`IsUserInitiated`), not on a Wails
  runtime call. In windowed hosting, the web view's input window belongs
  to WebView2's browser process, so the app's thread gets none of its mouse
  messages ([plan P6-S3a](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md#phase-6--windows-from-frostmails-client-medium)).
- **The plan probed one candidate** (Brian, 2026-12-08): the notice
  Windows sends a parent window when a mouse button goes down over a child
  window (`WM_PARENTNOTIFY`), which Wails' `WndProcInterceptor` can read.
  `TestWhatTheWindowHearsOfAPress`, in a real WebView2 window with real
  system input (`SendInput`), whose page saw every input as trusted, got
  the same result in 2 hosted runs
  ([frostui#265](https://github.com/frostyard/frostui/pull/265), jobs
  148044401584 and 148048526481):

  | Input | Notice to the window | Point inside the web view | Release told |
  | --- | --- | --- | --- |
  | Primary click | `WM_LBUTTONDOWN` | yes | no |
  | Primary drag past the system's drag distance | `WM_LBUTTONDOWN` | yes | no |
  | Secondary click | `WM_RBUTTONDOWN` | yes | no |
  | Enter on the focused button | none | none | none |

- **What the notice cannot tell.** It comes at the button's going down,
  never at its release, so the kit cannot see a drag end, and it names no
  element. A page's script cannot make one: it comes from the system's
  input.

## Decision

On Windows, `suite/desktop` takes a primary button's going down in a web
view as the press that Wails' `Browser.OpenURL` needs, with a drag check
when the page asks.

1. **The source.** The kit sets Wails' `WndProcInterceptor` in its own
   application options, and returns "not handled" for every message it is given (Wails
   handles its own invoke-callback message before the interceptor), so
   Wails' handling is unchanged. On `WM_PARENTNOTIFY` whose event is
   `WM_LBUTTONDOWN`, with its point inside the client rectangle of a window
   the kit knows (found by its native handle), the kit stores that window's
   press: the time, and the point in screen coordinates. A later primary
   going down replaces it. Every other event stores nothing and changes
   nothing: a secondary, middle or extra button, a pointer notice, a point
   outside, a window the kit does not know.
2. **One grant for both paths.** The stored press is the one `consumePress`
   reads on every platform: it serves at most 1 call, within 500 ms of the
   time stored, and is spent whether or not it opened. WebView2's
   new-window request opens only with both `IsUserInitiated` and an unspent
   press, and takes it. This tightens P6-S3, where `IsUserInitiated` alone
   opened, and it is the Linux rule, where a native new-window request
   shares the press. Whichever of the runtime call and the new-window
   request comes first spends the press and the other finds none, so 1
   click opens at most 1 thing, in either order. A gesture that only
   WebView2 sees, such as Enter on a `target=_blank` link, creates no press.
   With no unspent press in its window it opens nothing, as on Linux; with an
   unspent mouse press under 500 ms old in the same window it takes that
   press and can open, since the kit cannot tell what triggered the
   request.
3. **The drag check.** The notice comes at the going down, so the kit checks
   when the page asks: it reads the cursor's position then and refuses when
   it is outside the system's drag rectangle (`SM_CXDRAG`, `SM_CYDRAG`)
   around the stored point. The press is spent when it refuses. This is a
   sample at the call, not the release's position, and it differs from
   Linux's check of the release in both directions: a hand that left the
   rectangle between the release and the call is refused, and a pointer
   that left it and came back before the call opens. The kit makes no
   promise about where the release was. A stricter rule needs a release
   signal; P6-S3a found none, and a revision would need a probe that shows
   one.
4. **What clears it.** A navigation starting in the window, and a web
   view's replacement after the browser process fails, clear the press, as
   a page load does on Linux.
5. **What makes no press, and what opens nothing.** A keyboard makes no
   press (Enter gives no notice, and Linux's source is the primary button
   alone, so the 2 platforms agree). The kit cannot tell what triggered a
   call, so an unspent mouse press under 500 ms old can still be taken by a
   call that a key triggered. Touch and pen are not covered: P6-S3a probed
   the mouse and Enter only, and this decision promises nothing for them. A
   press that WebView2 reports as `WM_LBUTTONDOWN` counts as a primary
   press, and any other notice stores nothing. A call opens nothing with no
   press, after a spent press, with a press older than 500 ms (Windows
   counts from the going down; Linux counts from the release), or with the
   cursor outside the drag rectangle. The dispatch answers as it does for a
   call with no press on Linux.
6. **The runtime can change it.** The notice is WebView2's own behavior,
   and the runtime updates itself. `TestWhatTheWindowHearsOfAPress` stays in
   `suite-windows-live`, a required check, and pins the 4 results above, so
   a runtime that stops sending the notice fails the check, and meanwhile
   links open nothing: it fails closed.

## Consequences

- Wails' `Browser.OpenURL` opens a link on Windows after a real click, as
  on Linux, and a link in a page that uses it works with no code of the
  app's own.
- A page can ask to open a link at the going down, before its release,
  since that is when the press is stored. A user still made the press, the
  opener's allow-list still runs, and the drag check holds when the page
  asks late. The kit does not wait for a release to answer.
- A very slow click (more than 500 ms between going down and the page's
  call) opens nothing, and the user clicks again. A fast hand that moves
  past the drag rectangle between the release and the page's call also
  opens nothing.
- The interceptor is app-wide and sees the messages Wails passes it for the
  app's windows. The kit reads only `WM_PARENTNOTIFY`, stores a time and a point, and
  never logs or sends them. Its file is an L2 (`auth:`) risk path, as the
  other Windows files that decide policy.
- Touch and pen need their own probe before the spec promises anything for
  them. The plan lists it under Later.
- A native-only new-window gesture that opened under P6-S3 (Enter on a
  `target=_blank` link) opens nothing once P6-S3c merges, unless an unspent
  mouse press under 500 ms old is in its window.
- A Wails that changes the interceptor's contract needs this decision
  revisited. The kit's bump of Wails already runs the Windows live job.

## Alternatives considered

- **No press on Windows (P6-S3 as written).** `Browser.OpenURL` opens
  nothing there, and a link opens only through WebView2's new-window
  request. Safe, but a link that an app opens by its own call never opens.
  This stays the state until the press source merges.
- **`IsUserInitiated` alone.** It exists only on a new-window request, not
  on a Wails runtime call.
- **The page reports its own press.** The page is the untrusted party, and
  could report one it never had.
- **A low-level mouse hook (`WH_MOUSE_LL`).** It would hear the release and
  the position, but also every mouse input of every program on the
  machine. Too much to hear for 1 window's press.
- **Reading the button's state when the page asks.** It would catch a
  press still held, but a page that opens a link at the going down is the
  same user press as in a browser, which treats a mouse going down as an
  activation. The state does not tell a drag, and the position does.
- **Subclassing WebView2's input window.** It belongs to WebView2's
  browser process, so the app's thread gets none of its messages.

## References

- Shapes: [design/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration),
  [specs/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/specs/suite.md#desktop) (in step P6-S3c's PR),
  [plans/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md#phase-6--windows-from-frostmails-client-medium) (P6-S3a, P6-S3c)
- Builds on: [ADR-0008](0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md),
  [ADR-0018](0018-give-every-web-view-a-proxy-that-sends-nothing-on.md),
  [ADR-0019](0019-take-windows-from-frostmails-wails-client.md)
