package frostui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
	// Tooltip explains the item; it also names it for screen readers.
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
	compact := func() bool {
		b := tb.Get()
		room := size.Get().Width - 2*SpaceL - b.Left - b.Right - (RailWidth - SpaceL) - 4*SpaceM - s.trailW.w()
		return fieldWidth(room, paletteFieldWidth, paletteFieldLeast) == 0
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
		ui.Show(func() bool { return !compact() }, func() {
			// Looks like a search field and opens the palette.
			ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Grow(1), style.Basis(0), style.MaxWidth(paletteFieldWidth), style.MinWidth(paletteFieldLeast),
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
	ui.Row().Style(style.Height(28), style.Padding(0, SpaceM), style.Gap(SpaceL), style.Align(style.Center), style.Background(themed(Chrome))).Role(ui.RoleStatus).Children(func() {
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
	var row ui.Element
	if clickable {
		label := it.Text
		if it.Tooltip != "" {
			label = it.Tooltip
		}
		row = ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Cursor(style.CursorPointer), style.Hover(style.Background(style.Palette.SurfaceHover))).Label(label)
		if it.Menu != nil {
			row.Menu(it.Menu)
		} else {
			row.OnClick(it.OnClick)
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
		if it.Progress >= 0 && it.Progress <= 1 && it.Progress != 0 {
			ui.ProgressBar(it.Progress).Style(style.Width(90)).Label(it.Text)
		}
	})
}
