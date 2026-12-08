package desktop

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/events"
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

	mu             sync.Mutex
	calls          []fakePortalCall
	nextObject     func()
	onResponseSend func() error
	socket         *portalSocket
	connection     *portalConnection
	now            func() time.Time
	onClose        func()
	createdSession chan dbus.ObjectPath
	onHold         func(fakePortalCall) <-chan *dbus.Call
	onCloseHold    func(dbus.ObjectPath)
	onAnswer       func()
}

func (b *fakeSessionBus) start() error             { return nil }
func (b *fakeSessionBus) Names() []string          { return []string{":1.7"} }
func (b *fakeSessionBus) Context() context.Context { return b.ctx }
func (b *fakeSessionBus) Close() error {
	pc, _, _, _ := runtime.Caller(1)
	b.closes = append(b.closes, runtime.FuncForPC(pc).Name())
	if b.onClose != nil {
		b.onClose()
	}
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
	b.mu.Lock()
	next := b.nextObject
	b.nextObject = nil
	b.mu.Unlock()
	if next != nil {
		next()
	}
	return &fakeSessionObject{bus: b, peer: peer, path: path}
}

func (b *fakeSessionBus) connect(_ context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
	b.receive = receive
	if b.ctx == nil {
		b.ctx, b.disconnect = context.WithCancel(context.Background())
	}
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
	case portalInhibit + ".QueryEndResponse":
		b.mu.Lock()
		b.calls = append(b.calls, fakePortalCall{o.peer, o.path, args, b.now()})
		b.mu.Unlock()
		if b.onAnswer != nil {
			b.onAnswer()
		}
		return reply()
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
	if b.createdSession != nil {
		b.createdSession <- b.session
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
	bus.now = now
	m := &systemQuitMonitor{}
	f := &monitorFixture{result: make(chan error, 1), cancel: cancel}
	t.Cleanup(func() {
		cancel()
		bus.disconnect()
	})
	go func() {
		f.result <- m.run(lifetime, bus.connect, now, func(state portalStateChange) {
			f.states = append(f.states, state)
			if observe != nil {
				observe(state)
			}
		}, slog.New(slog.DiscardHandler))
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
		}, slog.New(slog.DiscardHandler))
		if !stop || !errors.Is(err, errPortalIngressFull) {
			t.Fatalf("selected queued state returned stop=%t err=%v; want overflow", stop, err)
		}
	})
	t.Run("godbus cannot close the socket", func(t *testing.T) {
		socket, peer := net.Pipe()
		defer peer.Close()
		recorded := &closeRecordingSocket{Conn: socket}
		bus, err := newPortalConnection(&portalSocket{Conn: recorded}, func(*dbus.Message) {})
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
				result <- (&systemQuitMonitor{}).run(lifetime, func(_ context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
					return newPortalConnection(&portalSocket{Conn: recorded}, receive)
				}, time.Now, nil, slog.New(slog.DiscardHandler))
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

func (*closeRecordingSocket) SetWriteDeadline(time.Time) error { return nil }

func (s *closeRecordingSocket) Close() error {
	s.closes++
	return s.Conn.Close()
}

type fakePortalCall struct {
	peer string
	path dbus.ObjectPath
	args []any
	sent time.Time
}

func (b *fakeSessionBus) responses() []fakePortalCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.calls)
}

func (b *fakeSessionBus) sendQueryEnd(ctx context.Context, portal dbus.BusObject, session dbus.ObjectPath, w *portalWrite) *dbus.Call {
	if c := b.connection; c != nil {
		return c.sendQueryEnd(ctx, c.Object(fakePortalOwner, portalDesktop), session, w)
	}
	reply := &dbus.Call{}
	switch {
	case b.onResponseSend != nil:
		reply.Err = b.onResponseSend()
	case ctx.Err() != nil:
		reply.Err = ctx.Err()
	case b.socket != nil:
		b.socket.answer.Store(w)
		_, reply.Err = b.socket.Write(portalFrame(dbus.TypeMethodCall))
	default:
		w.monitor.mu.Lock()
		if w.retired {
			reply.Err = context.Canceled
		} else {
			w.complete = true
		}
		w.monitor.mu.Unlock()
	}
	if reply.Err == nil {
		reply = portal.CallWithContext(ctx, portalInhibit+".QueryEndResponse", 0, session)
	}
	done := make(chan *dbus.Call, 1)
	done <- reply
	return &dbus.Call{Done: done}
}

func (b *fakeSessionBus) sendPortalCall(_ context.Context, w *portalCallWrite, path dbus.ObjectPath, method string, args ...any) *dbus.Call {
	var result <-chan *dbus.Call
	switch method {
	case portalInhibit + ".Inhibit":
		if b.onHold != nil {
			result = b.onHold(fakePortalCall{w.owner, path, args, b.now()})
		}
	case portalRequest + ".Close":
		if b.onCloseHold != nil && w.owner == fakePortalOwner {
			b.onCloseHold(path)
		}
	}
	if result == nil {
		failure := make(chan *dbus.Call, 1)
		failure <- &dbus.Call{Err: errors.New("no portal reply configured")}
		result = failure
	}
	done := make(chan *dbus.Call, 1)
	go func() {
		select {
		case call := <-result:
			done <- call
		case <-b.ctx.Done():
			done <- &dbus.Call{Err: b.ctx.Err()}
		}
	}()
	return &dbus.Call{Done: done}
}

type systemQuitFixture struct {
	*systemQuitMonitor
	bus    *fakeSessionBus
	cancel context.CancelFunc
}

