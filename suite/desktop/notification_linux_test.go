//go:build cgo && !gtk3 && !server

package desktop

import (
	"context"
	"errors"
	"net"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type inertBus struct {
	notificationBus
	signals chan<- *dbus.Signal
	object  func(string, dbus.ObjectPath) dbus.BusObject
}

func (*inertBus) Connected() bool                                                  { return true }
func (*inertBus) Names() []string                                                  { return []string{":1.20"} }
func (b *inertBus) Signal(signals chan<- *dbus.Signal)                             { b.signals = signals }
func (*inertBus) AddMatchSignalContext(context.Context, ...dbus.MatchOption) error { return nil }
func (b *inertBus) BusObject() dbus.BusObject {
	return b.Object("org.freedesktop.DBus", "/org/freedesktop/DBus")
}
func (b *inertBus) Object(dest string, path dbus.ObjectPath) dbus.BusObject {
	return b.object(dest, path)
}

type inertObject struct {
	dbus.BusObject
	reply func(string, []any) *dbus.Call
}

func (o inertObject) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	return o.reply(method, args)
}

func TestNotificationClickCarriesAppID(t *testing.T) {
	synctest.Test(t, checkNotificationClick)
}

func checkNotificationClick(t *testing.T) {
	const owner = ":1.20"
	const body = `Bob's "notes" < & >`
	clicks := make(chan [2]string, 2)
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main"}}, Notifications: NotificationCallbacks{
		AppID: func(id string) string { return "org.example." + id },
		Click: func(appID, id string) { clicks <- [2]string{appID, id} },
	}})
	ctx := context.WithValue(t.Context(), application.WindowKey, openFixture(t, d, "main", "", nil))
	var id uint32 = 40
	offeredDefault := make(map[uint32]bool)
	bus := &inertBus{object: func(dest string, path dbus.ObjectPath) dbus.BusObject {
		return inertObject{reply: func(method string, args []any) *dbus.Call {
			switch {
			case dest == "org.freedesktop.DBus" && method == "org.freedesktop.DBus.GetNameOwner" && slices.Equal(args, []any{notificationService}):
				return &dbus.Call{Body: []any{owner}}
			case dest == owner && path == notificationPath && method == notificationService+".Notify":
				if got, want := args[6].(map[string]dbus.Variant)["desktop-entry"].Value(), "org.example."+args[3].(string); got != want {
					t.Errorf("native desktop entry = %v, want %s", got, want)
				}
				id++
				if got, want := args[4], `Bob's "notes" &lt; &amp; &gt;`; got != want {
					t.Errorf("native notification body = %q, want %q", got, want)
				}
				actions, _ := args[5].([]string)
				offeredDefault[id] = slices.Equal(actions, []string{"default", ""})
				if !offeredDefault[id] {
					t.Errorf("native notification actions = %q, want [default \"\"]", actions)
				}
				return &dbus.Call{Body: []any{id}}
			default:
				return &dbus.Call{Err: errors.New("unexpected notification request: " + method)}
			}
		}}
	}}
	d.notify = notificationSenderOn(d.lifetime, func(context.Context) (notificationBus, error) { return bus, nil })
	defer func() {
		if bus.signals != nil {
			close(bus.signals)
		}
	}()
	service := newPageDesktop(d)
	for _, key := range []string{"Saved", "Ready"} {
		if err := service.Notify(ctx, notificationRequest{ID: key, Title: key, Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	if bus.signals == nil || id != 42 || len(clicks) != 0 {
		t.Fatal("expected two native IDs, a signal subscription and no click before activation")
	}
	for i, key := range []string{"Ready", "Saved"} {
		nativeID := 42 - uint32(i)
		if offeredDefault[nativeID] {
			select {
			case bus.signals <- notificationSignal(owner, "ActionInvoked", nativeID, "default"):
			default:
				t.Fatal("native notification signal buffer could not accept a click")
			}
		}
		synctest.Wait()
		select {
		case got := <-clicks:
			if want := [2]string{"org.example." + key, key}; got != want {
				t.Fatalf("native click = %v, want %v", got, want)
			}
		default:
			t.Fatal("native notification listener did not dispatch the registered click")
		}
	}
}

func notificationSignal(sender, member string, id uint32, value any) *dbus.Signal {
	return &dbus.Signal{Path: notificationPath, Sender: sender, Name: notificationService + "." + member, Body: []any{id, value}}
}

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
	// Verify the configured policy without a scheduling race or a real bus.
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
		handler.DeliverSignal(notificationService, event.member, notificationSignal(server, event.member, 7, event.value))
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
		if action := routes.take(connection, notificationSignal(sender, "ActionInvoked", id, "default")); action != nil {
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
	if action := routes.take(bus, notificationSignal(server, "NotificationClosed", 3, uint32(2))); action != nil {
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
