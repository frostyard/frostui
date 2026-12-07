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
)

const (
	fakePortalOwner = ":1.19"
	firstHold       = dbus.ObjectPath(portalDesktop + "/request/1_7/first")
	secondHold      = dbus.ObjectPath(portalDesktop + "/request/1_7/second")
)

func advancePortalTime(delta time.Duration) {
	<-time.After(delta) // synctest advances the production clock without wall time.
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
}

type fakeSessionBus struct {
	signals                chan<- *dbus.Signal
	holds                  chan fakeHoldCall
	version                uint32
	missing, badMonitor    bool
	badSession, earlyQuery bool
	ctx                    context.Context
	cancel                 context.CancelFunc

	mu             sync.Mutex
	calls          []fakePortalCall
	nextObject     func()
	onResponseSend func()
	monitorReply   chan *dbus.Signal
}

func (b *fakeSessionBus) Names() []string { return []string{":1.7"} }
func (b *fakeSessionBus) Signal(s chan<- *dbus.Signal) {
	b.signals = s
	b.ctx, b.cancel = context.WithCancel(context.Background())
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

func (o *fakeSessionObject) CallWithContext(ctx context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	b := o.bus
	b.mu.Lock()
	b.calls = append(b.calls, fakePortalCall{method, o.peer, o.path, args})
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
		case <-b.ctx.Done():
			return &dbus.Call{Err: b.ctx.Err()}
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
	done := make(chan *dbus.Call, 1)
	reply := &dbus.Call{Err: o.bus.ctx.Err()}
	if reply.Err == nil {
		reply = o.CallWithContext(ctx, method, flags, args...)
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
	bus           *fakeSessionBus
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
	bus := &fakeSessionBus{holds: make(chan fakeHoldCall, 8), version: 3}
	if setup != nil {
		setup(bus)
	}
	logs := new(bytes.Buffer)
	m, err := openSystemQuitMonitor(d, bus, slog.New(slog.NewTextHandler(logs, nil)))
	f := &systemQuitFixture{m, bus, first, second, logs, cancel}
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

func systemQuitCases(t *testing.T, cases []string, test func(*testing.T, *systemQuitFixture, string)) {
	t.Helper()
	for _, name := range cases {
		t.Run(name, func(t *testing.T) { withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) { test(t, f, name) }) })
	}
}

func (f *systemQuitFixture) state(state uint32) {
	f.bus.signals <- stateSignal(fakePortalOwner, f.session, state)
	synctest.Wait()
}

func (f *systemQuitFixture) query(t *testing.T) fakeHoldCall {
	t.Helper()
	f.state(sessionQueryEnd)
	return f.holdCall(t)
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
		beginQuit(t, f.d)
		old := closeRequestAt(t, f.first, 0, closeAppQuit)
		f.state(sessionQueryEnd)
		fresh := closeRequestAt(t, f.first, 1, closeSystemQuit)
		closeRequestAt(t, f.second, 1, closeSystemQuit)
		first := f.holdCall(t)
		if !strings.Contains(first.reason, f.d.options.Name) || !strings.Contains(first.reason, "checking") {
			t.Fatalf("first logout reason does not name the app and purpose: %q", first.reason)
		}
		first.returns(firstHold)
		f.state(sessionQueryEnd)
		if len(f.bus.holds) != 0 || len(f.first.scripts) != 2 || len(f.second.scripts) != 2 ||
			len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
			t.Fatal("duplicate Query End did not join the active round")
		}
		submitCloseAnswer(t, f.d, f.first, old.ID, "allow")
		f.answer(t, f.second, "allow", "")
		if fresh.ID <= old.ID || f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("old app quit vote was accepted for the system quit")
		}
	})
}