func withSystemQuit(t *testing.T, observe func(portalStateChange), test func(*testing.T, systemQuitFixture)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		bus := &fakeSessionBus{version: 3, now: time.Now}
		m := &systemQuitMonitor{}
		go func() { _ = m.run(ctx, bus.connect, time.Now, observe, slog.New(slog.DiscardHandler)) }()
		synctest.Wait()
		test(t, systemQuitFixture{m, bus, cancel})
	})
}

func (f systemQuitFixture) state(state uint32) {
	f.bus.emit(stateSignal(fakePortalOwner, f.session, state))
	synctest.Wait()
}

func advancePortalTime(delta time.Duration) {
	<-time.After(delta) // synctest advances the production clock without wall time.
	synctest.Wait()
}
func TestRetiredQueryEndCannotAcknowledgeItsSuccessor(t *testing.T) {
	for _, state := range []uint32{sessionRunning, sessionEnding} {
		withSystemQuit(t, nil, func(t *testing.T, f systemQuitFixture) {
			release := make(chan struct{})
			defer close(release)
			f.bus.nextObject = func() { <-release }
			f.state(sessionQueryEnd)
			f.state(state)
			f.state(sessionQueryEnd)
			if len(f.bus.responses()) != 1 {
				t.Fatal("successor did not answer while the retired send was queued")
			}
			release <- struct{}{}
			synctest.Wait()
			if n := len(f.bus.responses()); n != 1 || f.bus.Context().Err() != nil {
				t.Fatalf("retired response affected its successor: %d responses, bus %v", n, f.bus.Context().Err())
			}
		})
	}
}

func TestStalledPortalWriteDoesNotBlockWindows(t *testing.T) {
	for _, name := range []string{"deadline", "retirement", "write failure", "disconnect"} {
		t.Run(name, func(t *testing.T) {
			withSystemQuit(t, nil, func(t *testing.T, f systemQuitFixture) {
				fail := make(chan struct{})
				f.bus.onResponseSend = func() error {
					select {
					case <-fail:
						return syscall.EPIPE
					case <-f.bus.Context().Done():
						return f.bus.Context().Err()
					}
				}
				f.state(sessionQueryEnd)
				d := fixtureDesktop(t, Options{Roles: []Role{{Name: "workspace"}}})
				if !d.mu.TryLock() {
					t.Fatal("stalled portal write holds the window lock")
				}
				d.mu.Unlock()
				openFixture(t, d, "workspace", "", nil)
				advancePortalTime(portalAckTime - time.Millisecond)
				if f.bus.Context().Err() != nil {
					t.Fatal("stalled portal write disconnected before its deadline")
				}
				switch name {
				case "deadline":
					advancePortalTime(time.Millisecond)
				case "retirement":
					f.state(sessionRunning)
				case "write failure":
					close(fail)
				case "disconnect":
					f.bus.disconnect()
				}
				synctest.Wait()
				f.state(sessionQueryEnd)
				if f.bus.Context().Err() == nil || len(f.bus.responses()) != 0 {
					t.Fatal("stalled write did not fail closed, or escaped into a later round")
				}
			})
		})
	}
}

func TestCompletedPortalWriteSurvivesRunning(t *testing.T) {
	withSystemQuit(t, nil, func(t *testing.T, f systemQuitFixture) {
		accepted, resume := make(chan struct{}), make(chan struct{})
		release := sync.OnceFunc(func() { close(resume) })
		defer release()
		raw := &testPortalSocket{}
		first := sync.OnceFunc(func() { close(accepted); <-resume })
		f.bus.socket = &portalSocket{Conn: raw, ready: raw.ready,
			send: func(_ uintptr, p []byte) (int, error) { first(); return len(p), nil }}
		var expire func()
		f.after = func(delay time.Duration, run func()) func() bool {
			if expire == nil {
				expire = run
			}
			return portalAfter(delay, run)
		}
		f.state(sessionQueryEnd)
		<-accepted
		retired := make(chan struct{})
		id := make(chan string, 1)
		go func() {
			id <- currentGoroutine()
			f.handleState(portalStateChange{sessionRunning, time.Now()}, slog.New(slog.DiscardHandler))
			close(retired)
		}()
		waitPortalQuiescence(<-id)
		disconnected := f.bus.Context().Err() != nil
		release()
		<-retired
		expire() // An already-scheduled old timer can run after retirement.
		f.state(sessionQueryEnd)
		if disconnected || len(f.bus.responses()) != 2 || f.bus.Context().Err() != nil {
			t.Fatal("completed write or its old timer disconnected the successor")
		}
	})
}

type testPortalSocket struct {
	net.Conn
	deadline time.Time
	calls    int
	writable bool
}

func (s *testPortalSocket) SetWriteDeadline(deadline time.Time) error {
	s.deadline = deadline
	return nil
}
func (s *testPortalSocket) Write(p []byte) (int, error) {
	if s.writable {
		return len(p), nil
	}
	return 0, s.ready(func(uintptr) bool { return false })
}

func (s *testPortalSocket) ready(try func(uintptr) bool) error {
	if try(0) {
		return nil
	}
	if s.deadline.IsZero() {
		return errors.New("missing write deadline")
	}
	<-time.After(time.Until(s.deadline))
	return context.DeadlineExceeded
}

func TestPortalSocketBoundsBackpressure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		raw := &testPortalSocket{}
		socket := &portalSocket{Conn: raw}
		start := time.Now()
		_, err := socket.Write([]byte("response"))
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) >= portalAckTime {
			t.Fatalf("backpressure was not bounded: elapsed %v, err %v", time.Since(start), err)
		}
	})
}

