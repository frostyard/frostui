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
pointer input are sent in the isolated display. The gate checks real
keyboard focus on the filled primary and danger buttons under both policies
and schemes, with and without the optional `base.css`, from the page's
computed `:focus-visible` style: solid, 2px wide, offset 2px, and at least
3:1 against the window surface. The two `base.css` modes must report the
same outline.

The same gate runs the Go-side native desktop tests under Openbox with
an inert local page. xdotool selects the second item and dismisses a GTK popover.
Before clicking, the probe checks the label that GTK hit-tests at that point.
The Go side checks the callbacks and title-bar decisions. A page also opens a
popover by its Desktop binding, receives the selected ID, and confirms that
Return and Escape cancel a native question while clicking OK affirms it.
Maximizing the window also sends a chrome change to the page. xprop checks that a
draggable double-click sets both maximize atoms, a non-draggable double-click
leaves the state unchanged, and the GTK minimize setting hides the window.
The tests cover CSP, loopback isolation, and opener policy for pointer,
keyboard and drag input. Two same-document sink requests bracket an absence
check after refused navigation. Both role views check proxy order and
first-document image traffic. The native leg also clicks the running
gallery wizard's Close button, checks that Go received its refusal reason,
and reads that reason from the still-open window. Set
`SUITE_LIVE_NATIVE_PATTERN='^Test'` to run only the native leg, including
the file-drop fixture; it still requires every named test to pass.
`SUITE_LIVE_COUNT=20` repeats those tests under Openbox and checks every pass.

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
The browser menu view checks dropdown alignment, arrows and typeahead,
right-click placement, Shift+F10 and focus return after selection or
Escape, including Escape after a programmatic ContextMenu reopen.
The tooltip view checks its anchor and description,
Escape with retained focus, hover, and focus transfer when its trigger is removed.
The notifications view checks the polite toast region, F6 focus, action
and focus return, and verifies that hover and then focus keep a timed toast
open past its original duration. It tabs to Retry and activates the inline alert.
The small parts view checks a loaded avatar, initials and visible progress
fills. Enter activates Copy with focus retained. Tab reaches the code text
and Shift+Tab returns to Copy.
The panes and source list view opens with `p`. Home moves the focused
separator to its minimum. Shift+Tab skips disabled Archive and reaches
Drafts. Enter selects it through the app callback while keeping focus on
the row. Both layouts check that Archive is visible and dimmed. Press `w`
for the stacked 400px-wide fixture inside the fixed native viewport.
Both scenes sample the current row's fill before keeping the capture.
The toolbar view opens wide with `y` and narrows its 260px frame with `n`;
the gate asserts the visible action labels and, after `o` opens the overflow
menu, the suffix's actual order. Escape must dismiss it with focus back on
the trigger, and the menu keeps its controlled order and disabled entry.
F2 opens the ShortcutHelp scene. Tab focuses the opener and Ctrl+Shift+K
opens the dialog. Tab wraps back to its Close button and Escape returns
focus to the opener. Enter on the opener also opens the dialog and Escape
restores focus again. F8 reports window dispatch on the opener. After Tab
into the editor and typing, F8 clears the field and reports editor dispatch.
The cards and rows view checks the switch's role and label, Space turning it
off, and the disclosure trigger's focus and closed state. Enter opens the
panel with `aria-expanded` and visible content, Space closes it and hides
the panel, and Tab reaches the command row with visible focus. The view also
checks that a disabled command row and a disabled disclosure are disabled,
leave the tab order and stay inside the capture bounds.
F3 opens the Status scene with all five step states and a fixed elapsed
time. Tab reaches the next-state button, and the gate checks its painted
outline before capturing. Enter moves the persistent
connection status from connected to offline, reconnecting and connecting.
The last state also shows the connecting screen. Tab then reaches Reset
and Enter returns to connected. The same scene opens at `?example=status`.
F4 opens the palette and autocomplete example, also available as
`?example=palette`. Trusted keys open, highlight, choose and dismiss in
both controls. A deferred reply exposes the palette’s loading and error
states, and an empty query result exposes its empty state. The sequence
removes the palette trigger and the open autocomplete to check focus
on the shared fallback button.
F1 opens the SettingsLayout scene, also available at `?example=settings`.
Tab and Enter select Network. The gate returns to search, types an uppercase word to find Background sync on General, removes its final letter
to check the empty state, and activates Clear to restore Network with
focus back in search.
Press `1` to open the
[CommandCenter](../../docs/specs/suite-web.md#commandcenter). Ctrl+J opens
the console, and Run index job starts the serial Go queue. The live runner
enlarges the console using its keyboard resize handle and checks the Go
line “Scanned 12 project files” in the rendered console and “Scanning
files (25%)” in the status bar after the initial snapshot and Wails
events. Continue indexing emits another Go line followed by progress.
The capture probe drops that line's Wails event. It requires the next
sequence to expose the gap, a fresh Go snapshot request and application,
and “Indexed 12 project files” in the console with “Writing index (75%)”
in the status bar. Finish job checks that the queue reports completion.

Press `2` to open the [Wizard](../../docs/specs/suite-web.md#wizard).
Next traverses Name the project, Choose a location, Set up indexing, and
Review the project. The runner checks each rendered page and its current
progress marker before capture. Press `3` for the
[PaneWorkspace](../../docs/specs/suite-web.md#paneworkspace). Its capture
checks the selected Overview.md file, its rendered preview and details,
and the three side-by-side panes.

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
  Wails delivers events to the top window, so the iframe subscribes
  through the same-origin parent. The snapshot and job actions stay
  under the app prefix and its CSP.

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
The notifications view keeps `-notifications-alerts.png`, `-toast-open.png`
and `-notifications-retried.png`.
The small parts view keeps `-small-parts.png` and `-code-copied.png`.
The panes and source list keep `-panes-wide.png` and `-panes-narrow.png`,
with side-by-side and stacked panes respectively.
The toolbar keeps `-toolbar-wide.png`, `-toolbar-narrow.png` and
`-toolbar-menu.png`, the last with the overflow menu open on the narrow row.
The cards and rows view keeps `-cards-and-rows.png` and
`-cards-and-rows-open.png`.
SettingsLayout keeps `-settings-page.png`, `-settings-results.png` and
`-settings-empty.png`.
ShortcutHelp keeps `-shortcut-help-closed.png` and `-shortcut-help-open.png`.
Status keeps `-status-connected.png`, `-status-offline.png`,
`-status-reconnecting.png` and `-status-connecting.png`.
The palette keeps `-palette-grouped.png`, `-palette-ranked.png`, `-palette-loading.png`,
`-palette-error.png` and `-palette-empty.png`. Autocomplete keeps
`-combobox-open.png`, `-combobox-chosen.png` and `-combobox-empty.png`.
The shell tours keep `-command-center-job.png`, `-command-center-recovered.png`,
`-wizard-page-{1,2,3,4}.png` and `-pane-workspace.png` for each CSP and scheme.
A pass that produces no evidence fails. The required capture set includes
the Button, forms, Select, ShortcutHelp, Status, palette, autocomplete,
SettingsLayout, Tabs and search, and the shell tours. The runner also
records every Toolbar capture.

Refresh the kept pictures deliberately with
`SUITE_LIVE_PICTURES="$PWD/suite/gallery/pictures/linux" make suite-live`.
That writes PNGs only, so the manifest stays out of the tracked directory.
Capture twice to separate a style change from a display-stack change.
The kept pictures come from the `base.css` pass.

## Capture evidence and the hosted artifact

By default, `make suite-live` captures and verifies the gallery in a temporary
directory that is removed on exit. Set `SUITE_LIVE_EVIDENCE` to keep the
verified manifest and pictures, or `SUITE_LIVE_PICTURES` alone to export only
the PNGs. The hosted `suite-live` job sets `SUITE_LIVE_PICTURES` and `SUITE_LIVE_EVIDENCE`
to the pictures subdirectory and its artifact root under the runner's temp,
then uploads the root as
`suite-live-evidence-<head sha>-<run id>-<run attempt>`. The artifact holds
`pictures/` with every captured PNG of both policies and schemes and
`manifest.json`, which records:

- the identity: `checkout_sha` (the captured commit), `checkout_ref`,
  `github_sha` (for a pull request, the merge commit), the run id and
  attempt, the workflow and job, and the runner image;
- the display stack: the OS id and version, `runner_image`, the versions of
  the GTK 4, WebKitGTK 6, Xvfb, Openbox and ImageMagick packages and
  `fonts-dejavu-core`, and the scene's `800x380` size at scale 1;
- one entry per PNG with its scene, policy, scheme, size and SHA-256.

The capture target runs `node suite/gallery/evidence.mjs verify --artifact …`, so
an artifact with no manifest (one from before this change), a metadata field
the comparison needs, a required scene or a picture that no longer matches
its digest fails the local and hosted gate. Nothing is dumped from the
ambient environment: the manifest records only the fields listed above.

**Get the artifact.** In the pull request, open *Checks* → *suite-live* →
*Summary* → *Artifacts*, or download it with the GitHub CLI, naming the run:

```bash
run=$(gh run list --repo frostyard/frostui --branch <branch> --workflow CI --limit 1 --json databaseId --jq '.[0].databaseId')
gh run download "$run" --repo frostyard/frostui --name "suite-live-evidence-<head sha>-<run id>-<run attempt>" --dir /tmp/hosted
node suite/gallery/evidence.mjs verify --artifact /tmp/hosted
```

**Reproduce locally to an explicit path.** Do not write into the tracked
pictures to compare: point both variables at a scratch directory, which also
writes a manifest of your stack.

```bash
out=$(mktemp -d)
SUITE_LIVE_PICTURES="$out/pictures" SUITE_LIVE_EVIDENCE="$out" make suite-live
node suite/gallery/evidence.mjs verify --artifact "$out"
```

**Compare two outputs.** Compare the stacks first, then the pixels:

```bash
node -e 'for (const dir of process.argv.slice(1)) { const m = JSON.parse(require("node:fs").readFileSync(dir + "/manifest.json", "utf8")); console.log(dir, JSON.stringify(m.identity), JSON.stringify(m.display)); }' /tmp/hosted "$out"
for f in /tmp/hosted/pictures/*.png; do printf '%s ' "$(basename "$f")"; magick compare -metric AE "$f" "$out/pictures/$(basename "$f")" null: 2>&1; echo; done
```

`AE` counts the pixels that differ. Read the result in this order:

1. A different `scene_size` or `scene_scale` means the capture setup differs,
   not the kit: fix the run before reading any pixel count.
2. Different GTK 4, WebKitGTK 6, ImageMagick or `fonts-dejavu-core`
   versions, or a different `runner_image`, mean the two renders come from
   different stacks. Glyph edges and antialiasing differ first; treat those
   pixels as a stack difference, not a regression.
3. The same stack and a non-zero `AE` is a real difference in what was
   painted or in the input timing. Compare the same scene of both policies
   and both schemes before calling it a style change, and capture twice:
   a difference that repeats is a change to the kit. A one-off handful of
   antialiased pixels with the same stack is frame timing in the capture;
   recapture instead of reading it as a style change.

A comparison never overwrites the kept pictures: only the explicit
`SUITE_LIVE_PICTURES="$PWD/suite/gallery/pictures/linux"` run writes there,
and those PNGs are committed as a deliberate, reviewed change.
`test/suite-gallery-evidence.test.mjs` pins the contract: a missing scene,
an old artifact without a manifest, a missing metadata field and a changed
picture each fail.
## Native builds and tests

The Windows and macOS CI jobs run `bash suite/gallery/native.sh "$RUNNER_TEMP"`
from the repository root with the repository's Go and Node pins plus
Corepack. The jobs pin GitHub's `windows-2025-vs2026` image (amd64) and
`macos-26` image (arm64). Windows runs the script in Git Bash with
`CGO_ENABLED=0`; macOS uses `CGO_ENABLED=1` and the Xcode Command Line
Tools. Each job also pins `SUITE_NATIVE_GOOS` and `SUITE_NATIVE_GOARCH`, and
the script refuses a host whose `go env GOOS`/`GOARCH` differs. For a local
run, set the same cgo value and pass a writable output directory; leave the
target variables unset to use the host's own target.

The output directory must be a writable directory that the script may fill;
it rejects a path whose own last component is a symlink. An ancestor may be
one: macOS resolves `/var` to `/private/var`, and Git Bash translates
Windows paths. Each run creates its own fresh
`frostui-suite-gallery.XXXXXXXX` directory with `mktemp -d`. Both frozen pnpm
installs share this run's store at `<run>/store`, and Vite writes to
`<run>/dist`; nothing is shared with the checkout or kept between runs. The
script does not remove the run directory: CI leaves it in job temp, and a
local caller removes that one directory when done.

The script vets and tests every module in `SUITE_MODULES`, then compiles the
gallery with `go build -mod=readonly -tags production` to `<run>/gallery.exe`
on Windows or `<run>/gallery` on macOS. It rejects a missing or empty
`dist/index.html`, a missing or empty `dist/assets/index-*.js` or `.css`
bundle, and a missing, invalid or wrong-platform executable. The executable
check reads Go's own build information with `go version -m`: the file must
be a Go executable whose recorded `GOOS`, `GOARCH` and `CGO_ENABLED` match
the host and pinned values. It does not launch the GUI. The executable reads
the built frontend from that directory's `dist` subdirectory when passed
`-dist <path-to-dist>`.

On Windows, run `gallery.exe -dist <path-to-dist> -probe windows-window`
to see the page-drawn caption buttons, system appearance and taskbar
count. Right-click the title bar for the system menu or **File actions**
for the page menu.

The `suite-windows` job uploads `gallery.exe` as
`suite-gallery-windows-<SHA>`, using the checkout SHA printed by the job.
The Windows live reader check runs separately. From the repository root
in a Windows desktop session, run `pwsh -File suite/gallery/live-windows.ps1`
to build and run the desktop package's WebView2 fixture. See the
[suite gate map](../../docs/design/suite.md#versions-and-gates).

The native build jobs compile the application and run Go tests without
opening a window. Real-window gallery captures and page-policy checks
run on Linux via `make suite-live`. In the Lodge
policy the gallery opens a loopback listener and closes it only after
`app.Run` returns (`defer server.Close()` in `suite/gallery/main.go`); it
registers no last-window-close hook. On macOS a closed last window therefore
does not itself close that listener, which stays bound until the app quits.
The native gate never gets that far because it does not open a window.
