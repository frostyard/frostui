package desktop

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	sessionPortal  = "org.freedesktop.portal.Desktop"
	portalDesktop  = "/org/freedesktop/portal/desktop"
	portalInhibit  = "org.freedesktop.portal.Inhibit"
	portalRequest  = "org.freedesktop.portal.Request"
	portalSession  = "org.freedesktop.portal.Session"
	busDaemon      = "org.freedesktop.DBus"
	busDaemonPath  = "/org/freedesktop/DBus"
	portalHoldTime = 500 * time.Millisecond
	portalAckTime  = 950 * time.Millisecond
	portalIOTime   = 2 * time.Second

	sessionRunning  uint32 = 1
	sessionQueryEnd uint32 = 2
	sessionEnding   uint32 = 3
)

type sessionPortalBus interface {
	BusObject() dbus.BusObject
	Object(string, dbus.ObjectPath) dbus.BusObject
	Names() []string
	Signal(chan<- *dbus.Signal)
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
	close func() error
}

func (s *portalSocket) Write(p []byte) (int, error) {
	if err := s.SetWriteDeadline(time.Now().Add(portalAckTime - portalHoldTime)); err != nil {
		return 0, errors.Join(err, s.Close())
	}
	n, err := s.Conn.Write(p)
	if err != nil {
		err = errors.Join(err, s.Close())
	}
	return n, err
}

func (s *portalSocket) Close() error { return s.close() }

type portalConnection struct {
	*dbus.Conn
	socket *portalSocket
}

func (c portalConnection) abort() { _ = c.socket.Close() }

func connectSystemQuitBus(lifetime context.Context) (sessionPortalBus, error) {
	ctx, cancel := context.WithTimeout(lifetime, portalIOTime)
	defer cancel()
	raw, err := sessionPortalSocket(ctx)
	if err != nil {
		return nil, err
	}
	busCtx, end := context.WithCancel(lifetime)
	socket := &portalSocket{Conn: raw, close: sync.OnceValue(func() error { end(); return raw.Close() })}
	stopSetup := context.AfterFunc(ctx, func() { _ = socket.Close() })
	conn, err := dbus.NewConn(socket, dbus.WithContext(busCtx), dbus.WithSignalHandler(dbus.NewSequentialSignalHandler()))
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
	return portalConnection{conn, socket}, nil
}

type systemQuitMonitor struct {
	d       *Desktop
	bus     sessionPortalBus
	log     *slog.Logger
	after   func(time.Duration, func()) func() bool
	owner   string
	session dbus.ObjectPath
	request string
	signals chan *dbus.Signal

	sendMu sync.Mutex       // Serializes the bus write with signal handling, never window work.
	round  *systemQuitRound // Protected by d.mu, as are the round's fields.
}

type systemQuitRound struct {
	vote        *quitRound
	hold        dbus.ObjectPath
	ackDeadline time.Time
	stopFirst   func() bool
	firstDone   bool
	responded   bool
	refusal     string
}

func (d *Desktop) startSystemQuitMonitor() {
	d.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		log := d.app.Logger
		if d.lifetime.Err() != nil {
			return
		}
		bus, err := connectSystemQuitBus(d.lifetime)
		if err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
			return
		}
		m, err := openSystemQuitMonitor(d, bus, log)
		if err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
			return
		}
		m.listen()
	})
}

