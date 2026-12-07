//go:build cgo && !gtk3 && !server

package desktop

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestNoTrayHostMeansCloseQuits(t *testing.T) {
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
			d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main", CloseToTray: true}, {Name: "editor"}}})
			main := openFixture(t, d, "main", "", nil)
			editor := openFixture(t, d, "editor", "", nil)
			const watcher = "org.kde.StatusNotifierWatcher"
			var host atomic.Bool
			host.Store(tt.host)
			bus := &inertBus{object: func(dest string, path dbus.ObjectPath) dbus.BusObject {
				return inertObject{reply: func(method string, args []any) *dbus.Call {
					if dest == watcher && path == "/StatusNotifierWatcher" && method == "org.freedesktop.DBus.Properties.Get" && len(args) == 2 && args[0] == watcher {
						switch args[1] {
						case "IsStatusNotifierHostRegistered":
							return &dbus.Call{Body: []any{dbus.MakeVariant(host.Load())}}
						case "RegisteredStatusNotifierItems":
							return &dbus.Call{Body: []any{dbus.MakeVariant(tt.items)}}
						}
					}
					return &dbus.Call{Err: errors.New("unexpected watcher property call")}
				}}
			}}
			d.trayHosted = trayProbeOn(d.lifetime, func() (trayBus, error) { return bus, nil })
			if got := d.trayHosted(); got != tt.hide {
				t.Fatalf("native tray probe hosted = %v, want %v", got, tt.hide)
			}
			quits := 0
			d.quit = func() {
				quits++
				main.Close()
				editor.Close()
			}
			main.Close()
			var wantActions []string
			if tt.hide {
				wantActions = []string{"hide"}
				if _, live := d.WindowContext(main); !live || main.closes != 0 || quits != 0 || !slices.Equal(main.raised, wantActions) {
					t.Fatalf("hosted close: live=%v actions=%v closes=%d quits=%d", live, main.raised, main.closes, quits)
				}
				host.Store(false)
				main.Close()
			}
			if _, live := d.WindowContext(editor); live || main.closes != 1 || editor.closes != 1 || quits != 1 || !slices.Equal(main.raised, wantActions) {
				t.Fatalf("unhosted close: editor live=%v actions=%v closes=%d quits=%d", live, main.raised, main.closes, quits)
			}
		})
	}
}
