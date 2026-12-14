package frostui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Confirm is a question the app asks before it changes something.
type Confirm struct {
	Title string
	// Body says what will happen; Note adds a line under it, as "Needs
	// administrator authentication."
	Body, Note string
	// Details are shown as key and value lines, as versions.
	Details []KeyValue
	// Action labels the button that confirms ("Turn on"); Cancel the other
	// ("Cancel" when empty).
	Action, Cancel string
	// Destructive colors the action as a danger.
	Destructive bool
	// OnConfirm runs on the UI thread when the user confirms; OnCancel
	// when they do not.
	OnConfirm func()
	OnCancel  func()
}

// Dialogs shows the app's confirmations, one at a time, in the order they
// were asked. Its zero value is ready; call View once, from the root
// view, and Ask from anywhere on the UI thread.
type Dialogs struct {
	queue []askedConfirm
	next  uint64
	shown *ui.Signal[uint64]
}

// askedConfirm is a confirmation in the queue, by the number it was asked
// under.
type askedConfirm struct {
	id  uint64
	req Confirm
}

func (d *Dialogs) signal() *ui.Signal[uint64] {
	if d.shown == nil {
		d.shown = ui.NewSignal[uint64](0)
	}
	return d.shown
}

// Ask queues a confirmation.
func (d *Dialogs) Ask(req Confirm) {
	d.next++
	d.queue = append(d.queue, askedConfirm{d.next, req})
	if sh := d.signal(); sh.Peek() == 0 {
		sh.Set(d.next)
	}
}

// Showing reports whether a confirmation is up; a binding reading it
// follows it.
func (d *Dialogs) Showing() bool { return d.signal().Get() != 0 }

// decide takes the confirmation shown off the queue, shows the next one
// and runs what the answer asks for.
func (d *Dialogs) decide(id uint64, confirmed bool) {
	if len(d.queue) == 0 || d.queue[0].id != id {
		return
	}
	req := d.queue[0].req
	d.queue = d.queue[1:]
	next := uint64(0)
	if len(d.queue) > 0 {
		next = d.queue[0].id
	}
	d.signal().Set(next)
	if confirmed {
		if req.OnConfirm != nil {
			req.OnConfirm()
		}
	} else if req.OnCancel != nil {
		req.OnCancel()
	}
}

// View makes the dialog that shows the first confirmation, while there is
// one. Call it once. Escape and a click outside cancel, as Cancel does.
func (d *Dialogs) View() {
	sh := d.signal()
	// Escape or a click outside sets the signal to 0 with the
	// confirmation still queued: that is a cancel.
	ui.Watch(sh.Get, func(id, prev uint64) {
		if id == 0 && prev != 0 {
			d.decide(prev, false)
		}
	})
	ui.DialogFor(sh, func(id uint64, panel ui.Element) {
		if len(d.queue) == 0 || d.queue[0].id != id {
			return
		}
		req := d.queue[0].req
		panel.Role(ui.RoleAlertDialog).Label(req.Title)
		ui.Column().Style(s.Width(440), s.Gap(SpaceM), s.Align(s.Stretch)).Children(func() {
			ui.Text(req.Title).Style(textSize(18), s.FontWeight(s.Bold))
			if req.Body != "" {
				Body(req.Body).Style(s.Wrap(true), s.TextColor(s.Palette.TextMuted))
			}
			if len(req.Details) > 0 {
				KeyValues(req.Details)
			}
			if req.Note != "" {
				ui.Row().Style(s.Gap(SpaceS), s.Align(s.Center)).Children(func() {
					Icon("dialog-password").Style(s.TextColor(s.Palette.TextMuted))
					Muted(req.Note).Style(s.Wrap(true))
				})
			}
			ui.Row().Style(s.Gap(SpaceS), s.Justify(s.End), s.Padding(SpaceS, 0, 0, 0)).Children(func() {
				cancel := req.Cancel
				if cancel == "" {
					cancel = "Cancel"
				}
				cancelButton := ui.Button(cancel).OnClick(func() { d.decide(id, false) })
				var action ui.Element
				if req.Destructive {
					action = ui.Button(req.Action).Style(
						s.Background(themed(func(t *ui.Theme) s.Color { return ToneFill(t, Danger) })),
						s.TextColor(s.Palette.Danger),
						s.BorderWidth(1), s.BorderColor(themed(func(t *ui.Theme) s.Color { return ToneLine(t, Danger) })))
				} else {
					action = PrimaryButton(req.Action)
				}
				action.OnClick(func() { d.decide(id, true) })
				// Enter presses the focused button. A destructive
				// confirmation focuses Cancel, so that Enter never destroys
				// by default; any other focuses its action.
				if req.Destructive {
					cancelButton.AutoFocus()
				} else {
					action.AutoFocus()
				}
			})
		})
	})
}

