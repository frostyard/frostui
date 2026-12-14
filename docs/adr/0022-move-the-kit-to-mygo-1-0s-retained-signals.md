# 0022 — Move the kit to MyGo 1.0's retained signals

- **Status:** Accepted
- **Date:** 2026-12-14

## Context

MyGo 1.0 (pinned at v1.0.0-beta.13) is not the immediate-mode engine the
kit was built on through 0.11. A view runs once; what changes reads
signals, and MyGo redraws only the parts that read them. There is no
`*ui.Context` to pass, no `ui.Handle` or `ui.Local`, and no theme reset at
each build pass. A part made by `ui.Dynamic` is made anew, with all it
holds, when what it reads changes. A watch, memo, effect, `Show`, `For`,
`Dynamic` or `Shortcut` belongs to the view that made it; one made in a
handler stays until the window closes. A state style (`s.Hover`,
`s.Pressed`, …) takes only constants and panics on a function or signal.
On Linux MyGo 1.0 draws on GTK 4 (4.14 or later), with Vulkan optional,
and serves the tray icon itself as a StatusNotifierItem on the session bus.

The apps want the utility of Apple's Mail on a Linux desktop, not pixel
parity with 0.x. A custom layer the kit carries on top of MyGo is work at
each bump; the user asked to drop such layers in favor of MyGo's own
behavior and look unless keyboard use, screen readers or readable high
contrast would suffer.

## Decision

- The kit follows MyGo 1.0's model. Every exported function loses its
  `*ui.Context`. View methods (`Shell.View`, `PaneShell.View`,
  `Panes.View`, `SourceList.View`, `Palette.View`, `Dialogs.View`, …) run
  once. Structs keep their zero value ready and make their signals lazily.
- What an app passes that changes is a function the kit reads where it
  draws (`Frame.Nav`, `Commands`, `Status`, `StatusEnd`, `PaneFrame.Panes`,
  `InEditor`, `Connection`), or a signal the kit and the app share
  (`DisclosureCard`, `PillTabs`, `SwitchRow`, `CodeDialog`). Text
  parameters take any `ui.StringValue`. Callbacks replace `Clicked()`.
- Models that workers feed (`Jobs`, `Console`, `Waker`, `CommandTable`)
  have a tracked `Rev()` that moves when a post lands; `Console.SetPost`
  hands new lines to the UI thread. A view reads `Rev()` to follow them.
- Selection is state: `Shell.Select` and the tracked `Shell.Selected()`
  replace the `Selected` field.
- `Panes` and the console are nested `ui.Split`s, collapsed with the
  split's own `Collapsed`. The kit no longer hides a pane by setting its
  width, and drops its own divider for MyGo's splitter.
- Hovered controls take MyGo's hover face (`s.Palette.SurfaceHover`), not
  a brand color, since a state takes only constants. The kit keeps its
  brand faces at rest, the 7:1 high-contrast values of
  [ADR-0013](0013-hold-text-to-7-to-1-under-high-contrast.md) (applied
  once in `Adapt`, which then follows the desktop), `SoftSelection` with
  the list's `KeepAccent`, and the source list's unfocused contrast.
- The toast layer is placed as MyGo documents, absolute at the top under
  the bar, and takes no room or pointer over the bar.
- The tray uses MyGo 1.0's own StatusNotifierItem. The libayatana parts of
  [ADR-0005](0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md)
  and [ADR-0012](0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md)
  are history; the close-to-tray check (`TrayHosted`) stays.
- `internal/repocheck.TestKitMakesNoScopeInAHandler` replaces
  `TestKitMakesNoHandleInAView`: the kit makes no scope in a handler.
- CI's verify job builds and tests against GTK 4.

## Consequences

- Apps call the kit once, from their root view, and keep their state in
  signals. Redraws follow what changed, not each `Window.Update`.
- Every app on 0.x must port at once: the change is breaking everywhere.
- A list a `Dynamic` rebuilds loses its scroll unless the app keeps a
  `ScrollState` outside it (`.TrackScroll`).
- A watch made in a click handler leaks; the repo guard catches the kit's
  own, apps need the same care.
- The brand gradient goes from primary buttons and cards: they take
  MyGo's `PrimaryButton` (the accent, `AccentText`, MyGo's hover and
  pressed faces) and the flat panel color. A gradient over MyGo's face
  would need hover and pressed faces of its own, the kind of layer this
  move drops. `ThemeColors` keeps the gradient fields for apps.
- The run-time dependencies change: GTK 4.14 or later and Pango instead of
  GTK 3, and no `libayatana-appindicator3`. Vulkan is optional.

### What MyGo 1.0 cannot express

- **Hover colors from the theme.** A state takes only constants, so a
  hovered control takes MyGo's hover face rather than a brand color.
- **A named divider.** MyGo's splitter reads "Divider" to assistive
  technology whatever the pane; the 0.x divider named its pane. Its step
  (10 DIPs) and minimum (40 DIPs) are MyGo's, no longer 16 DIPs.
- **A divider's orientation.** The 0.x console divider read as
  horizontal. MyGo's split makes its divider with no orientation and
  offers no hook to set one, and only separators get one inferred, so
  assistive technology hears no orientation for the console's divider or
  any pane divider (`TestPaneShellConsoleSplitReadsAsADivider`).
- **Sticky tree headers.** `ui.Tree` takes no `Header`, and its rows are
  of a private MyGo type, so the source list's section headers are plain
  top rows that scroll with their items, as in Mail's sidebar. The list
  keeps them from being chosen with public API only: a `Watch` on the
  choice and an `OnKey` that notes which key moved it. The kit reads no
  private field (`TestKitReadsNoFieldByReflection`). `ui.Sidebar` was the
  other public way and was not taken: its items are flat, with no nested
  folders, Left and Right, drag, rename or context menus, and it builds
  every row.
- **A shortcut that steps aside.** MyGo's conditional shortcut is not
  exported, so the command table binds a key only while it works, and
  reads that again as each key goes down (`Context.KeysDown`), before
  the window's shortcuts take it: a disabled key, or one out of its
  scope where the focus is, goes on to the window's own shortcut of the
  same key, as in 0.x. A window shortcut made after the table last
  bound its keys comes before them.
- **Hidden panes not built.** A collapsed pane stays built, hidden, and
  keeps its state.
- **Middle clicks on rows.** MyGo's list row has no middle click, so
  source list rows see it through `ObserveInput`.

## Alternatives considered

- **Stay on MyGo 0.11:** MyGo's work goes on in 1.0, and the kit's 0.x
  pane width toggle is the path of the side pane painting white on
  Wayland (egoist/mygo#3212), which the split's own collapse removes.
- **Keep every custom layer pixel for pixel:** more work at each bump for
  looks the user does not need; it would also need functions in state
  styles, which MyGo 1.0 refuses.
- **Rebuild whole pages with `Dynamic` everywhere:** simplest to port, but
  each rebuild makes the page anew and loses its scroll without a
  `ScrollState`; the kit reads signals in place and leaves `Dynamic` to
  coarse parts.

## References

- Shapes: [design/frostui.md](../design/frostui.md)
- Builds on: [ADR-0005](0005-build-everywhere-with-freedesktop-parts-behind-build-tags.md),
  [ADR-0006](0006-a-frame-without-the-rail.md),
  [ADR-0011](0011-draw-the-frostyard-brand-in-a-dark-and-a-light-theme.md),
  [ADR-0012](0012-one-tray-component-with-a-close-to-tray-check-the-app-switches.md),
  [ADR-0013](0013-hold-text-to-7-to-1-under-high-contrast.md)