func TestQueryEndAnswersWithinOneSecond(t *testing.T) {
	systemQuitCases(t, []string{"prompt", "late", "error", "never"}, func(t *testing.T, f *systemQuitFixture, reply string) {
		// Neither a pending page vote nor a blocked dispatch can delay the portal response.
		unblock := make(chan struct{})
		f.first.onScript = func() { <-unblock }
		defer close(unblock)
		h := f.query(t)
		switch reply {
		case "prompt":
			h.returns(firstHold)
		case "error":
			h.fails()
		default:
			advancePortalTime(499 * time.Millisecond)
			if len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 0 {
				t.Fatal("Query End responded before the pending hold's 500 ms bound")
			}
			advancePortalTime(time.Millisecond)
			if reply == "late" {
				advancePortalTime(time.Millisecond)
				h.returns(firstHold)
			}
		}
		calls := f.bus.matching(portalInhibit + ".QueryEndResponse")
		if len(calls) != 1 || calls[0].peer != fakePortalOwner || calls[0].path != portalDesktop ||
			len(calls[0].args) != 1 || calls[0].args[0] != f.session {
			t.Fatalf("Query End did not respond for its session within 500 ms (portal allows 1 s): %v", calls)
		}
		unblock <- struct{}{}
		synctest.Wait()
		closeRequestAt(t, f.first, 0, closeSystemQuit)
		closeRequestAt(t, f.second, 0, closeSystemQuit)
	})
}

func TestUnestablishedHoldClaimsNothing(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.query(t).fails()
		advancePortalTime(10 * time.Second) // An unanswered window is a refusal.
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
			if len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
				t.Error("early agreement quit before Query End response")
			}
			if len(f.bus.matching(portalRequest+".Close")) != 1 {
				t.Error("agreement quit before closing the hold")
			}
			quit()
		}
		first := f.query(t)
		f.answer(t, f.first, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("system quit committed before every window agreed")
		}
		f.answer(t, f.second, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("early agreement bypassed the pending first response")
		}
		first.returns(firstHold)
		f.wantCloses(t, firstHold)
		if f.first.closes != 1 || f.second.closes != 1 {
			t.Fatal("agreement did not release and quit")
		}
	})
}

func TestRefusalReasonTakesASecondHold(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		first := f.query(t)
		const reason = "Saving edits"
		f.answer(t, f.second, "refuse", reason)
		if len(f.bus.holds) != 0 {
			t.Fatal("early refusal requested its hold before Query End response")
		}
		first.returns(firstHold)
		second := f.holdCall(t)
		if second.reason != reason || len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 1 {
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
	systemQuitCases(t, []string{"error", "late"}, func(t *testing.T, f *systemQuitFixture, name string) {
		f.query(t).returns(firstHold)
		f.answer(t, f.first, "refuse", "Saving edits")
		second := f.holdCall(t)
		var closed []dbus.ObjectPath
		if name == "late" {
			advancePortalTime(501 * time.Millisecond)
			second.returns(secondHold)
			closed = append(closed, secondHold)
		} else {
			second.fails()
		}
		f.wantCloses(t, closed...)
		f.state(sessionRunning)
		f.wantCloses(t, append(closed, firstHold)...)
	})
}

func TestLateHoldHandleIsClosed(t *testing.T) {
	systemQuitCases(t, []string{"deadline", "agreement", "Running", "Ending"}, func(t *testing.T, f *systemQuitFixture, end string) {
		h := f.query(t)
		switch end {
		case "deadline":
			advancePortalTime(501 * time.Millisecond)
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
}

func TestWindowAnswerAfterRunningIsIgnored(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		f.query(t).returns(firstHold)
		old := closeRequestAt(t, f.first, 0, closeSystemQuit)
		f.state(sessionRunning)
		f.answer(t, f.first, "allow", "")
		f.answer(t, f.second, "allow", "")
		if f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("window answers after Running quit the app")
		}
		f.query(t).returns(firstHold)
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
		f.query(t).returns(firstHold)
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
				if err == nil || f.systemQuitMonitor != nil || f.bus.Context().Err() == nil || len(f.first.scripts) != 0 {
					t.Fatalf("unavailable monitor installed a route or leaked its bus: %v", err)
				}
			})
		})
	}
}

