package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui"
)

// fetchFunc syncs one folder of an account and returns how many messages
// came: the program waits, the tests block or fail on purpose. It runs on
// the job's goroutine.
type fetchFunc func(ctx context.Context, p *frostui.Progress, account, folder string) (int, error)

// account is one mail account of the example.
type account struct {
	Name, Server string
	Folders      []string
	Messages     int
	Synced       time.Time
}

// demo is the example's state. It belongs to the UI thread, as frostui's
// models do; the jobs' goroutines only call fetch and Progress.
type demo struct {
	shell    frostui.Shell
	dialogs  frostui.Dialogs
	console  *frostui.Console
	jobs     *frostui.Jobs
	accounts []*account
	// lastRun is the last batch of jobs, kept after the queue went idle,
	// so the pipeline shows how it ended.
	lastRun []*frostui.Job

	// The settings: switches hold signals, which a SwitchRow edits.
	openConsoleOnError, stopOnFailure *ui.Signal[bool]
	// closeToTray is the example's close-to-tray setting, off until the
	// user turns it on (frostui.Tray.CloseToTray).
	closeToTray *ui.Signal[bool]
	// rev changes when the accounts or the last run change: the pages
	// read it, with the jobs' Rev, to show them anew.
	rev *ui.Signal[uint64]

	fetch fetchFunc
	quit  func()
	// tray is the tray icon, nil where the platform has none.
	tray trayStatus
}

// trayStatus is what the example sets on its tray icon: a *frostui.Tray in
// the program, a recorder in the tests.
type trayStatus interface {
	SetStatus(line string)
	SetDot(on bool)
}

// pages are the rail's pages, in order, with the Alt+number that opens
// each.
var pages = []frostui.NavItem{
	{ID: "overview", Title: "Overview", Icon: "view-grid", Shortcut: "Alt+1"},
	{ID: "accounts", Title: "Accounts", Icon: "network-server", Shortcut: "Alt+2"},
	{ID: "settings", Title: "Settings", Icon: "preferences-system", Shortcut: "Alt+3"},
}

var pageKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3}

// newDemo returns the example's state. post hands work to the UI thread
// (Window.Update in the program, a frostuitest.Loop in the tests).
func newDemo(post func(func()), fetch fetchFunc) *demo {
	con := frostui.NewConsole(4000)
	con.SetNotify(frostui.NewWaker(post, 60*time.Millisecond).Wake)
	d := &demo{console: con, jobs: frostui.NewJobs(post, con), fetch: fetch,
		openConsoleOnError: ui.NewSignal(true), stopOnFailure: ui.NewSignal(false), closeToTray: ui.NewSignal(false),
		rev: ui.NewSignal[uint64](0)}
	d.shell.Brand = frostui.Brand{Name: "Command center", Tagline: "A frostui example", Logo: ui.MustParseSVG([]byte(logoSVG))}
	d.shell.Select("overview")
	d.shell.Dialogs = &d.dialogs
	d.shell.Console.Subtitle = "every job the example runs, as it runs"
	d.jobs.OnIdle = func(batch []*frostui.Job) {
		d.lastRun = batch
		d.changed()
		for _, j := range batch {
			if j.State == frostui.JobFailed && d.openConsoleOnError.Peek() {
				d.shell.Console.SetOpen(true)
			}
		}
	}
	d.accounts = []*account{
		{Name: "Personal", Server: "imaps://mail.example.org", Folders: []string{"Inbox", "Sent", "Archive"}},
		{Name: "Work", Server: "imaps://imap.example.com", Folders: []string{"Inbox", "Spam"}},
		{Name: "Lists", Server: "imaps://lists.example.net", Folders: []string{"Inbox"}},
	}
	con.Add(frostui.LevelInfo, "app", "Command center started")
	return d
}

// changed tells the pages that the accounts or the last run changed.
func (d *demo) changed() { d.rev.Set(d.rev.Peek() + 1) }

// version is what the pages show anew on: the accounts, the last run
// and the jobs. Reading it tracks all three.
func (d *demo) version() [2]uint64 { return [2]uint64{d.rev.Get(), d.jobs.Rev()} }

