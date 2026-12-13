//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const admissionFixtureScript = `
const report = (event) => fetch("/observation?" + new URLSearchParams({event}));
const shape = new URLSearchParams(location.search).get("frame");
if (location.pathname === "/route") {
  report("page " + location.href + " " + document.body.innerText);
} else if (shape === null) {
  location.href = "/route#";
} else {
  const frame = document.createElement("iframe");
  frame.setAttribute("sandbox", shape);
  document.body.append(frame);
  window.startFrame = async () => {
    if (shape !== "allow-scripts allow-same-origin") {
      await report("frame " + frame.hasAttribute("src"));
      for (;;) {
        const response = await fetch("/_suite/admission", {cache: "no-store"});
        const state = response.ok ? await response.text() : "failed";
        if (state === "pending") continue;
        if (state !== "installed") {
          await report("refused frame " + frame.hasAttribute("src"));
          return;
        }
        break;
      }
    }
    frame.addEventListener("load", () => {
      if (shape !== "allow-scripts allow-same-origin" ||
          frame.contentDocument?.body?.innerText === "admitted") {
        report("frame loaded " + (frame.contentDocument?.body?.innerText ?? "opaque"));
      }
    });
    frame.src = "/route";
  };
  window.inspectFrame = () => report("frame state " + (frame.contentDocument?.title ||
    (frame.hasAttribute("src") ? "addressed" : "unaddressed")));
  window.probeFrameRoute = async () => {
    const response = await fetch("/route?frame-probe", {cache: "no-store"});
    await report("frame probe " + response.status);
  };
  report("frame ready");
}`

// Pause a refused navigation after the decision but before its response
// reaches WebKit. This lets the test finish installation in that interval.
type pausedRefusal struct {
	http.ResponseWriter
	finish <-chan struct{}
	ctx    context.Context
}

func (w pausedRefusal) WriteHeader(status int) {
	if status == http.StatusServiceUnavailable {
		fmt.Println("refusal", status)
		select {
		case <-w.finish:
		case <-w.ctx.Done():
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func runAdmissionFixture() error {
	path, extra := os.Getenv("SUITE_ADMISSION_PATH"), os.Getenv("SUITE_ADMISSION_CSP")
	var calls atomic.Int32
	report := make(chan func(), 1)
	finishRefusal := make(chan struct{})
	holdLinuxPolicy = func(installed func()) { report <- installed }
	defer func() { holdLinuxPolicy = nil }()
	const page = `<!doctype html><body><script defer src="/probe.js"></script>`
	d, err := startDesktop(Options{
		ID: "org.example.suiteAdmission", AdditionalCSP: extra,
		Roles: []Role{{Name: "test", Path: path}},
		Assets: application.AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/":
				w.Header().Set("Content-Type", "text/html")
				_, _ = io.WriteString(w, page)
			case "/observation":
				fmt.Println(r.URL.Query().Get("event"))
				w.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(w, r)
			}
		})},
		AppRoutes: []AppRoute{
			{Path: "/route", Untrusted: true, CSP: "default-src 'none'; script-src 'self'; connect-src 'self'", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Printf("route %d %s\n", calls.Add(1), r.URL.RequestURI())
				w.Header().Set("Content-Type", "text/html")
				_, _ = io.WriteString(w, page+"admitted")
			})},
			{Path: "/probe.js", CSP: "default-src 'none'", Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/javascript")
				_, _ = io.WriteString(w, admissionFixtureScript)
			})},
		},
	}, nativePagePlatform(), openSink, func(d *Desktop) error {
		return d.startWails(func(options application.Options) *application.App {
			middleware := options.Assets.Middleware
			options.Assets.Middleware = func(next http.Handler) http.Handler {
				serve := middleware(next)
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == admissionPath {
						fmt.Printf("question %d\n", calls.Load())
					}
					if r.URL.RequestURI() == "/route?overtake=1" {
						w = pausedRefusal{ResponseWriter: w, finish: finishRefusal, ctx: r.Context()}
					}
					serve.ServeHTTP(w, r)
				})
			}
			return application.New(options)
		})
	})
	if err != nil {
		return err
	}
	window, err := d.Open("test", "", nil)
	if err != nil {
		return err
	}
	go func() {
		defer d.App().Quit()
		commands := bufio.NewScanner(os.Stdin)
		for commands.Scan() {
			switch commands.Text() {
			case "inspect":
				evalAdmissionFixture(window, `fetch("/observation?" + new URLSearchParams({
					event: "holding " + document.title + " " + location.href
				}));`)
			case "start-frame":
				evalAdmissionFixture(window, "window.startFrame();")
			case "inspect-frame":
				evalAdmissionFixture(window, "window.inspectFrame();")
			case "probe-frame":
				evalAdmissionFixture(window, "window.probeFrameRoute();")
			case "finish-refusal":
				close(finishRefusal)
			case "release":
				(<-report)()
				fmt.Println("released")
			case "fail":
				<-report
				d.reportPagePolicy(window, policyFailed, fmt.Errorf("fixture policy installation failed"))
			case "count":
				fmt.Printf("count %d\n", calls.Load())
			}
		}
	}()
	return d.App().Run()
}

func startAdmissionTest(t *testing.T, path, extra string) (send func(string), read func() string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	exe, err := os.Executable()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe)
	cmd.Env = append(os.Environ(), "SUITE_NATIVE_FIXTURE=admission", "SUITE_ADMISSION_PATH="+path, "SUITE_ADMISSION_CSP="+extra)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = input.Close()
		_ = cmd.Wait()
		cancel()
		if t.Failed() {
			t.Log(stderr.String())
		}
	})
	events := bufio.NewScanner(output)
	return func(command string) {
			t.Helper()
			if _, err := fmt.Fprintln(input, command); err != nil {
				t.Fatal(err)
			}
		}, func() string {
			t.Helper()
			for events.Scan() {
				line := events.Text()
				for _, prefix := range []string{"route ", "page ", "question ", "holding ", "frame ", "released", "refused frame ", "refusal ", "count "} {
					if strings.HasPrefix(line, prefix) {
						return line
					}
				}
			}
			t.Fatalf("admission fixture stopped: %v (context: %v)", events.Err(), ctx.Err())
			return ""
		}
}

func requireAdmissionEvent(t *testing.T, read func() string, expected string) {
	t.Helper()
	if actual := read(); actual != expected {
		t.Fatalf("got %q, want %q", actual, expected)
	}
}

func TestAnUntrustedRolePageWithAFragmentOpensAfterTheInstall(t *testing.T) {
	for _, tc := range []struct{ name, path, held, served, extra string }{
		{"no fragment", "/route", "/route", "/route", ""},
		{"fragment", "/route#section", "/route#section", "/route", ""},
		{"query and fragment", "/route?q=1#section", "/route?q=1#section", "/route?q=1", ""},
		{"empty fragment", "/", "/route#", "/route", ""},
		{"restrictive policy", "/route#section", "/route#section", "/route", "default-src 'none'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			send, read := startAdmissionTest(t, tc.path, tc.extra)
			requireAdmissionEvent(t, read, "question 0")
			send("inspect")
			href := "holding Preparing page " + nativePagePlatform().origin + tc.held
			requireAdmissionEvent(t, read, href)
			send("release")
			got := read()
			if got == "released" {
				got = read()
			}
			if got != "route 1 "+tc.served {
				t.Fatalf("got %q, want one handler call for %s", got, tc.served)
			}
			if got = read(); got == "released" {
				got = read()
			}
			if got != "page "+nativePagePlatform().origin+tc.served+" admitted" {
				t.Fatalf("unexpected route document: %q", got)
			}
			send("count")
			requireAdmissionEvent(t, read, "count 1")
		})
	}
}

func TestAnInstallThatOvertakesTheRefusalRetriesOnce(t *testing.T) {
	const path = "/route?overtake=1"
	send, read := startAdmissionTest(t, path, "")
	requireAdmissionEvent(t, read, "refusal 503")
	send("release")
	requireAdmissionEvent(t, read, "released")
	send("finish-refusal")
	requireAdmissionEvent(t, read, "question 0")
	requireAdmissionEvent(t, read, "route 1 "+path)
	requireAdmissionEvent(t, read, "page "+nativePagePlatform().origin+path+" admitted")
	send("count")
	requireAdmissionEvent(t, read, "count 1")
}

func TestAFrameThatCannotRecoverWaitsForAdmission(t *testing.T) {
	for _, tc := range []struct{ name, sandbox, result, content string }{
		{"no scripts", "allow-same-origin", "release", "admitted"},
		{"opaque origin", "allow-scripts", "release", "opaque"},
		{"already installed", "allow-scripts", "installed", "opaque"},
		{"failed", "allow-same-origin", "fail", ""},
		{"self recovery", "allow-scripts allow-same-origin", "self", "admitted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			send, read := startAdmissionTest(t, "/?frame="+strings.ReplaceAll(tc.sandbox, " ", "%20"), "")
			requireAdmissionEvent(t, read, "frame ready")
			if tc.result == "release" || tc.result == "installed" {
				// The parent must keep the real frame blank. An independent
				// request from its own window proves the route guard is active.
				send("probe-frame")
				requireAdmissionEvent(t, read, "frame probe 503")
			}
			if tc.result == "installed" {
				send("release")
				requireAdmissionEvent(t, read, "released")
			}
			send("start-frame")
			if tc.result != "self" {
				requireAdmissionEvent(t, read, "frame false")
			}
			requireAdmissionEvent(t, read, "question 0")
			switch tc.result {
			case "fail":
				send("fail")
				requireAdmissionEvent(t, read, "refused frame false")
				send("probe-frame")
				requireAdmissionEvent(t, read, "frame probe 403")
				send("count")
				requireAdmissionEvent(t, read, "count 0")
				return
			case "release":
				send("inspect-frame")
				requireAdmissionEvent(t, read, "frame state unaddressed")
			case "self":
				send("inspect-frame")
				requireAdmissionEvent(t, read, "frame state Preparing page")
			}
			if tc.result != "installed" {
				send("release")
			}
			for _, want := range []string{"route 1 /route", "frame loaded " + tc.content} {
				got := read()
				for got == "released" || (tc.result == "self" && got == "page "+nativePagePlatform().origin+"/route admitted") {
					got = read()
				}
				if got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			}
			send("count")
			got := read()
			if tc.result == "self" && got == "page "+nativePagePlatform().origin+"/route admitted" {
				got = read()
			}
			if got != "count 1" {
				t.Fatalf("unexpected final observation: %q", got)
			}
		})
	}
}