// CodeText is what a CodeDialog shows: a title, a summary, the text the
// user should read exactly as it is and the action's label.
type CodeText struct {
	Title, Summary, Text, Action string
}

// CodeDialog asks about text the user should read exactly as it is, as a
// report before it is sent: a title, a summary, the text in a scrollable
// monospaced box with its spaces and lines kept, then Cancel and the
// action. Call it once; it shows while shown holds a CodeText, and the
// app opens it by setting one. A click on the action closes it and runs
// onAction with what it showed; Cancel, Escape or a click outside close it
// and run onCancel. Either may be nil.
func CodeDialog(shown *ui.Signal[*CodeText], onAction, onCancel func(*CodeText)) {
	acted := false
	ui.Watch(shown.Get, func(v, prev *CodeText) {
		if v == nil && prev != nil {
			if !acted && onCancel != nil {
				onCancel(prev)
			}
			acted = false
		}
	})
	ui.DialogFor(shown, func(ct *CodeText, panel ui.Element) {
		panel.Role(ui.RoleAlertDialog).Label(ct.Title)
		ui.Column().Style(s.Width(620), s.Gap(SpaceM), s.Align(s.Stretch)).Children(func() {
			ui.Text(ct.Title).Style(textSize(18), s.FontWeight(s.Bold))
			if ct.Summary != "" {
				Muted(ct.Summary).Style(s.Wrap(true))
			}
			ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Height(300), s.Radius(RadiusChip), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text(ct.Text).Style(s.Font("monospace"), textSize(12), s.NoWrap(true), s.Padding(10, 12)).PreserveSpaces().Selectable()
			})
			ui.Row().Style(s.Gap(SpaceS), s.Justify(s.End), s.Padding(SpaceS, 0, 0, 0)).Children(func() {
				ui.Button("Cancel").AutoFocus().OnClick(func() { shown.Set(nil) })
				PrimaryButton(ct.Action).OnClick(func() {
					acted = true
					shown.Set(nil)
					if onAction != nil {
						onAction(ct)
					}
				})
			})
		})
	})
}

// Info is a dialog that only shows content and closes: About, keyboard
// shortcuts, help. The body stacks its children vertically below the
// header and Close button. Short bodies take their content height; longer
// bodies scroll. A long title wraps and can scroll separately in a short
// window so the header does not crowd out the body.
//
// Use content-sized children, or give a child an explicit height if it needs
// one. The scroll container lays out its direct children without a bounded
// height, so Grow does not fill the visible body and percentage heights do
// not resolve against it. Its zero value is ready; call View once.
type Info struct {
	shown *ui.Signal[*infoContent]
}

// infoContent is what an Info dialog shows.
type infoContent struct {
	title string
	body  func()
}

func (i *Info) signal() *ui.Signal[*infoContent] {
	if i.shown == nil {
		i.shown = ui.NewSignal[*infoContent](nil)
	}
	return i.shown
}

// Show opens the dialog with title and the content body makes. body runs
// each time the dialog opens.
func (i *Info) Show(title string, body func()) {
	i.signal().Set(&infoContent{title, body})
}

// Close closes the dialog.
func (i *Info) Close() { i.signal().Set(nil) }

// Showing reports whether the dialog shows; a binding reading it follows
// it.
func (i *Info) Showing() bool { return i.signal().Get() != nil }

