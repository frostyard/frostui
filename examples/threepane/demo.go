package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui"
)

// undoTime is how long a delete can be undone.
const undoTime = 6 * time.Second

// message is one message of the example.
type message struct {
	From, Subject, When, Body string
}

// demo is the example's state, which belongs to the UI thread as frostui's
// models do. What the view shows is in signals: the view runs once and
// follows them.
type demo struct {
	shell    frostui.PaneShell
	table    *frostui.CommandTable
	dialogs  frostui.Dialogs
	console  *frostui.Console
	conn     *ui.Signal[frostui.Connection]
	mailbox  *ui.Signal[string]
	messages *ui.Signal[[]message]
	selected *ui.Signal[int]
	// scroll keeps the message list where it was when the list is made
	// anew.
	scroll *ui.ScrollState
	quit   func()
}

var mailboxes = []frostui.NavItem{
	{ID: "inbox", Title: "Inbox", Icon: "mail-unread"},
	{ID: "archive", Title: "Archive", Icon: "mail-archive"},
	{ID: "trash", Title: "Trash", Icon: "user-trash"},
}

// newDemo returns the example's state. post hands work to the UI thread
// (Window.Update in the program, a frostuitest.Loop in the tests).
func newDemo(post func(func())) *demo {
	con := frostui.NewConsole(2000)
	con.SetNotify(frostui.NewWaker(post, 60*time.Millisecond).Wake)
	d := &demo{console: con, table: frostui.NewCommandTable(), mailbox: ui.NewSignal("inbox"), selected: ui.NewSignal(0),
		scroll: ui.NewScrollState(),
		messages: ui.NewSignalFunc([]message{
			{"Ada Lovelace", "The analytical engine", "9:41", "The engine might compose elaborate pieces of music."},
			{"Grace Hopper", "A nanosecond of wire", "9:12", "Here is what a nanosecond looks like: 11.8 inches."},
			{"Alan Turing", "Can machines think?", "Yesterday", "I propose to consider the question."},
		}, slices.Equal[[]message])}
	d.conn = ui.NewSignalFunc(frostui.Connection{Daemon: "exampled", OnClick: d.toggleConnection, OnRetry: d.connected, OnDetails: d.showDetails}, nil)
	d.shell.Dialogs = &d.dialogs
	d.shell.Console.Title = "Activity"
	d.shell.Console.Subtitle = "what the example's service did"
	d.shell.Console.EmptyNote = "What the service does shows here as it happens."
	d.shell.Console.Offered = 1<<frostui.LevelDebug | 1<<frostui.LevelInfo | 1<<frostui.LevelWarn | 1<<frostui.LevelError
	con.Add(frostui.LevelInfo, "Work", "Inbox synced: 3 new, 12 changed (0.4 s)")
	con.Add(frostui.LevelInfo, "Home", "CardDAV pass: 2 changed")
	con.Add(frostui.LevelWarn, "Lists", "The server is slow to answer")
	return d
}

// setConnection moves the pretend connection to state, for reason.
func (d *demo) setConnection(state frostui.ConnectionState, reason string) {
	d.conn.Update(func(c frostui.Connection) frostui.Connection {
		c.State, c.Reason = state, reason
		return c
	})
}

// connected ends the first try or a reconnect.
func (d *demo) connected() {
	d.setConnection(frostui.Connected, "")
	d.console.Add(frostui.LevelInfo, "app", "Connected to exampled")
}

// toggleConnection drops the pretend connection, or brings it back.
func (d *demo) toggleConnection() {
	if d.conn.Peek().State != frostui.Connected {
		d.connected()
		return
	}
	d.setConnection(frostui.Reconnecting, "The socket closed.")
	d.console.Add(frostui.LevelWarn, "app", "Lost the connection to exampled")
}

func (d *demo) showDetails() {
	d.shell.Info.Show("Connection", func() {
		frostui.Body("A real app shows the service's log here.")
	})
}

