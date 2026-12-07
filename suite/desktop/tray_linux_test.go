//go:build cgo && !gtk3 && !server

package desktop

import "testing"

func TestTrayCloseRequiresRegisteredOwningItem(t *testing.T) {
	const item = ":1.20/StatusNotifierItem"
	for _, tt := range []struct {
		name  string
		host  bool
		items []string
		hide  bool
	}{
		{name: "no host", items: []string{item}},
		{name: "no item", host: true},
		{name: "foreign item", host: true, items: []string{":1.200/StatusNotifierItem"}},
		{name: "look-alike item", host: true, items: []string{item + "Extra"}},
		{name: "own item", host: true, items: []string{":1.30/StatusNotifierItem", item}, hide: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main", CloseToTray: true}}})
			main := openFixture(t, d, "main", "", nil)
			d.trayHosted = func() bool {
				return trayItemHosted(func(property string) any {
					switch property {
					case "IsStatusNotifierHostRegistered":
						return tt.host
					case "RegisteredStatusNotifierItems":
						return tt.items
					default:
						t.Fatalf("unexpected watcher property %q", property)
						return nil
					}
				}, func() []string { return []string{":1.20"} })
			}
			quits := 0
			d.quit = func() { quits++ }
			main.Close()
			wantCloses := 1
			if tt.hide {
				wantCloses = 0
			}
			if hidden := len(main.raised) == 1 && main.raised[0] == "hide"; hidden != tt.hide ||
				main.closes != wantCloses || quits != wantCloses {
				t.Fatalf("watcher close: actions=%v closes=%d quits=%d, want hide=%v", main.raised, main.closes, quits, tt.hide)
			}
		})
	}
}
