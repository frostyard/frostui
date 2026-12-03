# suite: the kit for frostyard's apps on Wails

Living document. Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
[ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md).
Contracts: the suite's spec is written with its first code (`specs/suite.md`).
Built in: [plan: the suite kit](../plans/suite.md).

## Overview

`suite/` holds the kit that frostyard's apps on Wails v3 share. It has 2
halves that are released together under 1 tag, `suite/vX.Y.Z`:

- **the Go module** `github.com/frostyard/frostui/suite`: the desktop's side
  of a window, which an app's `main` builds on;
- **the web package** `@frostyard/frostui` (`suite/web/`): the look, the
  controls, the shells and the page's side of the desktop.

```
app's Go program ──► suite (Go) ──► Wails v3 ──► GTK 4 + WebKitGTK 6.0 (Linux)
       │                │                         WebView2 (Windows)
       │                │ bound service by name    WKWebView (macOS)
       │                ▼ + streams
       │         app's pages ──► @frostyard/frostui ──► look · controls · shells · ./desktop
       │
       └──► app's daemon (Unix socket) ◄── line bridge ── each window
```

lodge's web apps have no Go side of the kit. frostnotes and frostmarks are
React and take the look and the controls. Porter and lodge's shell are plain
TypeScript and take the look only.

## Design

### The tree

| Path | What |
| --- | --- |
| `suite/go.mod` | The module. It directly requires Wails v3 and godbus only. |
| `suite/desktop/` | The windows and their frame, title bar facts, menus, dialogs, tray, single instance, kept size, quit, page policy and opener. |
| `suite/bridge/` | The line bridge from a window to a daemon. |
| `suite/jobs/` | The serial job queue and the console log, for the command center. |
| `suite/gallery/` | A Wails app, a module of its own, that shows every control and shell. |
| `suite/web/` | The npm package: `package.json`, `src/`, `test/`, `CHANGELOG.md`. |

### The look

