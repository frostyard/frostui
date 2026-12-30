package frostui

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConsoleCommandID is the ID of Shell.ConsoleCommand.
const ConsoleCommandID = "frostui.console"

// NavItem is one page of the left rail.
type NavItem struct {
	ID, Title, Icon string
	// Badge is a count shown at the end of the item, "" for none.
	Badge     string
	BadgeTone Tone
	// Shortcut names the keys that open the page, for its tooltip.
	Shortcut string
}

// NavSection is a titled group of rail items.
type NavSection struct {
	Title string
	Items []NavItem
}

// StatusItem is one entry of the status bar.
type StatusItem struct {
	Icon, Text string
	Tone       Tone
	// Tooltip describes the item. It names a button only if Text is empty.
	Tooltip string
	// OnClick makes the item a button.
	OnClick func()
	// Menu opens a menu when the item is activated. It takes precedence over OnClick.
	Menu func(*ui.Menu)
	// Progress, 0..1, draws a small bar after the text; a negative value
	// draws none.
	Progress float64
}

// Brand is the app's identity at the top of the rail.
type Brand struct {
	Name, Tagline string
	// Logo is drawn white on the accent.
	Logo *ui.SVG
}

// Shell is the command-center window: a top bar with the brand, a field
// that opens the command palette and the app's actions; a left rail of
// pages with a footer; the page; an optional console under it; and a
// status bar. Keep one Shell in the app's state, set its plain fields and
// call View once from the root view. Its zero value is ready: the page
// selected is a signal inside it (Selected, Select, SelectedSignal).
type Shell struct {
	Brand   Brand
	Palette Palette
	Console ConsoleView
	// Dialogs are the confirmations the shell draws; share one with the
	// app's pages. Nil draws none.
	Dialogs *Dialogs
	Info    Info

	selected *ui.Signal[string]
	split    *ui.Signal[float32]
	// trailW follows the width of the top bar's trailing controls.
	trailW *measured
}

// Frame is what the app gives the shell. View reads its plain fields
// once; the functions run as the shell needs them, and what they read
// with Get, as a revision signal, makes the shell ask again.
type Frame struct {
	// Nav lists the rail's pages; the rail follows what it reads, as the
	// pages' badges.
	Nav func() []NavSection
	// Actions makes the top bar's buttons (IconButton) before the menu,
	// once.
	Actions func()
	// Menu builds the top bar's menu as it opens, nil for none.
	Menu func(m *ui.Menu)
	// RailFooter makes what shows under the rail's pages, once: the
	// running job (JobCard), the host.
	RailFooter func()
	// Content makes the page area, once: show the selected page in it
	// with ui.DynamicOn(shell.Selected, …) or ui.Dynamic.
	Content func()
	// Commands are the palette's commands, asked for as the palette
	// shows them; nil for none.
	Commands func() []Command
	// Table, when set, is the app's command table, which owns the window's
	// shortcuts: the shell adds the palette's command (Palette.Command)
	// and, with a console, the console's (Shell.ConsoleCommand) to it,
	// binds its keys (CommandTable.Bind), binds none of its own, and lists
	// its commands in the palette after Commands. Ctrl K then steps aside
	// in editors, by the table's rule, in place of a plain Ctrl K.
	Table *CommandTable
	// Status and StatusEnd are the status bar's items at its start and
	// at its end; the bar follows what they read.
	Status, StatusEnd func() []StatusItem
	// ConsoleData is the console the console pane shows, nil for no
	// console.
	ConsoleData *Console
}

func (s *Shell) signals() {
	if s.selected == nil {
		s.selected = ui.NewSignal("")
		s.split = ui.NewSignal[float32](36)
		s.trailW = newMeasured()
	}
}

// Selected is the ID of the page selected in the rail; a binding reading
// it follows it.
func (s *Shell) Selected() string { s.signals(); return s.selected.Get() }

// Select selects the page id in the rail.
func (s *Shell) Select(id string) { s.signals(); s.selected.Set(id) }

// SelectedSignal is the signal holding the page selected, for
// ui.DynamicOn and ui.Watch.
func (s *Shell) SelectedSignal() *ui.Signal[string] { s.signals(); return s.selected }

// ConsoleCommand is the command that shows or hides the console, in the
// group "View". With Frame.Table the shell adds it to the table, unless
// the table or Frame.Commands holds a command with its ID.
func (s *Shell) ConsoleCommand() Command {
	return s.Console.command()
}

