//go:build cgo && !gtk3 && !server

package desktop

import (
	"context"
	"errors"
	"fmt"
	"html"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	notificationService = "org.freedesktop.Notifications"
	notificationPath    = "/org/freedesktop/Notifications"
)

func nativeNotifications(d *Desktop) notificationSender {
	var mu sync.Mutex
	var bus *dbus.Conn
	var server string
	active := make(map[uint32]func())

	listen := func(connection *dbus.Conn, signals <-chan *dbus.Signal) {
		for signal := range signals {
			if signal.Path != notificationPath || len(signal.Body) != 2 {
				continue
			}
			id, ok := signal.Body[0].(uint32)
			if !ok {
				continue
			}
			action, _ := signal.Body[1].(string)
			invoked := signal.Name == notificationService+".ActionInvoked" && action == "default"
			if !invoked && signal.Name != notificationService+".NotificationClosed" {
				continue
			}
			mu.Lock()
			onClick := active[id]
			trusted := connection == bus && signal.Sender == server
			if trusted {
				delete(active, id)
			}
			mu.Unlock()
			if onClick != nil && trusted && invoked {
				onClick()
			}
		}
	}
	return func(ctx context.Context, identity notificationIdentity, request notificationRequest, onClick func()) error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		mu.Lock()
		defer mu.Unlock()
		if bus == nil || !bus.Connected() {
			connection, err := dbus.ConnectSessionBus(dbus.WithContext(d.lifetime))
			if err != nil {
				return fmt.Errorf("connect to notification bus: %w", err)
			}
			if onClick != nil {
				signals := make(chan *dbus.Signal, 16)
				connection.Signal(signals)
				err := connection.AddMatchSignalContext(ctx,
					dbus.WithMatchSender(notificationService),
					dbus.WithMatchObjectPath(notificationPath),
					dbus.WithMatchInterface(notificationService))
				if err != nil {
					return fmt.Errorf("subscribe to notifications: %w", errors.Join(err, connection.Close()))
				}
				go listen(connection, signals)
			}
			bus = connection
			clear(active)
		}

		var owner string
		err := bus.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.GetNameOwner", 0, notificationService).Store(&owner)
		if err != nil {
			var failure dbus.Error
			if !errors.As(err, &failure) || failure.Name != "org.freedesktop.DBus.Error.NameHasNoOwner" {
				return fmt.Errorf("locate notification service: %w", err)
			}
			// Allow a bus-activated notification server to start on the first request.
			var startResult uint32
			if err := bus.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.StartServiceByName", 0, notificationService, uint32(0)).Store(&startResult); err != nil {
				return fmt.Errorf("start notification service: %w", err)
			}
			if err := bus.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.GetNameOwner", 0, notificationService).Store(&owner); err != nil {
				return fmt.Errorf("locate notification service: %w", err)
			}
		}
		if owner != server {
			clear(active)
			server = owner
		}
		var actions []string
		if onClick != nil {
			actions = []string{"default", ""}
		}
		var id uint32
		err = bus.Object(owner, notificationPath).CallWithContext(ctx, notificationService+".Notify", 0,
			identity.name, uint32(0), "", request.Title, html.EscapeString(request.Body), actions,
			map[string]dbus.Variant{"desktop-entry": dbus.MakeVariant(identity.appID)}, int32(-1)).Store(&id)
		if err != nil {
			return fmt.Errorf("show desktop notification: %w", err)
		}
		if onClick != nil {
			active[id] = onClick
		}
		return nil
	}
}
