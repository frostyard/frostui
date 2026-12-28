package frostui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// noKeyBoundTwice fails t when two commands of the table bind one key.
func noKeyBoundTwice(t *testing.T, table *CommandTable) {
	t.Helper()
	seen := map[string]string{}
	for _, cmd := range table.Commands() {
		for _, b := range cmd.Bindings {
			k := fmt.Sprint(b.Mods, "+", b.Key)
			if other, ok := seen[k]; ok {
				t.Errorf("%s is bound by %s and %s", b, other, cmd.ID)
			}
			seen[k] = cmd.ID
		}
	}
}

func TestShellTableAddsThePaletteCommandOnce(t *testing.T) {
	var s Shell
	ran := 0
	table := NewCommandTable(Command{ID: "mine", Title: "Mine",
		Bindings: []KeyBinding{{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}}, Run: func() { ran++ }})
	tt := ui.NewTester(func() { s.View(Frame{Table: table, Content: func() { Title("Page") }}) }, 1000, 600)
	tt.Frame()
	noKeyBoundTwice(t, table)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
	if ran != 1 || s.Palette.Showing() {
		t.Errorf("Ctrl Shift P: ran %d, palette %v", ran, s.Palette.Showing())
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Palette.Showing() {
		t.Error("Ctrl K did not open the palette")
	}
}

func TestBindPassesAKeyToTheNextEnabledCommand(t *testing.T) {
	first, second := 0, 0
	key := []KeyBinding{{Mods: ui.Cmd, Key: ui.KeyG}}
	table := NewCommandTable(
		Command{ID: "a", Title: "A", Bindings: key, Enabled: func() (bool, string) { return false, "" }, Run: func() { first++ }},
		Command{ID: "b", Title: "B", Bindings: key, Run: func() { second++ }},
	)
	tt := ui.NewTester(func() { table.Bind(); Title("Page") }, 400, 300)
	tt.Key(ui.Cmd, ui.KeyG)
	if first != 0 || second != 1 {
		t.Errorf("runs = %d, %d, want the enabled command alone", first, second)
	}
}

func TestShellTableOwnsCtrlJ(t *testing.T) {
	var s Shell
	con := NewConsole(16)
	table := NewCommandTable()
	tt := ui.NewTester(func() {
		s.View(Frame{Table: table, ConsoleData: con, Content: func() { Title("Page") }})
	}, 1000, 600)
	tt.Frame()
	noKeyBoundTwice(t, table)
	if _, ok := table.Command(ConsoleCommandID); !ok {
		t.Fatal("the console's command did not join the table")
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	if !s.Console.IsOpen() {
		t.Fatal("one Ctrl J did not open the console")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.HasText("Hide Console") {
		t.Errorf("the palette does not offer to hide the console: %q", tt.Texts())
	}
}

func TestShellTableTakesAnAppsConsoleCommandOnce(t *testing.T) {
	var s Shell
	con := NewConsole(16)
	table := NewCommandTable()
	own := s.ConsoleCommand()
	own.Group, own.Bindings = "App", nil
	f := Frame{Table: table, ConsoleData: con, Commands: func() []Command { return []Command{own} }}
	tt := ui.NewTester(func() { s.View(f) }, 800, 500)
	tt.Frame()
	n := 0
	for _, cmd := range table.merged(f.Commands()) {
		if cmd.ID == ConsoleCommandID {
			n++
			if cmd.Group != "App" {
				t.Errorf("the app's Group was lost: %+v", cmd)
			}
		}
	}
	if n != 1 {
		t.Errorf("the console's command is listed %d times", n)
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	if !s.Console.IsOpen() {
		t.Error("Ctrl J does not work with the app's command")
	}
}

func TestShellLeavesAConsoleCommandTheAppAddedToTheTable(t *testing.T) {
	var s Shell
	table := NewCommandTable()
	own := s.ConsoleCommand()
	own.Group = "Mine"
	table.Add(own)
	tt := ui.NewTester(func() { s.View(Frame{Table: table, ConsoleData: NewConsole(16)}) }, 800, 500)
	tt.Frame()
	if cmd, _ := table.Command(ConsoleCommandID); cmd.Group != "Mine" {
		t.Errorf("the shell replaced the app's command: %+v", cmd)
	}
}

func TestShellLeavesCtrlJToATableCommand(t *testing.T) {
	var s Shell
	ran, enabled := 0, false
	table := NewCommandTable(Command{ID: "mine", Title: "Mine",
		Bindings: []KeyBinding{{Mods: ui.Cmd, Key: ui.KeyJ}},
		Enabled:  func() (bool, string) { return enabled, "" }, Run: func() { ran++ }})
	con := NewConsole(16)
	tt := ui.NewTester(func() {
		s.View(Frame{Table: table, ConsoleData: con, Content: func() { Title("Page") }})
	}, 1000, 600)
	tt.Frame()
	noKeyBoundTwice(t, table)
	// While the command is disabled the table binds nothing, and a binding
	// of the shell's would show here.
	tt.Key(ui.Cmd, ui.KeyJ)
	if ran != 0 || s.Console.IsOpen() {
		t.Fatalf("Ctrl J with the command disabled: ran %d, console %v; the shell must not bind it", ran, s.Console.IsOpen())
	}
	enabled = true
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyJ)
	if ran != 1 || s.Console.IsOpen() {
		t.Errorf("Ctrl J: the app's command ran %d times, console %v", ran, s.Console.IsOpen())
	}
}

func TestShellWithoutATableKeepsCtrlJ(t *testing.T) {
	var s Shell
	con := NewConsole(16)
	tt := ui.NewTester(func() {
		s.View(Frame{ConsoleData: con, Content: func() { Title("Page") }})
	}, 1000, 600)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyJ)
	if !s.Console.IsOpen() {
		t.Error("Ctrl J did not open the console")
	}
}
