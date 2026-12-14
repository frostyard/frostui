package frostui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConsoleCommandID is the ID of PaneShell.ConsoleCommand.
const ConsoleCommandID = "frostui.console"

// The console split's sizes, in DIPs.
const (
	consoleDefaultHeight = 240
	consoleMinHeight     = 100
	consoleMainMinHeight = 120
)

// PaneShell is the window of an app whose content is its own panes: a top
// bar, full-height unscrolled content with no rail, an optional console
// under it and a status bar. A top bar's far left is the sidebar toggle and
// its end the palette field's side, the console's button and the main menu,
// in every app. The zero value is ready; keep one PaneShell in the app's
// state and call View once, from the root view.
type PaneShell struct {
	Palette Palette
	Console ConsoleView
	// Dialogs are the confirmations the shell draws; share one with the
	// app's views. Nil draws none.
	Dialogs *Dialogs
	Info    Info
	// Panes is the split of PaneFrame.Panes; save and restore its Layout.
	Panes Panes

	// consoleH is the console's height, which the user changes.
	consoleH *ui.Signal[float32]
	// The widths of the sidebar toggle, the end of a bar of segments
	// (barEnd) and the trailing controls in it (trailRow), which the bar
	// reads to fit the palette field.
	toggleW, endW, trailW *measured
}

// PaneFrame is what the app gives the shell to draw. With Panes the top bar
// is made of each pane's Bar, as wide as the panes under them; without, the
// bar has Start, the palette field in the middle, and End. View runs once:
// what changes is given as functions, which the shell follows.
type PaneFrame struct {
	// SidebarPane is the ID of the pane the toggle at the far left of the
	// top bar shows and hides, of SidebarPanes, or of the shell's Panes
	// when that is nil; the pane must be Collapsible. "" draws no toggle.
	SidebarPane  string
	SidebarPanes *Panes
	// Panes returns the window's panes, which take the room under the top
	// bar; nil, or none, draws Content under a bar of Start and End.
	Panes func() []Pane
	// Start draws a bar without Panes' items, after the toggle.
	Start func()
	// End draws the items after the palette field, before the console's
	// button and the main menu.
	End func()
	// Content draws the window's content without Panes: full height, not
	// scrolled and not padded.
	Content func()
	// Menu builds the main menu, the last item before the window controls;
	// nil for none.
	Menu func(m *ui.Menu)
	// InEditor reports whether a text editor has the focus, so Ctrl K stays
	// with it. An editor that binds Ctrl K on its own element needs none:
	// the element around the focus hears the key first. With a Table it is
	// not read: CommandTable.Editing says.
	InEditor func() bool
	// Commands returns the palette's commands. The console's is added when
	// there is a console and none has its ID.
	Commands func() []Command
	// Table, when set, is the app's command table, which owns the window's
	// shortcuts: the shell adds the palette's command (Palette.Command)
	// and the console's to it, binds its keys (CommandTable.Bind) and
	// binds none of its own, and the palette lists Commands and then the
	// table's commands.
	Table *CommandTable
	// Connection returns the status bar's first item; its Connecting state
	// draws the connecting screen over the whole window. Nil for none.
	Connection func() Connection
	// Status and StatusEnd return the status bar's items at its start,
	// after the connection, and at its end.
	Status, StatusEnd func() []StatusItem
	// ConsoleData is the console the console pane shows, nil for no
	// console.
	ConsoleData *Console
	// ToastCloseLabel names the close button of the window's toasts;
	// empty is "Close". The shell draws the toasts as TopToasts does,
	// under the top bar, so that a toast does not land on the button that
	// raised it and stop its own time under the pointer.
	ToastCloseLabel string
}

func (s *PaneShell) init() {
	if s.consoleH != nil {
		return
	}
	s.consoleH = ui.NewSignal[float32](consoleDefaultHeight)
	s.toggleW, s.endW, s.trailW = newMeasured(), newMeasured(), newMeasured()
}

// ConsoleHeight is the console's height in DIPs, which the user changes
// and the app may save and restore. It is tracked.
func (s *PaneShell) ConsoleHeight() float32 {
	s.init()
	return s.consoleH.Get()
}

// SetConsoleHeight sets the console's height in DIPs; 0 is 240.
func (s *PaneShell) SetConsoleHeight(h float32) {
	s.init()
	if h <= 0 {
		h = consoleDefaultHeight
	}
	s.consoleH.Set(max(h, consoleMinHeight))
}