// View makes the dialog, which shows while Show opened it. Call it once.
func (i *Info) View() {
	c := ui.Current()
	size := c.Size()
	// The dialog's panel leaves room around it; limit the title against
	// the height the window has, not the dialog's content height.
	titleLimit := func() float32 {
		return max(0, size.Get().Height-c.Theme().Space(20)) / 2
	}
	// A nil body draws nothing, no panel that would hold the window with
	// nothing in it, and Showing stays true until Close: the dialog MyGo
	// draws follows shown without it, and its own close (Escape) closes
	// Info.
	shown := ui.NewSignal[*infoContent](nil)
	ui.Watch(i.signal().Get, func(ic, _ *infoContent) {
		if ic != nil && ic.body == nil {
			ic = nil
		}
		shown.Set(ic)
	})
	ui.Watch(shown.Get, func(ic, prev *infoContent) {
		if ic == nil && prev != nil && i.signal().Peek() == prev {
			i.Close()
		}
	})
	ui.DialogFor(shown, func(ic *infoContent, panel ui.Element) {
		// MyGo's panel keeps a minimum width and grows with its content:
		// keep it inside the window, so that a long body scrolls and a
		// narrow window keeps Close in sight.
		panel.Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.MinHeight(0), s.MaxHeight(s.Percent(100)))
		panel.Label(ic.title)
		ui.Column().Style(s.Width(460), s.MaxWidth(s.Percent(100)), s.MinHeight(0), s.MaxHeight(s.Percent(100)), s.Gap(SpaceM), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
				ui.ScrollView().Style(s.Grow(1), s.MaxHeight(titleLimit)).Children(func() {
					ui.Text(ic.title).Style(textSize(18), s.FontWeight(s.Bold))
				})
				// Close takes the focus as the dialog opens. As IconButton
				// it would show its tooltip for that focus when the dialog
				// opened from the keyboard, and the first Escape would
				// only hide the tip: the label names it without one.
				ui.Button("").Style(ghostStyle()).Label("Close").Children(func() {
					Icon("window-close")
				}).OnClick(i.Close)
			})
			ui.ScrollView().Style(s.MinHeight(0), s.Gap(SpaceM), s.Align(s.Stretch)).Children(ic.body)
		})
	})
}

// ShortcutEntry is one line of a keyboard shortcuts dialog.
type ShortcutEntry struct {
	Group, Title string
	Keys         []string
}

// ShortcutsBody draws shortcut entries grouped, for Info.Show.
func ShortcutsBody(entries []ShortcutEntry) func() {
	return func() {
		group := ""
		for _, e := range entries {
			if e.Group != group {
				group = e.Group
				Caption(group).Style(s.Padding(SpaceS, 0, 0, 0))
			}
			ui.Row().Style(s.Gap(SpaceM), s.Align(s.Center)).Children(func() {
				Body(e.Title).Style(s.Grow(1))
				Shortcut(e.Keys...)
			})
		}
	}
}

// About is what an About dialog says.
type About struct {
	Name, Version, Summary string
	Logo                   string // icon name
	Website, Issues        string
	License, Copyright     string
	Developers             []string
}

// AboutBody draws a for Info.Show.
func AboutBody(a About) func() {
	return func() {
		ui.Column().Style(s.Gap(SpaceS), s.Align(s.Center), s.Padding(SpaceS, 0)).Children(func() {
			if a.Logo != "" {
				ui.Box().Style(s.Width(64), s.Height(64), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent)).Children(func() {
					Icon(a.Logo).Style(s.FontSize(40), s.TextColor(s.Palette.AccentText))
				})
			}
			ui.Text(a.Name).Style(textSize(22), s.FontWeight(s.Bold))
			Pill(a.Version, Accent)
			if a.Summary != "" {
				Muted(a.Summary).Style(s.Wrap(true))
			}
		})
		rows := []KeyValue{}
		if len(a.Developers) > 0 {
			for i, d := range a.Developers {
				key := ""
				if i == 0 {
					key = "Developers"
				}
				rows = append(rows, KeyValue{Key: key, Value: d})
			}
		}
		if a.License != "" {
			rows = append(rows, KeyValue{Key: "License", Value: a.License})
		}
		if a.Copyright != "" {
			rows = append(rows, KeyValue{Key: "Copyright", Value: a.Copyright})
		}
		KeyValues(rows)
		ui.Row().Style(s.Gap(SpaceM), s.Justify(s.Center)).Children(func() {
			if a.Website != "" {
				ui.Link("Website", a.Website)
			}
			if a.Issues != "" {
				ui.Link("Report an issue", a.Issues)
			}
		})
	}
}
