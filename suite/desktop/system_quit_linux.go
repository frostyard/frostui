package desktop

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	sessionPortal = "org.freedesktop.portal.Desktop"
	portalDesktop = "/org/freedesktop/portal/desktop"
	portalInhibit = "org.freedesktop.portal.Inhibit"
	portalRequest = "org.freedesktop.portal.Request"
	portalSession = "org.freedesktop.portal.Session"
	busDaemon     = "org.freedesktop.DBus"
	busDaemonPath = "/org/freedesktop/DBus"

	portalSetupTime = 2 * time.Second
	portalQueueSize = 16
	portalAckTime   = time.Second
	portalHoldTime  = 500 * time.Millisecond
	portalWriteTime = 450 * time.Millisecond

	sessionRunning  uint32 = 1
	sessionQueryEnd uint32 = 2
	sessionEnding   uint32 = 3
)

var errPortalIngressFull = errors.New("session monitor ingress is full")

type sessionPortalBus interface {
	start() error
	BusObject() dbus.BusObject
	Object(string, dbus.ObjectPath) dbus.BusObject
	Names() []string
	AddMatchSignalContext(context.Context, ...dbus.MatchOption) error
	Context() context.Context
	sendQueryEnd(context.Context, dbus.BusObject, dbus.ObjectPath, *portalWrite) *dbus.Call
	sendPortalCall(context.Context, *portalCallWrite, dbus.ObjectPath, string, ...any) (*dbus.Call, error)
	Close() error
}

type portalConnection struct {
	*dbus.Conn
	socket  *portalSocket
	sending chan struct{}
}

// godbus closes its logical connection on a read error. The monitor alone
// owns the socket, including when a setup call is still using it.
type portalTransport struct{ *portalSocket }

func (portalTransport) Close() error { return nil }

func newPortalConnection(socket *portalSocket, receive func(*dbus.Message)) (*portalConnection, error) {
	conn, err := dbus.NewConn(portalTransport{socket}, dbus.WithIncomingInterceptor(receive))
	return &portalConnection{Conn: conn, socket: socket, sending: make(chan struct{}, 1)}, err
}

func (c *portalConnection) start() error {
	if err := c.Auth(nil); err != nil {
		return err
	}
	return c.Hello()
}

func (c *portalConnection) Close() error {
	err := c.socket.Close()
	if c.Conn != nil {
		err = errors.Join(err, c.Conn.Close())
	}
	return err
}

func (c *portalConnection) sendQueryEnd(ctx context.Context, portal dbus.BusObject, session dbus.ObjectPath, w *portalWrite) *dbus.Call {
	select {
	case c.sending <- struct{}{}:
		defer func() { <-c.sending }()
	case <-ctx.Done():
		done := make(chan *dbus.Call, 1)
		done <- &dbus.Call{Err: ctx.Err()}
		return &dbus.Call{Done: done}
	}
	// Serialize method writes so hold calls cannot pick up this answer.
	// The generic godbus transport encodes each message into one Write.
	c.socket.answer.Store(w)
	defer c.socket.answer.Store(nil)
	return portal.GoWithContext(ctx, portalInhibit+".QueryEndResponse", 0, nil, session)
}

// A hold can reply late, but its outgoing write has a separate deadline.
type portalCallWrite struct {
	owner    string
	deadline time.Time
	stop     func(error)
	sent     bool
	err      error
}

func (c *portalConnection) sendPortalCall(ctx context.Context, w *portalCallWrite, path dbus.ObjectPath, method string, args ...any) (*dbus.Call, error) {
	wait, cancel := context.WithDeadline(ctx, w.deadline)
	defer cancel()
	select {
	case c.sending <- struct{}{}:
		defer func() { <-c.sending }()
	case <-wait.Done():
		return nil, wait.Err()
	}
	if !time.Now().Before(w.deadline) {
		return nil, context.DeadlineExceeded
	}
	c.socket.call.Store(w)
	defer c.socket.call.Store(nil)
	call := c.Object(w.owner, path).GoWithContext(ctx, method, 0, nil, args...)
	// GoWithContext writes synchronously, but Call.Done tracks the peer's
	// reply as well. Only the socket can report whether the frame was sent.
	if !w.sent && w.err == nil {
		w.err = io.ErrShortWrite
	}
	return call, w.err
}