`suite/web` carries lodge-ui 0.7.0's files unchanged, with its history:
`tokens.css`, `accents.css`, `theme.css`, `base.css`, `fonts.css` and the
framework-free `./theme`. Its export paths are the same under the new
name, so an app changes only its import's package name. Its rules stay as
[lodge's ui-package spec](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md)
pins them. The tests move with the files, among them the contrast test
that holds every text token to 4.5:1.

The scheme comes from 3 places:
- in a browser, from `prefers-color-scheme`;
- in lodge's frame, from lodge's `theme` message, through `./theme`;
- in a Wails window, from the desktop through `./desktop`, unless the app
  sets light or dark (Firn's and ChairLift's appearance choices, lodge's
  theme setting).

In a Wails window, `./desktop` sets `data-theme` from the desktop's scheme.
When the desktop names an accent, `./desktop` sets:
- `--accent` from it;
- `--accent-contrast` to `#ffffff` or `#02131f`, whichever reaches 4.5:1
  on it;
- the focus ring from it.

When neither text color reaches 4.5:1, the kit keeps its own accent. The
palette is the same in every app
([ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md)).

Frostmail's tests record that `--text-tertiary` reaches only 1.26:1 on the
accent (`MessageRow.contrast.test.tsx`). The kit fixes that as a look change
of its own, in a release of its own.

The look's contract moves with it: lodge's `specs/ui-package.md` becomes
this repository's `specs/suite-web.md`. lodge keeps an indexed page that
points to it.

### Controls

`./react` holds the controls: shadcn/ui components on Base UI, copied into
`suite/web/src/react/` and restyled onto the suite's tokens
([ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)).
Apps import them and never copy them.

**The theme bridge** is a file of the look. It sets each shadcn variable
from a suite token:

| shadcn | Suite token |
| --- | --- |
| `--background`, `--foreground` | `--bg-window`, `--text-primary` |
| `--muted`, `--muted-foreground` | `--bg-sidebar`, `--text-secondary` |
| `--primary`, `--primary-foreground`, `--ring` | `--accent`, `--accent-contrast`, `--focus-ring` |
| `--border`, `--input` | `--separator` |
| `--popover`, `--card` | `--bg-window` |
| `--sidebar` and its family | `--bg-sidebar`, `--selection-sidebar` |

The builder fills in the rest of the table from the tokens. It also sets
the radius and the heights from `--control-h`, `--row-h` and `--pad-x`.
Danger, warning and success need tokens of their own, which the look gains
as a change of its own.

**The controls, by where they come from** (S is under a day, M 1 to 3
days, L about a week, for 1 implementer, including the gallery and tests):

| Control | shadcn/ui | Who needs it | Size |
| --- | --- | --- | --- |
| Button (default, primary, quiet, danger, icon) | Button | every React app | S |
| Input, TextArea, Select, Checkbox, Switch, RadioGroup | the same names | every React app | M for the set |
| Field: label, description, error | Field, Label | Firn, Frostmail, frostnotes, frostmarks | S |
| Confirm dialog: busy state, error kept, a queue | Alert Dialog | ChairLift, Firn, frostnotes, frostmarks, Frostmail | S |
| Dialog, sheet, drawer | Dialog, Sheet, Drawer | every React app | S |
| Menus (in a browser; native on the desktop) | Dropdown Menu, Context Menu | every React app | S |
| Command palette, with app sources | Command (cmdk) | Frostmail, frostnotes, ChairLift | M |
| Toasts with an action and a countdown | Toast | Frostmail, ChairLift, frostnotes | S |
| Banners, callouts, inline error with Retry | Alert | every app | S |
| Search field | Input Group | Frostmail, ChairLift, frostnotes, frostmarks | S |
| Empty, loading and problem states; spinner; progress bar | Empty, Spinner, Skeleton, Progress | ChairLift, Firn, Frostmail, frostnotes | S |
| Tabs, segmented control | Tabs, Toggle Group | Frostmail, ChairLift, frostnotes | S–M |
| Badge, pill, tag, count | Badge | every app | S |
| Avatar | Avatar | Frostmail, ChairLift | S |
| Tooltip | Tooltip | ChairLift, Firn | S |
| Autocomplete | Combobox | Frostmail, Firn | M |
| Code block with copy | Code Block | ChairLift, Firn | S |
| Split panes | Resizable | Frostmail, frostnotes | S |
| Cards and rows: card, page and section headers, key-values, switch row, command row, disclosure | Card, Item, Collapsible, Separator | ChairLift, Firn | M |
| Source list: sections, items, counts | Sidebar | Frostmail, ChairLift, lodge's shell (look) | S–M |
| Settings layout with search | the kit's own, of the above | Frostmail, ChairLift, frostnotes | S–M |
| Toolbar that fits its width | the kit's own | Frostmail | S |
| Step list: steps with states and timers | the kit's own | ChairLift, Firn | M |
| Connection status and the connecting screen | the kit's own | Frostmail, frostnotes, Porter (look) | S–M |
| Status bar, in either shell | the kit's own | frostnotes, ChairLift | S |
| Key map and shortcut help | Kbd, Dialog; the rest is the kit's own | every app | M |
| Window controls | the kit's own (`WindowControls`) | every desktop app | — (exists) |

lodge-ui's 6 primitives stay exported and deprecated until no app imports
them. The table's shadcn controls replace them.

**The rules:**
- **Joining:** a control used by 1 app only joins with that app's plan.
  Examples are a data table, a chart, a tree, a date picker, a diff view,
  a find bar and a chat view.
- **Controlled:** an app passes a control's items and state, and receives
  its events. The kit holds no app's state store.
- **The palette:** it ranks as the MyGo kit's `Match` ranks. Its commands
  come from sources the app supplies; a source may answer later.
- **The key map:** the kit parses and formats chords and holds editor
  scopes, as the MyGo kit's command table does
  ([ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)).
  It shows Cmd for Ctrl on macOS, and draws the shortcut help. An app
  keeps its own bindings.
- **Tests:** each control has axe-core, keyboard and focus-return tests in
  Vitest, in a harness the kit adds. No app has one today.
- **Look:** each control is drawn in the gallery in both schemes. Where it
  replaces a control an app draws today, its picture is compared with
  that control's.
- **Motion** follows `prefers-reduced-motion`.

### Shells

Every shell starts with the **title bar**, which draws the desktop's facts
from `./desktop`'s `chrome`:
- the window buttons, on the side and in the order that the desktop's
  decoration layout names. On Windows they are its caption buttons at
  the right; on macOS, its traffic lights at the left, which the system
  draws;
- a double click acts as the desktop says;
- on Linux, a right click shows the compositor's window menu;
- the bar is a drag region except over its controls.

In a browser or lodge's frame, the title bar draws no window buttons.

- **The pane workspace**: the title bar is the toolbar. It has a sidebar
  and panes with splitters, which turn into sheets in a narrow window.
  This is Frostmail's layout.
- **The command center**: the web form of the MyGo kit's
  [command-center shell](frostui.md#the-command-center-shell):
  - a top bar with the brand, a field that opens the palette, the app's
    actions and a main menu;
  - a rail of pages with counts and a footer, and the page area;
  - a console split under the page, and a status bar.

  Ctrl K opens the palette and Ctrl J the console. The palette field
  gives way in a narrow window, as
  [ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md)
  describes.

- **The wizard frame**: a step rail, a page header, a footer with Back
  and Next, step dots and a hero. The app validates each page. A window
  can refuse to close while a step runs (see the quit and close rules).
  The Firn GUI and ChairLift's first run use it. Firn's kiosk mode stays
  in Firn: no close, power off, full screen.

Other shells join when an app's plan needs them. frostnotes' layout has a
ribbon, 2 sidebars, a tabbed and split workspace and a status bar. It fits
neither shell, and would need one only if frostnotes gets a desktop window.

### Desktop integration

**Go.** `desktop` builds the Wails application for the app:
- its ID and its single instance, with the second launch's arguments
  handed to the first;
- its windows by role: the URL, the size, whether one or many, which
  closes with which;
- the tray with its close-to-tray choice;
- the kept size of the main window;
- the quit and close rules:
  - any window can refuse to close, giving a reason the page shows.
    ChairLift refuses while a job that cannot stop runs, and the Firn GUI
    while it installs;
  - a quit asks every window that may refuse, and waits for them up to the
    app's timeout;
  - a quit that the system sends is refused the same way.

It binds 1 service, `Desktop`, whose methods a page calls by name:
- the window's commands;
- `chrome`, the title bar's facts;
- a popover menu at a point, which answers with the chosen item;
- the open and save dialogs, and the question and warning dialogs;
- files dropped on a window, as an event;
- a link opened after the opener's check;
- another desktop app, launched by its ID;
- a notification;
- the scheme: the desktop's, or light or dark when the app sets it.

An app binds its own service beside it for its own methods. A test holds
the names in the Go service and in `./desktop` together, as Frostmail's
`shell_test.go` does today.

**Options, not environment.** The kit reads no app's environment
variables. An app passes its options:
- its ID and labels;
- whether the client-side frame is on;
- a development URL;
- WebKitGTK's workarounds;
- the window-state file's path. The schema of Frostmail's `window.json` is
  kept: width, height, maximized;
- the windows that take part in a quit, and how long a quit waits for
  them;
- the tray's menu, its count and its click, and a notification's IDs and
  click, each as a callback.

**Page.** `./desktop` is framework-free TypeScript, with `@wailsio/runtime`
as an optional peer. It loads the runtime only inside a Wails window, so a
page that takes only the look or the controls never loads it. It uses no
state library. `./react` holds the `useChrome` hook over it.
- `isDesktop()`;
- the calls by name;
- `chrome` and its changes;
- `popupMenu`, the dialogs, the window's commands and events.

In a browser or lodge's frame, every call has a fallback: `Menu` for a
popup, nothing for a window command.

**What each platform does:**

| | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Frame | GTK's client-side frame, no system title bar (cgo) | Wails' frameless window with the system's resize border | Wails' hidden title bar, inset |
| Window buttons | The page's, by the decoration layout | The page's caption buttons | The system's traffic lights |
| Popup menu | GTK popover menu (cgo) | Wails' context menu | Wails' context menu |
| Accent, scheme | The settings portal (godbus) | The system's, through Wails | The system's, through Wails |
| Spelling | WebKitGTK's, in the system's languages (cgo) | WebView2's | WKWebView's |
| Tray, notifications | StatusNotifierItem and D-Bus, through Wails | Wails' | Wails' |

Linux's cgo is in `*_linux.go` files. Windows' and macOS' rows use Wails'
options first, and their own files only where Wails has none. A platform
file exports nothing.

- **Linux is built first.** The Windows and macOS columns come in a later
  part of the kit's plan, which starts by finding out which Wails APIs
  hold the page policy below on WebView2 and WKWebView.
- **Until then**, the module builds and passes its tests there, with
  plain fallbacks.
- **Allowed fallbacks:**
  - no compositor window menu;
  - no settings portal: the kit's accent and `prefers-color-scheme`;
  - no tray host: no tray, and closing the main window quits;
  - no spelling languages.

**Page policy.** The kit holds it, and an app adds to it, never removes
from it:
- **CSP:** every page gets the app's content security policy. It loads
  nothing from the network unless the app adds a source.
- **Navigation:** the web view's navigation policy keeps a window on the
  app's own origin, and on the development URL only in a development
  build.
- **Links:** a link asks for a new window and gets none. It opens in the
  system's handler only after a press, and only after the opener's
  allow-list check: `http`, `https` and `mailto` by default, plus the
  schemes the app names
  ([ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)).
- **App routes:** an app mounts its own routes on the kit's asset server
  with their own policy, such as Frostmail's sandboxed mail parts. The
  kit's policy still wraps every other page.

### The bridge

`bridge` gives each window its own connection to the app's daemon. It is
a Wails stream that the page opens, copied line by line to a connection
that the app's dialer returns.
- **The app supplies the dialer.** It gets the window's context and
  returns a connection. Where the connection goes (a Unix socket, a named
  pipe, lodge), with which credentials and after which greeting, is the
  app's.
- **The kit owns:**
  - the framing, with a maximum line length the app sets;
  - the copy in both directions;
  - each window's isolation;
  - closing the connection when the window or its stream closes.
- **It does not reconnect.** A page that loses its stream opens a new one.
- **It parses no line.** JSON-RPC stays in the page, so the bridge cannot
  drift from an app's API.

### What stays in an app

- its ID, name, icons, flags and configuration;
- its window roles, their URLs and payloads;
- which daemon it reaches and how, credentials, greetings and switching;
- its own routes and their policy;
- its notifications' routing and counts, and its key bindings;
- its own bound service for its own methods;
- its end-to-end and hostile-content tests. Frostmail keeps
  `wails-ui-check`, `wails-test`, `wails-live` and its canary tests. The
  unit tests of the code that moves go with it.

### Jobs

`jobs` is the Go side of the command center's queue, with the MyGo kit's
[job queue](frostui.md#job-queue) semantics:
- jobs run one at a time, in order;
- batches are counted;
- `CancelAll` keeps an unstoppable job running;
- a panic is recovered as the job's error;
- a console ring buffer holds lines with levels.

It sends its state and lines to the page as events:
- a page that opens gets a snapshot first;
- each event after it carries a sequence number;
- a page that sees a gap asks for a snapshot again.

The console view and the status bar draw them.

### Versions and gates

- **1 tag, `suite/vX.Y.Z`, for both halves.**
  - The first, `suite/v0.8.0`, is cut with an explicit version.
  - After it, `make bump-suite` takes `svu next` over `suite/v*` tags and
    only the commits under `suite/`.
  - The PR before a tag sets `suite/web/package.json`'s version and the
    top heading of `suite/web/CHANGELOG.md`, and a test holds the 2 equal.
  - The changelog carries lodge-ui's entries and both halves' changes
    from then on.
  - The root's `v*` and `workspaceui/v*` series are unchanged.
  - The Go API is pinned in a file like the root's `api.txt`, and the web
    package's exports in `specs/suite-web.md`.
- **An app that takes both halves** (Frostmail's Wails client) has a test
  that its `go.mod` and its `package.json` name the same `suite/` tag. A
  bump that fails in either half is reverted whole.
- **The gallery** is a module of its own, never tagged. It builds on the
  source under review: Go's `replace ../`, and the web package linked
  from `../web`. Apps' own gates are the check against released tags.
- **`make suite-check`**: the Go module's and the gallery's vet, lint and
  tests on Linux with cgo, and the web package's Biome, tsc and Vitest,
  with the contrast tests. Its module list is its own: the root's
  `CGO_ENABLED=0`, js/wasm and cross-build loops keep their modules, and
  their guards keep their scope.
- **`make suite-live`**: the gallery in a real GTK 4 window under Xvfb,
  with a D-Bus session and its pictures. A change of the look commits the
  changed pictures (Linux only).
- **CI** runs both on Linux. Hosted Windows and macOS runners build the
  module and the gallery and run their tests. A real window on Windows
  or macOS is seen on a real machine.
- **Each lodge web app's re-pin** shows that its built CSS is the same
  before and after.

## Operational notes

- On Linux the module needs cgo, with GTK 4 and WebKitGTK 6.0 to build. A
  machine without them cannot build the module (Frostmail's host cannot);
  the development machine and CI can.
- The web package is source with no build step. Each app's bundler compiles
  it, and each app bundles its own copy, as lodge's CSP requires.
- An app's Flatpak fetches the web package as a git dependency, as it
  fetches lodge-ui today.
- **Who uses it:**
  - Frostmail's Wails client: both halves;
  - lodge's shell, frostnotes, frostmarks and Porter: the look and the
    controls.

## References

- Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md)
- The MyGo kit it follows: [design/frostui.md](frostui.md)
- Moved from: [lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md),
  [lodge's ui-package spec](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md)
- Extracted from: [Frostmail's Wails client](https://github.com/frostyard/frostmail/blob/main/docs/design/desktop.md#the-wails-client)
- Built in: [plan: the suite kit](../plans/suite.md)
