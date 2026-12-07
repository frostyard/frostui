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
	sessionPortal   = "org.freedesktop.portal.Desktop"
	portalDesktop   = "/org/freedesktop/portal/desktop"
	portalInhibit   = "org.freedesktop.portal.Inhibit"
	portalRequest   = "org.freedesktop.portal.Request"
	portalSession   = "org.freedesktop.portal.Session"
	busDaemon       = "org.freedesktop.DBus"
	busDaemonPath   = "/org/freedesktop/DBus"
	portalAckTime   = time.Second
	portalWriteTime = 450 * time.Millisecond
	portalIOTime    = 2 * time.Second

	sessionRunning  uint32 = 1
	sessionQueryEnd uint32 = 2
	sessionEnding   uint32 = 3
)

type sessionPortalBus interface {
	BusObject() dbus.BusObject
	Object(string, dbus.ObjectPath) dbus.BusObject
	Names() []string
	signals() <-chan receivedPortalSignal
	sendQueryEnd(context.Context, dbus.BusObject, dbus.ObjectPath, *portalWrite) *dbus.Call
	AddMatchSignalContext(context.Context, ...dbus.MatchOption) error
	Context() context.Context
	abort()
	Close() error
}

func portalAfter(delay time.Duration, run func()) func() bool {
	return time.AfterFunc(delay, run).Stop
}

type portalSocket struct {
	net.Conn
	close  func() error
	answer atomic.Pointer[portalWrite]
	ready  func(func(uintptr) bool) error
	send   func(uintptr, []byte) (int, error)
}

type portalWrite struct {
	deadline time.Time
	mu       sync.Mutex
	state    atomic.Uint32
}

const (
	writePending = iota
	writeComplete
	writeAborted
)

func (w *portalWrite) abort(bus sessionPortalBus) {
	w.mu.Lock()
	abort := w.state.Load() != writeComplete
	if abort {
		w.state.Store(writeAborted)
	}
	w.mu.Unlock()
	if abort {
		bus.abort()
	}
}

func (s *portalSocket) Write(p []byte) (int, error) {
	now := time.Now()
	deadline := now.Add(portalWriteTime)
	// The message type is the second byte of the D-Bus fixed header.
	// Peer replies and errors may share this socket but are not answers.
	var answer *portalWrite
	if len(p) >= 16 && p[1] == byte(dbus.TypeMethodCall) {
		answer = s.answer.Load()
	}
	if answer != nil && answer.deadline.Before(deadline) {
		deadline = answer.deadline
	}
	if err := s.SetWriteDeadline(deadline); err != nil {
		return 0, errors.Join(err, s.Close())
	}
	var n int
	var err error
	if answer == nil {
		n, err = s.Conn.Write(p)
	} else {
		n, err = s.writeAnswer(p, answer, deadline)
	}
	if err != nil {
		err = errors.Join(err, s.Close())
	}
	return n, err
}

func (s *portalSocket) writeAnswer(p []byte, w *portalWrite, deadline time.Time) (n int, err error) {
	pollErr := s.ready(func(fd uintptr) bool {
		// Commit each nonblocking send under the retirement lock. Waiting
		// for a writable socket happens outside it, even after a partial send.
		w.mu.Lock()
		defer w.mu.Unlock()
		for {
			if w.state.Load() == writeAborted || !time.Now().Before(deadline) {
				err = context.DeadlineExceeded
				return true
			}
			k, sendErr := s.send(fd, p[n:])
			if k > 0 {
				n += k
			}
			switch sendErr {
			case syscall.EINTR:
				continue
			case syscall.EAGAIN:
				return false
			case nil:
				if n == len(p) {
					w.state.Store(writeComplete)
					return true
				}
				if k > 0 {
					continue
				}
				err = io.ErrShortWrite
			default:
				err = sendErr
			}
			return true
		}
	})
	return n, errors.Join(err, pollErr)
}

func (s *portalSocket) Close() error { return s.close() }

type portalConnection struct {
	*dbus.Conn
	socket *portalSocket
	in     portalIngress
	sendMu sync.Mutex
}

func (c *portalConnection) abort() { _ = c.socket.Close() }

func (c *portalConnection) signals() <-chan receivedPortalSignal { return c.in.queue }

func (c *portalConnection) sendQueryEnd(ctx context.Context, portal dbus.BusObject, session dbus.ObjectPath, w *portalWrite) *dbus.Call {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	// This private connection makes no other method calls after setup.
	// The generic godbus transport encodes each message into one Write.
	c.socket.answer.Store(w)
	defer c.socket.answer.Store(nil)
	return portal.GoWithContext(ctx, portalInhibit+".QueryEndResponse", 0, nil, session)
}