// view runs once, when the window is made.
func (d *demo) view() {
	// The delete command is disabled without messages: the table follows
	// the count.
	ui.Watch(func() int { return len(d.messages.Get()) }, func(int, int) { d.table.Add(d.commands()...) })
	d.shell.View(frostui.PaneFrame{
		SidebarPane: "mailboxes",
		Panes:       d.panes,
		Menu:        d.menu,
		Table:       d.table,
		Connection:  d.conn.Get,
		Status: func() []frostui.StatusItem {
			return []frostui.StatusItem{{Text: "Work: Inbox synced 9:41", Progress: -1}}
		},
		StatusEnd: func() []frostui.StatusItem {
			return []frostui.StatusItem{{Text: fmt.Sprintf("%d messages", len(d.messages.Get())), Progress: -1}}
		},
		ConsoleData: d.console,
	})
}

// panes returns the window's three panes.
func (d *demo) panes() []frostui.Pane {
	return []frostui.Pane{
		{ID: "mailboxes", Label: "Mailboxes", Width: 220, Min: 160, Max: 320, Collapsible: true,
			Bar: d.mailboxesBar, Content: d.mailboxesPane},
		{ID: "messages", Label: "Messages", Width: 360, Min: 280, Max: 560,
			Bar: d.messagesBar, Content: d.messagesPane},
		{ID: "reader", Label: "Message", Min: 360,
			Bar: d.readerBar, Content: d.readerPane},
	}
}

func (d *demo) mailboxesBar() {
	frostui.IconButton("mail-send-receive", "Get Mail").OnClick(func() {
		d.console.Add(frostui.LevelInfo, "app", "Asked for new mail")
	})
}

// count is the number of messages, as the bar shows it.
func (d *demo) count() string { return fmt.Sprintf("%d messages", len(d.messages.Get())) }

func (d *demo) messagesBar() {
	ui.Column().Children(func() {
		ui.Text("Inbox").Style(s.FontWeight(s.Bold), s.SingleLine(true))
		frostui.Caption(d.count).Style(s.SingleLine(true))
	})
	ui.Spacer()
	frostui.IconButton("mail-message-new", "New Message")
}

// empty reports whether there is no message.
func (d *demo) empty() bool { return len(d.messages.Get()) == 0 }

func (d *demo) readerBar() {
	frostui.IconButton("edit-delete", "Delete").Disabled(d.empty).OnClick(d.deleteSelected)
	frostui.IconButton("mail-archive", "Archive")
	frostui.IconButton("mail-reply-sender", "Reply")
	frostui.IconButton("mail-reply-all", "Reply All")
	frostui.IconButton("mail-forward", "Forward")
}

// deleteSelected takes the message away and offers to put it back: it is
// gone for good when the toast ends without Undo.
func (d *demo) deleteSelected() {
	msgs := d.messages.Peek()
	if len(msgs) == 0 {
		return
	}
	at := min(d.selected.Peek(), len(msgs)-1)
	gone := msgs[at]
	msgs = slices.Delete(slices.Clone(msgs), at, at+1)
	d.selected.Set(min(at, max(len(msgs)-1, 0)))
	d.messages.Set(msgs)
	frostui.ShowActionToast(frostui.ActionToast{
		Title: "Message deleted", Action: "Undo", Timeout: undoTime, Countdown: true,
		OnAction: func() {
			msgs := d.messages.Peek()
			msgs = slices.Insert(slices.Clone(msgs), min(at, len(msgs)), gone)
			d.messages.Set(msgs)
			d.selected.Set(min(at, len(msgs)-1))
		},
		OnExpire: func() { d.console.Add(frostui.LevelInfo, "app", "Deleted "+gone.Subject) },
	})
}

func (d *demo) menu(m *ui.Menu) {
	m.Item("Command palette").Shortcut(ui.Cmd, ui.KeyK).OnClick(func() {
		d.shell.Palette.Show()
	})
	d.table.MenuItem(m, "about")
	if d.quit != nil {
		m.Separator()
		m.Item("Quit").Shortcut(ui.Cmd, ui.KeyQ).OnClick(func() {
			d.quit()
		})
	}
}

