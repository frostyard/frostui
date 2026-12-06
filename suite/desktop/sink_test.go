package desktop

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestTheSinkAnswersNothing(t *testing.T) {
	var addr string
	options := Options{ID: "org.example.fixture"}
	d, err := startDesktop(options, nativePagePlatform(), openSink, func(d *Desktop) error {
		var err error
		addr, err = sinkAddress(d.policy.proxy)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	shutdown := d.wailsConfiguration().OnShutdown
	t.Cleanup(shutdown)
	exchangeSink(t, addr, "GET ")
	shutdown()
	requireSinkClosed(t, addr)
}

func TestNewPassesSinkObserver(t *testing.T) {
	const request = "GET "
	type observation struct {
		request            string
		err                error
		writable, closable bool
	}
	observed := make(chan observation, 1)
	options := Options{ID: "org.example.fixture", SinkObserver: func(reader io.Reader) {
		_, writable := reader.(io.Writer)
		_, closable := reader.(io.Closer)
		buf := make([]byte, len(request))
		_, err := io.ReadFull(reader, buf)
		observed <- observation{string(buf), err, writable, closable}
	}}
	// Use the same startup path and listener as New. Stand in for Wails'
	// process-wide application so this test needs no desktop session.
	d, err := startDesktop(options, nativePagePlatform(), openSink, func(*Desktop) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.wailsConfiguration().OnShutdown)
	addr, err := sinkAddress(d.policy.proxy)
	if err != nil {
		t.Fatal(err)
	}
	exchangeSink(t, addr, request)
	select {
	case got := <-observed:
		if got.request != request || got.err != nil {
			t.Fatalf("sink observer read %q with error %v, want %q", got.request, got.err, request)
		}
		if got.writable || got.closable {
			t.Fatal("sink observer received access beyond reading")
		}
	default:
		t.Fatal("configured sink observer did not receive the connection")
	}
}

// The accepted socket uses an in-memory pipe so synctest can tell when
// both reads and the shutdown goroutine have reached their blocking points.
type sinkFixtureListener struct {
	accepted chan net.Conn
	closed   chan struct{}
	stop     sync.Once
}

func (l *sinkFixtureListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.accepted:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *sinkFixtureListener) Close() error {
	l.stop.Do(func() { close(l.closed) })
	return nil
}

func (*sinkFixtureListener) Addr() net.Addr { return nil }

func TestSinkShutdownClosesConnectionsAndWaitsForObservers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server, peer := net.Pipe()
		defer server.Close()
		defer peer.Close()
		listener := &sinkFixtureListener{accepted: make(chan net.Conn, 1), closed: make(chan struct{})}
		defer listener.Close()
		listener.accepted <- server
		sink := &connectionSink{
			listener: listener, stop: make(chan struct{}), done: make(chan struct{}),
			active: make(map[net.Conn]struct{}),
		}
		reading := make(chan struct{})
		observerRead := make(chan error, 1)
		peerRead := make(chan error, 1)
		releaseObserver := make(chan struct{}, 1)
		defer close(releaseObserver)
		observerFinished := make(chan struct{})
		shutdownFinished := make(chan struct{})

		go sink.accept(func(r io.Reader) {
			close(reading)
			var data [1]byte
			_, err := r.Read(data[:])
			observerRead <- err
			<-releaseObserver
			close(observerFinished)
		})
		go func() {
			var data [1]byte
			_, err := peer.Read(data[:])
			peerRead <- err
		}()
		synctest.Wait()
		select {
		case <-reading:
		default:
			t.Fatal("observer never started reading")
		}
		select {
		case err := <-observerRead:
			t.Fatalf("observer read returned before shutdown: %v", err)
		default:
		}

		shutdown := (&Desktop{sink: sink}).wailsConfiguration().OnShutdown
		go func() {
			shutdown()
			close(shutdownFinished)
		}()
		synctest.Wait()
		select {
		case <-listener.closed:
		default:
			t.Fatal("shutdown left the sink listener open")
		}
		select {
		case err := <-peerRead:
			if !errors.Is(err, io.EOF) {
				t.Fatalf("peer read returned %v, want EOF from socket close", err)
			}
		default:
			t.Fatal("shutdown left the accepted socket open")
		}
		select {
		case err := <-observerRead:
			if !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("observer read returned %v, want a closed pipe", err)
			}
		default:
			t.Fatal("shutdown did not unblock the observer read")
		}
		select {
		case <-shutdownFinished:
			t.Fatal("shutdown returned before the observer finished")
		default:
		}

		releaseObserver <- struct{}{}
		synctest.Wait()
		select {
		case <-observerFinished:
		default:
			t.Fatal("observer did not finish after being released")
		}
		select {
		case <-shutdownFinished:
		default:
			t.Fatal("shutdown did not finish after the observer returned")
		}
	})
}

func sinkAddress(proxy string) (string, error) {
	addr, err := url.Parse(proxy)
	if err != nil || addr.Scheme != "http" || addr.Hostname() != "127.0.0.1" || addr.Port() == "" {
		return "", fmt.Errorf("sink was unavailable before window startup: %q (%v)", proxy, err)
	}
	return addr.Host, nil
}

func exchangeSink(t *testing.T, address, request string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// The default sink may close before the client writes.
	_, _ = io.WriteString(conn, request)
	got, err := io.ReadAll(conn)
	if len(got) != 0 {
		t.Errorf("sink sent bytes: %q", got)
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		t.Fatalf("sink kept a connection open: %v", err)
	}
}

func requireSinkClosed(t *testing.T, address string) {
	t.Helper()
	if conn, err := net.DialTimeout("tcp", address, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("sink listener still accepts connections")
	}
}

func TestNewFailsWithoutTheSink(t *testing.T) {
	errListen := errors.New("fixture bind failure")
	options := Options{ID: "org.example.fixture"}
	d, err := startDesktop(options, nativePagePlatform(),
		func(func(io.Reader)) (*connectionSink, error) { return nil, errListen },
		func(*Desktop) error { return nil })
	if d != nil || !errors.Is(err, errListen) {
		t.Fatalf("startup did not return the sink failure: desktop=%v err=%v", d, err)
	}

	errStart := errors.New("fixture startup failure after bind")
	var address string
	d, err = startDesktop(options, nativePagePlatform(), openSink, func(d *Desktop) error {
		address = d.sink.listener.Addr().String()
		return errStart
	})
	if d != nil || !errors.Is(err, errStart) {
		t.Fatalf("startup did not return the later failure: desktop=%v err=%v", d, err)
	}
	requireSinkClosed(t, address)
}

func TestDevelopmentURLOpensNoSink(t *testing.T) {
	options := Options{
		ID: "org.example.fixture", DevelopmentURL: "http://127.0.0.1:4321/dev",
		SinkObserver: func(io.Reader) {},
	}
	opened := false
	d, err := startDesktop(options, nativePagePlatform(),
		func(func(io.Reader)) (*connectionSink, error) {
			opened = true
			return nil, errors.New("fixture listener must not open")
		}, func(*Desktop) error { return nil })
	if opened {
		t.Fatal("development URL opened the sink")
	}
	if !developmentBuild {
		if err == nil {
			t.Fatal("production build accepted a development URL")
		}
		if err.Error() != "development URL requires a development build" {
			t.Fatalf("production build returned the wrong development URL error: %v", err)
		}
		t.Log("production build refused the development URL before opening a sink")
		return
	}
	if err != nil || d.sink != nil || d.policy.proxy != "" || d.wailsConfiguration().OnShutdown != nil {
		t.Fatalf("development mode did not skip the sink: %v", err)
	}
}
