package desktop

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	fakePortalOwner = ":1.19"
	firstHold       = dbus.ObjectPath(portalDesktop + "/request/1_7/first")
	secondHold      = dbus.ObjectPath(portalDesktop + "/request/1_7/second")
)

type manualPortalTimer struct {
	deadline time.Time
	run      func()
}

type manualPortalClock struct {
	mu     sync.Mutex
	at     time.Time
	timers map[*manualPortalTimer]bool
}

func (c *manualPortalClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *manualPortalClock) after(delay time.Duration, run func()) func() bool {
	c.mu.Lock()
	timer := &manualPortalTimer{deadline: c.at.Add(delay), run: run}
	c.timers[timer] = true
	c.mu.Unlock()
	return func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		pending := c.timers[timer]
		delete(c.timers, timer)
		return pending
	}
}

func (c *manualPortalClock) advance(delta time.Duration) {
	c.mu.Lock()
	c.at = c.at.Add(delta)
	var due []func()
	for timer := range c.timers {
		if !timer.deadline.After(c.at) {
			due = append(due, timer.run)
			delete(c.timers, timer)
		}
	}
	c.mu.Unlock()
	for _, run := range due {
		run()
	}
	synctest.Wait()
}

type fakeHoldCall struct {
	flags  uint32
	reason string
	reply  chan *dbus.Call
}

type fakePortalCall struct {
	method, peer string
	path         dbus.ObjectPath
	args         []any
	at           time.Time
}

type fakeSessionBus struct {
	clock                  *manualPortalClock
	signals                chan<- *dbus.Signal
	holds                  chan fakeHoldCall
	version                uint32
	missing, badMonitor    bool
	badSession, earlyQuery bool

	mu             sync.Mutex
	calls          []fakePortalCall
	closed         bool
	nextObject     func()
	onResponseSend func()
	monitorReply   chan *dbus.Signal
}

func (b *fakeSessionBus) Names() []string              { return []string{":1.7"} }
func (b *fakeSessionBus) Signal(s chan<- *dbus.Signal) { b.signals = s }
func (*fakeSessionBus) AddMatchSignalContext(context.Context, ...dbus.MatchOption) error {
	return nil
}
func (b *fakeSessionBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	return nil
}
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

func (o *fakeSessionObject) CallWithContext(ctx context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	b := o.bus
	b.mu.Lock()
	b.calls = append(b.calls, fakePortalCall{method, o.peer, o.path, args, b.clock.now()})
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
			b.signals <- stateSignal(fakePortalOwner, dbus.ObjectPath(session), sessionQueryEnd)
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
			b.signals <- response
		}
		return &dbus.Call{Body: []any{handle}}
	case portalInhibit + ".Inhibit":
		hold := fakeHoldCall{flags: args[1].(uint32), reason: args[2].(map[string]dbus.Variant)["reason"].Value().(string),
			reply: make(chan *dbus.Call, 1)}
		b.holds <- hold
		select {
		case result := <-hold.reply:
			return result
		case <-ctx.Done():
			return &dbus.Call{Err: ctx.Err()}
		}
	case portalInhibit + ".QueryEndResponse", portalRequest + ".Close":
		return &dbus.Call{}
	default:
		return &dbus.Call{Err: errors.New("unexpected method " + method)}
	}
}

func (o *fakeSessionObject) GoWithContext(ctx context.Context, method string, flags dbus.Flags, _ chan *dbus.Call, args ...any) *dbus.Call {
	if method == portalInhibit+".QueryEndResponse" && o.bus.onResponseSend != nil {
		o.bus.onResponseSend()
	}
	call := o.CallWithContext(ctx, method, flags, args...)
	call.Done = make(chan *dbus.Call, 1)
	call.Done <- call
	return call
}

func stateSignal(sender string, session dbus.ObjectPath, state uint32) *dbus.Signal {
	return &dbus.Signal{Sender: sender, Path: portalDesktop, Name: portalInhibit + ".StateChanged",
		Body: []any{session, map[string]dbus.Variant{"session-state": dbus.MakeVariant(state)}}}
}