func TestRetiredQueryEndCannotAcknowledgeItsSuccessor(t *testing.T) {
	systemQuitCases(t, []string{"canceled timer", "timely reply", "late reply", "queued send"}, func(t *testing.T, f *systemQuitFixture, mode string) {
		method := portalInhibit + ".QueryEndResponse"
		var timer func()
		var stopped bool
		f.after = func(delay time.Duration, run func()) func() bool {
			stop := portalAfter(delay, run)
			if timer != nil {
				return stop
			}
			timer = run
			return func() bool { stopped = true; return stop() }
		}
		a := f.query(t)
		if timer == nil {
			t.Fatal("first hold did not have a deadline")
		}
		releaseSend := make(chan struct{})
		defer close(releaseSend)
		if mode == "queued send" {
			f.bus.nextObject = func() { <-releaseSend }
			a.returns(firstHold)
		}
		advancePortalTime(250 * time.Millisecond)
		f.state(sessionRunning)
		b := f.query(t)
		if mode == "late reply" {
			advancePortalTime(251 * time.Millisecond)
		}
		switch mode {
		case "canceled timer":
			if !stopped {
				t.Error("retiring the round did not cancel its first hold timer")
			}
			advancePortalTime(250 * time.Millisecond)
			timer() // The scheduler may already have taken a timer's callback.
			synctest.Wait()
		case "late reply", "timely reply":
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
			advancePortalTime(250 * time.Millisecond)
		} else {
			b.returns(secondHold)
		}
		if n := len(f.bus.matching(method)); n != 1 {
			t.Fatalf("successor sent %d acknowledgements, want exactly one", n)
		}
	})
}

func TestStalledPortalWriteDoesNotBlockWindows(t *testing.T) {
	systemQuitCases(t, []string{"deadline", "retirement", "write failure", "disconnect"}, func(t *testing.T, f *systemQuitFixture, mode string) {
		release := make(chan struct{})
		defer close(release)
		quitDone, quit := make(chan struct{}, 1), f.d.quit
		f.d.quit = func() { quit(); quitDone <- struct{}{} }
		f.bus.onResponseSend = func() {
			select {
			case <-f.bus.Context().Done():
			case <-release:
			}
		}
		f.query(t).returns(firstHold)
		if !f.d.mu.TryLock() {
			t.Fatal("stalled portal write holds the window lock")
		}
		f.d.mu.Unlock()
		if f.d.shouldQuit() {
			t.Fatal("ShouldQuit bypassed window negotiation")
		}
		f.answer(t, f.first, "allow", "")
		f.answer(t, f.second, "allow", "")
		if f.d.shouldQuit() {
			t.Fatal("ShouldQuit bypassed the pending portal acknowledgement")
		}
		advancePortalTime(949 * time.Millisecond)
		if f.bus.Context().Err() != nil || len(quitDone) != 0 {
			t.Fatal("pending portal write disconnected early or let agreement quit")
		}
		switch mode {
		case "retirement":
			f.state(sessionRunning)
		case "deadline":
			advancePortalTime(time.Millisecond)
		case "write failure":
			f.bus.abort()
			synctest.Wait()
		case "disconnect":
			f.bus.signals <- &dbus.Signal{Sender: fakePortalOwner, Path: f.session, Name: portalSession + ".Closed"}
			synctest.Wait()
		}
		f.state(sessionQueryEnd)
		if f.bus.Context().Err() == nil || len(f.bus.holds) != 0 ||
			len(f.bus.matching(portalInhibit+".QueryEndResponse")) != 0 {
			t.Fatal("stalled write did not fail closed, or escaped into a later round")
		}
		if len(quitDone) != 1 {
			t.Fatal("transport failure discarded unanimous agreement")
		}
	})
}

func TestSystemQuitAdmissionWhileAcknowledgementPending(t *testing.T) {
	withSystemQuit(t, func(t *testing.T, f *systemQuitFixture) {
		hold := f.query(t)
		reserved, finish := make(chan *fakeWindow, 1), make(chan struct{})
		defer close(finish)
		restore := afterFixtureCreation(f.d, func(w *fakeWindow) { reserved <- w; <-finish })
		go func() { openFixture(t, f.d, "editor", "reserved", nil) }()
		third := <-reserved
		f.answer(t, f.first, "allow", "")
		f.answer(t, f.second, "allow", "")
		if f.d.quitCommitted {
			t.Fatal("quit committed while a prior Open was still reserved")
		}
		finish <- struct{}{}
		synctest.Wait()
		restore()
		f.answer(t, third, "allow", "")
		if w, err := f.d.Open("editor", "too-late", nil); w != nil || err == nil || err.Error() != "desktop is quitting" {
			t.Errorf("Open after commitment and before acknowledgement = %v, %v; want quitting error", w, err)
		}
		hold.returns(firstHold)
		if f.first.closes != 1 || f.second.closes != 1 {
			t.Fatal("reserved window agreement did not complete quit")
		}
	})
}