func TestPortalSocketEnforcesAbsoluteDeadline(t *testing.T) {
	for _, delay := range []time.Duration{999 * time.Millisecond, time.Second} {
		t.Run(delay.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				raw := &testPortalSocket{}
				socket := &portalSocket{Conn: raw, ready: raw.ready,
					send: func(uintptr, []byte) (int, error) { raw.calls++; return 0, syscall.EAGAIN }}
				deadline := time.Now().Add(time.Second)
				socket.answer.Store(&portalWrite{monitor: &systemQuitMonitor{}, deadline: deadline})
				// The response worker reached the transport late, and the
				// timer callback has not run.
				advancePortalTime(delay)
				_, err := socket.Write(portalFrame(dbus.TypeMethodCall))
				if !errors.Is(err, context.DeadlineExceeded) || !time.Now().Equal(deadline) {
					t.Fatalf("socket missed absolute deadline: %v, err %v", time.Since(deadline), err)
				}
				if delay == time.Second && raw.calls != 0 {
					t.Fatal("expired answer reached the underlying transport")
				}
				if delay < time.Second && (raw.calls != 1 || !raw.deadline.Equal(deadline)) {
					t.Fatal("remaining write budget was not applied to the socket")
				}
			})
		})
	}
}

func portalFrame(kind dbus.Type) []byte {
	frame := [16]byte{'l', byte(kind)}
	return frame[:]
}

func TestPortalSocketOnlyCompletesTheAnswerWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		raw := &testPortalSocket{writable: true}
		socket := &portalSocket{Conn: raw, ready: raw.ready,
			send: func(_ uintptr, p []byte) (int, error) { return len(p), nil }}
		write := &portalWrite{monitor: &systemQuitMonitor{}, deadline: time.Now().Add(time.Millisecond)}
		socket.answer.Store(write)
		if _, err := socket.Write(portalFrame(dbus.TypeMethodReply)); err != nil {
			t.Fatal(err)
		}
		if write.complete || !raw.deadline.After(write.deadline) {
			t.Fatal("an unrelated peer reply used the answer's write state")
		}
		if _, err := socket.Write(portalFrame(dbus.TypeMethodCall)); err != nil {
			t.Fatal(err)
		}
		if !write.complete || !raw.deadline.Equal(write.deadline) {
			t.Fatal("transport returned without marking the answer complete")
		}
	})
}

func TestQueryEndUsesReceiptDeadline(t *testing.T) {
	for _, age := range []time.Duration{999 * time.Millisecond, time.Second} {
		t.Run(age.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				release := make(chan struct{})
				defer closeUnlessClosed(release)
				sessionReady := make(chan dbus.ObjectPath, 1)
				bus := &fakeSessionBus{version: 3, now: time.Now}
				bus.duringCreate = func(_ context.Context, response *dbus.Signal, session dbus.ObjectPath) {
					sessionReady <- session
					<-release
					bus.emit(response)
				}
				d := &Desktop{lifetime: ctx}
				done := make(chan error, 1)
				go func() { done <- d.runSystemQuitMonitor(bus.connect, slog.New(slog.DiscardHandler), time.Now) }()
				session := <-sessionReady
				received := time.Now()
				bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
				advancePortalTime(age)
				if len(bus.responses()) != 0 {
					t.Fatal("answered Query End before monitor registration settled")
				}
				close(release)
				synctest.Wait()
				got := bus.responses()
				if age < time.Second {
					if len(got) != 1 || !got[0].sent.Before(received.Add(time.Second)) || bus.ctx.Err() != nil {
						t.Fatalf("queued 999 ms signal did not get a timely response: %+v, bus %v", got, bus.ctx.Err())
					}
				} else if len(got) != 0 || bus.ctx.Err() == nil {
					t.Fatal("signal queued for 1s started a fresh acknowledgement budget")
				}
				cancel()
				if err := <-done; !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("unexpected result from monitor: %v", err)
				}
			})
		})
	}
}

func TestQueryEndAnswersWhileTheWindowLockIsHeld(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "workspace"}}})
	d.mu.Lock()
	assertQueryEndUnderWindowLock(t, d, d.mu.Unlock)
}

func TestWindowStateWriteDoesNotDelayQueryEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "workspace", KeepSize: true}}, WindowStatePath: path})
	flushes := watchKeeper(t, d.keeper)
	w := openFixture(t, d, "workspace", "", nil)
	w.width, w.height = 1250, 840
	w.emit(events.Common.WindowDidResize)
	if len(*flushes) != 1 {
		t.Fatalf("first resize scheduled %d writes, want one", len(*flushes))
	}

	writing, release, written, resized := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	d.keeper.write = func(path string, state windowState) error {
		close(writing)
		<-release
		return writeWindowState(path, state)
	}
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	go func() {
		defer close(written)
		(*flushes)[0]()
	}()
	defer func() { unblock(); <-written }()
	<-writing

	// A second real resize takes Desktop.mu before it can enter the keeper,
	// whose first resize is still blocked in the file writer.
	w.width, w.height = 1300, 860
	go func() {
		defer close(resized)
		w.emit(events.Common.WindowDidResize)
	}()
	defer func() { unblock(); <-resized }()
	for d.mu.TryLock() {
		d.mu.Unlock()
		select {
		case <-resized:
			t.Fatal("kept-size resize did not hold the window lock during the file write")
		default:
			runtime.Gosched()
		}
	}
	assertQueryEndUnderWindowLock(t, d, unblock)
}

