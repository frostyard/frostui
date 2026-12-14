package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A group's heading is a row of its own, as the list's section header,
// so the highlight of the chosen command never covers it, and the keys
// and the pointer pass over it to the commands.
func TestPaletteHeadingIsNotPartOfTheChosenRow(t *testing.T) {
	ran := ""
	cmd := func(id, title, group string) Command {
		return Command{ID: id, Title: title, Group: group, Run: func() { ran = id }}
	}
	p := &Palette{}
	tt := paletteTester(p, []Command{
		cmd("refresh", "Refresh", "Actions"), cmd("clean", "Clean up", "Actions"), cmd("home", "Go home", "Go to"),
	})
	p.Show()
	tt.Frame()
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleListItem, "Refresh")
	if !ok {
		t.Fatalf("no Refresh row in %q", tt.Texts())
	}
	if !row.Selected {
		t.Fatalf("the first command is not chosen: %+v", row)
	}
	heading := rect(t, tt, "Actions")
	if heading.Y+heading.H > row.Bounds.Y+0.5 {
		t.Errorf("the heading %+v reaches into the chosen row %+v", heading, row.Bounds)
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem && (a.Name == "Actions" || a.Name == "Go to") && a.Selected {
			t.Errorf("a heading is chosen: %+v", a)
		}
	}

	// Down from the last command of a group goes to the first of the
	// next, over its heading; Up at the top stays on the first command.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := p.sel.Peek(); got != [2]string{PaletteCommands, "home"} {
		t.Errorf("two Downs chose %q, want the Go to command", got)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if got := p.sel.Peek(); got != [2]string{PaletteCommands, "refresh"} {
		t.Errorf("Up at the top chose %q, want the first command", got)
	}

	// A click on a heading runs nothing and leaves the palette open.
	if err := tt.Click("Go to"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if ran != "" || !p.open.Peek() {
		t.Errorf("a click on a heading ran %q, open %v", ran, p.open.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	p.RunPending()
	if ran != "refresh" {
		t.Errorf("Enter ran %q, want refresh", ran)
	}
}