// sync queues one job per folder of each account, after the jobs that
// already wait.
func (d *demo) sync(accts ...*account) {
	for _, a := range accts {
		for _, folder := range a.Folders {
			if d.jobs.Pending(a.Name, folder) {
				continue
			}
			var got int
			d.jobs.Enqueue(&frostui.Job{
				Title: fmt.Sprintf("Syncing %s · %s", a.Name, folder), Source: a.Name, Key: folder,
				Run: func(ctx context.Context, p *frostui.Progress) error {
					p.Log(frostui.LevelCommand, "fetch %s/%s", a.Server, folder)
					n, err := d.fetch(ctx, p, a.Name, folder)
					got = n
					return err
				},
				Done: func(err error) {
					switch {
					case err == nil:
						a.Messages += got
						a.Synced = time.Now()
					case d.stopOnFailure.Peek() && !errors.Is(err, context.Canceled):
						d.jobs.CancelAll()
					}
					d.changed()
				},
			})
		}
	}
}

// job is the newest job of an account's folder: queued, running, or in
// the last run.
func (d *demo) job(a *account, folder string) *frostui.Job {
	if j := d.jobs.Find(a.Name, folder); j != nil {
		return j
	}
	for i := len(d.lastRun) - 1; i >= 0; i-- {
		if j := d.lastRun[i]; j.Source == a.Name && j.Key == folder {
			return j
		}
	}
	return nil
}

// view is the window's content. It runs once: what changes reads
// signals in funcs the shell calls, and the pages show anew on version.
func (d *demo) view() {
	for i, key := range pageKeys {
		id := pages[i].ID
		ui.Shortcut(ui.Alt, key, func() { d.shell.Select(id) })
	}
	ui.Shortcut(ui.Cmd, ui.KeyR, func() { d.sync(d.accounts...) })
	ui.Watch(d.trayState, func(st, _ trayState) { d.applyTray(st) })
	frostui.TopToasts("Close")
	d.shell.View(frostui.Frame{
		Nav:        func() []frostui.NavSection { return []frostui.NavSection{{Title: "Mail", Items: d.nav()}} },
		Actions:    d.actions,
		Menu:       d.menu,
		RailFooter: func() { frostui.JobCard(d.jobs) },
		Content: func() {
			ui.DynamicOn(d.shell.Selected, func(page string) {
				ui.Dynamic(func() {
					d.version()
					switch page {
					case "accounts":
						d.accountsPage()
					case "settings":
						d.settingsPage()
					default:
						d.overviewPage()
					}
				})
			})
		},
		Commands: d.commands,
		Status:   d.status,
		StatusEnd: func() []frostui.StatusItem {
			return []frostui.StatusItem{{Icon: "help-about", Text: "frostui example", Progress: -1}}
		},
		ConsoleData: d.console,
	})
}

func (d *demo) nav() []frostui.NavItem {
	d.version()
	items := append([]frostui.NavItem(nil), pages...)
	never := 0
	for _, a := range d.accounts {
		if a.Synced.IsZero() {
			never++
		}
	}
	if never > 0 {
		items[1].Badge, items[1].BadgeTone = fmt.Sprint(never), frostui.Accent
	}
	return items
}

// trayItems are the app's entries of the tray menu, between Open and Quit.
func (d *demo) trayItems() []frostui.TrayItem {
	return []frostui.TrayItem{{ID: "sync", Label: "Sync all accounts", Click: func() { d.sync(d.accounts...) }}}
}

// trayState is what the tray icon shows: the status bar's text, and a
// dot while the last sync has failures.
type trayState struct {
	line string
	dot  bool
}

func (d *demo) trayState() trayState {
	d.version()
	return trayState{line: d.status()[0].Text, dot: d.failed() > 0 && !d.jobs.Busy()}
}

// applyTray gives the tray icon st. The view watches trayState; main
// calls it once the icon exists.
func (d *demo) applyTray(st trayState) {
	if d.tray == nil {
		return
	}
	d.tray.SetStatus(st.line)
	d.tray.SetDot(st.dot)
}

// failed counts the folders that failed in the last run.
func (d *demo) failed() int {
	n := 0
	for _, j := range d.lastRun {
		if j.State == frostui.JobFailed {
			n++
		}
	}
	return n
}

func (d *demo) actions() {
	frostui.IconButton("view-refresh", "Sync all (Ctrl R)").Disabled(d.jobs.Busy).OnClick(func() {
		d.sync(d.accounts...)
	})
}

