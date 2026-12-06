package bridge

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type testWindow struct {
	application.Window
}

type testStream struct {
	window *testWindow
	ctx    context.Context
	cancel context.CancelFunc
	in     chan []byte
	out    chan []byte
}

func newTestStream(t *testing.T) *testStream {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	return &testStream{window: &testWindow{}, ctx: ctx, cancel: cancel, in: make(chan []byte), out: make(chan []byte)}
}

func (p *testStream) Window() application.Window { return p.window }
func (p *testStream) Context() context.Context   { return p.ctx }
func (p *testStream) Close() error {
	p.cancel()
	return nil
}

func (p *testStream) Receive() ([]byte, error) {
	select {
	case frame := <-p.in:
		return frame, nil
	case <-p.ctx.Done():
		return nil, p.ctx.Err()
	}
}

func (p *testStream) Send(frame []byte) error {
	select {
	case p.out <- frame:
		return nil
	case <-p.ctx.Done():
		return p.ctx.Err()
	}
}

func startTestStream(p *testStream, owners map[application.Window]context.Context, limit int, dial Dialer) <-chan struct{} {
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		defer p.Close() // Wails closes its stream whenever the handler returns.
		serve(p, func(_ context.Context, window application.Window) (context.Context, bool) {
			ctx, ok := owners[window]
			return ctx, ok
		}, limit, dial)
	}()
	return returned
}

func requireReturned(t *testing.T, returned <-chan struct{}, reason string) {
	t.Helper()
	synctest.Wait()
	select {
	case <-returned:
	default:
		t.Fatal(reason)
	}
}

func requirePeerClosed(t *testing.T, peer net.Conn) {
	t.Helper()
	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("peer read error = %v, want EOF", err)
	}
}

func TestBridgeClosesWithWindow(t *testing.T) {
	t.Run("while copying", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			page := newTestStream(t)
			owner, closeWindow := context.WithCancel(t.Context())
			defer closeWindow()
			transport, peer := net.Pipe()
			defer peer.Close()
			dialed := make(chan context.Context, 1)
			returned := startTestStream(page, map[application.Window]context.Context{page.window: owner}, 8,
				func(ctx context.Context, _ application.Window) (net.Conn, error) {
					dialed <- ctx
					return transport, nil
				})
			dialContext := <-dialed

			// Leave the page-to-daemon pump blocked on a write and the
			// daemon-to-page pump blocked on a send when the window closes.
			page.in <- []byte("request")
			go func() { _, _ = io.WriteString(peer, "reply\n") }()
			synctest.Wait()
			closeWindow()
			requireReturned(t, returned, "window close left the bridge pumps running")
			if dialContext.Err() != context.Canceled || page.Context().Err() != context.Canceled {
				t.Fatal("window close did not cancel the dial context and stream")
			}
			requirePeerClosed(t, peer)
		})
	})
	for _, end := range []string{"window", "stream"} {
		t.Run("during dial/"+end, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				page := newTestStream(t)
				owner, closeWindow := context.WithCancel(t.Context())
				defer closeWindow()
				dialed := make(chan struct{})
				returned := startTestStream(page, map[application.Window]context.Context{page.window: owner}, 8,
					func(ctx context.Context, _ application.Window) (net.Conn, error) {
						close(dialed)
						<-ctx.Done()
						return nil, ctx.Err()
					})
				<-dialed
				if end == "window" {
					closeWindow()
				} else {
					page.Close()
				}
				requireReturned(t, returned, "close did not cancel the pending dial")
			})
		})
	}
	t.Run("unknown window", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			page := newTestStream(t)
			dials := 0
			returned := startTestStream(page, nil, 8, func(context.Context, application.Window) (net.Conn, error) {
				dials++
				return nil, errors.New("unknown window")
			})
			requireReturned(t, returned, "unknown window kept its stream open")
			if dials != 0 {
				t.Fatalf("unknown window caused %d dials", dials)
			}
		})
	})
}

