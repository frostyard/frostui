//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestMain(m *testing.M) {
	mode := os.Getenv("SUITE_NATIVE_FIXTURE")
	if mode == "" {
		os.Exit(m.Run())
	}
	if err := runNativeFixture(mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runNativeFixture(mode string) error {
	csd := mode == "maximize"
	if csd {
		observeTitlebarDecision = func(x, y float64, draggable bool, action string) {
			fmt.Printf("DECISION %.0f %.0f %t %s\n", x, y, draggable, action)
		}
	}
	var openedMu sync.Mutex
	var opened []string
	reportOpener := func(event string) {
		openedMu.Lock()
		defer openedMu.Unlock()
		fmt.Printf("%s OPENED %q\n", event, opened)
	}
	observeNavigationRefusal = func(newWindow bool, target string) {
		if newWindow {
			reportOpener("REFUSED NEW " + target)
		} else {
			fmt.Println("REFUSED NAVIGATION " + target)
		}
	}
	origin, hint := os.Getenv("SUITE_NATIVE_CANARY"), os.Getenv("SUITE_NATIVE_HINT")
	frameFixture := csd || mode == "popover"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !frameFixture {
			switch r.URL.Path {
			case "/", "/policy-fixture":
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, `<!doctype html><style>
					body { margin:0 }
					button,a { display:block; box-sizing:border-box; position:absolute; left:20px; width:180px; height:30px }
				</style><main></main><script type="module" src="/probe.js"></script>`)
			case "/probe.js":
				w.Header().Set("Content-Type", "text/javascript")
				fmt.Fprintf(w, "const mode=%q, origin=%q, hintOrigin=%q;\n%s", mode, origin, hint, nativePolicyFixtureJS)
			case "/report":
				event := r.URL.Query().Get("event")
				if strings.HasPrefix(event, "OPEN ") {
					reportOpener(event)
				} else {
					fmt.Println(event)
				}
				w.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Native window fixture</title>
			<style>body {margin:0} header {height:46px; --wails-draggable:drag}
			main {height:180px; --wails-draggable:no-drag}</style>
			<header>Native window fixture</header><main>Content</main>`)
	})
	options := Options{
		ID: "org.example.suitenativeprobe", CSD: csd,
		Assets: application.AssetOptions{Handler: handler},
		Roles:  []Role{{Name: "probe", Title: "Suite Native Probe", Width: 440, Height: 280}},
		SinkObserver: func(r io.Reader) {
			if line, err := bufio.NewReader(r).ReadString('\n'); err == nil {
				fmt.Println("SINK " + strings.TrimSpace(line))
			}
		},
	}
	switch mode {
	case "csp":
		options.Roles[0].Path = "/policy-fixture"
		options.AppRoutes = []AppRoute{{Path: "/policy-fixture", Handler: handler, CSP: appCSP, Untrusted: true}}
	case "sink":
		// This ID exercises Wails' fallback GTK application ID.
		options.ID = "suite-native-probe"
		options.Roles[0].Path = "/policy-fixture"
		options.AppRoutes = []AppRoute{{Path: "/policy-fixture", Handler: handler, CSP: "default-src 'self'; style-src 'unsafe-inline'; connect-src 'self' " + hint + " " + strings.Replace(origin, "http:", "https:", 1)}}
	}
	d, err := New(options)
	if err != nil {
		return err
	}
	d.policy.opener.launch = func(target string) error {
		openedMu.Lock()
		defer openedMu.Unlock()
		opened = append(opened, target)
		return nil
	}
	window, err := d.Open("probe", "", nil)
	if err != nil {
		return err
	}
	if frameFixture {
		var ready sync.Once
		window.OnWindowEvent(events.Linux.WindowLoadFinished, func(*application.WindowEvent) {
			ready.Do(func() { fmt.Println("READY") })
		})
	}
	go func() {
		defer d.app.Quit()
		commands := bufio.NewScanner(os.Stdin)
		for commands.Scan() {
			if commands.Text() == "frame" {
				decorated, titlebar, err := nativeFrame(window)
				if err != nil {
					fmt.Printf("FRAME error: %v\n", err)
				} else {
					fmt.Printf("FRAME decorated=%t titlebar=%t\n", decorated, titlebar)
				}
				continue
			}
			if commands.Text() != "menu" || csd {
				continue
			}
			ctx, cancel := context.WithTimeout(d.lifetime, 8*time.Second)
			answer, err := popupMenu(ctx, window, []menuEntry{{id: "picked", label: "Pick this"}}, 30, 65,
				func() { fmt.Println("MENU READY") })
			cancel()
			fmt.Printf("CHOICE %q %v\n", answer, err)
		}
	}()
	return d.App().Run()
}

const nativePolicyFixtureJS = `
import { Browser } from "/wails/runtime.js";
const report = (event) => fetch("/report?event=" + encodeURIComponent(event));
function control(tag, label, top) {
	const node = document.createElement(tag);
	node.textContent = label;
	node.style.top = top + "px";
	document.querySelector("main").append(node);
	return node;
}
function button(label, top, action) {
	control("button", label, top).addEventListener("click", action);
}
function link(target, top) {
	const node = control("a", "Open link", top);
	node.href = target;
	node.target = "_blank";
	return node;
}
async function open(url) {
	let result = "resolved";
	try { await Browser.OpenURL(url); } catch { result = "rejected"; }
	await report("OPEN " + result + " " + url);
}
if (mode === "navigate") {
	button("Try navigation", 60, () => { location.href = origin + "/off-origin"; });
	button("Same page", 100, () => report("STILL HERE"));
}
if (mode === "csp") {
	document.addEventListener("securitypolicyviolation", (e) => report("BLOCKED " + e.blockedURI));
	const script = document.createElement("script");
	script.textContent = "globalThis.inlineRan = true";
	document.head.append(script);
	if (globalThis.inlineRan) await report("INLINE_RAN");
	const image = new Image();
	image.src = origin + "/forbidden.png";
	document.body.append(image);
}
if (mode === "browser") {
	await open("https://example.invalid/no-press");
	button("Try blocked scheme", 60, async () => {
		await open("suite-fixture:blocked");
		await open("https://example.invalid/after-denial");
	});
	button("Try allowed scheme twice", 100, async () => {
		await open("https://example.invalid/allowed");
		await open("https://example.invalid/repeated");
	});
}
if (mode === "new-window") {
	link("suite-fixture:blocked", 60);
	link("https://example.invalid/allowed", 100);
	button("Same page", 140, () => report("STILL HERE"));
}
if (mode === "sink") {
	const node = link(origin.replace("http:", "https:") + "/pressed", 60);
	node.addEventListener("click", (event) => report("LINK PRESSED " + event.isTrusted + " " + node.href));
}
await report("READY");
if (mode === "sink") {
	const hint = document.createElement("link");
	hint.rel = "preconnect";
	hint.href = hintOrigin;
	document.head.append(hint);
}
`
