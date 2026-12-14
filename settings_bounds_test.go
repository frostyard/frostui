package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The settings dialog keeps its own width, which MyGo's dialog look
// would cap at 560: in the narrower card a text row's 240 field pushed
// its title to a letter a line and ran out of the card.
func TestSettingsDialogTextRowFitsItsCard(t *testing.T) {
	a := newSettingsApp("Light", 0)
	tt := ui.NewTester(func() {
		Adapt()
		Title("Page")
		a.s.Dialog("Preferences", a.pages())
	}, 1000, 680)
	a.s.Show("general")
	tt.Frame()
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Preferences")
	if !ok {
		t.Fatal("no dialog")
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Display name")
	if !ok {
		t.Fatal("no Display name field")
	}
	title := rect(t, tt, "Display name")
	if dlg.Bounds.W < 760 {
		t.Errorf("the dialog is %v wide, want its 760", dlg.Bounds.W)
	}
	if title.W <= 0 || title.H > 2*field.Bounds.H || title.X+title.W > field.Bounds.X {
		t.Errorf("the title %+v is not one line before the field %+v", title, field.Bounds)
	}
	if right := dlg.Bounds.X + dlg.Bounds.W - 28; field.Bounds.X+field.Bounds.W > right {
		t.Errorf("the field %+v runs past the page's padding at %v", field.Bounds, right)
	}
}
