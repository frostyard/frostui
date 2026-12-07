package desktop

import (
	"context"
	"errors"
	"net"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/godbus/dbus/v5"
)

const fakePortalOwner = ":1.19"

type fakeSessionBus struct {
	version uint32
	missing bool
	code    uint32
	wrong   bool

	duringCreate func(context.Context, *dbus.Signal, dbus.ObjectPath)
	nameMatch    bool
	matches      int
	session      dbus.ObjectPath
	ctx          context.Context
	disconnect   context.CancelFunc
	receive      func(*dbus.Message)
	closes       []string
}

func (b *fakeSessionBus) start() error             { return nil }
func (b *fakeSessionBus) Names() []string          { return []string{":1.7"} }
func (b *fakeSessionBus) Context() context.Context { return b.ctx }
func (b *fakeSessionBus) Close() error {
	pc, _, _, _ := runtime.Caller(1)
	b.closes = append(b.closes, runtime.FuncForPC(pc).Name())
	b.disconnect()
	return nil
}

func (b *fakeSessionBus) AddMatchSignalContext(_ context.Context, _ ...dbus.MatchOption) error {
	b.matches++
	return nil
}

func (b *fakeSessionBus) BusObject() dbus.BusObject {
	return b.Object(busDaemon, busDaemonPath)
}

func (b *fakeSessionBus) Object(peer string, path dbus.ObjectPath) dbus.BusObject {
	return &fakeSessionObject{bus: b, peer: peer, path: path}
}

func (b *fakeSessionBus) connect(_ context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
	b.receive = receive
	return b, nil
}

func (b *fakeSessionBus) emit(sig *dbus.Signal) {
	split := strings.LastIndexByte(sig.Name, '.')
	b.receive(&dbus.Message{Type: dbus.TypeSignal, Body: sig.Body, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldSender: dbus.MakeVariant(sig.Sender), dbus.FieldPath: dbus.MakeVariant(sig.Path),
		dbus.FieldInterface: dbus.MakeVariant(sig.Name[:split]), dbus.FieldMember: dbus.MakeVariant(sig.Name[split+1:]),
	}})
}

type fakeSessionObject struct {
	dbus.BusObject
	bus  *fakeSessionBus
	peer string
	path dbus.ObjectPath
}

func (o *fakeSessionObject) CallWithContext(ctx context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	b := o.bus
	reply := func(body ...any) *dbus.Call { return &dbus.Call{Body: body} }
	fail := func(err string) *dbus.Call { return &dbus.Call{Err: errors.New(err)} }
	switch method {
	case busDaemon + ".GetNameOwner":
		b.nameMatch = b.matches == 1
		if o.peer != busDaemon || len(args) != 1 || args[0] != sessionPortal {
			return fail("GetNameOwner did not ask the daemon for the portal")
		}
		if b.missing {
			return &dbus.Call{Err: dbus.Error{Name: busDaemon + ".Error.NameHasNoOwner"}}
		}
		return reply(fakePortalOwner)
	case busDaemon + ".StartServiceByName":
		return fail("portal not installed")
	case "org.freedesktop.DBus.Properties.Get", portalInhibit + ".CreateMonitor":
		if o.peer != fakePortalOwner || o.path != portalDesktop {
			return fail("portal call did not address the unique owner")
		}
	default:
		return fail("unexpected monitor method " + method)
	}
	if method == "org.freedesktop.DBus.Properties.Get" {
		return reply(dbus.MakeVariant(b.version))
	}
	if b.matches != 4 {
		return fail("CreateMonitor called before all four matches were installed")
	}
	options := args[1].(map[string]dbus.Variant)
	request := dbus.ObjectPath(portalDesktop + "/request/1_7/" + options["handle_token"].Value().(string))
	b.session = dbus.ObjectPath(portalDesktop + "/session/1_7/" + options["session_handle_token"].Value().(string))
	returned := string(b.session)
	if b.wrong {
		returned += "_wrong"
	}
	response := &dbus.Signal{Sender: fakePortalOwner, Path: request, Name: portalRequest + ".Response",
		Body: []any{b.code, map[string]dbus.Variant{"session_handle": dbus.MakeVariant(returned)}}}
	if b.duringCreate == nil {
		b.emit(response)
	} else {
		b.duringCreate(ctx, response, b.session)
	}
	return reply(request)
}