func portalAfter(delay time.Duration, run func()) func() bool {
	return time.AfterFunc(delay, run).Stop
}

type portalSocket struct {
	net.Conn
	answer atomic.Pointer[portalWrite]
	call   atomic.Pointer[portalCallWrite]
	ready  func(func(uintptr) bool) error
	send   func(uintptr, []byte) (int, error)
}

type portalWrite struct {
	monitor  *systemQuitMonitor
	deadline time.Time
	cancel   context.CancelFunc

	vote    *systemQuitVote
	agree   chan struct{}
	refusal chan string

	// Guarded by monitor.mu.
	started  bool
	complete bool
	retired  bool
	decided  bool
}

func (s *portalSocket) Write(p []byte) (int, error) {
	deadline := time.Now().Add(portalWriteTime)
	// Peer replies and errors must neither finish an answer nor inherit its deadline.
	var answer *portalWrite
	var call *portalCallWrite
	if len(p) >= 16 && p[1] == byte(dbus.TypeMethodCall) {
		answer, call = s.answer.Load(), s.call.Load()
	}
	if answer != nil && answer.deadline.Before(deadline) {
		deadline = answer.deadline
	}
	if call != nil && call.deadline.Before(deadline) {
		deadline = call.deadline
	}
	if err := s.SetWriteDeadline(deadline); err != nil {
		if call != nil {
			call.err = err
		}
		return 0, err
	}
	if answer != nil {
		return s.writeAnswer(p, answer, deadline)
	}
	n, err := s.Conn.Write(p)
	if call != nil {
		call.sent, call.err = n == len(p), err
		if n > 0 && n < len(p) {
			// A partial method cannot share the stream with another call.
			call.err = errors.Join(io.ErrShortWrite, err)
			call.stop(call.err)
		}
	}
	return n, err
}

func (s *portalSocket) writeAnswer(p []byte, w *portalWrite, deadline time.Time) (n int, err error) {
	pollErr := s.ready(func(fd uintptr) bool {
		for n < len(p) {
			// Each send is nonblocking. Release the lock between pieces and
			// before returning to the poller to wait for socket readiness.
			w.monitor.mu.Lock()
			if w.retired || !time.Now().Before(deadline) {
				w.monitor.mu.Unlock()
				err = context.DeadlineExceeded
				return true
			}
			k, sendErr := s.send(fd, p[n:])
			if k > 0 {
				n += k
			}
			if sendErr == nil && n == len(p) {
				w.complete = true
			}
			w.monitor.mu.Unlock()
			switch sendErr {
			case syscall.EINTR:
				continue
			case syscall.EAGAIN:
				return false
			case nil:
				if k > 0 {
					continue
				}
				err = io.ErrShortWrite
			default:
				err = sendErr
			}
			return true
		}
		return true
	})
	return n, errors.Join(err, pollErr)
}

func openSystemQuitBus(ctx context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
	raw, err := sessionPortalSocket(ctx)
	if err != nil {
		return nil, err
	}
	socketFD, ok := raw.(syscall.Conn)
	if !ok {
		return nil, errors.Join(errors.New("session bus socket has no raw connection"), raw.Close())
	}
	fd, err := socketFD.SyscallConn()
	if err != nil {
		return nil, errors.Join(err, raw.Close())
	}
	socket := &portalSocket{Conn: raw, ready: fd.Write, send: func(fd uintptr, p []byte) (int, error) {
		return syscall.SendmsgN(int(fd), p, nil, nil, syscall.MSG_DONTWAIT|syscall.MSG_NOSIGNAL)
	}}
	return newPortalConnection(socket, receive)
}