// View makes the shell. Call it once.
func (s *Shell) View(f Frame) {
	s.signals()
	Adapt()
	commands := func() []Command {
		if f.Commands == nil {
			return nil
		}
		return f.Commands()
	}
	cmds := commands
	if f.Table != nil {
		f.Table.provide(s.Palette.Command())
		// The console's command is titled by what it does now.
		ui.Watch(s.Console.IsOpen, func(bool, bool) {
			joinConsole(f.Table, s.ConsoleCommand(), ui.Untrack(commands), f.ConsoleData != nil)
		})
		f.Table.Bind()
		cmds = func() []Command { return f.Table.merged(commands()) }
	} else {
		ui.Shortcut(ui.Cmd, ui.KeyK, s.Palette.Show)
		if f.ConsoleData != nil {
			ui.Shortcut(ui.Cmd, ui.KeyJ, s.Console.toggle)
		}
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Background(style.Palette.Background)).Children(func() {
		s.topBar(f)
		ui.Box().Style(style.Height(1), style.Background(style.Palette.Border))
		ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
			s.rail(f)
			ui.Box().Style(style.Width(1), style.Background(style.Palette.Border))
			ui.Column().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
				content := func() {
					ui.ScrollView().Style(style.Grow(1), style.Width(style.Fill), style.Height(style.Fill), style.Padding(SpaceXL, 28), style.Gap(18)).Children(func() {
						ui.Column().Style(style.Gap(18), style.Align(style.Stretch), style.MaxWidth(1320)).Children(func() {
							if f.Content != nil {
								f.Content()
							}
						})
					})
				}
				if f.ConsoleData == nil {
					content()
					return
				}
				// The console collapses rather than goes, so that the
				// page and the console keep what they hold as it hides.
				ui.SplitVerticalPercent(s.split, content, func() { s.Console.View(f.ConsoleData) }).
					Second().Reset(36).
					Collapsed(func() bool { return !s.Console.IsOpen() }).
					Style(style.Grow(1))
			})
		})
		ui.Box().Style(style.Height(1), style.Background(style.Palette.Border))
		s.statusBar(f)
	})
	if s.Dialogs != nil {
		s.Dialogs.View()
	}
	s.Info.View()
	s.Palette.View(cmds)
}

// topBar makes the brand, the palette field and the trailing controls.
// The brand and the trailing controls keep their size: the field gives
// way, down to its least width, and to its compact button in a narrow
// window.
func (s *Shell) topBar(f Frame) {
	c := ui.Current()
	size := c.Size()
	tb := c.TitleBar()
	// The room left for the field, between the window controls, the
	// brand and the trailing controls; under its least width, it is drawn
	// compact.
	field := func() float32 {
		b := tb.Get()
		room := size.Get().Width - 2*SpaceL - b.Left - b.Right - (RailWidth - SpaceL) - 4*SpaceM - s.trailW.w()
		// Keep the usual width, allowing more room for the label and keys
		// at large text sizes. Below the minimum, use the icon button.
		want := max(paletteFieldWidth, scaleText(c.Theme(), 240))
		least := max(paletteFieldLeast, scaleText(c.Theme(), paletteFieldLeast))
		return fieldWidth(room, want, least)
	}
	ui.Row().Style(style.Height(TopBarHeight), titleBarPadding(tb), style.Gap(SpaceM), style.Align(style.Center), style.Background(themed(Chrome))).DragWindow().Children(func() {
		ui.Row().Style(style.Width(RailWidth-SpaceL), style.NoShrink(true), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(30), style.Height(30), style.Radius(4), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Accent)).Children(func() {
				if s.Brand.Logo != nil {
					ui.Icon(s.Brand.Logo).Style(style.FontSize(19), style.TextColor(style.Palette.AccentText))
				}
			})
			ui.Column().Children(func() {
				ui.Text(s.Brand.Name).Style(style.FontWeight(720), style.LetterSpacing(func() float32 { return -0.04 * c.Theme().FontSize }), style.SingleLine(true))
				if s.Brand.Tagline != "" {
					Caption(s.Brand.Tagline).Style(style.SingleLine(true))
				}
			})
		})
		ui.Spacer()
		ui.Show(func() bool { return field() > 0 }, func() {
			// Give the field its width before the spacers divide the rest.
			ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Width(field), style.NoShrink(true),
				style.Height(32), style.Padding(0, 10), style.Gap(SpaceS), style.Radius(RadiusChip), style.Align(style.Center),
				style.Background(themeColor(func(k ThemeColors) style.Color { return k.Code })), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
				style.Hover(style.BorderColor(style.Palette.Accent)), style.Cursor(style.CursorPointer)).
				Label(paletteLabel).Tooltip(paletteTooltip).
				OnClick(s.Palette.Show).
				Children(func() {
					Icon("system-search").Style(style.TextColor(style.Palette.TextMuted))
					Muted(paletteLabel).Style(style.Grow(1), style.SingleLine(true))
					Shortcut("Ctrl", "K")
				})
		}, func() {
			paletteButton(&s.Palette)
		})
		ui.Spacer()
		trail := ui.Row().Style(style.NoShrink(true), style.Gap(SpaceXS), style.Align(style.Center))
		s.trailW.of(trail)
		trail.Children(func() {
			if f.Actions != nil {
				f.Actions()
			}
			if f.ConsoleData != nil {
				IconButton("utilities-terminal", "Console (Ctrl J)").Selected(s.Console.IsOpen).OnClick(s.Console.toggle)
			}
			mainMenuButton(f.Menu)
		})
	})
}

