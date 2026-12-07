//go:build cgo && !gtk3 && !server

package desktop

import (
	"net"
	"reflect"
	"slices"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestNotificationClickPrecedesCloseWithFullBuffer(t *testing.T) {
	local, peer := net.Pipe()
	defer peer.Close()
	bus, err := connectNotificationBus(t.Context(), func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
		return dbus.NewConn(local, opts...)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	handler := dbus.NewSequentialSignalHandler()
	// Identify the configured policy without relying on the default handler
	// to lose a scheduling race or sending signals on a real bus.
	field := reflect.ValueOf(bus).Elem().FieldByName("signalHandler")
	if !field.IsValid() || field.IsNil() || field.Elem().Type() != reflect.TypeOf(handler) {
		t.Fatal("notification connection did not install the sequential signal handler")
	}

	signals := make(chan *dbus.Signal, 1)
	handler.(dbus.SignalRegistrar).AddSignal(signals)
	defer handler.(dbus.Terminator).Terminate()
	signals <- &dbus.Signal{}
	const server = ":1.20"
	var clicked bool
	routes := notificationRoutes{bus: bus, server: server, active: map[uint32]func(){7: func() { clicked = true }}}
	for _, event := range []struct {
		member string
		value  any
	}{{"ActionInvoked", "default"}, {"NotificationClosed", uint32(2)}} {
		handler.DeliverSignal(notificationService, event.member, &dbus.Signal{
			Path: notificationPath, Sender: server, Name: notificationService + "." + event.member,
			Body: []any{uint32(7), event.value},
		})
	}
	for range 3 {
		if action := routes.take(bus, <-signals); action != nil {
			action()
		}
	}
	if !clicked || len(routes.active) != 0 {
		t.Fatalf("click then close: callback=%v active=%d, want click delivered and ID retired", clicked, len(routes.active))
	}
}

func TestNotificationRoutesSelectCurrentPeerAndNativeID(t *testing.T) {
	const server = ":1.20"
	bus, other := new(dbus.Conn), new(dbus.Conn)
	var clicked []uint32
	routes := notificationRoutes{active: make(map[uint32]func())}
	routes.setPeer(bus, server)
	for _, id := range []uint32{1, 2} {
		routes.active[id] = func() { clicked = append(clicked, id) }
	}
	click := func(connection *dbus.Conn, sender string, id uint32) {
		if action := routes.take(connection, &dbus.Signal{
			Path: notificationPath, Sender: sender, Name: notificationService + ".ActionInvoked",
			Body: []any{id, "default"},
		}); action != nil {
			action()
		}
	}
	click(other, server, 1)
	click(bus, ":1.30", 2)
	click(bus, server, 99)
	if len(clicked) != 0 {
		t.Errorf("unrelated connection, server or native ID dispatched clicks: %v", clicked)
	}
	click(bus, server, 2)
	click(bus, server, 1)
	click(bus, server, 2)
	if !slices.Equal(clicked, []uint32{2, 1}) {
		t.Fatalf("native ID click order = %v, want [2 1] exactly once", clicked)
	}

	routes.active[3] = func() { t.Error("closed notification dispatched a click") }
	if action := routes.take(bus, &dbus.Signal{
		Path: notificationPath, Sender: server, Name: notificationService + ".NotificationClosed",
		Body: []any{uint32(3), uint32(2)},
	}); action != nil {
		t.Error("closing a notification returned a click")
	}
	click(bus, server, 3)

	routes.active[4] = func() { t.Error("previous server's notification dispatched a click") }
	routes.setPeer(bus, ":1.21")
	click(bus, ":1.21", 4)
	routes.active[5] = func() { t.Error("previous connection's notification dispatched a click") }
	routes.setPeer(other, ":1.21")
	click(other, ":1.21", 5)
}
