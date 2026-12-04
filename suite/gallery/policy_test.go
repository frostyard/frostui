package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGalleryPolicyRoutes(t *testing.T) {
	const origin = "http://127.0.0.1:18771"
	const lodgeExpected = "default-src 'none'; script-src http://127.0.0.1:18771/app/gallery/assets/ 'wasm-unsafe-eval'; " +
		"style-src http://127.0.0.1:18771/app/gallery/assets/ 'unsafe-inline'; img-src 'self' data:; media-src 'self'; " +
		"font-src http://127.0.0.1:18771/app/gallery/ data:; connect-src http://127.0.0.1:18771/app/gallery/ ws://127.0.0.1:18771/app/gallery/api; " +
		"frame-src http://127.0.0.1:18771/app/gallery/; manifest-src 'none'; worker-src 'none'; object-src 'none'; base-uri 'none'; " +
		"form-action 'none'; frame-ancestors 'self'"
	const frostmailExpected = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; font-src 'self' data:; " +
		"connect-src 'self'; frame-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'"

	asset := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.Path)
	})
	lodge := lodgeFrame(asset, origin, "scheme=light", io.Discard)
	for _, tc := range []struct {
		name, request, policy string
		handler               http.Handler
	}{
		{"frostmail", "wails://localhost/assets/mock.js", frostmailExpected, galleryAssets(asset, frostmailPolicy, io.Discard)},
		{"lodge", origin + appPath + "assets/mock.js", lodgeExpected, lodge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.request, nil))
			if got := w.Header().Get("Content-Security-Policy"); got != tc.policy {
				t.Errorf("enforced policy = %q, want %q", got, tc.policy)
			}
			if w.Code != http.StatusOK || w.Body.String() != "/assets/mock.js" {
				t.Errorf("bundle request gave %d %q", w.Code, w.Body.String())
			}
		})
	}
	w := httptest.NewRecorder()
	lodge.ServeHTTP(w, httptest.NewRequest(http.MethodGet, origin+"/", nil))
	if !strings.Contains(w.Body.String(), `src="/app/gallery/?scheme=light"`) {
		t.Fatalf("lodge parent did not load the same-origin app iframe: %s", w.Body.String())
	}
}

func TestGalleryEventRoute(t *testing.T) {
	var events strings.Builder
	handler := galleryAssets(http.NotFoundHandler(), frostmailPolicy, &events)
	for _, tc := range []struct {
		method, body string
		code         int
	}{
		{http.MethodGet, "", http.StatusMethodNotAllowed},
		{http.MethodPost, "armed\nverified", http.StatusBadRequest},
		{http.MethodPost, "violation script-src-elem inline", http.StatusNoContent},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, "/gallery-event", strings.NewReader(tc.body)))
		if w.Code != tc.code {
			t.Errorf("%s %q returned %d, want %d", tc.method, tc.body, w.Code, tc.code)
		}
	}
	if got := events.String(); got != "violation script-src-elem inline\n" {
		t.Errorf("unexpected gate events: %q", got)
	}
}