func stateSignal(sender string, session dbus.ObjectPath, state uint32) *dbus.Signal {
	return &dbus.Signal{Sender: sender, Path: portalDesktop, Name: portalInhibit + ".StateChanged",
		Body: []any{session, map[string]dbus.Variant{"session-state": dbus.MakeVariant(state)}}}
}

func closedSignal(session dbus.ObjectPath) *dbus.Signal {
	return &dbus.Signal{Sender: fakePortalOwner, Path: session, Name: portalSession + ".Closed"}
}

func ownerChange(name, old, next string) *dbus.Signal {
	return &dbus.Signal{Sender: busDaemon, Path: busDaemonPath, Name: busDaemon + ".NameOwnerChanged",
		Body: []any{name, old, next}}
}

type monitorFixture struct {
	states []portalStateChange
	result chan error
	cancel context.CancelFunc
}

func startMonitorFixture(t *testing.T, bus *fakeSessionBus, now func() time.Time, observe func(portalStateChange)) *monitorFixture {
	t.Helper()
	lifetime, cancel := context.WithCancel(t.Context())
	bus.ctx, bus.disconnect = context.WithCancel(t.Context())
	f := &monitorFixture{result: make(chan error, 1), cancel: cancel}
	t.Cleanup(func() {
		cancel()
		bus.disconnect()
	})
	go func() {
		f.result <- runSystemQuitMonitor(lifetime, bus.connect, now, func(state portalStateChange) {
			f.states = append(f.states, state)
			if observe != nil {
				observe(state)
			}
		})
	}()
	synctest.Wait()
	return f
}

func (f *monitorFixture) assertListening(t *testing.T) {
	t.Helper()
	select {
	case err := <-f.result:
		t.Fatalf("monitor ended early: %v", err)
	default:
	}
}

func (f *monitorFixture) ended(t *testing.T) error {
	t.Helper()
	select {
	case err := <-f.result:
		return err
	default:
		t.Fatal("monitor did not end at the checkpoint")
		return nil
	}
}

func TestStateChangedOnlyFromThePortal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bus := &fakeSessionBus{version: 3}
		f := startMonitorFixture(t, bus, time.Now, nil)
		f.assertListening(t)
		bus.emit(stateSignal(":1.99", bus.session, sessionQueryEnd))
		bus.emit(stateSignal(fakePortalOwner, bus.session+"_other", sessionQueryEnd))
		wrongPath := stateSignal(fakePortalOwner, bus.session, sessionQueryEnd)
		wrongPath.Path += "_other"
		bus.emit(wrongPath)
		synctest.Wait()
		if len(f.states) != 0 {
			t.Fatalf("untrusted state changes were delivered: %v", f.states)
		}
		bus.emit(stateSignal(fakePortalOwner, bus.session, sessionQueryEnd))
		synctest.Wait()
		if len(f.states) != 1 || f.states[0].state != sessionQueryEnd {
			t.Fatalf("want the owning portal's Query End for our session, got %v", f.states)
		}
	})
}

