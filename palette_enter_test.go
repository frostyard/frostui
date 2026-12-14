package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// After typing, Enter runs the first result, the one shown highlighted,
// with no Down first: also when typing leaves the same row first, on the
// commands and on a source shown alone (the Quick Switcher).
func TestPaletteEnterAfterTypingRunsTheFirstResult(t *testing.T) {
	ran := ""
	cmd := func(id, title string) Command {
		return Command{ID: id, Title: title, Group: "Actions", Run: func() { ran = id }}
	}
	var asked []string
	p := &Palette{Sources: []PaletteSource{noteSource([]string{"Garden plan", "Grocery list"}, &asked, &ran)}}
	tt := paletteTester(p, []Command{cmd("refresh", "Refresh"), cmd("rename", "Rename"), cmd("home", "Go home")})
	for _, c := range []struct {
		source, query, want, row string
	}{
		{"", "re", "refresh", "Refresh"},
		{PaletteCommands, "ren", "rename", "Rename"},
		{"notes", "g", "Garden plan", "Garden plan, Vault"},
		{"notes", "gro", "Grocery list", "Grocery list, Vault"},
	} {
		ran = ""
		p.ShowSource(c.source)
		tt.Frame()
		tt.Frame()
		tt.Type(c.query)
		tt.Frame()
		if a, ok := tt.AccessByRole(ui.RoleListItem, c.row); !ok || !a.Selected {
			t.Errorf("on %q, typing %q left the first row %q not highlighted: %+v, %v", c.source, c.query, c.row, a, ok)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		p.RunPending()
		if ran != c.want || p.Showing() {
			t.Errorf("on %q, typing %q then Enter ran %q, open %v; want %q", c.source, c.query, ran, p.Showing(), c.want)
		}
		if p.Showing() {
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
		}
	}
}