type receivedPortalSignal struct {
	*dbus.Signal
	at time.Time
}

type portalIngress struct {
	now   func() time.Time
	queue chan receivedPortalSignal
	abort func()
}

func (in portalIngress) receive(msg *dbus.Message) {
	if msg.Type != dbus.TypeSignal {
		return
	}
	received := in.now()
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
	in.enqueue(receivedPortalSignal{&dbus.Signal{Sender: sender, Path: path, Name: name, Body: msg.Body}, received})
}

func (in portalIngress) enqueue(sig receivedPortalSignal) {
	select {
	case in.queue <- sig:
	default:
		// Dropping a state transition could let an old answer escape.
		in.abort()
	}
}

func connectSystemQuitBus(lifetime context.Context) (sessionPortalBus, error) {
	ctx, cancel := context.WithTimeout(lifetime, portalIOTime)
	defer cancel()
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
	busCtx, end := context.WithCancel(lifetime)
	socket := &portalSocket{Conn: raw, close: sync.OnceValue(func() error { end(); return raw.Close() }),
		ready: fd.Write, send: func(fd uintptr, p []byte) (int, error) {
			return syscall.SendmsgN(int(fd), p, nil, nil, syscall.MSG_DONTWAIT|syscall.MSG_NOSIGNAL)
		}}
	c := &portalConnection{socket: socket}
	c.in = portalIngress{time.Now, make(chan receivedPortalSignal, 16), c.abort}
	stopSetup := context.AfterFunc(ctx, func() { _ = socket.Close() })
	conn, err := dbus.NewConn(socket, dbus.WithContext(busCtx), dbus.WithIncomingInterceptor(c.in.receive))
	if err == nil {
		err = conn.Auth(nil)
	}
	if err == nil {
		err = conn.Hello()
	}
	stopSetup()
	if err != nil {
		return nil, errors.Join(err, socket.Close())
	}
	c.Conn = conn
	return c, nil
}

type systemQuitMonitor struct {
	lifetime context.Context
	bus      sessionPortalBus
	log      *slog.Logger
	now      func() time.Time
	after    func(time.Duration, func()) func() bool
	owner    string
	session  dbus.ObjectPath

	mu      sync.Mutex // Never held across window or file work, or a bus write.
	round   *systemQuitRound
	answers sync.WaitGroup
}

type systemQuitRound struct {
	ackDeadline time.Time
	write       *portalWrite
}

func (d *Desktop) startSystemQuitMonitor() {
	d.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		log := d.app.Logger
		if err := d.runSystemQuitMonitor(connectSystemQuitBus, log, time.Now); err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
		}
	})
}

func (d *Desktop) runSystemQuitMonitor(connect func(context.Context) (sessionPortalBus, error), log *slog.Logger, now func() time.Time) error {
	if d.lifetime.Err() != nil {
		return d.lifetime.Err()
	}
	bus, err := connect(d.lifetime)
	if err != nil {
		return err
	}
	m, err := openSystemQuitMonitor(d.lifetime, bus, log)
	if err != nil {
		return err
	}
	m.now = now
	m.listen()
	return nil
}

func openSystemQuitMonitor(lifetime context.Context, bus sessionPortalBus, log *slog.Logger) (_ *systemQuitMonitor, err error) {
	defer func() {
		if err != nil {
			err = errors.Join(err, bus.Close())
		}
	}()
	ctx, cancel := context.WithTimeout(lifetime, portalIOTime)
	defer cancel()
	m := &systemQuitMonitor{lifetime: lifetime, bus: bus, now: time.Now, after: portalAfter, log: log}
	if err := bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(busDaemon), dbus.WithMatchObjectPath(busDaemonPath),
		dbus.WithMatchInterface(busDaemon), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, sessionPortal)); err != nil {
		return nil, err
	}
	broker := bus.BusObject()
	const getOwner = busDaemon + ".GetNameOwner"
	err = broker.CallWithContext(ctx, getOwner, 0, sessionPortal).Store(&m.owner)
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

	portal := bus.Object(m.owner, portalDesktop)
	var version dbus.Variant
	if err := portal.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, portalInhibit, "version").Store(&version); err != nil {
		return nil, err
	}
	if v, ok := version.Value().(uint32); !ok || v < 3 {
		return nil, fmt.Errorf("unsupported Inhibit portal version for Query End: %v", version.Value())
	}
	names := bus.Names()
	if len(names) == 0 || !strings.HasPrefix(names[0], ":") {
		return nil, errors.New("session bus has no unique client name")
	}
	client := strings.ReplaceAll(names[0][1:], ".", "_")
	token := "frostui_" + rand.Text()
	request := dbus.ObjectPath(portalDesktop + "/request/" + client + "/" + token)
	m.session = dbus.ObjectPath(portalDesktop + "/session/" + client + "/" + token)

	// The response may arrive before CreateMonitor returns its request handle.
	for _, match := range []struct {
		path          dbus.ObjectPath
		iface, member string
	}{
		{request, portalRequest, "Response"},
		{portalDesktop, portalInhibit, "StateChanged"},
		{m.session, portalSession, "Closed"},
	} {
		if err := bus.AddMatchSignalContext(ctx, dbus.WithMatchSender(m.owner), dbus.WithMatchObjectPath(match.path),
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
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-bus.Context().Done():
			return nil, bus.Context().Err()
		case sig := <-bus.signals():
			if m.monitorClosed(sig.Signal) {
				return nil, errors.New("session monitor disconnected during creation")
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
			return m, nil
		}
	}
}

