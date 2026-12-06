package desktop

import (
	"errors"
	"io"
	"net"
	"net/url"
	"testing"
	"time"
)

func TestTheSinkAnswersNothing(t *testing.T) {
	for _, observe := range []bool{false, true} {
		observed := make(chan string, 1)
		var observer func(net.Conn)
		if observe {
			observer = func(conn net.Conn) {
				buf := make([]byte, 4)
				_, _ = io.ReadFull(conn, buf)
				_, _ = io.WriteString(conn, "observer response")
				observed <- string(buf)
			}
		}

		var proxy string
		options := Options{ID: "org.example.fixture"}
		d, err := startDesktop(options, nativePagePlatform(), openSink, observer, func(d *Desktop) error {
			proxy = d.policy.proxy
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		shutdown := d.wailsConfiguration().OnShutdown
		t.Cleanup(shutdown)
		addr, err := url.Parse(proxy)
		if err != nil || addr.Scheme != "http" || addr.Hostname() != "127.0.0.1" || addr.Port() == "" {
			t.Fatalf("sink was unavailable before window startup: %q (%v)", proxy, err)
		}
		conn, err := net.DialTimeout("tcp", addr.Host, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(conn, "GET ")
		got, err := io.ReadAll(conn)
		if len(got) != 0 {
			t.Errorf("sink sent bytes: %q", got)
		}
		var timeout net.Error
		if errors.As(err, &timeout) && timeout.Timeout() {
			t.Fatalf("sink kept a connection open: %v", err)
		}
		if observe {
			select {
			case got := <-observed:
				if got != "GET " {
					t.Fatalf("observer read %q, want request bytes", got)
				}
			default:
				t.Fatal("sink did not deliver the request to its observer")
			}
		}
		shutdown()
		requireSinkClosed(t, addr.Host)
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
		func(func(net.Conn)) (*connectionSink, error) { return nil, errListen },
		nil, func(*Desktop) error { return nil })
	if d != nil || !errors.Is(err, errListen) {
		t.Fatalf("startup did not return the sink failure: desktop=%v err=%v", d, err)
	}

	errStart := errors.New("fixture startup failure after bind")
	var address string
	d, err = startDesktop(options, nativePagePlatform(), openSink, nil, func(d *Desktop) error {
		address = d.sink.listener.Addr().String()
		return errStart
	})
	if d != nil || !errors.Is(err, errStart) {
		t.Fatalf("startup did not return the later failure: desktop=%v err=%v", d, err)
	}
	requireSinkClosed(t, address)
}

func TestDevelopmentURLOpensNoSink(t *testing.T) {
	options := Options{ID: "org.example.fixture", DevelopmentURL: "http://127.0.0.1:4321/dev"}
	opened := false
	d, err := startDesktop(options, nativePagePlatform(),
		func(func(net.Conn)) (*connectionSink, error) {
			opened = true
			return nil, errors.New("fixture listener must not open")
		}, nil, func(*Desktop) error { return nil })
	if opened {
		t.Fatal("development URL opened the sink")
	}
	if !developmentBuild {
		if err == nil {
			t.Fatal("production build accepted a development URL")
		}
		return
	}
	if err != nil || d.sink != nil || d.policy.proxy != "" || d.wailsConfiguration().OnShutdown != nil {
		t.Fatalf("development mode did not skip the sink: %v", err)
	}
}