func assertQueryEndUnderWindowLock(t *testing.T, d *Desktop, release func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	d.lifetime = ctx
	origin := time.Unix(1, 0)
	var elapsed atomic.Int64
	now := func() time.Time { return origin.Add(time.Duration(elapsed.Load())) }
	bus := &fakeSessionBus{version: 3, now: now, createdSession: make(chan dbus.ObjectPath, 1)}
	bus.ctx, bus.disconnect = context.WithCancel(ctx)
	done := make(chan error, 1)
	id := make(chan string, 1)
	go func() {
		id <- currentGoroutine()
		done <- d.runSystemQuitMonitor(bus.connect, slog.New(slog.DiscardHandler), now)
	}()
	defer func() {
		release()
		cancel()
		<-done
	}()
	root := <-id
	waitPortalQuiescence(root)
	select {
	case session := <-bus.createdSession:
		bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd))
		waitPortalQuiescence(root)
	default:
	}
	elapsed.Store(int64(time.Second + time.Millisecond))
	got := bus.responses()
	if len(got) != 1 || !got[0].sent.Before(origin.Add(time.Second)) || bus.ctx.Err() != nil {
		t.Fatalf("Query End did not get a timely response while Desktop.mu was held: %d responses, bus %v", len(got), bus.ctx.Err())
	}
}

func currentGoroutine() string {
	var stack [128]byte
	return strings.Fields(string(stack[:runtime.Stack(stack[:], false)]))[1]
}

// synctest cannot wait for sync.Mutex. Snapshot scheduler states, following
// goroutine ancestry from the fixture, rather than matching application frames.
func waitPortalQuiescence(root string) {
	stack := make([]byte, 4096)
	for {
		n := runtime.Stack(stack, true)
		if n == len(stack) {
			stack = make([]byte, len(stack)*2)
			continue
		}
		parents := make(map[string]string)
		var active []string
		for trace := range strings.SplitSeq(string(stack[:n]), "\n\n") {
			header, _, _ := strings.Cut(trace, "\n")
			fields := strings.Fields(header)
			if len(fields) < 3 {
				continue
			}
			id := fields[1]
			if i := strings.LastIndex(trace, " in goroutine "); i >= 0 {
				parents[id], _, _ = strings.Cut(trace[i+len(" in goroutine "):], "\n")
			}
			switch strings.Trim(fields[2], "[],:") {
			case "select", "chan", "sync.Mutex.Lock", "sync.WaitGroup.Wait", "semacquire":
			default:
				active = append(active, id)
			}
		}
		busy := false
		for _, id := range active {
			for ; id != "" && id != root; id = parents[id] {
			}
			busy = busy || id == root
		}
		if !busy {
			return
		}
		runtime.Gosched()
	}
}

func TestOverflowDuringAPendingAnswerRetiresFirst(t *testing.T) {
	assertPendingAnswerTeardown(t, "overflow")
}

func TestEveryTeardownRetiresThePendingWrite(t *testing.T) {
	for _, end := range []string{"overflow", "connection lost", "session closed", "owner change", "app end", "running", "ending"} {
		t.Run(end, func(t *testing.T) { assertPendingAnswerTeardown(t, end) })
	}
}