func (d *demo) menu(m *ui.Menu) {
	m.Item("Command palette").Shortcut(ui.Cmd, ui.KeyK).OnClick(func() {
		d.shell.Palette.Show()
	})
	m.Item("Keyboard shortcuts").OnClick(func() {
		d.showShortcuts()
	})
	m.Item("About Command center").OnClick(func() {
		d.showAbout()
	})
	if d.quit != nil {
		m.Separator()
		m.Item("Quit").Shortcut(ui.Cmd, ui.KeyQ).OnClick(func() {
			d.quit()
		})
	}
}

func (d *demo) commands() []frostui.Command {
	busy := d.jobs.Busy()
	cmds := []frostui.Command{
		{ID: "sync", Title: "Sync all accounts", Group: "Actions", Icon: "view-refresh", Keys: []string{"Ctrl", "R"},
			Disabled: busy, Reason: "a sync runs", Run: func() { d.sync(d.accounts...) }},
		{ID: "stop", Title: "Stop the sync", Group: "Actions", Icon: "process-stop", Hint: "cancel",
			Disabled: !d.jobs.CanStop(), Reason: "nothing runs", Run: d.jobs.CancelAll},
		{ID: "clear", Title: "Clear the console", Group: "Actions", Icon: "edit-clear-all", Run: d.askClear},
	}
	for i, p := range pages {
		id := p.ID
		cmds = append(cmds, frostui.Command{ID: "go-" + id, Title: "Go to " + p.Title, Group: "Go to", Icon: p.Icon,
			Keys: []string{"Alt", fmt.Sprint(i + 1)}, Run: func() { d.shell.Select(id) }})
	}
	return append(cmds,
		frostui.Command{ID: "keys", Title: "Keyboard shortcuts", Group: "Help", Icon: "input-keyboard", Run: d.showShortcuts},
		frostui.Command{ID: "about", Title: "About Command center", Group: "Help", Icon: "help-about", Run: d.showAbout},
	)
}

func (d *demo) askClear() {
	d.dialogs.Ask(frostui.Confirm{
		Title: "Clear the console?", Body: "Every line goes; the jobs keep their results.",
		Action: "Clear", Destructive: true, OnConfirm: d.console.Clear,
	})
}

func (d *demo) showShortcuts() {
	entries := []frostui.ShortcutEntry{
		{Group: "General", Title: "Command palette", Keys: []string{"Ctrl", "K"}},
		{Group: "General", Title: "Console", Keys: []string{"Ctrl", "J"}},
		{Group: "General", Title: "Sync all", Keys: []string{"Ctrl", "R"}},
	}
	for i, p := range pages {
		entries = append(entries, frostui.ShortcutEntry{Group: "Go to", Title: p.Title, Keys: []string{"Alt", fmt.Sprint(i + 1)}})
	}
	d.shell.Info.Show("Keyboard shortcuts", frostui.ShortcutsBody(entries))
}

func (d *demo) showAbout() {
	d.shell.Info.Show("About Command center", frostui.AboutBody(frostui.About{
		Name: "Command center", Version: "example", Summary: "The command-center shell of frostui, with a pretend mail sync.",
		Logo: "commandcenter", Website: "https://github.com/frostyard/frostui", License: "MIT",
	}))
}

func (d *demo) status() []frostui.StatusItem {
	if cur := d.jobs.Current(); cur != nil {
		done, total := d.jobs.Batch()
		return []frostui.StatusItem{{Icon: "network-transmit-receive", Text: fmt.Sprintf("Syncing %d of %d", done+1, total),
			Tone: frostui.Accent, Tooltip: cur.Title, Progress: d.jobs.BatchFraction()}}
	}
	text := "Idle"
	if s := frostui.RunSummary(d.lastRun); s != "" {
		text = "Last sync: " + s
	}
	return []frostui.StatusItem{{Icon: "network-transmit-receive", Text: text, Progress: -1}}
}

