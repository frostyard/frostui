//go:build cgo && !gtk3 && !server

package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	notificationService = "org.freedesktop.Notifications"
	notificationPath    = "/org/freedesktop/Notifications"
)

var notificationBodyEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

type notificationBus interface {
	Connected() bool
	Signal(chan<- *dbus.Signal)
	AddMatchSignalContext(context.Context, ...dbus.MatchOption) error
	Close() error
	BusObject() dbus.BusObject
	Object(string, dbus.ObjectPath) dbus.BusObject
}

// notificationRoutes is accessed under the sender's mutex.
type notificationRoutes struct {
	bus    notificationBus
	server string
	active map[uint32]func()
}

func (r *notificationRoutes) setPeer(bus notificationBus, server string) {
	if bus != r.bus || server != r.server {
		clear(r.active)
		r.bus, r.server = bus, server
	}
}

func (r *notificationRoutes) take(connection notificationBus, signal *dbus.Signal) func() {
	if signal.Path != notificationPath || len(signal.Body) != 2 {
		return nil
	}
	id, ok := signal.Body[0].(uint32)
	if !ok {
		return nil
	}
	action, _ := signal.Body[1].(string)
	invoked := signal.Name == notificationService+".ActionInvoked" && action == "default"
	if !invoked && signal.Name != notificationService+".NotificationClosed" {
		return nil
	}
	if connection != r.bus || signal.Sender != r.server {
		return nil
	}
	onClick := r.active[id]
	delete(r.active, id)
	if invoked {
		return onClick
	}
	return nil
}

func connectNotificationBus(ctx context.Context, connect func(...dbus.ConnOption) (*dbus.Conn, error)) (*dbus.Conn, error) {
	return connect(dbus.WithContext(ctx), dbus.WithSignalHandler(dbus.NewSequentialSignalHandler()))
}

func nativeNotifications(d *Desktop) notificationSender {
	return notificationSenderOn(d.lifetime, func(ctx context.Context) (notificationBus, error) {
		return connectNotificationBus(ctx, dbus.ConnectSessionBus)
	})
}

func notificationSenderOn(lifetime context.Context, connect func(context.Context) (notificationBus, error)) notificationSender {
	var mu sync.Mutex
	routes := notificationRoutes{active: make(map[uint32]func())}

	listen := func(connection notificationBus, signals <-chan *dbus.Signal) {
		for signal := range signals {
			mu.Lock()
			onClick := routes.take(connection, signal)
			mu.Unlock()
			if onClick != nil {
				onClick()
			}
		}
	}
	return func(ctx context.Context, identity notificationIdentity, request notificationRequest, onClick func()) error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		mu.Lock()
		defer mu.Unlock()
		if routes.bus == nil || !routes.bus.Connected() {
			connection, err := connect(lifetime)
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
			routes.setPeer(connection, routes.server)
		}

		bus := routes.bus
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
		routes.setPeer(bus, owner)
		var actions []string
		if onClick != nil {
			actions = []string{"default", ""}
		}
		var id uint32
		err = bus.Object(owner, notificationPath).CallWithContext(ctx, notificationService+".Notify", 0,
			identity.name, uint32(0), "", request.Title, notificationBodyEscaper.Replace(request.Body), actions,
			map[string]dbus.Variant{"desktop-entry": dbus.MakeVariant(identity.appID)}, int32(-1)).Store(&id)
		if err != nil {
			return fmt.Errorf("show desktop notification: %w", err)
		}
		if onClick != nil {
			routes.active[id] = onClick
		}
		return nil
	}
}