func assertPendingAnswerTeardown(t *testing.T, end string) {
	t.Helper()
	var dispatch chan struct{}
	withSystemQuit(t, func(portalStateChange) {
		if dispatch != nil {
			<-dispatch
		}
	}, func(t *testing.T, f systemQuitFixture) {
		fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.Close(fds[1])
		order := make(chan string, 3)
		closeWriter := sync.OnceFunc(func() { _ = syscall.Close(fds[0]) })
		defer closeWriter()
		poll := newShortAnswer()
		poll.send = func(p []byte) (int, error) {
			return syscall.SendmsgN(fds[0], p, nil, nil, syscall.MSG_DONTWAIT|syscall.MSG_NOSIGNAL)
		}
		raw := &testPortalSocket{writable: true}
		c, err := newPortalConnection(poll.socket(raw), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Conn.Close()
		defer poll.release() // Unblock godbus before closing its logical connection.
		f.bus.connection = c
		f.bus.onClose = sync.OnceFunc(func() {
			f.mu.Lock()
			if f.round == nil {
				order <- "clear"
			}
			f.mu.Unlock()
			order <- "close"
			closeWriter()
		})
		received := time.Now().Add(-900 * time.Millisecond)
		f.handleState(portalStateChange{sessionQueryEnd, received}, slog.New(slog.DiscardHandler))
		synctest.Wait()
		if want := received.Add(portalAckTime); !raw.deadline.Equal(want) {
			t.Fatalf("godbus Query End socket deadline = %v, want receipt-derived %v", raw.deadline, want)
		}
		poll.assertPending(t)
		w := f.round
		cancel := w.cancel
		w.cancel = func() {
			if w.retired && f.round == w {
				order <- "retire"
			}
			cancel()
		}
		n, _, err := syscall.Recvfrom(fds[1], make([]byte, 16), syscall.MSG_DONTWAIT)
		if err != nil || n != shortAnswerPrefix {
			t.Fatalf("socket did not receive the controlled partial prefix: %d bytes, %v", n, err)
		}
		switch end {
		case "completed":
			if w.complete || poll.sent != shortAnswerPrefix {
				t.Fatalf("short write was marked complete before the remaining bytes: %d bytes", poll.sent)
			}
			poll.release()
			synctest.Wait()
			f.state(sessionRunning)
			if poll.sent != poll.size || !w.complete || f.round != nil || f.bus.ctx.Err() != nil || c.Context().Err() != nil {
				t.Fatalf("completed godbus answer did not survive Running: %d/%d bytes, complete %t", poll.sent, poll.size, w.complete)
			}
			return
		case "overflow":
			dispatch = make(chan struct{})
			defer closeUnlessClosed(dispatch)
			f.state(sessionQueryEnd) // Park dispatch on a duplicate Query End.
			for range portalQueueSize + 1 {
				f.bus.emit(stateSignal(fakePortalOwner, f.session, sessionQueryEnd))
			}
			close(dispatch)
		case "connection lost":
			f.bus.disconnect()
		case "session closed":
			f.bus.emit(closedSignal(f.session))
		case "owner change":
			f.bus.emit(ownerChange(sessionPortal, fakePortalOwner, ""))
		case "app end":
			f.cancel()
		case "running":
			f.state(sessionRunning)
		case "ending":
			f.state(sessionEnding)
		}
		synctest.Wait()
		var events []string
		for len(order) > 0 {
			events = append(events, <-order)
		}
		if got := strings.Join(events, " "); got != "retire clear close" {
			t.Fatalf("teardown order = %q, want retire clear close", got)
		}
		poll.release()
		synctest.Wait()
		f.mu.Lock()
		sent, calls, complete := poll.sent, poll.calls, w.complete
		f.mu.Unlock()
		if sent != shortAnswerPrefix || calls != 2 || complete {
			t.Fatalf("retired answer continued: %d bytes, %d send attempts, complete %t", sent, calls, complete)
		}
	})
}

const shortAnswerPrefix = 5

type shortAnswer struct {
	waiting, resume   chan struct{}
	release           func()
	send              func([]byte) (int, error)
	size, sent, calls int
}

func newShortAnswer() *shortAnswer {
	p := &shortAnswer{waiting: make(chan struct{}), resume: make(chan struct{})}
	p.release = sync.OnceFunc(func() { close(p.resume) })
	p.send = func(b []byte) (int, error) { return len(b), nil }
	return p
}

func (p *shortAnswer) socket(raw *testPortalSocket) *portalSocket {
	return &portalSocket{Conn: raw,
		ready: func(try func(uintptr) bool) error {
			if !try(0) {
				close(p.waiting)
				<-p.resume
				if !try(0) {
					return errors.New("answer stalled again after the socket became writable")
				}
			}
			return nil
		},
		send: func(_ uintptr, b []byte) (int, error) {
			p.calls++
			switch p.calls {
			case 1:
				p.size = len(b)
				b = b[:shortAnswerPrefix]
			case 2:
				return 0, syscall.EAGAIN
			}
			n, err := p.send(b)
			if n > 0 {
				p.sent += n
			}
			return n, err
		},
	}
}

func (p *shortAnswer) assertPending(t *testing.T) {
	t.Helper()
	select {
	case <-p.waiting:
	default:
		t.Fatal("answer did not reach the partial-write socket poll checkpoint")
	}
}

func TestShortSendResumesWhenNotRetired(t *testing.T) {
	assertPendingAnswerTeardown(t, "completed")
}

func TestRetirementDuringAShortSendStopsTheAnswer(t *testing.T) {
	withSystemQuit(t, nil, func(t *testing.T, f systemQuitFixture) {
		poll := newShortAnswer()
		defer poll.release()
		f.bus.socket = poll.socket(&testPortalSocket{})
		f.state(sessionQueryEnd)
		poll.assertPending(t)
		w := f.round
		f.state(sessionRunning)
		poll.release()
		synctest.Wait()
		if poll.sent != shortAnswerPrefix || w.complete || f.bus.ctx.Err() == nil {
			t.Fatalf("retired answer continued: %d bytes, complete %t, bus %v", poll.sent, w.complete, f.bus.ctx.Err())
		}
	})
}

func TestRetirementDoesNotWaitOnTheSocketPoll(t *testing.T) {
	withSystemQuit(t, nil, func(t *testing.T, f systemQuitFixture) {
		poll := newShortAnswer()
		defer poll.release()
		f.bus.socket = poll.socket(&testPortalSocket{})
		f.state(sessionQueryEnd)
		poll.assertPending(t)
		stopped, id := make(chan struct{}), make(chan string, 1)
		go func() {
			id <- currentGoroutine()
			f.stop(nil)
			close(stopped)
		}()
		defer func() { poll.release(); <-stopped }()
		waitPortalQuiescence(<-id)
		select {
		case <-stopped:
		default:
			t.Fatal("retirement waited for socket polling")
		}
	})
}

const (
	firstLogoutHold  dbus.ObjectPath = "/request/checking_windows"
	secondLogoutHold dbus.ObjectPath = "/request/refused"
)

type logoutRequest struct {
	fakePortalCall
	reply chan *dbus.Call
}

func (r logoutRequest) returnHandle(handle dbus.ObjectPath) {
	r.reply <- &dbus.Call{Body: []any{handle}}
}

func (r logoutRequest) fail() {
	r.reply <- &dbus.Call{Err: errors.New("hold failed")}
}

type logoutFixture struct {
	systemQuitFixture
	d        *Desktop
	window   *fakeWindow
	requests chan logoutRequest
	events   chan string
	log      *bytes.Buffer
	root     string
}

func startLogoutFixture(t *testing.T, now func() time.Time, after func(time.Duration, func()) func() bool, observe func(portalStateChange)) logoutFixture {
	t.Helper()
	d := fixtureDesktop(t, Options{Name: "Fixture App", Roles: []Role{{Name: "editor", MayRefuseClose: true, Many: true}}})
	ctx, cancel := context.WithCancel(t.Context())
	d.lifetime = ctx
	bus := &fakeSessionBus{version: 3, now: now, createdSession: make(chan dbus.ObjectPath, 1)}
	m := &systemQuitMonitor{desktop: d, after: after}
	f := logoutFixture{
		systemQuitFixture: systemQuitFixture{m, bus, cancel}, d: d,
		window: openFixture(t, d, "editor", "first", nil), requests: make(chan logoutRequest, 8),
		events: make(chan string, 20), log: &bytes.Buffer{},
	}
	bus.onHold = func(call fakePortalCall) <-chan *dbus.Call {
		reply := make(chan *dbus.Call, 1)
		f.requests <- logoutRequest{call, reply}
		return reply
	}
	bus.onCloseHold = func(path dbus.ObjectPath) { f.events <- "close " + string(path) }
	bus.onAnswer = func() { f.events <- "answer" }
	d.quit = func() {
		if !d.shouldQuit() {
			t.Error("Wails did not allow the agreed system quit")
		}
		f.events <- "quit"
	}
	id, done := make(chan string, 1), make(chan struct{})
	go func() {
		defer close(done)
		id <- currentGoroutine()
		_ = m.run(ctx, bus.connect, now, observe, slog.New(slog.NewTextHandler(f.log, nil)))
	}()
	t.Cleanup(func() { cancel(); <-done })
	f.root = <-id
	<-bus.createdSession
	return f
}

func (f logoutFixture) request(t *testing.T, reason string) logoutRequest {
	t.Helper()
	select {
	case r := <-f.requests:
		if r.peer != fakePortalOwner || r.path != portalDesktop || len(r.args) != 3 ||
			r.args[0] != "" || r.args[1] != uint32(1) ||
			r.args[2].(map[string]dbus.Variant)["reason"].Value() != reason {
			t.Fatalf("wrong Inhibit destination, flags, or reason: %+v", r.fakePortalCall)
		}
		return r
	default:
		t.Fatal("missing logout hold request")
		return logoutRequest{}
	}
}

func (f logoutFixture) first(t *testing.T) logoutRequest {
	t.Helper()
	return f.request(t, "Fixture App is checking its windows")
}

func (f logoutFixture) assertEvents(t *testing.T, want ...string) {
	t.Helper()
	var got []string
	for len(f.events) != 0 {
		got = append(got, <-f.events)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("portal and quit order = %q, want %q", got, want)
	}
}

func (f logoutFixture) vote(t *testing.T, kind, reason string) {
	t.Helper()
	id := closeRequestAt(t, f.window, 0, closeSystemQuit).ID
	if err := newPageDesktop(f.d).AnswerClose(closeCaller(t, f.window), closeAnswer{ID: id, Kind: kind, Reason: reason}); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

type logoutClock struct {
	mu     sync.Mutex
	at     time.Time
	timers map[*func()]time.Time
}

func (c *logoutClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *logoutClock) after(delay time.Duration, run func()) func() bool {
	c.mu.Lock()
	c.timers[&run] = c.at.Add(delay)
	c.mu.Unlock()
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		_, pending := c.timers[&run]
		delete(c.timers, &run)
		return pending
	}
}

func (c *logoutClock) advance(delta time.Duration) {
	c.mu.Lock()
	c.at = c.at.Add(delta)
	var ready []func()
	for run, at := range c.timers {
		if !c.at.Before(at) {
			ready = append(ready, *run)
			delete(c.timers, run)
		}
	}
	c.mu.Unlock()
	for _, run := range ready {
		run()
	}
}

func TestQueryEndAnswersWhileTheVoteWaitsForTheWindowLock(t *testing.T) {
	assertLogoutAnswerDeadline(t, true)
}

func TestQueryEndAnswersWithinOneSecond(t *testing.T) {
	assertLogoutAnswerDeadline(t, false)
}

func assertLogoutAnswerDeadline(t *testing.T, locked bool) {
	t.Helper()
	for _, variant := range []string{"prompt", "late", "error", "never"} {
		t.Run(variant, func(t *testing.T) {
			clock := &logoutClock{at: time.Unix(1, 0), timers: make(map[*func()]time.Time)}
			f := startLogoutFixture(t, clock.now, clock.after, nil)
			vote := make(chan struct{}, 1)
			f.window.onScript = func() { vote <- struct{}{} }
			release := func() {}
			if locked {
				f.d.mu.Lock()
				release = sync.OnceFunc(f.d.mu.Unlock)
				defer release()
			}
			settle := func() { waitPortalQuiescence(f.root) }
			received := clock.now()
			f.bus.emit(stateSignal(fakePortalOwner, f.session, sessionQueryEnd))
			settle()
			r := f.first(t)
			switch variant {
			case "prompt":
				r.returnHandle(firstLogoutHold)
			case "error":
				r.fail()
			}
			settle()
			if variant == "late" || variant == "never" {
				clock.advance(portalHoldTime - time.Millisecond)
				settle()
				f.assertEvents(t)
				clock.advance(time.Millisecond)
				settle()
				f.assertEvents(t, "answer")
				if variant == "late" {
					r.returnHandle(firstLogoutHold)
					settle()
					f.assertEvents(t, "close "+string(firstLogoutHold))
				}
			} else {
				f.assertEvents(t, "answer")
			}
			clock.advance(time.Second + time.Millisecond)
			settle()
			got := f.bus.responses()
			if len(got) != 1 || !got[0].sent.Before(received.Add(portalAckTime)) || f.bus.ctx.Err() != nil {
				t.Fatalf("Query End missed the receipt deadline: %v, bus %v", got, f.bus.ctx.Err())
			}
			if locked && len(vote) != 0 {
				t.Fatal("the window voted through a held Desktop.mu")
			}
			release()
			settle()
			select {
			case <-vote:
				closeRequestAt(t, f.window, 0, closeSystemQuit)
			default:
				t.Fatal("no system quit vote after Desktop.mu was released")
			}
		})
	}
}

func TestEarlyAgreementStillAnswersQueryEnd(t *testing.T) {
	for _, ending := range []string{"sent", "write failure", "connection lost", "overflow"} {
		t.Run(ending, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var park chan struct{}
				f := startLogoutFixture(t, time.Now, nil, func(portalStateChange) {
					if park != nil {
						<-park
					}
				})
				attempt := make(chan struct{}, 1)
				if ending != "sent" {
					f.bus.onResponseSend = func() error {
						attempt <- struct{}{}
						if ending == "write failure" {
							return syscall.EPIPE
						}
						<-f.bus.ctx.Done()
						return f.bus.ctx.Err()
					}
				}
				second := openFixture(t, f.d, "editor", "second", nil)
				f.state(sessionQueryEnd)
				r := f.first(t)
				f.assertEvents(t)
				submitCloseAnswer(t, f.d, second, closeRequestAt(t, second, 0, closeSystemQuit).ID, "allow")
				f.vote(t, "allow", "")
				if ending == "sent" {
					f.assertEvents(t, "answer")
					r.returnHandle(firstLogoutHold)
					synctest.Wait()
					f.assertEvents(t, "close "+string(firstLogoutHold), "quit")
					return
				}
				select {
				case <-attempt:
				default:
					t.Fatal("agreement skipped the owed QueryEndResponse attempt")
				}
				switch ending {
				case "connection lost":
					f.assertEvents(t)
					f.bus.disconnect()
				case "overflow":
					f.assertEvents(t)
					park = make(chan struct{})
					defer closeUnlessClosed(park)
					f.state(sessionQueryEnd) // Hold the listener on a duplicate.
					for range portalQueueSize + 1 {
						f.bus.emit(stateSignal(fakePortalOwner, f.session, sessionQueryEnd))
					}
					close(park)
				}
				synctest.Wait()
				f.assertEvents(t, "quit")
			})
		})
	}
}