type receivedPortalSignal struct {
	dbus.Signal
	at time.Time
}

type portalIngress struct {
	now   func() time.Time
	queue chan receivedPortalSignal
	end   context.CancelCauseFunc
}

func (in portalIngress) receive(msg *dbus.Message) {
	if msg.Type != dbus.TypeSignal {
		return
	}
	at := in.now()
	iface, _ := msg.Headers[dbus.FieldInterface].Value().(string)
	member, _ := msg.Headers[dbus.FieldMember].Value().(string)
	name := iface + "." + member
	switch name {
	case portalInhibit + ".StateChanged", portalSession + ".Closed", portalRequest + ".Response", busDaemon + ".NameOwnerChanged":
	default:
		return
	}
	sender, _ := msg.Headers[dbus.FieldSender].Value().(string)
	path, _ := msg.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
	in.enqueue(receivedPortalSignal{dbus.Signal{Sender: sender, Path: path, Name: name, Body: msg.Body}, at})
}

func (in portalIngress) enqueue(sig receivedPortalSignal) {
	select {
	case in.queue <- sig:
	default:
		in.end(errPortalIngressFull)
	}
}

type systemQuitMonitor struct {
	desktop *Desktop
	bus     sessionPortalBus
	signals <-chan receivedPortalSignal
	owner   string
	session dbus.ObjectPath
	now     func() time.Time
	after   func(time.Duration, func()) func() bool
	log     *slog.Logger
	ctx     context.Context
	end     context.CancelCauseFunc

	// Window code can take this lock; the monitor never takes Desktop.mu.
	mu      sync.Mutex
	round   *portalWrite
	answers sync.WaitGroup
}

type portalStateChange struct {
	state uint32
	at    time.Time
}

func (d *Desktop) startSystemQuitMonitor() {
	d.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		log := d.app.Logger
		if err := d.runSystemQuitMonitor(openSystemQuitBus, log, time.Now); err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
		}
	})
}

func (d *Desktop) runSystemQuitMonitor(
	connect func(context.Context, func(*dbus.Message)) (sessionPortalBus, error),
	log *slog.Logger, now func() time.Time,
) error {
	return (&systemQuitMonitor{desktop: d}).run(d.lifetime, connect, now, nil, log)
}

func (m *systemQuitMonitor) run(lifetime context.Context,
	connect func(context.Context, func(*dbus.Message)) (sessionPortalBus, error),
	now func() time.Time, observe func(portalStateChange), log *slog.Logger,
) (err error) {
	ctx, end := context.WithCancelCause(lifetime)
	defer end(nil)
	setup, cancelSetup := context.WithTimeout(ctx, portalSetupTime)
	defer cancelSetup()
	if err := setup.Err(); err != nil {
		return err
	}
	m.ctx, m.end, m.now, m.log = ctx, end, now, log
	if m.after == nil {
		m.after = portalAfter
	}
	in := portalIngress{now: now, queue: make(chan receivedPortalSignal, portalQueueSize), end: m.stop}
	bus, err := connect(setup, in.receive)
	if bus == nil {
		return err
	}
	m.bus, m.signals = bus, in.queue
	var registered chan struct{}
	defer func() {
		err = errors.Join(err, m.teardown())
		if registered != nil {
			// Closing the socket releases a setup call blocked in I/O.
			<-registered
		}
	}()
	if err != nil {
		return err
	}
	var pending []receivedPortalSignal
	var registerErr error
	registered = make(chan struct{})
	go func() {
		defer close(registered)
		pending, registerErr = m.register(setup)
	}()
	select {
	case <-setup.Done():
		return context.Cause(setup)
	case <-registered:
		if err := context.Cause(setup); err != nil {
			return err
		}
		cancelSetup()
		if registerErr != nil {
			return registerErr
		}
	}
	return m.listen(ctx, pending, observe, log)
}

func (m *systemQuitMonitor) teardown() error {
	m.stop(nil)
	err := m.bus.Close()
	m.answers.Wait()
	return err
}

