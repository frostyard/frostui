package frostui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConsoleView is the console pane: every command the app ran and its
// output, as it ran, with filters by level and text, follow and pause,
// copy and clear. Its zero value is ready; set the plain fields before
// View runs. Whether it shows, its levels and its filter are signals
// inside it, so the shell and the pane follow them by themselves.
// Paused, the lines in view stay as more come, until the pause toggle
// or "Show the newest line" resumes following the newest line.
type ConsoleView struct {
	// Subtitle follows the pane's title; empty shows "every command the
	// app runs, as it runs".
	Subtitle string
	// Title names the pane, as "Activity"; empty is "Console".
	Title string
	// Offered are the levels the pane offers to filter by, every level
	// when 0. A level not offered has no toggle and its lines do not
	// show.
	Offered LevelSet
	// EmptyNote is what the empty pane says under "Nothing yet"; empty
	// says "Commands and their output show here as they run."
	EmptyNote string

	open   *ui.Signal[bool]
	query  *ui.Signal[string]
	levels *ui.Signal[LevelSet]
	paused *ui.Signal[bool]
}

// signals makes the pane's state on first use.
func (v *ConsoleView) signals() {
	if v.open == nil {
		v.open = ui.NewSignal(false)
		v.query = ui.NewSignal("")
		v.levels = ui.NewSignal(DefaultLevels)
		v.paused = ui.NewSignal(false)
	}
}

// IsOpen reports whether the pane shows; a binding reading it follows it.
func (v *ConsoleView) IsOpen() bool { v.signals(); return v.open.Get() }

// SetOpen shows or hides the pane.
func (v *ConsoleView) SetOpen(open bool) { v.signals(); v.open.Set(open) }

// Query is the text filter, followed by a binding reading it.
func (v *ConsoleView) Query() string { v.signals(); return v.query.Get() }

// SetQuery sets the text filter.
func (v *ConsoleView) SetQuery(q string) { v.signals(); v.query.Set(q) }

// Levels are the levels turned on, DefaultLevels at first; a binding
// reading it follows it.
func (v *ConsoleView) Levels() LevelSet { v.signals(); return v.levels.Get() }

// SetLevels sets the levels turned on.
func (v *ConsoleView) SetLevels(l LevelSet) { v.signals(); v.levels.Set(l) }

// title is the pane's title.
func (v *ConsoleView) title() string {
	if v.Title != "" {
		return v.Title
	}
	return "Console"
}

// toggle shows the pane while hidden and hides it while shown.
func (v *ConsoleView) toggle() { v.signals(); v.open.Set(!v.open.Peek()) }

// command is the command that shows or hides the pane, titled by what it
// does now and the pane's title.
func (v *ConsoleView) command() Command {
	v.signals()
	verb := "Show "
	if v.open.Peek() {
		verb = "Hide "
	}
	return consoleCommand(verb+v.title(), v.toggle)
}

// showing is the levels whose lines show: those turned on and offered.
func (v *ConsoleView) showing() LevelSet {
	l := v.levels.Get()
	if v.Offered != 0 {
		return l & v.Offered
	}
	return l
}

