# frostui: frostyard's desktop UI kit

Living document. Rationale: [ADR-0004](../adr/0004-extract-the-ui-kit-into-its-own-module.md), [ADR-0005](../adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md), [ADR-0006](../adr/0006-a-frame-without-the-rail.md), [ADR-0007](../adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md), [ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md), [ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md), [ADR-0010](../adr/0010-keep-only-a-mailto-links-addressees-subject-and-body.md), [ADR-0012](../adr/0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md), [ADR-0013](../adr/0013-hold-text-to-7-to-1-under-high-contrast.md).
Contracts: [spec: API stability](../specs/api-stability.md).
Built in: [roadmap](../plans/roadmap.md), [the Frostyard look](../plans/frostyard-look.md).

## Overview

`github.com/frostyard/frostui` is a thin layer over MyGo's native UI package
(`github.com/egoist/mygo/ui`) that gives frostyard's desktop apps one look
and one set of behaviors. It came out of ChairLift's `internal/frostui`
([ADR-0004](../adr/0004-extract-the-ui-kit-into-its-own-module.md)). Four
apps build their windows from it: ChairLift (frostyard/chairlift), Frostmail
(frostyard/frostmail), Frostnotes (frostyard/frostnotes) and the Firn GUI
installer (the `gui/` module of frostyard/firn). It builds without CGO
for Linux, Windows, macOS and js/wasm
([ADR-0005](../adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)).

```
app state ──► Shell.View(Frame{…}) ───► top bar · rail · page · console · status bar
                    │                          ▲
app pages ──► Card, Figures, CommandRow, …     │ Rev() / signals (post)
                                               │
app changes ──► Jobs.Enqueue(Job) ──► Run on a goroutine ──► Done on the UI thread
                         └──► Console (start, output, end) ──► ConsoleView
```

![The command-center example mid-sync](../images/commandcenter.png)

The picture is `examples/commandcenter` drawn by its snapshot test
(`make snapshot`).

## Design

### The command-center shell

