package desktop

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const fakePortalOwner = ":1.19"

type fakePortalCall struct {
	method, peer string
	path         dbus.ObjectPath
	args         []any
	sent         time.Time
}

type fakeSessionBus struct {
	in                     portalIngress
	version                uint32
	missing, badMonitor    bool
	badSession, earlyQuery bool
	ctx                    context.Context
	cancel                 context.CancelFunc

	mu             sync.Mutex
	calls          []fakePortalCall
	nextObject     func()
	onResponseSend func()
	afterWrite     func()
	writeRecorded  chan struct{}
	createWait     <-chan struct{}
	createdSession chan dbus.ObjectPath
	monitorReply   chan *dbus.Signal
	now            func() time.Time
}

func (*fakeSessionBus) Names() []string { return []string{":1.7"} }
func (b *fakeSessionBus) init() {
	b.ctx, b.cancel = context.WithCancel(context.Background())
	b.in = portalIngress{b.now, make(chan receivedPortalSignal, 16), b.abort}
}
func (b *fakeSessionBus) signals() <-chan receivedPortalSignal { return b.in.queue }
func (b *fakeSessionBus) emit(sig *dbus.Signal) {
	b.in.enqueue(receivedPortalSignal{sig, b.now()})
}
func (b *fakeSessionBus) Context() context.Context { return b.ctx }
func (b *fakeSessionBus) abort()                   { b.cancel() }
func (*fakeSessionBus) AddMatchSignalContext(context.Context, ...dbus.MatchOption) error {
	return nil
}
func (b *fakeSessionBus) Close() error              { b.abort(); return nil }
func (b *fakeSessionBus) BusObject() dbus.BusObject { return b.Object(busDaemon, busDaemonPath) }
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
func (b *fakeSessionBus) matching(method string) []fakePortalCall {
	b.mu.Lock()
	defer b.mu.Unlock()
	var found []fakePortalCall
	for _, call := range b.calls {
		if call.method == method {
			found = append(found, call)
		}
	}
	return found
}

type fakeSessionObject struct {
	dbus.BusObject
	bus  *fakeSessionBus
	peer string
	path dbus.ObjectPath
}

func (o *fakeSessionObject) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	b := o.bus
	b.mu.Lock()
	b.calls = append(b.calls, fakePortalCall{method, o.peer, o.path, args, b.now()})
	b.mu.Unlock()
	switch method {
	case busDaemon + ".GetNameOwner":
		if b.missing {
			return &dbus.Call{Err: dbus.Error{Name: busDaemon + ".Error.NameHasNoOwner"}}
		}
		return &dbus.Call{Body: []any{fakePortalOwner}}
	case busDaemon + ".StartServiceByName":
		return &dbus.Call{Err: errors.New("no installed portal")}
	case busDaemon + ".Properties.Get":
		return &dbus.Call{Body: []any{dbus.MakeVariant(b.version)}}
	case portalInhibit + ".CreateMonitor":
		options := args[1].(map[string]dbus.Variant)
		handle := dbus.ObjectPath(portalDesktop + "/request/1_7/" + options["handle_token"].Value().(string))
		session := portalDesktop + "/session/1_7/" + options["session_handle_token"].Value().(string)
		if b.earlyQuery {
			b.emit(stateSignal(fakePortalOwner, dbus.ObjectPath(session), sessionQueryEnd))
		}
		if b.badSession {
			session += "_other"
		}
		var code uint32
		if b.badMonitor {
			code = 2
		}
		response := &dbus.Signal{Sender: o.peer, Path: handle, Name: portalRequest + ".Response",
			Body: []any{code, map[string]dbus.Variant{"session_handle": dbus.MakeVariant(session)}}}
		if b.monitorReply != nil {
			b.monitorReply <- response
		} else {
			b.emit(response)
		}
		if b.createdSession != nil {
			b.createdSession <- dbus.ObjectPath(session)
		}
		if b.createWait != nil {
			<-b.createWait
		}
		return &dbus.Call{Body: []any{handle}}
	case portalInhibit + ".QueryEndResponse":
		return &dbus.Call{}
	default:
		return &dbus.Call{Err: errors.New("unexpected method " + method)}
	}
}