func (d *demo) commands() []frostui.Command {
	return []frostui.Command{
		{ID: "delete", Title: "Delete the message", Group: "Message", Icon: "edit-delete",
			Bindings: []frostui.KeyBinding{{Key: ui.KeyDelete, Scope: frostui.OutsideText}},
			Disabled: len(d.messages.Peek()) == 0, Reason: "no message", Run: func() { d.deleteSelected() }},
		{ID: "sidebar", Title: "Show or hide the mailboxes", Group: "View", Icon: "sidebar-show",
			Run: func() { d.shell.Panes.Toggle("mailboxes") }},
		{ID: "connection", Title: "Drop or restore the connection", Group: "App", Icon: "network-server", Run: d.toggleConnection},
		{ID: "about", Title: "About Three panes", Group: "App", Icon: "help-about", Run: d.showAbout},
	}
}

func (d *demo) showAbout() {
	d.shell.Info.Show("About Three panes", frostui.AboutBody(frostui.About{
		Name: "Three panes", Version: "example", Summary: "The frame without the rail of frostui, with a pretend mail reader.",
		Website: "https://github.com/frostyard/frostui", License: "MIT",
	}))
}

func (d *demo) mailboxesPane() {
	c := ui.Current()
	ui.Sidebar(d.mailbox, func() {
		ui.SidebarSection("Work", nil, func() {
			for _, item := range mailboxes {
				ui.SidebarItem(item.ID, frostui.IconSVG(item.Icon), item.Title).Key(item.ID)
			}
		})
	}).Style(s.Grow(1), s.Padding(frostui.SpaceS, frostui.SpaceS), s.Background(func() s.Color { return frostui.Chrome(c.Theme()) }))
}

// messagesPane lists the messages. The list is made anew when they
// change; its scroll state lives outside, so it keeps its place.
func (d *demo) messagesPane() {
	c := ui.Current()
	ui.Dynamic(func() {
		msgs := d.messages.Get()
		if len(msgs) == 0 {
			frostui.Empty("mail-read", "No messages", "").Style(s.Grow(1))
			return
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(d.scroll).Children(func() {
			for i, m := range msgs {
				face := func() s.Color {
					if d.selected.Get() == i {
						return c.Theme().Accent.Alpha(0.16)
					}
					return s.Transparent
				}
				ui.ButtonBase().Key(m.Subject).Style(s.Direction(s.Vertical), s.Gap(2), s.Padding(frostui.SpaceM, frostui.SpaceL), s.Align(s.Stretch),
					s.Cursor(s.CursorPointer), s.Background(face), s.Hover(s.Background(s.Palette.SurfaceHover))).
					Label(m.From + ": " + m.Subject).
					OnClick(func() { d.selected.Set(i) }).
					Children(func() {
						ui.Row().Style(s.Align(s.Center)).Children(func() {
							frostui.Strong(m.From).Style(s.Grow(1), s.SingleLine(true))
							frostui.Caption(m.When).Style(s.SingleLine(true))
						})
						frostui.Body(m.Subject).Style(s.SingleLine(true))
						frostui.Muted(m.Body).Style(s.SingleLine(true))
					})
				frostui.RowDivider().Key(m.Subject + " divider")
			}
		})
	})
}

func (d *demo) readerPane() {
	ui.Dynamic(func() {
		msgs := d.messages.Get()
		if len(msgs) == 0 {
			frostui.Empty("mail-read", "No message selected", "").Style(s.Grow(1))
			return
		}
		m := msgs[min(d.selected.Get(), len(msgs)-1)]
		ui.Column().Style(s.Grow(1), s.Gap(frostui.SpaceM), s.Padding(frostui.SpaceXL), s.Align(s.Stretch)).Children(func() {
			frostui.Title(m.Subject)
			frostui.Muted(m.From + " · " + m.When)
			frostui.RowDivider()
			frostui.Body(m.Body)
		})
	})
}
