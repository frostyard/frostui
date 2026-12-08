# Spec: the suite web package, `@frostyard/frostui`

What `suite/web/` exports, and the rules an app that consumes it must keep.
Its consumers: frostmail, frostnotes, frostmarks, Porter and lodge's shell,
each of which bundles its own copy at build time.

Rationale: [the suite's Wails kit ADR](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md)
and [lodge ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md). Where
it fits: [the suite design](../design/suite.md).

**Status:** version 0.8.0, written on 2026-12-03. The
[changelog](../../suite/web/CHANGELOG.md) has every version. 0.1.0 carries
frostmail's values unchanged, so an app that moves to it looks the same;
0.2.0 adds the Sheet's options; 0.3.0 adds `Menu`; 0.4.0 adds the Sheet's
`ariaLabel`, `role` and `portal`; 0.5.0 makes the accent frostyard's cold
blue ([ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md));
0.6.0 adds `WindowControls` and `Prompt`; 0.6.1 bounds `Menu` to the window;
0.7.0 makes the text tokens reach 4.5:1 on every surface
([ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md));
0.8.0 moves the package from lodge to frostui's `suite/web`, unchanged.

## Interface

### Exports

| Export | File | React needed |
| --- | --- | --- |
| `@frostyard/frostui/tokens.css` | `src/tokens.css` | no |
| `@frostyard/frostui/accents.css` | `src/accents.css` | no |
| `@frostyard/frostui/theme.css` | `src/theme.css` | no |
| `@frostyard/frostui/controls.css` | `src/controls.css` | no |
| `@frostyard/frostui/base.css` | `src/base.css` | no |
| `@frostyard/frostui/fonts.css` | `src/fonts.css` | no |
| `@frostyard/frostui/theme` | `src/theme.ts` | no |
| `@frostyard/frostui/keymap` | `src/keymap.ts` | no |
| `@frostyard/frostui/desktop` | `src/desktop/index.ts` (desktop contract and browser adapter) | no |
| `@frostyard/frostui/react` | `src/react/index.ts` | yes |
| `@frostyard/frostui/controls` | `src/controls/index.tsx` | yes |

The package is ESM source that an app's bundler compiles. Its runtime
dependencies are `@fontsource-variable/inter`, `@base-ui/react@1.9.0`
`cmdk@1.1.1` and `react-resizable-panels@4.27.0`. The three control
dependencies are exact pins imported through `./controls`. The legacy
`./react` keeps its existing optional peers (`lucide-react` ^1,
`react` ^19 and `react-dom` ^19). An app using `./controls` supplies
React and React DOM ^19. The CSS, `./theme`, `./keymap` and `./desktop` require no React.
`@wailsio/runtime` ^3 is an optional peer; the Wails adapter loads the copy
served by the host only inside a top-level Wails window.

`test/exports.test.ts` holds the export contract:

- `./react`'s names and types equal lodge-ui 0.7.0's, against the committed
  snapshot in `test/api-snapshot.json`, generated from lodge's immutable
  `ui/v0.7.0` tag (`6217d07b`) with `tsc --declaration`; the imported
  bytes and the frozen lockfile come from the later approved cut;
- every export path above is kept, and each one points at a file that exists;
- the pack keeps the 0.7.0 paths and the suite's `LICENSE` and `NOTICE`.
  P2-S1 adds `src/controls.css`, `src/controls/index.tsx`,
  `src/controls/UPSTREAM.md`, `LICENSES/shadcn-ui.txt` and
  `LICENSES/base-ui.txt`. P2-S4 adds `src/controls/Button.tsx`. P3-S1 adds the form controls
  and their shared styles and portal implementation under `src/controls/`.
  The package-file snapshot tracks subsequent controls in `controlsPackedFiles`
  and the standalone entry points in `keymapPackedFiles` and `desktopPackedFiles`.

### Desktop

[Phase 4, P4-S1](../plans/suite.md#phase-4--the-shells-medium) implements
the browser side of the [desktop design](../design/suite.md#desktop-integration).
[Phase 5, P5-S4 through P5-S5b](../plans/suite.md#phase-5--linuxs-desktop-large)
connect the adapter to the [named Desktop service](suite.md#desktop).
The public `./desktop` subpath exports `Desktop`, its request, answer and
chrome types, and `createBrowserDesktop(options?)`. It uses plain
TypeScript and has no React or Wails runtime imports.

| Desktop member | Contract |
| --- | --- |
| `isDesktop()` | Returns true only for the Wails adapter. It returns false in a browser or embedded frame. |
| `chrome()`, `onChromeChange(listener)` | Read a snapshot and subscribe to changes. The snapshot keeps its identity until the chrome changes, and a listener reads the updated snapshot. The subscription returns an unsubscribe function. |
| `window(command)` | Accepts `minimize`, `toggleMaximize`, `close` and `windowMenu` (with a viewport point). Each command is a no-op in a browser. |
| `popupMenu({ x, y, items })` | Takes a viewport point and a list of items with IDs, labels and optional disabled state. Answers with the selected ID or `null`. The browser and Windows Wails adapters answer `null` so the app can show `DropdownMenu`. |
| `ask(request)`, `warn(request)` | Take a title, optional description and optional confirm and cancel labels. GTK 4 Linux uses its native dialog. Browser confirmation answers `"affirm"` only after the app's callback resolves true, and `"cancel"` when it resolves false or is absent. Cancel is the default and Escape cancels. |
| `print()` | Ask the native service to print. Use `window.print()` in the browser or when the service reports that it showed no dialog. |
| `openFile(request?)`, `saveFile(request?)` | Take an optional title and starting directory; save also takes an optional filename. Return the selected path or `null` on cancellation or in a browser. |
| `onFileDrop(listener)` | Subscribe to native `FileDrop` events with `paths: readonly string[]` for this opted-in Linux role window. Returns an unsubscribe function. The browser does not deliver native drops. |
| `launch(id)` | Launch an app by its exact, configured desktop entry ID. Rejects when the ID is refused or cannot be launched, including in browsers. |
| `setScheme(scheme)` | Select `"light"` or `"dark"` across the app's Wails windows, or pass `null` to follow the desktop again. No-op in the browser or a Lodge frame. |
| `notify({ id, title, body? })` | Post a notification with the given app-defined ID, title and optional plain-text body. Native click handling belongs to the Go app. The promise rejects when notification support is unavailable, including in browsers. |
| `onCloseRequest(listener)`, `answerClose(answer)` | Listen for requests and answer with the matching numeric ID and an `allow` or `refuse` kind. A refusal can carry a reason. `onCloseRequest` returns an unsubscribe function. |

Wails delivers requests only to the opted-in role window that can answer
them. Its adapter forwards the answer, including any refusal reason, to
that window's `Desktop` service. IDs for previous requests have no effect.
The `systemQuit` kind is supported by the adapter, but no native route
sends it yet.

`Chrome` has a platform, ordered `layout.left` and `layout.right` button
lists, `maximized` state, a `doubleClick` action and a `windowMenu` flag.
The browser snapshot has empty button lists, a null double-click action
and no window menu. Wails snapshots may also contain the portal's accent
and the effective scheme. `nativeDoubleClick` means the host handles the title-bar
gesture itself; `TitleBar` then leaves it to the host without suppressing
caption button commands.

The `BrowserDesktop` returned by `createBrowserDesktop` also exposes
`requestClose(kind)` to exercise page policy in a browser fixture.
It delivers `titleBar`, `compositor`, `dependent`, `appQuit` or
`systemQuit` requests with IDs that increase on each adapter instance.
Each promise resolves with the first answer for its ID. Unknown and
already answered IDs are ignored. A request with no listener, or one
still pending after the last listener unsubscribes, resolves with a
refusal. Otherwise, the browser fixture waits for the page's answer.
The result is available to the fixture without closing the browser.

In `./controls`, `DesktopProvider` prefers an injected `desktop`, then the
Wails adapter when the top-level runtime initializes, otherwise the
browser adapter. `useDesktop()` reads the nearest provider,
and `useChrome()` reads its current chrome and follows changes, replacing
its subscription when the adapter changes. For the default browser adapter,
the app mounts its own `ConfirmDialog` under `ControlsProvider` and supplies
its ref as `confirmDialog`. The dialog keeps Cancel as its initial focus
and Escape cancels. The app decides what to do with the answer. An absent
host yields `"cancel"`. The gallery injects fixed Linux layouts through
the provider using `?chrome=close-only`, `?chrome=right` or `?chrome=left`.

The default Wails provider applies the effective scheme as `data-theme`
and removes the attribute when no scheme is available, so the system
media query applies. In a Lodge frame, Lodge remains in control of the
document's scheme.
It replaces the accent, accent foreground and focus ring only if `#ffffff`
or `#02131f` reaches at least 4.5:1 on the desktop accent. Otherwise the
kit palette remains in place. The controls token bridge uses the same
accent and focus tokens; the set of aliases does not change.

### TitleBar

[`TitleBar`](../design/suite.md#shells) implements
[P4-S2](../plans/suite.md#phase-4--the-shells-medium) in `./controls`.
It wraps a title or toolbar passed as children and reads the current chrome
from its `DesktopProvider`. It draws the left and right lists in order,
using physical sides. Maximize becomes Restore while maximized. Each
caption button sends its window command through the adapter. Windows uses
flat `WindowControls` caption buttons on the sides specified by the layout.
When space runs short, the other caption buttons shrink to keep Close visible
on its specified side. Browser chrome has no caption buttons or window gestures.

The desktop bar is a window drag surface through the inherited
`--wails-draggable` CSS property in `./controls.css`. A primary double
click on its passive surface sends the action in `chrome.doubleClick`
when present. A right click on Windows' passive title bar opens the system
menu. Window buttons, links, form controls, and focusable or editable
content stay interactive and outside these gestures. App-defined
controls can mark a subtree with `data-title-bar-no-drag`.

### PaneWorkspace

[`PaneWorkspace`](../design/suite.md#shells) implements
[P4-S3](../plans/suite.md#phase-4--the-shells-medium) in `./controls` and
exports its `PaneWorkspaceProps` and `PaneWorkspacePane` types there.
Mount it under `DesktopProvider` and `ControlsProvider`, import
`controls.css`, and place it in a sized layout so the split group can fill
the workspace below the title bar. An optional `className` styles its root.

Pass app-owned `toolbar` content for [TitleBar](#titlebar), a `sidebar` and
an ordered list of `panes`. The sidebar and each pane use a
`PaneWorkspacePane`, which adds a localized `label` to the
[ResizablePane contract](#resizable-and-sourcelist). Use unique stable IDs
across the sidebar and panes, and include the sidebar's percentage in the
total of 100. The app supplies the contents, such as a `SourceList` in the
sidebar. Above 599 px the sidebar and panes appear inline in one horizontal
`Resizable` group, starting with the sidebar. The app owns sizes, minimums,
resize labels and `onSizesChange` as it does with `Resizable`.

At 599 px and below, the title bar keeps the app toolbar and adds a
button for the sidebar and each pane. The pane's `label` names its
button and [Sheet](#sheet-and-drawer), and the app supplies the localized
`closeLabel` used in each sheet. Sheet dismissal returns focus to its own
button. The same window query as [`./theme`](#theme) switches presentation
live. A pane mounts inline in wide mode or inside its opened sheet in
narrow mode. Switching mode closes the sheets and remounts pane content
as it is presented. Keep any state that must survive this change in the app.

### CommandCenter

`CommandCenter` and `CommandCenterProps` are exported from `./controls`.
The shell implements [P4-S4](../plans/suite.md#phase-4--the-shells-medium)
and the [suite shell design](../design/suite.md#shells). Mount it under
`DesktopProvider` and `ControlsProvider`, import `controls.css`, and give
the shell a sized layout. An optional `className` styles its root.

- The [TitleBar](#titlebar) holds `brand`, the palette trigger, optional
  `actions` ([Toolbar props](#toolbar)), an optional console toggle and
  `menu` (the main menu's label, items and selection callback), in that
  order. The shell supplies the menu trigger and open state.
- `palette` takes [CommandPalette](#command-palette-and-autocomplete)
  content and labels. The shell owns the trigger, open state and fallback
  focus. `paletteLabel` names both forms of the trigger and defaults to
  “Search or run a command.” Below 180 CSS pixels of room after the brand
  and trailing controls, the field becomes an icon button in the same
  position. Both forms use the same button, tooltip and
  `aria-keyshortcuts`. Closing the palette returns focus to this button.
  [ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md) gives
  the fitting rule.
- `rail` takes [SourceList](#resizable-and-sourcelist) props, including
  page counts and app-owned selection. `railFooter` is optional content
  below the rail. `children` is the page in the main landmark. `status`
  takes [StatusBar](#status) props.
- Pass `console` with [ConsoleView](#consoleview) props to enable a
  console below the page in a vertical [Resizable](#resizable-and-sourcelist)
  group. It starts closed and takes 30% of the split on first open.
  The shell retains its last size. The page stays mounted, and each
  open mounts a fresh console view over the app's current lines.
  `consoleResizeLabel` names the keyboard-operable separator. The console's
  close button returns focus to its top-bar toggle, as does a shortcut
  that closes it while focus is inside the console.
- The shell handles window keydowns. `shortcuts.palette` defaults to
  `Ctrl+K` and `shortcuts.console` to `Ctrl+J`. Either accepts chord
  text or a `KeyChord`. An invalid chord has no key binding. If the
  chords overlap, the palette wins. Matching and hints use the
  [key map](#key-map-and-shortcuthelp). `shortcuts.platform` defaults
  to the desktop chrome's platform, with browsers treated as `other`.
  Apps may pass that platform and an optional `shortcuts.layout`.
  Editable controls and app editor scopes marked with
  `data-shortcut-editor` keep their keys, following
  [ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md).
  Modal content, already handled events, repeats and IME composition
  also keep their keys. A window event is canceled only when a shell
  shortcut runs.

### Wizard

[`Wizard`](../design/suite.md#shells) implements the frame and behavior in
[P4-S6 and P4-S7](../plans/suite.md#phase-4--the-shells-medium) and
[P6-S0](../plans/suite.md#phase-6--windows-from-frostmails-client-medium). Import it,
`WizardProps`, `WizardAction` and `WizardDecision` from `./controls`, load
`controls.css`, and mount it under `DesktopProvider`. An optional
`className` styles the root.

Pass `windowTitle` for [TitleBar](#titlebar), `title` and optional
`description` for the page heading, and optional `hero` content above
the page's children. Supply meaningful alternative text for any
informative image in the hero.

Pass ordered [`StepList`](#status) steps with unique stable IDs and the
app's step states. `activeStepId` matches one visible step's ID. The rail
visually distinguishes that step and marks it with `aria-current="step"`.
Its dot uses `data-current` for the visual highlight. The rail and dots
are read-only. The app supplies localized `labels.steps` and
`labels.progress` for the lists. Optional `labels.stepStates` overrides
individual rail state labels. Omitted states use StepList's English labels.
The rail stacks above the page at frame widths of 599 CSS pixels or
less. The body scrolls between the title bar and footer in a sized
layout.

The app supplies the active page as children and keeps entered values
in its own state so it can restore them when going back. The frame
renders one rail and one footer from the app's props.

- In the default mode, the footer renders native Back, Next and Cancel
  buttons in that order with `labels.back`, `labels.next` and
  `labels.cancel`. Back calls `onBack`. Next calls `onNext` after optional
  `canAdvance()` allows it. Cancel calls `onCancel` after optional
  `canCancel()` allows it.
- With `actions`, the footer renders exactly the supplied native buttons
  in order. Each item has a unique stable `id`, localized `label`,
  `onSelect` callback and optional `guard` and `disabled`. An empty list
  renders zero buttons. Disabled actions stay visible and cannot run.
  This mode requires only the list labels and accepts the optional state
  labels. The default action handlers and guards belong to the default mode.
- Each guard returns or resolves to a `WizardDecision`, either
  `{ kind: "allow" }` or `{ kind: "refuse", reason?: string }`. A thrown
  or rejected guard leaves the app on its page. With no guard the
  corresponding action runs directly. The frame displays and announces a
  localized refusal reason from `canAdvance` or a custom guard. A new
  attempt using Next or a custom action, a page change or a running state
  change clears it.
- While any step has state `"running"`, or while any guard is pending, all
  footer buttons are disabled and no footer action can run. Changing
  `activeStepId` or entering or leaving the running state invalidates a
  pending answer. Unmounting discards it. On the same step, the footer
  stays locked until the guard settles. The frame applies a custom guard
  answer only if the committed action list still has an enabled action
  with the same ID.
- For each [Desktop close request](#desktop), the wizard answers the
  request's ID. It refuses while any step is running, passing the app's
  localized `runningReason` when supplied. It allows close while idle,
  including when a navigation guard is pending. Mount one close policy
  per adapter.
- When `activeStepId` changes, the frame focuses the enabled button
  identified by `focusActionId` in the committed page. The default
  buttons have IDs `back`, `next` and `cancel`. An absent, unmatched
  or disabled target sends focus to the page heading. The initial
  render leaves focus where the browser or app put it.

### ConsoleView

`ConsoleView`, `ConsoleViewProps`, `ConsoleLine` and `ConsoleLevel` are
exported from `./controls`. Use it inside [CommandCenter](#commandcenter)
or in its own sized container. It accepts app-owned `lines`, oldest
first, with unique stable string or numeric IDs. A line has a `level` and
`text` and may have a `source` and an app-formatted `time`.

- The levels are `debug`, `output`, `info`, `command`, `dry-run`,
  `warn` and `error`. The view starts with all levels offered and all
  except Debug selected. `offeredLevels` restricts the choices and
  the levels eligible to show. A line must match both a selected level
  and the trimmed, case-insensitive text query against its text or source.
- Follow starts on and scrolls to the newest shown line when that line
  changes. Turning Follow back on goes to the end immediately. The output
  region is keyboard-scrollable.
- Copy sends only the shown lines, in order, to `onCopy(text)` or the
  browser clipboard. Each line includes the optional time, the display
  level, the optional source in brackets, the original text and a
  trailing newline. Copy success or failure is announced.
  Clear calls `onClear()` for all app-owned output, even with filters
  applied. The app publishes the resulting lines.
- `title`, `subtitle`, `emptyNote` and `className` customize the pane.
  An optional `onClose` adds a close button. The view's line contract
  works with app data and is independent of the jobs transport.

### Jobs

`JobsSource`, `jobsEventName`, `JobCard` and their types are exported from
`./controls`. Create the source with a `JobsTransport` that reads a
[Go queue snapshot](suite.md#jobs) and subscribes to `jobsEventName`
(`suite:jobs`). For Wails, the app passes the event's `data` to the source
and implements `snapshot()` with its own binding.

- `source.subscribe(publish, onError?)` registers the event listener before
  requesting the snapshot. It publishes that snapshot first and then each
  contiguous update. On a sequence gap it asks for another snapshot and
  applies buffered updates newer than the response in order. It ignores
  duplicate and superseded events and retains only the newest console lines
  up to the snapshot's `lineLimit`.
- Each call has its own subscription. Its returned function can be called
  repeatedly to unsubscribe, and late events and replies for that subscription
  are ignored. An older reply cannot roll state back. A failed snapshot read
  reaches `onError` if supplied. After a failed refresh, the source still
  applies any contiguous buffered updates. New events can trigger another read.
- A snapshot's `lines` can be passed directly to [ConsoleView](#consoleview).
  Use the queue's clear binding for `onClear`.
- `JobCard` takes a `JobView` and an optional `className`. Its group is
  labelled by the job title, with visible state, status and any error.
  A running job has a named progress bar showing its percent complete.
  Unknown progress (`fraction: -1`) is indeterminate.

### Controls bridge

[ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)
sets the [controls design](../design/suite.md#controls).
[Phase 2, P2-S1](../plans/suite.md#phase-2--the-ground-for-the-controls-medium)
starts the bridge with released look tokens under
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md).

| Bridge variable | Suite token | Tailwind theme variable |
| --- | --- | --- |
| `--ui-backdrop` | `--backdrop` | `--color-ui-backdrop` |
| `--ui-badge` | `--badge-bg` | `--color-ui-badge` |
| `--ui-background` | `--bg-window` | `--color-ui-background` |
| `--ui-code` | `--bg-code` | `--color-ui-code` |
| `--ui-foreground` | `--text-primary` | `--color-ui-foreground` |
| `--ui-primary` | `--accent` | `--color-ui-primary` |
| `--ui-primary-foreground` | `--accent-contrast` | `--color-ui-primary-foreground` |
| `--ui-destructive` | `--danger` | `--color-ui-destructive` |
| `--ui-destructive-foreground` | `--danger-contrast` | `--color-ui-destructive-foreground` |
| `--ui-ring` | `--focus-ring` | `--color-ui-ring` |
| `--ui-border` | `--separator` | `--color-ui-border` |
| `--ui-field` | `--text-tertiary` | `--color-ui-field` |
| `--ui-muted` | `--text-secondary` | `--color-ui-muted` |
| `--ui-sidebar` | `--bg-sidebar` | `--color-ui-sidebar` |
| `--ui-sidebar-selection` | `--selection-sidebar` | `--color-ui-sidebar-selection` |
| `--ui-hover` | `--selection-inactive` | `--color-ui-hover` |
| `--ui-control-h` | `--control-h` | `--spacing-ui-control-h` |
| `--ui-row-h` | `--row-h` | `--spacing-ui-row-h` |
| `--ui-pad-x` | `--pad-x` | `--spacing-ui-pad-x` |
| `--ui-control` | `--radius-control` | `--radius-ui-control` |
| `--ui-menu-row` | `--radius-menu-row` | `--radius-ui-menu-row` |

Import `controls.css` after `theme.css` to opt in. The inline Tailwind
theme reads these aliases where its utilities are used, including
`bg-ui-primary`, `h-ui-control-h` and `px-ui-pad-x`. Apps using controls
include `src/controls` in their Tailwind source paths.
Relative width and placement fractions such as `w-1/2` and
`-translate-x-1/2`, and relative percentages, are allowed. The bridge
guard checks named colors in copied CSS and arbitrary Tailwind composites.
CSS Color's current system colors are semantic, including `Canvas`,
`CanvasText`, `Field`, `FieldText`, `Highlight`, and `HighlightText`.
The full allowlist in `test/bridge.test.ts` excludes deprecated system
names. `currentColor`, transparent and CSS-wide keywords are also allowed.

`./controls` exports `Button`, its `ButtonProps` type, `ControlsProvider`
and `useControlsPortalContainer`.
Mount the provider in the app's document, inside the desired theme scope
and outside any layout that would clip its overlays. The provider keeps a
portal container beside its children and disables Base UI's inline style
elements. The hook returns the nearest provider's container, or `null`
until it mounts. A control waits for a non-null container before mounting
its Base UI portal and passes the element as the portal's `container`.

The container tracks the nearest ancestor's `data-theme="light"` or
`data-theme="dark"`, or the app window's system preference when neither
is set. It inherits suite tokens, including the accent, through its
DOM ancestry. The released stylesheet applies its palette at the
document root. For a separately themed subtree, the app sets
`data-theme` and its scoped token overrides on the same ancestor and
mounts the provider inside it. The bridge resolves the aliases again at
that boundary and at the portal container. Each nested provider owns
its own target and subscriptions. Moving the mounted app root within
the same document retains the target and its contents and rebinds theme
observation to the new ancestors. Remount the provider if moving to another
document. Unmount removes observation and the window preference listener.
With the bridge loaded, the target generates no layout box, so an empty
target takes no flex space or grid cell.

See [the source record](../../suite/web/src/controls/UPSTREAM.md) for
the pinned registry style and revision.

### Dialog

Import `Dialog` and `DialogProps` from `@frostyard/frostui/controls`.
A dialog requires `title`, takes an optional `description`, and renders
its children in a centered modal in the nearest provider. Set `open`
and `onOpenChange` for app-owned state or use `defaultOpen` for local
state. The optional `trigger` is a native button or a button component
that forwards its ref and props. If supplied, `initialFocus` points
inside the dialog. On close, a connected trigger wins, followed by
the caller's connected `fallbackFocus`, then Base UI's normal return
behavior. Escape dismisses one layer at a time and focus returns
at each dismissal. A visible close button defaults to “Close” and
takes `closeLabel`. Outside presses dismiss by default;
`disablePointerDismissal` keeps the modal open. The modal traps keyboard
focus and blocks interaction with the underlying page while open.
`actionsRef` exposes Base UI’s imperative close action to compositions.

### Command palette and autocomplete

[Phase 3, P3-S10](../plans/suite.md#phase-3--the-controls-large) implements
the [controls design](../design/suite.md#controls). Both controls use
the provider’s portal and the existing field, foreground, muted, hover,
focus, border, background, radius, padding and height bridge aliases.

- `CommandPalette` takes Dialog’s trigger, disclosure and focus-return
  props. Each open starts with an empty input and puts focus there.
  Arrow keys move the highlight, Enter or a click chooses an enabled
  item, and Escape dismisses the dialog. The chosen item’s `run` callback
  runs when the dialog closes. Supply `fallbackFocus` when an opener can
  disappear. `title`, `searchLabel` and `placeholder` name the modal and
  input. The kit Dialog owns the focus trap and cmdk supplies the list
  and input navigation with filtering disabled.
- Pass `commands` and a stable `sources` array in priority order. Each
  `PaletteItem` has a stable `id`, `title` and `run`, with optional
  `group`, `detail`, `hint` and `disabled`. The first occurrence of an
  ID wins before filtering, starting with the app commands. Empty
  queries keep groups in first appearance order and items in their
  original order inside each group. A source’s title supplies its
  default group. Nonempty queries produce one descending list, breaking
  ties by source order and then item order.
- A `PaletteSource` has a unique `id`, a `title` and a `query(request)`
  callback. The request has a numeric `id` shared by all sources for
  that query, its `sourceId`, trimmed `text`, and an `AbortSignal`.
  Call `reply(items)` or `fail(message)` immediately or later. A current
  reply replaces the source’s results, and an aborted request returns
  false from either method. Changing the query or source list, closing
  the palette, or unmounting it aborts the old requests. Waiting,
  empty and failed sources announce their state. A thrown error or
  rejected promise is treated as a failure.
- `match` returns the MyGo ordered-subsequence score or `undefined`.
  `filterCommands` matches titles and hints with a four-point hint
  discount and groups empty queries. `rank` accepts a text projection
  for arbitrary items, applies a positive limit after the stable sort
  and preserves order on an empty query. The TypeScript and Go tests
  read the same [ranking cases](../../testdata/palette-rank.json).
- `Combobox` is a single-choice autocomplete. Supply a `label`, unique
  option values and labels, the selected value (or `null`), and
  `onValueChange`. Typing opens and filters the list by label. Arrows
  move the highlight, Enter chooses it and Escape dismisses. Keyboard
  selection and dismissal keep focus at the input. If the open control
  is removed, `fallbackFocus` can point to a mounted focusable element.
  The popup shows `emptyText` when no options match and skips disabled
  choices during keyboard navigation.

### Key map and ShortcutHelp

[P3-S14](../plans/suite.md#phase-3--the-controls-large) implements the
[suite key map](../design/suite.md#controls) and follows
[ADR-0008's editor ownership rule](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md).

- `parseChord(text)` reads one chord: zero or more plus-separated modifiers
  followed by one key. Case and surrounding space are ignored. Modifiers
  are `Ctrl`, `Alt`, `Shift`, `Cmd` and `Mod`. Aliases are `Control`,
  `Option`, `Meta` and `Command`. A duplicate modifier or an invalid
  chord returns `null`.
- A key is a single non-space character, `F1` through `F24`, or one of
  `ArrowDown`, `ArrowLeft`, `ArrowRight`, `ArrowUp`, `Backspace`,
  `CapsLock`, `ContextMenu`, `Delete`, `End`, `Enter`, `Escape`,
  `Home`, `Insert`, `NumLock`, `PageDown`, `PageUp`, `Pause`,
  `PrintScreen`, `ScrollLock`, `Space` and `Tab`. Arrow names also
  accept the direction alone. `Del`, `Esc`, `Return` and `Spacebar`
  are aliases. Write `Plus` for the literal plus key.
- The remaining functions require the app's explicit platform,
  `"macos"`, `"linux"`, `"windows"` or `"other"`.
  `normalizeChord(chord, platform)` takes text or the parsed record,
  resolves `Mod` to `Cmd` on macOS and `Ctrl` elsewhere, and returns
  the key and distinct modifiers in Ctrl, Alt, Shift, Cmd order.
  Invalid chord text returns `null`. `chordKeycaps(chord, platform)`
  returns the display labels, with uppercase single-character keys.
  `formatChord(chord, platform)` joins those labels with ` + `.
  An invalid chord has no labels and formats to an empty string.
- `matchesChord(event, chord, platform, layout?)` compares normalized
  `KeyboardEvent.key`, the logical key produced by the current layout and
  modifiers. Ctrl, Alt and Cmd flags must match exactly. Shift must match
  exactly for letters, digits, named keys, function keys and explicitly
  shifted chords. A punctuation or symbol binding without explicit Shift
  accepts either Shift state when the event produces that character.
  For example, `?` matches a question mark on any layout.
- Explicit Shift and Alt chords can also match the unmodified character
  if those modifiers change the emitted glyph. For this case, the app
  supplies the current `KeyLayout`, whose `get(code)` method translates a
  physical event code to its unmodified key label. With a layout that maps
  `Slash` to `/`, Shift producing `?` can match `Shift+/` as well as `?`.
  A map for the current layout also lets `Mod+Shift+1` match an emitted
  `!` and macOS `Alt+K` match an emitted `˚` when the unmodified labels
  are `1` and `k`. Without that layout entry, only the emitted key can
  match. The kit never infers a letter, digit or symbol from a physical
  position. Dead keys and other events without a supported logical key
  do not match. See [UI Events key semantics](https://www.w3.org/TR/uievents/#dom-keyboardevent-key).
- Composition events never match. The matcher checks both `isComposing`
  and the legacy `keyCode` value `229`, which input methods can report
  on a boundary keydown even with `isComposing` false.
  See [keydown events with IME](https://developer.mozilla.org/en-US/docs/Web/API/Element/keydown_event#keydown_events_with_ime).
- `findBinding(event, bindings, platform, scope, layout?)` uses those
  same matching rules and returns the first match
  within the active scope or `undefined`. Each `KeyBinding` has `id`,
  `label`, `group`, `chord`, and optional `scope` (default `"window"`).
  With an active `"editor"` scope, window bindings are ineligible even
  if no editor binding matches. The app identifies its active scope,
  installs its handler and dispatches the returned binding.
- `ShortcutHelp` and `ShortcutHelpProps` are exported from `./controls`.
  Pass `bindings`, `platform` and the usual [Dialog](#dialog) props
  except `children`. Supply a `title` to name the dialog. Groups appear
  in first-seen order, and rows within each group keep their input order.
  Use a unique binding ID per group. Each chord uses the key map's
  display labels in native `kbd` keycaps. The dialog uses the nearest
  controls portal, Escape dismissal and the kit's focus behavior.

### Sheet and Drawer

Import `Sheet`, `Drawer` and their props types from
`@frostyard/frostui/controls`. Both use the provider and the
[Dialog contract](#dialog) for naming, initial-focus refs, state,
close labels, dismissal, and return focus. Sheet slides from `side`
(`right` by default, or `left`, `top`, `bottom`). Drawer opens at the
bottom and a downward swipe dismisses it. Without an `initialFocus`
ref, Drawer focuses its panel. Drawer content scrolls within the panel.
Both panels follow `prefers-reduced-motion` by omitting the transition.
The legacy `./react` Sheet keeps its existing API.

### ConfirmDialog

Mount one `ConfirmDialog` host under `ControlsProvider` and give it a
React ref to a `ConfirmDialogHandle`. Call `handle.request(options)`
with a `ConfirmRequest`. It has a required `title` and `onConfirm`,
an optional `description` and optional `confirmLabel` and `cancelLabel`.
The action and cancel labels default to “Confirm” and “Cancel.”
`onConfirm` may return void or a promise. The request promise resolves
`true` when the action succeeds or `false` when canceled.

The host shows one request at a time in arrival order. The named modal
uses the nearest kit portal, focuses Cancel on each open and traps
focus. Enter on that button and Escape cancel the current request.
Choosing Confirm runs only that request's action. A busy action keeps
the modal open, disables both buttons and prevents Escape from
advancing the queue. The alert dialog blocks outside presses.

A failure is announced through an alert in the same dialog, leaves the
request active and enables retry or cancellation. An `Error` with a
message supplies that message. Other failures show a generic message.
Focus returns to Cancel after a failure. The next request opens with
its own copy and no error from the previous one.

When the queue drains, focus returns to the element focused before its
first request. A connected `fallbackFocus` ref takes over when that
element is gone. Unmounting the host resolves pending requests as
canceled. It does not abort an action already in progress.

### Browser menus

`DropdownMenu` anchors to its button `trigger`. `ContextMenu` wraps a
focusable region and anchors to the pointer on right click. Shift+F10
and the Context Menu key open it at the region's lower edge. Both use
the nearest kit portal and label the menu with `label`.

Pass `items` with unique `id`, `label` and optional `disabled`; selection
calls `onSelect(id)` and closes the menu. Pass `open` and `onOpenChange`
to control its visibility. Arrow keys and typeahead navigate, Enter
chooses and Escape dismisses. Focus returns to the trigger or prior
focused element on keyboard dismissal. Supply a connected
`fallbackFocus` when the original focus target may be removed.
These menus render in the web view. Desktop-native menus are separate.

Menu rows use `--radius-menu-row` (0.25rem) to retain the compact
corners of the existing menu rows. `--radius-control` stays at
0.375rem, matching IconButton and Prompt rows, and rounds the menu
surface. This records the radius adoption in [#136](https://github.com/frostyard/frostui/issues/136);
its released-token guard and custom-accent work are separate.

### Tooltip

Wrap a focusable `trigger` with its own accessible name. The plain
`content` adds a description through `aria-describedby`. Hover or
keyboard focus opens the tooltip in the nearest kit portal, above
the trigger when space permits. `delay` controls hover only and defaults
to zero. Escape dismisses the tooltip and leaves focus on the trigger.
The tooltip contains no interactive content. If a focused trigger is
removed, an optional connected `fallbackFocus` receives focus when it
would otherwise fall to the body. Supply `open` and `onOpenChange` to
control visibility, or `disabled` to disable the tooltip.

### Toast and Alert

[P3-S5](../plans/suite.md#phase-3--the-controls-large) exports `Toast` and
`Alert` from `./controls`. Both use the [controls bridge](#controls-bridge).

| Export | Contract |
| --- | --- |
| `Toast` | Mount under `ControlsProvider` and call `ref.current.show({ title, description?, duration?, action? })` on the mounted `ToastHandle`. The host keeps a polite notification region in the nearest kit portal. The duration defaults to 5,000 milliseconds and zero stays until dismissed. Hover or focus anywhere within the notification viewport pauses all toast countdowns. Each countdown resumes from its remaining time once both hover and focus leave the viewport. Closing or unmounting clears the countdown. The optional native action (`{ label, run }`) runs once for that toast and closes it. |
| `Alert` | Use the default `banner` variant for a callout or `inline` for an error. Keep the alert mounted and supply `message` when it should announce. Its atomic alert region contains the optional `title`, message and optional Retry label. The Retry control (`{ label, run }`) is a native button, with its description linked to the visible message. The caller owns the retry and message state. |

Showing a toast preserves page focus. F6 focuses the notification viewport.
Tab moves into its toast and buttons, and Escape dismisses the focused toast.
When closing the focused toast, the next toast or F6 opener can receive focus.
Otherwise focus returns to the element focused when the toast appeared, or
the host's optional `fallbackFocus` when that element cannot receive focus.
`label` and `dismissLabel` name the viewport and its dismiss button.

Toast and the alert banner use `--ui-background`, `--ui-foreground`,
`--ui-border` and `--ui-control`. Toast uses `--popover-shadow` and the
shared focus ring. Inline alerts use `--ui-destructive`, and Retry uses
the kit Button. The controls introduce no token values.

### States and small parts

[P3-S6](../plans/suite.md#phase-3--the-controls-large) adds these exports to
`./controls`. They use the [controls styles](#controls-bridge).

| Control | Contract |
| --- | --- |
| `Empty` | A static state with a visible `title` and optional `description`. |
| `Loading`, `Spinner` | A status with a `label` (default “Loading”). Loading shows the label alongside a decorative spinner, or below a decorative placeholder with `skeleton`. Standalone Spinner uses the label as its accessible name. Animation respects reduced motion. |
| `Problem` | An atomic alert named by its visible `title` and linked to its optional `description`. |
| `Progress` | A progress bar named by a visible `label`. Supply `value` and optional `min` and `max` (0 and 100 by default). Base UI exposes the clamped value as `aria-valuenow` and displays the percentage of the range filled. Pass `null` for indeterminate progress, which omits `aria-valuenow`. |
| `Badge` | A passive span for a pill, tag or count. |
| `Avatar` | A named image with a required `name` and optional `src`. While the image is missing, loading or unavailable, its fallback shows the uppercase initials of the first and last words, or one initial for a single word. The app supplies the image URL under its page policy. |
| `CodeBlock` | Preformatted plain `text`. The native Copy button writes the exact text to the clipboard and keeps focus. A persistent polite status displays success or failure. Override `copyLabel`, `copiedLabel` and `copyErrorLabel` to localize the strings. The code itself can receive keyboard focus for scrolling. |

Badge and Avatar use `--ui-badge` with `--ui-foreground`, and CodeBlock
uses `--ui-code` with `--ui-foreground`. Progress uses `--ui-hover` for
its track and `--ui-primary` for its fill. The states use the existing
foreground, muted and destructive colors. No token values change.

### Status

[P3-S15](../plans/suite.md#phase-3--the-controls-large) adds these
Suite-owned exports to `./controls`. They use the
[controls bridge](#controls-bridge) and have no connection or job backend.

| Control | Contract |
| --- | --- |
| `StepList` | Supply a list `label` and ordered `steps` with stable unique IDs, visible labels and the app's `waiting`, `running`, `done`, `failed` or `skipped` state. For a live timer, supply a running step's finite `startedAt` in milliseconds on the same clock as `now` (defaults to `Date.now`). Supply a finite `elapsedMs` for a final duration. Times appear as minutes and seconds. One timer refreshes all timed running steps each second and clears when the last stops or the list unmounts. Elapsed text stays outside live regions. |
| `ConnectionStatus` | Pass the app's `connected`, `offline`, `reconnecting` or `connecting` state and keep the component mounted across transitions. The visible state is text in a persistent, polite, atomic status region. The colored mark is decorative. |
| `ConnectingScreen` | Place this in the app's page while it establishes a connection. It uses Loading with a visible `label` (default “Connecting”) and accepts an optional `description`. The spinner follows reduced motion. |
| `StatusBar`, `StatusBarItem` | The bar is a named group with a `label` and app-supplied children. Each item presents a `label` and `value`. The app may also place ConnectionStatus in the bar. These displays add no tab stops. |

StepList and ConnectionStatus accept per-state `labels` for localization.
StepList optionally marks the row matching `currentStepId` with
`aria-current="step"`. With no matching ID, it marks no row.
Status uses the bridge's foreground, muted, primary, destructive, sidebar
and border colors. Connection marks also use the shared `--success` and
`--warning` tokens. The controls introduce no token values.

### Tabs and search

[P3-S7](../plans/suite.md#phase-3--the-controls-large) adds these exports
to `./controls`. They use the [controls styles](#controls-bridge).

| Control | Contract |
| --- | --- |
| `Tabs` | Pass `tabs` with unique string `value`, visible `label`, panel `content` and optional `disabled`. Name the tab list with `aria-label` or `aria-labelledby`. Arrow keys move focus and activate the focused enabled tab. A disabled tab can receive arrow focus and leaves selection unchanged. Tabs are horizontal by default and use Up/Down in vertical orientation. Use `defaultValue` to set the initial tab or `value` and `onValueChange` to control it. With no initial value the first enabled tab opens. Pass `null` for no active tab. |
| `ToggleGroup` | Name the group and give it `options` with unique string values, visible labels and optional disabled state. By default only one item can be pressed through user interaction. Pass `multiple` to press items independently. Pressing a selected item unpresses it, and each button exposes `aria-pressed`. Use `defaultValue` or the controlled pair `value` and `onValueChange`. Both value props are arrays of pressed option values. Supply at most one value in single mode. |
| `SearchField` | A native search input in an input group with an inline clear button. Label it with `Field`, a native label, or an ARIA label. Use `defaultValue` or the controlled pair `value` and `onValueChange`. Typing and clearing use the same callback, and Clear sends the empty string and focuses the input. The clear action is available for nonempty, editable values. Override `clearLabel` to localize “Clear search.” A ref points to the input. |

### Toolbar

[P3-S13](../plans/suite.md#phase-3--the-controls-large) adds `Toolbar`,
`ToolbarAction` and `ToolbarProps` to `./controls`. It uses the
[controls styles](#controls-bridge) and the [browser menus](#browser-menus)
for its overflow.

| Control | Contract |
| --- | --- |
| `Toolbar` | Name the row with `label` (`role="toolbar"`). Pass `actions` with a unique `id`, a visible `label`, an optional `variant` from the kit Button's default, primary, quiet and danger, optional `disabled`, and `onSelect(id)`. The toolbar fills its parent's width. Actions stay in the given order: the longest leading run that fits stays visible and every later action moves, with its label, disabled state and callback, into one overflow `DropdownMenu` named by `overflowLabel` ("More actions" by default). The menu shows exactly the suffix, in order. `Toolbar` fits against the container's content box, without its padding and borders, and measures the action buttons in an intrinsic, visually hidden row that is clipped so it adds no page overflow. It recomputes when either the container or that row changes size, so a font metric change refits at a fixed width, growing the row restores actions in order, and shrinking never adds one. The trigger opens the menu from the keyboard, and moving, choosing and Escape preserve the menu's contract with focus back on the trigger. Should widening remove the open menu and its trigger, focus returns to the toolbar, unless it was outside the toolbar already. The overflow rule is Frostmail's MIT `fitItems`, whose provenance is in [the source record](../../suite/web/src/controls/UPSTREAM.md). |

### Resizable and SourceList

Import these controls from `@frostyard/frostui/controls` and include the
[controls styles](#controls-bridge).

- **Resizable.** Give the group a sized parent and pass `panes` in visual
  order. Each pane has a unique, stable `id`, `children`, a `size` and
  optional `minSize` in percent, and a `resizeLabel` for its following handle.
  Sizes are finite percentages totaling 100. Minimums default to zero and
  together may total at most 100. Leave space for a pane's content in the
  assigned size. The default orientation is horizontal (side by side).
  Pass `orientation="vertical"` for stacked panes. Tab focuses the named
  separators. The corresponding arrow keys adjust the size, and Home and
  End move toward the permitted extremes.
- **Size ownership.** Apply an app's size changes through `panes`, including
  after mount. `onSizesChange` receives percentages keyed by pane ID after
  a user keyboard resize or when a pointer drag ends. The callback respects
  both panes' minimums. Feed the sizes into the next render to keep them.
  A declined request restores the supplied sizes. Mounting or applying app
  sizes emits no request. The dependency uses element styles for flex sizing
  and touch handling. Cursor and focus styles come from the suite stylesheet.
- **SourceList.** Pass a navigation `label` and `sections` with stable IDs,
  visible labels and ordered `items`. Each item has a visible `label`, a
  stable `id` unique across the list, and optional `count` and `disabled`.
  The count, including zero, is displayed and described separately from the
  button name. Tab and Shift+Tab move between enabled rows. Enter and Space
  request the focused row through `onSelectionChange(id)`. Only the supplied
  `selectedId` controls the current row. Use `null` for no selection. A
  change of the current row leaves focus where the user placed it.

### Cards and rows

[P3-S11](../plans/suite.md#phase-3--the-controls-large) adds these exports
to `./controls`. They use the [controls styles](#controls-bridge). The
caller supplies the content and, for a stateful control, the value.
SwitchRow and Collapsible also accept their uncontrolled `defaultChecked`
or `defaultOpen` form, where the control keeps only that local state.

| Export | Contract |
| --- | --- |
| `Card` | A framed surface with optional `title`, `description`, `actions`, `footer` and `size` (`default` or `sm`), and free `children` content. It adds no landmark or heading role; the caller chooses the heading that names it. |
| `PageHeader` | A page title as a level-1 heading, with optional `description` and `actions`. Supply `headingProps` with a heading `ref` and `tabIndex: -1` to move focus to the heading programmatically. |
| `SectionHeader` | A section title with optional `description`, `actions` and heading `level` (2 to 6, default 2), so a section fits its page's outline. |
| `KeyValues` | A definition list of `items` with `label` and `value`. Each row pairs one term and one definition; a label is display content, so the caller supplies a stable order and any accessible `aria-label`. |
| `SwitchRow` | A labelled row around the shared `Switch`. The switch keeps its `switch` role, takes the visible `label` as its accessible name and links a `description` through `aria-describedby`. Pass `checked` and `onCheckedChange` to control it, or the switch props for an uncontrolled row. Space toggles a focused switch; a disabled row ignores input. |
| `CommandRow` | A full-width action as a native button with a visible `label`, optional `description` and a decorative `shortcut` hint. Enter and Space run the command; a disabled row leaves the tab order. It uses the shared focus ring. |
| `Collapsible` | A disclosure: a native button `label` with optional `description` and its `children` panel. The trigger exposes `aria-expanded` and, while open, `aria-controls`. Enter and Space toggle it. Pass `disabled` to ignore interaction and leave the trigger out of the tab order. Use `open` and `onOpenChange`, or `defaultOpen` for an uncontrolled disclosure. A closed panel stays mounted but hidden, so its content leaves the tab order and the accessibility tree. |

The card surface is the window surface with the separator border. Header
actions use the existing button, and a footer sits below a separator in the
secondary text token. A command row's hover fill is the inactive
selection token, and the disclosure indicator is decorative. No token
values change.

### Button

Import `Button` from `@frostyard/frostui/controls` and opt in to the
[controls styles](#controls-bridge). The button can be used outside
`ControlsProvider`.

| `variant` | Appearance |
| --- | --- |
| `default` (or omitted) | Neutral surface with a border |
| `primary` | Accent surface and its foreground |
| `quiet` | Transparent surface with a hover fill |
| `danger` | Danger surface and its foreground |
| `icon` | Square quiet button |

The button accepts native button props, a ref to the button element, and
additional `className` classes. It renders a native button with
`type="button"` by default. Use `type="submit"` or `type="reset"` for a
form action. Enter and Space activate the focused button. A disabled
button leaves the tab order and ignores activation. Keyboard focus draws
a 2px outline in the suite focus-ring token, offset 2px from the button so
the indicator sits on the surrounding surface and stays distinct from a
filled primary or danger face. Button's own focus rule applies the same
way with and without the optional `base.css`, whose `:focus-visible` rule
sits in the base layer.

Use visible text for a labeled button. For `variant="icon"`, supply
a nonempty `aria-label` that describes the action or `aria-labelledby`
pointing to its label. The `string` type also admits the empty string, so
the caller must keep the name nonempty (for example with a development
assertion or a runtime check); the type cannot enforce it. Mark a
decorative icon `aria-hidden="true"` and size it to fit the control. The
button height and the icon button's width follow `--control-h`, which is
28px on a fine pointer and 44px on a coarse pointer.

### SettingsLayout

[P3-S12](../plans/suite.md#phase-3--the-controls-large) adds
`SettingsLayout`, `SettingsLayoutProps`, `SettingsPage`, `SettingsGroup`
and `Setting` to `./controls`. The layout uses the
[controls styles](#controls-bridge) and composes the
[shared controls](../design/suite.md#controls).

Pass ordered `pages`, `selectedId` and `onSelectionChange(id)`. Page IDs
are unique, and group and setting IDs are unique within their parent.
A null or unknown selection displays the first page when present.
Use Tab to reach the search, its Clear button when shown, and the page
buttons. Enter or Space on a page button clears the query and calls
`onSelectionChange`. Clear returns focus to the search and displays the
selected page. Typing does not change the app's selection.

Search matches all query words, in any order, ignoring case and treating
punctuation as word boundaries. Whitespace alone shows the selected page.
Matching a page's title or keywords shows its groups and optional body.
Matching a group's title or note shows the whole group. Otherwise the
group retains rows matching their title, subtitle, keywords or value, and
definition pairs matching their label or value. Words can span fields of a
single entry. Pages, groups and rows keep their original order. The empty
state announces “No setting matches.”

A row can display its string value or an app-supplied `control`. Its
string value remains searchable with a control present. The app gives
each control an accessible name and owns any state it needs to retain
when that row is filtered out.

### Form controls

[Phase 3, P3-S1](../plans/suite.md#phase-3--the-controls-large) adds these
exports to `./controls`. They take the [controls styles](#controls-bridge).
Supply a name through `Field` or an explicit accessible label. The
caller supplies form values and handles changes and validation.

| Export | Contract |
| --- | --- |
| `Input`, `TextArea` | Native input and textarea props and element refs, with normal tab, edit and form behavior. The input uses control height. The textarea uses a row minimum, defaults to two text rows and can resize vertically. |
| `Checkbox`, `Switch` | Base UI checked controls with `checked`, `onCheckedChange`, `disabled` and form props. Space toggles a focused control. Checkbox supports `indeterminate`. |
| `RadioGroup` | A labeled group of `options` with unique string values, labels and optional disabled state. Supply `value` and `onValueChange`. Tab enters at the selected radio, arrows move and choose, and Space chooses the focused radio. |
| `Select` | A single choice with the same option records and nonempty string values (an empty option or controlled value throws). Supply `value` (or `null` for the placeholder), `onValueChange` and a `ControlsProvider`. Enter, Space or an arrow opens the list; arrows move, Enter chooses, Escape dismisses. A normal keyboard close returns focus to the trigger. When the app removes an open Select, `fallbackFocus` can point to a mounted focusable element. `open` and `onOpenChange` allow the app to own disclosure state. |
| `Field` | Wrap one control with `label`, optional `description`, `error`, `invalid` and `disabled`. Set `group` for a RadioGroup label. Errors imply invalid unless the caller supplies `invalid` explicitly, and invalid controls expose `aria-invalid`. The description and visible error are linked by `aria-describedby`. Error text enters a persistent polite, atomic live region when it appears. |

The field boundary uses the released tertiary text token. The secondary
text token colors help and placeholders. Keyboard focus uses the shared
ring, and heights and gaps use the existing density tokens.

### Tokens

Every token is a CSS custom property. An app MUST use them, never a literal
colour.

| Group | Names |
| --- | --- |
| Surfaces | `--bg-window`, `--bg-sidebar`, `--bg-toolbar`, `--bg-banner`, `--bg-code` |
| Text | `--text-primary`, `--text-secondary`, `--text-tertiary` |
| Lines and selection | `--separator`, `--selection-inactive`, `--selection-sidebar` |
| Accent | `--accent`, `--accent-contrast` |
| Focus | `--focus-ring`, `--focus-ring-width`, `--focus-ring-offset` |
| Badge | `--badge-bg`, `--badge-text` |
| Marker and overlay | `--bg-highlight`, `--backdrop`, `--popover-shadow` |
| Density | `--control-h`, `--row-h`, `--pad-x` |
| Domain (`accents.css`) | `--flag-1` to `--flag-7`, `--quote-1` to `--quote-3`, `--avatar-0` to `--avatar-7` |

The accent is frostyard's cold blue
([ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md)):

| Token | Light | Dark | Contrast |
| --- | --- | --- | --- |
| `--accent` | `#2c6380` | `#47b8ef` | 6.56:1 on the light window, 7.44:1 on the dark |
| `--accent-contrast` | `#ffffff` | `#02131f` | 6.56:1 on the light accent, 8.40:1 on the dark |
| `--focus-ring` | `rgb(44 99 128 / 0.75)` | `rgb(71 184 239 / 0.7)` | about 3.7:1 and 4.3:1 on the window |

`--flag-5` is Apple's blue flag, not a tint of the accent, and keeps its
own values.

The three text tokens reach 4.5:1 on every surface
([ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)):

| Token | Light | Dark | Contrast |
| --- | --- | --- | --- |
| `--text-primary` | `#1d1d1f` | `#f5f5f7` | 15.05:1 on the light sidebar, 12.80:1 on the dark toolbar and banner |
| `--text-secondary` | `#5b5b60` | `#aaaaaf` | 6.04:1 on the light sidebar, 6.02:1 on the dark toolbar and banner |
| `--text-tertiary` | `#6c6c71` | `#95959a` | 4.67:1 on the light sidebar, 4.67:1 on the dark toolbar and banner |

- **Light** is the `:root` block; **dark** comes from
  `prefers-color-scheme: dark` under `:root:not([data-theme="light"])`, and
  from `[data-theme="dark"]`, which lodge's shell sets.
- **Both dark blocks hold the same values**, and every colour of the light
  block appears in both. `test/tokens.test.ts` checks it.
- **Every text token reaches 4.5:1 on each of the four surfaces** (WCAG 2.x,
  the level for body text), and primary > secondary > tertiary holds on each
  of them. `test/contrast.test.ts` checks both.
- **Density** is 28px, 32px and 10px, and 44px, 44px and 12px under
  `@media (pointer: coarse)`. The dark blocks do not set it.

#### Semantic tokens

[Phase 2, P2-S3](../plans/suite.md#phase-2--the-ground-for-the-controls-medium)
adds the semantic colors and default radius described in the
[controls design](../design/suite.md#controls).

| Surface | Foreground | Use |
| --- | --- | --- |
| `--danger` | `--danger-contrast` | Destructive actions or errors |
| `--warning` | `--warning-contrast` | Warnings |
| `--success` | `--success-contrast` | Successful outcomes |
| `--accent` | `--accent-contrast-muted` | Secondary and tertiary text on the suite accent |

Every pair reaches at least 4.5:1 in the light scheme and both dark paths.
The muted accent foreground is quieter than `--accent-contrast`. The test
fixture pins every custom property at the `suite/v0.8.0` release in its
defining block, including both dark paths and coarse-pointer density.

`--radius-control` is `0.375rem`, matching Tailwind's `rounded-md` on
`IconButton` and the `Prompt` rows. It is shared across schemes and
pointer modes. These tokens are available as custom properties.
Bridge aliases are added with the controls that use them.

### The Tailwind theme

`theme.css` maps the tokens and the shared type roles to Tailwind v4 names:

| Utility | Token or value |
| --- | --- |
| `bg-window`, `bg-sidebar`, `bg-toolbar`, `bg-banner` | the four surfaces |
| `text-primary`, `text-secondary`, `text-tertiary` | the three text tokens |
| `border-separator` | `--separator` |
| `bg-accent`, `text-accent-contrast`, `text-focus` | the accent tokens |
| `bg-selection-inactive`, `bg-selection-sidebar` | the selection tokens |
| `bg-badge`, `text-badge-text` | the badge tokens |
| `bg-code`, `bg-highlight`, `bg-backdrop`, `shadow-popover` | the extras |
| `bg-flag-*`, `text-flag-*`, `bg-quote-*`, `bg-avatar-*`, `text-avatar-*` | `accents.css` |
| `font-sans` | `"Inter Variable", system-ui, sans-serif` |
| `narrow:` | `@media (max-width: 599px)` |

The shared type roles, at frostmail's sizes: `text-list-sender`,
`text-list-subject`, `text-list-preview`, `text-list-date`,
`text-sidebar-row`, `text-sidebar-section`, `text-reader-sender`,
`text-reader-subject`, `text-reader-meta`, `text-reader-body`,
`text-toolbar-title`, `text-toolbar-subtitle`, `text-empty`.

### `./theme`

| Export | Contract |
| --- | --- |
| `applyScheme(root, scheme)` | Sets `data-theme`, or removes it for `null`, so the system's scheme applies |
| `followLodge(lodge, root?)` | Applies the shell's `theme` now and on each `theme` event; returns the unsubscribe |
| `NARROW_QUERY` | `"(max-width: 599px)"` |
| `isNarrow(win?)` | Whether the window is narrow now |
| `onNarrowChange(win, onChange)` | Calls `onChange(matches)` on a change; returns the unsubscribe |

`followLodge` takes anything with lodge-client's `theme` field and its
`on("theme")`, so a `Lodge` is one. `theme.ts` imports no React.

### `./react`

| Export | Contract |
| --- | --- |
| `IconButton` | A button with `label` (its accessible name), `keys` (in the tooltip), `icon` (a lucide component), `size` (28 or 24), `pressed`, `disabled`, `onClick`; 44px under a coarse pointer |
| `Splitter` | A focusable `role="separator"` with `orientation`, `label`, `value` (as `aria-valuenow`), `onStart`, `onMove(delta)`, `onEnd`; arrow keys move it 16px |
| `Menu` | A menu at a point, or a narrow window's sheet (`sheet`): `MenuEntry` rows are an item (`id`, `label`, `icon`, `keys`, `checked`, `disabled`), a separator, or a submenu (`id`, `label`, `icon`, `disabled`, `items`); `onSelect` and `onClose`; the arrow keys move, ArrowRight opens a submenu, ArrowLeft and Escape close one level, Enter chooses, Tab and a press outside close; focus returns to what had it. A row is named by its label alone (`aria-label`), and `aria-keyshortcuts` carries its keys in ARIA's form (`Control+Shift+K`) when each part has a name there. The popup and each submenu are at most the window's height less the edge gaps, and scroll; the highlighted row scrolls into view. It portals onto the body, so react-dom is an optional peer |
| `Sheet` | A modal frame named by its `title` (`aria-labelledby`), or by `ariaLabel` when it draws no heading (one of the two is required by the type), with `description` (`aria-describedby`), `onClose`, `closeLabel`; Escape, the close button and the overlay close it; focus moves in and returns. Options: `width` (a number of pixels or a CSS length, 480 by default), `className` (classes for the frame), `showClose` (default true), `closeOnOverlay` (default true; a form sets false), `initialFocus` (`"first"` for the first field, a ref, or the frame by default) and `titleClassName` (default `font-semibold text-empty`). `role` is `"dialog"` by default and takes `"alertdialog"`; `portal` (default false) renders it onto the document's body, for a frame inside a scroll or overflow container, and needs react-dom |
| `WindowControls` | The window's 3 buttons, Minimize, Maximize (Restore when `maximized`) and Close, in a `role="group"` named "Window controls": `maximized`, `onWindow(command)`, `platform` (`"linux"` by default, or `"windows"`) and `className`. A `WindowCommand` is `{ kind: "minimize" }`, `{ kind: "toggleMaximize" }` or `{ kind: "close" }`, kinds that frostmail's and frostnotes' own command types already hold. `"linux"` draws the apps' `IconButton`s (28px, a 4px gap); `"windows"` draws flat buttons 46px wide and the row's height, with no gap and no rounding, and a red Close on hover. The group is not a drag region |
| `windowPlatform(nav?)` | `"windows"` when `navigator.userAgentData?.platform` or `navigator.userAgent` says Windows, `"linux"` otherwise and when there is no navigator; it never throws |
| `Prompt<T>` | A modal frame for a quick switcher, a command palette or a chooser, named by `label` (`role="dialog"`, `aria-modal`): a focused query field (`query`, `onQuery`, `placeholder`), a listbox of `items` (`itemKey`, `renderItem`, `emptyText`) and a footer of `instructions` (`{ keys, text }`). ArrowDown and ArrowUp move the selection, wrapping; Enter or a click calls `onEnter(item, mods)` with the Ctrl, Alt and Shift state (`item` is `undefined` for an empty list); Escape and a press on the dimmed window call `onClose`; Tab stays in the field; focus moves in and returns. The app keeps its commands, data and ranking. `highlight(text, ranges, from?)` draws matched `PromptRange`s in the accent, bold. It portals onto the body, so react-dom is an optional peer |
| `useNarrow()` | `isNarrow` as a hook, following the window |
| `cx(...parts)` | Joins the class names that are set |

## Rules

1. **The CSS custom properties are the contract.** Their names are
   frostmail's, and an app keeps them.
2. **No file in the package imports `tailwindcss`**, as a whole or in part,
   and none carries a preflight. The app imports Tailwind's own layers or
   `tailwindcss`, then this package.
3. **No React in the CSS, and none in `theme.ts`.**
4. **`theme.css` maps only names `tokens.css` or `accents.css` define.**
4c. **A sheet always has a name.** The type requires a `title` or an `ariaLabel`; a titled sheet is labelled by its heading and an untitled one by `aria-label`. `role` and `portal` change only those two things.
4a. **A Sheet option changes only what it names.** `width` and `className`
   change the frame; `showClose`, `closeOnOverlay` and `initialFocus` change
   what opens and closes it; `titleClassName` changes the heading. The
   defaults are 0.1.0's behaviour.
4d. **The default `WindowControls` platform keeps the look of 0.5.0.** `"linux"`
   draws what frostmail and frostnotes drew before: a `flex shrink-0
   items-center gap-1` row of three 28px `IconButton`s. The `"windows"`
   platform changes only how the 3 buttons look: the buttons, their names,
   their order and the commands are the same. Its Close red, `#c42b1c`, is
   Windows' own colour, not a token.
5. **Sharing is at build time.** Each app bundles its own copy; nothing is
   served from a shared path at run time.
6. **An app adds `@source "../node_modules/@frostyard/frostui/src";` to its
   Tailwind entry**, because Tailwind v4 does not scan `node_modules`.
7. **A version follows semver.** Before 1.0, a token value change is a
   minor and says so in the changelog; a new token is a minor; a removed or
   renamed token is a major.

`test/rules.test.ts` checks rules 2, 3 and 4 on the sources themselves;
`test/tokens.test.ts` checks the values against the apps they came from;
`test/contrast.test.ts` checks the text tokens' contrast on every surface.

## Web controls verification

[Phase 2, P2-S2](../plans/suite.md#phase-2--the-ground-for-the-controls-medium)
adds the [controls test harness](../design/suite.md#controls).
`test/controls-harness.ts` scans the whole app document with axe-core,
including portals outside the React render container. It cleans up React
renders and resets fake timers after each test. The Vitest DOM has reduced
motion enabled. Timed tests can opt in to a fake clock starting at zero
and advance it explicitly. Run axe with real timers so its asynchronous
checks can finish. By default it runs the common control name, ARIA
attribute/value and nested-interaction rules. Cases with a known violation
can supply their own rule scope. The harness proof requires the unchanged `button-name`
rule to fail for both unnamed buttons and pass for both named buttons.

`test/keymap.test.ts` exercises the public key map, including platform
modifiers, named and function keys, composition, and editor precedence.
`test/shortcut-help.test.tsx` checks grouped keycaps, the named dialog in
the controls portal, Escape dismissal and focus return.

`test/CommandCenter.test.tsx` exercises both default and rebound
shortcuts, editor and IME ownership, the field and compact triggers,
and focus return from the palette and console.
`test/ConsoleView.test.tsx` exercises combined filtering, follow,
copy and app-owned clear. The tests scan the open palette and the
console with axe. The command-center gallery tour is part of
[P4-S8](../plans/suite.md#phase-4--the-shells-medium).

`test/Wizard.test.tsx` exercises app-owned page changes and preserved
input, footer tab-order markup, the rail's current step and localized
states, custom actions and page-change focus. It also exercises validation
and cancellation answers, both footer locks and matched browser close
replies. The Linux gallery gate sends native Tab and Shift+Tab keys
through the default footer and Return through the four-page wizard tour
in both schemes.

`test/status.test.tsx` uses a fake clock for StepList's elapsed time and
timer cleanup, checks ConnectionStatus updates in the same live region,
and scans the status displays with axe in both schemes. The
[Status gallery](../../suite/gallery/README.md#pictures) checks the
connection states and normal Tab order with native keys.

Happy DOM supplies DOM semantics without a browser layout engine. Text
ranges have no layout rectangles. Here axe's `color-contrast` reports
incomplete even for low-contrast text, and `target-size` can pass an
undersized button. Measure contrast and target geometry in a real browser,
as with focus traps and native interaction.

The Linux gallery gate does that for Button focus. It sends real Tab keys
and reads the computed `:focus-visible` style on the filled primary and
danger examples under both policies and schemes, with and without the
optional `base.css`: the outline is solid, 2px wide, offset 2px and at
least 3:1 against the window surface. It also captures the ring in X11
pixels and compares the values across the two `base.css` modes.

`fixtures/look-only` imports the package's look CSS and `./theme` through
their public subpaths. `make suite-check` builds it in production mode with
the package's pinned Vite and checks the emitted CSS and JavaScript. The
test allowlists the fixture, the look sources, Inter assets, and Vite's
preload helpers. It inspects parsed modules and imports from the main
and worker builds and checks all emitted files. TypeScript and Biome
check the fixture with the suite sources. Build output
stays in memory. Vite and axe-core are development dependencies.

The desktop bundle test builds a fixture through the public `./desktop`
subpath and runs its emitted browser entry to check the default adapter.
It audits resolution before tree shaking, parsed modules, and emitted
chunk imports. The test exercises split, externalized and tree-shaken
runtime imports.

## How an app consumes it

```json
"@frostyard/frostui": "github:frostyard/frostui#suite/vX.Y.Z&path:suite/web"
```

`suite/vX.Y.Z` is the newest `suite/v*` tag ([README](../../suite/web/README.md#how-an-app-takes-it)).

```css
@import "tailwindcss";
@import "@frostyard/frostui/tokens.css";
@import "@frostyard/frostui/accents.css";
@import "@frostyard/frostui/theme.css";
/* Import controls.css here if the app adopts ./controls. */
@import "@frostyard/frostui/base.css";
@import "@frostyard/frostui/fonts.css";

@source "../node_modules/@frostyard/frostui/src";
```

`theme.css` MUST come after Tailwind's own theme, never instead of it. Lodge's
shell takes the package from its checkout with `link:../ui`, as it does for
`client/`.

### The pnpm workspace

`suite/web/pnpm-workspace.yaml` keeps lodge's `storeDir`
(`/var/tmp/lodge/pnpm-store`) and `packageImportMethod: copy`, byte-for-byte.
A frozen install creates that store on a GitHub runner as it does locally.
The file sets no workspace dependency, build setting or catalog, so the
lockfile and `package.json` are the package's supply-chain risk paths
([#124](https://github.com/frostyard/frostui/issues/124)).

## References

- Rationale: [ADR-0018](https://github.com/frostyard/lodge/blob/main/docs/adr/0018-a-ui-package-beside-the-client.md), [ADR-0019](https://github.com/frostyard/lodge/blob/main/docs/adr/0019-the-accent-is-frostyards-cold-blue.md), [ADR-0021](https://github.com/frostyard/lodge/blob/main/docs/adr/0021-the-text-tokens-reach-4-5-to-1-on-every-surface.md)
- Context: [the suite design](../design/suite.md); the package's own README is [suite/web/README.md](../../suite/web/README.md), and its history is [suite/web/CHANGELOG.md](../../suite/web/CHANGELOG.md)
- Builds on: [ADR-0007](https://github.com/frostyard/lodge/blob/main/docs/adr/0007-lodge-serves-every-apps-web-build-from-disk.md)