func (m *systemQuitMonitor) stop(cause error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked(cause)
}

func (m *systemQuitMonitor) stopLocked(cause error) {
	m.retireLocked()
	if m.end != nil {
		m.end(cause)
	}
}

// retireLocked cuts the answer before clearing the round. If a send was
// underway, disconnect before accepting another Query End: the method carries
// only the session handle, so a partial message can't safely be followed by
// an answer for a later round.
func (m *systemQuitMonitor) retireLocked() bool {
	w := m.round
	if w == nil {
		return false
	}
	w.retired = true
	w.cancel()
	m.round = nil
	if w.vote != nil {
		go m.desktop.endSystemQuit(w.vote)
	}
	return w.started && !w.complete
}

func (m *systemQuitMonitor) register(ctx context.Context) ([]receivedPortalSignal, error) {
	if err := m.bus.start(); err != nil {
		return nil, fmt.Errorf("start private session bus connection: %w", err)
	}
	// Watch ownership before resolving it, so losing the resolved owner
	// between setup calls cannot escape detection.
	if err := m.bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(busDaemon), dbus.WithMatchObjectPath(busDaemonPath),
		dbus.WithMatchInterface(busDaemon), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, sessionPortal)); err != nil {
		return nil, err
	}
	broker := m.bus.BusObject()
	const getOwner = busDaemon + ".GetNameOwner"
	err := broker.CallWithContext(ctx, getOwner, 0, sessionPortal).Store(&m.owner)
	var busErr dbus.Error
	if errors.As(err, &busErr) && busErr.Name == "org.freedesktop.DBus.Error.NameHasNoOwner" {
		if err = broker.CallWithContext(ctx, busDaemon+".StartServiceByName", 0, sessionPortal, uint32(0)).Err; err != nil {
			return nil, err
		}
		err = broker.CallWithContext(ctx, getOwner, 0, sessionPortal).Store(&m.owner)
	}
	if err != nil {
		return nil, fmt.Errorf("resolve session portal owner: %w", err)
	}
	if !strings.HasPrefix(m.owner, ":") {
		return nil, fmt.Errorf("invalid session portal owner %q", m.owner)
	}
	portal := m.bus.Object(m.owner, portalDesktop)
	var version dbus.Variant
	if err := portal.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, portalInhibit, "version").Store(&version); err != nil {
		return nil, err
	}
	if v, ok := version.Value().(uint32); !ok || v < 3 {
		return nil, fmt.Errorf("unsupported Inhibit portal version: %v", version.Value())
	}
	names := m.bus.Names()
	if len(names) == 0 || !strings.HasPrefix(names[0], ":") {
		return nil, errors.New("session bus has no unique client name")
	}
	client := strings.ReplaceAll(names[0][1:], ".", "_")
	token := "frostui_" + rand.Text()
	request := dbus.ObjectPath(portalDesktop + "/request/" + client + "/" + token)
	m.session = dbus.ObjectPath(portalDesktop + "/session/" + client + "/" + token)

	// Install all matches before CreateMonitor: signals may precede its reply.
	for _, match := range []struct {
		path          dbus.ObjectPath
		iface, member string
	}{
		{request, portalRequest, "Response"},
		{portalDesktop, portalInhibit, "StateChanged"},
		{m.session, portalSession, "Closed"},
	} {
		if err := m.bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(m.owner), dbus.WithMatchObjectPath(match.path),
			dbus.WithMatchInterface(match.iface), dbus.WithMatchMember(match.member)); err != nil {
			return nil, err
		}
	}
	var handle dbus.ObjectPath
	if err := portal.CallWithContext(ctx, portalInhibit+".CreateMonitor", 0, "", map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token), "session_handle_token": dbus.MakeVariant(token),
	}).Store(&handle); err != nil {
		return nil, err
	}
	if handle != request {
		return nil, fmt.Errorf("unexpected monitor request handle %q", handle)
	}
	return m.waitForResponse(ctx, request)
}

