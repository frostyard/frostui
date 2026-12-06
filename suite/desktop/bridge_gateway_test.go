package desktop_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/frostyard/frostui/suite/bridge"
	"github.com/frostyard/frostui/suite/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type memoryAssetTransport struct {
	handler http.Handler
}

func (*memoryAssetTransport) Start(context.Context, *application.MessageProcessor) error {
	return nil
}

func (*memoryAssetTransport) JSClient() []byte { return nil }
func (*memoryAssetTransport) Stop() error      { return nil }
func (m *memoryAssetTransport) ServeAssets(handler http.Handler) error {
	m.handler = handler
	return nil
}

var bridgeFixture = sync.OnceValues(func() (*desktop.Desktop, http.Handler) {
	transport := new(memoryAssetTransport)
	d, err := desktop.NewWailsBridgeFixture(transport)
	if err != nil {
		panic(err)
	}
	d.App().Window.OnCreate(func(window application.Window) {
		if bridgeCreationHook != nil {
			bridgeCreationHook(window)
		}
	})
	return d, transport.handler
})

var bridgePageID atomic.Uint64
var bridgeCreationHook func(application.Window)

func TestBridgeRegistrationGateway(t *testing.T) {
	d, assets := bridgeFixture()
	var dialCount atomic.Int32
	owners := make(chan application.Window, 4)
	transport, peer := net.Pipe()
	defer transport.Close()
	defer peer.Close()
	dial := func(_ context.Context, owner application.Window) (net.Conn, error) {
		owners <- owner
		if dialCount.Add(1) == 1 {
			return transport, nil
		}
		return nil, errors.New("unexpected extra dial")
	}
	for _, tc := range []struct {
		label, name string
		limit       int
		dial        bridge.Dialer
		desktop     *desktop.Desktop
		wantError   string
	}{
		{"empty name", "", 4, dial, d, "name must be 1 to 256 bytes"},
		{"long name", strings.Repeat("a", 257), 4, dial, d, "name must be 1 to 256 bytes"},
		{"zero limit", "relay", 0, dial, d, "maximum line length must be positive"},
		{"negative limit", "relay", -1, dial, d, "maximum line length must be positive"},
		{"nil dialer", "relay", 4, nil, d, "dialer is required"},
		{"nil desktop", "relay", 4, dial, nil, "requires a running or initialized desktop"},
		{"zero desktop", "relay", 4, dial, &desktop.Desktop{}, "requires a running or initialized desktop"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			err := bridge.Register(tc.desktop, tc.name, tc.limit, tc.dial)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("registration error = %v, want %q", err, tc.wantError)
			}
		})
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	if err := peer.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	name := fmt.Sprintf("bridge-gateway-%d", bridgePageID.Add(1))
	if err := bridge.Register(d, name, 4, dial); err != nil {
		t.Fatal(err)
	}
	owner, err := d.Open("editor", name, nil)
	if err != nil {
		t.Fatal(err)
	}
	foreign := d.App().Window.NewWithOptions(application.WebviewWindowOptions{Name: owner.Name()})
	defer d.App().Window.Remove(foreign.ID())
	defer d.App().Window.Remove(owner.ID())

	// Submit an actual Wails open from the foreign window first. Its close
	// frame marks handler completion, so the assertion needs no scheduling guess.
	unowned := gatewayPage{ctx, assets, foreign.ID(), name + "-foreign"}
	unowned.send(t, "1", name, "")
	unowned.waitFor(t, 2)
	if dialCount.Load() != 0 {
		t.Fatal("a foreign Wails window reached the dialer")
	}

	page := gatewayPage{ctx, assets, owner.ID(), name + "-owner"}
	page.send(t, "1", name, "")
	if kind := page.firstFrame(t); kind != 1 {
		t.Fatalf("registered stream name was refused: frame kind %d", kind)
	}
	select {
	case actual := <-owners:
		if actual != owner {
			t.Fatal("the gateway dialed for a different Wails window")
		}
	case <-ctx.Done():
		t.Fatal("the registered Wails handler did not dial")
	}

	page.send(t, "0", "", "abcd")
	line := make([]byte, 5)
	if _, err := io.ReadFull(peer, line); err != nil || string(line) != "abcd\n" {
		t.Fatalf("gateway line at the configured limit = %q, %v", line, err)
	}
	page.send(t, "0", "", "abcde")
	if n, err := peer.Read(line); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("gateway ignored the configured line limit: read %d bytes, %v", n, err)
	}
	page.waitFor(t, 2)
}