type systemQuitFixture struct {
	*systemQuitMonitor
	bus           *fakeSessionBus
	time          *manualPortalClock
	first, second *fakeWindow
	logs          *bytes.Buffer
	cancel        context.CancelFunc
}

func newSystemQuitFixture(t *testing.T, setup func(*fakeSessionBus)) (*systemQuitFixture, error) {
	t.Helper()
	d, first, second := quitFixture(t)
	d.options.Name = "Example Editor"
	ctx, cancel := context.WithCancel(t.Context())
	d.lifetime = ctx
	t.Cleanup(cancel)
	clock := &manualPortalClock{timers: make(map[*manualPortalTimer]bool)}
	d.closeTimer = clock.after
	bus := &fakeSessionBus{clock: clock, holds: make(chan fakeHoldCall, 8), version: 3}
	if setup != nil {
		setup(bus)
	}
	logs := new(bytes.Buffer)
	m, err := openSystemQuitMonitor(d, bus, systemQuitClock{clock.now, clock.after}, slog.New(slog.NewTextHandler(logs, nil)))
	f := &systemQuitFixture{m, bus, clock, first, second, logs, cancel}
	if err == nil {
		go m.listen()
	}
	return f, err
}

func withSystemQuit(t *testing.T, test func(*testing.T, *systemQuitFixture)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		f, err := newSystemQuitFixture(t, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer f.cancel()
		test(t, f)
	})
}

func (f *systemQuitFixture) state(state uint32) {
	f.bus.signals <- stateSignal(fakePortalOwner, f.session, state)
	synctest.Wait()
}

func (f *systemQuitFixture) holdCall(t *testing.T) fakeHoldCall {
	t.Helper()
	select {
	case h := <-f.bus.holds:
		if h.flags != 1 {
			t.Fatalf("Inhibit flags = %d, want logout (1)", h.flags)
		}
		return h
	default:
		t.Fatal("no logout hold requested")
		return fakeHoldCall{}
	}
}

func (h fakeHoldCall) returns(handle dbus.ObjectPath) {
	h.reply <- &dbus.Call{Body: []any{handle}}
	synctest.Wait()
}

func (h fakeHoldCall) fails() {
	h.reply <- &dbus.Call{Err: errors.New("portal rejected Inhibit")}
	synctest.Wait()
}

func (f *systemQuitFixture) answer(t *testing.T, w *fakeWindow, kind, reason string) {
	t.Helper()
	request := closeRequestAt(t, w, len(w.scripts)-1, closeSystemQuit)
	if err := newPageDesktop(f.d).AnswerClose(closeCaller(t, w), closeAnswer{ID: request.ID, Kind: kind, Reason: reason}); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

func (f *systemQuitFixture) wantCloses(t *testing.T, handles ...dbus.ObjectPath) {
	t.Helper()
	calls := f.bus.matching(portalRequest + ".Close")
	if len(calls) != len(handles) {
		t.Fatalf("Request.Close calls = %v, want %v", calls, handles)
	}
	for i, call := range calls {
		if call.peer != fakePortalOwner || call.path != handles[i] {
			t.Fatalf("Request.Close[%d] = %s:%s, want %s:%s", i, call.peer, call.path, fakePortalOwner, handles[i])
		}
	}
}

func TestQueryEndAsksWithTheSystemKind(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.state(sessionQueryEnd)
		closeRequestAt(t, f.first, 0, closeSystemQuit)
		closeRequestAt(t, f.second, 0, closeSystemQuit)
		first := f.holdCall(t)
		if !strings.Contains(first.reason, f.d.options.Name) || !strings.Contains(first.reason, "checking") {
			t.Fatalf("first logout reason does not name the app and purpose: %q", first.reason)
		}
		first.returns(firstHold)
		f.state(sessionQueryEnd)
		if len(f.bus.holds) != 0 || len(f.first.scripts) != 1 || len(f.second.scripts) != 1 ||
			len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
			t.Fatal("duplicate Query End did not join the active round")
		}
	})
}

