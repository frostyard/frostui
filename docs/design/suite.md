# suite: the kit for frostyard's apps on Wails

Living document. Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
[ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md),
[ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md),
[ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md),
[ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md),
[ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md),
[ADR-0021](../adr/0021-hear-a-windows-press-from-its-parents-notice.md).
Contracts: the web package's [spec](../specs/suite-web.md) moves here from
lodge, and the Go module's [spec](../specs/suite.md) pins its imports, its
API and its tag. Each grows with the exports it pins.
Built in: [plan: the suite kit](../plans/suite.md).

## Overview

**No new features.** [ADR-0024](../adr/0024-keep-native-tools-on-mygo-and-frostmail-on-wails.md)
closes the [rollout plan](../plans/suite.md) and retires the kit after
delivery item 022 merges. Frostmail stays on Wails
and takes ownership of the web parts it uses; ChairLift and the Firn GUI
stay on MyGo. The proposed integrations and future work described below
are historical, not instructions to port apps or extend the kit.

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
| `suite/go.mod` | Wails v3 is direct for the desktop core. Godbus is indirect until suite code first imports it. |
| `suite/desktop/` | The windows and their frame, title bar facts, menus, dialogs, tray, single instance, kept size, quit, page policy and opener. |
| `suite/bridge/` | The line bridge from a window to a daemon. |
| `suite/jobs/` | The serial job queue and the console log, for the command center. |
| `suite/api.txt` | The Go module's exported API, pinned. |
| `suite/gallery/` | A Wails app, a module of its own, that shows every control and shell. Its Go and web manifests have Dependabot entries and are risk paths, as the kit's are. |
| `suite/web/` | The npm package: `package.json`, `src/`, `test/`, `CHANGELOG.md`, `LICENSE` (MIT) and `NOTICE`. |

### The look

`suite/web` carries lodge-ui 0.7.0's files unchanged, with its history:
`tokens.css`, `accents.css`, `theme.css`, `base.css`, `fonts.css` and the
framework-free `./theme`. Its export paths are the same under the new
name, so an app changes only its import's package name. Its rules stay as
[the suite web spec](../specs/suite-web.md) pins them. The tests move with the files, among them the contrast test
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
accent (`MessageRow.contrast.test.tsx`). No one color can reach 4.5:1 both
on the window and on the accent, in either scheme. So `--text-tertiary`
keeps its value, and a new token, `--accent-contrast-muted`, is the
secondary and tertiary text on the accent. Frostmail's row takes it when
Frostmail adopts the kit's controls.

The look's contract moves with it: lodge's `specs/ui-package.md` becomes
this repository's `specs/suite-web.md`. lodge keeps an indexed page that
points to it.

### Controls

**2 subpaths, so that nothing old changes.**
- **`./react`:** lodge-ui 0.7.0's React API, exactly. That is every
  export, prop, type and helper (`IconButton`, `iconButtonClass`, `Menu`,
  `MenuEntry`, `MenuProps`, `Prompt` and its types, `highlight`, `Sheet`,
  `Splitter`, `WindowControls`, `windowPlatform`, `WindowPlatform`,
  `useNarrow`, `cx`). It is frozen.
  - Every export but `WindowControls`, `windowPlatform` and their types is
    deprecated.
  - A deprecated export is removed only by a breaking tag, after the
    maintainer has found no import of it in any app's `main`.
  - `WindowControls` and its platform helpers are permanent, and
    `./controls` re-exports them.
- **`./controls`:** the new controls and the shells. They are shadcn/ui
  components on Base UI, copied into `suite/web/src/controls/` and
  restyled onto the suite's tokens
  ([ADR-0017](../adr/0017-build-the-suites-controls-on-shadcn-ui-and-base-ui.md)).
  Apps import them and never copy them. A name may repeat one in `./react`
  (`Sheet`); the 2 never share a module.