func (b *fakeSessionBus) sendQueryEnd(ctx context.Context, portal dbus.BusObject, session dbus.ObjectPath, w *portalWrite) *dbus.Call {
	if b.onResponseSend != nil {
		b.onResponseSend()
	}
	done := make(chan *dbus.Call, 1)
	reply := &dbus.Call{Err: b.ctx.Err()}
	if reply.Err == nil && w.state.CompareAndSwap(writePending, writeComplete) {
		reply = portal.CallWithContext(ctx, portalInhibit+".QueryEndResponse", 0, session)
		if b.writeRecorded != nil {
			close(b.writeRecorded)
		}
		if b.afterWrite != nil {
			b.afterWrite()
		}
	}
	done <- reply
	return &dbus.Call{Done: done}
}

func stateSignal(sender string, session dbus.ObjectPath, state uint32) *dbus.Signal {
	return &dbus.Signal{Sender: sender, Path: portalDesktop, Name: portalInhibit + ".StateChanged",
		Body: []any{session, map[string]dbus.Variant{"session-state": dbus.MakeVariant(state)}}}
}

type systemQuitFixture struct {
	*systemQuitMonitor
	bus *fakeSessionBus
}

func newSystemQuitFixture(ctx context.Context, bus *fakeSessionBus) (systemQuitFixture, error) {
	bus.init()
	m, err := openSystemQuitMonitor(ctx, bus, slog.New(slog.DiscardHandler))
	return systemQuitFixture{m, bus}, err
}

func withSystemQuit(t *testing.T, test func(*testing.T, systemQuitFixture)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		f, err := newSystemQuitFixture(ctx, &fakeSessionBus{version: 3, now: time.Now})
		if err != nil {
			t.Fatal(err)
		}
		go f.listen()
		test(t, f)
	})
}

func (f systemQuitFixture) state(state uint32) {
	f.bus.emit(stateSignal(fakePortalOwner, f.session, state))
	synctest.Wait()
}

func (f systemQuitFixture) responses() []fakePortalCall {
	return f.bus.matching(portalInhibit + ".QueryEndResponse")
}

func advancePortalTime(delta time.Duration) {
	<-time.After(delta) // synctest advances the production clock without wall time.
	synctest.Wait()
}

func TestStateChangedOnlyFromThePortal(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f systemQuitFixture) {
		f.bus.emit(stateSignal(":1.99", f.session, sessionQueryEnd))
		f.bus.emit(stateSignal(fakePortalOwner, f.session+"_other", sessionQueryEnd))
		synctest.Wait()
		if n := len(f.responses()); n != 0 {
			t.Fatalf("untrusted sender or session got %d responses", n)
		}
		f.state(sessionQueryEnd)
		f.state(sessionQueryEnd)
		got := f.responses()
		if len(got) != 1 || got[0].peer != fakePortalOwner || got[0].path != portalDesktop ||
			len(got[0].args) != 1 || got[0].args[0] != f.session {
			t.Fatalf("want one reply to the owning portal for our session, got %+v", got)
		}
		if len(f.bus.matching(portalInhibit+".Inhibit")) != 0 {
			t.Fatal("monitor requested a logout hold")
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
		{name: "failed monitor", bus: &fakeSessionBus{version: 3, badMonitor: true, earlyQuery: true}},
		{name: "wrong handle", bus: &fakeSessionBus{version: 3, badSession: true, earlyQuery: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				tc.bus.now = time.Now
				f, err := newSystemQuitFixture(ctx, tc.bus)
				if tc.open {
					if err != nil {
						t.Fatal(err)
					}
					go f.listen()
					f.state(sessionQueryEnd)
					if len(f.responses()) != 1 {
						t.Fatal("supported portal version did not answer Query End")
					}
				} else if err == nil || f.systemQuitMonitor != nil || tc.bus.Context().Err() == nil || len(f.responses()) != 0 {
					t.Fatalf("unavailable monitor installed a route or leaked its bus: %v", err)
				}
			})
		})
	}
}

func TestMonitorCreationWaitsForItsPortalResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		bus := &fakeSessionBus{version: 4, monitorReply: make(chan *dbus.Signal, 1), now: time.Now}
		done := make(chan error, 1)
		go func() {
			_, err := newSystemQuitFixture(ctx, bus)
			done <- err
		}()
		synctest.Wait()
		if len(bus.monitorReply) != 1 {
			t.Fatal("Inhibit version 4 did not send CreateMonitor")
		}
		defer bus.abort()
		valid := <-bus.monitorReply
		foreign := *valid
		foreign.Sender = ":1.99"
		bus.emit(&foreign)
		other := *valid
		other.Path += "_other"
		bus.emit(&other)
		synctest.Wait()
		if len(done) != 0 || bus.Context().Err() != nil {
			t.Fatal("untrusted signal resolved monitor creation before the portal response")
		}
		bus.emit(valid)
		synctest.Wait()
		if len(done) == 0 {
			t.Fatal("authenticated portal response did not establish the monitor")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}

func TestMonitorTeardownOnlyFromThePortal(t *testing.T) {
	for _, name := range []string{"Session.Closed", "NameOwnerChanged", "connection lost"} {
		t.Run(name, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f systemQuitFixture) {
				sig := dbus.Signal{Sender: fakePortalOwner, Path: f.session, Name: portalSession + ".Closed"}
				if name == "NameOwnerChanged" {
					sig = dbus.Signal{Sender: busDaemon, Path: busDaemonPath, Name: busDaemon + ".NameOwnerChanged",
						Body: []any{sessionPortal, fakePortalOwner, ":1.20"}}
				}
				untrusted := sig
				untrusted.Sender = ":1.99"
				f.bus.emit(&untrusted)
				other := sig
				if name == "NameOwnerChanged" {
					other.Body = []any{sessionPortal, ":1.18", fakePortalOwner}
				} else {
					other.Path += "_other"
				}
				f.bus.emit(&other)
				f.state(sessionQueryEnd)
				if len(f.responses()) != 1 || f.bus.Context().Err() != nil {
					t.Fatal("untrusted teardown stopped the monitor")
				}
				if name == "connection lost" {
					f.bus.abort()
				} else {
					f.bus.emit(&sig)
				}
				synctest.Wait()
				f.state(sessionRunning)
				f.state(sessionQueryEnd)
				if len(f.responses()) != 1 || f.bus.Context().Err() == nil || f.round != nil {
					t.Fatal("monitor remained available after teardown")
				}
			})
		})
	}
}

func TestRetiredQueryEndCannotAcknowledgeItsSuccessor(t *testing.T) {
	for _, state := range []uint32{sessionRunning, sessionEnding} {
		withSystemQuit(t, func(t *testing.T, f systemQuitFixture) {
			release := make(chan struct{})
			defer close(release)
			f.bus.nextObject = func() { <-release }
			f.state(sessionQueryEnd)
			f.state(state)
			f.state(sessionQueryEnd)
			if len(f.responses()) != 1 {
				t.Fatal("successor did not answer while the retired send was queued")
			}
			release <- struct{}{}
			synctest.Wait()
			if n := len(f.responses()); n != 1 || f.bus.Context().Err() != nil {
				t.Fatalf("retired response affected its successor: %d responses, bus %v", n, f.bus.Context().Err())
			}
		})
	}
}

func TestStalledPortalWriteDoesNotBlockWindows(t *testing.T) {
	for _, name := range []string{"deadline", "retirement", "write failure", "disconnect"} {
		t.Run(name, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f systemQuitFixture) {
				f.bus.onResponseSend = func() { <-f.bus.Context().Done() }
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
					f.bus.abort()
				case "disconnect":
					f.bus.emit(&dbus.Signal{Sender: fakePortalOwner, Path: f.session, Name: portalSession + ".Closed"})
				}
				synctest.Wait()
				f.state(sessionQueryEnd)
				if f.bus.Context().Err() == nil || len(f.responses()) != 0 {
					t.Fatal("stalled write did not fail closed, or escaped into a later round")
				}
			})
		})
	}
}