func TestBridgeRefusesOverlongLine(t *testing.T) {
	for _, tc := range []struct {
		name     string
		frame    []byte
		fromPage bool
	}{
		{name: "from page", frame: []byte("12345"), fromPage: true},
		{name: "from daemon", frame: []byte("12345\n")},
		{name: "embedded LF", frame: []byte("a\nb"), fromPage: true},
		{name: "unterminated daemon line", frame: []byte("1234")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				page := newTestStream(t)
				transport, peer := net.Pipe()
				defer peer.Close()
				returned := startTestStream(page, map[application.Window]context.Context{page.window: t.Context()}, 4,
					func(context.Context, application.Window) (net.Conn, error) {
						return transport, nil
					})
				if tc.fromPage {
					page.in <- tc.frame
				} else {
					go func() {
						_, _ = peer.Write(tc.frame)
						if tc.name == "unterminated daemon line" {
							_ = peer.Close()
						}
					}()
				}
				requireReturned(t, returned, "invalid line did not terminate the bridge")
				if tc.name != "unterminated daemon line" {
					requirePeerClosed(t, peer)
				}
			})
		})
	}
}

func TestBridgeIsolatesWindows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := newTestStream(t), newTestStream(t)
		ownerA, closeA := context.WithCancel(t.Context())
		defer closeA()
		ownerB, closeB := context.WithCancel(t.Context())
		defer closeB()
		type ownerKey struct{}
		owners := map[application.Window]context.Context{
			a.window: context.WithValue(ownerA, ownerKey{}, "a"),
			b.window: context.WithValue(ownerB, ownerKey{}, "b"),
		}
		transportA, peerA := net.Pipe()
		defer peerA.Close()
		transportB, peerB := net.Pipe()
		defer peerB.Close()
		dialed := make(chan string, 2)
		dial := func(ctx context.Context, window application.Window) (net.Conn, error) {
			owner, _ := ctx.Value(ownerKey{}).(string)
			if window == a.window && owner == "a" {
				dialed <- owner
				return transportA, nil
			}
			if window == b.window && owner == "b" {
				dialed <- owner
				return transportB, nil
			}
			dialed <- "wrong owner"
			return nil, errors.New("wrong owner")
		}
		first := startTestStream(a, owners, 4, dial)
		second := startTestStream(b, owners, 4, dial)
		x, y := <-dialed, <-dialed
		if x == y || (x != "a" && x != "b") || (y != "a" && y != "b") {
			t.Fatalf("dial contexts were not isolated: %q and %q", x, y)
		}
		exchange(t, a, peerA, []byte{0xff, 0, '\r', 'A'})
		exchange(t, b, peerB, []byte("B\r"))
		closeA()
		requireReturned(t, first, "first bridge survived its window")
		requirePeerClosed(t, peerA)
		exchange(t, b, peerB, []byte{})
		b.Close()
		requireReturned(t, second, "second bridge survived its stream")
		requirePeerClosed(t, peerB)
		if ownerB.Err() != nil {
			t.Fatal("closing a stream canceled its owning window")
		}
	})
}

func exchange(t *testing.T, page *testStream, peer net.Conn, payload []byte) {
	t.Helper()
	framed := append(bytes.Clone(payload), '\n')
	page.in <- payload
	received := make([]byte, len(framed))
	if _, err := io.ReadFull(peer, received); err != nil || !bytes.Equal(received, framed) {
		t.Fatalf("daemon read %q, %v, want %q", received, err, framed)
	}
	go func() { _, _ = peer.Write(framed) }()
	if got := <-page.out; !bytes.Equal(got, payload) {
		t.Fatalf("page received %q, want %q", got, payload)
	}
}

