# 0020 — Hear Linux's quit from the system through the session portal

- **Status:** Superseded by [0027](0027-remove-the-retired-suite-kit.md)
- **Date:** 2026-12-07

## Context

- **The suite asks before it quits.** A quit asks every window that may
  refuse and closes none until all have agreed. Each request carries its
  kind, and one kind is a quit from the system
  ([design: the quit and close rules](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration)).
  The wizard refuses while a step that cannot stop runs.
- **Wails gives Linux no session-end source.** Wails v3.0.0 calls its
  `ShouldQuit` callback from the Linux app-destroy path. The callback carries
  no source, and the Linux app setup exposes no session-end query. The
  Frostmail client the kit came from
  ([ADR-0019](0019-take-windows-from-frostmails-wails-client.md)) has no
  Linux session-end handler.
- **The desktop portal has a session monitor.**
  `org.freedesktop.portal.Inhibit` version 3 tells a monitoring app when the
  session state changes: 1 is Running, 2 is Query End, and 3 is Ending. At
  Query End the app must call `QueryEndResponse` within 1 second. To keep
  the session from going on to Ending, it calls `Inhibit` with flag 1
  (logout) first. `Inhibit` takes the user-visible reason when it is
  called, and the interface has no method that changes it later.
- **The portal proves no hold.** `Inhibit` returns a request handle. A
  backend may reply before its desktop has the inhibition: GNOME's backend
  (xdg-desktop-portal-gtk 1.15.3) completes the method before its own
  inhibition callback returns. A reply means "requested", not "held".
- The suite already talks to the desktop's portals through godbus
  ([ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md)).

## Decision

On Linux, `suite/desktop` hears a quit from the system from the session
portal, and holds logout as far as the portal allows.

1. **The monitor.** At startup the kit creates a session monitor on
   `org.freedesktop.portal.Inhibit`. It accepts `StateChanged` only from
   the portal's bus name and only for its own session handle. With no
   portal, a version below 3 or a failed monitor, the kit has no route for
   a quit from the system, and the session ends the app as it would
   without the kit.
2. **Query End.** When the state becomes Query End, the kit does 3 things
   at once:
   - it asks every window that may refuse, with the kind system quit;
   - it requests a first hold, `Inhibit` with flag 1 and a reason that
     names the app (`Options.Name`) and says it is checking its windows;
   - it waits for that request's reply for at most 500 ms, and then
     calls `QueryEndResponse`, always within 1 second of the signal.

   A Query End that arrives while one is in progress joins it.

   The monitor times the answer from the signal's receipt. The answer and
   the first hold wait on no window work and on no lock that window or
   file work can hold, such as the app's window lock: the monitor keeps
   its round in its own state, and the windows are asked apart from it.
   Window work may wait on the monitor's state, never the reverse.
3. **Requested, never proven.** A hold whose request replied with a handle
   is *requested*. A hold whose request failed, or did not reply in time, is
   *not established*. The kit claims no more than that, and nothing
   depends on a hold being in force.
4. **Agreement.** If every asked window agrees, the kit closes its hold
   requests and quits the app. Agreement is latched together with window
   admission, and a transport failure does not undo it. It does not
   cancel the answer the round still owes: if it comes before the answer,
   the kit answers at once, and closes its holds and quits only after
   that answer has been sent or has failed for good within its deadline.
5. **Refusal.** A refusal, or a window that does not answer within the
   app's timeout, keeps the app open. The refusing window's reason goes to
   the desktop as a second hold: a new `Inhibit` with that reason, with its
   own 500 ms bound. The handoff is best effort, even when the second
   request returns a handle:
   - the kit closes the first request only after the second has returned a
     handle within its bound;
   - if the second fails or does not reply in time, the kit keeps the first
     request until the session returns to Running or ends;
   - if neither hold is established, the session may end anyway: the kit
     logs that the refusal could not hold logout, and Ending ends the app.
6. **End of a round.** A Query End round ends when every asked window has
   agreed, when the state returns to Running, when it becomes Ending, or
   when the monitor ends.
   - On agreement the kit closes its hold requests and quits the app,
     after the round's answer as decision 4 says. On a return to Running
     it closes every hold request it made.
   - Only Running, Ending or the monitor's end retire a round whose answer
     is still owed. The monitor ends on a full queue of incoming signals, a
     lost connection, its session's `Closed`, a change of the portal's
     owner or the app's end, and each of these retires the owed answer
     before the connection closes. Agreement never retires it (decision 4);
     a retirement by the monitor's end counts as the answer having failed
     for good. A retired round never completes an answer, so no answer
     reaches a later round.
   - A hold request that replies after its round has ended, or after its
     own bound, is closed as soon as its handle arrives, so no request
     outlives the logout it was made for.
   - A window's answer that arrives after its round has ended is ignored,
     as an answer to an old ID is.
7. **No other source.** Wails' `ShouldQuit` belongs to the app-quit path,
   never to a quit from the system.

## Consequences

- A wizard that runs a step that cannot stop can hold a logout on GNOME
  and KDE, inside Flatpak or not, with its own reason shown by the desktop.
- The hold is best effort. A backend that replies before it holds, a slow
  portal or a desktop without a monitor can let the session end during a
  refusal. The kit logs this case and promises nothing more.
- A refusal's own reason may not reach the desktop: when its request
  fails, the first reason stays in place until Running.
- For a moment the desktop shows the kit's first reason, the app checking
  its windows, before a refusal's own reason replaces it.
- A shutdown started outside the session, such as `systemctl poweroff`,
  sends no Query End, and the app is ended as any process is.
- The kit gains a D-Bus path that can hold the user's logout. Its file is
  an L2 (`auth:`) risk path, and its tests run against a fake bus with an
  injected clock. The answer's timing is also tested with the window lock
  really held, since an injected clock alone cannot show a wait on a lock.
- macOS and Windows need their own source of a quit from the system. Their
  phases decide it; this decision covers Linux only.

## Alternatives considered

- **logind's `PrepareForShutdown` and `Inhibit`:** covers shutdown and
  sleep, not logout, and needs the system bus.
- **GNOME's `SessionManager` client API:** GNOME-only, and a client must
  register with the session.
- **GTK's `register-session` and `query-end`:** needs the property set in
  the app's GTK setup before startup, which Wails does not expose.
- **A change to Wails:** needs a fork or an upstream change for a source
  the portal already gives.
- **No system kind on Linux:** the wizard could not hold a logout while a
  step that cannot stop runs.

## References

- Shapes: [design/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/design/suite.md#desktop-integration),
  [specs/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/specs/suite.md#desktop) (in step P5-S6b2's PR),
  [plans/suite.md](https://github.com/frostyard/frostui/blob/3c30379795970083c961e773e088604c48fff877/docs/plans/suite.md#phase-5--linuxs-desktop-large) (P5-S6b1a, P5-S6b1b, P5-S6b2)
- Builds on: [ADR-0015](0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0012](0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)
- Portal interface: [org.freedesktop.portal.Inhibit](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Inhibit.html)