func TestQueryEndAnswersWithinOneSecond(t *testing.T) {
	for _, reply := range []string{"prompt", "late", "error", "never"} {
		t.Run(reply, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
				// Neither a pending page vote nor a blocked dispatch can delay the portal response.
				unblock := make(chan struct{})
				f.first.onScript = func() { <-unblock }
				defer close(unblock)
				start := f.time.now()
				f.state(sessionQueryEnd)
				h := f.holdCall(t)
				switch reply {
				case "prompt":
					h.returns(firstHold)
				case "error":
					h.fails()
				default:
					f.time.advance(499 * time.Millisecond)
					if len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 0 {
						t.Fatal("Query End responded before the pending hold's 500 ms bound")
					}
					f.time.advance(time.Millisecond)
					if reply == "late" {
						f.time.advance(time.Millisecond)
						h.returns(firstHold)
					}
				}
				calls := f.bus.matching(portalInhibit + ".QueryEndResponse")
				if len(calls) != 1 || calls[0].at.Sub(start) > 500*time.Millisecond ||
					calls[0].peer != fakePortalOwner || calls[0].path != portalDesktop ||
					len(calls[0].args) != 1 || calls[0].args[0] != f.session {
					t.Fatalf("Query End did not respond for its session within 500 ms (portal allows 1 s): %v", calls)
				}
				unblock <- struct{}{}
				synctest.Wait()
				closeRequestAt(t, f.first, 0, closeSystemQuit)
				closeRequestAt(t, f.second, 0, closeSystemQuit)
			})
		})
	}
}

func TestUnestablishedHoldClaimsNothing(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.state(sessionQueryEnd)
		f.holdCall(t).fails()
		f.time.advance(10 * time.Second) // An unanswered window is a refusal.
		second := f.holdCall(t)
		if !strings.Contains(second.reason, "did not answer before the quit timeout") {
			t.Fatalf("timeout reason not sent to portal: %q", second.reason)
		}
		second.fails()
		f.wantCloses(t)
		if f.first.closes != 0 || f.second.closes != 0 || !strings.Contains(f.logs.String(), "refusal could not hold logout") {
			t.Fatalf("unestablished holds were not logged as unable to hold logout: %s", f.logs)
		}
	})
}

func TestSystemQuitAgreementReleasesAndQuits(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		quit := f.d.quit
		f.d.quit = func() {
			f.wantCloses(t, firstHold)
			quit()
		}
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		f.answer(t, f.first, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("system quit committed before every window agreed")
		}
		f.answer(t, f.second, "allow", "")
		f.wantCloses(t, firstHold)
		if f.first.closes != 1 || f.second.closes != 1 {
			t.Fatal("agreement did not release and quit")
		}
	})
}

func TestRefusalReasonTakesASecondHold(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		const reason = "Saving edits"
		f.answer(t, f.second, "refuse", reason)
		second := f.holdCall(t)
		if second.reason != reason {
			t.Fatalf("second hold reason = %q, want %q", second.reason, reason)
		}
		f.wantCloses(t)
		second.returns(secondHold)
		f.wantCloses(t, firstHold)
		f.state(sessionQueryEnd)
		f.state(sessionRunning)
		f.wantCloses(t, firstHold, secondHold)
		if len(f.bus.holds) != 0 || f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("refusal quit the app or leaked a request after Running")
		}
	})
}

func TestRefusalKeepsTheFirstHoldWhenTheSecondFails(t *testing.T) {
	for _, late := range []bool{false, true} {
		name := "error"
		if late {
			name = "late"
		}
		t.Run(name, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
				f.state(sessionQueryEnd)
				f.holdCall(t).returns(firstHold)
				f.answer(t, f.first, "refuse", "Saving edits")
				second := f.holdCall(t)
				if late {
					f.time.advance(501 * time.Millisecond)
					second.returns(secondHold)
					f.wantCloses(t, secondHold)
				} else {
					second.fails()
					f.wantCloses(t)
				}
				f.state(sessionRunning)
				if late {
					f.wantCloses(t, secondHold, firstHold)
				} else {
					f.wantCloses(t, firstHold)
				}
			})
		})
	}
}

