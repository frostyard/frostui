package desktop

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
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
	Close() error
}

type portalConnection struct {
	*dbus.Conn
	socket net.Conn
}

// godbus closes its logical connection on a read error. The monitor alone
// owns the socket, including when a setup call is still using it.
type portalTransport struct{ net.Conn }

func (portalTransport) Close() error { return nil }

func newPortalConnection(socket net.Conn, receive func(*dbus.Message)) (*portalConnection, error) {
	conn, err := dbus.NewConn(portalTransport{socket}, dbus.WithIncomingInterceptor(receive))
	return &portalConnection{Conn: conn, socket: socket}, err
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
	select {
	case in.queue <- receivedPortalSignal{dbus.Signal{Sender: sender, Path: path, Name: name, Body: msg.Body}, at}:
	default:
		in.end(errPortalIngressFull)
	}
}

type systemQuitMonitor struct {
	bus     sessionPortalBus
	signals <-chan receivedPortalSignal
	owner   string
	session dbus.ObjectPath
}

type portalStateChange struct {
	state uint32
	at    time.Time
}

// runSystemQuitMonitor is intentionally not wired into desktop startup yet.
func runSystemQuitMonitor(lifetime context.Context,
	connect func(context.Context, func(*dbus.Message)) (sessionPortalBus, error),
	now func() time.Time, observe func(portalStateChange),
) (err error) {
	ctx, end := context.WithCancelCause(lifetime)
	defer end(nil)
	setup, cancelSetup := context.WithTimeout(ctx, portalSetupTime)
	defer cancelSetup()
	if err := setup.Err(); err != nil {
		return err
	}
	in := portalIngress{now: now, queue: make(chan receivedPortalSignal, portalQueueSize), end: end}
	bus, err := connect(setup, in.receive)
	if bus == nil {
		return err
	}
	m := systemQuitMonitor{bus: bus, signals: in.queue}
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
	return m.listen(ctx, pending, observe)
}

func (m *systemQuitMonitor) teardown() error {
	return m.bus.Close()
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

func (m *systemQuitMonitor) listen(ctx context.Context, pending []receivedPortalSignal, observe func(portalStateChange)) error {
	for _, sig := range pending {
		if end, err := m.handleSelectedSignal(ctx, sig, observe); end {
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
			if end, err := m.handleSelectedSignal(ctx, sig, observe); end {
				return err
			}
		}
	}
}

func (m *systemQuitMonitor) handleSelectedSignal(ctx context.Context, sig receivedPortalSignal, observe func(portalStateChange)) (bool, error) {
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
		observe(state)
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
