//go:build cgo && !gtk3 && !server

package desktop

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

type trayBus interface {
	Object(string, dbus.ObjectPath) dbus.BusObject
	Names() []string
}

func nativeTrayProbe(lifetime context.Context) func() bool {
	return trayProbeOn(lifetime, func() (trayBus, error) { return dbus.SessionBus() })
}

func trayProbeOn(lifetime context.Context, connect func() (trayBus, error)) func() bool {
	type query struct {
		done   chan struct{}
		hosted bool
	}
	var mu sync.Mutex
	var pending *query
	return func() bool {
		ctx, cancel := context.WithTimeout(lifetime, 500*time.Millisecond)
		defer cancel()
		mu.Lock()
		if pending == nil {
			probe := &query{done: make(chan struct{})}
			pending = probe
			// The deadline also covers session-bus connection; a stalled
			// connection leaves at most this one probe in flight.
			go func() {
				probe.hosted = hostedTray(ctx, connect)
				mu.Lock()
				pending = nil
				close(probe.done)
				mu.Unlock()
			}()
		}
		probe := pending
		mu.Unlock()
		select {
		case <-probe.done:
			return probe.hosted
		case <-ctx.Done():
			return false
		}
	}
}

func hostedTray(ctx context.Context, connect func() (trayBus, error)) bool {
	bus, err := connect()
	if err != nil {
		return false
	}
	const watcher = "org.kde.StatusNotifierWatcher"
	object := bus.Object(watcher, "/StatusNotifierWatcher")
	return trayItemHosted(func(name string) any {
		var value dbus.Variant
		if err := object.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, watcher, name).Store(&value); err != nil {
			return nil
		}
		return value.Value()
	}, bus.Names)
}

func trayItemHosted(get func(string) any, names func() []string) bool {
	if registered, _ := get("IsStatusNotifierHostRegistered").(bool); !registered {
		return false
	}
	items, _ := get("RegisteredStatusNotifierItems").([]string)
	// Wails registers by path, so the watcher records the sender's bus name
	// followed by the path. Don't hide a window for somebody else's icon.
	for _, name := range names() {
		if slices.Contains(items, name+"/StatusNotifierItem") {
			return true
		}
	}
	return false
}
