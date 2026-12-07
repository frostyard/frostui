package desktop

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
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
	Close() error
}

type systemQuitClock struct {
	now   func() time.Time
	after func(time.Duration, func()) func() bool
}

type systemQuitStartup struct {
	onEvent func(*Desktop, events.ApplicationEventType, func(*slog.Logger))
	connect func(context.Context) (sessionPortalBus, error)
	clock   systemQuitClock
}

type systemQuitMonitor struct {
	d       *Desktop
	bus     sessionPortalBus
	log     *slog.Logger
	clock   systemQuitClock
	owner   string
	session dbus.ObjectPath
	request string
	signals chan *dbus.Signal

	round *systemQuitRound // Protected by d.mu, as are the round's fields.
}

type systemQuitRound struct {
	vote      *quitRound
	hold      dbus.ObjectPath
	stopFirst func() bool
	firstDone bool
	responded bool
	agreed    bool
	refusal   string
}

func nativeSystemQuitStartup() systemQuitStartup {
	return systemQuitStartup{
		onEvent: func(d *Desktop, event events.ApplicationEventType, start func(*slog.Logger)) {
			d.app.Event.OnApplicationEvent(event, func(*application.ApplicationEvent) {
				start(d.app.Logger)
			})
		},
		connect: func(ctx context.Context) (sessionPortalBus, error) {
			return dbus.ConnectSessionBus(dbus.WithContext(ctx), dbus.WithSignalHandler(dbus.NewSequentialSignalHandler()))
		},
		clock: systemQuitClock{time.Now, func(delay time.Duration, run func()) func() bool {
			return time.AfterFunc(delay, run).Stop
		}},
	}
}

func (d *Desktop) startSystemQuitMonitor(startup systemQuitStartup) {
	startup.onEvent(d, events.Common.ApplicationStarted, func(log *slog.Logger) {
		if d.lifetime.Err() != nil {
			return
		}
		bus, err := startup.connect(d.lifetime)
		if err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
			return
		}
		m, err := openSystemQuitMonitor(d, bus, startup.clock, log)
		if err != nil {
			log.Debug("system quit monitor unavailable", "err", err)
			return
		}
		m.listen()
	})
}

func openSystemQuitMonitor(d *Desktop, bus sessionPortalBus, clock systemQuitClock, log *slog.Logger) (_ *systemQuitMonitor, err error) {
	defer func() {
		if err != nil {
			err = errors.Join(err, bus.Close())
		}
	}()
	ctx, cancel := context.WithTimeout(d.lifetime, portalIOTime)
	defer cancel()
	m := &systemQuitMonitor{d: d, bus: bus, clock: clock, log: log, signals: make(chan *dbus.Signal, 16)}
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
		case sig, ok := <-m.signals:
			if !ok || m.monitorClosed(sig) {
				return
			}
			m.handleSignal(sig)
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

func (m *systemQuitMonitor) handleSignal(sig *dbus.Signal) {
	if sig.Sender != m.owner || sig.Path != portalDesktop || sig.Name != portalInhibit+".StateChanged" || len(sig.Body) != 2 {
		return
	}
	session, _ := sig.Body[0].(dbus.ObjectPath)
	state, _ := sig.Body[1].(map[string]dbus.Variant)
	status, _ := state["session-state"].Value().(uint32)
	if session != m.session {
		return
	}
	m.d.mu.Lock()
	defer m.d.mu.Unlock()
	switch status {
	case sessionQueryEnd:
		if m.round == nil && m.d.lifetime.Err() == nil && !m.d.quitCommitted {
			m.beginRoundLocked()
		}
	case sessionRunning, sessionEnding:
		m.endRoundLocked()
	}
}

func (m *systemQuitMonitor) beginRoundLocked() {
	r := &systemQuitRound{}
	m.round = r
	// A logout asks with its own cause even if a manual quit was pending.
	if pending := m.d.quitRound; pending != nil {
		m.d.cancelQuitLocked(pending)
	}
	if m.d.startQuitLocked(closeSystemQuit, nil, "") {
		r.vote = m.d.quitRound
		r.vote.system = func(allow bool, reason string) {
			if allow {
				r.agreed = true
				if r.responded {
					m.endRoundLocked()
				}
			} else {
				if reason == "" {
					reason = "A window refused to close"
				}
				r.refusal = reason
				if r.responded {
					m.requestHoldLocked(r, reason, false)
				}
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
	if r.vote != nil && m.d.quitRound == r.vote {
		m.d.cancelQuitLocked(r.vote)
	}
	if r.hold != "" || r.agreed {
		go func() {
			if r.hold != "" {
				m.closeHold(r.hold)
			}
			if r.agreed {
				m.d.quit()
			}
		}()
	}
}

func (m *systemQuitMonitor) requestHoldLocked(r *systemQuitRound, reason string, first bool) {
	deadline := m.clock.now().Add(portalHoldTime)
	expire := func() {
		if first {
			m.respondLocked(r)
		} else if m.round == r && r.hold == "" {
			m.log.Warn("system quit refusal could not hold logout", "reason", r.refusal)
		}
	}
	stop := m.clock.after(portalHoldTime, func() {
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
		timely := m.clock.now().Before(deadline)
		if err == nil && (!handle.IsValid() || !strings.HasPrefix(string(handle), m.request)) {
			err = fmt.Errorf("unexpected logout request handle %q", handle)
			handle = ""
		}
		m.d.mu.Lock()
		defer m.d.mu.Unlock()
		pending := stop()
		if !pending || !timely {
			if handle != "" {
				go m.closeHold(handle)
			}
			// A late reply may beat the scheduled timeout to this lock.
			if pending {
				expire()
			}
			return
		}
		if err != nil {
			m.log.Debug("logout hold not established", "err", err)
		} else if m.round != r {
			go m.closeHold(handle)
		} else {
			// A handle means requested, not that the desktop is holding logout.
			if r.hold != "" {
				go m.closeHold(r.hold)
			}
			r.hold = handle
		}
		expire()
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
			if reply := <-call.Done; reply.Err != nil {
				m.log.Debug("send Query End response", "err", reply.Err)
			}
		}
	}()
}

func (m *systemQuitMonitor) dispatchQueryEnd(ctx context.Context, r *systemQuitRound, portal dbus.BusObject) *dbus.Call {
	m.d.mu.Lock()
	defer m.d.mu.Unlock()
	if m.round != r || ctx.Err() != nil {
		return nil
	}
	// The protocol identifies only the session, not the round. Serialize
	// validation through the write (but not the reply) with round retirement.
	call := portal.GoWithContext(ctx, portalInhibit+".QueryEndResponse", 0, nil, m.session)
	r.responded = true
	if r.agreed {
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