For Wails apps, the suite web package provides
[`CommandCenter`](suite.md#shells) with the same frame and a filtered
console over app-supplied lines. Apps can use the suite's
[Go queue and page stream](suite.md#jobs) to supply those lines and show job progress.
The suite’s [Go desktop core](suite.md#desktop-integration) owns role
windows, single-instance launch forwarding and kept window size. On GTK 4
Linux it also supports a hosted tray and notifications.

`Shell` (`shell.go`) is the window: a top bar (brand, a field that opens the
command palette, the app's buttons, a main menu), a left rail of pages with
counts and a footer, the page area (scrolled, padded, at most 1320 DIPs
wide), an optional console split under it, and a status bar of clickable
items. The app keeps one `Shell` in its state and calls
`Shell.View(Frame{…})` once, from its root view; the `Frame` says
what goes where: `Nav` (sections of `NavItem`, with a `Badge` and a
`Shortcut` for the tooltip), `Actions`, `Menu`, `RailFooter` (the running
job's `JobCard`, a host card), `Content` (the selected page), `Commands`,
`Status` and `StatusEnd`, and `ConsoleData`. `Shell.Selected()` is the
rail's page, tracked; the app reads it to pick `Content` and calls
`Shell.Select` to navigate. `Nav`, `Commands`, `Status` and `StatusEnd` are
functions, read where they are drawn, so a count changes in place.

In a narrow window the brand and the bar's trailing controls (`Actions`,
the console's button, the main menu) keep their size, and the palette field
gives way: from 380 DIPs down to 180, then to its compact button
([ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md), see
[narrow bars](#narrow-bars)).

The shell binds Ctrl K (palette) and, with a console, Ctrl J (console), and
draws the shell's `Dialogs`, its `Info` dialog and the palette over the
page. An app binds its own shortcuts with `ui.Shortcut` and lists
them with `ShortcutsBody` in `Info`.

**The pattern** an app follows: a rail of the places it has (pages,
mailboxes, notebooks), the palette for every command, including "Go to"
each page, the console as an activity log of what the app runs, the job
queue for every change, and the status bar for the state of the current
run. `examples/commandcenter` is the reference: a pretend mail sync with an
overview, an accounts page of `CommandRow`s and a settings page of
`SwitchRow`s.

### The frame without the rail

`paneshell.go`
([ADR-0006](../adr/0006-a-frame-without-the-rail.md)): `PaneShell` is the
window of an app whose content is its own panes. The app keeps one and calls
`PaneShell.View(PaneFrame{…})` once, under a hidden title bar as
`Shell` is: the top bar is the drag region and keeps clear of
`ui.Current().TitleBar()`'s room.

![The three-pane example with a delete to undo](../images/threepane.png)

The picture is `examples/threepane` drawn by its snapshot test.

The top bar takes one of two shapes:

- **Segments.** `PaneFrame.Panes` draws panes, and each `Pane.Bar` is the
  part of the top bar over its pane, in the pane's own column, so it follows
  the pane's width exactly. A collapsed pane takes its segment with it. The
  bar's end (the palette field, `End`, the console's button and the main
  menu) is the window's, not the last pane's
  ([ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md)): it is
  drawn once, above the segments and their separators, before the window
  controls, and the part of a segment under it is padding. It lies over the
  end of the last segment and, when the last pane is too narrow, over the
  segments before it.
- **A bar not split.** Without `Panes`, `Start` follows the toggle, the
  palette field is in the middle of the window, and `Content` draws the
  rest: full height, not scrolled, not padded.

Either way the frame owns the order every app shares: `SidebarPane` puts the
toggle at the far left (of `SidebarPanes`, or the shell's `Panes`);
`PaletteField`, the same widget everywhere; then `End`, the console's button
and the main menu (`Menu`) last before the window controls. Right to left
the order is mirrored, and the end is by the window controls at the left.
The status bar starts with `Connection`, then `Status`, and ends with
`StatusEnd`.

Ctrl K opens the palette, except inside a text editor: an element around the
focus that binds the key hears it first, and `PaneFrame.InEditor` keeps it
for an editor that cannot. Ctrl Shift P opens it from everywhere. With
`PaneFrame.Table` the [command table](#command-table) owns the shortcuts
instead, and `InEditor` is not read.

The console (`ConsoleData`) is a split under the panes, closed by default.
Ctrl J, the top bar's button and the palette's command toggle it;
`ConsoleCommand` is the command, added to the palette unless the app's
commands have its ID (`ConsoleCommandID`). Its separator takes the same
keys as a pane's, and the app may save its height with `ConsoleHeight()`
and restore it with `SetConsoleHeight`.
`ConsoleView.Title` names the pane ("Activity"), `Offered` limits its levels
(a level not offered has no toggle and shows no lines) and `EmptyNote` is
what it says while empty.

The shell draws the window's toasts as `TopToasts` does, under the top bar,
so an app does not call `TopToasts` (`ToastCloseLabel` names their close
button).

#### Narrow bars

The sidebar toggle and the trailing controls (`End`, the console's button,
the main menu) never shrink; the apps' items and the palette field give
way, so the main menu stays inside the window and clear of
`ui.Current().TitleBar()`'s room at any width
([ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md)):

- Over segments, the panes' `Bar` items under the bar's end give way first.
  The field then fits the room the last segment has beyond the trailing
  controls, from 300 DIPs down to 160. With less, the field is drawn
  compact, and when even that end is wider than the last segment, it
  reaches over the segments before it, whose `Bar` items give way too.
- In a bar not split, the field shrinks first, staying in the middle, from
  380 DIPs down to 180; then `Start` gives way (it clips); then the field
  is drawn compact.
- The compact field is an icon button with the field's name ("Search or
  run a command"), its tooltip ("Command palette (Ctrl K)") and its key for
  assistive technology; a click opens the palette, as Ctrl K does. Being
  the same control in the same place of the shared order, it keeps the
  shared look better than moving the field to another segment would.

The bar follows the widths of the toggle, the trailing controls and its
end as tracked sizes, as `Panes` follows its room, so it lays out again
only when one changes. The end of a bar of segments comes after the
panes in the order Tab moves the focus and assistive technology reads.
`TestPaneShellBarEndStaysInTheWindow`, `TestPaneShellPlainBarEndStaysInTheWindow`
and `TestShellBarEndStaysInTheWindow` (`barend_test.go`) keep the controls
inside the window, apart, and working.

### Panes

`panes.go`: `Panes.View(func() []Pane{…})` lays panes side by side in
nested MyGo splits and runs once; the panes function runs again when what
it reads changes, and only what changed is made again. The splits are made
again when the panes' IDs, order or sizing (`Width`, `Min`, `Max`,
`Collapsible`) change; a pane's bar and content when its `Key` or `Label`
changes or it gains or loses a `Bar` or `Content`. The other panes keep
their elements and state, as a message list keeps its place while the
reader pane beside it opens another message. A pane's functions cannot be
compared, so a pane whose `Bar` or `Content` becomes another function (a
reader pane given the open message's) names what it shows in `Key`, as the
message's ID; content that changes on its own reads signals instead.
Widths and collapsed panes are kept by ID. A `Pane` has an `ID`, a `Label`
(the region's name), a `Width`, `Min` and `Max`, `Collapsible`, `Bar`,
`Content` and `Key`. The first pane with no
`Width` takes the room left (the last pane when all have one).

A divider is MyGo's splitter and follows its rules: it resizes the pane on
its far side from the pane that takes the room left, takes the arrows in
MyGo's 10 DIP steps once it has the focus, keeps a pane at least 40 DIPs
wide, and a double click resets its pane. Assistive technology calls every
divider "Divider"; the 0.x divider named its pane, which MyGo 1.0's
splitter cannot (see "What MyGo 1.0 cannot express" in
[ADR-0022](../adr/0022-move-the-kit-to-mygo-1-0s-retained-signals.md)).

`Panes.Layout()` returns a `PaneLayout`, a plain struct of widths and
collapsed panes that the app saves, and `SetLayout` restores one, before or
after `View`; widths out of bounds are clamped when drawn. `Toggle` and
`SetCollapsed` hide a `Collapsible` pane and ignore any other ID (a pane
that starts collapsed is set with `SetLayout`), and `Shown`
says what shows, tracked. A narrow window first shrinks the panes in proportion to what
they have above their minimums, then hides `Collapsible` panes, the last
first and the one the app last showed after them; that is not saved. A
hidden pane is a collapsed side of its split: it stays built and keeps its
state. Collapsing is the split's own, so the kit no longer sets a pane's
width to hide it (the 0.x path behind egoist/mygo#3212).

### Connection status

`connection.go`: `Connection` describes an app's link to its daemon.
`ConnectionStatus` is the status bar's item: a dot with "Local" or the host,
in the warning tone with the reason in its tooltip while `Reconnecting`, and
a button when `OnClick` is set. `ConnectingScreen` fills the window with what
it connects to, the reason, Retry (`OnRetry`) and Details (`OnDetails`), and
is its own drag region. A `PaneShell` draws it for the `Connecting` state, the
first try, with the main menu and the palette still there; `Reconnecting`
keeps the content.

### Action toast

`toasts.go`: `ShowActionToast(ActionToast{…})` shows a toast with an action
and, with `Countdown`, the seconds left, for Undo and Undo Send. Exactly one
of `OnAction` and `OnExpire` runs: `OnExpire` when the toast closes without
the action, by its time, its close button or `CloseToast`. Each call shows a
toast of its own, because MyGo replaces a toast of the same ID without
running its `OnClose`. Neither callback runs when the window closes while
the toast shows, so an app finishes the pending work on close. `TopToasts` draws the action only for these toasts:
others look as before. MyGo stops a toast's time while the pointer rests on
it.

### The coalescing waker

`waker.go`: `NewWaker(post, every)` returns a `Waker` whose `Wake`, safe from
any goroutine, posts an empty function at most once an interval.
Each post moves the waker's tracked `Rev`, so a burst of lines redraws
what follows it once an interval: give a stream's notify function `Wake`:
`console.SetNotify(frostui.NewWaker(win.Update, 60*time.Millisecond).Wake)`.

### Command palette

`palette.go`: `Command{ID, Title, Group, Icon, Keys, Hint, Disabled, Reason,
Run}`. `Match` scores an ordered subsequence, ignoring case: word starts,
runs and a match at the start count more, and shorter texts win among
equals. `Filter` ranks by title and hint (a hint match counts 4 less) and,
with an empty query, keeps the commands in order, grouped by first-seen
group. Up, Down, Enter and Escape work in the field. Opening the palette
(`Show`) and changing the query select the first command and scroll the
list back to it, so the command Enter runs is the one shown highlighted,
never one scrolled off by an earlier opening. Each group's heading is a
row of its own, the list's section header (MyGo's `List.Header`): it is
never chosen, Up and Down pass over it, a click on it runs nothing, and it
stays at the top while its section scrolls. A chosen command runs
after the palette closes, before the page is built (`RunPending`), so a
command that changes the page or asks a question shows in the same frame.

### Job queue

`jobs.go`: `Jobs` runs `Job`s one at a time, in order, so two changes never
race. `Run` works on a goroutine with a cancelable context and a `Progress`
(`Set(fraction, status)`, coalesced so that at most one post waits;
`Log(level, …)` to the console under the job's `Source`); `Done` runs on the
UI thread with `Run`'s error. The queue counts batches (`Batch`: "Job 3 of
10"; a batch is every job queued since the queue was last idle), lists the
batch's jobs in queue order (`BatchJobs`), finds the job of an item by
`Source` and `Key`, and calls `OnIdle` with the batch when the last job
ends. `Find` returns the newest job of the pair that waits or runs, in
`Enqueue` order (the newest queued one, else the running one), else the
newest that ended in the current batch; `Pending` reports whether any job
of the pair waits or runs, so a newer job that `CancelAll` dropped does not
hide an `Unstoppable` one of the same pair that still runs. It recovers a
panic in `Run` as the job's error and logs each job's start ("» title"),
success ("✓ title"), cancel and failure to the console. `CancelAll` drops
the queued jobs (their `Done` gets `context.Canceled`) and cancels the
running one, except an `Unstoppable` job, which finishes and reports its
own result while the queue stays busy (`Stopping`, `CanStop`). A job that
finished despite a cancel keeps its own result. `Duration` formats a job's
time ("1m 03s") and `RunSummary` how a batch ended ("9 done · 1 failed").

### Console

`console.go`, `consoleview.go`: `Console` is a thread-safe ring buffer of
lines with levels (debug, output, info, command, dry run, warn, error),
counts of warnings and errors since the last `Clear`, and a notify function
called after each `Add` from the adding goroutine. `Lines(levels, query)`
filters by level and by text or source; `Text` renders lines for the
clipboard. `Console.Writer` adapts it as a `log` output, with an optional
`Classify` that picks the level of each line: a write of several lines is
split first, so its lines can differ in level and count as warnings or
errors one by one. The writer keeps no partial line between writes (a
write without a final newline is a line of its own) and does not strip
the standard logger's timestamp. `ConsoleView` is the pane: filters by level
(`DefaultLevels` hides debug) and text, follow, pause, copy, clear and
close; its `Subtitle` follows the title ("every command the app runs, as
it runs" when empty). Its header has two rows, so every control shows in a
narrow pane and with larger text: the title and subtitle with the buttons
at the end (Pause, newest line, copy, clear, close), and under them the
level toggles and the filter field, which wrap onto another line where they
do not fit. Only the subtitle gives way, cut short. `IsOpen` and `SetOpen`, `Query` and `SetQuery`, and
`Levels` and `SetLevels` read and set its state. The list follows the newest line until the user
scrolls away or presses "Pause following", a toggle that shows pressed,
with "Paused" beside it, and is announced. Paused, the lines in view stay
as more come, also while the line cap drops old ones; pressing it again
or "Show the newest line" resumes at the newest line. MyGo has no call
that stops a list following its end, so the pane calls the list's
`HoldPlace` each time the lines change while paused.

### Dialogs

`dialogs.go`: `Dialogs.Ask(Confirm{…})` queues confirmations and shows them
one at a time (a destructive action in the danger color, a `Note` with a
password icon for administrator authentication). A confirmation opens with
its action focused, so Enter confirms it, except a `Destructive` one, which
opens with Cancel focused: Enter never destroys by default. `Info` shows content
dialogs, and its Close button, focused as it opens, has no tooltip, so the
first Escape closes it; `ShortcutsBody` and `AboutBody` build the usual two. The dialog
stacks a header row (wrapped title and fixed Close button) above a vertical
scroll container. To leave room for the body in a short window, the title
uses at most half the available dialog height and scrolls independently if
it overflows. The dialog's accessible label keeps the full title. The body
callback's direct children stack vertically with `SpaceM` gaps and stretch
across the available width if they have no width of their own. Short bodies
keep their content height; longer bodies scroll without moving the header.

Prefer content-sized children, or set an explicit height for a child
that needs one. MyGo v0.10.0 measures and lays out the scroll content
without a bounded height. `Grow` on a direct child does not fill the
visible body: there is no finite leftover height to distribute.
`HeightPercent` on a direct child has no height to resolve against, so
it falls back to normal sizing rather than taking a share of the visible
body. A nested layout with its own definite height can size its children
within that height.

The [headless tests](../../dialogs_info_test.go) check short-body sizing,
scrolling, resizing, dismissal and focus in both themes, natively and as
js/wasm. Fixed-height markers also check that direct children with
`Grow(1)` or `HeightPercent(100)` keep their content height in the body
viewport. At 240×480 DIPs in the native Tester, the long header title
wraps beside Close, which stays in the viewport and dismisses the dialog.
The narrow-header check does not assert a line count or run under Node's
non-wrapping text stub. A [narrow, short viewport can lose the body scroll
area](https://github.com/frostyard/frostui/issues/53) when the wrapped header
takes all the available height.

`CodeDialog` shows text exactly as it is (a report before it is sent) in
a scrollable monospaced box with Cancel and an action, and holds no state
of its own.

### Building blocks, rows and visualizations

- `components.go`, `text.go`: `Card`, `CardHeader`, `PageHeader`, `Section`
  and `SectionHeader` (`SectionHead`: icon, title, note, aside, `Quiet`),
  `Figures`, `Pill`, `IconPill`, `ColorPill`, `DotPill`, `SquareAvatar` and
  `Initials`, `IconTile`, `IconButton`, `QuietIconButton`, `PrimaryButton`,
  `PrimaryIconButton`, `LabeledButton`,
  `Banner` (and `BannerClose`, which names its close button),
  `Empty`, `Loading`, `Problem`, `KeyValues` (with `KeyValuesStyle`), `PillTabs`,
  `SoftSelection`, `RowDivider`, `Kbd`/`Shortcut`, and the text styles
  `Title`, `Heading`, `Strong`, `Body`, `Muted`, `Caption`, `Mono`, `Toned`.
- `rows.go`: `JobStatus(RowStatus{…})` draws a row's state at its end (a
  spinner while queued or running, a check, an error, or a note; `Compact`
  for dense rows), `VersionChange` ("1.2 → 1.3"), `CommandRow` (icon tile,
  title with an optional "admin" pill, the command line in monospace, a
  132 DIP status cell and a 72 DIP action cell), `StepTile`, `SwitchRow`
  (returns its switch), `DisclosureCard` (opens in the frame of the click)
  and `TileGrid`.
- `wizard.go`, `toasts.go`: `Hero`, `StepDots` (a progress for screen
  readers, "2 / 5") and `TopToasts` (at the top of the window, each with a
  close button named by the app).
- `viz.go`, `pipeline.go`: `LiveChart` (0–100 series, smoothed), `Legend`,
  `Gauge`, `SegmentBar`, `ToggleTile`, `Pipeline` (stages of steps with
  states; its list is named "Pipeline", and an app chains `Label` to name
  its run), `JobCard` (the rail's running job with a Stop button) and
  `StateOf` (a job's state as a step's).

- `diff.go`: `DiffView` is a native read-only unified diff. Keep it in window
  state and call `SetPatch` with the response text, then `View` with a height
  or `Grow`. It parses only changed text, virtualizes rows, wraps long lines
  and shows old/new line numbers with signed additions and removals. Metadata
  and binary notices remain literal text. Inside a hunk, an empty line is a
  blank context line (`diff.suppressBlankEmpty`, `--suppress-blank-empty`);
  a hunk header whose numbers or range do not fit in an `int` stays literal
  text. The caller owns loading, empty and error states, file selection, and
  any file operations.

#### Icon-only button labels

Callers of `IconButton`, `QuietIconButton` and `PrimaryIconButton` must pass
nonempty text describing the action. Each helper passes the same `label` to
MyGo for the accessible name and tooltip. An empty string violates the caller
contract but is passed through unchanged: the kit does not reject the call,
substitute a fallback label or derive one from the icon name.

`TopToasts` uses MyGo's toast close button directly, not one of these
helpers. Pass a nonempty `closeLabel` for its accessible name and tooltip:
`TopToasts` passes it through unchanged, while `PaneShell` defaults an
empty `ToastCloseLabel` to `"Close"`. `LabeledButton` is a text-and-icon
helper, not an icon-only variant. Its label supplies both the visible text
and the accessible name; leaving it empty omits both.

### Command table

`commandtable.go`: one `CommandTable` holds an app's commands and drives the
keys, the palette, the menus and the shortcuts dialog, so a command has one
ID, title, group, keys and enabled rule. An entry is the palette's own
`Command`, with three more fields: `Bindings []KeyBinding` (the keys),
`Enabled func() (ok bool, reason string)` (decides `Disabled` and `Reason`
as it is read) and `Checked func() bool` (a menu item's check mark);
`Unlisted` keeps it out of the palette. `Command.Resolve` applies `Enabled`
and fills `Keys` from the first binding, which bridges a table's command to
the palette and to anything else that reads `Command`.

- `Bind()` binds the table's keys at the window, once, in the view. The
  first enabled command takes a key two commands share. A focused element
  that takes the key itself (an editor's Ctrl K) gets it first. A key is
  bound only while it works: a command binding it runs now (`Enabled`)
  and its scope lets it work with the focus where it is. MyGo 1.0's
  shortcut that steps aside is not exported, so the table reads this
  again as each key goes down (`Context.KeysDown`), and a disabled or
  out-of-scope key goes on to the window's own shortcut of the same key,
  its fallback. Each key is bound on its own: whether the window's
  shortcut or the table's wins a key changes only as that key starts or
  stops working, never as another command is enabled, added or removed.
  `BindKeys(keys, run)` binds keys outside the table by the same rule.
- `Commands()` fills the palette; `Menu(ids...)` returns a function for
  `Frame.Menu`, `ui.MenuButton`, `Element.ContextMenu` and
  `Element.PopoverMenu` ("" is a separator; nest with `m.Submenu`);
  `MenuItem(m, id)` adds one item; `Shortcuts()` feeds `ShortcutsBody`, a
  line per key; `Tooltip(id)` writes "Reply (Ctrl+R)".
- `Frame.Table` and `PaneFrame.Table` wire a table into a frame, which
  binds it and lists it in the palette after the frame's `Commands`. The
  frame adds the palette's command (`Palette.Command`, on `PaletteBindings`)
  and the console's (`ConsoleCommand`, Ctrl J) to the table, and binds no
  palette or console key of its own, so a key is never bound twice:
  a command of the app's with the same ID stays, and one that binds the same
  key keeps it. While `PaneShell`'s connecting screen covers the window the
  console's command leaves the table. Without a table a frame binds its keys itself,
  as before (`PaneFrame.InEditor`).

**How a key yields to an editor.** MyGo decides a key in this order: a text
input takes what it types and edits with (letters, Backspace, the arrows,
Ctrl+C), then an element around the focus that bound the key
(`Element.OnShortcut`), then overlays, then the window. An editor's own key
handler (`Element.OnTextKey`, or `Element.HandleInput`, which MyGo's code
and rich text editors use) sees a key only when no shortcut claims it, and
a window shortcut claims it. So a window that bound Ctrl K would take it
from the editor. The
table therefore does not register a key while its scope says to step aside,
and the key goes to the editor. `KeyBinding.Scope` says where a key works:

| Scope | Works | For |
| --- | --- | --- |
| `OutsideEditors` (zero value) | everywhere but a text editor | Ctrl K, which is Insert Link there |
| `OutsideText` | only where nothing takes text | a key a one-line field should keep |
| `Everywhere` | wherever the focus is | Ctrl+Shift+P, Ctrl+N |

`ui.Current().FocusTakesText()` tells that text is being typed, but not
whether into an editor or a one-line field, so `CommandTable.Editing` names
the editors. It is a function read as the key is pressed, usually
`editor.FocusWithin()` over the editor's `ui.Element`, kept with
`.Ref(&editor)`. Left nil, any element that takes text counts, so that a key never
goes past a field. An element that binds the key itself comes first in
every scope. A table binds the keys of one window; give each its own. The
rule is [ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md).

### Palette sources

`palette.go`: besides the commands, a `Palette` finds what its `Sources` find
(notes by name, mailboxes, messages). A `PaletteSource` has an `ID`, a
`Title` that heads its results, a `Placeholder`, a `Limit` applied while
other sources show too, and `Query`. The palette calls `Query` on the UI
thread only while it shows the source, once as it opens and once per new
query, never per frame. Commands come first, as the source
`PaletteCommands`, then each source in order, in sections: an item's `Group`
heads it, or the source's `Title`. A source ranks its own results, with
`Match` or `Rank`, which reads no UI state and so runs on a worker.

A source answers with `PaletteQuery.Reply`, at once or later: a worker posts
it through `Window.Update`, since `Reply` belongs to the UI thread. A reply
to a query the user typed past, or to a closed palette, is dropped, and
`PaletteQuery.Context` is canceled then so the worker can stop. A source may
reply several times. The last results stay while a new query is out, so the
list does not flicker, and the footer says "Searching…". The choice follows
its item as results come. `Show` opens every source; `ShowSource(id)` opens
one alone (Ctrl O on notes, Ctrl P on `PaletteCommands`). `PaletteItem.RunWith`
gets the modifiers held with Enter or the click (Ctrl+Enter, Ctrl+Alt+Enter,
Alt+Enter, Shift+Enter).

### Source list

`sourcelist.go`: `SourceList[K]` is a sidebar of items in a tree on
MyGo's `ui.Tree`, a list that builds only the rows in view, so 10,000
notes cost what 20 do. `View(func() []SourceSection{…})` draws
`SourceSection`s; `Children` and `Row` describe the tree. A row's identity
is its section and item, so one mailbox can show under Favorites and under
its account.

- **Sections** are the tree's top rows: never chosen, and a click hides
  their items. They scroll with their rows, as in Mail's sidebar; MyGo's
  sticky headers need a list's `Header`, which a `Tree` does not take, and
  the kit reads none of MyGo's private types to get them
  (`internal/repocheck.TestKitReadsNoFieldByReflection`). A choice that
  lands on a header moves on: the keys that move along the rows (Up, Down,
  Home, End, Page Up and Down) pass it to the nearest item the way they
  went, or the other way at an end, and stay put when there is none; a
  click on the header, Left from an item at the top of a section, or the
  section closing leave the choice where it was. A section's `Tooltip`,
  when set, is what hovering its header shows, as the rule that chooses
  its items; empty, the header shows none.
- **Rows** (`SourceRow`): icon, title, `Tag`, `Busy` (spinner), `Alert`
  (warning sign with a tooltip), `Count`, `Dim`, and `Tooltip`, what
  hovering the row shows (the alert's own tooltip shows over its sign).
- **Selection:** one item, by a click, Up, Down, Home, End and typing;
  Left and Right close, open and move as in any tree. `Selected`, `Select`
  (opens the way to the item and scrolls to it), `OnSelect`, and
  `OnActivate` for Enter and a double click. A choice survives its section
  closing and is forgotten when its item goes. `OnClick` reports explicit
  row clicks. When `OnActivate` is nil, Enter, Cmd+Enter, Cmd+Alt+Enter
  and the second click of a double click also call `OnClick`. With
  `OnActivate` set, those activation events call only `OnActivate`.
  `OnMiddleClick` runs when a middle-button press on a row ends, not
  canceled, with the pointer over the same row, without changing
  selection. The list keeps the press in its own fields, and the row's
  `ObserveInput` tells, by MyGo's hit test, that the release is over it,
  so a release over the header above the row clicks nothing.
  `OpenGeneration` identifies changes to the expanded items.
- **Menus and drops:** `Menu` builds a row's context menu; `DropOn[K, T]`
  makes rows take values of type `T`, highlights a row that accepts, and
  passes the modifiers held (Ctrl or Alt to copy); `DragItems` makes rows
  drag.
- **Rename:** `Rename`, `CanRename`, F2 or `StartRename`. Enter or the focus
  leaving keeps the name, Escape gives up. MyGo's `EditableText` has no way
  to start from a menu, so the list draws its own field.
- **Assistive technology** sees a tree. A tree item is one accessible name
  with no elements of its own, so the name carries the state: "Inbox, 12",
  or the title and `SourceRow.Spoken`.

The tree's `Prefix` is empty: the rows take the `TreeRow` and call its
`Arrow` inside their own row, so that the whole width takes menus and
drops, and a header's whole title opens and closes it.

![The source list example](../images/sourcelist.png)

The picture is `examples/sourcelist` drawn by its snapshot test.

The [example's command table and helper](../../examples/sourcelist/demo.go)
add **Open Example Link** to the main menu and palette, without a key
binding. It opens `https://example.org` through [`Opener`](#opener) on a
worker. The helper snapshots the opener, URL and post function before the
worker starts. Pending state and status text belong to the UI thread.
While pending, the command is disabled and the helper guards duplicate
opens. Completion posts through the
[example's `Window.Update` adapter](../../examples/sourcelist/main.go),
then clears pending state and sets persistent success or error text.
The text includes the URL and any launch error. It uses larger,
normal-color `Body` text instead of smaller, muted `Caption` text to make
persistent results easier to read. Both [text styles](../../text.go) use
`ui.Text`'s existing width-based wrapping; this changes the size and color,
not wrapping support. Nothing appears before invocation, so the initial
snapshot stays unchanged.

The [headless tests](../../examples/sourcelist/demo_test.go) inject
`Opener.Launch` and use [`frostuitest.Loop`](../../frostuitest/loop.go).
Channels synchronize a blocked launch without sleeps or desktop access.
The tests check main-menu success, palette discovery, launch errors,
duplicate guards and command enablement. Empty, JavaScript and hostless
HTTPS targets are refused without launch; the assertions check the visible
failure prefix, target and reason, not the full library error format.
They also check that New Note works while launch blocks, and that
completion changes no UI state until its post runs.
`TestExampleLinkLongErrorStaysReadableInNarrowWindow` injects a long launch
error in a 520×680-DIP window. On native renderer platforms it compares
the status height with an independently laid-out multiline `Body`
paragraph plus padding, checks that the bounds stay inside the viewport,
and repeats those checks after New Note. Under Node, js/wasm uses MyGo's
stub text engine without wrapping or glyphs; the test checks the full
status text and its persistence after New Note, but not multiline geometry.
This guards body-text readability and persistence, not newly introduced
wrapping. This adopts the existing
[Opener contract](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md)
and completes the example portion of [roadmap phase 6](../plans/roadmap.md#phase-6--commands-navigation-and-settings-for-v020-medium-done).

### Settings layout

`settings.go`: `Settings` draws a list of `SettingsPage`s at the left and the
chosen page's `SettingsGroup`s, cards of `Setting` rows, at the right, filling
a window (`View`) or in a dialog (`Dialog`, `Show(id)`). A `Setting` has a
title, a subtitle and one control: `Switch` (`SwitchRow`), `Choice`
(`SelectRow`), `Text` (`TextRow`), `Number` (`NumberRow`), `Control` (the
app's) or a read-only `Value`. A group's `Values` draw with `KeyValues`, and
a page's `Body` draws what is not a row, as a list of accounts. With
`Search`, a field finds settings on every page by the words of the query in
their title, subtitle, keywords or value; whole words rather than `Match`'s
scattered letters, which nearly any sentence would hold. A match on a page's
title or `Keywords` shows the whole page.

### Opener

`opener.go`: `Opener` opens what comes from outside the app (a link in a
message, an attachment) with the system's handlers, through MyGo's
`Shell.OpenExternal` and `Shell.OpenPath`, on every platform. It holds no
state and is safe from any goroutine; it waits for the system, so call it
from a worker. Anything not allowed returns an error wrapping
`ErrNotAllowed`; `CheckURL` and `CheckFile` answer without opening.
The [source-list example](#source-list) demonstrates a worker launch with
UI-thread pending state and a posted result.

- `OpenURL`: the scheme must be in `Schemes` (http, https and mailto by
  default); http and https need a host; spaces and control characters are
  refused; `file:` is refused even when listed. A mailto link opens as
  `SanitizeMailto` returns it, whatever `Schemes` lists, and one left with
  no address and no field names nothing and is refused.
- `SanitizeMailto`: a mailto link keeps its address and the fields `to`,
  `cc`, `bcc`, `subject` and `body`, in any ASCII case, as written. Every
  other field (`attach=`, `attachment=`, `file=`, `reply-to=`, any header)
  is removed rather than refused, as is a field whose name is encoded
  (`%61ttach`, and `%74o` too) or has no `=`, the fragment, and a `?` with
  nothing after it. It decodes nothing: a kept value passes byte for byte
  (`+`, `%20` and malformed escapes as written), and a repeated field stays
  every time, in order. An app that is the system's mailto handler calls it
  on the links it receives, and keeps no copy of the rule.
- `OpenFile`: an absolute path that, symbolic links followed, is under one
  of `Roots` (none opens nothing); a regular file, or a folder with
  `Folders`; not executable; not on a deny list of types that run, install
  or redirect, listed in `Extensions` or not; and in `Extensions` when that
  is set.

The deny list is a backstop and cannot be complete, so an app sets
`Extensions` for files from outside it, as attachments. The check and the
open are two steps, so a file swapped between them is opened as swapped: the
roots are the app's own directories. The policy is
[ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md),
and the mailto rule
[ADR-0010](../adr/0010-keep-only-a-mailto-links-addressees-subject-and-body.md).

### Tray

`tray.go`, `tray_linux.go`, `tray_other.go`
([ADR-0012](../adr/0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)):
`Tray` is an icon in the notification area or menu bar over MyGo's
`mygo.NewTray`, with 1 menu shape for every app. It belongs to the UI
thread: `NewTray(TrayOptions)` runs in `mygo.App.WhenReady`, after the
window exists, and fails when `Window` is nil, the icon is not a PNG, or the
platform has no tray (on Linux MyGo serves the icon as a StatusNotifierItem on the session bus itself, with no extra library).

- **Menu.** From the top: the status line (`SetStatus`), disabled, and a
  separator, while there is a status; Open (`OpenLabel`, "Open" when
  empty), which shows and focuses `Window`; the app's `TrayItem`s
  (`SetItems`; each `Click` runs on the UI thread); a separator; Quit
  (MyGo's `RoleQuit`, which runs `App.Quit` and takes the platform's label).
  IDs that start with `frostui.tray.` are the kit's.
- **Clicks.** The menu is always set. Linux (the panel draws the
  StatusNotifierItem's menu) and macOS open it on a click; the panel's activation
  (GNOME: a double click; KDE Plasma: a click) and a Windows click show
  and focus `Window`; a Windows right click opens the menu.
- **Tooltip.** `ToolTip`, then " — " and the status line. GNOME shows no
  tooltip, so the status line carries what the tooltip says.
- **Dot.** `SetDot(true)` sets a copy of the icon with a disc of the
  Frostyard dark theme's Danger (`#e07a72`) in its top right corner,
  about 2 fifths of the icon wide, cut out of the icon by a clear ring;
  `SetDot(false)` sets the icon again. The copy is drawn once, in
  `NewTray`. The dot is never the only cue: say its meaning in the status
  line.
- **Close to tray.** The app keeps its setting and its own `OnClose`, and
  calls `CloseToTray(e, enabled)` there. It prevents the close and hides
  the window only when `enabled`, the event is for `Window`, no quit runs
  (the tray follows `App.OnBeforeQuit` and `App.OnQuitCanceled`, so the
  menu's Quit, `App.Quit` and SIGTERM on Linux close the window), the tray
  is not destroyed, and `TrayHosted` reports true. Else it reports false
  and the close goes on as without a tray. frostyard's apps offer close to
  tray as an opt-in setting, off by default, so a close quits as before
  until the user turns it on; the kit takes the setting at each close. The
  kit does nothing at login: the tray shows while the app runs. The app
  shows a hidden window again in `App.OnSecondInstance`.
- **`TrayHosted`.** On Linux, whether `org.kde.StatusNotifierWatcher` has
  an owner on the session bus (`NameHasOwner` through GIO), false when the
  bus cannot be asked or gives no answer within 0.5 seconds. The query runs
  on a goroutine, so the deadline covers the connection to the bus too; a
  query that outlives it goes on, and the next checks wait on it rather
  than start more: GNOME has no watcher without
  an extension that hosts StatusNotifierItems, and MyGo's tray then shows nothing with no
  error. `CloseToTray` asks at each close, as a panel can go and come back.
  Elsewhere it reports true.
- **`Destroy`** removes the icon and the quit listeners; `CloseToTray`
  reports false after it, and later calls do nothing.

A tray keeps nothing alive by itself, and the menu shape is fixed: an app
that needs another shape calls `mygo.NewTray` itself. A Flatpak app
needs `--talk-name=org.kde.StatusNotifierWatcher`, without which the
sandbox's bus answers that the watcher has no owner. `examples/commandcenter`
shows a tray with a status, a dot after a failed sync, an item, and a
"Close to the tray" setting.

### Theming

The kit draws frostyard's brand, in two themes of its own
([ADR-0011](../adr/0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md),
[ADR-0013](../adr/0013-hold-text-to-7-to-1-under-high-contrast.md),
[spec](../specs/frostyard-theme.md)): **Frostyard**, near-black blue inks
with a sky accent, and **Frostyard light**, an ice ground with the brand's
ink as text and a deep sky accent. `Adapt` runs once, at the top of the
root view (`Shell.View` and `PaneShell.View` call it), and follows the
desktop from then on: it takes Frostyard when MyGo picked a dark theme for the
desktop and Frostyard light otherwise, applies the desktop's preferences
without the accent (text size applies, the accent stays the brand's, also
in windows without the focus), and sets it. A theme that
is already Frostyard is kept, so an app with its own light or dark setting
sets `FrostyardTheme(dark).WithPreferences(p)` itself before the shell
draws. The first `Adapt` registers the embedded Inter (`fonts/`, OFL-1.1)
under `FontFamily`; a text system that cannot add fonts draws in its
default family.

With the desktop's high contrast on, MyGo's own mix falls short of 7:1
(WCAG 2 AAA) for several text pairs, so `Adapt` then sets the kit's own
high-contrast values over the brand's theme and over a Frostyard theme an
app set itself: another `Text` and `TextMuted`, another accent with its
hover and pressed faces, `InactiveAccent` and `Focus` on the accent, the
brand's `AccentText` and `Selection`, the three tones, the light theme's
`Label` and the gradient's end. It keeps a Frostyard theme only when every
one of those fields already holds its value. Without high contrast nothing
changes.

`ui.Theme` has no field for several of the kit's roles, so `ThemeColors`
holds them: `Chrome` for the bars, rail, console and source lists, `Panel`
for cards, `SelectedFill` and
`SelectedText` for the selected row (a list's chosen row and, in Frostyard,
the rail's chosen item with the focus or without, the rail showing its
focus by a ring inside its edge; other themes keep MyGo's sidebar), `HoverText`, the 0.x primary
gradient and `OnGradient` and the card gradient `PanelFrom` and `PanelTo`
(kept for apps; the kit no longer draws them), `Label`, `TagText`, `Code`, `LineStrong`, and a
fill and a line per tone. `ColorsOf(t)` finds them by the theme's `Dark`
and `Background`, which neither the desktop's preferences nor
`SoftSelection` change, and by its `Text`, which tells the kit's
high-contrast colors from the brand's, so the kit's functions keep taking
only the theme.
For any other theme (MyGo's own, or an app's) it derives what the kit drew
before: `Chrome` and `Panel` mixed from `Background` toward `Surface`, tone
fills at 16%, with a pale `SelectedFill` (the accent at 10%, with `Text` as
`SelectedText`) so that a chosen row's text and muted text still read. `Chrome(t)`, `Panel(t)`, `ToneFill` and `ToneLine` read it;
`ToneColor` maps the tones (`Neutral`, `Accent`, `Success`, `Warning`,
`Danger`) onto the theme.

Text styles (`Title`, `Heading`, `Strong`, `Body`, `Muted`, `Caption`,
`Mono`, `Toned`) give their sizes at the platform's usual text size and
scale them with the theme's `FontSize` through `TextSize`, so the desktop's
text size reaches them. `Title` is tightly spaced, as the brand's; `Label`
is the brand's uppercase monospace label. `frostyard_test.go` holds every
text pair of both themes to 4.5:1 without high contrast, and to 7:1 (WCAG 2
AAA) with the kit's high contrast, and the focus ring to 3:1
([ADR-0013](../adr/0013-hold-text-to-7-to-1-under-high-contrast.md));
`TestSpecListsHighContrastRatios` holds the spec's ratio table to the
values the kit sets.

The components are drawn in the brand
([the Frostyard look, phase 2](../plans/frostyard-look.md#phase-2--components-in-the-brand-done)),
from `brand.go`'s helpers:

- **Corners.** `RadiusCard` is 0 (cards, figures, disclosure cards,
  toasts), `RadiusChip` 2 (pills, fields, banners, keycaps, palette and
  pipeline rows), and the theme's `Radius` 4 (buttons, the brand tile,
  avatars and icon tiles). MyGo's own dialogs keep their own corners.
- **Faces.** Cards, `Figures` and `DisclosureCard` fill with the panel
  color over a hairline. The primary face (`PrimaryButton`,
  `PrimaryIconButton`, `LabeledButton` with `primary`, the action of a
  confirmation and of `CodeDialog`) is MyGo's `PrimaryButton`: the accent
  with `AccentText`, and MyGo's own hover and pressed faces. The kit no
  longer paints the 0.x brand gradient over it, which would need hover
  and pressed faces of its own (ADR-0022). `PrimaryIconButton(icon, label)` draws only an icon on that
  face. MyGo still handles sizing,
  activation, focus and disabled semantics. Disabled primary
  buttons show their face and content at half opacity. `IconButton`,
  non-primary `LabeledButton` and the compact palette button are ghosts:
  a hairline, no face, and the hover text while the pointer is over them;
  `Selected` still gives a toggle the accent's face.
  `QuietIconButton(icon, label)` is an icon-only
  MyGo button without a resting fill or border, unlike the ghost.
  `IconButton`, `QuietIconButton` and `PrimaryIconButton` share the
  [icon-only label contract](#icon-only-button-labels). Quiet hover uses
  `SurfaceHover`, press takes precedence with `SurfacePressed`, and the
  icon stays in `Text`, preserving 7:1 under `Adapt` high contrast. Faces
  paint after MyGo's styling so chained `Disabled` is respected; MyGo
  retains the focus ring, pointer and keyboard activation and disabled
  dimming. Dimensions and button handlers chain normally.
  A destructive confirmation is the danger fill and line with danger text.
- **Pills.** `Pill`, `IconPill`, `DotPill` and `ColorPill` are a 1px
  outline in the tone's line around their text in capitals, monospace and
  letter-spaced, named as written; a neutral pill's text is the tag text.
- **Selection.** The selected rail item (`Shell`, `Settings`) and the
  chosen source-list row are the selected fill with a 1px accent rule on
  their leading edge and the selected text; a badge on them is drawn in
  the selected text, whatever its tone, so it reads on the fill. The rail
  builds inside `railTheme` and the source list's outline inside
  `choiceTheme`, scopes whose accent text (and, for the outline, accent)
  are the selected colors, since MyGo paints those rows itself. The
  palette's chosen row is drawn the same way; hovered rows and status
  items take the hover text and keep their face.
- **Labels.** Rail sections, source-list headers and palette headings are
  `Label`s.
- **Surfaces.** The palette field sits on the code color at radius 2 and
  takes the accent's outline on hover; the console sits on the code
  color; toasts float on the panel inside the line-strong hairline, with
  no shadow and the action in the hover text.

### Icons

`icons.go`: `Icons` finds icons by freedesktop name, lazily, and caches them
(a missing one is cached as nil). The app's embedded icons, by name, win;
`Get` prefers the `-symbolic` form. On Linux, `NewIcons` then searches the
desktop's theme (`DesktopIconTheme`: `FROSTUI_ICON_THEME`, else KDE's
`kdeglobals`, else `gsettings`, else Adwaita), then Adwaita, Breeze and
hicolor, under `~/.local/share/icons`, `~/.icons`, `$XDG_DATA_DIRS/icons`
and `/usr/share/icons`, in the layouts of Adwaita, Breeze and hicolor. Off
Linux it searches nothing. After those, a name comes from the kit's own set.
`SetIcons` makes an `Icons` the kit's; `Icon` draws an icon nobody has as an
empty box of the text size, so layouts do not move.

### The kit's icon set

`iconset.go`, `icons/`
([ADR-0007](../adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md)):
symbolic icons of [Lucide](https://lucide.dev), ISC-licensed, from the
Lucide 1.52.0 source or the corresponding lucide-react icon data.
`icons/LICENSE` is Lucide's license, with Feather's MIT notice, and `NOTICE`
attributes them. `kitIconNames` maps the names the kit and its apps draw to
Lucide's names. The kit's set fills names that neither the app nor the desktop
theme provides (off Linux, there is no desktop theme lookup).

Use `Icon("cpu")` or `IconSVG("cpu")` for a processor glyph. Both `cpu`
and `cpu-symbolic` fall back to the same embedded Lucide CPU icon; app icons
still win, followed by the desktop theme, then the kit.

To add a name:

1. Find the Lucide icon and check that it is one of Lucide's own, under the
   license in `icons/LICENSE`. Only MIT, ISC or Apache-2.0 icons go here.
2. Save its SVG as `icons/<lucide name>.svg`, as Lucide publishes it: 24 by
   24, `stroke="currentColor"`.
3. Add `"<freedesktop name>": "<lucide name>",` to `kitIconNames`, without
   `-symbolic`.

`go test .` checks that the file parses
(`TestKitIconSetParses`), that no file sits unmapped
(`TestKitIconSetHoldsOnlyMappedIcons`, which keeps the binary small) and that
every name the kit draws is mapped (`TestKitDrawsOnlyMappedIcons`).

### Platforms

Five functions have a Linux part and a fallback
([ADR-0005](../adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)).
Each exported function sits in an untagged file and calls a lower-case
function from `*_linux.go` or `*_other.go` (`//go:build !linux`):

| Function | Linux | Elsewhere |
| --- | --- | --- |
| `SetAppID` (`appid*.go`) | `g_set_prgname` and `g_set_application_name` through purego, before `mygo.App.Run`, so the Wayland app ID and X11 `WM_CLASS` match the `.desktop` file | loads nothing; rejects an empty ID |
| `DesktopIconTheme` (`icons*.go`) | as above | "" |
| `NewIcons` (`icons*.go`) | embedded icons, the theme directories, then the kit's set | embedded icons, then the kit's set |
| `LaunchDesktopApp` (`launch*.go`) | GIO resolves and launches the desktop ID, without waiting for the application; stdout and stderr go to `/dev/null` | an error wrapping `errors.ErrUnsupported` |
| `TrayHosted` (`tray*.go`) | GIO asks the session bus whether `org.kde.StatusNotifierWatcher` has an owner; false when it cannot ask | true |

Only the first `SetAppID` call counts, on every system. On Linux, call it
before `mygo.App.Run`: `App.Run` names the program after its executable
only while GLib has no name for it (egoist/mygo#1761, in MyGo v0.9.1), so
the name `SetAppID` gave holds. GTK reads the name when it creates a
window. MyGo v0.9.0 named the program after its executable in every case
(egoist/mygo#1640), and the kit named it again from `mygo.App.WhenReady`
until MyGo v0.9.1. The tests in `appid_linux_test.go` run `App.Run` with
no display, up to `gtk_init_check`, and check that the name holds.

### Rules

- **Imports.** The kit imports the standard library, MyGo, purego and its
  own packages only, and `frostuitest` the standard library only
  (`internal/repocheck.TestKitImportsOnlyMyGoAndPurego`, over every file,
  tests included). go.mod requires MyGo and purego directly and nothing
  else (`TestModuleRequiresOnlyMyGoAndPurego`).
- **No app code.** A helper that is about one app stays in that app; one
  that any app could use (a pill, a row, a status, a dialog) belongs here.
- **Threads.** Views and every model (a `Tray` too) belong to the UI thread, except
  `Console.Add`/`Addf`/`Writer`, `Progress.Set`/`Log` and `Waker.Wake`,
  which any goroutine may call. Apps hand work back with MyGo's
  `Window.Update`. A view runs once and follows signals; each model has a
  tracked `Rev` (`Jobs`, `Console`, `Waker`, `CommandTable`) that moves
  when a post lands, so wake the window from a burst of console lines
  through a `Waker`.
- **State outside the view.** Signals, `ScrollState`, dialog and palette
  state and parsed SVGs live in structs (`Shell` holds the palette,
  console view, dialogs and info dialog), never made anew in a rebuilt
  part. A list rebuilt by a `Dynamic` keeps its scroll only through a
  `ScrollState` made outside it and given with `.TrackScroll`. A watch, memo,
  effect, `Show`, `For`, `Dynamic` or `Shortcut` belongs to the view that
  made it and goes with it; one made in a handler (an `OnClick`, a
  `Post`, `After` or `Update` function, a goroutine) has no view to go
  with and runs until the window closes
  (`internal/repocheck.TestKitMakesNoScopeInAHandler`, with fixtures).
- **Lists need a height.** A `ui.List` or `ui.Table` inside an unsized
  column gets almost none; size it or its column.
- **Clickable custom rows are buttons**: `ui.ButtonBase()`, for the
  keyboard and screen readers. Key a kit element from the caller with
  `.Key(id)` (`DisclosureCard(open, d).Key(id)`).
- **States take constants.** MyGo 1.0 takes only constants inside
  `s.Hover`, `s.Pressed` and the other states, and panics on a function or
  signal there: a hovered control takes MyGo's hover face
  (`s.Palette.SurfaceHover`), not a color of the brand's theme.
- **Platforms.** A freedesktop call goes in a `_linux.go` file with a
  fallback in an `_other.go` file; a platform file exports nothing
  (`TestPlatformFilesExportNothing`).

## Operational notes

- **Testing.** Every part has headless tests with `ui.NewTester`, which
  renders on the CPU and needs Pango and cairo but no display and no GTK.
  `frostui_test.go` covers palette ranking and running, the console, the
  job queue's order, serialization, cancellation and panic recovery,
  dialogs and the shell; `components_test.go` and `widgets_test.go` the
  pieces; `commandtable_test.go`, `editors_test.go` (MyGo's real rich text
  and code editors), `palette_sources_test.go`, `sourcelist_test.go`,
  `settings_test.go`, `opener_test.go` and `tray_test.go` (the menu shape, the close table, the dot) the shared pieces; `*_linux_test.go` the freedesktop parts (`LaunchDesktopApp`
  against a temporary desktop entry); `*_other_test.go` the fallbacks,
  which run under `make test-wasm`. `frostuitest.Loop` stands in for the UI
  thread: workers `Post` from any goroutine and the test runs what they
  posted with `Flush`, `RunUntil(t, cond)` or `Settle(quiet)`.
- **Pictures.** `Tester.Image()` gives a frame as an image.
  `FROSTUI_SNAPSHOT_DIR=<dir>` makes the examples' snapshot tests write
  `commandcenter.png`, `threepane.png`, `sourcelist.png` and their `-dark`
  forms (`make snapshot` writes them to `build/snapshots`). To prove a refactor changes nothing on screen,
  render before and after and compare the PNGs: spinners and wall-clock
  times differ between runs, nothing else.
- **MyGo.** After a MyGo bump, read its source in `GOMODCACHE` for the
  signals, `Dynamic`, `Window.Update` semantics and the Tester before
  merging. MyGo loads GTK only in `App.Run`; never load a UI library in an
  `init` function or a package-level variable, or every package that
  imports the kit becomes untestable.

## Moved from ChairLift

The module is chairlift's `internal/frostui` at 09e7184. The extraction
changed no exported identifier or signature: the API extractor run over
chairlift's copy gives the same 350 lines as `api.txt`. ChairLift consumes
it by:

1. `go get github.com/frostyard/frostui@<version>`, then replacing
   `github.com/frostyard/chairlift/internal/frostui` with
   `github.com/frostyard/frostui` (and `…/frostuitest`) in every import.
2. Deleting `internal/frostui` and, in `internal/installcheck`:
   - deleting `TestFrostUIImportsNoChairLift` and its fixtures, which walk
     the deleted directory; this repository holds the guard now;
   - renaming `github.com/frostyard/chairlift/internal/frostui` to
     `github.com/frostyard/frostui` in `firstrun_test.go`, where
     `TestFirstRunGateImportsNoGTK` lists it as a UI package the first-run
     gate must not reach and the window must reach; with the old path the
     guard no longer sees the kit;
   - dropping the `internal/frostui/` exemption of
     `TestEveryCommandIsTraced` (`cmdlog_test.go`), which then matches
     nothing.
3. Chaining `.Label("Update run")` on `frostui.Pipeline` to keep its old
   accessible name.
4. Updating the docs that describe `internal/frostui` (`AGENTS.md`,
   `README.md`, `docs/design/frostui.md`, ADR-0017's references) to point
   at this module.

What changed in the move: the four freedesktop functions moved their
platform code into `_linux.go` and `_other.go` files; the comments lost
ChairLift's examples (Homebrew taps, firmware, bootc deployments); and
`Pipeline`'s list is named "Pipeline" instead of "Update run".

## API changes

2026-12-14: added `Pane.Key string`; nothing removed or changed in
signature. A change to a pane's `Key` makes its bar and content again from
its new `Bar` and `Content`, so a pane given other functions under the same
`ID` and `Label` (a reader pane opening another message) shows them, while
the other panes keep their state. A pane with no `Key` behaves as before:
made again only when its `Label` changes or it gains or loses a `Bar` or
`Content`.

2026-12-14: no signature change. `CommandTable.Bind` and `BindKeys` bind
each key on its own: whether a window's shortcut or the table's wins a key
changes only as that key starts or stops working, no longer as another
command is enabled, added or removed. `Panes.View` makes again only what
changed: the splits when the panes' IDs, order or sizing change, and a
pane's bar and content when its `Label` changes or it gains or loses a
`Bar` or `Content`; the other panes keep their state, as a list's scroll
position. A pane whose content changes on its own reads signals. The
`ConsoleView` header is two rows, the title with the buttons and the
filters under it, which wrap, so every control shows in a narrow pane.

2026-12-14: no signature change. `ConsoleView` gains a "Pause following"
toggle: paused, the lines in view stay while more come, until the toggle or
"Show the newest line" resumes. `CommandTable.Bind` and `BindKeys` bind a
key only while it works (its command enabled, its scope matching the
focus), so a disabled or out-of-scope key goes to the window's own
shortcut for it. `Panes.View` makes the panes again whenever the panes
function runs again, not only when the IDs change, so a pane that changes
under its ID shows its new label and content. In a `SourceList` with
nothing chosen, Home, End and the arrows pass a section header to the
nearest item as they do with a choice.

2026-12-14: no signature change. The palette's group headings are rows of
their own and are no longer highlighted with the first command of their
group. `KeyValuesStyle.FontSize`, the rows, the pipeline steps and the
source list's disclosure arrows follow the desktop's text size while
shown, like the other kit texts (`TextSize`).

2026-12-14: no signature change, but a `Confirm` with `Destructive: true`
opens with Cancel focused instead of its action, so Enter on a freshly
opened one cancels and never calls `OnConfirm` (frostyard/frostui#286).
Other confirmations still focus their action.

2026-12-14: no signature change. `Info`'s Close button has no tooltip: it
takes the focus as the dialog opens, and a tooltip shown for that focus
took the first Escape when the dialog opened from the keyboard (seen on
GNOME Wayland), so Escape closes the dialog at once again.

2026-12-14: breaking, the move to MyGo 1.0 (v1.0.0-beta.13), see
[ADR-0022](../adr/0022-move-the-kit-to-mygo-1-0s-retained-signals.md). Each
break below names the v0.11.0 form and the new one; `testdata/api.txt` has
every signature. View functions and methods run once, when the window is
made, and read what changes from signals or functions.

- **The `*ui.Context` parameter goes**, with nothing else changed, from
  `Adapt` (now `Adapt() *ui.Theme`), `Card`, `CardHeader`, `CommandRow`,
  `ConnectingScreen`, `ConnectionStatus`, `Empty`, `Figures`, `Gauge`,
  `Hero`, `Icon`, `IconButton`, `IconPill`, `IconTile`, `JobCard`,
  `JobStatus`, `Kbd`, `KeyValues`, `LabeledButton`, `Legend`, `LiveChart`,
  `Loading`, `PageHeader`, `PaletteField`, `Pill`, `Pipeline`,
  `PrimaryIconButton`, `Problem`, `QuietIconButton`, `RowDivider`,
  `Section`, `SectionHeader`, `SegmentBar`, `Shortcut`, `ShowActionToast`,
  `SquareAvatar`, `StepDots`, `StepTile`, `TextSize`, `TileGrid`,
  `TopToasts`, `VersionChange`, and the methods `CommandTable.Bind`,
  `CommandTable.BindKeys`, `ConsoleView.View`, `Dialogs.View`,
  `DiffView.View`, `Info.View`, `PaneShell.View`, `Settings.Dialog`,
  `Settings.View` and `Shell.View`. Callers drop the first argument:
  `IconButton(c, icon, label)` is `IconButton(icon, label)`. The other
  functions that took one change more, below.
- **Body functions lose their context**, in a callback rather than an
  argument: `func(c *ui.Context)` is `func()` in the callbacks `AboutBody`
  and `ShortcutsBody` return (their arguments are as before), the body
  `Info.Show` takes, `Setting.Control`, `SettingsPage.Body` and
  `CommandTable.Editing` (`func() bool`).
- **Text functions are generic** over `ui.StringValue`, so they take a
  string or a tracked `func() string`: `Body`, `Caption`, `Heading`,
  `Label`, `Mono`, `Muted`, `PrimaryButton`, `Strong`, `Title` and `Toned`
  (`Muted(c, "x")` is `Muted("x")`).
- **Colors are `style.Color`** instead of `ui.Color`: every `ThemeColors`
  field (`Chrome`, `Code`, `GradientFrom`, `GradientTo`, `HoverText`,
  `Label`, `LineStrong`, `OnGradient`, `Panel`, `PanelFrom`, `PanelTo`,
  `SelectedFill`, `SelectedText`, `TagText`), `ThemeColors.Fill` and
  `Line`, the results of `Chrome`, `Panel`, `ToneColor`, `ToneFill` and
  `ToneLine` (which still take the `*ui.Theme`), and the color parameter of
  `ColorPill` and `DotPill`, which also drop the `*ui.Context`.
- **Views take functions**: `Panes.View(c, []Pane)` is
  `Panes.View(func() []Pane)`, `SourceList.View(c, []SourceSection[K])` is
  `View(func() []SourceSection[K])` and `Palette.View(c, []Command)` is
  `View(func() []Command)`. `Frame.Nav`, `Commands`, `Status` and
  `StatusEnd`, and `PaneFrame.Panes`, `Commands`, `Status` and `StatusEnd`,
  go from slices to functions returning them; `PaneFrame.InEditor` goes
  from `bool` to `func() bool` and `PaneFrame.Connection` from
  `*Connection` to `func() Connection`.
- **State held in a pointer is a signal**: `DisclosureCard(c, *bool, d)
  bool` is `DisclosureCard(*ui.Signal[bool], d) ui.Element`, with the
  click reported to the new `Disclosure.OnToggle`; `PillTabs(c, *int,
  tabs)` is `PillTabs(*ui.Signal[int], tabs)`; `SwitchRow`, `TextRow`,
  `SelectRow` and `NumberRow` take a `*ui.Signal[bool]`, `[string]`,
  `[string]` and `[float64]` where they took `*bool`, `*string`, `*string`
  and `*float64`, and `TextRow` returns the `*ui.TextInputElement` instead
  of a `ui.Element`. `Setting.Switch`, `Text`, `Choice` and `Number` are
  signals the same way.
- **Results that reported a click take a callback**: `Banner(c, tone,
  icon, text, action, closable bool) (acted, closed bool)` is
  `Banner(tone, icon, text, action, onAction, onClose func()) ui.Element`
  (a nil `onClose` draws no close button); `BannerClose(c, tone, icon,
  text, action, closeLabel) (acted, closed)` is `BannerClose(tone, icon,
  text, action, closeLabel, onAction, onClose) ui.Element`;
  `ToggleTile(c, icon, title, sub, on, busy) bool` is `ToggleTile(icon,
  title, sub, on, busy, onClick func()) ui.Element`; `CodeDialog(c,
  title, summary, text, action) (acted, canceled bool)`, drawn while the
  app's state said so, is `CodeDialog(shown *ui.Signal[*CodeText],
  onAction, onCancel func(*CodeText))`, called once and opened by setting
  a new `CodeText{Title, Summary, Text, Action}`.
- **State fields are methods** (signals inside, so reads are tracked):
  `Panes.Layout` (a `PaneLayout` field) is `Layout() PaneLayout` to save
  and `SetLayout(PaneLayout)` to restore; `PaneShell.ConsoleHeight` is
  `ConsoleHeight()` and `SetConsoleHeight(h)`; `ConsoleView.Open`,
  `Query` and `Levels` are `IsOpen()`/`SetOpen(bool)`,
  `Query()`/`SetQuery(string)` and `Levels()`/`SetLevels(LevelSet)`;
  `Shell.Selected` is `Selected()`, `Select(id)` and `SelectedSignal()`;
  `Info.Open` is `Showing()` and `Close()`, with `Show` as before;
  `Palette.Open` and `Query` are `Showing()`, `Show()`, `Hide()`, `Query()`
  and `SetQuery(string)`; `Settings.Open`, `Query` and `Selected` are
  `Showing()`, `Show(id)`, `Hide()`, `Query()`, `SetQuery(string)`,
  `Selected()` and `Select(id)`.
- **Gone with no replacement**: `Panes.Step` (dividers are MyGo's
  splitters, which step 10 DIPs) and `Palette.Selected` (the highlighted
  row is the palette's own; the arrows and the pointer move it).
- **Added**: `Rev()` on `Console`, `Jobs`, `Waker` and `CommandTable`,
  `Console.SetPost`, `CodeText` and `Disclosure.OnToggle`, besides the
  methods above.

Seen, not in a signature: source list section headers scroll with their
rows; primary buttons and cards take MyGo's accent face and the flat panel
color instead of the brand gradient; every pane divider reads "Divider",
with no orientation, and steps 10 DIPs.

2026-12-07: the [suite desktop service](suite.md#desktop-integration) adds
`Role.FileDrop`, `Options.LaunchIDs`, `Options.Scheme` and `Desktop.SetScheme`
on the Go side. The [web desktop adapter](../specs/suite-web.md#desktop)
adds a typed file-drop subscription, launch and scheme methods.

2026-11-24: the embedded icon set supports `cpu` and its `cpu-symbolic`
form, with no Go signature or lookup order change. See
[The kit's icon set](#the-kits-icon-set) and
[issue #63](https://github.com/frostyard/frostui/issues/63).

2026-11-23: additive `func PrimaryIconButton(c *ui.Context, icon, label string) ui.Element`.
An icon-only primary action using `PrimaryButton`'s gradient and on-gradient
foreground, with a required nonempty accessible name and tooltip label.
Existing helpers are unchanged. See
[Building blocks](#building-blocks-rows-and-visualizations) and
[issue #59](https://github.com/frostyard/frostui/issues/59).

2026-11-23: additive `func QuietIconButton(c *ui.Context, icon, label string) ui.Element`.
An icon-only action without the ghost's resting hairline or fill, with hover,
pressed and keyboard-focus treatments. A nonempty label is required for the
accessible name and tooltip, as on `IconButton`; existing helpers are unchanged.
See [Building blocks](#building-blocks-rows-and-visualizations) and [issue #61](https://github.com/frostyard/frostui/issues/61).

2026-11-23: no signature change. `Info` caps the title height so a long
wrapped title cannot crowd out the body in a short window. Title overflow
scrolls independently and Close stays fixed. See [Dialogs](#dialogs).

2026-11-19: no signature change. `Info` keeps short bodies content-sized
and scrolls overflow within the viewport bounds. The header and Close
button stay fixed above the scrolling body. This fixes content that was
unreachable in long dialogs; it does not change app-supplied shortcut
titles. See [Dialogs](#dialogs).

2026-11-16: no signature change, but under the desktop's high contrast
`Adapt` now sets the kit's high-contrast values in both themes: `Text`,
`TextMuted`, the accent with its hover and pressed faces, `InactiveAccent`,
`Focus`, the brand's `AccentText` and `Selection`, the three tones, the
light theme's `Label` and the gradient's end.
It does so over a Frostyard theme an app set itself too, and `ColorsOf`
returns the high-contrast `ThemeColors` for such a theme. Without high
contrast nothing changes (frostyard/frostui#32,
[ADR-0013](../adr/0013-hold-text-to-7-to-1-under-high-contrast.md)).

2026-11-15: additive `Tray`, `TrayOptions`, `TrayItem`, `NewTray`,
`TrayHosted`: a tray icon with Open, app items and Quit, a status line, a
dot and a close-to-tray check (`SetStatus`, `SetDot`, `SetItems`,
`CloseToTray(e, enabled)`, `Destroy`). No signature change elsewhere
([ADR-0012](../adr/0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)).

2026-11-14: additive `PrimaryButton(c, label)`: MyGo's `ui.PrimaryButton`
with a text label on the brand gradient and `OnGradient` text, the face of
`LabeledButton`'s primary button, for the main action with no icon. It
returns MyGo's element, so `Disabled`, `AutoFocus`, `Tooltip`, `Clicked`
and `OnClick` chain as before. No signature change elsewhere, but the
action of a non-destructive `Confirm` and of `CodeDialog` now draws on
the brand gradient instead of the plain accent (frostyard/frostui#34).

2026-11-13: additive `SourceSection.Tooltip`: what hovering the section's
header shows, as the rule that chooses its items. Empty, the header shows no
tooltip and draws as before (frostyard/frostui#33).

2026-11-12: additive `DiffView`, `SetPatch` and `View` provide a native
read-only unified diff with line numbers and selectable, wrapped text.

2026-11-12: no signature change, but on Linux `SetAppID` now also names
the program again from `mygo.App.WhenReady`. MyGo v0.9.0 renames the program
after its executable in `App.Run`, after `SetAppID`, so windows had the
executable's name as their Wayland app ID and the desktop showed a generic
icon for them. Call `SetAppID` before the `WhenReady` that opens the first
window.

2026-11-12: no signature change, but `LaunchDesktopApp` now looks up and
launches a desktop ID through GIO instead of starting `gtk-launch`. Missing
or unlaunchable IDs fail synchronously, including deleted (`Hidden=true`) entries;
`NoDisplay` entries remain launchable by ID. The call may block during lookup
and activation, so callers must run it on a worker. Spawned apps cannot keep
the caller's stdout or stderr open. No GTK launch utility is needed. There is
no display launch context, so focus activation on Wayland is not guaranteed.

2026-11-11: the components are drawn in the brand (ADR-0011, phase 2).
`RadiusCard` is now 0 and `RadiusChip` 2: callers that rounded their own
elements with them get the brand's nearly square corners. No signature
changes, but `Pill`, `IconPill`, `DotPill` and `ColorPill` are outlines
whose text shows in capitals (each keeps the text as written as its
accessible name, so a test finding a pill by its text still does);
`IconButton` and `LabeledButton` are ghosts unless `primary`; `Card`,
`Figures`, toasts, the rail, the source list, the palette and the console
take the brand's faces as the design doc's theming section lists. A rail
badge on the selected item now reads (frostyard/frostui#15).

2026-11-11: the kit's look is its own (ADR-0011). Additive:
`FrostyardTheme(dark bool) *ui.Theme`, `ThemeColors` with `ColorsOf`,
`Fill` and `Line`, `ToneLine`, `TextSize`, `Label` and `FontFamily`. No
signature changes, but `Adapt` now sets Frostyard or Frostyard light in
place of MyGo's theme: the desktop's accent no longer applies, `Chrome`,
`Panel` and `ToneFill` return the Frostyard values for those themes, and
the text styles scale with the desktop's text size. An app that set
`ui.LightTheme()` or `ui.DarkTheme()` for its own appearance setting gets
the Frostyard theme of the same darkness from `Adapt`; one that sets a
theme inside a scope after `Adapt` keeps it there.

2026-11-11: additive `SourceList.OnClick` and `OnMiddleClick` distinguish
explicit activation from arrow-key selection. `OpenGeneration` lets apps
persist expanded folders only after a change; it compares membership against
its own snapshot without sorting or allocating during idle frames.
`StatusItem.Menu` opens a popup menu from a status item. MyGo v0.9.0 supplies
`RowClicked`; this change uses the released dependency already on main.

2026-11-11: additive `SanitizeMailto(string) (string, error)` returns a
mailto link with only its address, `to`, `cc`, `bcc`, `subject` and `body`
([ADR-0010](../adr/0010-keep-only-a-mailto-links-addressees-subject-and-body.md)).
No signature changes, but `Opener.CheckURL` and `OpenURL` now apply it to
every mailto link: a link's other fields, its fragment and a bare `?` no
longer reach the mail client, and `mailto:?attach=…` is refused as
`mailto:` is, since it names nothing once `attach` is gone. Callers change
nothing; an app that filtered mailto links itself can drop its copy.

## References

- Rationale: [ADR-0004](../adr/0004-extract-the-ui-kit-into-its-own-module.md), [ADR-0005](../adr/0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md), [ADR-0006](../adr/0006-a-frame-without-the-rail.md), [ADR-0007](../adr/0007-embed-a-lucide-icon-set-as-the-last-fallback.md), [ADR-0008](../adr/0008-open-behind-allow-lists-and-let-editors-keep-their-keys.md), [ADR-0009](../adr/0009-the-top-bars-end-belongs-to-the-window.md), [ADR-0010](../adr/0010-keep-only-a-mailto-links-addressees-subject-and-body.md), [ADR-0012](../adr/0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md), [ADR-0013](../adr/0013-hold-text-to-7-to-1-under-high-contrast.md)
- Contracts: [spec: API stability](../specs/api-stability.md)
- Beside it: [workspaceui](workspaceui.md), the kit for NSGo apps, a module
  of its own ([ADR-0014](../adr/0014-hold-the-nsgo-kit-as-a-second-module.md))
- Beside it: [suite](suite.md), the kit for apps on Wails, a module and a web
  package of its own ([ADR-0015](../adr/0015-one-suite-kit-for-wails-apps-with-the-web-look.md))
- Built in: [roadmap — Phase 1](../plans/roadmap.md#phase-1--extract-the-kit-done), [Phase 5](../plans/roadmap.md#phase-5--the-frame-and-the-layout-done), [Phase 6](../plans/roadmap.md#phase-6--commands-navigation-and-settings-for-v020-medium-done), [Phase 7](../plans/roadmap.md#phase-7--native-diff-viewer), [Phase 8](../plans/roadmap.md#phase-8--tray-icon-small)