func TestBridgeDoesNotReconnect(t *testing.T) {
	for _, drop := range []string{"dial fails", "daemon closes", "stream closes"} {
		t.Run(drop, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				page := newTestStream(t)
				transport, peer := net.Pipe()
				defer transport.Close()
				defer peer.Close()
				dials := 0
				returned := startTestStream(page, map[application.Window]context.Context{page.window: t.Context()}, 4,
					func(context.Context, application.Window) (net.Conn, error) {
						dials++
						if drop == "dial fails" || dials != 1 {
							return nil, errors.New("daemon unavailable")
						}
						return transport, nil
					})
				synctest.Wait()
				switch drop {
				case "daemon closes":
					peer.Close()
				case "stream closes":
					page.Close()
				}
				requireReturned(t, returned, "bridge did not return after disconnect")
				if dials != 1 {
					t.Fatalf("bridge dialed %d times, want exactly one", dials)
				}
			})
		})
	}
}

func TestReadLineChecksAggregateLength(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size, max  int
		wantAccept bool
	}{
		{"over aggregate limit", 4100, 4098, false},
		{"over limit before first refill", 4100, 100, false},
		{"exactly at aggregate limit", 4100, 4100, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := strings.Repeat("x", tc.size)
			reader := bufio.NewReaderSize(strings.NewReader(payload+"\n"), 4096)
			got, ok := readLine(reader, tc.max)
			if ok && !tc.wantAccept {
				t.Fatalf("accepted a %d-byte line with a maximum of %d", len(got), tc.max)
			}
			if tc.wantAccept && (!ok || string(got) != payload) {
				t.Fatalf("line at the %d-byte limit was not returned intact", tc.max)
			}
		})
	}
}

func TestReadLineBoundsUnterminatedInput(t *testing.T) {
	const limit, bufferSize = 100, 4096
	const inputSize = 3 * bufferSize
	input := &io.LimitedReader{R: strings.NewReader(strings.Repeat("x", inputSize)), N: inputSize}
	if _, ok := readLine(bufio.NewReaderSize(input, bufferSize), limit); ok {
		t.Fatal("accepted a line without LF")
	}
	if consumed := inputSize - input.N; consumed > limit+bufferSize {
		t.Fatalf("read %d bytes before rejecting an unterminated line, want at most %d", consumed, limit+bufferSize)
	}
}

func TestReadLineOwnsFramesAcrossRefills(t *testing.T) {
	var input strings.Builder
	var want []string
	for index := range 200 {
		line := strings.Repeat(string(rune('!'+index%90)), 47)
		want = append(want, line)
		input.WriteString(line + "\n")
	}
	reader := bufio.NewReaderSize(strings.NewReader(input.String()), 4096)
	frames := make([][]byte, 0, len(want))
	for range want {
		line, ok := readLine(reader, 47)
		if !ok {
			t.Fatal("short frame was refused")
		}
		frames = append(frames, line)
	}
	for index, line := range frames {
		if string(line) != want[index] {
			t.Fatalf("retained frame %d changed after a reader refill", index)
		}
	}
}

type heldReadConn struct {
	net.Conn
	started, released, closed chan struct{}
	ctx                       context.Context
}

func (conn *heldReadConn) Read([]byte) (int, error) {
	close(conn.started)
	select {
	case <-conn.released:
		return 0, io.EOF
	case <-conn.ctx.Done():
		return 0, conn.ctx.Err()
	}
}

func (conn *heldReadConn) Close() error {
	close(conn.closed)
	return conn.Conn.Close()
}

func TestBridgeJoinsBothPumps(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bound, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		page := newTestStream(t)
		transport, peer := net.Pipe()
		defer peer.Close()
		held := &heldReadConn{
			Conn: transport, ctx: bound, started: make(chan struct{}),
			released: make(chan struct{}), closed: make(chan struct{}),
		}
		returned := startTestStream(page, map[application.Window]context.Context{page.window: t.Context()}, 8,
			func(context.Context, application.Window) (net.Conn, error) { return held, nil })
		<-held.started
		page.Close()
		<-held.closed
		synctest.Wait()
		select {
		case <-returned:
			t.Error("serve returned while the daemon read pump was still active")
		default:
		}
		close(held.released)
		requireReturned(t, returned, "serve did not return after the held pump was released")
	})
}