func TestCompletedPortalWriteSurvivesRunning(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f systemQuitFixture) {
		release := make(chan struct{})
		defer close(release)
		var first atomic.Bool
		f.bus.afterWrite = func() {
			if first.CompareAndSwap(false, true) {
				<-release
			}
		}
		var expire func()
		f.after = func(delay time.Duration, run func()) func() bool {
			if expire == nil {
				expire = run
			}
			return portalAfter(delay, run)
		}
		f.state(sessionQueryEnd)
		if len(f.responses()) != 1 {
			t.Fatal("first answer did not reach the transport")
		}
		f.state(sessionRunning)
		expire() // An already-scheduled old timer can run after retirement.
		f.state(sessionQueryEnd)
		if len(f.responses()) != 2 || f.bus.Context().Err() != nil {
			t.Fatal("completed write or its old timer disconnected the successor")
		}
	})
}

type backpressuredPortalSocket struct {
	net.Conn
	deadline time.Time
	calls    int
	writable bool
}

func (s *backpressuredPortalSocket) SetWriteDeadline(deadline time.Time) error {
	s.deadline = deadline
	return nil
}
func (s *backpressuredPortalSocket) Write(p []byte) (int, error) {
	s.calls++
	if s.deadline.IsZero() {
		return 0, errors.New("missing write deadline")
	}
	if s.writable {
		return len(p), nil
	}
	<-time.After(time.Until(s.deadline))
	return 0, context.DeadlineExceeded
}

func TestPortalSocketBoundsBackpressure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		raw := &backpressuredPortalSocket{}
		var closed bool
		socket := &portalSocket{Conn: raw, close: func() error { closed = true; return nil }}
		start := time.Now()
		_, err := socket.Write([]byte("response"))
		if !closed || !errors.Is(err, context.DeadlineExceeded) || time.Since(start) >= portalAckTime {
			t.Fatalf("backpressure was not bounded: elapsed %v, closed %v, err %v", time.Since(start), closed, err)
		}
	})
}