// View draws the shell, once. Ctrl K opens the palette, except inside a
// text editor, which keeps the key for itself (PaneFrame.InEditor, or the
// Table's Editing); Ctrl Shift P opens it from everywhere. Ctrl J shows or
// hides the console.
func (s *PaneShell) View(f PaneFrame) {
	s.init()
	Adapt()
	s.Palette.RunPending()
	connecting := func() bool { return f.Connection != nil && f.Connection().State == Connecting }
	commands := func() []Command {
		if f.Commands == nil {
			return nil
		}
		return f.Commands()
	}
	if f.Table != nil {
		f.Table.provide(s.Palette.Command())
		// There is no console to toggle while the connecting screen covers
		// the window; the console's command follows whether it is open.
		ui.Watch(func() [2]bool { return [2]bool{f.ConsoleData != nil && !connecting(), s.Console.IsOpen()} },
			func(v, _ [2]bool) {
				joinConsole(f.Table, s.ConsoleCommand(), ui.Untrack(commands), v[0])
			})
		f.Table.Bind()
	} else {
		ui.Shortcut(ui.Cmd, ui.KeyK, func() {
			if f.InEditor == nil || !f.InEditor() {
				s.Palette.Show()
			}
		})
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, s.Palette.Show)
		if f.ConsoleData != nil {
			ui.Shortcut(ui.Cmd, ui.KeyJ, func() {
				if !connecting() {
					s.Console.toggle()
				}
			})
		}
	}
	ui.Show(connecting, func() {
		ui.Dynamic(func() {
			connectingWindow(f.Connection(), func() { s.mainMenu(f) })
		})
	}, func() {
		s.window(f)
	})
	closeLabel := f.ToastCloseLabel
	if closeLabel == "" {
		closeLabel = "Close"
	}
	toastsAt(closeLabel, TopBarHeight+SpaceS)
	if s.Dialogs != nil {
		s.Dialogs.View()
	}
	s.Info.View()
	s.Palette.View(func() []Command { return s.commands(f, commands()) })
}

// window draws the shell's window while it is not connecting: the top bar
// of a frame without panes, the area and the status bar.
func (s *PaneShell) window(f PaneFrame) {
	hasPanes := func() bool { return f.Panes != nil && len(f.Panes()) > 0 }
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Background(style.Palette.Background)).Children(func() {
		ui.Show(func() bool { return !hasPanes() }, func() {
			s.topBar(f)
			ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(style.Palette.Border))
		})
		s.area(f, hasPanes)
		ui.Show(func() bool {
			return f.Connection != nil || f.Status != nil && len(f.Status()) > 0 || f.StatusEnd != nil && len(f.StatusEnd()) > 0
		}, func() {
			ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(style.Palette.Border))
			s.statusBar(f)
		})
	})
}

// ConsoleCommand is the palette's command that shows or hides the console,
// in the group "View". PaneFrame adds it; an app that keeps its commands in
// a table of its own may add it there, with another Group.
func (s *PaneShell) ConsoleCommand() Command {
	return s.Console.command()
}

// consoleCommand is the command that shows or hides a frame's console.
func consoleCommand(title string, toggle func()) Command {
	return Command{ID: ConsoleCommandID, Title: title, Group: "View", Icon: "utilities-terminal",
		Keys: []string{"Ctrl", "J"}, Bindings: []KeyBinding{{Mods: ui.Cmd, Key: ui.KeyJ, Scope: Everywhere}}, Run: toggle}
}

// joinConsole brings a frame's console command to the table, whose keys
// are then the window's only ones, or takes it back with show false. An
// app's own console command in cmds goes in the table, so its key works.
func joinConsole(t *CommandTable, console Command, cmds []Command, show bool) {
	if !show {
		t.withdraw(ConsoleCommandID)
		return
	}
	for _, cmd := range cmds {
		if cmd.ID == ConsoleCommandID {
			bindings := console.Bindings
			console = cmd
			if len(console.Bindings) == 0 {
				console.Bindings = bindings
			}
		}
	}
	t.provide(console)
}

// commands are the palette's commands: the table's after cmds, or cmds
// with the console's when none has its ID.
func (s *PaneShell) commands(f PaneFrame, cmds []Command) []Command {
	if f.Table != nil {
		return f.Table.merged(cmds)
	}
	if f.ConsoleData == nil {
		return cmds
	}
	for _, cmd := range cmds {
		if cmd.ID == ConsoleCommandID {
			return cmds
		}
	}
	return append(cmds[:len(cmds):len(cmds)], s.ConsoleCommand())
}