func TestBridgeGatewayWaitsForWindowConfirmation(t *testing.T) {
	d, assets := bridgeFixture()
	name := fmt.Sprintf("bridge-startup-%d", bridgePageID.Add(1))
	// Start Wails' long-lived session reaper outside the test bubble.
	warmup := gatewayPage{t.Context(), assets, 0, name + "-warmup"}
	warmup.send(t, "1", name+"-unregistered", "")
	warmup.poll(t)
	synctest.Test(t, func(t *testing.T) {
		dials := make(chan application.Window, 3)
		if err := bridge.Register(d, name, 4, func(_ context.Context, w application.Window) (net.Conn, error) {
			dials <- w
			return nil, io.EOF
		}); err != nil {
			t.Fatal(err)
		}
		var earlyOwner, foreign application.Window
		bridgeCreationHook = func(window application.Window) {
			if earlyOwner != nil {
				return
			}
			earlyOwner = window
			foreign = d.App().Window.NewWithOptions(application.WebviewWindowOptions{Name: window.Name()})
			ownerPage := gatewayPage{t.Context(), assets, window.ID(), name + "-owner"}
			foreignPage := gatewayPage{t.Context(), assets, foreign.ID(), name + "-foreign"}
			canceledPage := gatewayPage{t.Context(), assets, window.ID(), name + "-canceled"}
			for _, page := range []gatewayPage{ownerPage, foreignPage, canceledPage} {
				pprof.Do(t.Context(), pprof.Labels("bridge-startup-handler", page.session), func(context.Context) {
					page.send(t, "1", name, "")
				})
			}
			synctest.Wait()
			for _, page := range []gatewayPage{ownerPage, foreignPage, canceledPage} {
				if !hasStartupHandler(t, page) {
					t.Errorf("startup stream %s returned before window confirmation", page.session)
				}
			}
			canceledPage.send(t, "2", "", "")
			synctest.Wait()
			if hasStartupHandler(t, canceledPage) {
				t.Error("closed Wails stream remained in the admission wait")
			}
			if len(dials) != 0 {
				t.Error("a stream dialed before window confirmation")
			}
		}
		defer func() { bridgeCreationHook = nil }()
		owner, err := d.Open("editor", name, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer d.App().Window.Remove(owner.ID())
		defer d.App().Window.Remove(foreign.ID())
		synctest.Wait()
		if owner != earlyOwner || len(dials) != 1 || <-dials != owner {
			t.Fatal("only the exact confirmed window should dial")
		}
		for _, page := range []gatewayPage{
			{t.Context(), assets, owner.ID(), name + "-owner"},
			{t.Context(), assets, foreign.ID(), name + "-foreign"},
		} {
			page.waitFor(t, 2)
		}
	})
}

func hasStartupHandler(t *testing.T, page gatewayPage) bool {
	t.Helper()
	// The real Wails handler inherits the label from the open request. This
	// observes whether it exited even when a peer close suppresses a reply.
	var goroutines bytes.Buffer
	if err := pprof.Lookup("goroutine").WriteTo(&goroutines, 1); err != nil {
		t.Fatal(err)
	}
	label := fmt.Sprintf(`"bridge-startup-handler":%q`, page.session)
	return strings.Contains(goroutines.String(), label)
}

// gatewayPage exercises the pinned Wails desktop stream protocol through the
// real asset handler, with the headers the webview and runtime supply.
type gatewayPage struct {
	ctx     context.Context
	assets  http.Handler
	window  uint
	session string
}

func (page gatewayPage) request(method, path, body string) *http.Request {
	req := httptest.NewRequestWithContext(page.ctx, method, "/wails/stream/"+path, strings.NewReader(body))
	req.Header.Set("X-Wails-Window-Id", strconv.FormatUint(uint64(page.window), 10))
	req.Header.Set("X-Wails-Stream-Session", page.session)
	req.Header.Set("X-Wails-Stream-Generation", "1")
	return req
}

func (page gatewayPage) send(t *testing.T, kind, name, body string) {
	t.Helper()
	req := page.request(http.MethodPost, "send", body)
	req.Header.Set("X-Wails-Stream-Conn", "1")
	req.Header.Set("X-Wails-Stream-Kind", kind)
	req.Header.Set("X-Wails-Stream-Name", name)
	rw := httptest.NewRecorder()
	page.assets.ServeHTTP(rw, req)
	if rw.Code != http.StatusNoContent {
		t.Fatalf("Wails stream send returned HTTP %d: %s", rw.Code, rw.Body)
	}
}

func (page gatewayPage) firstFrame(t *testing.T) byte {
	t.Helper()
	return page.poll(t)[0]
}

func (page gatewayPage) waitFor(t *testing.T, kind byte) {
	t.Helper()
	for range 2 { // Wails can return the open and close in separate polls.
		for _, got := range page.poll(t) {
			if got == kind {
				return
			}
		}
	}
	t.Fatalf("Wails did not send frame kind %d", kind)
}

func (page gatewayPage) poll(t *testing.T) []byte {
	t.Helper()
	rw := httptest.NewRecorder()
	page.assets.ServeHTTP(rw, page.request(http.MethodGet, "poll", ""))
	data := rw.Body.Bytes()
	if rw.Code != http.StatusOK || len(data) < 9 || string(data[:4]) != "WS1\x00" {
		t.Fatalf("invalid Wails stream poll, HTTP %d: %q", rw.Code, data)
	}
	count := binary.BigEndian.Uint32(data[5:9])
	data = data[9:]
	var kinds []byte
	for range count {
		if len(data) < 9 {
			t.Fatal("truncated Wails frame header")
		}
		size := int(binary.BigEndian.Uint32(data[5:9]))
		if size < 0 || size > len(data)-9 {
			t.Fatal("truncated Wails frame payload")
		}
		kinds = append(kinds, data[4])
		data = data[9+size:]
	}
	if len(kinds) == 0 {
		t.Fatal("Wails returned no stream frames")
	}
	return kinds
}