func TestPortalSocketEnforcesAbsoluteDeadline(t *testing.T) {
	for _, delay := range []time.Duration{999 * time.Millisecond, time.Second} {
		t.Run(delay.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				raw := &backpressuredPortalSocket{}
				var closed bool
				socket := &portalSocket{Conn: raw, close: func() error { closed = true; return nil }}
				deadline := time.Now().Add(time.Second)
				socket.answer.Store(&portalWrite{deadline: deadline})
				// The response worker reached the transport late, and the
				// timer callback has not run.
				advancePortalTime(delay)
				_, err := socket.Write(portalFrame(dbus.TypeMethodCall))
				if !closed || !errors.Is(err, context.DeadlineExceeded) || !time.Now().Equal(deadline) {
					t.Fatalf("socket missed absolute deadline: %v, closed %v, err %v", time.Since(deadline), closed, err)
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
	frame := make([]byte, 16)
	frame[0], frame[1] = 'l', byte(kind)
	return frame
}

func TestPortalSocketOnlyCompletesTheAnswerWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		raw := &backpressuredPortalSocket{writable: true}
		socket := &portalSocket{Conn: raw}
		write := &portalWrite{deadline: time.Now().Add(time.Millisecond)}
		socket.answer.Store(write)
		if _, err := socket.Write(portalFrame(dbus.TypeMethodReply)); err != nil {
			t.Fatal(err)
		}
		if write.state.Load() != writePending || !raw.deadline.After(write.deadline) {
			t.Fatal("an unrelated peer reply used the answer's write state")
		}
		if _, err := socket.Write(portalFrame(dbus.TypeMethodCall)); err != nil {
			t.Fatal(err)
		}
		if write.state.Load() != writeComplete || !raw.deadline.Equal(write.deadline) {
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
				settle := make(chan struct{})
				release := sync.OnceFunc(func() { close(settle) })
				defer release()
				bus := &fakeSessionBus{version: 3, now: time.Now, createWait: settle, createdSession: make(chan dbus.ObjectPath, 1)}
				bus.init()
				d := &Desktop{lifetime: ctx}
				done := make(chan error, 1)
				go func() {
					done <- d.runSystemQuitMonitor(func(context.Context) (sessionPortalBus, error) { return bus, nil },
						slog.New(slog.DiscardHandler), time.Now)
				}()
				session := <-bus.createdSession
				received := time.Now()
				bus.in.receive(&dbus.Message{Type: dbus.TypeSignal, Headers: map[dbus.HeaderField]dbus.Variant{
					dbus.FieldSender: dbus.MakeVariant(fakePortalOwner), dbus.FieldPath: dbus.MakeVariant(dbus.ObjectPath(portalDesktop)),
					dbus.FieldInterface: dbus.MakeVariant(portalInhibit), dbus.FieldMember: dbus.MakeVariant("StateChanged"),
				}, Body: stateSignal(fakePortalOwner, session, sessionQueryEnd).Body})
				advancePortalTime(age)
				if len(bus.matching(portalInhibit+".QueryEndResponse")) != 0 {
					t.Fatal("answered Query End before monitor registration settled")
				}
				release()
				synctest.Wait()
				got := bus.matching(portalInhibit + ".QueryEndResponse")
				if age < time.Second {
					if len(got) != 1 || !got[0].sent.Before(received.Add(time.Second)) || bus.ctx.Err() != nil {
						t.Fatalf("queued 999 ms signal did not get a timely response: %+v, bus %v", got, bus.ctx.Err())
					}
				} else if len(got) != 0 || bus.ctx.Err() == nil {
					t.Fatal("signal queued for 1s started a fresh acknowledgement budget")
				}
				cancel()
				if err := <-done; err != nil {
					t.Fatal(err)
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
	bus := &fakeSessionBus{version: 3, now: now, createdSession: make(chan dbus.ObjectPath, 1), writeRecorded: make(chan struct{})}
	bus.init()
	done := make(chan error, 1)
	go func() {
		done <- d.runSystemQuitMonitor(func(context.Context) (sessionPortalBus, error) { return bus, nil },
			slog.New(slog.DiscardHandler), now)
	}()
	var finished bool
	defer func() {
		release()
		cancel()
		if !finished {
			<-done
		}
	}()
	deliver := func(session dbus.ObjectPath) { bus.emit(stateSignal(fakePortalOwner, session, sessionQueryEnd)) }
	var session dbus.ObjectPath
	stack := make([]byte, 4096)
checkpoint:
	for {
		select {
		case session = <-bus.createdSession:
			deliver(session)
		case <-bus.writeRecorded:
			break checkpoint
		case err := <-done:
			finished = true
			t.Fatalf("monitor exited before answering Query End: %v", err)
		default:
			// synctest.Wait cannot observe a goroutine parked on sync.Mutex.
			n := runtime.Stack(stack, true)
			if n == len(stack) {
				stack = make([]byte, len(stack)*2)
				continue
			}
			for trace := range bytes.SplitSeq(stack[:n], []byte("\n\n")) {
				if bytes.Contains(trace, []byte("[sync.Mutex.Lock]")) &&
					(bytes.Contains(trace, []byte("(*systemQuitMonitor).respond(")) ||
						bytes.Contains(trace, []byte("(*Desktop).runSystemQuitMonitor("))) {
					break checkpoint
				}
			}
			runtime.Gosched()
		}
	}
	elapsed.Store(int64(time.Second + time.Millisecond))
	got := bus.matching(portalInhibit + ".QueryEndResponse")
	if len(got) != 1 || !got[0].sent.Before(origin.Add(time.Second)) || bus.ctx.Err() != nil {
		t.Fatalf("Query End did not get a timely response while Desktop.mu was held: %d responses, bus %v", len(got), bus.ctx.Err())
	}
}
