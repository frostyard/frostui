package frostui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RowStatus is what JobStatus shows at the end of a row: a job that waits
// or runs, how it ended, or a note.
type RowStatus struct {
	// State picks the look: StepQueued and StepRunning show a spinner,
	// StepDone a check in the success color, StepFailed an error icon in
	// the danger color, and any other state Text alone, muted.
	State StepState
	// Text says the state in a word or two: "Queued", "Updating",
	// "Cleaned".
	Text string
	// Label names the spinner, and a compact failure's icon, for screen
	// readers, as "Syncing the inbox": Text when empty.
	Label string
	// Tooltip says more on hover: when it ended, or the error.
	Tooltip string
	// Compact fits a dense row: a running job's text as a caption, a job
	// that worked as a pill, and a failure as its icon alone, which leaves
	// room for the row's button after it.
	Compact bool
}

// JobStatus draws s into the row it is in, at the end of a row of a list,
// before or instead of the row's button: its parts follow the row's gap.
// It draws nothing for a note without text.
func JobStatus(s RowStatus) {
	label := s.Label
	if label == "" {
		label = s.Text
	}
	switch s.State {
	case StepQueued, StepRunning:
		ui.Spinner().Label(label)
		if s.Compact {
			Caption(s.Text).Style(style.SingleLine(true))
		} else {
			Muted(s.Text).Style(style.SingleLine(true))
		}
	case StepDone:
		if s.Compact {
			IconPill("object-select", s.Text, Success).Tooltip(s.Tooltip)
			return
		}
		Icon("object-select").Style(style.TextColor(style.Palette.Success))
		Toned(s.Text, Success).Style(style.SingleLine(true)).Tooltip(s.Tooltip)
	case StepFailed:
		if s.Compact {
			Icon("dialog-error").Style(style.TextColor(style.Palette.Danger)).Label(label).Tooltip(s.Tooltip)
			return
		}
		Icon("dialog-error").Style(style.TextColor(style.Palette.Danger))
		Toned(s.Text, Danger).Style(style.SingleLine(true)).Tooltip(s.Tooltip)
	default:
		switch {
		case s.Text == "":
		case s.Compact:
			Caption(s.Text).Style(style.SingleLine(true)).Tooltip(s.Tooltip)
		default:
			Muted(s.Text).Style(style.SingleLine(true)).Tooltip(s.Tooltip)
		}
	}
}

// VersionChange shows a change of version, "1.2 → 1.3": the old version
// muted and the new one, both in monospace. Either may be empty; the arrow
// shows only between two.
func VersionChange(from, to string) ui.Element {
	return ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Justify(style.End)).Children(func() {
		if from != "" {
			Mono(from).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		}
		if from != "" && to != "" {
			ui.Text("→").Style(textSize(12.5), style.TextColor(style.Palette.TextMuted))
		}
		if to != "" {
			Mono(to).Style(style.SingleLine(true))
		}
	})
}

// CommandItem is what a CommandRow shows.
type CommandItem struct {
	Icon, Title string
	// Command is the command line, as it runs.
	Command string
	// Admin shows an "admin" pill after the title: the command asks for
	// administrator authentication.
	Admin bool
	// Status draws the command's state (JobStatus) in a cell before the
	// action; Action draws its button. Either may be nil.
	Status, Action func()
}

// CommandRow is a row for a command the app runs on request: an icon tile,
// the title with its command line under it in monospace, the command's
// state and its button. Rows of a list line their state and buttons up in
// cells of the same width.
func CommandRow(it CommandItem) ui.Element {
	return ui.Row().Style(style.Gap(SpaceM), style.Padding(2, 0), style.Align(style.Center)).Children(func() {
		IconTile(it.Icon, Neutral, 32)
		ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(3)).Children(func() {
			ui.Row().Style(style.Gap(SpaceS), style.Align(style.Center)).Children(func() {
				ui.Text(it.Title).Style(textSize(13.5), style.FontWeight(600), style.SingleLine(true), style.Shrink(1))
				if it.Admin {
					IconPill("changes-prevent", "admin", Neutral).
						Tooltip("Asks for administrator authentication")
				}
			})
			Mono(it.Command).Style(textSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).Selectable()
		})
		ui.Row().Style(style.Width(132), style.Gap(6), style.Justify(style.End), style.Align(style.Center)).Children(func() {
			if it.Status != nil {
				it.Status()
			}
		})
		ui.Row().Style(style.Width(72), style.Justify(style.End)).Children(func() {
			if it.Action != nil {
				it.Action()
			}
		})
	})
}

// Tile is what a StepTile shows.
type Tile struct {
	Icon string
	// Caption names the tile's place above its value: "Running now".
	Caption string
	// Value is the tile's value, in monospace: a version.
	Value string
	// Detail is a smaller monospaced line under the value, as a short
	// digest, and DetailTooltip what hovering it shows: the digest in full.
	Detail, DetailTooltip string
	// Pill is a neutral pill at the end, with PillIcon before its text:
	// "pinned".
	Pill, PillIcon string
	// Current highlights the tile in the accent: the one in use.
	Current bool
	// Dim fades the tile: an empty place.
	Dim bool
}