func (d *demo) overviewPage() {
	messages, synced := 0, 0
	for _, a := range d.accounts {
		messages += a.Messages
		if !a.Synced.IsZero() {
			synced++
		}
	}
	warnings, errs := d.console.Counts()
	frostui.PageHeader("Overview", fmt.Sprintf("%d accounts · %d messages", len(d.accounts), messages), func() {
		frostui.LabeledButton("view-refresh", "Sync all", true).Disabled(d.jobs.Busy()).OnClick(func() {
			d.sync(d.accounts...)
		})
	})
	failed := d.failed()
	if failed > 0 && !d.jobs.Busy() {
		frostui.Banner(frostui.Warning, "dialog-warning",
			fmt.Sprintf("%d folders failed to sync. The console has the error.", failed), "Open the console",
			func() { d.shell.Console.SetOpen(true) }, nil)
	}
	frostui.Figures([]frostui.Figure{
		{Label: "Accounts", Value: fmt.Sprint(len(d.accounts)), Note: fmt.Sprintf("%d synced", synced), Tone: frostui.Success,
			OnClick: func() { d.shell.Select("accounts") }},
		{Label: "Messages", Value: fmt.Sprint(messages)},
		{Label: "Jobs run", Value: fmt.Sprint(len(d.jobs.History()))},
		{Label: "Problems", Value: fmt.Sprint(warnings + errs), Note: "in the console", Tone: frostui.Warning,
			OnClick: func() { d.shell.Console.SetOpen(true) }},
	})
	frostui.Card().Children(func() {
		sub := "Not run yet"
		if cur := d.jobs.Current(); cur != nil {
			done, total := d.jobs.Batch()
			sub = fmt.Sprintf("Job %d of %d", done+1, total)
		} else if s := frostui.RunSummary(d.lastRun); s != "" {
			sub = s
		}
		frostui.CardHeader("Sync run", sub, nil)
		var stages []frostui.Stage
		for _, a := range d.accounts {
			st := frostui.Stage{Title: a.Name, Icon: "mail-unread"}
			for _, folder := range a.Folders {
				step := frostui.Step{Title: folder}
				if j := d.job(a, folder); j != nil {
					step.State = frostui.StateOf(j)
					if j.State.Ended() {
						step.Note = frostui.Duration(j.Ended.Sub(j.Started))
					}
				}
				st.Steps = append(st.Steps, step)
			}
			stages = append(stages, st)
		}
		frostui.Pipeline(stages).Label("Sync run")
	})
}

func (d *demo) accountsPage() {
	frostui.PageHeader("Accounts", "Each folder syncs as a job of its own", nil)
	frostui.Card().Children(func() {
		for i, a := range d.accounts {
			if i > 0 {
				frostui.RowDivider()
			}
			d.accountRow(a)
		}
	})
}

func (d *demo) accountRow(a *account) {
	pending, failed := false, ""
	for _, folder := range a.Folders {
		if j := d.job(a, folder); j != nil {
			pending = pending || !j.State.Ended()
			if j.State == frostui.JobFailed {
				failed = j.Err.Error()
			}
		}
	}
	frostui.CommandRow(frostui.CommandItem{
		Icon: "network-server", Title: a.Name, Command: a.Server,
		Status: func() {
			s := frostui.RowStatus{Label: "Sync " + a.Name}
			switch {
			case pending:
				s.State, s.Text = frostui.StepRunning, "Syncing"
			case failed != "":
				s.State, s.Text, s.Tooltip = frostui.StepFailed, "Failed", failed
			case !a.Synced.IsZero():
				s.State, s.Text, s.Tooltip = frostui.StepDone, "Synced", "at "+a.Synced.Format("15:04")
			default:
				s.State, s.Text = frostui.StepReady, "Never synced"
			}
			frostui.JobStatus(s)
		},
		Action: func() {
			ui.Button("Sync").Label("Sync " + a.Name).Disabled(pending).OnClick(func() {
				d.sync(a)
			})
		},
	})
}

func (d *demo) settingsPage() {
	frostui.PageHeader("Settings", "Kept for this session only", nil)
	frostui.Card().Children(func() {
		frostui.SwitchRow("Open the console on a failure", "", d.openConsoleOnError)
		frostui.RowDivider()
		frostui.SwitchRow("Stop at the first failure", "Drop the folders that wait when one fails", d.stopOnFailure)
		frostui.RowDivider()
		frostui.SwitchRow("Close to the tray", "Off: closing the window quits. On: it hides while a panel shows the tray icon", d.closeToTray)
	})
}
