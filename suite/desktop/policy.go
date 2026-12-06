package desktop

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The app-source policy follows Frostmail's asset middleware.
const appCSP = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; " +
	"font-src 'self' data:; connect-src 'self'; frame-src 'self'; script-src 'self'; " +
	"object-src 'none'; base-uri 'none'; form-action 'none'"

const cspHeader = "Content-Security-Policy"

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
	// Native policy attachment and platform proof arrive in later steps.
	return pagePlatform{origin: origin}
}

func prepareRoutes(routes []AppRoute, platform pagePlatform) ([]AppRoute, error) {
	routes = slices.Clone(routes)
	seen := make(map[string]bool, len(routes))
	for _, route := range routes {
		clean := path.Clean(route.Path)
		if clean == "/" || !strings.HasPrefix(route.Path, "/") ||
			clean != strings.TrimSuffix(route.Path, "/") ||
			strings.ContainsAny(route.Path, "\\?#%") ||
			clean == "/wails" || strings.HasPrefix(clean, "/wails/") {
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

func policyMiddleware(next http.Handler, extra string, routes []AppRoute) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, csp := next, appCSP
		if extra != "" {
			csp += ", " + extra
		}
		longest := 0
		for _, route := range routes {
			if len(route.Path) > longest && (r.URL.Path == route.Path ||
				(strings.HasSuffix(route.Path, "/") && strings.HasPrefix(r.URL.Path, route.Path))) {
				handler, csp = route.Handler, route.CSP
				longest = len(route.Path)
			}
		}
		writer := &policyWriter{ResponseWriter: w, csp: csp}
		handler.ServeHTTP(writer, r)
		writer.apply()
	})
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
