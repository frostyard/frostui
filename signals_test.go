package frostui

import (
	"context"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui/frostuitest"
)

// noSignalWarnings fails when the views the Tester built read a signal
// outside any binding, or wrote one while a body, memo or effect ran:
// the places MyGo logs a "mygo:" warning for.
func noSignalWarnings(t *testing.T, name string, tt *ui.Tester) {
	t.Helper()
	if got := slices.Compact(slices.Sorted(slices.Values(tt.Untracked()))); len(got) > 0 {
		t.Errorf("%s reads signals outside a binding at %q", name, got)
	}
	if got := slices.Compact(slices.Sorted(slices.Values(tt.OwnedWrites()))); len(got) > 0 {
		t.Errorf("%s writes signals while a view runs at %q", name, got)
	}
}

// Building and using the kit's views makes MyGo log no signal warning:
// the kit reads signals only in bindings and writes them only in
// handlers, or on signals that opt in (OwnedWrite).
func TestKitViewsLogNoSignalWarnings(t *testing.T) {
	con := NewConsole(16)
	con.Add(LevelInfo, "Work", "Inbox synced")

	t.Run("pane shell", func(t *testing.T) {
		var s PaneShell
		tt := ui.NewTester(func() { s.View(segmentedFrame(con)) }, 1200, 700)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyJ)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		tt.Resize(700, 600)
		tt.Frame()
		noSignalWarnings(t, "PaneShell", tt)
	})

	t.Run("shell", func(t *testing.T) {
		var s Shell
		s.Select("a")
		tt := ui.NewTester(func() {
			s.View(Frame{
				Nav: func() []NavSection {
					return []NavSection{{Title: "System", Items: []NavItem{{ID: "a", Title: "Overview", Icon: "view-grid"}, {ID: "b", Title: "Updates", Icon: "no-such-icon"}}}}
				},
				Content:     func() { Title("Overview") },
				Status:      func() []StatusItem { return []StatusItem{{Text: "Ready", Progress: -1}} },
				ConsoleData: con,
			})
		}, 1200, 700)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyJ)
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		noSignalWarnings(t, "Shell", tt)
	})

	t.Run("job card and components", func(t *testing.T) {
		sp := frostuitest.NewLoop()
		q := NewJobs(sp.Post, nil)
		started, release := make(chan struct{}), make(chan struct{})
		q.Enqueue(&Job{Title: "Updating Firefox", Run: func(ctx context.Context, _ *Progress) error {
			close(started)
			<-release
			return nil
		}})
		<-started
		defer func() { close(release); sp.RunUntil(t, func() bool { return !q.Busy() }) }()
		var diff DiffView
		diff.SetPatch("--- a/x.go\n+++ b/x.go\n@@ -1 +1 @@\n-a\n+b\n")
		tt := ui.NewTester(func() {
			JobCard(q)
			KeyValues([]KeyValue{{Key: "ID", Value: "org.example.App", Mono: true}})
			Icon("no-such-icon")
			diff.View()
		}, 800, 600)
		tt.Frame()
		noSignalWarnings(t, "JobCard, KeyValues, Icon and DiffView", tt)
	})
}
