# Suite Controls Gallery

This is the Wails gallery from the [suite plan](../../docs/plans/suite.md#phase-2--the-ground-for-the-controls-medium)
and [gate map](../../docs/design/suite.md#versions-and-gates).
It is a separate Go module without releases. The Go replacement points to
the suite checkout, and the web package links to `../../web`. Wails is pinned
to v3.0.0, the version used by the Frostmail reference below.

Run `make suite-live` from the repository root. Use the repository's mise
toolchain, a C compiler and pkg-config. On Ubuntu 26.04, install
`libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev xvfb xauth dbus openbox
xdotool x11-utils imagemagick fonts-dejavu-core`. Both web installs are frozen.
The gate builds with Wails' `production` tag, local Inter fonts, software
rendering, X11, and a fixed 800 × 380 viewport at scale 1. The real Tab and
pointer input are sent in the isolated display.

The first page script arms a `securitypolicyviolation` listener. The verifier
requires that acknowledgement, a ready layout after fonts and paint, and
settled keyboard focus and hover. Before sending input, it uses `xprop`
to wait for Openbox to publish a valid supporting window and advertise
`_NET_ACTIVE_WINDOW`. The wait uses the same `SUITE_LIVE_TIMEOUT` as the
other live steps. It verifies both states in the captured
X11 pixels before keeping a PNG. After the capture it asks the page to
confirm that the state is still settled and that no policy violations have
arrived. In the form view (F10), the gate opens the Select, highlights and
chooses the next option, dismisses with Escape, then removes the open
Select and checks focus on the fallback button. It restores the trigger
and captures the form examples with visible keyboard focus. The dialog
view checks that empty portal targets claim no flex or grid space, then
uses trusted keys to open the modal and wrap focus. The backdrop blocks
a real click on the underlying action and Escape restores the trigger.
The edge examples check the Sheet and Drawer at their settled edges.
Trusted keys move into each panel and restore its trigger. A real
outside press dismisses the Sheet and a downward drag dismisses the Drawer.
The confirmation view uses trusted keys to choose the default Cancel
with Enter and Escape, select the action deliberately, verify the busy
and error states, and cancel the queued request after it takes focus.
The browser menu view checks dropdown alignment, arrow navigation and
typeahead, right-click placement, the Shift+F10 path, and restored focus
after selection or Escape. The tooltip view checks its anchor and description,
Escape with retained focus, hover, and focus transfer when its trigger is removed.
Timeouts name the missing event and print the native logs.
On a regular run the temporary build, display and captures are cleaned up.

## Policy runs

Each run captures the gallery with an explicit `data-theme` of light or dark.
All gallery resources are local.

- **Frostmail** uses the [pinned Wails app CSP](https://github.com/frostyard/frostmail/blob/b879f28d02e993ff0e543dbfe915e10cfe128c06/cmd/frostmail-wails/assets.go).
  It is enforced over Wails' `wails://localhost/` asset server. There are no
  mail parts. The Xvfb, D-Bus and software-rendering settings follow
  [Frostmail's live gate](https://github.com/frostyard/frostmail/blob/b879f28d02e993ff0e543dbfe915e10cfe128c06/scripts/wails-live.sh).
- **Lodge** uses the [pinned AppPolicy](https://github.com/frostyard/lodge/blob/3b14dd0cf2a1303ac91988cb51908ad375d8a69e/internal/gateway/headers.go)
  in a same-origin iframe from a listener bound to `127.0.0.1`. The
  gallery ID is `gallery`, so the app is under `/app/gallery/` and
  scripts and styles are served under its `assets/` directory. Both
  `content` and `remoteImages` are false. The policy includes Lodge's
  local WebSocket source, but the gallery makes no socket connection.

To reproduce the failure proofs, run
`SUITE_LIVE_POLICY=lodge SUITE_LIVE_PROBE=csp make suite-live` to try a
benign prohibited inline script, or
`SUITE_LIVE_POLICY=lodge SUITE_LIVE_PROBE=not-ready SUITE_LIVE_TIMEOUT=3 make suite-live`
to withhold readiness. Use `frostmail` for the other policy.

## Pictures

The kept Button files are `pictures/linux/{frostmail,lodge}-{light,dark}.png`.
The same runs keep the form view with a `-forms.png` suffix and its
open Select with a `-select-open.png` suffix. The modal scene has
`-dialog-closed.png` and `-dialog-open.png` captures. The edge examples
keep `-edge-surfaces.png`, `-sheet-open.png` and `-drawer-open.png`.
The confirmation sequence keeps `-confirm-open.png`, `-confirm-busy.png`
and `-confirm-error.png`. The browser menu captures use `-menus-closed.png`,
`-dropdown-menu.png` and `-context-menu.png`. The tooltip uses
`-tooltip-closed.png` and `-tooltip-open.png`.
Refresh them deliberately with
`SUITE_LIVE_PICTURES="$PWD/suite/gallery/pictures/linux" make suite-live`.
Capture twice to separate a style change from a display-stack change.
## Native builds and tests

The Windows and macOS CI jobs run `bash suite/gallery/native.sh "$RUNNER_TEMP"`
from the repository root with the repository's Go and Node pins plus
Corepack. Windows runs the script in Git Bash with `CGO_ENABLED=0`. macOS
uses `CGO_ENABLED=1` and the Xcode Command Line Tools. For a local run on
either platform, set the same cgo value and pass a writable output directory.

The script vets and tests every module in `SUITE_MODULES`. It runs both
frozen pnpm installs and Vite's production build, then compiles the gallery
with `go build -tags production`. It checks the executable (`gallery.exe`
on Windows, `gallery` on macOS) and the Vite HTML, JavaScript and CSS in a
fresh directory under the requested output directory. The executable reads
the built frontend from that directory's `dist` subdirectory when passed
`-dist <path-to-dist>`. CI leaves these outputs in job temp.

These native jobs compile the application and run Go tests. Real-window
captures and page-policy checks still run on Linux via `make suite-live`.
