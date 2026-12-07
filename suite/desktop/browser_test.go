package desktop

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExpiredOrForeignPressCannotBeConsumed(t *testing.T) {
	var d Desktop
	now := time.Unix(1, 0)
	d.presses.Store(uint(1), now.Add(-pressTimeout-time.Nanosecond))
	d.presses.Store(uint(2), now.Add(time.Nanosecond))
	d.presses.Store(uint(3), now)
	for _, id := range []uint{1, 2, 4} {
		if d.consumePress(id, now) {
			t.Errorf("window %d consumed an expired, future or missing press", id)
		}
	}
	if d.consumePress(1, now.Add(-time.Millisecond)) || d.consumePress(2, now.Add(time.Millisecond)) {
		t.Fatal("an invalid press remained available for reuse")
	}
	if !d.consumePress(3, now) || d.consumePress(3, now) {
		t.Fatal("a valid press must be consumed exactly once by its own window")
	}
}

func TestChunkedBrowserRequestsUseOpenerPolicy(t *testing.T) {
	o, err := newOpener(nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	o.launch = func(target string) error {
		if target != "https://example.invalid/fixture" {
			t.Errorf("unexpected opener target %q", target)
		}
		calls++
		return nil
	}
	d := Desktop{policy: windowPolicy{opener: o}}
	handler := d.browserRuntime(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("browser request reached Wails' fallback handler")
	}))
	for i, body := range []string{
		`{"object":9,"method":0,`,
		`"args":{"url":"https://example.invalid/fixture"}}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/wails/runtime", strings.NewReader(body))
		req.Header.Set("x-wails-window-id", "1")
		req.Header.Set("x-wails-chunk-id", "fixture")
		req.Header.Set("x-wails-chunk-index", fmt.Sprint(i))
		req.Header.Set("x-wails-chunk-total", "2")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != http.StatusOK {
			t.Fatalf("chunk %d got HTTP %d: %s", i, response.Code, response.Body)
		}
		if i == 1 && response.Body.String() != "{}" {
			t.Fatalf("completed browser call reply = %q, want {}", response.Body)
		}
	}
	if calls != 0 {
		t.Fatalf("opener called %d times without a press", calls)
	}
}