func TestEarlyAgreementSurvivesLossBeforeTheAnswerWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var dispatch chan struct{}
		f := startLogoutFixture(t, time.Now, nil, func(portalStateChange) {
			if dispatch != nil {
				<-dispatch
			}
		})
		f.state(sessionQueryEnd)
		f.first(t)
		resume := make(chan struct{})
		defer closeUnlessClosed(resume)
		f.bus.nextObject = func() { <-resume }
		f.vote(t, "allow", "")
		f.assertEvents(t)
		dispatch = make(chan struct{})
		defer closeUnlessClosed(dispatch)
		f.state(sessionQueryEnd)
		f.bus.disconnect()
		close(resume)
		synctest.Wait()
		f.assertEvents(t, "quit")
		if f.ctx.Err() == nil || f.round != nil {
			t.Fatal("the owed answer did not go through monitor retirement")
		}
	})
}

func TestQueryEndAsksWithTheSystemKind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		beginQuit(t, f.d)
		old := closeRequestAt(t, f.window, 0, closeAppQuit)
		f.state(sessionQueryEnd)
		current := closeRequestAt(t, f.window, 1, closeSystemQuit)
		f.state(sessionQueryEnd) // A duplicate joins the first round.
		f.first(t).returnHandle(firstLogoutHold)
		submitCloseAnswer(t, f.d, f.window, old.ID, "allow")
		synctest.Wait()
		f.assertEvents(t, "answer")
		if current.ID <= old.ID || len(f.window.scripts) != 2 || len(f.requests) != 0 || f.d.quitCommitted {
			t.Fatal("duplicate Query End or old app vote changed the system vote")
		}
	})
}

func TestUnestablishedHoldClaimsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		f.state(sessionQueryEnd)
		f.first(t).fail()
		f.vote(t, "refuse", "still saving")
		f.request(t, "still saving").fail()
		synctest.Wait()
		f.assertEvents(t, "answer")
		if !strings.Contains(f.log.String(), "refusal could not hold logout") || !strings.Contains(f.log.String(), "still saving") {
			t.Fatalf("unestablished refusal log missing: %s", f.log)
		}
	})
}

func TestSystemQuitAgreementReleasesAndQuits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		f.state(sessionQueryEnd)
		f.first(t).returnHandle(firstLogoutHold)
		synctest.Wait()
		f.assertEvents(t, "answer")
		f.vote(t, "allow", "")
		f.assertEvents(t, "close "+string(firstLogoutHold), "quit")
	})
}

func TestSystemQuitAdmissionWhileAcknowledgementPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		write := newShortAnswer()
		defer write.release()
		raw := &testPortalSocket{writable: true}
		f.bus.socket = write.socket(raw)
		f.state(sessionQueryEnd)
		f.first(t).returnHandle(firstLogoutHold)
		synctest.Wait()
		write.assertPending(t)
		f.vote(t, "allow", "")
		if _, err := f.d.Open("editor", "new", nil); err == nil {
			t.Fatal("admitted a window after agreement")
		}
		f.window.Close()
		if f.d.shouldQuit() || f.window.closes != 0 {
			t.Fatal("Wails could close a window or quit while the answer was pending")
		}
		f.assertEvents(t)
		write.release()
		synctest.Wait()
		f.assertEvents(t, "answer", "close "+string(firstLogoutHold), "quit")
	})
}

func TestDisconnectedMonitorDoesNotQuitWithoutAgreement(t *testing.T) {
	for _, refused := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			f := startLogoutFixture(t, time.Now, nil, nil)
			f.state(sessionQueryEnd)
			f.first(t) // The answer is still owed.
			old := closeRequestAt(t, f.window, 0, closeSystemQuit)
			if refused {
				f.vote(t, "refuse", "still saving")
			}
			f.bus.disconnect()
			synctest.Wait()
			submitCloseAnswer(t, f.d, f.window, old.ID, "allow")
			synctest.Wait()
			f.assertEvents(t)
			if f.d.quitCommitted || f.d.quitRound != nil {
				t.Fatal("a retired, unagreed round retained quit admission")
			}
			if logged := strings.Contains(f.log.String(), "refusal could not hold logout"); logged != refused {
				t.Fatalf("wrong refusal log after losing transport: %s", f.log)
			}
			beginQuit(t, f.d)
			closeRequestAt(t, f.window, 1, closeAppQuit)
		})
	}
}

