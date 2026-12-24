<!-- readme-kind: library -->
# frostui

[![Go Reference](https://pkg.go.dev/badge/github.com/frostyard/frostui.svg)](https://pkg.go.dev/github.com/frostyard/frostui)

frostui is a Go module that gives desktop apps on [MyGo](https://github.com/egoist/mygo) a command-center window and the pieces to fill it, for frostyard's apps: [ChairLift](https://github.com/frostyard/chairlift) and the [Firn GUI installer](https://github.com/frostyard/firn/tree/main/gui).

**Toolkit decision:** ChairLift and the Firn GUI installer stay on MyGo;
Frostmail stays on Wails and owns its web parts. WorkspaceUI is retired from
active development. The suite kit retires after Frostmail's web-parts move
(delivery item 022) merges. Neither kit takes new features
([ADR-0024](docs/adr/0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md)).

**Status:** pre-release. Until v1, a minor version may change the API, and each change is listed in the [design doc](docs/design/frostui.md#api-changes).

**Documentation:** [pkg.go.dev/github.com/frostyard/frostui](https://pkg.go.dev/github.com/frostyard/frostui), [pkg.go.dev/github.com/frostyard/frostui/workspaceui](https://pkg.go.dev/github.com/frostyard/frostui/workspaceui)

![The command-center example in the middle of a sync](docs/images/commandcenter.png)

## What it does

| Package | What it gives you |
| --- | --- |
| `frostui` | The shell (top bar with a command palette, rail, console and status bar), a frame without the rail for apps made of panes, a serial job queue, a command table behind keys, menus and the palette, a source list, a settings layout, an allow-listed opener, a tray icon with a close-to-tray check, dialogs, cards, rows, charts, a native unified diff viewer, the desktop's icons (with an embedded set), and frostyard's look: the Frostyard and Frostyard light themes, set in Inter. |
| `frostuitest` | A stand-in for the UI thread, so tests run what workers post without a window. |

The repository also holds [`workspaceui`](docs/design/workspaceui.md), a
module of its own (`github.com/frostyard/frostui/workspaceui`) for apps on
[NSGo](https://github.com/nsgo-dev/nsgo): the Frostyard themes as an NSGo
theme set in Inter, a shell with a navigation sidebar and side panels, a
file explorer, a conversation view and a notice. It shares no code with
`frostui` and does not require MyGo.

`suite/` holds the [Wails kit](docs/design/suite.md) and its
[web package](suite/web/README.md), which supplies the shared look,
React controls and a browser desktop adapter. Its
[`PaneWorkspace`](docs/specs/suite-web.md#paneworkspace) shell combines a
title-bar toolbar with a resizable sidebar and panes that open as sheets
in narrow windows. Its [`CommandCenter`](docs/specs/suite-web.md#commandcenter)
combines a page rail, command palette, optional console and status bar.
Its [`Wizard`](docs/specs/suite-web.md#wizard) shows app-owned steps and pages,
supports app-defined footer actions and focus when the page changes,
and guards window close while a step runs.
Apps can feed the command center's console and the web
[job card](docs/specs/suite-web.md#jobs) from the suite's
[serial Go queue](docs/specs/suite.md#jobs). The [Go desktop core](docs/specs/suite.md#desktop)
creates Wails role windows, forwards arguments from subsequent launches,
restores a window’s size and maximized state, and applies content policies
to embedded assets and app routes. On Linux with GTK 4 it also configures
the client-side frame and WebKitGTK spelling, and enforces navigation,
network isolation and browser-opening policy, and supports a hosted tray.
Roles can opt into [close negotiation](docs/specs/suite.md#desktop):
their pages can refuse a window close or an app quit. On Linux a compatible
desktop portal also routes system logout through those votes and requests
a best-effort logout hold.
The [desktop adapter](docs/specs/suite-web.md#desktop)
connects the calling page to native window controls, menus, dialogs and
notifications in Wails. On Linux it also supports role-scoped file drops
and allow-listed desktop entry launch. The app can override the desktop
color scheme across its windows; browser and Lodge frames keep their
existing defaults. The [Go bridge](docs/specs/suite.md#bridge)
relays each page-opened Wails stream to its own app-dialed daemon connection.

[`Info` dialogs](docs/design/frostui.md#dialogs), including About and
keyboard shortcuts, stack their body content vertically. The body takes
its natural height when it fits and scrolls when it overflows. Close stays
fixed above the body, and a long wrapped title can scroll separately so it
doesn't crowd out the body in a short window.

`IconButton`, `QuietIconButton` and `PrimaryIconButton` all require a
nonempty action label for the accessible name and tooltip. The kit passes
an empty label through unchanged, without validation or a fallback. See the
[icon-only label contract](docs/design/frostui.md#icon-only-button-labels).

`QuietIconButton(icon, label)` is an icon-only action with no resting fill
or border, and visible hover, press and keyboard-focus treatments. Chain
dimensions, `Disabled` or `OnClick` as on `IconButton`, which keeps
its ghost hairline.

`PrimaryIconButton(icon, label)` is an icon-only primary action on
`PrimaryButton`'s face: MyGo's primary button, the accent with its text. Dimensions, activation, focus and
`Disabled` chain as on MyGo's button.

Use `Icon("cpu")` for a processor glyph. The [embedded icon set](docs/design/frostui.md#the-kits-icon-set)
provides `cpu` and `cpu-symbolic` when neither the app nor the desktop theme does.

The kits target Linux desktops and browsers ([ADR-0025](docs/adr/0025-target-linux-desktops-and-browsers.md)).
The root and legacy Go kits build without CGO for Linux on amd64 and arm64,
and for js/wasm. Native Windows and macOS builds are no longer supported.
The freedesktop parts (app ID, icon theme, launching desktop apps, whether
a panel hosts the tray icon) work on Linux and fall back elsewhere.

## Requirements

- Go 1.27.
- At run time, what MyGo 1.0 needs on Linux: GTK 4.14 or later and Pango. Vulkan is optional (without it MyGo draws on the CPU). A tray icon needs no extra library: MyGo serves it on the session bus.
- For the tests: Pango and cairo, and no display.

## Install

```sh
go get github.com/frostyard/frostui
```

## Use

```go
import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui"
)

func main() {
	shell := &frostui.Shell{Brand: frostui.Brand{Name: "Notes"}}
	shell.Select("all")
	nav := []frostui.NavSection{{Title: "Notebooks", Items: []frostui.NavItem{
		{ID: "all", Title: "All notes", Icon: "folder"},
	}}}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Notes", Width: 1100, Height: 720, TitleBarStyle: mygo.TitleBarHidden,
			Content: ui.View(func() {
				shell.View(frostui.Frame{
					Nav:     func() []frostui.NavSection { return nav },
					Content: func() { frostui.PageHeader("All notes", "3 notes", nil) },
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

[examples/commandcenter](examples/commandcenter) adds the palette, the console, the job queue and the status bar: `go run ./examples/commandcenter`. [examples/threepane](examples/threepane) is a window of panes with no rail: `go run ./examples/threepane`. [examples/sourcelist](examples/sourcelist) shows a source list, a command table, a lazy palette source and a settings dialog: `go run ./examples/sourcelist`.

The source-list example also has **Open Example Link** in its main menu
and command palette, with no new key binding. Its
[command and helper](examples/sourcelist/demo.go) call
[`Opener.OpenURL`](docs/design/frostui.md#opener) for `https://example.org`
on a worker. The UI thread shows pending status and disables duplicate
opens until it applies the worker's posted result. The result stays
visible, with the URL and any launch error; no status appears before
invocation.
See the [source-list design and test coverage](docs/design/frostui.md#source-list)
for the rendering and headless checks.

## Develop

```sh
mise install   # Go from go.mod, plus pinned golangci-lint and Node
make ci        # what CI runs
```

Design and invariants: [docs/design/frostui.md](docs/design/frostui.md).

## Where to go next

- [AGENTS.md](AGENTS.md): the rules for agents and contributors.
- [docs/README.md](docs/README.md): the decisions, designs, specs and plans.
- [SECURITY.md](SECURITY.md): report a vulnerability privately.
- [LICENSE](LICENSE): MIT. The embedded icons are Lucide's, under the ISC license: [NOTICE](NOTICE), [icons/LICENSE](icons/LICENSE).