func TestDisconnectedMonitorDoesNotQuitWithoutAgreement(t *testing.T) {
	systemQuitCases(t, []string{"undecided", "refused"}, func(t *testing.T, f *systemQuitFixture, mode string) {
		f.query(t)
		if mode == "refused" {
			f.answer(t, f.first, "refuse", "Saving edits")
		}
		f.bus.abort()
		synctest.Wait()
		if f.d.quitCommitted || f.first.closes != 0 || f.second.closes != 0 {
			t.Fatal("monitor disconnect quit without unanimous agreement")
		}
	})
}

func TestQueryEndUsesReceiptDeadline(t *testing.T) {
	systemQuitCases(t, []string{"hold budget", "hold elapsed", "write budget", "expired"}, func(t *testing.T, f *systemQuitFixture, mode string) {
		f.d.mu.Lock()
		received := time.Now()
		elapsed := 400 * time.Millisecond
		switch mode {
		case "hold elapsed":
			elapsed = 700 * time.Millisecond
		case "expired":
			elapsed = portalAckTime
		}
		// Mutex waits cannot advance synctest time. Hold the lock through the
		// delay, then resume handling the signal with its original timestamp.
		advancePortalTime(elapsed)
		f.d.mu.Unlock()
		if mode == "write budget" {
			f.bus.onResponseSend = func() { <-f.bus.Context().Done() }
		}
		f.handleSignal(stateSignal(fakePortalOwner, f.session, sessionQueryEnd), received)
		if mode != "hold elapsed" {
			advancePortalTime(100 * time.Millisecond)
		} else {
			synctest.Wait()
		}
		sent := len(f.bus.matching(portalInhibit + ".QueryEndResponse"))
		switch mode {
		case "hold budget", "hold elapsed":
			if sent != 1 {
				t.Fatal("desktop lock delay extended the first hold past 500 ms from receipt")
			}
		case "write budget":
			advancePortalTime(450 * time.Millisecond)
			if f.bus.Context().Err() == nil {
				t.Fatal("desktop lock delay extended the write deadline past 950 ms from receipt")
			}
		case "expired":
			if sent != 0 || f.bus.Context().Err() == nil {
				t.Fatal("expired receipt started a fresh acknowledgement budget")
			}
		}
	})
}

func TestInvalidTeardownSignalsKeepTheRefusalHold(t *testing.T) {
	systemQuitCases(t, []string{"Session.Closed", "NameOwnerChanged"}, func(t *testing.T, f *systemQuitFixture, name string) {
		f.query(t).returns(firstHold)
		f.answer(t, f.first, "refuse", "Saving edits")
		f.holdCall(t).returns(secondHold)
		sig := &dbus.Signal{Sender: ":1.99", Path: f.session, Name: portalSession + ".Closed"}
		if name == "NameOwnerChanged" {
			sig.Path, sig.Name = busDaemonPath, busDaemon+".NameOwnerChanged"
			sig.Body = []any{sessionPortal, fakePortalOwner, ""}
		}
		f.bus.signals <- sig
		synctest.Wait()
		if f.bus.Context().Err() != nil || len(f.bus.matching(portalRequest+".Close")) != 1 {
			t.Fatal("invalid sender stopped the monitor or released the active refusal hold")
		}
		f.state(sessionRunning)
		f.wantCloses(t, firstHold, secondHold)
	})
}

func TestMonitorCreationWaitsForItsPortalResponse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &Desktop{lifetime: t.Context()}
		bus := &fakeSessionBus{version: 4, monitorReply: make(chan *dbus.Signal, 1)}
		done := make(chan error, 1)
		go func() {
			_, err := openSystemQuitMonitor(d, bus, slog.New(slog.DiscardHandler))
			done <- err
		}()
		synctest.Wait()
		if len(bus.monitorReply) != 1 {
			t.Fatal("Inhibit version 4 did not send CreateMonitor")
		}
		defer bus.abort()
		valid := <-bus.monitorReply
		invalid := *valid
		invalid.Sender = ":1.99"
		bus.signals <- &invalid
		synctest.Wait()
		if len(done) != 0 || bus.Context().Err() != nil {
			t.Fatal("invalid sender resolved monitor creation before the portal response")
		}
		bus.signals <- valid
		synctest.Wait()
		if len(done) == 0 {
			t.Fatal("authenticated portal response did not establish the monitor")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}
