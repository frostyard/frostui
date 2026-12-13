package desktop

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The app-source policy follows Frostmail's asset middleware.
const appCSP = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; " +
	"font-src 'self' data:; connect-src 'self'; frame-src 'self'; script-src 'self'; " +
	"object-src 'none'; base-uri 'none'; form-action 'none'"

const cspHeader = "Content-Security-Policy"

const (
	suiteAssetPrefix = "/_suite/"
	admissionPath    = suiteAssetPrefix + "admission"
	holdingScript    = suiteAssetPrefix + "holding.js"
	admissionLimit   = 10 * time.Second
	holdingCSP       = "default-src 'none'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'"
	holdingPage      = `<!doctype html><html lang="en"><meta charset="utf-8"><title>Preparing page</title>` +
		`<script defer src="` + holdingScript + `"></script></html>`
)

//go:embed holding.js
var holdingJS string

// AppRoute serves app content with its own content security policy.
type AppRoute struct {
	// Path is an absolute request path. A trailing slash mounts a subtree.
	// The handler receives the original request path.
	Path string
	// CSP is the enforced policy for responses from this route.
	CSP string
	// Untrusted marks a route that serves content from outside the app.
	Untrusted bool
	Handler   http.Handler
}

// pagePlatform is internal. Native code owns both policy attachment and
// the decision that a platform has demonstrated all the policy rules.
type pagePlatform struct {
	origin string
	proven bool
	attach func(application.Window, windowPolicy)
}

func nativePagePlatform() pagePlatform {
	origin := "wails://localhost"
	if runtime.GOOS == "windows" {
		origin = "http://wails.localhost"
	}
	return pagePlatform{origin: origin, proven: nativePolicyProven}
}

func prepareRoutes(routes []AppRoute, platform pagePlatform) ([]AppRoute, error) {
	routes = slices.Clone(routes)
	seen := make(map[string]bool, len(routes))
	for _, route := range routes {
		clean := path.Clean(route.Path)
		if clean == "/" || !strings.HasPrefix(route.Path, "/") ||
			clean != strings.TrimSuffix(route.Path, "/") ||
			strings.ContainsAny(route.Path, "\\?#%") ||
			clean == "/wails" || strings.HasPrefix(clean, "/wails/") ||
			clean == "/_suite" || strings.HasPrefix(clean, suiteAssetPrefix) {
			return nil, fmt.Errorf("invalid app route path %q", route.Path)
		}
		if seen[route.Path] {
			return nil, fmt.Errorf("duplicate app route %q", route.Path)
		}
		seen[route.Path] = true
		if route.Handler == nil || strings.TrimSpace(route.CSP) == "" || strings.ContainsAny(route.CSP, "\r\n") {
			return nil, fmt.Errorf("app route %q requires a handler and a valid CSP header", route.Path)
		}
		if route.Untrusted && !platform.proven {
			return nil, fmt.Errorf("app route %q serves untrusted content without a proven page policy", route.Path)
		}
	}
	return routes, nil
}

func (d *Desktop) policyMiddleware(next http.Handler) http.Handler {
	assetCSP := appCSP
	if extra := d.options.AdditionalCSP; extra != "" {
		assetCSP += ", " + extra
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case admissionPath:
			setHoldingHeaders(w.Header())
			w.Header().Set("Cache-Control", "no-store")
			state, known := d.waitForPagePolicy(r.Context(), requestWindowID(r))
			if !known {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, string(state))
			return
		case holdingScript:
			setHoldingHeaders(w.Header())
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = io.WriteString(w, holdingJS)
			return
		}

		var match AppRoute
		for _, route := range d.options.AppRoutes {
			if len(route.Path) > len(match.Path) && (r.URL.Path == route.Path ||
				(strings.HasSuffix(route.Path, "/") && strings.HasPrefix(r.URL.Path, route.Path))) {
				match = route
			}
		}
		if match.Untrusted && d.holdUntrustedRoute(w, r) {
			return
		}
		writer := &policyWriter{ResponseWriter: w, csp: assetCSP}
		handler := next
		if match.Handler != nil {
			handler, writer.csp = match.Handler, match.CSP
		}
		handler.ServeHTTP(writer, r)
		writer.apply()
	})
}