// area draws what lies between the bars: the panes or the content, with
// the console under them in MyGo's split, collapsed while it is closed.
// The content is the split's first pane either way, so opening the console
// does not rebuild it.
func (s *PaneShell) area(f PaneFrame, hasPanes func() bool) {
	main := func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Overflow(style.Clip)).Children(func() {
			ui.Show(hasPanes, func() {
				s.Panes.view(f.Panes, func(pn Pane, at segment) { s.segment(f, pn, at) }).Style(style.Grow(1))
				s.barEnd(f)
			}, func() {
				if f.Content != nil {
					f.Content()
				}
			})
		})
	}
	fill := []style.Attr{style.Grow(1), style.MinHeight(0), style.Width(style.Fill)}
	if f.ConsoleData == nil {
		ui.Column().Style(append(fill, style.Align(style.Stretch), style.Overflow(style.Clip))...).Children(main)
		return
	}
	ui.SplitVertical(s.consoleH, main, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Overflow(style.Clip)).Children(func() {
			s.Console.View(f.ConsoleData)
		})
	}).Second().Reset(consoleDefaultHeight).
		Limits(ui.SplitLimits{FirstMin: consoleMainMinHeight, SecondMin: consoleMinHeight}).
		Collapsed(func() bool { return !s.Console.IsOpen() }).
		Style(fill...)
}

// topBar is the bar of a frame without panes: its sides share the room
// left, so the palette field is in the middle of the window. The toggle
// and the trailing controls keep their size. The field gives way first,
// staying in the middle, down to its least width; then Start, then the
// field again, to its compact button.
func (s *PaneShell) topBar(f PaneFrame) {
	c := ui.Current()
	tb := c.TitleBar()
	size := c.Size()
	width := func() float32 {
		var lead float32
		if f.SidebarPane != "" {
			lead = s.toggleW.w()
			if f.Start != nil {
				lead += SpaceXS
			}
		}
		b := tb.Get()
		room := size.Get().Width - 2*SpaceL - b.Left - b.Right - 2*SpaceM
		trail := s.trailW.w()
		if room-lead-trail < paletteFieldLeast {
			return 0 // compact
		}
		// As wide as sides of the same width allow, so that it stays in
		// the middle, and no narrower than its least.
		return min(max(room-2*max(lead, trail), paletteFieldLeast), paletteFieldWidth)
	}
	ui.Row().Style(style.Height(TopBarHeight), style.NoShrink(true), titleBarPadding(tb), style.Gap(SpaceM), style.Align(style.Center), style.Background(themed(Chrome))).DragWindow().Children(func() {
		ui.Row().Style(style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0), style.Gap(SpaceXS), style.Align(style.Center)).Children(func() {
			s.sidebarToggle(f)
			if f.Start != nil {
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(SpaceXS), style.Align(style.Center), style.Overflow(style.Clip)).Children(f.Start)
			}
		})
		paletteControl(&s.Palette, width)
		// No MinWidth: the side is never narrower than the trailing
		// controls.
		ui.Row().Style(style.Grow(1), style.Shrink(1), style.Basis(0), style.Align(style.Center), style.Justify(style.End)).Children(func() {
			s.trailRow(f)
		})
	})
}

// segment is the part of the top bar over one pane: the first shown
// starts with the sidebar toggle. The bar's end (barEnd) lies over the end
// of the last one shown, and over the ones before it when the last is too
// narrow for it: the part of a segment under it is padding, so the pane's
// Bar gives way.
func (s *PaneShell) segment(f PaneFrame, pn Pane, at segment) {
	c := ui.Current()
	tb := c.TitleBar()
	// Read in the bindings, so that the bar follows the direction.
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	row := ui.Row().Style(style.Height(TopBarHeight), style.NoShrink(true), style.Gap(SpaceXS), style.Align(style.Center),
		style.Background(themed(Chrome)), style.Overflow(style.Clip)).DragWindow()
	size := row.Size()
	row.Style(style.Padding(func() style.Edges {
		start, end := barEdges(tb, rtl())
		lead := float32(SpaceM)
		if at.first() {
			lead += start
		}
		under := s.endW.w() + SpaceXS + SpaceM + end - at.after()
		trail := max(min(under, size.Get().Width-lead), SpaceM)
		return style.Pad(0, trail, 0, lead).Logical()
	}))
	row.Children(func() {
		if f.SidebarPane != "" {
			ui.Show(at.first, func() { s.sidebarToggle(f) })
		}
		items := ui.Row().Style(style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0), style.Gap(SpaceXS), style.Align(style.Center), style.Overflow(style.Clip))
		if pn.Bar != nil {
			items.Children(pn.Bar)
		}
	})
	ui.Box().Style(style.Height(1), style.NoShrink(true), style.Background(style.Palette.Border))
}

