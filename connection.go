package frostui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// ConnectionState is how an app stands with the daemon it is a client of.
)

type ConnectionState int

const (
	// Connected is a working connection.
	Connected ConnectionState = iota
	// Connecting is the first try, before the app has anything to show:
	// a PaneShell draws the connecting screen over the whole window.
	Connecting
	// Reconnecting is a lost connection the app tries to get back, while
	// it keeps showing what it had.
	Reconnecting
)

// Connection is an app's connection to its daemon, for the status bar's
// first item (ConnectionStatus) and the connecting screen
// (ConnectingScreen).
type Connection struct {
	State ConnectionState
	// Daemon names what the app connects to, as a program's name.
	Daemon string
	// Host is where the daemon runs, "" for this computer.
	Host string
	// Reason says why the last try failed, "" for none.
	Reason string
	// OnClick makes the status item a button.
	OnClick func()
	// OnRetry and OnDetails are the connecting screen's Retry and Details
	// buttons; nil draws none.
	OnRetry, OnDetails func()
}

// place is where the status item says the daemon is.
func (conn Connection) place() string {
	if conn.Host != "" {
		return conn.Host
	}
	return "Local"
}

// summary says what the connection is doing, without the reason.
func (conn Connection) summary() string {
	where := conn.Daemon
	if where == "" {
		where = "the service"
	}
	if conn.Host != "" {
		where += " on " + conn.Host
	}
	switch conn.State {
	case Connecting:
		return "Connecting to " + where + "…"
	case Reconnecting:
		return "Reconnecting to " + where + "…"
	}
	return "Connected to " + where
}

// ConnectionStatus draws the status bar's connection item: a dot with
// "Local" or the host. While reconnecting it takes the warning tone, with
// the reason in its tooltip. PaneFrame.Connection draws it first in the
// status bar.
func ConnectionStatus(conn Connection) ui.Element {
	dot, color := s.Palette.Success, s.Palette.TextMuted
	switch conn.State {
	case Connecting:
		dot = s.Palette.TextMuted
	case Reconnecting:
		dot, color = s.Palette.Warning, s.Palette.Warning
	}
	tooltip := conn.summary()
	if conn.Reason != "" && conn.State != Connected {
		tooltip += " " + conn.Reason
	}
	var row ui.Element
	if conn.OnClick != nil {
		row = ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)))
		row.OnClick(conn.OnClick)
	} else {
		row = ui.Row()
	}
	row.Style(s.Gap(6), s.Padding(2, 4), s.Radius(RadiusChip), s.Align(s.Center)).Label("Connection: " + conn.place()).Tooltip(tooltip)
	return row.Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(dot))
		label := ui.Text(conn.place()).Style(textSize(12), s.SingleLine(true))
		if conn.OnClick == nil || conn.State == Reconnecting {
			label.Style(s.TextColor(color))
		}
	})
}

// ConnectingScreen fills the window while an app has no daemon: what it
// connects to, the reason of the last failure, Retry and Details. It is
// the window's drag region under a hidden title bar, so draw it as the
// whole view; a PaneShell draws it for the Connecting state.
func ConnectingScreen(conn Connection) ui.Element {
	return connectingWindow(conn, nil)
}

// connectingWindow is ConnectingScreen with trailing drawn at the end of
// its title bar's room.
func connectingWindow(conn Connection, trailing func()) ui.Element {
	c := ui.Current()
	tb := c.TitleBar()
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Height(TopBarHeight), titleBarPadding(tb), s.Align(s.Center)).DragWindow().Children(func() {
			ui.Spacer()
			if trailing != nil {
				trailing()
			}
		})
		ui.Column().Style(s.Grow(1), s.Gap(SpaceM), s.Padding(SpaceXL), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Spinner()
			ui.Column().Style(s.Gap(SpaceS), s.Align(s.Center), s.MaxWidth(ToastWidth)).Role(ui.RoleStatus).Children(func() {
				ui.Text(conn.summary()).Style(textSize(18), s.FontWeight(s.Bold), s.TextAlign(s.Center))
				if conn.Reason != "" {
					Muted(conn.Reason).Style(s.Wrap(true), s.TextAlign(s.Center))
				}
			})
			ui.Row().Style(s.Gap(SpaceS), s.Padding(SpaceS, 0, 0, 0)).Children(func() {
				if conn.OnRetry != nil {
					LabeledButton("view-refresh", "Retry", true).OnClick(conn.OnRetry)
				}
				if conn.OnDetails != nil {
					ui.Button("Details").OnClick(conn.OnDetails)
				}
			})
		})
	})
}

// titleBarPadding pads a top bar by SpaceL plus the room the window's
// title bar buttons take at each end, following it.
func titleBarPadding(tb ui.Reader[ui.TitleBar]) s.Attr {
	return s.Dynamic(func() s.Attr {
		b := tb.Get()
		return s.Padding(0, SpaceL+b.Right, 0, SpaceL+b.Left)
	})
}