func (s *Shell) rail(f Frame) {
	c := ui.Current()
	ui.Column().Style(style.Width(RailWidth), style.Align(style.Stretch), style.Background(themed(Chrome))).Children(func() {
		ui.Themed(func() *ui.Theme { return railTheme(c.Theme()) }).Style(style.Grow(1), style.Align(style.Stretch), style.Background(style.Transparent)).Children(func() {
			ui.Sidebar(s.selected, func() {
				ui.Dynamic(func() {
					if f.Nav == nil {
						return
					}
					for si, sec := range f.Nav() {
						if sec.Title != "" {
							railLabel(sec.Title, si == 0)
						}
						for _, item := range sec.Items {
							it := railItem(item.ID, item.Icon, item.Title)
							if item.Shortcut != "" {
								it.Tooltip(item.Title + " (" + item.Shortcut + ")")
							}
							if item.Badge != "" {
								it.Children(func() {
									ui.Show(func() bool { return s.selected.Get() == item.ID }, func() {
										selectedPill(item.Badge)
									}, func() {
										Pill(item.Badge, item.BadgeTone)
									})
								})
							}
						}
					}
				})
			}).Style(style.Grow(1), style.Padding(SpaceS, SpaceS), style.Background(themed(Chrome)))
		})
		if f.RailFooter != nil {
			ui.Column().Style(style.Gap(SpaceM), style.Padding(SpaceM, SpaceL, SpaceL, SpaceL), style.Align(style.Stretch)).Children(f.RailFooter)
		}
	})
}

func (s *Shell) statusBar(f Frame) {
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
	ui.Row().Style(style.Height(28), style.Padding(0, SpaceM), style.Gap(SpaceL), style.Align(style.Center), style.Background(themed(Chrome))).Role(ui.RoleGroup).Label("Status bar").Children(func() {
		items(f.Status)
		ui.Spacer()
		items(f.StatusEnd)
		if f.ConsoleData != nil {
			statusItem(StatusItem{Icon: "utilities-terminal", Text: "Console", Tooltip: "Show or hide the console (Ctrl J)", Progress: -1,
				OnClick: s.Console.toggle})
		}
	})
}

// statusItem makes one entry of the status bar. It takes the item as it
// is: the bar makes it anew as the item changes.
func statusItem(it StatusItem) {
	color := themed(func(t *ui.Theme) style.Color { return t.TextMuted })
	if it.Tone != Neutral {
		color = themed(func(t *ui.Theme) style.Color { return ToneColor(t, it.Tone) })
	}
	clickable := it.OnClick != nil || it.Menu != nil
	showProgress := it.Progress > 0 && it.Progress <= 1
	var row ui.Element
	if clickable {
		label := it.Text
		if label == "" {
			label = it.Tooltip
		}
		row = ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover))).Label(label)
		if it.Menu != nil {
			row.Menu(it.Menu)
		} else {
			row.OnClick(it.OnClick)
		}
		if showProgress {
			// MyGo makes a button's children presentational. Describe the
			// current progress on the button itself, alongside its tooltip.
			row.Description(fmt.Sprintf("%.0f%% complete", 100*it.Progress))
		}
	} else {
		row = ui.Row()
	}
	row.Style(style.Gap(6), style.Padding(2, 4), style.Radius(RadiusChip), style.Align(style.Center))
	if it.Tooltip != "" {
		row.Tooltip(it.Tooltip)
	}
	row.Children(func() {
		if it.Icon != "" {
			icon := Icon(it.Icon).Style(textSize(12))
			if !clickable || it.Tone != Neutral {
				icon.Style(style.TextColor(color))
			}
		}
		text := ui.Text(it.Text).Style(textSize(12), style.SingleLine(true))
		if !clickable || it.Tone != Neutral {
			text.Style(style.TextColor(color))
		}
		if showProgress {
			ui.ProgressBar(it.Progress).Style(style.Width(90)).Label(it.Text)
		}
	})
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

// The palette field's name and tooltip, which its compact button shares.
const (
	paletteLabel   = "Search or run a command"
	paletteTooltip = "Command palette (Ctrl K)"
)

// The palette field's widths in DIPs: what it takes when the bar has room,
// and the least it gives way to before it is drawn compact.
const (
	paletteFieldWidth = 380
	paletteFieldLeast = 180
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

// titleBarPadding pads a top bar by SpaceL plus the room the window's
// title bar buttons take at each end, following it.
func titleBarPadding(tb ui.Reader[ui.TitleBar]) style.Attr {
	return style.Dynamic(func() style.Attr {
		b := tb.Get()
		return style.Padding(0, SpaceL+b.Right, 0, SpaceL+b.Left)
	})
}