func TestRefusalReasonTakesASecondHold(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			f := startLogoutFixture(t, time.Now, nil, nil)
			f.state(sessionQueryEnd)
			f.first(t).returnHandle(firstLogoutHold)
			reason := "still saving"
			if timeout {
				advancePortalTime(10 * time.Second)
				reason = "window did not answer before the quit timeout"
			} else {
				f.vote(t, "refuse", reason)
			}
			r := f.request(t, reason)
			f.assertEvents(t, "answer")
			r.returnHandle(secondLogoutHold)
			synctest.Wait()
			f.assertEvents(t, "close "+string(firstLogoutHold))
			f.state(sessionRunning)
			f.assertEvents(t, "close "+string(secondLogoutHold))
		})
	}
}

func TestRefusalKeepsTheFirstHoldWhenTheSecondFails(t *testing.T) {
	for _, variant := range []string{"error", "late", "never"} {
		t.Run(variant, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := startLogoutFixture(t, time.Now, nil, nil)
				f.state(sessionQueryEnd)
				f.first(t).returnHandle(firstLogoutHold)
				f.vote(t, "refuse", "still saving")
				r := f.request(t, "still saving")
				advancePortalTime(portalHoldTime - time.Millisecond)
				f.assertEvents(t, "answer")
				if variant == "error" {
					r.fail()
				}
				advancePortalTime(2 * time.Millisecond)
				f.assertEvents(t)
				if variant == "late" {
					r.returnHandle(secondLogoutHold)
					synctest.Wait()
					f.assertEvents(t, "close "+string(secondLogoutHold))
				}
				f.state(sessionEnding)
				f.assertEvents(t, "close "+string(firstLogoutHold))
			})
		})
	}
}

func TestLateHoldHandleIsClosed(t *testing.T) {
	for _, state := range []uint32{sessionRunning, sessionEnding} {
		synctest.Test(t, func(t *testing.T) {
			f := startLogoutFixture(t, time.Now, nil, nil)
			f.state(sessionQueryEnd)
			r := f.first(t)
			f.state(state)
			r.returnHandle(firstLogoutHold)
			synctest.Wait()
			f.assertEvents(t, "close "+string(firstLogoutHold))
		})
	}
}

func TestLateHoldClosesWhileTheAnswerWriteIsPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		write := newShortAnswer()
		defer write.release()
		f.bus.socket = write.socket(&testPortalSocket{writable: true})
		f.state(sessionQueryEnd)
		r := f.first(t)
		advancePortalTime(portalHoldTime + time.Millisecond)
		write.assertPending(t)
		r.returnHandle(firstLogoutHold)
		synctest.Wait()
		f.assertEvents(t, "close "+string(firstLogoutHold))
		write.release()
		synctest.Wait()
		f.assertEvents(t, "answer")
	})
}

func TestWindowAnswerAfterRunningIsIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		f.state(sessionQueryEnd)
		f.first(t).returnHandle(firstLogoutHold)
		synctest.Wait()
		stale := closeRequestAt(t, f.window, 0, closeSystemQuit)
		f.state(sessionRunning)
		f.state(sessionQueryEnd)
		f.first(t).returnHandle(secondLogoutHold)
		submitCloseAnswer(t, f.d, f.window, stale.ID, "allow")
		synctest.Wait()
		f.assertEvents(t, "answer", "close "+string(firstLogoutHold), "answer")
		if f.d.quitCommitted {
			t.Fatal("a retired window vote committed the successor")
		}
	})
}

func TestInvalidTeardownSignalsKeepTheRefusalHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := startLogoutFixture(t, time.Now, nil, nil)
		f.state(sessionQueryEnd)
		f.first(t).returnHandle(firstLogoutHold)
		f.vote(t, "refuse", "still saving")
		f.request(t, "still saving").returnHandle(secondLogoutHold)
		synctest.Wait()
		f.assertEvents(t, "answer", "close "+string(firstLogoutHold))
		wrongOwner := closedSignal(f.session)
		wrongOwner.Sender = ":1.42"
		spoofedChange := ownerChange(sessionPortal, fakePortalOwner, ":1.42")
		spoofedChange.Sender = ":1.42"
		for _, signal := range []*dbus.Signal{
			wrongOwner, closedSignal(f.session + "_other"), spoofedChange,
			ownerChange(sessionPortal, ":1.42", ""), ownerChange("org.example.Other", fakePortalOwner, ""),
			stateSignal(":1.42", f.session, sessionRunning), stateSignal(fakePortalOwner, f.session+"_other", sessionEnding),
		} {
			f.bus.emit(signal)
		}
		synctest.Wait()
		f.assertEvents(t)
		if f.bus.ctx.Err() != nil {
			t.Fatal("invalid teardown signal disconnected the monitor")
		}
		f.state(sessionRunning)
		f.assertEvents(t, "close "+string(secondLogoutHold))
	})
}

func TestSystemQuitRetiredQueryEndCannotAcknowledgeItsSuccessor(t *testing.T) {
	for _, state := range []uint32{sessionRunning, sessionEnding} {
		synctest.Test(t, func(t *testing.T) {
			f := startLogoutFixture(t, time.Now, nil, nil)
			f.state(sessionQueryEnd)
			old := f.first(t)
			f.state(state)
			f.assertEvents(t)
			f.state(sessionQueryEnd)
			f.first(t).returnHandle(secondLogoutHold)
			synctest.Wait()
			f.assertEvents(t, "answer")
			old.returnHandle(firstLogoutHold)
			advancePortalTime(time.Second)
			f.assertEvents(t, "close "+string(firstLogoutHold))
			if f.bus.ctx.Err() != nil || len(f.bus.responses()) != 1 {
				t.Fatal("a retired hold interfered with the successor's answer")
			}
		})
	}
}
