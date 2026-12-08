# Changelog

Every release of `@frostyard/frostui`, newest first. Before 1.0, a token
value change is a minor and is named here; a new token is a minor; a removed
or renamed token is a major ([the spec](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md#rules)).
Dates are the commits' dates. From 0.8.0 a release is a suite tag
`suite/vX.Y.Z`; before it, a lodge tag `ui/vX.Y.Z`.

## 0.12.0 (2026-12-08)

### Added

- The Go package `github.com/frostyard/frostui/suite/desktop` adds
  `desktop.New(Options)` and `App()` for app-owned Wails services.
  `Open` creates or raises role windows with app routes and page data.
  `Role.Many` enables multiple windows, keyed by the app, and
  `Role.ClosesWith` names an owner role for dependent closures.
  `Options.OnSecondLaunch` receives the complete argument list.
  One singleton with `Role.KeepSize` restores size and maximized state
  from Frostmail-compatible JSON at `Options.WindowStatePath`.
  `WindowContext` and `AwaitWindowContext` expose the lifetime of an
  owned window. A duplicate open during creation returns
  `ErrWindowOpening`.
  ([#218](https://github.com/frostyard/frostui/pull/218),
  [#221](https://github.com/frostyard/frostui/pull/221))
- App assets use the app-source content security policy (CSP) alongside
  `Options.AdditionalCSP`. Each `AppRoute` sets its own CSP.
  On GTK 4 Linux builds with cgo, WebKitGTK restricts navigation to the
  app origin and refuses new WebView windows. Non-production builds can
  also allow the origin in `Options.DevelopmentURL`. On those GTK builds,
  native new-window requests and Wails browser opens require a completed
  press in the originating view and an allowed scheme (`http`, `https`,
  `mailto` or one in `Options.OpenSchemes`) before dispatch to the system
  handler. Outside development-URL mode, those views use a loopback proxy
  that forwards nothing, installed before the first page.
  `Options.SinkObserver` lets tests observe connections to the sink.
  Other builds, including Windows and macOS, still enforce CSP on assets
  and routes. `desktop.New` rejects routes marked `AppRoute.Untrusted`
  on those builds.
  ([#219](https://github.com/frostyard/frostui/pull/219),
  [#226](https://github.com/frostyard/frostui/pull/226))
- The Go package `github.com/frostyard/frostui/suite/bridge` adds
  `bridge.Register` and `bridge.Dialer` for page-to-daemon streams.
  Each stream calls the app's dialer once for its owning role window and
  moves opaque LF-framed lines in both directions, with an app-set
  payload limit. The bridge closes both ends on teardown, including
  when the window closes. Reopening a stream is up to the app.
  ([#221](https://github.com/frostyard/frostui/pull/221))
- `DesktopProvider` selects the Wails adapter in a top-level Wails
  window when its runtime initializes. Injected adapters take priority,
  and browsers and Lodge frames use the browser adapter by default.
  The named `Desktop` service scopes calls to the originating role
  window. Minimize, maximize or restore, and close work across supported
  Wails platforms. On GTK 4 Linux with cgo, `Options.CSD` enables
  client-side decorations, GTK's caption layout and double-click
  settings, and the compositor's window menu. GTK popovers return a
  selected ID or null on dismissal or without native support. WebKitGTK
  uses the desktop's spelling languages. On Linux, apps can opt into
  rendering workarounds with `Options.WebKit` (`WebKitWorkarounds`).
  ([#224](https://github.com/frostyard/frostui/pull/224),
  [#228](https://github.com/frostyard/frostui/pull/228))
- The Go desktop reads the Linux settings portal's scheme and accent.
  The web provider applies the accent only when a supported foreground
  reaches 4.5:1 contrast. Apps can set light or dark for all role windows via
  `Options.Scheme`, `Desktop.SetScheme` in Go or `setScheme` on the
  web. Reset follows the desktop, with the page's system preference as
  fallback. Apps own persistence, and Lodge controls its own frames.
  ([#224](https://github.com/frostyard/frostui/pull/224),
  [#228](https://github.com/frostyard/frostui/pull/228),
  [#237](https://github.com/frostyard/frostui/pull/237))
- GTK 4 Linux with cgo adds tray menu, count and activation callbacks via
  `TrayCallbacks` and `RefreshTray`. `TrayCallbacks.Icon` requires a PNG
  for a tray item. `Role.CloseToTray` hides a window only while a desktop
  host has registered the app's tray item. Without
  that host, closing the same window requests an app quit. Native
  notifications use app-chosen notification IDs and plain text.
  `NotificationCallbacks` can supply a desktop app ID and handles
  clicks with both IDs.
  ([#234](https://github.com/frostyard/frostui/pull/234))
- The desktop service binds open and save file choosers to the calling
  role window. GTK 4 Linux with cgo adds native `ask` and `warn` with
  Cancel as the default and on Escape, and typed local `FileDrop` events
  for windows with `Role.FileDrop`. `launch` accepts exact desktop
  entry IDs from `Options.LaunchIDs`. Linux printing uses the page's
  `window.print()` fallback. On builds without native support, popovers
  return null, native questions
  cancel, native drops are unavailable, and launch and notification
  requests fail.
  ([#228](https://github.com/frostyard/frostui/pull/228),
  [#234](https://github.com/frostyard/frostui/pull/234),
  [#237](https://github.com/frostyard/frostui/pull/237))
- Close requests carry an ID and a kind for title-bar, compositor,
  dependent, app or system quit. Only windows with `Role.MayRefuseClose`
  can refuse. `Options.QuitTimeout` defaults to 10 seconds, and
  `Options.QuitParticipants` is reserved.
  A quit waits for all required approvals before closing any window.
  A timeout refuses, a gone window counts as agreed, and hiding to
  the tray skips negotiation. An opted-in dependent window can refuse
  its own close when its owner closes.
  ([#241](https://github.com/frostyard/frostui/pull/241))
- On GTK 4 Linux builds with cgo, system logout negotiation depends on
  a supported session bus and Inhibit portal (version 3 or later).
  The kit requests a best-effort hold, waits up to 500 ms for its handle
  and attempts to answer Query End within one second of receipt,
  independently of window votes. On agreement it releases its holds
  and quits after the answer completes or permanently fails. On refusal
  or timeout it requests another bounded hold with the refusal reason.
  A portal handle confirms a request was made. The desktop decides
  whether logout pauses.
  ([#246](https://github.com/frostyard/frostui/pull/246),
  [#247](https://github.com/frostyard/frostui/pull/247),
  [#251](https://github.com/frostyard/frostui/pull/251))

### Changed

- The web `Desktop` interface now requires `print`, `openFile`, `saveFile`,
  `onFileDrop`, `launch`, `notify` and `setScheme`. Injected 0.11.0 custom
  adapters and test doubles must implement all seven methods. The
  `./desktop` entry point adds the `FileDrop`, `NotificationRequest`,
  `OpenFileRequest` and `SaveFileRequest` types. `Chrome` adds optional
  `accent`, `scheme` and `nativeDoubleClick` fields.
  ([#228](https://github.com/frostyard/frostui/pull/228),
  [#234](https://github.com/frostyard/frostui/pull/234),
  [#237](https://github.com/frostyard/frostui/pull/237))
- `TitleBar` lets the native host handle double-click when chrome reports
  `nativeDoubleClick`, so GTK handles the title-bar gesture once.
  Caption buttons still send their commands through the adapter.
  ([#224](https://github.com/frostyard/frostui/pull/224),
  [#228](https://github.com/frostyard/frostui/pull/228))
- In a desktop window, `Wizard` now shows the app's running-step
  refusal reason and returns it to Go with the close request's ID.
  ([#241](https://github.com/frostyard/frostui/pull/241))
- The Go suite adds direct dependencies on `github.com/wailsapp/wails/v3`
  v3.0.0 and `github.com/godbus/dbus/v5` v5.2.2. The web package adds
  `@wailsio/runtime` ^3.0.0 as an optional peer. The adapter imports the
  host-served `/wails/runtime.js` in a top-level Wails window,
  independently of the npm peer.
  ([#218](https://github.com/frostyard/frostui/pull/218),
  [#224](https://github.com/frostyard/frostui/pull/224),
  [#228](https://github.com/frostyard/frostui/pull/228))
- Desktop appearance can now set the existing theme and accent tokens
  at runtime. Published CSS and token definitions are unchanged.
  ([#228](https://github.com/frostyard/frostui/pull/228),
  [#237](https://github.com/frostyard/frostui/pull/237))
- The repository-root `NOTICE` credits Frostmail's MIT-licensed Wails
  client and Brian Ketelsen for the adapted Linux window and menu code.
  ([#224](https://github.com/frostyard/frostui/pull/224))

## 0.11.0 (2026-12-06)

### Added

- The framework-free `./desktop` entry point provides the browser desktop
  adapter, including app-owned confirmation and typed close requests.
  `DesktopProvider`, `useDesktop` and `useChrome` are available from
  `./controls`. ([#199](https://github.com/frostyard/frostui/pull/199))
- Import `TitleBar` and its public `TitleBarProps` type from `./controls`.
  On desktop, caption buttons follow the adapter's chrome layout, and a
  double-click on passive content dispatches the adapter's configured
  window action. The browser adapter omits caption buttons. Import
  `./controls.css` for the desktop drag region. The stylesheet marks the
  bar with `--wails-draggable: drag` and sets `--wails-draggable` to
  `no-drag` on interactive children such as buttons, links and inputs.
  Put `data-title-bar-no-drag` on custom controls to keep their pointer
  input and exclude them from drag and double-click handling. Adapter and
  CSS tests cover these rules. Native pointer behavior remains unverified.
  ([#200](https://github.com/frostyard/frostui/pull/200))
- `PaneWorkspace` adds a title-bar toolbar with an app-owned sidebar and
  resizable panes. In narrow windows, the toolbar opens the sidebar and
  panes as named sheets that return focus to their own buttons. Import
  it from `./controls` and its styles from `./controls.css`.
  ([#204](https://github.com/frostyard/frostui/pull/204))
- `CommandCenter` and `ConsoleView` are available from `./controls` with
  styles in `./controls.css`. The shell provides a title bar, a command
  palette that compacts in narrow windows, toolbar actions and a main
  menu, a navigation rail, a resizable console and a status bar. Apps can
  rebind the default Ctrl+K and Ctrl+J shortcuts. The console filters
  lines by level and text, follows new output, copies filtered output
  and calls the app to clear the log.
  ([#206](https://github.com/frostyard/frostui/pull/206))
- The Go package `github.com/frostyard/frostui/suite/jobs` adds a serial
  batch queue via `jobs.New`, with `Enqueue`, `CancelAll`, `Snapshot` and
  `ClearConsole`. Jobs report progress and leveled logs, panics become job
  errors, and `CancelAll` spares a running unstoppable job.
  `jobs.WailsEmitter` wraps the app's `app.Event.Emit` callback to send
  sequenced `suite:jobs` events (`jobs.EventName` in Go and
  `jobsEventName` in `./controls`). On the web, `JobsSource` uses the
  app's `JobsTransport` to read a snapshot first and request another
  when it detects a gap. `JobCard` renders job status and progress. Both
  are available from `./controls`.
  ([#213](https://github.com/frostyard/frostui/pull/213))
- `Wizard` from `./controls`, styled by `./controls.css`, provides a
  step rail, page header, hero, step dots and Back, Next and Cancel
  controls for app-owned pages and values. It awaits the app's Next and
  Cancel decisions and shows the validation refusal reason. Running
  steps disable footer actions and refuse Desktop close requests with
  the app's supplied reason.
  ([#208](https://github.com/frostyard/frostui/pull/208),
  [#209](https://github.com/frostyard/frostui/pull/209))

## 0.10.0 (2026-12-06)

### Added

- The opt-in `./controls` entry point adds form controls `Field`, `Input`,
  `TextArea`, `Checkbox`, `Switch`, `RadioGroup` and `Select`.
  ([#150](https://github.com/frostyard/frostui/pull/150))
- `Dialog`, `Sheet`, `Drawer` and `ConfirmDialog` add themed modal and
  confirmation surfaces with managed focus and app-owned actions.
  ([#151](https://github.com/frostyard/frostui/pull/151),
  [#152](https://github.com/frostyard/frostui/pull/152),
  [#156](https://github.com/frostyard/frostui/pull/156))
- `DropdownMenu`, `ContextMenu` and `Tooltip` add keyboard-accessible
  menus and help for controls. Menus use the new `--radius-menu-row` token.
  ([#160](https://github.com/frostyard/frostui/pull/160),
  [#161](https://github.com/frostyard/frostui/pull/161))
- `Toast` and `Alert` surface timed notifications and inline messages.
  `Empty`, `Loading`, `Problem`, `Spinner`, `Progress`, `Badge`, `Avatar`
  and `CodeBlock` cover common states and small display elements.
  ([#163](https://github.com/frostyard/frostui/pull/163),
  [#166](https://github.com/frostyard/frostui/pull/166))
- `Tabs`, `ToggleGroup` and `SearchField` add tab navigation, grouped
  choices and search with a clear button. `Resizable` takes app-supplied
  pane percentages, offers named keyboard handles and reports resize
  requests. `SourceList` supports labeled sections, item counts and
  app-owned selection.
  ([#169](https://github.com/frostyard/frostui/pull/169),
  [#171](https://github.com/frostyard/frostui/pull/171))
- `CommandPalette` supports ranked commands and app-provided results.
  `Combobox` adds single-choice autocomplete. `filterCommands`, `match`
  and `rank` are available from `./controls` for app-owned ranking.
  ([#186](https://github.com/frostyard/frostui/pull/186))
- `Card`, `PageHeader`, `SectionHeader`, `KeyValues`, `Collapsible`,
  `CommandRow` and `SwitchRow` provide reusable content and settings rows.
  `SettingsLayout` adds searchable settings navigation, and `Toolbar`
  moves actions that do not fit into an overflow menu.
  ([#175](https://github.com/frostyard/frostui/pull/175),
  [#188](https://github.com/frostyard/frostui/pull/188),
  [#182](https://github.com/frostyard/frostui/pull/182))
- The opt-in `./keymap` entry point provides shortcut parsing, matching
  and display without React. `ShortcutHelp` lists an app's bindings by
  group. `StepList`, `ConnectionStatus`, `ConnectingScreen`, `StatusBar`
  and `StatusBarItem` show progress and connection state.
  ([#174](https://github.com/frostyard/frostui/pull/174),
  [#178](https://github.com/frostyard/frostui/pull/178))
- The `Button` keyboard focus outline now uses a 2 px width from
  `--focus-ring-width`. Its offset moves from zero to 2 px through
  `--focus-ring-offset`.
  ([#162](https://github.com/frostyard/frostui/pull/162))
- Installing the package adds `cmdk` 1.1.1 for `CommandPalette` and the
  exact `react-resizable-panels` 4.27.0 pin for `Resizable`. Their code is
  used through the opt-in `./controls` entry point. The package ships
  their MIT notices in `LICENSES/cmdk.txt` and
  `LICENSES/react-resizable-panels.txt`. `LICENSES/cmdk-dependencies.txt`
  covers the Radix modules and utilities retained through cmdk in the
  gallery's production browser bundle.
  ([#186](https://github.com/frostyard/frostui/pull/186),
  [#171](https://github.com/frostyard/frostui/pull/171))

## 0.9.0 (2026-12-04)

### Added

- Opt-in `./controls.css` bridge and `./controls` entry point for Base UI.
  The bridge maps control styles to suite tokens, and the provider keeps
  portals in the app theme. Base UI stays outside the CSS and `./theme`
  import graph. Installing the package adds `@base-ui/react` 1.9.0. The
  package manager may resolve Base UI's required React and React DOM
  peers even for look-only use. The package ships the Base UI and shadcn
  MIT notices in `LICENSES/base-ui.txt` and `LICENSES/shadcn-ui.txt`.
  ([#132](https://github.com/frostyard/frostui/pull/132))
- Accessibility tests run axe-core over rendered controls and their
  portals. A production bundle test checks that look-only imports exclude
  React, Base UI and Wails.
  ([#134](https://github.com/frostyard/frostui/pull/134))
- `--danger`, `--warning` and `--success`, each with a `-contrast`
  foreground for text on that color.
- `--accent-contrast-muted` for secondary and tertiary text on the
  suite accent, and `--radius-control` for the existing default control
  radius. Released token values are unchanged.
  ([#137](https://github.com/frostyard/frostui/pull/137))
- Shared Base UI `Button` with default, primary, quiet, danger and icon
  variants, native form semantics and visible keyboard focus.
  ([#139](https://github.com/frostyard/frostui/pull/139))
- Linux Wails gallery with light and dark real-window captures and
  WebKitGTK content-policy checks for Frostmail and Lodge.
  ([#140](https://github.com/frostyard/frostui/pull/140))
- Hosted Windows and macOS jobs vet and test the suite modules and build
  the production Wails gallery and Vite frontend. Real-window verification
  covers WebKitGTK on Linux. WebView2 and WKWebView runtime verification
  is outside the native build checks.
  ([#144](https://github.com/frostyard/frostui/pull/144))

## 0.8.0 (2026-12-03)

- Moved from lodge: the package is `@frostyard/frostui` in frostui's
  `suite/web`, released with the suite as `suite/v0.8.0`. The look, every
  export path, the React API and the token values are 0.7.0's, unchanged;
  an app changes only the dependency's name and source. Lodge's MIT
  `LICENSE` and the Inter OFL-1.1 `NOTICE` now ship with the package.

## 0.7.0 (2026-11-10)

- The text tokens reach a contrast of 4.5:1 on each of the four surfaces,
  in the light and in the dark, as WCAG 2.x asks of body text
  ([ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)).
  `--text-secondary` is `#5b5b60` in the light (was `#6e6e73`) and
  `#aaaaaf` in the dark (was `#a1a1a6`); `--text-tertiary` is `#6c6c71` in
  the light (was `#a1a1a6`) and `#95959a` in the dark (was `#6e6e73`). The
  lowest of the new ratios is 4.67:1. `--text-primary` keeps its value: its
  lowest ratio is 12.80:1.
- `--text-secondary` moves with `--text-tertiary`, because the old
  secondary was 4.54:1 on the light sidebar, so a tertiary at 4.5:1 or more
  had no room below it. Both schemes now keep a step of about 1.29:1
  between secondary and tertiary, and primary > secondary > tertiary holds
  on every surface.
- `test/contrast.test.ts` computes each ratio and fails under 4.5:1, naming
  the scheme, the token, the surface and the ratio.
- A token value change only; no class name and no component changed. Before
  1.0 such a change is a minor. `--badge-text` keeps its value and its old
  contrast.

## 0.6.1 (2026-11-08)

- `Menu` is bounded to the window: the popup and each submenu get a maximum
  height of the window's height less 4px at each edge, and scroll, so a long
  menu no longer runs out of the window. The arrow keys scroll the
  highlighted row into view, which needs no focus. An app can drop its own
  workaround for a menu taller than the window.

## 0.6.0 (2026-10-22)

- `WindowControls`: the window's 3 buttons, Minimize, Maximize or Restore,
  and Close, which frostmail and frostnotes drew each their own way. The
  default platform, `"linux"`, draws what they drew (a `flex shrink-0
  items-center gap-1` row of 28px `IconButton`s), so an app that moves to it
  looks the same. `platform="windows"` draws flat caption buttons, 46px wide
  and the row's height, with Windows' own red (`#c42b1c`) for Close on hover.
  `WindowCommand`, `WindowPlatform` and `windowPlatform()` come with it.
- `Prompt`, from frostnotes: the shared modal frame of a quick switcher, a
  command palette and a chooser, with `highlight`, `PromptMods`,
  `PromptInstruction` and `PromptRange`. The footer's size is written out
  (`text-[11px]/[14px]`) because `text-status` is frostnotes' type role, not
  the package's. It portals onto the body, so it needs react-dom.

## 0.5.0 (2026-10-21)

- The accent is frostyard's cold blue
  ([ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md)): a
  value change of `--accent`, `--accent-contrast` and `--focus-ring`, light
  and dark. `--flag-5` keeps its own value. Tokens only; no class or
  component changed.

## 0.4.0 (2026-10-21)

- `Sheet` takes `ariaLabel` to be named without a heading (the type requires
  a `title` or an `ariaLabel`), `role` (`"dialog"` or `"alertdialog"`) and
  `portal` (render onto the body, for a frame inside a scroll or overflow
  container). Every default is 0.3.0's behaviour.
- A `Menu` row is named by its label alone; `aria-keyshortcuts` carries its
  keys in ARIA's form when each part has a name there.

## 0.3.0 (2026-10-21)

- `Menu`: frostmail's context menu and frostnotes' menu merged into one. It
  has items (with an icon, a check mark, keys and a disabled state),
  separators and submenus, the keyboard, an outside press that closes it,
  focus that goes in and returns, and the narrow window's sheet form. It
  portals onto the body, so react-dom is an optional peer.

## 0.2.0 (2026-10-21)

- `Sheet` options: `width`, `className`, `showClose`, `closeOnOverlay`,
  `initialFocus` and `titleClassName`. Every default is 0.1.0's behaviour.

## 0.1.0 (2026-10-21)

- The first release: the design tokens (frostmail's values, unchanged), the
  Tailwind v4 theme over them, the base layer, Inter, `./theme`, and the
  React primitives `IconButton`, `Splitter`, `Sheet`, `useNarrow` and `cx`.