func (m *systemQuitMonitor) waitForResponse(ctx context.Context, request dbus.ObjectPath) ([]receivedPortalSignal, error) {
	var pending []receivedPortalSignal
	for {
		select {
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		case <-m.bus.Context().Done():
			return nil, m.bus.Context().Err()
		case sig := <-m.signals:
			if m.monitorClosed(sig.Signal) {
				return nil, errors.New("session monitor ended during creation")
			}
			if _, ok := m.stateChange(sig); ok {
				if len(pending) == portalQueueSize {
					return nil, errPortalIngressFull
				}
				pending = append(pending, sig)
			}
			if sig.Sender != m.owner || sig.Path != request || sig.Name != portalRequest+".Response" {
				continue
			}
			var code uint32
			var results map[string]dbus.Variant
			if err := dbus.Store(sig.Body, &code, &results); err != nil {
				return nil, err
			}
			if session, ok := results["session_handle"].Value().(string); code != 0 || !ok || session != string(m.session) {
				return nil, fmt.Errorf("invalid session monitor response (code %d, session %q)", code, session)
			}
			return pending, nil
		}
	}
}

func (m *systemQuitMonitor) listen(ctx context.Context, pending []receivedPortalSignal, observe func(portalStateChange), log *slog.Logger) error {
	for _, sig := range pending {
		if end, err := m.handleSelectedSignal(ctx, sig, observe, log); end {
			return err
		}
	}
	for {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-m.bus.Context().Done():
			return m.bus.Context().Err()
		case sig := <-m.signals:
			if end, err := m.handleSelectedSignal(ctx, sig, observe, log); end {
				return err
			}
		}
	}
}

func (m *systemQuitMonitor) handleSelectedSignal(ctx context.Context, sig receivedPortalSignal, observe func(portalStateChange), log *slog.Logger) (bool, error) {
	// A select may choose a queued signal even when a stop is also ready.
	if err := context.Cause(ctx); err != nil {
		return true, err
	}
	if err := m.bus.Context().Err(); err != nil {
		return true, err
	}
	if m.monitorClosed(sig.Signal) {
		return true, nil
	}
	if state, ok := m.stateChange(sig); ok {
		if observe != nil {
			observe(state)
		}
		m.handleState(state, log)
	}
	return false, nil
}

func (m *systemQuitMonitor) monitorClosed(sig dbus.Signal) bool {
	if sig.Sender == m.owner && sig.Path == m.session && sig.Name == portalSession+".Closed" {
		return true
	}
	if sig.Sender != busDaemon || sig.Path != busDaemonPath || sig.Name != busDaemon+".NameOwnerChanged" || len(sig.Body) != 3 {
		return false
	}
	next, ok := sig.Body[2].(string)
	return ok && next != m.owner && sig.Body[0] == sessionPortal && sig.Body[1] == m.owner
}

func (m *systemQuitMonitor) stateChange(sig receivedPortalSignal) (portalStateChange, bool) {
	if sig.Sender != m.owner || sig.Path != portalDesktop || sig.Name != portalInhibit+".StateChanged" || len(sig.Body) != 2 {
		return portalStateChange{}, false
	}
	session, _ := sig.Body[0].(dbus.ObjectPath)
	state, _ := sig.Body[1].(map[string]dbus.Variant)
	status, _ := state["session-state"].Value().(uint32)
	return portalStateChange{status, sig.at}, session == m.session && status >= sessionRunning && status <= sessionEnding
}

