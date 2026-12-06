package desktop

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func startPolicyFixture(t *testing.T, options Options, platform pagePlatform) *Desktop {
	t.Helper()
	options.ID = "org.example.fixture"
	d, err := startDesktop(options, platform, openSink, nil, func(d *Desktop) error {
		if shutdown := d.wailsConfiguration().OnShutdown; shutdown != nil {
			t.Cleanup(shutdown)
		}
		d.create = func(options application.WebviewWindowOptions) application.Window {
			w := &fakeWindow{options: options}
			d.windowCreated(w)
			return w
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPolicyAddsNeverRemoves(t *testing.T) {
	const extra = "script-src 'none'"
	const fromHandler = "default-src *; script-src 'unsafe-inline'"
	d := startPolicyFixture(t, Options{
		AdditionalCSP: extra,
		Assets: application.AssetOptions{Middleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Fixture", "wrapped")
				next.ServeHTTP(w, r)
			})
		}},
	}, nativePagePlatform())
	const want = appCSP + ", " + extra + ", " + fromHandler
	for _, status := range []int{http.StatusOK, http.StatusNotFound, http.StatusNoContent} {
		app := d.wailsConfiguration()
		handler := app.Assets.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(cspHeader, fromHandler)
			w.Header().Set("X-Content-Type-Options", "removed")
			w.Header().Del("Referrer-Policy")
			switch status {
			case http.StatusOK:
				_, _ = io.WriteString(w, "app")
			case http.StatusNotFound:
				w.WriteHeader(status)
			}
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/index.html", nil))
		response := rec.Result()
		defer response.Body.Close()
		if got := response.Header.Get(cspHeader); got != want {
			t.Errorf("app policy was removed or rewritten: got %q, want %q", got, want)
		}
		if h := response.Header; h.Get("X-Content-Type-Options") != "nosniff" ||
			h.Get("Referrer-Policy") != "no-referrer" || h.Get("X-Fixture") != "wrapped" {
			t.Errorf("asset response headers = %v", h)
		}
	}
}

func TestAppRouteKeepsItsPolicy(t *testing.T) {
	const routeCSP = "default-src 'none'; sandbox"
	d := startPolicyFixture(t, Options{
		AdditionalCSP: "frame-src 'none'",
		AppRoutes: []AppRoute{{
			Path: "/parts/", CSP: routeCSP, Untrusted: true,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Del(cspHeader)
				http.Error(w, r.URL.Path, http.StatusGone)
			}),
		}},
	}, pagePlatform{origin: "https://app.test", proven: true})

	h := d.wailsConfiguration().Assets.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "asset")
	}))
	for _, tc := range []struct {
		path, policy, body string
		status             int
	}{
		{"/parts/file", routeCSP, "/parts/file\n", http.StatusGone},
		{"/parts", appCSP + ", frame-src 'none'", "asset", http.StatusOK},
		{"/parts-other/file", appCSP + ", frame-src 'none'", "asset", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if got := rec.Result().Header.Get(cspHeader); got != tc.policy {
			t.Errorf("route policy was lost for %s: got %q, want %q", tc.path, got, tc.policy)
		}
		if rec.Code != tc.status || rec.Body.String() != tc.body {
			t.Errorf("%s got %d %q, want %d %q", tc.path, rec.Code, rec.Body.String(), tc.status, tc.body)
		}
	}
}

func TestUntrustedRoutesRefusedWithoutPolicy(t *testing.T) {
	options := Options{ID: "org.example.fixture", AppRoutes: []AppRoute{
		{Path: "/payload", CSP: "default-src 'none'; sandbox", Untrusted: true, Handler: http.NotFoundHandler()},
	}}
	platform := pagePlatform{origin: "https://app.test"}
	listen := func(func(net.Conn)) (*connectionSink, error) {
		return nil, errors.New("listener reached")
	}
	_, err := startDesktop(options, platform, listen, nil, func(*Desktop) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "without a proven page policy") {
		t.Fatalf("unproven fixture did not refuse untrusted routes: %v", err)
	}
	_, err = New(options)
	if err == nil || !strings.Contains(err.Error(), "without a proven page policy") {
		t.Fatalf("production path did not refuse untrusted routes: %v", err)
	}
}

func windowPolicyFixture(t *testing.T, options Options) windowPolicy {
	t.Helper()
	var p windowPolicy
	var attached bool
	platform := pagePlatform{origin: "https://app.test", attach: func(_ application.Window, policy windowPolicy) {
		attached, p = true, policy
	}}
	options.Roles = []Role{{Name: "test", Path: "/index.html"}}
	d := startPolicyFixture(t, options, platform)
	openFixture(t, d, "test", "", nil)
	if !attached {
		t.Fatal("the role window did not receive a page policy")
	}
	return p
}

func TestNavigationStaysOnAppOrigin(t *testing.T) {
	check := func(p windowPolicy, target string, want bool) {
		t.Helper()
		if got := p.allowNavigation(target); got != want {
			t.Errorf("wrong navigation decision for %q: got %v, want %v", target, got, want)
		}
	}
	p := windowPolicyFixture(t, Options{})
	for _, target := range []string{"https://app.test/page?q=a#b", "https://App.Test:443/"} {
		check(p, target, true)
	}
	for _, target := range []string{
		"https://app.test:444/", "http://app.test/", "https://app.test.example.test/",
		"https://user@app.test/", "https://app.test./", "//app.test/", "/inside", "about:blank",
		"http://127.0.0.1:4321/app",
	} {
		check(p, target, false)
	}
	if developmentBuild {
		p = windowPolicyFixture(t, Options{DevelopmentURL: "http://127.0.0.1:4321/app"})
		check(p, "http://127.0.0.1:4321/other?q=one", true)
		check(p, "http://127.0.0.1:4322/app", false)
		check(p, "https://app.test/index.html", true)
	}
}

func TestNewWindowRefused(t *testing.T) {
	p := windowPolicyFixture(t, Options{})
	var got []string
	p.opener.launch = func(raw string) error {
		got = append(got, raw)
		return nil
	}
	for _, tc := range []struct {
		url     string
		pressed bool
	}{
		{"https://app.test/automatic", false},
		{"https://example.test/automatic", false},
		{"https://example.test/clicked", true},
	} {
		if allowed, err := p.allowNewWindow(tc.url, tc.pressed); allowed || err != nil {
			t.Fatalf("new window was not cleanly refused for %q: allowed=%v err=%v", tc.url, allowed, err)
		}
	}
	if len(got) != 1 || got[0] != "https://example.test/clicked" {
		t.Fatalf("launcher dispatched outside the explicit press: %q", got)
	}
}