func TestNoInhibitPortalMeansNoSystemRoute(t *testing.T) {
	for _, tc := range []struct {
		name string
		bus  *fakeSessionBus
		open bool
	}{
		{name: "missing", bus: &fakeSessionBus{missing: true}},
		{name: "version 2", bus: &fakeSessionBus{version: 2}},
		{name: "version 3", bus: &fakeSessionBus{version: 3}, open: true},
		{name: "version 4", bus: &fakeSessionBus{version: 4}, open: true},
		{name: "failed monitor", bus: &fakeSessionBus{version: 3, code: 2}},
		{name: "wrong handle", bus: &fakeSessionBus{version: 3, wrong: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bus := tc.bus
				bus.duringCreate = func(_ context.Context, response *dbus.Signal, session dbus.ObjectPath) {
					bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
					bus.emit(response)
				}
				f := startMonitorFixture(t, bus, time.Now, nil)
				if tc.open {
					f.assertListening(t)
					if len(f.states) != 1 || f.states[0].state != sessionQueryEnd {
						t.Fatalf("supported portal version lost the early state change: %v", f.states)
					}
				} else if err := f.ended(t); err == nil || len(f.states) != 0 || len(bus.closes) != 1 {
					t.Fatalf("unavailable monitor installed a route or leaked its bus: err=%v states=%v closes=%v", err, f.states, bus.closes)
				}
			})
		})
	}
}

func TestMonitorCreationWaitsForItsPortalResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		replies := make(chan *dbus.Signal, 1)
		bus := &fakeSessionBus{version: 4, duringCreate: func(_ context.Context, response *dbus.Signal, _ dbus.ObjectPath) {
			replies <- response
		}}
		f := startMonitorFixture(t, bus, time.Now, nil)
		if !bus.nameMatch || len(replies) != 1 {
			t.Fatal("monitor creation did not subscribe before resolving the owner and creating the monitor")
		}
		valid := <-replies
		foreign := *valid
		foreign.Sender = ":1.99"
		bus.emit(&foreign)
		other := *valid
		other.Path += "_other"
		bus.emit(&other)
		bus.emit(ownerChange(sessionPortal, "", fakePortalOwner))
		bus.emit(stateSignal(fakePortalOwner, bus.session, sessionQueryEnd))
		synctest.Wait()
		f.assertListening(t)
		if len(f.states) != 0 {
			t.Fatalf("monitor delivered state before its authenticated response: %v", f.states)
		}
		bus.emit(valid)
		synctest.Wait()
		f.assertListening(t)
		if len(f.states) != 1 || f.states[0].state != sessionQueryEnd {
			t.Fatalf("authenticated portal response did not establish the monitor: %v", f.states)
		}
	})
	for _, tc := range []struct {
		name string
		end  func(dbus.ObjectPath) *dbus.Signal
	}{
		{"closed during creation", closedSignal},
		{"owner changed during creation", func(dbus.ObjectPath) *dbus.Signal {
			return ownerChange(sessionPortal, fakePortalOwner, ":1.20")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bus := &fakeSessionBus{version: 3}
				bus.duringCreate = func(_ context.Context, response *dbus.Signal, session dbus.ObjectPath) {
					bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
					bus.emit(tc.end(session))
					bus.emit(response)
				}
				f := startMonitorFixture(t, bus, time.Now, nil)
				if err := f.ended(t); err == nil || len(f.states) != 0 || len(bus.closes) != 1 {
					t.Fatalf("ended registration installed a route: err=%v states=%v closes=%v", err, f.states, bus.closes)
				}
			})
		})
	}
}

func TestMonitorTeardownOnlyFromThePortal(t *testing.T) {
	for _, name := range []string{"Session.Closed", "NameOwnerChanged"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bus := &fakeSessionBus{version: 3}
				f := startMonitorFixture(t, bus, time.Now, nil)
				var valid *dbus.Signal
				if name == "Session.Closed" {
					valid = closedSignal(bus.session)
					bus.emit(closedSignal(bus.session + "_other"))
				} else {
					valid = ownerChange(sessionPortal, fakePortalOwner, ":1.20")
					bus.emit(ownerChange("org.example.Other", fakePortalOwner, ":1.20"))
					bus.emit(ownerChange(sessionPortal, ":1.18", fakePortalOwner))
					wrongPath := *valid
					wrongPath.Path += "_other"
					bus.emit(&wrongPath)
				}
				untrusted := *valid
				untrusted.Sender = ":1.99"
				bus.emit(&untrusted)
				bus.emit(stateSignal(fakePortalOwner, bus.session, sessionQueryEnd))
				synctest.Wait()
				f.assertListening(t)
				if len(f.states) != 1 || len(bus.closes) != 0 {
					t.Fatalf("untrusted teardown stopped delivery: states=%v closes=%v", f.states, bus.closes)
				}
				bus.emit(valid)
				synctest.Wait()
				if err := f.ended(t); err != nil {
					t.Fatalf("authorized teardown returned an error: %v", err)
				}
			})
		})
	}
}

