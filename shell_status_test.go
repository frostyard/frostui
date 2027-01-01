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
	if err := tt.Focus("Updates"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if opened != 1 {
		t.Errorf("keyboard activated the status control %d times, want 1", opened)
	}
}

func TestShellStatusButtonsExposeChangingTextAndProgress(t *testing.T) {
	var s Shell
	job := ui.NewSignal("Downloading")
	progress := ui.NewSignal(0.25)
	updates := ui.NewSignal("2 updates")
	tt := ui.NewTester(func() {
		s.View(Frame{
			Status: func() []StatusItem {
				return []StatusItem{
					{Text: job.Get(), Tooltip: "Open job details", Progress: progress.Get(), OnClick: func() {}},
					{Text: updates.Get(), Tooltip: "Available updates", Progress: -1, Menu: func(m *ui.Menu) { m.Item("Show updates") }},
					{Tooltip: "Sync details", Progress: 0.75, OnClick: func() {}},
				}
			},
		})
	}, 1000, 800)
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	read := func(role ui.AccessRole, text, description string) {
		t.Helper()
		if a, ok := tt.AccessByRole(role, text); !ok || !a.Focusable || a.Description != description {
			t.Errorf("want focusable %q with description %q; found %v, focusable %v, description %q", text, description, ok, a.Focusable, a.Description)
		}
	}
	tt.Frame()
	read(ui.RoleButton, "Downloading", "Open job details\n25% complete")
	read(ui.RoleMenuButton, "2 updates", "Available updates")
	read(ui.RoleButton, "Sync details", "75% complete")

	job.Set("Installing")
	progress.Set(0.5)
	updates.Set("1 update")
	tt.Frame()
	read(ui.RoleButton, "Installing", "Open job details\n50% complete")
	read(ui.RoleMenuButton, "1 update", "Available updates")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Downloading"); ok {
		t.Error("old job title is still readable")
	}
	if said := tt.Announcements(); len(said) > 0 {
		t.Errorf("changing the status buttons announced %q", said)
	}
}
