package desktop

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func startPolicyFixture(t *testing.T, options Options, platform pagePlatform) *Desktop {
	t.Helper()
	options.ID = "org.example.fixture"
	d, err := startDesktop(options, platform, openSink, func(d *Desktop) error {
		if shutdown := d.wailsConfiguration().OnShutdown; shutdown != nil {
			t.Cleanup(shutdown)
		}
		var nextID uint
		d.create = func(options application.WebviewWindowOptions) application.Window {
			nextID++
			w := &fakeWindow{id: nextID, options: options}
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
	const exactCSP = "default-src 'none'"
	const assetCSP = appCSP + ", frame-src 'none'"
	routeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Del(cspHeader)
		http.Error(w, r.URL.Path, http.StatusGone)
	})
	d := startPolicyFixture(t, Options{
		AdditionalCSP: "frame-src 'none'",
		Roles:         []Role{{Name: "test"}},
		AppRoutes: []AppRoute{
			{Path: "/parts/", CSP: routeCSP, Untrusted: true, Handler: routeHandler},
			{Path: "/notice", CSP: exactCSP, Handler: routeHandler},
		},
	}, pagePlatform{origin: "https://app.test", proven: true})
	window := openFixture(t, d, "test", "", nil)
	d.reportPagePolicy(window, policyInstalled, nil)

	h := d.wailsConfiguration().Assets.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "asset")
	}))
	for _, tc := range []struct {
		path, policy, body string
		status             int
	}{
		{"/parts/file", routeCSP, "/parts/file\n", http.StatusGone},
		{"/parts", assetCSP, "asset", http.StatusOK},
		{"/parts-other/file", assetCSP, "asset", http.StatusOK},
		{"/notice", exactCSP, "/notice\n", http.StatusGone},
		{"/noticeboard", assetCSP, "asset", http.StatusOK},
		{"/notice/child", assetCSP, "asset", http.StatusOK},
	} {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		r.Header.Set("x-wails-window-id", strconv.FormatUint(uint64(window.ID()), 10))
		h.ServeHTTP(rec, r)
		if got := rec.Result().Header.Get(cspHeader); got != tc.policy {
			t.Errorf("route policy was lost for %s: got %q, want %q", tc.path, got, tc.policy)
		}
		if rec.Code != tc.status || rec.Body.String() != tc.body {
			t.Errorf("%s got %d %q, want %d %q", tc.path, rec.Code, rec.Body.String(), tc.status, tc.body)
		}
	}
}

func TestAppRouteRequiresCSP(t *testing.T) {
	for _, csp := range []string{"", " \t"} {
		options := Options{ID: "org.example.fixture", AppRoutes: []AppRoute{
			{Path: "/notice", CSP: csp, Handler: http.NotFoundHandler()},
		}}
		listen := func(func(io.Reader)) (*connectionSink, error) {
			return nil, errors.New("listener reached")
		}
		_, err := startDesktop(options, nativePagePlatform(), listen, func(*Desktop) error { return nil })
		if err == nil || !strings.Contains(err.Error(), "requires a handler and a valid CSP header") {
			t.Errorf("startup did not reject a route with empty CSP %q: %v", csp, err)
		}
	}
}

func TestUntrustedRoutesRefusedWithoutPolicy(t *testing.T) {
	options := Options{ID: "org.example.fixture", AppRoutes: []AppRoute{
		{Path: "/payload", CSP: "default-src 'none'; sandbox", Untrusted: true, Handler: http.NotFoundHandler()},
	}}
	platform := pagePlatform{origin: "https://app.test"}
	listen := func(func(io.Reader)) (*connectionSink, error) {
		return nil, errors.New("listener reached")
	}
	_, err := startDesktop(options, platform, listen, func(*Desktop) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "without a proven page policy") {
		t.Fatalf("unproven fixture did not refuse untrusted routes: %v", err)
	}
	if !nativePolicyProven {
		_, err = New(options)
		if err == nil || !strings.Contains(err.Error(), "without a proven page policy") {
			t.Fatalf("production path did not refuse untrusted routes: %v", err)
		}
	}
}

const (
	admissionRoute    = "/payload"
	admissionRouteCSP = "default-src 'none'; sandbox"
	admissionExtraCSP = "default-src 'none'"
)

type admissionFixture struct {
	d       *Desktop
	handler http.Handler
	calls   int
}

