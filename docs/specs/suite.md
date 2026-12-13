# Spec: The suite module

This contract governs `github.com/frostyard/frostui/suite`, the Go side of
the kit for frostyard's apps on Wails v3
([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)):
its module boundary, imports, exported API, desktop core, bridge, job queue and release tag. Its web half is `suite/web`, pinned by [its own spec](suite-web.md); apps
consume the module through their go.mod ([the design](../design/suite.md)).
The web package's [desktop contract](suite-web.md#desktop) includes a
browser adapter that runs independently of this Go module.

## Interface

### The module

| Item | Value |
| --- | --- |
| Module path | `github.com/frostyard/frostui/suite` |
| Direct requirements | Wails v3.1.0 for the desktop core and bridge. Godbus becomes direct with its first import in suite code. |
| Tags | `suite/vMAJOR.MINOR.PATCH` |
| Targets | The desktop and bridge packages use Wails on Linux with cgo, Windows and macOS. The jobs package is platform-independent. |
| API pin | `suite/api.txt`, including `suite/desktop`, `suite/bridge` and `suite/jobs` |

### Desktop

`desktop.New(Options)` creates the process's Wails application. The app
supplies its ID, display name and description, Wails assets, client-side
decoration choice, optional HTTP(S) development URL and roles. `App()`
returns the Wails application for app-owned services and `Run`. The same ID
identifies the Wails single instance. `OnSecondLaunch` gets Wails' whole
argument list, in order, including the executable name. The app interprets
it.

`Open(role, key, data)` loads the role's page. An omitted `Role.Path`
uses the asset root or the exact development URL. An explicit path is
resolved against that base using same-origin URL reference rules. It may
carry a query and fragment. A nonempty JSON payload sets one `role` query
value and preserves the other query values. Nil and an empty object leave
the resolved URL alone. The role supplies the title, starting dimensions
and minimum dimensions. A singleton role opens once. A role
with `Many` opens a separate window per key, or a fresh window on every
open with an empty key. Reopening an existing window raises it and retains
its original page data. A matching request during creation returns
`ErrWindowOpening`, allowing a Wails creation callback to open a different
instance without waiting on its own creation. When an owner role's window
closes, each open window whose role names that owner in `ClosesWith`
receives a dependent close. An opted-in dependent can refuse and stay open.

`Desktop.WindowContext(window)` returns the lifetime context once Wails
returns the exact window created by `Open`. It returns false for a nil,
foreign, still opening or closed window. `Desktop.AwaitWindowContext(ctx,
window)` lets a stream arriving during native creation wait for that
confirmation. It returns false if the caller, window or app is canceled,
or if the window is unowned. The window creation hook attaches policy
and event handlers before the page runs.

One singleton role can set `KeepSize`. When the app supplies
`WindowStatePath`, the kit reads and writes `width` and `height` there,
using Frostmail's file format. A missing, unreadable or invalid size uses the
role's dimensions. On Windows the file holds size only. On other platforms
the kit also writes `maximised` when true and restores it with the latest
valid unmaximized dimensions. The kit stores no position. Resize and maximize
changes are coalesced, and close flushes them.

On Windows the kit fits the opening size to the primary work area, subject
to the role's minimum size. With `CSD`, Wails keeps the system resize border,
the page draws the right caption buttons, and a right click on the title bar
opens Windows' system menu. WebView2 stores its local files under the app ID
when the system provides a local cache folder.

App code chooses the state path, development URL and WebKit workarounds.
The kit reads no environment variables. On Linux, each enabled workaround
sets its corresponding WebKitGTK setting to `1` before Wails starts, and
each disabled option leaves that setting alone.

On GTK 4 Linux, the app supplies a PNG `Tray.Icon` and optional menu,
count and click callbacks. A configured menu callback can return `nil`
at startup; the kit registers an empty menu so it can be populated later.
`RefreshTray()` reads the menu and puts a positive count in the tray
item's title. On Windows, Wails hosts the configured tray and the kit overlays
the count on the first ready singleton window's taskbar button. The badge stays
with that window until it closes. A count of zero clears the overlay.
A click calls the app, or raises its close-to-tray windows
if no callback was supplied. Closing a role marked `CloseToTray` hides
it only while a desktop host has registered the app's tray item.
Otherwise the close requests an app quit, even with other roles open.
The initiating window sees its original close kind; other participants see
`appQuit`. Hiding keeps the window and its page alive and asks nothing.
A dependent close neither hides the window nor requests an app quit.
Other builds have no native tray support yet.