func openSystemQuitMonitor(d *Desktop, bus sessionPortalBus, log *slog.Logger) (_ *systemQuitMonitor, err error) {
	defer func() {
		if err != nil {
			err = errors.Join(err, bus.Close())
		}
	}()
	ctx, cancel := context.WithTimeout(d.lifetime, portalIOTime)
	defer cancel()
	m := &systemQuitMonitor{d: d, bus: bus, after: portalAfter, log: log, signals: make(chan *dbus.Signal, 16)}
	bus.Signal(m.signals)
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
	m.request = portalDesktop + "/request/" + client + "/"
	request := dbus.ObjectPath(m.request + token)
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
		case sig, ok := <-m.signals:
			if !ok || m.monitorClosed(sig) {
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
		m.bus.abort()
		m.d.mu.Lock()
		m.endRoundLocked()
		m.d.mu.Unlock()
		if err := m.bus.Close(); err != nil {
			m.log.Debug("close system quit monitor bus", "err", err)
		}
	}()
	for {
		select {
		case <-m.d.lifetime.Done():
			return
		case <-m.bus.Context().Done():
			return
		case sig, ok := <-m.signals:
			if !ok || m.monitorClosed(sig) {
				return
			}
			m.handleSignal(sig, time.Now())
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
	if status != sessionQueryEnd {
		if !m.sendMu.TryLock() {
			// A pending write has no round ID on the wire. Disconnect before
			// retiring it so the write cannot escape on a later round.
			m.bus.abort()
			return // The listener retires the round when the private bus closes.
		}
		defer m.sendMu.Unlock()
	}
	m.d.mu.Lock()
	defer m.d.mu.Unlock()
	if status != sessionQueryEnd {
		m.endRoundLocked()
	} else if m.round == nil && m.bus.Context().Err() == nil && m.d.lifetime.Err() == nil && !m.d.quitCommitted {
		m.beginRoundLocked(received)
	}
}

func (m *systemQuitMonitor) beginRoundLocked(received time.Time) {
	r := &systemQuitRound{ackDeadline: received.Add(portalAckTime)}
	m.round = r
	// A logout asks with its own cause even if a manual quit was pending.
	if pending := m.d.quitRound; pending != nil {
		m.d.cancelQuitLocked(pending)
	}
	if m.d.startQuitLocked(closeSystemQuit, nil, "") {
		r.vote = m.d.quitRound
		r.vote.system = func(allow bool, reason string) {
			if allow {
				if r.responded {
					m.endRoundLocked()
				}
				return
			}
			if reason == "" {
				reason = "A window refused to close"
			}
			r.refusal = reason
			if r.responded {
				m.requestHoldLocked(r, reason, false)
			}
		}
		go m.d.advanceQuit()
	}
	m.requestHoldLocked(r, m.d.options.Name+" is checking its windows", true)
}

func (m *systemQuitMonitor) endRoundLocked() {
	r := m.round
	if r == nil {
		return
	}
	m.round = nil
	if r.stopFirst != nil {
		r.stopFirst()
	}
	quit := r.vote != nil && r.vote.agreed
	if !quit && r.vote != nil && m.d.quitRound == r.vote {
		m.d.cancelQuitLocked(r.vote)
	}
	if r.hold != "" || quit {
		go func() {
			if r.hold != "" {
				m.closeHold(r.hold)
			}
			if quit {
				m.d.mu.Lock()
				m.d.cancelQuitLocked(r.vote)
				m.d.mu.Unlock()
				m.d.quit()
			}
		}()
	}
}

func (m *systemQuitMonitor) requestHoldLocked(r *systemQuitRound, reason string, first bool) {
	deadline := time.Now().Add(portalHoldTime)
	if first {
		deadline = r.ackDeadline.Add(portalHoldTime - portalAckTime)
	}
	expire := func() {
		if first {
			m.respondLocked(r)
		} else if m.round == r && r.hold == "" {
			m.log.Warn("system quit refusal could not hold logout", "reason", r.refusal)
		}
	}
	stop := m.after(time.Until(deadline), func() {
		m.d.mu.Lock()
		defer m.d.mu.Unlock()
		expire()
	})
	if first {
		r.stopFirst = stop
	}
	go func() {
		// Keep reading until a reply or bus teardown, even past the decision deadline.
		var handle dbus.ObjectPath
		err := m.bus.Object(m.owner, portalDesktop).CallWithContext(m.d.lifetime, portalInhibit+".Inhibit", 0,
			"", uint32(1), map[string]dbus.Variant{"reason": dbus.MakeVariant(reason)}).Store(&handle)
		timely := time.Now().Before(deadline)
		if err == nil && (!handle.IsValid() || !strings.HasPrefix(string(handle), m.request)) {
			err = fmt.Errorf("unexpected logout request handle %q", handle)
			handle = ""
		}
		m.d.mu.Lock()
		defer m.d.mu.Unlock()
		pending := stop()
		if err != nil {
			if pending {
				m.log.Debug("logout hold not established", "err", err)
			}
		} else if !pending || !timely || m.round != r {
			go m.closeHold(handle)
		} else {
			// A handle means requested, not that the desktop is holding logout.
			if r.hold != "" {
				go m.closeHold(r.hold)
			}
			r.hold = handle
		}
		if pending {
			expire()
		}
	}()
}

func (m *systemQuitMonitor) respondLocked(r *systemQuitRound) {
	if r.firstDone {
		return
	}
	r.firstDone = true
	go func() {
		ctx, cancel := context.WithTimeout(m.d.lifetime, portalIOTime)
		defer cancel()
		portal := m.bus.Object(m.owner, portalDesktop)
		if call := m.dispatchQueryEnd(ctx, r, portal); call != nil {
			if err := (<-call.Done).Err; err != nil {
				m.log.Debug("send Query End response", "err", err)
			}
		}
	}()
}

func (m *systemQuitMonitor) dispatchQueryEnd(ctx context.Context, r *systemQuitRound, portal dbus.BusObject) *dbus.Call {
	m.sendMu.Lock()
	defer m.sendMu.Unlock()
	m.d.mu.Lock()
	active := m.round == r
	m.d.mu.Unlock()
	if !active || ctx.Err() != nil || m.bus.Context().Err() != nil {
		return nil
	}
	remaining := time.Until(r.ackDeadline)
	if remaining <= 0 {
		m.bus.abort()
		return nil
	}
	stop := m.after(remaining, m.bus.abort)
	call := portal.GoWithContext(ctx, portalInhibit+".QueryEndResponse", 0, nil, m.session)
	if !stop() {
		return nil
	}
	m.d.mu.Lock()
	defer m.d.mu.Unlock()
	if m.round != r || m.bus.Context().Err() != nil {
		return nil
	}
	r.responded = true
	if r.vote != nil && r.vote.agreed {
		m.endRoundLocked()
	} else if r.refusal != "" {
		m.requestHoldLocked(r, r.refusal, false)
	}
	return call
}

func (m *systemQuitMonitor) closeHold(handle dbus.ObjectPath) {
	ctx, cancel := context.WithTimeout(m.d.lifetime, portalIOTime)
	defer cancel()
	if err := m.bus.Object(m.owner, handle).CallWithContext(ctx, portalRequest+".Close", 0).Err; err != nil {
		m.log.Debug("close logout hold request", "err", err)
	}
}