func (m *systemQuitMonitor) handleState(state portalStateChange, log *slog.Logger) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx.Err() != nil || m.bus.Context().Err() != nil {
		return
	}
	if state.state != sessionQueryEnd {
		if m.retireLocked() {
			m.end(nil)
		}
		return
	}
	if m.round != nil {
		return
	}
	ctx, cancel := context.WithCancel(m.ctx)
	w := &portalWrite{monitor: m, deadline: state.at.Add(portalAckTime), cancel: cancel}
	m.round = w
	if m.desktop == nil || m.desktop.quit == nil {
		m.answers.Go(func() { m.respond(ctx, w, log) })
		return
	}
	w.agree, w.refusal = make(chan struct{}), make(chan string, 1)
	w.vote = &systemQuitVote{
		active: func() bool {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.voteActiveLocked(w)
		},
		decide: func(allow bool, reason string) bool { return m.decide(w, allow, reason) },
	}
	m.answers.Go(func() { m.runRound(ctx, w, log) })
	go m.desktop.beginSystemQuit(w.vote)
}

func (m *systemQuitMonitor) voteActiveLocked(w *portalWrite) bool {
	return !w.retired && m.ctx.Err() == nil && m.bus.Context().Err() == nil
}

func (m *systemQuitMonitor) decide(w *portalWrite, allow bool, reason string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.voteActiveLocked(w) || w.decided {
		return false
	}
	w.decided = true
	if allow {
		close(w.agree)
	} else {
		w.refusal <- reason
	}
	return true
}

func (m *systemQuitMonitor) runRound(ctx context.Context, w *portalWrite, log *slog.Logger) {
	holdBy := w.deadline.Add(portalHoldTime - portalAckTime)
	firstReply := m.requestHold(ctx, holdBy, m.desktop.options.Name+" is checking its windows")
	first, pending := m.waitHold(ctx, firstReply, holdBy, w.agree)
	m.respond(ctx, w, log)
	if pending {
		first, _ = m.waitHold(ctx, firstReply, holdBy, nil)
	}
	if first == "" {
		m.closeLateHold(firstReply)
	}
	var reason string
	var refused bool
	select {
	case <-w.agree:
		m.mu.Lock()
		if w.complete && !w.retired {
			m.retireLocked()
		}
		m.mu.Unlock()
	case reason, refused = <-w.refusal:
	case <-ctx.Done():
		// A refusal can already be latched when the transport is lost.
		select {
		case reason, refused = <-w.refusal:
		default:
		}
	}
	var second dbus.ObjectPath
	if refused {
		if ctx.Err() == nil {
			by := m.now().Add(portalHoldTime)
			reply := m.requestHold(ctx, by, reason)
			second, _ = m.waitHold(ctx, reply, by, nil)
			if second != "" {
				m.closeHold(first)
				first = ""
			} else {
				m.closeLateHold(reply)
			}
		}
		if first == "" && second == "" {
			log.Warn("desktop refusal could not hold logout", "reason", reason)
		}
		<-ctx.Done()
	}
	m.closeHold(first)
	m.closeHold(second)
	select {
	case <-w.agree:
		// Admission was latched while Desktop.mu was held. A failed
		// answer or a stopped monitor cannot undo that agreement.
		m.desktop.finishSystemQuit()
	default:
	}
}

type portalHold struct {
	written <-chan struct{}
	reply   <-chan portalHoldReply
}

type portalHoldReply struct {
	handle dbus.ObjectPath
	at     time.Time
}

func (m *systemQuitMonitor) requestHold(round context.Context, by time.Time, reason string) portalHold {
	written, reply := make(chan struct{}), make(chan portalHoldReply, 1)
	m.answers.Go(func() {
		defer close(reply)
		if !m.now().Before(by) || round.Err() != nil || m.bus.Context().Err() != nil {
			close(written)
			return
		}
		ctx := m.bus.Context() // Keep receiving handles after the round or wait ends.
		write := &portalCallWrite{owner: m.owner, deadline: by, stop: m.stop}
		call, err := m.bus.sendPortalCall(ctx, write, portalDesktop, portalInhibit+".Inhibit", "", uint32(1),
			map[string]dbus.Variant{"reason": dbus.MakeVariant(reason)})
		close(written)
		if err != nil {
			return
		}
		select {
		case result := <-call.Done:
			var handle dbus.ObjectPath
			if result.Store(&handle) != nil || !handle.IsValid() || handle == "/" {
				return
			}
			at := m.now()
			if round.Err() != nil || !at.Before(by) {
				m.closeHold(handle)
				return
			}
			reply <- portalHoldReply{handle: handle, at: at}
		case <-ctx.Done():
		}
	})
	return portalHold{written: written, reply: reply}
}

