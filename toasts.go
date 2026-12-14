package frostui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastWidth is the widest a TopToasts toast grows, in DIPs.
const ToastWidth = 640

// TopToasts gives a window's toasts their look: at the top of the window,
// centered, each with a close button named closeLabel (translated by the
// app). MyGo's own toasts sit at the bottom, where they cover a wizard's
// Back and Next, and have no close button, so a toast that stays until
// closed would stay for good; resting the pointer on a toast also stops
// its time. A toast of Type "error" leads with a warning icon, and one
// made by ShowActionToast has its action button and its countdown. Plain
// text only (the Title). Call it once per frame, as ui.ToastViewportBase.
func TopToasts(closeLabel string) { toastsAt(closeLabel, SpaceM) }

// toastsAt is TopToasts with the first toast top DIPs from the top of the
// window.
func toastsAt(closeLabel string, top float32) {
	// The brand's toasts float on the panel inside a strong hairline,
	// with no shadow (ADR-0011).
	line := themeColor(func(k ThemeColors) s.Color { return k.LineStrong })
	hover := themeColor(func(k ThemeColors) s.Color { return k.HoverText })
	ui.ToastViewportBase(func(viewport ui.Element) {
		// The layer takes the pointer where it lies, so it has no height
		// but its toasts': no padding above or below, which would cover
		// the top bar with no toast showing.
		viewport.Style(s.Position(s.Absolute), s.Top(top), s.Left(0), s.Right(0), s.Justify(s.Start), s.Align(s.Center),
			s.Padding(0, SpaceXL), s.Gap(SpaceS))
	}, func(p ui.ToastParts) {
		toast := p.Toast
		p.Root.Style(s.Direction(s.Horizontal), s.Gap(SpaceM), s.Padding(8, 8, 8, 16), s.Radius(RadiusCard), s.MaxWidth(ToastWidth), s.Align(s.Center),
			panelFace(), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(line))
		p.Root.Children(func() {
			if toast.Type == "error" {
				Icon("dialog-warning").Style(s.TextColor(s.Palette.Warning))
			}
			ui.Text(toast.Title).Style(textSize(13), s.Grow(1), s.Shrink(1))
			if look, ok := actionLook(toast.ID); ok {
				if look.countdown {
					countdown(look.until)
				}
				if toast.Action != "" {
					// MyGo's action button closes the toast before it runs
					// OnAction: mark the action chosen first, so that the
					// close does not report the toast expired.
					p.ActionButton().OnClick(func() {
						*look.acted = true
						p.Dismiss()
						if toast.OnAction != nil {
							toast.OnAction()
						}
					}).Style(s.Padding(6, 10), s.Radius(RadiusChip), s.TextColor(hover)).Children(func() {
						ui.Text(toast.Action).Style(textSize(13), s.FontWeight(s.Bold), s.SingleLine(true))
					})
				}
			}
			p.CloseButton().Label(closeLabel).Tooltip(closeLabel).Style(s.Padding(6), s.Radius(RadiusChip), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				Icon("window-close").Style(s.TextColor(s.Palette.Text))
			})
		})
	})
}

// actionToastTime is how long an action toast shows when it does not say.
const actionToastTime = 8 * time.Second

// ActionToast is a toast with an action, as Undo after a delete, and an
// optional countdown, as Undo Send's seconds. Exactly one of OnAction and
// OnExpire runs while the window is open. Neither runs when the window
// closes while the toast shows, so finish the pending work on close.
type ActionToast struct {
	// Title says what happened.
	Title string
	// Action labels the button.
	Action string
	// Type is the toast's kind: "error" leads with a warning icon.
	Type string
	// Timeout is how long the toast shows: 8 seconds when 0, until it is
	// closed when negative.
	Timeout time.Duration
	// Countdown shows the seconds left before the button.
	Countdown bool
	// OnAction runs on the UI thread when the user chooses the action.
	OnAction func()
	// OnExpire runs on the UI thread when the toast closes without the
	// action: its time ended, or the user or Context.CloseToast closed it.
	OnExpire func()
}

// actionToastLook is how TopToasts draws a toast ShowActionToast made:
// its action and, with countdown, the seconds left until until.
type actionToastLook struct {
	countdown bool
	until     time.Time
	// acted is set as the user chooses the action, before the toast
	// closes, so that its close does not report it expired.
	acted *bool
}

// actionLooks holds the looks of the action toasts showing, by ID. It
// belongs to the UI thread.
var actionLooks = map[string]actionToastLook{}

// actionLook returns the look of the action toast id.
func actionLook(id string) (actionToastLook, bool) {
	l, ok := actionLooks[id]
	return l, ok
}

// actionToastIDs numbers the action toasts, so that each has an ID of
// its own.
var actionToastIDs int

// ShowActionToast shows t and returns its ID, for Context.CloseToast. Each
// call shows a toast of its own, so one never replaces another and loses
// its OnExpire. Draw the window's toasts with TopToasts.
func ShowActionToast(t ActionToast) string {
	c := ui.Current()
	timeout := t.Timeout
	if timeout == 0 {
		timeout = actionToastTime
	}
	acted := new(bool)
	actionToastIDs++
	id := fmt.Sprintf("frostui-action-toast-%d", actionToastIDs)
	actionLooks[id] = actionToastLook{countdown: t.Countdown && timeout > 0, until: c.Now().Add(timeout), acted: acted}
	return c.AddToast(ui.Toast{
		ID: id, Title: t.Title, Type: t.Type, Timeout: timeout, Action: t.Action,
		OnAction: func() {
			*acted = true
			if t.OnAction != nil {
				t.OnAction()
			}
		},
		OnClose: func() {
			delete(actionLooks, id)
			if !*acted && t.OnExpire != nil {
				t.OnExpire()
			}
		},
	})
}

// countdown shows the whole seconds left until until, rounded up, and
// counts them down. The toast's time stops while the pointer rests on it,
// which the count does not know: it stops at 1 until the toast closes.
func countdown(until time.Time) {
	c := ui.Current()
	// left is the time until until on the window's clock, which a
	// Tester's Advance moves.
	left := func() time.Duration { return until.Sub(c.Now()) }
	secondsLeft := func() int {
		return max(1, int((left()+time.Second-1)/time.Second))
	}
	seconds := ui.NewSignal(secondsLeft())
	var tick func()
	stop := func() {}
	tick = func() {
		seconds.Set(secondsLeft())
		if left() > 0 {
			stop = c.After(left()%time.Second+time.Millisecond, tick)
		}
	}
	tick()
	ui.OnCleanup(func() { stop() })
	ui.Text(func() string { return fmt.Sprintf("%ds", seconds.Get()) }).
		Style(textSize(13), s.TextColor(s.Palette.Text.Alpha(0.75)), s.SingleLine(true)).
		Role(ui.RoleTimer).
		Label(func() string {
			if n := seconds.Get(); n != 1 {
				return fmt.Sprintf("%d seconds left", n)
			}
			return "1 second left"
		})
}
