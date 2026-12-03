# suite: the kit for frostyard's apps on Wails

Living document. Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md).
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

lodge's web apps take only the look and the controls. They have no Go side
of the kit.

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
- in a Wails window, from the desktop, through `./desktop`.

In a Wails window, `./desktop` sets `data-theme` from the desktop's scheme.
It sets `--accent` from the desktop's accent when the desktop names one.
The palette is the same in every app
([ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md)).

### Controls

`./react` holds the controls. React, react-dom and lucide-react are
optional peers, as lodge-ui's are.

- **From lodge-ui:** `IconButton`, `Menu`, `Prompt`, `Sheet`, `Splitter`,
  `WindowControls`, `useNarrow`.
- **From Frostmail's Wails client**, without its mail:
  - the command palette, ranked as the MyGo kit's `Match` ranks;
  - the context menu, which is the desktop's popover menu in a Wails window
    and `Menu` elsewhere;
  - the source list, a sidebar of sections and items with counts;
  - the settings layout, with search over every page;
  - the toolbar, which fits its width;
  - the search field, banners and notices, and toasts.
- **For the command center:** the console view (filters by level and text,
  follow, copy, clear), the job card, and the status bar's items.

A control joins the kit when 2 apps need it or a shell does. It is drawn
in the gallery, in both schemes, before an app takes it.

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

Other shells, such as a wizard, join when an app's plan needs them.

### Desktop integration

**Go.** `desktop` builds the Wails application for the app:
- its ID and its single instance, with the second launch's arguments
  handed to the first;
- its windows by role: the URL, the size, whether one or many, which
  closes with which;
- the tray with its close-to-tray choice;
- the kept size of the main window;
- a quit that asks the windows that hold unsaved work before it ends.

It binds 1 service, `Desktop`, whose methods a page calls by name:
- the window's commands;
- `chrome`, the title bar's facts;
- a popover menu at a point, which answers with the chosen item;
- the open and save dialogs;
- a link opened after the opener's check;
- a notification.

An app binds its own service beside it for its own methods. A test holds
the names in the Go service and in `./desktop` together, as Frostmail's
`shell_test.go` does today.

**Page.** `./desktop` is framework-free TypeScript, with `@wailsio/runtime`
as an optional peer:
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

**Page policy.**
- Every page gets the app's content security policy, which loads nothing
  from the network unless the app adds a source.
- The web view's navigation policy keeps a window on the app's own
  origin.
- A link asks for a new window and gets none. It opens in the system's
  handler after the opener's allow-list check
  ([ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)).

### The bridge

`bridge` gives each window its own connection to the app's daemon. It is
a Wails stream that the page opens, copied line by line to a Unix socket,
or to a lodge URL with the app's credentials. The bridge parses no line.
JSON-RPC stays in the page, so the bridge cannot drift from an app's API.

### Jobs

`jobs` is the Go side of the command center's queue, with the MyGo kit's
[job queue](frostui.md#job-queue) semantics:
- jobs run one at a time, in order;
- batches are counted;
- `CancelAll` keeps an unstoppable job running;
- a panic is recovered as the job's error;
- a console ring buffer holds lines with levels.

It sends its state and lines to the page as events. The console view and
the status bar draw them.

### Versions and gates

- **1 tag, `suite/vX.Y.Z`, for both halves.**
  - The maintainer runs `make bump-suite`, which counts only commits
    under `suite/`. `suite/web/package.json`'s version is set in the PR
    before the tag.
  - `suite/web/CHANGELOG.md` carries lodge-ui's entries and both halves'
    changes from then on.
  - The Go API is pinned in a file like the root's `api.txt`, and the web
    package's exports are pinned in its spec.
- **`make suite-check`**: the Go module's vet, lint and tests on Linux with
  cgo, and the web package's Biome, tsc and Vitest, with the contrast tests.
- **`make suite-live`**: the gallery in a real GTK 4 window under Xvfb,
  with its pictures. A change of the look commits the changed pictures.
- **CI** runs both on Linux, and builds the module and runs its tests on
  Windows and macOS runners.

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