func setHoldingHeaders(h http.Header) {
	h.Set(cspHeader, holdingCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

type policyAdmission string

const (
	policyPending   policyAdmission = "pending"
	policyInstalled policyAdmission = "installed"
	policyFailed    policyAdmission = "failed"
)

// The desktop lock guards the state and its transition channel. A request
// retains its original viewPolicy while waiting, even if the window closes.
type viewPolicy struct {
	window  application.Window
	state   policyAdmission
	changed chan struct{} // non-nil while pending
}

func (p *viewPolicy) move(state policyAdmission) {
	if p.changed != nil {
		close(p.changed)
		p.changed = nil
	}
	p.state = state
	if state == policyPending {
		p.changed = make(chan struct{})
	}
}

func (d *Desktop) reportPagePolicy(window application.Window, state policyAdmission, err error) {
	id := window.ID()
	d.mu.Lock()
	p := d.pagePolicies[id]
	if p == nil || p.window != window || p.state == policyFailed || p.state == state {
		d.mu.Unlock()
		return
	}
	p.move(state)
	d.mu.Unlock()
	if state == policyFailed {
		logger := slog.Default()
		if d.app != nil {
			logger = d.app.Logger
		}
		logger.Error("installing window page policy", "window", id, "err", err)
	}
}

func (d *Desktop) dropPagePolicy(id uint, view *viewPolicy) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pagePolicies[id] == view {
		delete(d.pagePolicies, id)
		// Wake outstanding requests so they can observe that the window is gone.
		view.move(policyFailed)
	}
}

func requestWindowID(r *http.Request) uint {
	values := r.Header.Values("x-wails-window-id")
	if len(values) != 1 {
		return 0
	}
	id, err := strconv.ParseUint(values[0], 10, 32)
	if err != nil {
		return 0
	}
	return uint(id)
}

func (d *Desktop) holdUntrustedRoute(w http.ResponseWriter, r *http.Request) bool {
	id := requestWindowID(r)
	state := policyFailed
	d.mu.Lock()
	if p := d.pagePolicies[id]; p != nil {
		state = p.state
	}
	d.mu.Unlock()
	if state == policyInstalled {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if state == policyPending {
		setHoldingHeaders(w.Header())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, holdingPage)
	} else {
		w.WriteHeader(http.StatusForbidden)
	}
	return true
}

func (d *Desktop) waitForPagePolicy(ctx context.Context, id uint) (policyAdmission, bool) {
	ctx, cancel := context.WithTimeout(ctx, admissionLimit)
	defer cancel()

	d.mu.Lock()
	p := d.pagePolicies[id]
	for p != nil && d.pagePolicies[id] == p {
		state, changed := p.state, p.changed
		d.mu.Unlock()
		if state != policyPending || ctx.Err() != nil {
			return state, true
		}
		// Wails serves assets in request goroutines. The native callbacks
		// can install the policy or close the window while a request waits.
		select {
		case <-changed:
		case <-ctx.Done():
		}
		d.mu.Lock()
	}
	d.mu.Unlock()
	return "", false
}

// Commit the kit's headers even when an asset handler replaces its own CSP.
// A comma-separated policy list survives web views that read one header value.
type policyWriter struct {
	http.ResponseWriter
	csp     string
	applied bool
}

func (w *policyWriter) apply() {
	if w.applied {
		return
	}
	w.applied = true
	h := w.Header()
	csp := w.csp
	for _, extra := range h.Values(cspHeader) {
		csp += ", " + extra
	}
	h.Set(cspHeader, csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

func (w *policyWriter) WriteHeader(status int) {
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.apply()
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *policyWriter) Write(body []byte) (int, error) {
	w.apply()
	return w.ResponseWriter.Write(body)
}

func (w *policyWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *policyWriter) Flush() { _ = w.FlushError() }

func (w *policyWriter) FlushError() error {
	w.apply()
	return http.NewResponseController(w.ResponseWriter).Flush()
}

type windowPolicy struct {
	appOrigin *url.URL
	devOrigin *url.URL
	proxy     string
	opener    opener
}

func (p windowPolicy) allowNavigation(raw string) bool {
	target, err := url.Parse(raw)
	if err != nil || target.User != nil || target.Opaque != "" || target.Host == "" {
		return false
	}
	return sameOrigin(target, p.appOrigin) || sameOrigin(target, p.devOrigin)
}

func sameOrigin(target, origin *url.URL) bool {
	return origin != nil && target.Scheme == origin.Scheme &&
		strings.EqualFold(target.Hostname(), origin.Hostname()) && originPort(target) == originPort(origin)
}

func originPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	switch u.Scheme {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}

// A native handler always refuses a new web view. It may hand a completed
// user press to the system opener, independently of that decision.
func (p windowPolicy) allowNewWindow(raw string, pressed bool) (bool, error) {
	return false, p.opener.open(raw, pressed)
}