Only a role with `MayRefuseClose` asks its page. Each request carries an
increasing numeric ID and a kind: `titleBar` for the page's window close
command, `compositor` for a native window close, `dependent` for an owner
closing, `appQuit` for an app quit, or `systemQuit` for a native system
quit. A quit closes no windows until every eligible role
window agrees. A gone window counts as agreed; a timeout counts as a
refusal. `Options.QuitTimeout` bounds each negotiation and defaults to ten
seconds. Go logs a refusal with its reason when supplied.

Linux system quit uses the Inhibit portal's session monitor (version 3+).
See [ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md).

- On Query End, the monitor requests a logout hold (flag 1) with a reason
  naming `Options.Name`. It waits up to 500 ms for a handle and sends
  `QueryEndResponse` within one second of signal receipt. It handles the
  hold and answer independently of `Desktop.mu` and window work. Duplicate
  Query End signals join the pending round. The system vote replaces an
  in-progress app quit. Replies to its old vote IDs are ignored.
- A handle confirms the hold was requested. It gives no assurance that
  the desktop is holding logout. Agreement closes admission to new windows
  under `Desktop.mu` and brings forward the answer if it is still owed.
  The kit releases its holds and quits after completion of the answer's
  write or its permanent failure. A transport failure preserves agreement.
- Refusal or timeout requests a second hold with the reason and its own
  500 ms reply bound. A timely handle releases the first hold. Otherwise
  the first stays until Running, Ending, or monitor teardown. If neither
  request returns a timely handle, the kit logs the unestablished refusal.
- Running, Ending, or monitor teardown retire an owed answer. Teardown
  includes a full signal queue, a lost connection, the session's
  `Closed` signal, a portal owner change, or app end. Retirement precedes
  clearing the round and closing the connection, and prevents that
  answer from completing. On retirement the kit releases its holds and
  ignores late votes. Late or stale handles are closed on arrival while
  the connection is live. An undecided or refused round does not quit.

On Linux with GTK 4 and cgo, suite role windows use a client-side frame
if `CSD` is enabled. Draggable content uses the GTK title-bar double-click
setting and opens the compositor's window menu on a secondary click.
WebKitGTK uses the desktop language list for spelling. Internal desktop
helpers read GTK's decoration layout and the settings portal's accent and
scheme.

On that Linux build, `Role.FileDrop` attaches a GTK file drop target to
that role's view. It refuses local-process drags, ignores entries without
a valid UTF-8 local path and sends a `FileDrop` payload only to the exact
live role window that received the drop. Non-opted-in roles and other
builds receive no native file-drop event.

`Options.LaunchIDs` is an exact, case-sensitive list of desktop entry
filenames including `.desktop`. Empty stems, paths, control characters
and invalid UTF-8 are rejected at startup. The launch service never
accepts a command or a path.

`Options.Scheme` and Go `Desktop.SetScheme` take `light`, `dark` or `""`
to follow the desktop. An invalid override is an error. The kit keeps
the current choice in memory; persistence belongs to the app. A change
notifies all open role windows, and newly opened windows read the same
override. Reset follows Windows' app scheme or the Linux portal's scheme
when known, with the page's system media query as a fallback. Windows supplies
its accent when available. The override does not change the accent.

