package desktop

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestTrayClickCallbackAndDefaultRoleRaising(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main", CloseToTray: true, Many: true}, {Name: "editor"}}})
	first := openFixture(t, d, "main", "one", nil)
	second := openFixture(t, d, "main", "two", nil)
	editor := openFixture(t, d, "editor", "", nil)
	clicks := 0
	d.options.Tray.Click = func() { clicks++ }
	d.trayClicked()
	if clicks != 1 || len(first.raised)+len(second.raised)+len(editor.raised) != 0 {
		t.Errorf("configured click: callbacks=%d actions=%v/%v/%v, want callback only", clicks, first.raised, second.raised, editor.raised)
	}
	d.options.Tray.Click = nil
	d.trayClicked()
	want := []string{"unminimise", "show", "focus"}
	if !slices.Equal(first.raised, want) || !slices.Equal(second.raised, want) || len(editor.raised) != 0 {
		t.Fatalf("default click: actions=%v/%v/%v, want only close-to-tray roles raised", first.raised, second.raised, editor.raised)
	}
}

type fakeTrayPresentation struct {
	labels []string
	menus  []*application.Menu
}

func (tray *fakeTrayPresentation) SetLabel(label string) { tray.labels = append(tray.labels, label) }
func (tray *fakeTrayPresentation) SetMenu(menu *application.Menu) *application.SystemTray {
	tray.menus = append(tray.menus, menu)
	return nil
}

func TestRefreshTrayPublishesCountAndMenu(t *testing.T) {
	count := 0
	menu := application.NewMenu()
	d := fixtureDesktop(t, Options{Name: "Inbox", Tray: TrayCallbacks{
		Count: func() int { return count },
		Menu:  func() *application.Menu { return menu },
	}})
	tray := new(fakeTrayPresentation)
	d.tray = tray
	d.RefreshTray()
	firstMenu := menu
	menu, count = application.NewMenu(), 3
	d.RefreshTray()
	if !slices.Equal(tray.labels, []string{"Inbox", "Inbox (3)"}) {
		t.Errorf("tray labels = %v, want title alone and title with positive count", tray.labels)
	}
	if !slices.Equal(tray.menus, []*application.Menu{firstMenu, menu}) {
		t.Errorf("tray menus = %v, want the callback's current menu on each refresh", tray.menus)
	}
}

func TestRefreshTrayRegistersEmptyMenuBeforeLatePopulation(t *testing.T) {
	var menu *application.Menu
	d := fixtureDesktop(t, Options{Tray: TrayCallbacks{Menu: func() *application.Menu { return menu }}})
	tray := new(fakeTrayPresentation)
	d.tray = tray
	d.RefreshTray()
	if len(tray.menus) != 1 || tray.menus[0] == nil || tray.menus[0].ItemAt(0) != nil {
		t.Fatalf("startup tray menus = %v, want one registered non-nil empty menu", tray.menus)
	}
	menu = application.NewMenu()
	menu.Add("Inbox")
	d.RefreshTray()
	if len(tray.menus) != 2 || tray.menus[1] != menu {
		t.Fatalf("refreshed tray menus = %v, want the late app menu registered", tray.menus)
	}
}