// barEnd draws the end of a bar of segments: the palette field, End, the
// console's button and the main menu, last before the window controls. It
// is the window's, not the last pane's: it lies over the segments at its
// own width, above the dividers, and they give way under it. The field
// fits the room the last segment has; with less than its least width there
// it is drawn compact, and when the end is still wider than the last
// segment it reaches over the segments before it.
func (s *PaneShell) barEnd(f PaneFrame) {
	c := ui.Current()
	tb := c.TitleBar()
	// Read in the bindings, so that the end follows the direction.
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	inset := func() float32 {
		_, end := barEdges(tb, rtl())
		return SpaceM + end
	}
	row := ui.Row().Key("bar-end").Style(style.Position(style.Absolute), style.Top(0), style.InsetEnd(inset), style.Height(TopBarHeight), style.Gap(SpaceXS),
		style.Align(style.Center), style.Background(themed(Chrome)), style.ZIndex(1)).DragWindow()
	s.endW.of(row)
	// The room left for the field: the last segment less its start, the
	// gap before the end, the trailing controls with the gap before them,
	// and the room by the window controls.
	width := func() float32 {
		start, end := barEdges(tb, rtl())
		last, alone := s.Panes.lastShown()
		lead := float32(SpaceM)
		if alone {
			lead += start
			if f.SidebarPane != "" {
				lead += s.toggleW.w() + SpaceXS
			}
		}
		room := last - lead - SpaceXS - s.trailW.w() - SpaceXS - SpaceM - end
		return fieldWidth(room, segmentFieldWidth, segmentFieldLeast)
	}
	row.Children(func() {
		paletteControl(&s.Palette, width)
		s.trailRow(f)
	})
}

// barEdges returns the room the window controls take at the bar's start,
// where the sidebar toggle is, and at its end, where the main menu is:
// right to left, the title bar's right and left. It reads tb.
func barEdges(tb ui.Reader[ui.TitleBar], rtl bool) (start, end float32) {
	b := tb.Get()
	if rtl {
		return b.Right, b.Left
	}
	return b.Left, b.Right
}

// trailRow draws the trailing controls, which never shrink.
func (s *PaneShell) trailRow(f PaneFrame) {
	row := ui.Row().Style(style.NoShrink(true), style.Gap(SpaceXS), style.Align(style.Center))
	s.trailW.of(row)
	row.Children(func() { s.trailing(f) })
}

func (s *PaneShell) sidebarToggle(f PaneFrame) {
	if f.SidebarPane == "" {
		return
	}
	panes := f.SidebarPanes
	if panes == nil {
		panes = &s.Panes
	}
	id := f.SidebarPane
	b := toggleButton("sidebar-show", "Sidebar", func() bool { return panes.Shown(id) }).Style(style.NoShrink(true))
	s.toggleW.of(b)
	b.OnClick(func() { panes.Toggle(id) })
}

// trailing is the end of the top bar, in the order every app shares: the
// app's items, the console's button, and the main menu last.
func (s *PaneShell) trailing(f PaneFrame) {
	if f.End != nil {
		f.End()
	}
	if f.ConsoleData != nil {
		toggleButton("utilities-terminal", s.Console.title()+" (Ctrl J)", s.Console.IsOpen).OnClick(s.Console.toggle)
	}
	s.mainMenu(f)
}

func (s *PaneShell) mainMenu(f PaneFrame) {
	mainMenuButton(f.Menu)
}

// mainMenuButton is the top bar's main menu button, the bar's last item;
// it draws nothing for a nil menu.
func mainMenuButton(menu func(*ui.Menu)) {
	if menu == nil {
		return
	}
	ui.MenuButton("", menu).Label("Main menu").Tooltip("Main menu").Children(func() {
		Icon("open-menu")
	})
}