func TestLateHoldHandleIsClosed(t *testing.T) {
	for _, end := range []string{"deadline", "agreement", "Running", "Ending"} {
		t.Run(end, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
				f.state(sessionQueryEnd)
				h := f.holdCall(t)
				switch end {
				case "deadline":
					f.time.advance(501 * time.Millisecond)
				case "agreement":
					f.answer(t, f.first, "allow", "")
					f.answer(t, f.second, "allow", "")
				case "Running":
					f.state(sessionRunning)
				case "Ending":
					f.state(sessionEnding)
				}
				f.wantCloses(t)
				h.returns(firstHold)
				f.wantCloses(t, firstHold)
			})
		})
	}
}

func TestWindowAnswerAfterRunningIsIgnored(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		old := closeRequestAt(t, f.first, 0, closeSystemQuit)
		f.state(sessionRunning)
		f.answer(t, f.first, "allow", "")
		f.answer(t, f.second, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("window answers after Running quit the app")
		}
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		submitCloseAnswer(t, f.d, f.first, old.ID, "refuse")
		f.answer(t, f.second, "allow", "")
		if len(f.bus.holds) != 0 || f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("a stale window answer changed the new logout round")
		}
		f.answer(t, f.first, "allow", "")
		if f.first.closes != 1 || f.second.closes != 1 {
			t.Fatal("fresh window answer failed to resolve the round")
		}
	})
}

func TestStateChangedOnlyFromThePortal(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.bus.signals <- stateSignal(":1.99", f.session, sessionQueryEnd)
		f.bus.signals <- stateSignal(fakePortalOwner, f.session+"_other", sessionQueryEnd)
		synctest.Wait()
		if len(f.bus.holds) != 0 || len(f.first.scripts) != 0 {
			t.Fatal("untrusted sender or session started a system quit")
		}
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		f.bus.signals <- &dbus.Signal{Sender: busDaemon, Path: busDaemonPath, Name: busDaemon + ".NameOwnerChanged",
			Body: []any{sessionPortal, fakePortalOwner, ":1.99"}}
		synctest.Wait()
		if !f.bus.closed {
			t.Fatal("monitor bus survived a portal owner change")
		}
		f.answer(t, f.first, "allow", "")
		f.answer(t, f.second, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("portal owner change left the negotiation active")
		}
	})
}

func TestNoInhibitPortalMeansNoSystemRoute(t *testing.T) {
	for name, setup := range map[string]func(*fakeSessionBus){
		"missing":        func(b *fakeSessionBus) { b.missing = true },
		"old version":    func(b *fakeSessionBus) { b.version = 2 },
		"failed monitor": func(b *fakeSessionBus) { b.badMonitor, b.earlyQuery = true, true },
		"wrong handle":   func(b *fakeSessionBus) { b.badSession, b.earlyQuery = true, true },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f, err := newSystemQuitFixture(t, setup)
				defer f.cancel()
				synctest.Wait()
				if err == nil || f.systemQuitMonitor != nil || !f.bus.closed ||
					len(f.bus.holds) != 0 || len(f.first.scripts) != 0 || len(f.second.scripts) != 0 {
					t.Fatalf("unavailable monitor installed a route or leaked its bus: err=%v closed=%v", err, f.bus.closed)
				}
			})
		})
	}
}