func (m *systemQuitMonitor) listen() {
	defer func() {
		m.mu.Lock()
		m.round = nil
		m.bus.abort()
		m.mu.Unlock()
		if err := m.bus.Close(); err != nil {
			m.log.Debug("close system quit monitor bus", "err", err)
		}
		m.answers.Wait()
	}()
	for {
		select {
		case <-m.lifetime.Done():
			return
		case <-m.bus.Context().Done():
			return
		case sig := <-m.bus.signals():
			if m.monitorClosed(sig.Signal) {
				return
			}
			m.handleSignal(sig.Signal, sig.at)
		}
	}
}

func (m *systemQuitMonitor) monitorClosed(sig *dbus.Signal) bool {
	if sig.Sender == m.owner && sig.Path == m.session && sig.Name == portalSession+".Closed" {
		return true
	}
	if sig.Sender != busDaemon || sig.Path != busDaemonPath || sig.Name != busDaemon+".NameOwnerChanged" || len(sig.Body) != 3 {
		return false
	}
	return sig.Body[0] == sessionPortal && sig.Body[1] == m.owner
}

func (m *systemQuitMonitor) handleSignal(sig *dbus.Signal, received time.Time) {
	if sig.Sender != m.owner || sig.Path != portalDesktop || sig.Name != portalInhibit+".StateChanged" || len(sig.Body) != 2 {
		return
	}
	session, _ := sig.Body[0].(dbus.ObjectPath)
	state, _ := sig.Body[1].(map[string]dbus.Variant)
	status, _ := state["session-state"].Value().(uint32)
	if session != m.session || status < sessionRunning || status > sessionEnding {
		return
	}
	m.mu.Lock()
	if status != sessionQueryEnd {
		if m.round != nil && m.round.write != nil {
			// The method carries no round ID. Disconnect before retiring an
			// in-flight write so it cannot acknowledge a later round.
			m.round.write.abort(m.bus)
		}
		m.round = nil
	} else if m.round == nil && m.bus.Context().Err() == nil && m.lifetime.Err() == nil {
		r := &systemQuitRound{ackDeadline: received.Add(portalAckTime)}
		m.round = r
		m.mu.Unlock()
		m.answers.Go(func() { m.respond(r) })
		return
	}
	m.mu.Unlock()
}

func (m *systemQuitMonitor) respond(r *systemQuitRound) {
	ctx, cancel := context.WithTimeout(m.lifetime, portalIOTime)
	defer cancel()
	portal := m.bus.Object(m.owner, portalDesktop)
	m.mu.Lock()
	if m.round != r || ctx.Err() != nil || m.bus.Context().Err() != nil {
		m.mu.Unlock()
		return
	}
	remaining := r.ackDeadline.Sub(m.now())
	if remaining <= 0 {
		m.bus.abort()
		m.mu.Unlock()
		return
	}
	w := &portalWrite{deadline: r.ackDeadline}
	r.write = w
	stop := m.after(remaining, func() { w.abort(m.bus) })
	m.mu.Unlock()

	// godbus writes synchronously even in GoWithContext. Do not hold the
	// monitor lock while writing or waiting for the method reply.
	call := m.bus.sendQueryEnd(ctx, portal, m.session, w)
	stop()
	if err := (<-call.Done).Err; err != nil {
		m.log.Debug("send Query End response", "err", err)
	}
}
