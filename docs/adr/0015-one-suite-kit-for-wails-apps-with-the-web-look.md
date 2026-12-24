# 0015 — One suite kit for apps on Wails, with the web look, held here

- **Status:** Accepted; its rollout and retirement plan superseded by [0024](0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md); decision 6's native Windows/macOS platform and CI rules superseded by [0025](0025-target-linux-desktops-and-browsers.md)
- **Date:** 2026-12-03

## Context

- **frostyard's desktop apps are moving to Wails v3.** Frostmail's desktop
  app is a Wails v3 client, `cmd/frostmail-wails`
  ([frostmail ADR-0066](https://github.com/frostyard/frostmail/blob/main/docs/adr/0066-draw-the-desktop-app-in-a-wails-window.md)):
  a React UI in a web view, with a Go shell. ChairLift and the Firn GUI
  installer draw with this repository's MyGo kit, and Frostmail's NSGo
  client with `workspaceui`
  ([ADR-0014](0014-hold-the-nsgo-kit-as-a-second-module.md)). Each of them
  is to move to Wails, one app at a time.
- **Neither of this repository's kits draws in a web view.** Both are Go
  that draws through MyGo or NSGo. An app on Wails draws its UI with HTML,
  CSS and TypeScript.
- **The web look already exists, in lodge.** `@frostyard/lodge-ui`
  ([lodge ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md))
  holds the design tokens as CSS custom properties, light and dark, the
  Tailwind v4 theme over them, the base layer, Inter, a framework-free
  `./theme`, and 6 React primitives (`IconButton`, `Menu`, `Prompt`,
  `Sheet`, `Splitter`, `WindowControls`). It is tagged `ui/vX.Y.Z` in
  lodge (0.7.0 on 2026-11-10). Frostmail's Wails client, frostnotes,
  frostmarks and Porter pin it as a pnpm git dependency, and lodge's shell
  links it.
- **Frostmail's Wails client holds a shell that is not about mail.** Of
  `cmd/frostmail-wails`' Go, about half has nothing of mail in it:
  - the client-side frame, and the title bar's buttons by the desktop's
    decoration layout, its double click and the window menu;
  - GTK popover menus at a point, the desktop's accent from the settings
    portal, and spelling languages;
  - the web view's navigation policy and the app's content security policy;
  - the kept window size, a single instance with a second launch, the tray
    with its close-to-tray choice, and a quit that asks open windows first;
  - a line bridge from a window to a daemon's socket or to lodge.

  Its page side, `frontend/src/shell` (about 450 lines), is the same.
  The React app also has controls any app could use, such as a command
  palette, a source-list sidebar, a settings layout with search, and a
  toolbar that fits its width.
- **What the MyGo kit's apps use has no web form yet.** That is the
  command-center shell (a top bar with a palette field, a rail, a console
  and a status bar), the serial job queue and console, the settings layout
  and the source list ([design](../design/frostui.md#the-command-center-shell)).
- **Wails v3 builds for Linux (GTK 4 and WebKitGTK 6.0, by cgo), Windows
  (WebView2) and macOS (WKWebView).** Frostmail ships a Windows installer,
  and macOS is a candidate platform for the suite.
- **Go reads a nested module's versions from tags named
  `<directory>/vX.Y.Z`**, and a pnpm git dependency can name a tag and a
  subdirectory (`#<tag>&path:<dir>`).

## Decision

1. **One kit, the suite kit, for every frostyard app on Wails.** It lives
   in this repository, in `suite/`, in 2 halves that are versioned
   together:
   - the Go module `github.com/frostyard/frostui/suite`, the desktop's side;
   - the web package `@frostyard/frostui`, in `suite/web/`.
2. **4 layers.** An app takes the layers it needs:
   - **the look:** tokens, theme, base layer and font, which every app
     takes, lodge's web apps included;
   - **controls:** the React parts that every app shares, on shadcn/ui
    ([ADR-0017](0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md));
   - **shells:** a window layout for each kind of app, all with the same
     title bar. There is a pane workspace (Frostmail's kind), a command
     center (ChairLift's kind) and a wizard frame (the Firn GUI and
     ChairLift's first run). A shell is shown in the kit's gallery before
     an app takes it;
   - **desktop integration:** the Go module and its page side.
3. **The look moves here from lodge.** `@frostyard/lodge-ui` moves into
   `suite/web/` with its history, its tests and its changelog. It keeps
   every export path and token name under the package's new name. Its
   version series goes on from 0.7.0.
   - "With its history" means that `ui/`'s commits from lodge's `main` at
     the move are rewritten onto `suite/web/` and merged here. lodge's
     history and its `ui/v*` tags stay as they are.
   - From the move on, lodge's `ui/` takes no change but its last release.
   - Each app re-pins to the new package. lodge's `ui/` and its gate stay
     until the last app has re-pinned. Until then, an app goes back by
     pinning `ui/v0.7.0` again.
   - lodge's `ui/` ends with a last release that names its new home
   ([lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md)).
   lodge ADR-0018's rules for the package stay its rules here: no
   preflight, no import of `tailwindcss`, React and lucide-react as
   optional peers, sharing at build time only, and the CSS custom
   properties as the contract.
4. **Controls and desktop integration come out of Frostmail's client.**
   What it holds that names no mail moves into the kit, and Frostmail's
   client then imports it. Nothing in the kit names one app. That is this
   repository's rule for the MyGo kit, and it holds here too.
   - The kit reads no app's environment: an app passes its options.
   - The kit holds no app's credentials, connection choice or API: an app
     supplies its own dialer to the bridge.
   - The extraction starts after Frostmail's Flatpak holds its Wails
     client ([frostmail plan 0020](https://github.com/frostyard/frostmail/blob/main/docs/plans/0020-the-wails-client.md),
     Phase 4), so that it does not move code under that release's gate.
5. **1 tag series for both halves: `suite/vX.Y.Z`.** Go reads it as the
   module's version, and an app pins the web package with
   `github:frostyard/frostui#suite/vX.Y.Z&path:suite/web`. A page and the
   Go program of one app therefore always come from one release. The
   maintainer tags; `make bump-suite` counts only the commits under
   `suite/`. The first tag is `suite/v0.8.0`, so that the web package's
   version goes on from lodge-ui's. It holds the moved look and a Go
   module with its guards and no API yet; each later part ships in a tag
   of its own. The web package is released only as this git tag: no
   registry. While the kit is v0, a breaking change in either half, or a
   change of a token's value, is a minor version. An app that takes both
   halves holds them to 1 tag with a test of its own.
6. **Linux, Windows and macOS.** The Go module builds and runs its tests on
   all 3 from its first release. Each platform's windows follow that
   platform:
   - the title bar's buttons sit where its users expect them;
   - menus and dialogs are its own;
   - the accent is the system's where it names one.
   Linux's integration is GTK's and WebKitGTK's own, through cgo, in
   `*_linux.go` files. Windows' and macOS' use Wails' own options first.
   A platform file exports nothing, as
   [ADR-0005](0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)
   holds for the MyGo kit.
   - Linux's integration comes first.
   - Windows' and macOS' integration comes after it. It starts by finding
     out whether Wails can hold the page policy on WebView2 and WKWebView:
     app-origin navigation, refused new windows, and the opener's check.
   - Until that is shown in a real web view, the kit refuses app routes
     for untrusted content on that platform, so an app cannot ship them
     there. If a rule has no Wails API that holds it, the plan stops and
     is revised.
   - A platform's integration is done when the gallery has been seen
     working in a real window of that platform. Hosted CI runners build
     and test, and show no window.
   - **An exception to core's local CI gate
     ([core ADR-0083](https://github.com/frostyard/core/blob/main/docs/adr/0083-run-the-ci-gate-locally-as-make-ci.md),
     baseline B19).** The Go module's tests on Windows and its build and
     tests on macOS run only in CI, in the `suite-windows` and
     `suite-macos` jobs. They need that operating system: Windows to run
     the tests, and a Mac with cgo for macOS. So no Linux machine can run
     them in `make ci`. Every other suite check is in `make ci`, and
     `make suite-cross` vets the module for Windows locally. The exception
     covers these 2 jobs only, and the maintainer approved it on
     2026-12-03.
7. **Its imports.** The Go module imports the standard library, Wails v3,
   godbus (for the portals on Linux) and its own packages. It never
   imports MyGo, NSGo, the root module or `workspaceui`, and they never
   import it. The web package's runtime dependencies are:
   - the Inter font;
   - for `./controls`, the controls' libraries
     ([ADR-0017](0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md));
   - React, react-dom, lucide-react and `@wailsio/runtime`, as optional
     peers.
   The look and `./theme` need none of them.
8. **The older kits retire with their last app.** `workspaceui` retires
   when Frostmail's NSGo client (`cmd/frostmail-nsgo`) is removed, its
   last user: frostnotes removed its own NSGo client on 2026-11-26
   (frostnotes ADR-0050). The MyGo kit at the root
   retires when ChairLift and the Firn GUI have moved. Each retirement is
   an ADR of its own.

## Consequences

- An app on Wails starts with a window that already follows the desktop:
  its frame, its title bar, its menus, the tray and the remembered size.
  It also starts with the shared look and controls, so its own code is
  its own pages.
- Frostmail is the first user. Each part that leaves its client is tested
  in the kit, and Frostmail's own tests (`make wails-live` among them) show
  that its client still works on it.
- This repository gains a cgo module and an npm package. Its gates and CI
  need GTK 4, WebKitGTK 6.0 and Node, which the MyGo kit's gates do not,
  plus runners for Windows and macOS. The root module's "no CGO" rule
  stays the root module's.
- lodge, frostnotes, frostmarks and Porter take their look from this
  repository instead of lodge's. lodge's shell loses its link to
  `../ui` and pins a tag like every other user.
- 2 halves in 1 tag: a release of either half moves both version numbers,
  even when one half did not change.
- 3 kits live here until the 2 older ones retire, each with its own tags.

## Alternatives considered

- **The look and the controls in lodge's package, and the shells and
  desktop integration here:** the kit would have 2 homes, 2 owners and 2
  release series, so a new screen could need a release of each.
- **The kit here, with the look left in lodge:** 1 kit, but the look and
  the parts on top of it would be versioned apart, and lodge's package
  would keep a desktop part, `WindowControls`, that lodge never draws.
- **Each app keeps its own shell and controls:** this is how lodge-ui
  began. Its ADR-0018 found the same parts written twice and already
  drifting.
- **A new repository for the suite kit:** this repository already holds
  frostyard's desktop kits, their look and their rules. A new one would
  repeat its gates.

## References

- Shapes: [the suite design](../design/suite.md) and [the web package spec](../specs/suite-web.md)
- Builds on: [ADR-0004](0004-extract-the-ui-kit-into-its-own-module.md),
  [ADR-0005](0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md),
  [ADR-0008](0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md),
  [ADR-0012](0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md),
  [ADR-0014](0014-hold-the-nsgo-kit-as-a-second-module.md),
  [lodge ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md),
  [frostmail ADR-0066](https://github.com/frostyard/frostmail/blob/main/docs/adr/0066-draw-the-desktop-app-in-a-wails-window.md)
- The look's palette: [ADR-0016](0016-the-suite-draws-the-web-looks-palette.md)
- The controls: [ADR-0017](0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)
- Moves lodge's package: [lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md)