func TestRetiredQueryEndCannotAcknowledgeItsSuccessor(t *testing.T) {
	for _, mode := range []string{"canceled timer", "timely reply", "late reply", "queued send"} {
		t.Run(mode, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
				method := portalInhibit + ".QueryEndResponse"
				f.bus.onResponseSend = func() {
					if f.d.mu.TryLock() {
						f.d.mu.Unlock()
						t.Error("acknowledgement send was not serialized with round retirement")
					}
				}
				f.state(sessionQueryEnd)
				a := f.holdCall(t)
				var timer *manualPortalTimer
				for candidate := range f.time.timers {
					if candidate.deadline.Equal(f.time.now().Add(500 * time.Millisecond)) {
						timer = candidate
					}
				}
				if timer == nil {
					t.Fatal("first hold did not have a deadline")
				}
				releaseSend := make(chan struct{})
				defer close(releaseSend)
				if mode == "queued send" {
					f.bus.nextObject = func() { <-releaseSend }
					a.returns(firstHold)
				}
				f.time.advance(250 * time.Millisecond)
				f.state(sessionRunning)
				f.state(sessionQueryEnd)
				b := f.holdCall(t)
				switch mode {
				case "canceled timer":
					if f.time.timers[timer] {
						t.Error("retiring the round did not cancel its first hold timer")
					}
					f.time.advance(250 * time.Millisecond)
					timer.run() // The scheduler may already have taken a timer's callback.
					synctest.Wait()
				case "late reply":
					f.time.advance(251 * time.Millisecond)
					a.returns(firstHold)
					f.wantCloses(t, firstHold)
				case "timely reply":
					a.returns(firstHold)
					f.wantCloses(t, firstHold)
				case "queued send":
					releaseSend <- struct{}{}
					synctest.Wait()
					f.wantCloses(t, firstHold)
				}
				if n := len(f.bus.matching(method)); n != 0 {
					t.Fatalf("retired round acknowledged its successor before the successor's reply or bound: %d responses", n)
				}
				if mode == "canceled timer" {
					f.time.advance(250 * time.Millisecond)
				} else {
					b.returns(secondHold)
				}
				if n := len(f.bus.matching(method)); n != 1 {
					t.Fatalf("successor sent %d acknowledgements, want exactly one", n)
				}
			})
		})
	}
}

func TestWailsStartupRegistersAndCreatesSystemQuitMonitor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := fixtureDesktop(t, Options{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		clock := &manualPortalClock{timers: make(map[*manualPortalTimer]bool)}
		bus := &fakeSessionBus{clock: clock, version: 3}
		var started func(*slog.Logger)
		startup := systemQuitStartup{
			onEvent: func(got *Desktop, event events.ApplicationEventType, run func(*slog.Logger)) {
				if got != d || d.lifetime != ctx || event != events.Common.ApplicationStarted {
					t.Error("monitor registered before Wails initialization or for the wrong event")
				}
				started = run
			},
			connect: func(context.Context) (sessionPortalBus, error) { return bus, nil },
			clock:   systemQuitClock{clock.now, clock.after},
		}
		err := d.startWails(func(d *Desktop) error { d.lifetime = ctx; return nil }, startup)
		if err != nil || started == nil {
			t.Fatalf("Wails startup did not register the system quit monitor callback: %v", err)
		}
		go started(slog.New(slog.DiscardHandler))
		synctest.Wait()
		if n := len(bus.matching(portalInhibit + ".CreateMonitor")); n != 1 {
			t.Fatalf("Wails startup sent %d CreateMonitor calls, want one", n)
		}
		cancel()
		synctest.Wait()
		if !bus.closed {
			t.Fatal("system quit monitor outlived Wails")
		}
	})
}

func TestInvalidTeardownSignalsKeepTheRefusalHold(t *testing.T) {
	for _, name := range []string{"Session.Closed", "NameOwnerChanged"} {
		t.Run(name, func(t *testing.T) {
			withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
				f.state(sessionQueryEnd)
				f.holdCall(t).returns(firstHold)
				f.answer(t, f.first, "refuse", "Saving edits")
				f.holdCall(t).returns(secondHold)
				sig := &dbus.Signal{Sender: ":1.99", Path: f.session, Name: portalSession + ".Closed"}
				if name == "NameOwnerChanged" {
					sig.Path, sig.Name = busDaemonPath, busDaemon+".NameOwnerChanged"
					sig.Body = []any{sessionPortal, fakePortalOwner, ""}
				}
				f.bus.signals <- sig
				synctest.Wait()
				if f.bus.closed || len(f.bus.matching(portalRequest+".Close")) != 1 {
					t.Fatal("invalid sender stopped the monitor or released the active refusal hold")
				}
				f.state(sessionRunning)
				f.wantCloses(t, firstHold, secondHold)
			})
		})
	}
}

func TestMonitorCreationWaitsForItsPortalResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := fixtureDesktop(t, Options{})
		d.lifetime = t.Context()
		clock := &manualPortalClock{timers: make(map[*manualPortalTimer]bool)}
		bus := &fakeSessionBus{clock: clock, version: 3, monitorReply: make(chan *dbus.Signal, 1)}
		type result struct {
			monitor *systemQuitMonitor
			err     error
		}
		done := make(chan result, 1)
		go func() {
			monitor, err := openSystemQuitMonitor(d, bus, systemQuitClock{clock.now, clock.after}, slog.New(slog.DiscardHandler))
			done <- result{monitor, err}
		}()
		synctest.Wait()
		select {
		case valid := <-bus.monitorReply:
			invalid := *valid
			invalid.Sender = ":1.99"
			bus.signals <- &invalid
			synctest.Wait()
			if len(done) != 0 || bus.closed {
				t.Fatal("invalid sender resolved monitor creation before the portal response")
			}
			bus.signals <- valid
			synctest.Wait()
			select {
			case got := <-done:
				if got.err != nil || got.monitor == nil {
					t.Fatalf("authenticated portal response did not establish the monitor: %v", got.err)
				}
				if err := got.monitor.bus.Close(); err != nil {
					t.Fatal(err)
				}
			default:
				t.Fatal("authenticated portal response did not resolve monitor creation")
			}
		default:
			t.Fatal("monitor setup did not send CreateMonitor")
		}
	})
}

func TestEarlyWindowDecisionWaitsForQueryEndResponse(t *testing.T) {
	t.Run("refusal", func(t *testing.T) {
		withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
			f.state(sessionQueryEnd)
			first := f.holdCall(t)
			const reason = "Saving edits before logout"
			f.answer(t, f.first, "refuse", reason)
			if len(f.bus.holds) != 0 {
				t.Fatal("early refusal requested its hold before Query End response")
			}
			first.returns(firstHold)
			second := f.holdCall(t)
			if second.reason != reason || len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
				t.Fatalf("early refusal lost its reason or ran before acknowledgement: %q", second.reason)
			}
			second.returns(secondHold)
			f.wantCloses(t, firstHold)
		})
	})
	t.Run("agreement", func(t *testing.T) {
		withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
			f.state(sessionQueryEnd)
			first := f.holdCall(t)
			quit := f.d.quit
			f.d.quit = func() {
				if len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
					t.Error("early agreement quit before Query End response")
				}
				quit()
			}
			f.answer(t, f.first, "allow", "")
			f.answer(t, f.second, "allow", "")
			if f.first.closes != 0 || f.second.closes != 0 {
				t.Fatal("early agreement bypassed the pending first response")
			}
			first.returns(firstHold)
			f.wantCloses(t, firstHold)
			if f.first.closes != 1 || f.second.closes != 1 {
				t.Fatal("early agreement did not quit after acknowledgement")
			}
		})
	})
}

func TestQueryEndSupersedesPendingAppQuit(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		beginQuit(t, f.d)
		old := closeRequestAt(t, f.first, 0, closeAppQuit)
		f.state(sessionQueryEnd)
		f.holdCall(t).returns(firstHold)
		fresh := closeRequestAt(t, f.first, 1, closeSystemQuit)
		closeRequestAt(t, f.second, 1, closeSystemQuit)
		submitCloseAnswer(t, f.d, f.first, old.ID, "allow")
		f.answer(t, f.second, "allow", "")
		if fresh.ID <= old.ID || f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("old app quit vote was accepted for the system quit")
		}
		f.answer(t, f.first, "allow", "")
		if f.first.closes != 1 || f.second.closes != 1 {
			t.Fatal("fresh system votes did not quit the app")
		}
	})
}

func TestNewerInhibitPortalOpensMonitor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, err := newSystemQuitFixture(t, func(b *fakeSessionBus) { b.version = 4 })
		defer f.cancel()
		if err != nil || f.systemQuitMonitor == nil || len(f.bus.matching(portalInhibit+".CreateMonitor")) != 1 {
			t.Fatalf("Inhibit version 4 did not open a monitor: %v", err)
		}
	})
}