func newAdmissionFixture(t *testing.T) *admissionFixture {
	t.Helper()
	f := &admissionFixture{}
	payload := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		f.calls++
		_, _ = io.WriteString(w, "payload")
	})
	f.d = startPolicyFixture(t, Options{
		AdditionalCSP: admissionExtraCSP,
		Roles:         []Role{{Name: "test", Many: true, Path: admissionRoute}},
		AppRoutes: []AppRoute{
			{Path: admissionRoute, CSP: admissionRouteCSP, Untrusted: true, Handler: payload},
			{Path: "/trusted", CSP: "default-src 'none'", Handler: admissionText("trusted")},
		},
	}, pagePlatform{origin: "https://app.test", proven: true})
	f.handler = f.d.wailsConfiguration().Assets.Middleware(admissionText("asset"))
	return f
}

func admissionText(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) })
}

func (f *admissionFixture) request(path string, windowIDs ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, id := range windowIDs {
		req.Header.Add("x-wails-window-id", id)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func admissionWindowID(window application.Window) string {
	return strconv.FormatUint(uint64(window.ID()), 10)
}

func (f *admissionFixture) assertRoute(t *testing.T, want int, windowIDs ...string) {
	t.Helper()
	calls := f.calls
	rec := f.request(admissionRoute+"?window=1", windowIDs...)
	var body, cache, csp string
	switch want {
	case http.StatusOK:
		body, csp = "payload", admissionRouteCSP
		calls++
	case http.StatusServiceUnavailable:
		body, cache, csp = holdingPage, "no-store", holdingCSP
	case http.StatusForbidden:
		cache = "no-store"
	}
	if rec.Code != want || rec.Body.String() != body || rec.Header().Get("Cache-Control") != cache || rec.Header().Get(cspHeader) != csp || f.calls != calls {
		t.Errorf("window %q: got status=%d body=%q cache=%q CSP=%q calls=%d; want status=%d body=%q cache=%q CSP=%q calls=%d",
			windowIDs, rec.Code, rec.Body, rec.Header().Get("Cache-Control"), rec.Header().Get(cspHeader), f.calls,
			want, body, cache, csp, calls)
	}
}

func TestUntrustedRouteWaitsForItsWindowsPolicy(t *testing.T) {
	f := newAdmissionFixture(t)
	restore := afterFixtureCreation(f.d, func(window *fakeWindow) {
		f.assertRoute(t, http.StatusServiceUnavailable, admissionWindowID(window))
	})
	window := openFixture(t, f.d, "test", "", nil)
	restore()
	id := admissionWindowID(window)
	f.d.reportPagePolicy(window, policyInstalled, nil)
	f.assertRoute(t, http.StatusOK, id)
	f.assertRoute(t, http.StatusForbidden)
	f.assertRoute(t, http.StatusForbidden, "invalid")
	f.assertRoute(t, http.StatusForbidden, "0")
	f.assertRoute(t, http.StatusForbidden, "4294967296")
	f.assertRoute(t, http.StatusForbidden, "9999")
	f.assertRoute(t, http.StatusForbidden, id, "9999")
	f.d.reportPagePolicy(window, policyFailed, errors.New("test installation failed"))
	f.assertRoute(t, http.StatusForbidden, id)
	window.Close()
	f.d.reportPagePolicy(window, policyInstalled, nil)
	if f.d.pagePolicies[window.ID()] != nil {
		t.Error("closed window retained an admission record")
	}
	f.assertRoute(t, http.StatusForbidden, id)
}

func TestAReplacedWebViewWaitsAgain(t *testing.T) {
	f := newAdmissionFixture(t)
	window := openFixture(t, f.d, "test", "", nil)
	id := admissionWindowID(window)
	f.d.reportPagePolicy(window, policyInstalled, nil)
	f.assertRoute(t, http.StatusOK, id)
	f.d.reportPagePolicy(window, policyPending, nil)
	f.assertRoute(t, http.StatusServiceUnavailable, id)
	f.d.reportPagePolicy(window, policyInstalled, nil)
	f.assertRoute(t, http.StatusOK, id)
}

func TestAFailedInstallIsFinal(t *testing.T) {
	f := newAdmissionFixture(t)
	window := openFixture(t, f.d, "test", "", nil)
	id := admissionWindowID(window)
	var log bytes.Buffer
	f.d.app = &application.App{Logger: slog.New(slog.NewTextHandler(&log, nil))}
	err := errors.New("the web view has no policy hook")
	f.d.reportPagePolicy(window, policyFailed, err)
	f.assertRoute(t, http.StatusForbidden, id)
	f.d.reportPagePolicy(window, policyPending, nil)
	f.d.reportPagePolicy(window, policyInstalled, nil)
	f.assertRoute(t, http.StatusForbidden, id)
	if !strings.Contains(log.String(), err.Error()) {
		t.Errorf("failed installation did not log its error: %q", &log)
	}
}

func TestTrustedRoutesDoNotWait(t *testing.T) {
	f := newAdmissionFixture(t)
	window := openFixture(t, f.d, "test", "", nil)
	for _, tc := range []struct{ path, body, csp string }{
		{"/trusted", "trusted", "default-src 'none'"},
		{"/index.html", "asset", appCSP + ", " + admissionExtraCSP},
	} {
		rec := f.request(tc.path, admissionWindowID(window))
		if rec.Code != http.StatusOK || rec.Body.String() != tc.body || rec.Header().Get(cspHeader) != tc.csp || rec.Header().Get("Cache-Control") != "" {
			t.Errorf("%s got %d %q %v", tc.path, rec.Code, rec.Body, rec.Header())
		}
	}
}

func TestAdmissionIsByWindow(t *testing.T) {
	f := newAdmissionFixture(t)
	a, b := openFixture(t, f.d, "test", "a", nil), openFixture(t, f.d, "test", "b", nil)
	aID, bID := admissionWindowID(a), admissionWindowID(b)
	f.d.reportPagePolicy(a, policyInstalled, nil)
	f.assertRoute(t, http.StatusOK, aID)
	f.assertRoute(t, http.StatusServiceUnavailable, bID)
	f.d.reportPagePolicy(b, policyInstalled, nil)
	f.d.reportPagePolicy(a, policyPending, nil)
	f.assertRoute(t, http.StatusOK, bID)
	f.assertRoute(t, http.StatusServiceUnavailable, aID)
	f.d.reportPagePolicy(a, policyFailed, errors.New("replacement failed"))
	f.assertRoute(t, http.StatusOK, bID)
	f.assertRoute(t, http.StatusForbidden, aID)
}

func TestTheAdmissionAnswerIsTheWindowsOwn(t *testing.T) {
	f := newAdmissionFixture(t)
	synctest.Test(t, func(t *testing.T) {
		a, b := openFixture(t, f.d, "test", "a", nil), openFixture(t, f.d, "test", "b", nil)
		ask := func(w application.Window) <-chan *httptest.ResponseRecorder {
			answer := make(chan *httptest.ResponseRecorder, 1)
			go func() { answer <- f.request(admissionPath, admissionWindowID(w)) }()
			return answer
		}
		waiting := func(answer <-chan *httptest.ResponseRecorder) {
			t.Helper()
			select {
			case rec := <-answer:
				t.Fatalf("poll answered early: %d %q", rec.Code, rec.Body)
			default:
			}
		}
		check := func(answer <-chan *httptest.ResponseRecorder, want policyAdmission) {
			t.Helper()
			select {
			case rec := <-answer:
				if rec.Code != http.StatusOK || rec.Body.String() != string(want) || rec.Header().Get("Cache-Control") != "no-store" {
					t.Errorf("poll got %d %q %v, want %q", rec.Code, rec.Body, rec.Header(), want)
				}
			default:
				t.Errorf("poll did not answer %q", want)
			}
		}
		aAnswer, bAnswer := ask(a), ask(b)
		synctest.Wait()
		waiting(aAnswer)
		waiting(bAnswer)
		d := f.d
		d.reportPagePolicy(a, policyInstalled, nil)
		synctest.Wait()
		check(aAnswer, policyInstalled)
		waiting(bAnswer)
		d.reportPagePolicy(a, policyPending, nil)
		aAnswer = ask(a)
		synctest.Wait()
		d.reportPagePolicy(a, policyFailed, errors.New("replacement failed"))
		synctest.Wait()
		check(aAnswer, policyFailed)
		waiting(bAnswer)
		// These sleeps only advance synctest's injected clock.
		time.Sleep(10*time.Second - time.Nanosecond)
		synctest.Wait()
		waiting(bAnswer)
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		check(bAnswer, policyPending)
	})
}

func TestTheAdmissionAddressRefusesAWindowItDoesNotKnow(t *testing.T) {
	f := newAdmissionFixture(t)
	synctest.Test(t, func(t *testing.T) {
		window := openFixture(t, f.d, "test", "", nil)
		id := admissionWindowID(window)
		assertRefused := func(rec *httptest.ResponseRecorder) {
			t.Helper()
			if rec.Code != http.StatusForbidden || rec.Body.Len() != 0 || rec.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("admission refusal got %d %q %v", rec.Code, rec.Body, rec.Header())
			}
		}
		assertRefused(f.request(admissionPath))
		assertRefused(f.request(admissionPath, "bad"))
		assertRefused(f.request(admissionPath, "9999"))
		answer := make(chan *httptest.ResponseRecorder, 1)
		go func() { answer <- f.request(admissionPath, id) }()
		synctest.Wait()
		if len(answer) != 0 {
			t.Fatal("pending window's question answered before closure")
		}
		window.Close()
		synctest.Wait()
		select {
		case rec := <-answer:
			assertRefused(rec)
		default:
			t.Fatal("closing the window did not end the wait")
		}
		assertRefused(f.request(admissionPath, id))
	})
}

func TestTheHoldingPageCarriesOnlyTheKitsPolicy(t *testing.T) {
	f := newAdmissionFixture(t)
	pending := openFixture(t, f.d, "test", "pending", nil)
	installed := openFixture(t, f.d, "test", "installed", nil)
	f.d.reportPagePolicy(installed, policyInstalled, nil)
	const kitCSP = "default-src 'none'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'"
	for _, tc := range []struct {
		path   string
		window application.Window
		status int
		body   string
	}{
		{admissionRoute, pending, http.StatusServiceUnavailable, holdingPage},
		{holdingScript, pending, http.StatusOK, holdingJS},
		{admissionPath, installed, http.StatusOK, "installed"},
		{admissionPath, nil, http.StatusForbidden, ""},
	} {
		var ids []string
		if tc.window != nil {
			ids = []string{admissionWindowID(tc.window)}
		}
		rec := f.request(tc.path, ids...)
		if rec.Code != tc.status || rec.Body.String() != tc.body || !slices.Equal(rec.Header().Values(cspHeader), []string{kitCSP}) {
			t.Errorf("%s got %d %q %v", tc.path, rec.Code, rec.Body, rec.Header())
		}
	}
	f.assertRoute(t, http.StatusOK, admissionWindowID(installed))
	if got := f.request("/index.html", admissionWindowID(installed)).Header().Get(cspHeader); got != appCSP+", "+admissionExtraCSP {
		t.Errorf("app file CSP = %q", got)
	}
}

func TestTheKitsAdmissionAddressIsReserved(t *testing.T) {
	for _, path := range []string{"/_suite", "/_suite/", admissionPath, holdingScript, "/_suite/other/"} {
		_, err := prepareRoutes([]AppRoute{{Path: path, CSP: appCSP, Handler: http.NotFoundHandler()}}, nativePagePlatform())
		if err == nil || !strings.Contains(err.Error(), "invalid app route path") {
			t.Errorf("reserved route %q was accepted: %v", path, err)
		}
	}
	f := newAdmissionFixture(t)
	rec := f.request(holdingScript)
	if rec.Code != http.StatusOK || rec.Body.String() != holdingJS || rec.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("kit script got %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

func windowPolicyFixture(t *testing.T, options Options) windowPolicy {
	t.Helper()
	return windowPolicyAtOrigin(t, options, "https://app.test")
}

func windowPolicyAtOrigin(t *testing.T, options Options, origin string) windowPolicy {
	t.Helper()
	var p windowPolicy
	var attached bool
	platform := pagePlatform{origin: origin, attach: func(_ application.Window, policy windowPolicy) {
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
		"https://app.test:444/", "http://app.test/", "http://app.test:443/", "https://app.test.example.test/",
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

func TestNavigationUsesProductionAppOrigins(t *testing.T) {
	for _, fixture := range []struct {
		name, origin, inside string
		outside              []string
	}{
		{"wails", "wails://localhost", "wails://localhost/page?q=a#b", []string{
			"wails://wails.localhost/", "wails://localhost:80/", "http://localhost/",
		}},
		{"windows", "http://wails.localhost", "http://wails.localhost:80/page?q=a#b", []string{
			"http://localhost/", "http://wails.localhost:81/", "https://wails.localhost:80/",
		}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			p := windowPolicyAtOrigin(t, Options{}, fixture.origin)
			if !p.allowNavigation(fixture.inside) {
				t.Errorf("production origin refused its own page %q", fixture.inside)
			}
			for _, target := range fixture.outside {
				if p.allowNavigation(target) {
					t.Errorf("production origin allowed wrong-origin navigation to %q", target)
				}
			}
		})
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
