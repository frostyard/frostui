package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestShellConsoleCommandShowsAndHides pins the command center's console
// command: its title follows the console's state and the pane's title, it
// keeps the console command's ID and group, and its Run flips the console.
func TestShellConsoleCommandShowsAndHides(t *testing.T) {
	var s Shell
	cmd := s.ConsoleCommand()
	if cmd.ID != ConsoleCommandID || cmd.Title != "Show Console" || cmd.Group != "View" || cmd.Icon != "utilities-terminal" {
		t.Fatalf("closed: %+v", cmd)
	}
	cmd.Run()
	if !s.Console.IsOpen() {
		t.Fatal("Run did not open the console")
	}
	cmd = s.ConsoleCommand()
	if cmd.Title != "Hide Console" {
		t.Errorf("open: title %q", cmd.Title)
	}
	cmd.Run()
	if s.Console.IsOpen() {
		t.Error("Run did not close the console")
	}
	s.Console.Title = "Activity"
	if got := s.ConsoleCommand().Title; got != "Show Activity" {
		t.Errorf("titled, closed: %q", got)
	}
	s.Console.SetOpen(true)
	if got := s.ConsoleCommand().Title; got != "Hide Activity" {
		t.Errorf("titled, open: %q", got)
	}
}

// shellConsoleTester draws a Shell with a console, and a main menu when
// menu is set.
func shellConsoleTester(s *Shell, menu bool) *ui.Tester {
	return ui.NewTester(func() {
		f := Frame{ConsoleData: NewConsole(16), Content: func() {}}
		if menu {
			f.Menu = func(m *ui.Menu) { m.Item("About") }
		}
		s.View(f)
	}, 1280, 800)
}

// TestShellConsoleControlsFlipTheConsole pins that the top bar's console
// button, the status bar's console item and Ctrl J each open and close
// the console of the command center.
func TestShellConsoleControlsFlipTheConsole(t *testing.T) {
	for _, button := range []struct{ name, description string }{
		{"Console (Ctrl J)", ""},
		{"Console", "Show or hide the console (Ctrl J)"},
	} {
		name := button.name
		var s Shell
		tt := shellConsoleTester(&s, false)
		if a, ok := tt.AccessByRole(ui.RoleButton, name); !ok || a.Description != button.description {
			t.Fatalf("want button %q with description %q; found %v, description %q", name, button.description, ok, a.Description)
		}
		for _, want := range []bool{true, false, true} {
			if err := tt.Click(name); err != nil {
				t.Fatalf("%q: %v", name, err)
			}
			if s.Console.IsOpen() != want {
				t.Fatalf("%q: console open %v, want %v", name, s.Console.IsOpen(), want)
			}
		}
	}
	var s Shell
	tt := shellConsoleTester(&s, false)
	for _, want := range []bool{true, false} {
		tt.Key(ui.Cmd, ui.KeyJ)
		if s.Console.IsOpen() != want {
			t.Fatalf("Ctrl J: console open %v, want %v", s.Console.IsOpen(), want)
		}
	}
}

// TestShellMainMenuShowsOnlyWithAMenu checks that Frame.Menu supplies a
// working button named "Main menu" without a description repeating its name.
func TestShellMainMenuShowsOnlyWithAMenu(t *testing.T) {
	var s Shell
	const name = "Main menu"
	tt := shellConsoleTester(&s, false)
	t.Cleanup(tt.Close)
	if _, ok := tt.Find(name); ok {
		t.Error("a main menu shows with no Frame.Menu")
	}
	if _, ok := tt.AccessNamed(name); ok {
		t.Error("a main menu is exposed with no Frame.Menu")
	}
	var m Shell
	tt = shellConsoleTester(&m, true)
	t.Cleanup(tt.Close)
	a, ok := tt.AccessByRole(ui.RoleMenuButton, name)
	if !ok || a.Description != "" {
		t.Fatalf("want menu button %q with no description; found %v, description %q", name, ok, a.Description)
	}
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); len(got) != 1 || got[0] != "About" {
		t.Errorf("the main menu shows %v", got)
	}
}