func TestIngressTimestampsBeforeTheQueue(t *testing.T) {
	for _, phase := range []string{"registration", "dispatch"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				bus := &fakeSessionBus{version: 3}
				at := time.Unix(100, 0)
				now := at
				release := make(chan struct{})
				defer closeUnlessClosed(release)
				var observe func(portalStateChange)
				if phase == "registration" {
					bus.duringCreate = func(ctx context.Context, response *dbus.Signal, session dbus.ObjectPath) {
						bus.emit(stateSignal(fakePortalOwner, session, sessionRunning))
						bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
						select {
						case <-release:
							bus.emit(response)
						case <-ctx.Done():
						}
					}
				} else {
					observe = func(state portalStateChange) {
						if state.state == sessionRunning {
							<-release
						}
					}
				}
				f := startMonitorFixture(t, bus, func() time.Time { return now }, observe)
				if phase == "dispatch" {
					bus.emit(stateSignal(fakePortalOwner, bus.session, sessionRunning))
					synctest.Wait()
					if len(f.states) != 1 {
						t.Fatal("first state did not reach the dispatch barrier")
					}
					bus.emit(stateSignal(fakePortalOwner, bus.session, sessionQueryEnd))
				}
				now = at.Add(time.Second)
				close(release)
				synctest.Wait()
				if len(f.states) != 2 || f.states[1].state != sessionQueryEnd || now.Sub(f.states[1].at) != time.Second {
					t.Fatalf("queued Query End did not keep its receipt timestamp at the one-second boundary: %v", f.states)
				}
			})
		})
	}
}