// StepTile is one tile of a short chain of values read top to bottom, as
// versions of a system (the next, the running, the previous): an icon, a
// caption over the value and a smaller line under it. The current one is
// in the accent, an empty one dimmed.
func StepTile(s Tile) ui.Element {
	bg, border, iconColor := style.Palette.Background, style.Palette.Border, style.Palette.TextMuted
	if s.Current {
		bg, border, iconColor = style.Palette.Accent.Alpha(0.14), style.Palette.Accent, style.Palette.Accent
	}
	row := ui.Row().Style(style.Gap(SpaceM), style.Padding(9, 14), style.Radius(RadiusChip), style.Background(bg), style.BorderWidth(1), style.BorderColor(border), style.Align(style.Center))
	if s.Dim {
		row.Style(style.Opacity(0.6))
	}
	return row.Children(func() {
		Icon(s.Icon).Style(style.TextColor(iconColor))
		ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
			Caption(s.Caption).Style(style.SingleLine(true))
			Mono(s.Value).Style(textSize(13), style.SingleLine(true)).Selectable()
			if s.Detail != "" {
				Mono(s.Detail).Style(textSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).Selectable().Tooltip(s.DetailTooltip)
			}
		})
		if s.Pill != "" {
			IconPill(s.PillIcon, s.Pill, Neutral)
		}
	})
}

// SwitchRow is a setting: its title, an optional line under it, and a
// switch at the end, labelled with the title, which turns on on and off.
// Without a subtitle the title is plain body text; with one it is bold
// over the muted subtitle. It returns the switch, for Disabled, Tooltip
// and OnChange, which runs when the user flips it.
func SwitchRow(title, subtitle string, on *ui.Signal[bool]) ui.Element {
	var sw ui.Element
	ui.Row().Style(style.Gap(SpaceM), style.Align(style.Center)).Children(func() {
		if subtitle == "" {
			Body(title).Style(style.Grow(1))
		} else {
			ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
				Strong(title)
				Muted(subtitle)
			})
		}
		sw = ui.Switch(on, "").Label(title)
	})
	return sw
}

// Disclosure is what a DisclosureCard shows.
type Disclosure struct {
	Icon            string
	Title, Subtitle string
	// Trailing draws at the end of the head, before the chevron: a count
	// pill.
	Trailing func()
	// Body draws the open card's content, under a hairline.
	Body func()
	// OnToggle, when set, runs after a click on the head flipped open.
	OnToggle func(open bool)
}

// DisclosureCard is a card whose head opens and closes it: an icon, a
// title over a subtitle, Trailing, and a chevron; open, Body shows under
// the head. open says whether it is open; a click on the head flips it,
// then runs OnToggle. Body is made when the card opens and goes when it
// closes.
func DisclosureCard(open *ui.Signal[bool], d Disclosure) ui.Element {
	c := ui.Current()
	border := func() style.Color {
		if open.Get() {
			t := c.Theme()
			return t.Border.Mix(t.TextMuted, 0.35)
		}
		return c.Theme().Border
	}
	return ui.Column().Style(style.Radius(RadiusCard), style.BorderWidth(1), style.BorderColor(border), style.Align(style.Stretch), style.Overflow(style.Clip), panelFace()).Children(func() {
		// The card clips the area outside the header, so ring it inside.
		ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Padding(12, 16), style.Gap(SpaceM), style.Align(style.Center), style.Cursor(style.CursorPointer),
			style.Hover(style.Background(style.Palette.SurfaceHover.Alpha(0.5)))).
			FocusRingOffset(-3).
			Label(d.Title).Description(d.Subtitle).Expanded(open).
			OnClick(func() {
				open.Set(!open.Peek())
				if d.OnToggle != nil {
					d.OnToggle(open.Peek())
				}
			}).
			Children(func() {
				Icon(d.Icon).Style(style.FontSize(18), style.TextColor(style.Palette.TextMuted))
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					Strong(d.Title).Style(style.SingleLine(true))
					Muted(d.Subtitle).Style(style.SingleLine(true))
				})
				if d.Trailing != nil {
					d.Trailing()
				}
				ui.Show(open, func() {
					Icon("pan-up").Style(style.TextColor(style.Palette.TextMuted))
				}, func() {
					Icon("pan-down").Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		if d.Body != nil {
			ui.Show(open, func() {
				RowDivider()
				ui.Column().Style(style.Padding(14, 16), style.Gap(SpaceM), style.Align(style.Stretch)).Children(d.Body)
			})
		}
	})
}

// TileGrid lays tiles out in rows that wrap, as ToggleTiles, the tiles of
// a row as tall as its tallest: chain Children to fill it.
func TileGrid() ui.Element {
	return ui.Row().Style(style.Wrap(true), style.Gap(SpaceM), style.Align(style.Stretch))
}