`desktop.New` registers the `Desktop` page service alongside any app-owned
services. Wails supplies the calling window; the service refuses calls
without an open suite role window, and does not accept a target role or ID
from the page. `TestDesktopMethodNames` checks the Wails names in
`github.com/frostyard/frostui/suite/desktop.pageDesktop` against the
[web adapter](suite-web.md#desktop).

| Named service methods | Behavior |
| --- | --- |
| `Window`, `Chrome` | Run window commands and read chrome for the caller. Window changes, GTK decoration changes, portal appearance changes and Windows scheme changes notify the affected page to refresh its snapshot. |
| `AnswerClose` | Allow or refuse the caller's pending close request, with its ID and an optional refusal reason. Stale, duplicate and other windows' request IDs have no effect. |
| `PopupMenu` | Open a GTK popover in the caller at a viewport point and return its selected ID, or null on dismissal or without native support. Windows returns null so the page can use `DropdownMenu`. |
| `Print` | Return false on Linux and on builds without native print support. The page owns the print fallback. |
| `OpenFile`, `SaveFile` | Show a Wails file chooser attached to the caller. Return the selected path or null on cancellation. |
| `Ask`, `Warn` | On GTK 4 Linux, show a modal question or warning attached to the caller. Return `affirm` only on an explicit affirmative choice; the default and Escape return `cancel`. Other builds return `cancel` until their native dialogs are implemented. |
| `Launch` | On GTK 4 Linux, start the exact allow-listed desktop entry via GIO. A refused ID, missing entry, unavailable native support or launch failure is an error. |
| `SetScheme` | Apply `light` or `dark` to the app's role windows. Pass JSON `null` to reset. Other values are rejected. |
| `Notify` | On GTK 4 Linux, post a notification with an app-chosen notification ID, title and optional plain-text body. `Notifications.AppID` can choose its desktop app ID; without that callback the kit uses `Options.ID`. The native default action calls `Notifications.Click` with both IDs. Unavailable notification support is an error. |

The development URL requires a build without the `production` tag.
`AdditionalCSP` adds an enforced policy alongside the app-source content
security policy (CSP). Both apply to each asset response. `AppRoutes`
mounts handlers at exact paths or subtrees, each with its own CSP. Mark a
route `Untrusted` when it serves content from outside the app.
`desktop.New` permits those routes on Linux with the GTK 4 desktop
backend and refuses them on builds without proven native policy.
The asset server serves an `Untrusted` route only when the requesting
window's current web view has the whole page policy. It takes the window
ID from Wails' `x-wails-window-id` header. Each window starts pending and
returns to pending during a web view replacement. An installation failure
is final for that window and is logged with the platform error. Closing
the window removes its admission state.

- **Installed** serves the route with its own CSP.
- **Pending** returns `503`, `Cache-Control: no-store` and the kit's
  holding page under the kit's CSP. The route handler is never called.
- **Failed**, missing, invalid or unknown window IDs return a bodyless
  `403` with `Cache-Control: no-store`. The route handler is never called.

App files and trusted routes retain their usual behavior. The kit reserves
`/_suite/` for its own handlers. A same-origin request to
`/_suite/admission` returns `installed`, `failed` or `pending` as plain
text with `Cache-Control: no-store`. A pending answer waits for the
requesting window's state to change, for up to ten seconds, without
waiting on the window's thread. Requests with a missing, invalid, or
unknown window ID receive the same bodyless `403`, including when a window
closes during the wait.

The holding page, its script, and admission answers carry only the kit's
CSP: `default-src 'none'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'`.
The app's policies and the route's policy govern their own content.

The holding page asks the same-origin admission address again on
`pending`. On `installed` it replaces its own document once, keeping the
query and dropping any fragment (even a trailing `#`). The retried page
opens at its top. On `failed` it stays blank. A frame can recover itself
if it has no sandbox or has both `allow-scripts` and `allow-same-origin`.
For every other frame, the parent asks for its window's current admission
before setting the frame address. It asks again on `pending`, sets the
address only on `installed`, and leaves the frame empty on `failed` or if
the parent's CSP blocks the request.

Outside development-URL mode, `desktop.New` starts a loopback sink before
window creation. It closes connections without replying or forwarding.
Startup fails if it cannot listen, and the listener closes on shutdown.
Tests can set `Options.SinkObserver` to read each accepted connection
before it closes. The callback receives an `io.Reader` and may run
concurrently for several connections. It should return after reading the
bytes it needs. Shutdown closes any connections still open and waits for
callbacks to return.
The window policy admits the exact app origin and, in development-URL
mode, the configured development origin. It refuses new windows and
allows a completed press to dispatch `http`, `https`, `mailto` and the
schemes named in `OpenSchemes` to the system handler. On GTK 4 Linux,
each view gets the policy hook and its WebKitGTK network session gets the
custom sink proxy, with no hosts excluded, before its first page.
Wails browser-open requests and native new-window requests share the same
short-lived, one-shot press from their originating web view; native
new-window requests never create another view. Native attachment on other
platforms is scheduled in the
[desktop plan](../plans/suite.md#phase-5--linuxs-desktop-large).

### Bridge

The [Desktop service](#desktop) uses named calls for window actions. It
does not pass through the daemon-stream bridge described below.

`bridge.Register(desktop, name, maxLineBytes, dialer)` registers a Wails
stream for an initialized desktop, under an app-chosen name of 1 to 256
bytes. The maximum must be positive and the dialer is required. Register
before opening the page. Wails replaces any handler already registered
under that name for subsequent opens.

`bridge.Dialer` is `func(context.Context, application.Window) (net.Conn, error)`.
The bridge calls it once per page-opened stream, with the owning role
window and a context canceled on window or stream close. A foreign or
windowless stream is refused before dialing. The dialer honors cancellation,
returns a fresh connection on success, and handles daemon selection,
credentials and any greeting. The app owns JSON-RPC and decides when to
open another stream.

Each Wails data frame carries one line's payload. The bridge appends LF
when writing to the daemon and removes just LF when reading from it.
Empty payloads and opaque bytes, including CR, are preserved. The
app's maximum counts payload bytes in both directions, excluding LF.
A page frame containing LF, an overlong line, or a daemon line cut off
before LF ends the stream without forwarding the invalid line. Wails'
own stream limits still apply.

When either endpoint ends or copying fails, the bridge cancels the
context, closes the transport and stream, and waits for both copy loops.
It never reconnects. See [the bridge design](../design/suite.md#the-bridge)
and [P5-S7](../plans/suite.md#phase-5--linuxs-desktop-large).

### Jobs

`jobs.New(options)` makes a serial FIFO queue. `Enqueue` adds values to the
batch already running or creates a new batch. `State.Batch` is in enqueue
order and `BatchDone` counts all terminal results, including cancellation.
`Current` holds the running job ID or zero. When the batch drains, it resets
and `OnIdle` receives the completed batch. `History` keeps the last 200
terminal jobs, oldest first by completion. A running job's `Done` callback
can enqueue work in the same batch before the next job starts.

`CancelAll` drops pending jobs with `context.Canceled`. It cancels the
running job's context unless `Unstoppable` is set, in which case `Stopping`
remains true until that job returns. In both cases, the running job's own
result determines the terminal state. A recovered `Run` panic becomes a
failed job's error. `Progress.Set` reports the fraction and status and
`Progress.Log` appends leveled lines under the job's source. Late reports
are ignored. The console keeps the newest `LineLimit` lines (1000 by
default). `ClearConsole` removes them and leaves line IDs increasing.

The queue serializes state changes and delivers events in sequence order.
`Snapshot`, each event and each idle callback get independent state copies.
`Emitter`, `Done` and `OnIdle` run outside the queue lock. The Wails adapter
in [rule 2](#rules) publishes under `jobs.EventName` (`suite:jobs`). The app
supplies a page binding that returns `Queue.Snapshot()`. The snapshot's
sequence includes all earlier updates. Subsequent events advance it by one.
An event replaces state, appends lines or clears the console. The
[web source](suite-web.md#jobs) uses the same format.

### The imports

Every file of the module, subpackages and tests included, imports only the
standard library, the suite's own packages, Wails v3
(`github.com/wailsapp/wails/v3/...`) and godbus (`github.com/godbus/dbus/v5`,
for the desktop's portals on Linux). Never MyGo, NSGo, the root module or
`workspaceui`, and none imports the suite. A module that only shares a
prefix, such as `github.com/frostyard/frostui/suite-extras`, is another.

### The release tag

| Item | Value |
| --- | --- |
| Tag name | `suite/vX.Y.Z`, annotated, for both halves of `suite/` |
| First tag | named explicitly: `make bump-suite VERSION=suite/v0.8.0` |
| Later tags | `svu next --config .svu-suite.yml` (svu v3), over the `suite/v*` tags and the commits under `suite/` only |
| Version parity | the tag's version equals `suite/web/package.json`'s top-level `version` and the version of `suite/web/CHANGELOG.md`'s first release heading |
| Who tags | the maintainer; agents never run `make bump-suite`, create a tag or push a tag |
| Root and NSGo series | unchanged: `v*` (make bump) and `workspaceui/v*` (make bump-workspaceui) |

`make bump-suite` refuses unless every one of these holds, in this order:

1. `git status --porcelain` succeeded and is empty.
2. `HEAD` equals `origin/main`.
3. `VERSION` is canonical `suite/vMAJOR.MINOR.PATCH`, equals `package.json`'s
   version and the first release heading of `CHANGELOG.md`, and no tag of
   that name exists. Without `VERSION`, a `suite/v*` tag must exist and svu
   names the next version.
4. `make suite-check` passes.

It then rereads the tree, `HEAD` and `origin/main` and refuses if any moved,
so the annotated tag names the commit that was validated; only then does it
push. Freshness is the local `origin/main` ref as last fetched: the script
never fetches, and the maintainer refreshes it first. The manifest is read
with a JSON parser, not a text pattern.

## Rules

1. Every file of the module, subpackages and tests included, imports only
   the standard library, Wails v3, godbus and its own packages
   (`TestKitImportsOnlyWailsAndGodbus`). The walk skips `testdata`, `vendor`,
   a nested module and `node_modules`, and reads a build-tagged file.
2. `suite/jobs` takes the app's `app.Event.Emit` callback through
   `jobs.WailsEmitter`. The callback has the Wails v3 method signature
   `func(string, ...any) bool`. Pass the job event as one data argument
   so the page receives the payload directly. Wails returns true when
   a hook cancels the event. `TestModuleRequiresOnlyWailsAndGodbus` checks
   the suite module's two direct requirements. Godbus reads the Linux
   appearance portal. Dependencies marked indirect by `go mod tidy` are accounted
   for separately. Imports in the nested gallery module count only toward
   the gallery's own manifest.
3. `suite/api.txt` pins every export in every package, one declaration per
   line, sorted, each qualified by its package's path from the module root
   (`suite`, `suite/desktop`), so 2 packages cannot collide; test
   declarations are not pinned (`TestSuiteExportedAPIIsUnchanged`). An added
   line is a minor version; a removed or changed line needs a major version,
   or a minor one while the module is v0, with this spec updated in the same
   change. Rewrite the file only with
   `cd suite && go test -run TestSuiteExportedAPIIsUnchanged -update`.
4. `suite/web/package.json`'s top-level version and the whole first word of
   `suite/web/CHANGELOG.md`'s first `##` heading are equal and canonical
   `MAJOR.MINOR.PATCH` (`TestSuiteVersionParity`). A prerelease such as
   `0.8.0-rc.1`, a partial version or a plain heading is refused; an older
   release below it is never taken in its place.
5. `make bump-suite` refuses a tree that is dirty or whose `git status`
   failed, a `HEAD` that is not `origin/main`, a version that differs from
   `package.json` or the changelog or is not canonical, a missing first
   `VERSION` while no `suite/v*` tag exists, and a failing `make suite-check`.
   A failed check reaches neither `git tag -a` nor `git push`, and the tag
   takes the validated commit (`TestBumpSuiteRefusesToTag`,
   `TestBumpSuiteTagsAndPushesAfterChecks`,
   `TestBumpSuiteDerivesTheNextVersion`).
6. `make suite-check` runs `suite-web-check`, then tidy, vet, the pinned
   lint and `CGO_ENABLED=1 go test -race ./...` in both `SUITE_MODULES`
   modules (`suite` and `suite/gallery`). It also runs the desktop race
   tests with the `production` tag. `make suite-cross` vets both modules for
   windows/amd64 and windows/arm64. The `suite` job runs both checks. The
   `suite-live` job runs `make suite-live` for the real-window gallery.
   `make suite-ci` runs all three suite targets locally. The explicit
   `CGO_ENABLED=1` beats the Makefile's file-wide 0, which makes `-race`
   exit before testing (`TestSuiteRaceTestForcesCGO`).
7. `make ci` has no recipe and directly lists `ci-legacy`, `suite-check`,
   `suite-cross` and `suite-live` so Core's B12 coverage check can match
   each prerequisite to a workflow step (`TestMakeCIRuleHasNoRecipe`).
   Each prerequisite runs once in its owning CI job
   (`TestCIJobsRunEveryMakeCIPart`). Both local aggregates serialize their
   prerequisites, including the two targets that share the frozen
   `suite/web` install.
8. The root's `CGO_ENABLED=0`, js/wasm and cross-build loops and
   `TestCrossTargetsAreListedEverywhere` keep their modules: `suite` is not
   in `MODULES` or `CROSS_TARGETS`.
9. CI's `suite-windows` and `suite-macos` jobs run the
   [native gallery gate](../../suite/gallery/README.md#native-builds-and-tests).
   It reads `SUITE_MODULES` from the Makefile, vets and tests each module,
   and checks for a production Wails executable and Vite bundle built with
   frozen installs. Windows uses `CGO_ENABLED=0`. macOS uses
   `CGO_ENABLED=1`. The jobs use SHA-pinned actions, `permissions: {}`
   and `persist-credentials: false`. They are the platform exception
   outside `make ci`
   ([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
   decision 6). Only Linux's real-window gate exercises page policy in a
   web view.

## References

- Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
- Context: [design/suite.md](../design/suite.md)
- Plan: [the suite kit](../plans/suite.md), P1-S2
- The web half: [the suite web package](suite-web.md)