The [Button contract](../specs/suite-web.md#button) pins the native form
behavior, accessible name and five variants. The
[form controls contract](../specs/suite-web.md#form-controls) covers
caller-owned values, Field validation and Select portal and focus behavior.

**Taking the controls.** An app that adopts `./controls` does 2 things:
- it imports `controls.css` after `theme.css`;
- it adds the kit's `src/controls/` to Tailwind's `@source`, since Tailwind
  scans no `node_modules`.

An app that has not adopted them keeps its `@source` on the files it uses
today, so it gets no new CSS. Each version bump checks that its built CSS
is unchanged.

**The theme bridge** is `controls.css`:
- **Its own namespace.** The copies' class names are rewritten from
  shadcn's to the bridge's own: for example `bg-primary` becomes
  `bg-ui-primary`, with `--ui-primary`. Existing utilities keep their
  meaning: `--color-primary` stays the primary text, and `--accent` stays
  the suite's accent. No bridge variable refers to itself.
- **Values from the suite's tokens.** Each `--ui-*` variable is set from a
  suite token, for example:
  - `--ui-background` from `--bg-window`;
  - `--ui-primary` and `--ui-primary-foreground` from `--accent` and
    `--accent-contrast`;
  - `--ui-ring` from `--focus-ring`;
  - `--ui-border` from `--separator`.

  shadcn's `accent` (a hover surface) becomes `--ui-hover` from
  `--selection-inactive`.
- **The full map** covers every variable and utility the pinned copies
  use: state and foreground pairs, overlays, shadows, radius, spacing,
  type, icons and animation. The [bridge table](../specs/suite-web.md#controls-bridge)
  tracks the aliases as each control is added.
- **A gate fails** on an unmapped `--ui-*` variable, a raw color or size in
  a copy, or a text pair below 4.5:1.
- **Radius** becomes a token, `--radius-control`, set to the value the
  suite's controls draw today. The [semantic token spec](../specs/suite-web.md#semantic-tokens)
  pins the radius and contrast pairs.
- **The bridge starts with today's tokens.** Variables that need a new
  token, such as `--ui-destructive` from `--danger`, join it with the
  control that first uses them, after the token exists.
- **Heights** come from `--control-h` and `--row-h`: 28 and 32 under a fine
  pointer, the existing larger values under a coarse one.
- **Portals** (dialogs, menus, popovers, toasts) mount in the app's own
  document, inside a kit container that carries `data-theme` and the
  desktop's accent. They never mount in a reader frame or a sandboxed part.
  See the [provider](../specs/suite-web.md#controls-bridge) and
  [modal surface](../specs/suite-web.md#dialog) contracts for local theme updates,
  nested providers and focus return.
- **Before the controls that need them:** danger, warning and success
  gain tokens, with `-contrast` pairs, and the accent gains
  `--accent-contrast-muted`. They are new tokens and change no existing
  value, so no app's look changes until it draws with them. A change of
  an existing token's value stays a look change in a release of its own
  ([ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md)).

**Provenance.**
- `suite/web/src/controls/UPSTREAM.md` records:
  - shadcn's style and revision;
  - each component's ID and its upstream file;
  - each local change.
- The copies are frostui's source, under Biome, tsc and the tests, with
  shadcn's `@/` aliases resolved to package paths.
- No app runs shadcn's CLI or reaches a registry.
- `suite/web/LICENSES/` holds shadcn's MIT text and Base UI's, cmdk's and
  every bundled library's notices, verified from the versions installed.
  The package's file list keeps them.

**Dependencies.**
- **The set:** Base UI, shadcn's class-name helper and its animation CSS,
  cmdk, and react-resizable-panels. Each joins the package with the first
  control that needs it.
- **cmdk:** it brings Radix's dialog in as its own dependency. The kit
  uses cmdk's input and list inside its own Base UI dialog, never cmdk's
  dialog, so 1 focus trap is tested.
- **Code Block** is text and Copy, with no syntax highlighter.
- **Installed, not bundled.** One manifest installs these for every app,
  but an app's bundle holds only what it imports. A fixture app that takes
  only the look builds a bundle with no React, Base UI or Wails code, and
  a test checks it.
- **Axe** is a development dependency only.
- **No new page policy.** The controls run under the apps' policies as
  they are today. They use no inline script and no `eval`, load nothing
  from the network, and take their styles from the bundle's CSS: Base UI's
  CSP provider is set to inject no style element. `make suite-live` runs
  them under Frostmail's Wails policy and lodge's app policy.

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
| Source list: sections, items, counts | Sidebar | Frostmail, ChairLift (lodge's shell draws its own, in the look) | S–M |
| Settings layout with search | the kit's own, of the above | Frostmail, ChairLift, frostnotes | S–M |
| Toolbar that fits its width | the kit's own | Frostmail | S |
| Step list: steps with states and timers | the kit's own | ChairLift, Firn | M |
| Connection status and the connecting screen | the kit's own | Frostmail, frostnotes (Porter draws its own, in the look) | S–M |
| Status bar, in either shell | the kit's own | frostnotes, ChairLift | S |
| Key map and shortcut help | Kbd, Dialog; the rest is the kit's own | every app | M |
| Window controls | the kit's own (`WindowControls`) | every desktop app | — (exists) |
| Wizard frame (a shell) | the kit's own, of the above | Firn, ChairLift's first run | L |

Each row is 1 unit of acceptance, built in this order: the bridge and the
test harness, the token releases, the controls, then the shells.

The [states and small parts contract](../specs/suite-web.md#states-and-small-parts)
covers Empty, Loading, Problem, Spinner, Progress, Badge, Avatar and CodeBlock.
Their gallery view shows both progress modes, a local avatar image and
initials, and the keyboard Copy action with visible feedback.

The [tabs and search contract](../specs/suite-web.md#tabs-and-search)
covers Tabs, ToggleGroup and SearchField. The suite gallery's
`?example=tabs-search` view shows arrow-activated tabs, single and
multiple toggle groups and a controlled search field with a clear action.

The [toolbar contract](../specs/suite-web.md#toolbar) covers `Toolbar`.
It keeps the actions that fit and moves the rest, in order, into the
browser menu; the gallery's `?example=toolbar` view narrows a live toolbar
with a width slider so the overflow appears and restores.

The [panes and source list contract](../specs/suite-web.md#resizable-and-sourcelist)
uses the pinned react-resizable-panels group and shadcn Sidebar's
section, row and badge structure. Apps own pane percentages and the current
source. The gallery uses the same controls for a wide side-by-side layout
and a narrow stacked layout.

The [cards and rows contract](../specs/suite-web.md#cards-and-rows)
covers Card, PageHeader, SectionHeader, KeyValues, SwitchRow, CommandRow
and Collapsible. The suite gallery's cards and rows view shows a page and
a section header, a titled card with key-values and a footer, switches in
off, on and disabled states, command rows with a shortcut hint, and a
closed and open disclosure. It also shows a disabled command row and a
disabled disclosure, both outside the keyboard path.

The [settings layout contract](../specs/suite-web.md#settingslayout) composes
the source list, search field, cards and empty state. The app owns the
selected page and the state of its setting controls. The gallery shows a
selected page, a matching setting on another page and an empty search.

The [Status controls contract](../specs/suite-web.md#status) covers
StepList, ConnectionStatus, ConnectingScreen, StatusBar and StatusBarItem.
The app supplies the step and connection states. The components display
elapsed time and announce connection transitions. The gallery shows the
four connection states with the same step list and status bar.

**The rules:**
- **Joining:** a control used by 1 app only joins with that app's plan.
  Examples are a data table, a chart, a tree, a date picker, a diff view,
  a find bar and a chat view.
- **Controlled:** an app passes a control's items and state, and receives
  its events. The kit holds no app's state store.
- **The palette:** it ranks as the MyGo kit's `Match` ranks, in the kit's
  code, and cmdk does not filter or sort a second time. The
  [palette and autocomplete contract](../specs/suite-web.md#command-palette-and-autocomplete)
  pins the source behavior:
  - each item has a stable ID;
  - a source answers now or later, and a query's ID drops stale answers;
  - loading, error and empty states;
  - an empty query lists every command grouped, with groups in the order
    of their first command, as the MyGo kit's `Filter` does;
  - a query gives 1 ranked list, best first, and ties keep source order,
    then item order, as the MyGo kit's ranking does;
  - a second item with the same ID is dropped: the first source's wins;
  - golden ranking fixtures shared with the MyGo kit, in
    `testdata/palette-rank.json`, which the root's Go test and the kit's
    TypeScript test both read.
- **The key map:** the kit parses and formats chords and holds editor
  scopes, as the MyGo kit's command table does
  ([ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)).
  It shows Cmd for Ctrl on macOS, and draws the shortcut help.
  - It is a pure API. It parses, normalizes and formats chords, matches an
    event, and orders scopes.
  - `Mod` means Cmd on macOS and Ctrl elsewhere.
  - It never fires inside an editor scope or an input method's
    composition.
  - Apps install handlers for their own bindings. The command center
    handles its two window bindings and allows an app to rebind them.
- **Tests:** the [web controls harness](../specs/suite-web.md#web-controls-verification).
  - Vitest on happy-dom, with fake timers and reduced motion.
  - Axe's rules include portal content, with a fixture that must fail.
  - Keyboard cases: opening, moving, choosing, dismissing, and the focus's
    return, also when the trigger is gone.
  - Real-window cases in `make suite-live` on WebKitGTK: layout, contrast,
    focus traps, inertness, and native menus and dialogs.
  - The composites' state contracts are in the spec. The
    [confirmation queue](../specs/suite-web.md#confirmdialog) covers busy
    state and default Cancel. Other contracts cover a toast's countdown
    and pause, the wizard's validation,
    its steps and timers, and Back, Cancel and close.
- **Look:**
  - **Gallery:** each control is drawn in the gallery, in both schemes and
    in its states (hover, focus, disabled, selected, error, busy, open,
    narrow). Its pictures are the kit's reference.
  - **Adoption:** when an app replaces its own control with the kit's, the
    adoption PR shows the same fixture before and after, at the same size,
    font, scheme and accent. It names each difference, and the
    maintainer's merge accepts them.
  - **Re-pin only:** a re-pin with no adoption must leave the built CSS
    the same, apart from the tokens that the releases in between add, as
    their changelogs name them.
  - **Pictures and behaviour:** pictures do not prove behaviour, so tests
    go with them.
- **Motion** follows `prefers-reduced-motion`.

### Shells

Every shell starts with [`TitleBar`](../specs/suite-web.md#titlebar) from
`./controls`, which draws the desktop's facts from `./desktop`'s `chrome`:
- the window buttons, on the side and in the order that the desktop's
  decoration layout names. On Windows they are its caption buttons at
  the right; on macOS, its traffic lights at the left, which the system
  draws;
- a double click acts as the desktop says;
- the bar is a drag region except over its controls.

In a browser or lodge's frame, the title bar draws no window buttons.
Linux opens the compositor's window menu on right click. Windows opens
its system window menu from the page-drawn title bar.

- [**PaneWorkspace**](../specs/suite-web.md#paneworkspace) places the app
  toolbar in `TitleBar` and the app's sidebar and panes in a horizontal
  `Resizable` group. At 599 px or below, the title bar keeps the app toolbar
  and each pane, including the sidebar, opens as a named sheet from its own
  button. Dismissing a sheet returns focus to that button. This is
  Frostmail's layout, built in [P4-S3](../plans/suite.md#phase-4--the-shells-medium).
- [**CommandCenter**](../specs/suite-web.md#commandcenter) is the web form
  of the MyGo kit's [command-center shell](frostui.md#the-command-center-shell),
  built in [P4-S4](../plans/suite.md#phase-4--the-shells-medium). The top bar
  wraps the brand, palette field, app actions, optional console toggle
  and main menu in `TitleBar`. A rail of pages with counts and a footer
  sits next to the page and its optional vertical console split. The
  status bar sits under both.

  Ctrl+K opens the palette and Ctrl+J toggles the console. The app
  can rebind both using the key map. When the room left by the brand
  and trailing controls drops below 180 CSS pixels, the palette field
  becomes a named icon button in the same position
  ([ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md)).
  [ConsoleView](../specs/suite-web.md#consoleview) filters app-supplied
  lines by level and text together, follows new lines when enabled,
  copies the shown lines and asks the app to clear its output.

- [**Wizard**](../specs/suite-web.md#wizard) has a step rail, a page
  header, a footer, step dots and an optional hero. The app owns the
  page, values and navigation
  ([P4-S6 and P4-S7](../plans/suite.md#phase-4--the-shells-medium)).
  The rail marks the current step. The footer offers Back, Next and
  Cancel by default or renders an app-supplied list of actions. On a
  page change, the frame focuses the requested enabled action or the
  page heading ([P6-S0](../plans/suite.md#phase-6--windows-from-frostmails-client-medium)).
  A running step or pending guard disables the footer actions. Desktop
  close requests are refused while a step runs, with the app's reason
  (see the quit and close rules).
  It was designed with installer and first-run flows in mind. Firn and
  ChairLift do not port these flows to the suite.

No further shells are planned.

### Desktop integration

The [desktop core](../specs/suite.md#desktop) implements
[P5-S1](../plans/suite.md#phase-5--linuxs-desktop-large): application
identity, role windows, single-instance forwarding and kept window size.
P5-S2 adds the asset policy, the window-policy decisions, the opener and
the loopback sink. Platforms refuse untrusted app routes until native
policy is proven. P5-S3a adds Linux's client-side
frame, decoration settings, compositor menu, GTK popovers, portal
appearance and spelling. The gallery's Go tests open the popover and
check its choice and dismissal, and use the compositor state to verify
title-bar double-click. P5-S3b attaches the Linux policy and sink before
WebKitGTK loads a page and routes browser dispatch through the kit opener.
Its gallery checks lift the refusal on GTK 4 Linux builds only. P5-S4
binds the role-window Desktop service and wires its Wails adapter. The
live gate checks that a GTK popover's selected item reaches its calling
page and that native confirmation cancels on Return and Escape.

**Go.** `desktop` builds the Wails application for the app:
- its ID and its single instance, with the second launch's arguments
  handed to the first;
- its windows by role: the URL, the size, whether one or many, which
  closes with which;
- the tray with its close-to-tray choice;
- the kept size of the main window;
- the quit and close rules:
  - **Who may refuse.** A window may refuse to close only if its role says
    it may. Its page decides, and shows the reason in its own words.
    For example, a page could refuse while an operation cannot stop.
  - **Each request** carries an ID and its kind: the title bar, the
    compositor, a dependent window closing with its owner, a quit from
    the app, or a quit from the system. A page's answer to an old ID is
    ignored.
  - **Hiding to the tray** is not a close, and asks nothing.
  - **A quit from the system** reaches the kit on Linux through the desktop
    portal's session monitor (`org.freedesktop.portal.Inhibit`, version 3;
    [ADR-0020](../adr/0020-hear-linuxs-quit-from-the-system-through-the-session-portal.md)).
    At Query End the kit asks the windows, requests a logout hold that
    names the app, and answers the portal within its second. The answer
    waits on no window work or window lock.
    Agreement seals admission and brings forward an owed answer. The kit
    quits and releases holds after the write completes or fails permanently.
    On refusal, a timely hold with the window's reason replaces the first.
    Late handles close on arrival. A handle confirms only the request.
  - **A quit asks every window that may refuse, and closes none until all
    have agreed**, so a later refusal leaves no window half-closed. A
    window that does not answer within the app's timeout has refused. A
    window that is gone has agreed.
  - **Frostmail keeps its own rules** for unsaved drafts: a compose window
    agrees only after its draft is durably saved, or the user has chosen
    to close without saving.

It binds one service, `Desktop`, whose methods a page calls by name
against its own role window. P5-S4 implements the window, chrome,
popup, file-dialog, confirmation and print calls. P5-S5a adds
notifications and Go-owned tray behavior, including close-to-tray when
the app's tray item is hosted. P5-S5b adds role-scoped file drops,
allow-listed desktop entry launch, and the app-wide scheme override.
P5-S6 wires role-scoped close requests and answers and Wails app quit.
Its live gallery checks that the running wizard refuses through Go and
displays the same reason.
See the [desktop spec](../specs/suite.md#desktop)
and [Phase 5](../plans/suite.md#phase-5--linuxs-desktop-large).
The list also holds later steps' calls:
- the window's commands;
- `chrome`, the title bar's facts;
- a popover menu at a point, which answers with the chosen item;
- the open and save dialogs;
- **the question and warning dialogs**: a typed answer, affirm or cancel,
  with cancel the default and Escape. Outside a Wails window, the call
  goes to the app's own confirm dialog. It never answers affirm on its
  own;
- **files dropped on a window**: only in window roles that opt in, and as
  a typed event to that window alone. The app decides whether it uses a
  file's path or its bytes; Frostmail uses bytes when its daemon cannot
  read the path. A drag inside the page is not a file drop;
- a link opened after the opener's check;
- **print:** the system's print dialog for the calling window's page,
  where the platform has one. It answers whether it showed one, and the
  page prints with `window.print` when it did not;
- **another desktop app, launched by its ID**: on Linux, a desktop entry's
  ID from the app's own allow-list. A missing app is an error the page
  shows. Windows and macOS have none until their phase;
- a notification;
- **the scheme**: the desktop's, unless the app sets light or dark. The app
  keeps the setting and can reset it to the desktop's. A change reaches
  every window at once. In lodge's frame, lodge's setting wins.

An app binds its own service beside it for its own methods. A test holds
the names in the Go service and in `./desktop` together, as Frostmail's
`shell_test.go` does today.

**Options.** The kit reads no app's environment variables. An app passes
its options:
- its ID and labels;
- whether the client-side frame is on;
- a development URL. With it set, the app runs with no sink (see the page
  policy);
- WebKitGTK's workarounds;
- the window-state file's path. The schema of Frostmail's `window.json` is
  kept: `width`, `height`, `maximised`. It keeps a size and no place, on
  every platform;
- the roles that may refuse a close (`MayRefuseClose`), and how long
  negotiation waits (`QuitTimeout`);
- the tray's menu, its count and its click, and a notification's IDs and
  click, each as a callback;
- the exact desktop entry IDs that may be launched, the initial scheme
  override, and each role's file-drop opt-in.

**Page.** `./desktop` is framework-free TypeScript. Its
[web contract](../specs/suite-web.md#desktop) and
[Phase 4](../plans/suite.md#phase-4--the-shells-medium) cover `Desktop`,
chrome snapshots and changes, window commands, popup menus, typed
confirmation, and close requests and answers. The browser adapter gives
the page an empty button layout, ignores window commands, returns null
for a popup menu so the caller can show `DropdownMenu`, and uses the app's
`ConfirmDialog` for questions and warnings.

`./controls` holds `DesktopProvider` and its `useDesktop` and `useChrome`
hooks. The provider selects the Wails adapter after the top-level native
runtime initializes; it otherwise uses the browser adapter. The gallery
can still inject fixture chrome. The Wails adapter loads the host's copy
of `@wailsio/runtime` on demand; ordinary pages and frames do not fetch it.
Chrome notifications target the originating role window for window
changes and all open role windows for appearance changes. A page refreshes
its snapshot before notifying its listeners. The provider updates the root
theme only in a top-level Wails window, not in Lodge's frame.

**What each platform does:**

| | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Frame | GTK's client-side frame, no system title bar (cgo) | Wails' frameless window with the system's resize border, and its system menu on a right click of the title bar | Wails' hidden title bar, inset |
| Window buttons | The page's, by the decoration layout | The page's caption buttons | The system's traffic lights |
| Popup menu | GTK popover menu (cgo) | The page's own: `popupMenu` answers none, and the caller shows `DropdownMenu` | Wails' context menu |
| A text field's menu | WebKitGTK's | WebView2's, cut to editing and spelling | WKWebView's |
| Print | The page's `window.print` | The system's print dialog | The page's `window.print` |
| Accent, scheme | The settings portal (godbus) | The system's, through Wails | The system's, through Wails |
| Spelling | WebKitGTK's, in the system's languages (cgo) | WebView2's | WKWebView's |
| Tray, notifications | StatusNotifierItem and D-Bus, through Wails | Wails tray, with the count on the taskbar button | Wails' |

Linux's cgo is in `*_linux.go` files. macOS' row uses Wails' options
first, and its own files only where Wails has none. A platform file
exports nothing.

- **Linux is built first.**
- **Windows' column is Frostmail's Wails client's**, with its tests
  ([ADR-0019](../adr/0019-take-windows-from-frostmails-wails-client.md)).
  Wails has no API for WebView2's policy. The kit's Windows reader uses
  reflection to read its three fields and returns an error naming any
  incompatible field. The reader is exercised by the desktop fixture.
  [P6-S3](../plans/suite.md#phase-6--windows-from-frostmails-client-medium) brings the first production
  callers and sets the policy with WebView2's COM calls from pure Go.
  Windows still refuses untrusted routes. A Wails bump or a change to the
  reader merges only with the Windows live job green.
- **macOS comes last.** Its part of the plan starts by finding out which
  Wails APIs hold the page policy below on WKWebView.
- **Until then**, the module builds and passes its tests there, with
  plain fallbacks.
- **Fail closed:** until a platform's page policy has been shown in a
  real web view of that platform, `desktop.New` refuses app routes for
  untrusted content there. The refusal lands with the page policy itself,
  before any tag ships the desktop module. It lifts on a platform only
  when all 5 rules (the CSP, navigation, new windows, the opener and the
  sink) are shown there with the shipped code. If a rule has no Wails API that
  holds it, the plan stops and is revised.
  Where a platform puts the policy on a web view after the window has
  one, as WebView2 does, each window's untrusted routes also wait for
  that window's web view to have it: before the first install, from a
  browser process's failure until the replacement has it, and for good
  after an install fails. A page refused while its window waits gets
  the kit's holding page, which replaces itself with its own address
  (without its fragment) once the window's web view has the policy,
  under a policy of its own that an app's added policy does not touch. A frame that cannot run that recovery (its `sandbox` lacks `allow-scripts` or `allow-same-origin`) is not loaded before admission: its parent page sets its address once the window is `installed`
  ([P6-S3b](../plans/suite.md#phase-6--windows-from-frostmails-client-medium)).
- **Allowed fallbacks:**
  - no compositor window menu;
  - no settings portal: the kit's accent and `prefers-color-scheme`;
  - no tray host: no tray, and closing the main window quits;
  - no Inhibit portal of version 3: no quit from the system, and the
    session ends the app as it would without the kit;
  - no spelling languages.

**Page policy.** The kit holds it, and an app adds to it, never removes
from it:
- **CSP:** every page gets the app's content security policy. It loads
  from app sources. Additional policies constrain the resulting page further.
- **Navigation:** the web view's navigation policy keeps a window on the
  app's own origin, and on the development URL only in a development
  build.
- **Links:** a link asks for a new window and gets none. It opens in the
  system's handler only after a press, and only after the opener's
  allow-list check: `http`, `https` and `mailto` by default, plus the
  schemes the app names
  ([ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)).
  On Windows, the press for Wails' `Browser.OpenURL` comes from the
  notice a web view's window gets when the primary button goes down in it
  ([ADR-0021](../adr/0021-hear-a-windows-press-from-its-parents-notice.md),
  from [P6-S3a](../plans/suite.md#phase-6--windows-from-frostmails-client-medium)'s
  probe). [P6-S3c](../plans/suite.md#phase-6--windows-from-frostmails-client-medium)
  brings it, with a drag check when the page asks, and a new-window request that needs the press too. Until it
  merges, such a request opens nothing on Windows. A keyboard makes no press, so with
  none unspent, a keyboard activation opens nothing on either platform.
- **App routes:** an app mounts its own routes on the kit's asset server
  with their own policy, such as Frostmail's sandboxed mail parts. The
  kit's policy still wraps every other page.
- **The sink:** every web view has a proxy for every address, loopback
  included, and the proxy is the sink, a listener of the app's own that
  closes each connection and sends nothing on
  ([ADR-0018](../adr/0018-give-every-web-view-a-proxy-that-sends-nothing-on.md)).
  A web view connects to a link's host on the press, and on a page's
  `preconnect` hint, before any rule above is asked; the sink ends those
  connections on the machine. `desktop.New` opens it before any window
  and returns an error when it cannot, except with a development URL. No
  option takes a web view off it. Tests set `Options.SinkObserver` to read
  what each connection asked. The listener owns and closes the connection.
- **On WebView2,** P6-S3 will answer a request that is not the app's own
  in the app, with a 403 and no body, since WebView2 sends a
  refused navigation's request. The app's origin, the empty pages a frame
  starts as, and `data:` and `blob:` addresses pass.

### The bridge

`bridge.Register` installs a named Wails stream on the desktop. Each page
open gets its own connection, even when two windows share a role. The
[bridge contract](../specs/suite.md#bridge) defines the framing and lifetime.
- **The app supplies the dialer.** It gets the opening role window and a
  context tied to that window and stream. Where the connection goes (a Unix socket, a named
  pipe, lodge), with which credentials and after which greeting, is the
  app's.
- **The kit owns:**
  - the LF framing, with a maximum payload length the app sets;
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

The console view and the status bar draw them. The app passes its
`app.Event.Emit` method to `jobs.WailsEmitter`. The jobs package calls
that function with the event name and a single payload.

For [P4-S5](../plans/suite.md#phase-4--the-shells-medium), the
[Go queue](../specs/suite.md#jobs) can run headless through the same app
callback. On the page, [JobsSource](../specs/suite-web.md#jobs) registers
its event listener before requesting the snapshot, then uses the sequence
to apply later updates. The app can show job progress in `JobCard` and
pass the console lines to `ConsoleView`. P4-S8 covers the live gallery tour.

### Versions and gates

- **1 tag, `suite/vX.Y.Z`, for both halves.**
  - The first, `suite/v0.8.0`, is cut with an explicit version.
  - After it, `make bump-suite` takes `svu next` over `suite/v*` tags and
    only the commits under `suite/`.
  - The PR before a tag sets `suite/web/package.json`'s version and the
    top heading of `suite/web/CHANGELOG.md`, and a test holds the 2 equal.
  - `make bump-suite` refuses unless the tree is clean and equals
    `origin/main`, the version equals `package.json`'s and the
    changelog's, and `make suite-check` passes. It pushes an annotated
    tag.
  - After a tag, an empty directory outside any checkout resolves it
    through Go (with `GOPROXY=direct`, `Origin.Hash` is the tag's commit)
    and pnpm (the lock's resolution names that commit).
  - The changelog carries lodge-ui's entries and both halves' changes
    from then on.
  - The root's `v*` and `workspaceui/v*` series are unchanged.
  - The Go API is pinned in `suite/api.txt`, as the root's `api.txt` is,
    and the web package's exports in `specs/suite-web.md`. `./react`'s
    API is held to lodge-ui 0.7.0's by a test, and every 0.7.0 export path
    stays.
- **An app that takes both halves** (Frostmail's Wails client) has a test
  that its `go.mod` and its `package.json` name the same `suite/` tag. A
  bump that fails in either half is reverted whole.
- **The gallery** is a module of its own, never tagged. It builds on the
  source under review: Go's `replace ../`, and the web package linked
  from `../web`. Apps' own gates are the check against released tags.
- **The gate map.** Each check has a local command and a CI job per required
  platform. The
  root's `CGO_ENABLED=0`, js/wasm and cross-build loops keep their
  modules, and their guards keep their scope.
- **`make ci` lists the hosted targets directly.** Its prerequisites are
  `ci-legacy`, `suite-check`, `suite-cross` and `suite-live`. The local
  `make suite-ci` aggregate runs the three suite targets. Both aggregates
  serialize their prerequisites to protect the shared frozen web install.
  - The `verify` job keeps its name and setup, and runs `make ci-legacy`.
  - The `cross-build` jobs stay as they are.
  - Each suite target runs in exactly 1 job with its own setup, so no job
    runs a check it has not prepared (baseline B12).
  - `TestCIJobsRunEveryMakeCIPart` holds this.

  | Local target | What it runs | In `make suite-ci` | CI job |
  | --- | --- | --- | --- |
  | `make suite-web-check` | `pnpm install --frozen-lockfile` with mise's Node and the `packageManager` pnpm, then Biome, tsc and Vitest in `suite/web`, the contrast tests included | yes | `suite` |
  | `make suite-check` | `suite-web-check`, then tidy, vet, the pinned lint and tests (with `-race`) in each module of `SUITE_MODULES` (`suite`, then `suite/gallery`), plus the production-tag desktop race tests, on Linux with cgo | yes | `suite` |
  | `make suite-live` | the gallery in a real GTK 4 window: `xvfb-run`, `dbus-run-session`, openbox, `GDK_BACKEND=x11`; it waits for the page's ready event, never a sleep, and takes its pictures. Its display stack is a local prerequisite, as Node is | yes | `suite-live` |
  | `make suite-cross` | `go vet` of `SUITE_MODULES` for windows/amd64 and windows/arm64 | yes | `suite` |
  | [Native gallery gate](../../suite/gallery/README.md#native-builds-and-tests) | vet and test `SUITE_MODULES`, then build and check the production Wails executable and frozen Vite bundle on Windows without cgo | no: the exception of [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md) decision 6 | `suite-windows` |
  | Same native gate | the same checks on macOS with cgo | no: the same exception | `suite-macos` |
  | [`suite/gallery/live-windows.ps1`](../../suite/gallery/live-windows.ps1) from the repository root on Windows with Go and Node | builds the [desktop fixture](../../suite/desktop/native_live_windows_test.go) with `go test -c -tags integration,production` and `CGO_ENABLED=0`, then runs `TestTheWebViewIsFound` in a real WebView2 window. It keeps run files under `build/suite-live-windows` | no: the same exception | `suite-windows-live` |

  The jobs pin actions by SHA and check out with `persist-credentials: false`.
  The `suite-windows` and `suite-macos` jobs use `permissions: {}`.
  The `suite-windows-live` job uses `permissions: {}` and runs the script
  with PowerShell Core on `windows-2025` with a 20-minute timeout. It
  runs on pull requests, pushes to `main` and the merge queue.
  The `suite-windows` job uploads `native.sh`'s production `gallery.exe`
  after every successful build as `suite-gallery-windows-<SHA>` for 30
  days. It logs the full SHA from `git rev-parse HEAD` after checkout.
  That is GitHub's checkout merge commit on a pull request and the
  pushed commit on `main`.
  The `suite` and `suite-live` jobs grant only `contents: read`.
  The `suite` and `suite-live` jobs install
  GTK 4 and WebKitGTK 6.0 on a pinned Ubuntu runner image, which AGENTS.md
  names. The [gallery recipe](../../suite/gallery/README.md) describes the capture and policy checks. A change of the look commits the changed pictures (Linux only).
- **Required checks:** `verify`, `suite`, `suite-live`, `suite-windows`
  and `suite-macos` are required on `main`. The maintainer adds
  `suite-windows-live` after P6-S2 merges and the job passes on `main`.
- **Real windows:** hosted Windows and macOS runners build and test. A
  policy rule on Windows or macOS counts only when it is seen in a real
  web view, on a runner that opens one or on a real machine.
- **Each lodge web app's re-pin** shows that its built CSS is the same
  before and after.

## Operational notes

- On Linux the module needs cgo, with GTK 4 and WebKitGTK 6.0 to build. A
  machine without them cannot build the module (Frostmail's host cannot);
  the development machine and CI can.
- The web package is source with no build step. Each app's bundler compiles
  it, and each app bundles its own copy, as lodge's CSP requires.
- An app's Flatpak fetches the web package as a git dependency, as it
  fetches lodge-ui today. Frostmail's Flatpak embeds a UI artifact built
  outside its sandbox from the frozen lock
  ([frostmail ADR-0067](https://github.com/frostyard/frostmail/blob/main/docs/adr/0067-the-flatpak-takes-the-ui-as-built-files.md)).
  Each change of its `suite/` pin rebuilds that artifact and runs the
  offline build again. A change of the Go module regenerates its Go
  sources.
- **Who uses it:**
  - Frostmail pins the web package until delivery item 022; its Wails
    shell stays in Frostmail.
  - Other apps with pins can continue using their pinned versions.

## References

- Rationale: [ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md),
  [ADR-0016](../adr/0016-the-suite-draws-the-web-looks-palette.md)
- The MyGo kit it follows: [design/frostui.md](frostui.md)
- Moved from: [lodge ADR-0027](https://github.com/frostyard/lodge/blob/main/docs/adr/0027-the-ui-package-moves-to-frostui.md),
  [lodge's ui-package spec](https://github.com/frostyard/lodge/blob/main/docs/specs/ui-package.md)
- Extracted from: [Frostmail's Wails client](https://github.com/frostyard/frostmail/blob/main/docs/design/desktop.md#the-wails-client)
- Built in: [plan: the suite kit](../plans/suite.md)