// toggleButton is an IconButton that stays pressed while on reports true,
// and says so to assistive technology.
func toggleButton(icon, label string, on func() bool) ui.Element {
	return IconButton(icon, label).Selected(on).Role(ui.RoleToggleButton).Checked(on)
}

func (s *PaneShell) statusBar(f PaneFrame) {
	items := func(list func() []StatusItem) {
		if list == nil {
			return
		}
		ui.Dynamic(func() {
			for _, it := range list() {
				statusItem(it)
			}
		})
	}
	ui.Row().Style(style.Height(28), style.NoShrink(true), style.Padding(0, SpaceM), style.Gap(SpaceL), style.Align(style.Center), style.Background(themed(Chrome))).Role(ui.RoleStatus).Children(func() {
		if f.Connection != nil {
			ui.Dynamic(func() { ConnectionStatus(f.Connection()) })
		}
		items(f.Status)
		ui.Spacer()
		items(f.StatusEnd)
	})
}

// PaletteField is the field that opens the command palette, the same in
// every window: it reads "Search or run a command" and shows its key. It
// is a button, 380 DIPs wide unless the caller sets another width.
func PaletteField(p *Palette) ui.Element {
	field := ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Width(paletteFieldWidth), style.Height(32), style.Padding(0, 10),
		style.Gap(SpaceS), style.Radius(RadiusChip), style.Align(style.Center),
		style.Background(themeColor(func(k ThemeColors) style.Color { return k.Code })),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Hover(style.BorderColor(style.Palette.Accent)),
		style.Cursor(style.CursorPointer)).
		Label(paletteLabel).Tooltip(paletteTooltip).KeyShortcuts(ui.Cmd, ui.KeyK)
	field.OnClick(p.Show)
	return field.Children(func() {
		Icon("system-search").Style(style.TextColor(style.Palette.TextMuted))
		Muted(paletteLabel).Style(style.Grow(1), style.Shrink(1), style.SingleLine(true))
		Shortcut("Ctrl", "K")
	})
}

// The palette field's name and tooltip, which its compact button shares.
const (
	paletteLabel   = "Search or run a command"
	paletteTooltip = "Command palette (Ctrl K)"
)

// The palette field's widths in DIPs: what it takes when the bar has room,
// and the least it gives way to before it is drawn compact. The field over
// a bar of segments is narrower than the one in the middle of a bar.
const (
	paletteFieldWidth = 380
	paletteFieldLeast = 180
	segmentFieldWidth = 300
	segmentFieldLeast = 160
)

// fieldWidth is the palette field's width in a bar with room DIPs for it:
// want, or less down to least; 0, for less room than least, draws the
// field compact.
func fieldWidth(room, want, least float32) float32 {
	if room < least {
		return 0
	}
	return min(room, want)
}

// paletteControl draws the palette field as wide as width says, or its
// compact button while width is 0. It follows width.
func paletteControl(p *Palette, width func() float32) {
	ui.Show(func() bool { return width() > 0 }, func() {
		PaletteField(p).Style(style.Width(width), style.NoShrink(true))
	}, func() {
		paletteButton(p)
	})
}

// paletteButton is the palette field drawn compact, for a bar without
// room for it: its icon on a button with its name, its tooltip and its
// key, which opens the palette.
func paletteButton(p *Palette) ui.Element {
	b := ui.Button("").Style(ghostStyle(), style.NoShrink(true)).Label(paletteLabel).Tooltip(paletteTooltip).KeyShortcuts(ui.Cmd, ui.KeyK)
	b.OnClick(p.Show)
	return b.Children(func() { Icon("system-search") })
}

// measured follows the width of an element made after the bindings that
// read it, as the bar fits the palette field to the controls after it:
// of tells it the element, again as the element is made again.
//
// gen is layout bookkeeping written as the element is made, inside a
// view body, with no event to write it from: it opts in with MyGo's
// OwnedWrite, as MyGo's own boundaries and lists do for their counters.
type measured struct {
	size ui.Reader[ui.Size]
	gen  *ui.Signal[int]
}

func newMeasured() *measured { return &measured{gen: ui.NewSignal(0).OwnedWrite()} }

func (m *measured) of(e ui.Element) {
	m.size = e.Size()
	m.gen.Set(m.gen.Peek() + 1)
}

// w is the element's width as last laid out, 0 before. It is tracked.
func (m *measured) w() float32 {
	m.gen.Get()
	if m.size == nil {
		return 0
	}
	return m.size.Get().Width
}
