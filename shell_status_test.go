package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestShellStatusBarIsReadableWithoutLiveAnnouncements(t *testing.T) {
	var s Shell
	uptime := ui.NewSignal("up 10m")
	free := ui.NewSignal("10 GiB free")
	progress := ui.NewSignal(0.25)
	opened := 0
	tt := ui.NewTester(func() {
		s.View(Frame{
			Status: func() []StatusItem {
				return []StatusItem{{Text: uptime.Get(), Progress: -1}}
			},
			StatusEnd: func() []StatusItem {
				return []StatusItem{
					{Text: free.Get(), Progress: -1},
					{Text: "Installing", Progress: progress.Get()},
					{Text: "Updates", Tooltip: "Open Updates", Progress: -1, OnClick: func() { opened++ }},
				}
			},
		})
	}, 1000, 800)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	if group, ok := tt.AccessByRole(ui.RoleGroup, "Status bar"); !ok || group.Focusable {
		t.Errorf("want a named group outside the tab order (found %v, focusable %v)", ok, group.Focusable)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Error("the footer still has a live status role")
	}
	for _, update := range []struct {
		name string
		set  func()
	}{
		{"uptime", func() { uptime.Set("up 11m") }},
		{"free space", func() { free.Set("9 GiB free") }},
		{"progress", func() { progress.Set(0.5) }},
	} {
		t.Run(update.name, func(t *testing.T) {
			update.set()
			tt.Frame()
			if said := tt.Announcements(); len(said) > 0 {
				t.Errorf("changing the footer announced %q", said)
			}
		})
	}
	for _, name := range []string{"up 11m", "9 GiB free"} {
		if _, ok := tt.AccessByRole(ui.RoleText, name); !ok {
			t.Errorf("updated text %q is not readable", name)
		}
	}
	if bar, ok := tt.AccessByRole(ui.RoleProgress, "Installing"); !ok || bar.Now != 0.5 {
		t.Errorf("updated progress is not readable: found %v, value %v", ok, bar.Now)
	}
	if err := tt.Focus("Open Updates"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if opened != 1 {
		t.Errorf("keyboard activated the status control %d times, want 1", opened)
	}
}