// A true second result means agreement interrupted the wait for the first hold.
func (m *systemQuitMonitor) waitHold(ctx context.Context, hold portalHold, by time.Time, agree <-chan struct{}) (dbus.ObjectPath, bool) {
	accept := func(reply portalHoldReply) dbus.ObjectPath {
		if reply.at.Before(by) && ctx.Err() == nil {
			return reply.handle
		}
		if reply.handle != "" {
			m.answers.Go(func() { m.closeHold(reply.handle) })
		}
		return ""
	}
	// Prefer a reply timestamped within the bound, even if this goroutine
	// wakes only after the timer. Check again if the timer wins the select.
	ready := func() dbus.ObjectPath {
		select {
		case result := <-hold.reply:
			return accept(result)
		default:
			return ""
		}
	}
	if remaining := by.Sub(m.now()); remaining > 0 {
		expired := make(chan struct{})
		stop := m.after(remaining, func() { close(expired) })
		defer stop()
		select {
		case result := <-hold.reply:
			return accept(result), false
		case <-agree:
			// Attempt the hold first, then send without waiting for its reply.
			select {
			case <-hold.written:
				return "", true
			case <-expired:
			case <-ctx.Done():
			}
		case <-expired:
		case <-ctx.Done():
		}
	}
	return ready(), false
}

// A timed-out or retired request can still produce a handle.
func (m *systemQuitMonitor) closeLateHold(hold portalHold) {
	m.answers.Go(func() {
		if late, ok := <-hold.reply; ok {
			m.closeHold(late.handle)
		}
	})
}

func (m *systemQuitMonitor) closeHold(handle dbus.ObjectPath) {
	if handle == "" || m.bus.Context().Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(m.bus.Context())
	defer cancel()
	write := &portalCallWrite{owner: m.owner, deadline: m.now().Add(portalWriteTime), stop: m.stop}
	if _, err := m.bus.sendPortalCall(ctx, write, handle, portalRequest+".Close"); err != nil {
		m.stop(fmt.Errorf("write logout hold Close: %w", err))
		m.log.Warn("stopping session monitor after logout hold Close failed", "err", err)
	}
}

func (m *systemQuitMonitor) respond(ctx context.Context, w *portalWrite, log *slog.Logger) {
	portal := m.bus.Object(m.owner, portalDesktop)
	m.mu.Lock()
	if w.retired {
		m.mu.Unlock()
		return
	}
	if cause := errors.Join(context.Cause(ctx), m.bus.Context().Err()); cause != nil {
		m.stopLocked(cause)
		m.mu.Unlock()
		return
	}
	remaining := w.deadline.Sub(m.now())
	if remaining <= 0 {
		m.stopLocked(context.DeadlineExceeded)
		m.mu.Unlock()
		return
	}
	w.started = true
	stop := m.after(remaining, func() { m.failAnswer(w, context.DeadlineExceeded) })
	m.mu.Unlock()

	// GoWithContext writes synchronously. It must run outside the monitor
	// lock, including when godbus waits for the socket or a method reply.
	ctx, cancel := context.WithTimeout(ctx, portalSetupTime)
	defer cancel()
	call := m.bus.sendQueryEnd(ctx, portal, m.session, w)
	m.mu.Lock()
	complete := w.complete
	m.mu.Unlock()
	stop()
	if !complete {
		err := (<-call.Done).Err
		m.failAnswer(w, err)
		log.Debug("send Query End response", "err", err)
	}
}

func (m *systemQuitMonitor) failAnswer(w *portalWrite, cause error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !w.retired && !w.complete {
		m.stopLocked(cause)
	}
}