func closeUnlessClosed(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

func TestEveryEndUsesOneTeardown(t *testing.T) {
	for _, end := range []string{"overflow", "connection lost", "session closed", "owner change", "app end", "idle connection lost", "idle app end"} {
		t.Run(end, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				idle := strings.HasPrefix(end, "idle ")
				bus := &fakeSessionBus{version: 3}
				release := make(chan struct{})
				defer closeUnlessClosed(release)
				if idle {
					close(release)
				}
				f := startMonitorFixture(t, bus, time.Now, func(portalStateChange) { <-release })
				if idle {
					defer func() {
						f.cancel()
						bus.disconnect()
						// Wake a broken select without delivering another state.
						bus.emit(closedSignal(bus.session + "_other"))
						synctest.Wait()
					}()
				}
				f.assertListening(t)
				bus.emit(stateSignal(fakePortalOwner, bus.session, sessionRunning))
				synctest.Wait()
				f.assertListening(t)
				if len(f.states) != 1 || f.states[0].state != sessionRunning || len(bus.closes) != 0 {
					t.Fatalf("listener did not reach its checkpoint: states=%v closes=%v", f.states, bus.closes)
				}
				var want error
				switch end {
				case "overflow":
					for i := 0; i <= portalQueueSize; i++ {
						bus.emit(stateSignal(fakePortalOwner, bus.session, sessionQueryEnd))
					}
					want = errPortalIngressFull
				case "connection lost", "idle connection lost":
					bus.disconnect()
					want = context.Canceled
				case "session closed":
					bus.emit(closedSignal(bus.session))
				case "owner change":
					bus.emit(ownerChange(sessionPortal, fakePortalOwner, ""))
				case "app end", "idle app end":
					f.cancel()
					want = context.Canceled
				}
				if !idle {
					synctest.Wait()
					if len(bus.closes) != 0 {
						t.Fatalf("closed before teardown could run: %v", bus.closes)
					}
					close(release)
				}
				synctest.Wait()
				assertOnePortalTeardown(t, bus)
				if err := f.ended(t); !errors.Is(err, want) || len(f.states) != 1 {
					t.Fatalf("ended with err=%v states=%v, want err=%v and no more states", err, f.states, want)
				}
			})
		})
	}
	t.Run("selected state after overflow", func(t *testing.T) {
		ctx, end := context.WithCancelCause(t.Context())
		defer end(nil)
		in := portalIngress{time.Now, make(chan receivedPortalSignal, 1), end}
		session := dbus.ObjectPath("/session/fixture")
		bus := &fakeSessionBus{ctx: t.Context(), receive: in.receive}
		m := systemQuitMonitor{bus: bus, owner: fakePortalOwner, session: session, signals: in.queue}
		bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
		bus.emit(stateSignal(fakePortalOwner, session, sessionEnding))
		// Choose the queued arm directly, not by racing two ready select arms.
		stop, err := m.handleSelectedSignal(ctx, <-m.signals, func(portalStateChange) {
			t.Error("selected queued state was dispatched after overflow")
		})
		if !stop || !errors.Is(err, errPortalIngressFull) {
			t.Fatalf("selected queued state returned stop=%t err=%v; want overflow", stop, err)
		}
	})
	t.Run("godbus cannot close the socket", func(t *testing.T) {
		socket, peer := net.Pipe()
		defer peer.Close()
		recorded := &closeRecordingSocket{Conn: socket}
		bus, err := newPortalConnection(recorded, func(*dbus.Message) {})
		if err != nil {
			t.Fatal(err)
		}
		m := systemQuitMonitor{bus: bus}
		t.Cleanup(func() {
			if recorded.closes == 0 {
				m.teardown()
			}
		})
		if err := bus.Conn.Close(); err != nil || recorded.closes != 0 {
			t.Fatalf("godbus closed the monitor's socket: err=%v closes=%d", err, recorded.closes)
		}
		if err := m.teardown(); err != nil || recorded.closes != 1 {
			t.Fatalf("teardown did not close the socket exactly once: err=%v closes=%d", err, recorded.closes)
		}
	})
	t.Run("app end unblocks bus authentication", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			socket, peer := net.Pipe()
			defer peer.Close()
			recorded := &closeRecordingSocket{Conn: socket, writing: make(chan struct{})}
			lifetime, cancel := context.WithCancel(t.Context())
			defer cancel()
			result := make(chan error, 1)
			go func() {
				result <- runSystemQuitMonitor(lifetime, func(_ context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
					return newPortalConnection(recorded, receive)
				}, time.Now, func(portalStateChange) {})
			}()
			<-recorded.writing
			synctest.Wait()
			cancel()
			synctest.Wait()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) || recorded.closes != 1 {
					t.Fatalf("app end did not close the socket once: err=%v closes=%d", err, recorded.closes)
				}
			default:
				t.Fatal("app end did not tear down the blocked connection")
			}
		})
	})
}

func assertOnePortalTeardown(t *testing.T, bus *fakeSessionBus) {
	t.Helper()
	if len(bus.closes) != 1 || !strings.HasSuffix(bus.closes[0], ".(*systemQuitMonitor).teardown") {
		t.Fatalf("connection must be closed exactly once by teardown, got %v", bus.closes)
	}
}

type closeRecordingSocket struct {
	net.Conn
	closes  int
	writing chan struct{}
}

func (s *closeRecordingSocket) Write(p []byte) (int, error) {
	if s.writing != nil {
		closeUnlessClosed(s.writing)
	}
	return s.Conn.Write(p)
}

func (s *closeRecordingSocket) Close() error {
	s.closes++
	return s.Conn.Close()
}