// View makes the pane for con. Call it once; the pane follows con, its
// filters and its levels by itself.
func (v *ConsoleView) View(con *Console) {
	v.signals()
	c := ui.Current()
	con.usePost(c.Post)
	lines := ui.NewMemoFunc(func() []Line {
		con.Rev()
		showing := v.showing()
		return con.Lines(&showing, v.query.Get())
	}, sameLines)
	title := v.title()
	copied, clearLabel, closeLabel := "Console copied", "Clear the console", "Close the console"
	if v.Title != "" {
		copied, clearLabel, closeLabel = v.Title+" copied", "Clear "+v.Title, "Close "+v.Title
	}
	var list *ui.ListElement[Line, uint64]
	// pause stops the list following the newest line, or, with on false,
	// follows it again from the end, and says so.
	pause := func(on bool) {
		if on == v.paused.Peek() {
			return
		}
		v.paused.Set(on)
		if on {
			c.Announce("Following paused")
			return
		}
		if list != nil {
			list.ScrollToEnd()
		}
		c.Announce("Following the newest line")
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(themeColor(func(tc ThemeColors) s.Color { return tc.Code })), s.Align(s.Stretch)).Role(ui.RoleRegion).Label(title).Children(func() {
		// Two rows, so that every control shows in a narrow pane and with
		// larger text: the title, with the buttons at its end, and the
		// filters under it, which wrap onto another line where they do not
		// fit. Only the subtitle gives way, cut short.
		ui.Column().Style(s.Gap(SpaceXS), s.Padding(SpaceS, SpaceL), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Gap(SpaceS), s.Align(s.Center)).Children(func() {
				Icon("utilities-terminal").Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(title).Style(s.FontWeight(s.Bold), textSize(13), s.NoShrink(true))
				sub := v.Subtitle
				if sub == "" {
					sub = "every command the app runs, as it runs"
				}
				Muted(sub).Style(s.SingleLine(true))
				ui.Spacer()
				ui.Show(v.paused.Get, func() {
					Muted("Paused").Style(s.NoShrink(true))
				})
				toggleButton("media-playback-pause", "Pause following", v.paused.Get).OnClick(func() {
					pause(!v.paused.Peek())
				})
				IconButton("go-bottom", "Show the newest line").OnClick(func() {
					pause(false)
					if list != nil {
						list.ScrollToEnd()
					}
				})
				IconButton("edit-copy", "Copy the lines shown").OnClick(func() {
					c.WriteClipboard(Text(lines.Peek()))
					c.Announce(copied)
				})
				IconButton("edit-clear-all", clearLabel).OnClick(con.Clear)
				IconButton("window-close", closeLabel).OnClick(func() { v.open.Set(false) })
			})
			ui.Row().Style(s.Gap(SpaceS), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.ToggleGroup(func() {
					for l := Level(0); l < levelCount; l++ {
						if v.Offered != 0 && !v.Offered.Has(l) {
							continue
						}
						cur := v.levels.Peek()
						on := ui.NewSignal(cur.Has(l))
						ui.Watch(func() bool { lv := v.levels.Get(); return lv.Has(l) }, func(has, _ bool) { on.Set(has) })
						ui.Toggle(on, LevelNames[l]).OnChange(func() {
							lv := v.levels.Peek()
							if lv.Has(l) != on.Peek() {
								lv.Toggle(l)
								v.levels.Set(lv)
							}
						})
					}
				}).Label("Levels").Style(s.Wrap(true))
				ui.SearchField(v.query).Placeholder("Filter lines").Label("Filter lines").Style(s.Width(200))
			})
		})
		ui.Box().Style(s.Height(1), s.Background(s.Palette.Border))
		note := v.EmptyNote
		if note == "" {
			note = "Commands and their output show here as they run."
		}
		ui.Show(func() bool { return len(lines.Get()) == 0 }, func() {
			Empty("utilities-terminal", "Nothing yet", note).Style(s.Grow(1))
		}, func() {
			list = ui.List(lines, func(l Line) uint64 { return l.Seq }, consoleLine).
				RowLabel(func(l Line) string { return l.Text }).
				FollowEnd().Label(title).
				Style(s.Grow(1), s.Padding(SpaceXS, 0))
			// MyGo has no call that stops a list following its end, so
			// while paused the list holds its place each time the lines
			// change (and once as it is made): held once, it would follow
			// on as soon as it shows its end.
			l := list
			ui.WatchFunc(lines.Get, func([]Line, []Line) {
				if v.paused.Peek() {
					l.HoldPlace()
				}
			}, sameLines)
		})
	})
}

// consoleLine makes one line of the console: its time, its level and its
// text, colored by its level.
func consoleLine(l Line, _ ui.ListRow) {
	color := s.Palette.Text
	switch l.Level {
	case LevelDebug, LevelOutput:
		color = s.Palette.Text.Alpha(0.82)
	case LevelCommand, LevelInfo:
		color = s.Palette.Accent
	case LevelDryRun, LevelWarn:
		color = s.Palette.Warning
	case LevelError:
		color = s.Palette.Danger
	}
	ui.Row().Style(s.Gap(SpaceM), s.Padding(1, SpaceL), s.Align(s.Start)).Children(func() {
		ui.Text(l.At.Format("15:04:05")).Style(s.Font("monospace"), textSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(LevelNames[l.Level]).Style(s.Font("monospace"), textSize(12), s.TextColor(color), s.Width(64), s.SingleLine(true))
		text := l.Text
		if l.Level == LevelCommand {
			text = "$ " + text
		}
		ui.Text(text).Style(s.Font("monospace"), textSize(12), s.TextColor(color), s.Grow(1)).Selectable()
	})
}

// sameLines reports whether a and b hold the same lines, by their
// sequence numbers, which no two lines share.
func sameLines(a, b []Line) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Seq != b[i].Seq {
			return false
		}
	}
	return true
}
