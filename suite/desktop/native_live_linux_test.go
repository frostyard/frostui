//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestMain(m *testing.M) {
	if os.Getenv("SUITE_NATIVE_FIXTURE") != "" {
		if err := runNativeFixture(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func runNativeFixture() error {
	mode := os.Getenv("SUITE_NATIVE_FIXTURE")
	origin := os.Getenv("SUITE_NATIVE_CANARY")
	var d *Desktop
	var window application.Window
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/sink-fixture", "/csp-fixture":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><style>
				body { margin:0 }
				header { width:100%; height:46px; --wails-draggable:drag }
				button,a { display:block; box-sizing:border-box; position:absolute; left:20px; width:180px; height:30px }
			</style><header></header><main></main><script type="module" src="/probe.js"></script>`)
		case "/probe.js":
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprintf(w, "const mode=%q, origin=%q;\n%s", mode, origin, nativeFixtureJS)
		case "/report":
			event := r.URL.Query().Get("event")
			fmt.Println(event)
			if mode == "popover" && event == "SHOW MENU" {
				go func() {
					ctx, cancel := context.WithTimeout(d.lifetime, 10*time.Second)
					defer cancel()
					answer, err := popupMenu(ctx, window, []menuEntry{{id: "picked", label: "Pick this"}}, 30, 65, func() { fmt.Println("MENU READY") })
					fmt.Printf("CHOICE %q %v\n", answer, err)
				}()
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})
	options := Options{
		ID: "org.example.suitenativeprobe", CSD: mode == "maximize",
		Assets: application.AssetOptions{Handler: handler},
		Roles:  []Role{{Name: "probe", Title: "Suite Native Probe", Width: 440, Height: 280}},
		SinkObserver: func(r io.Reader) {
			line, _ := bufio.NewReader(r).ReadString('\n')
			fmt.Println("SINK " + strings.TrimSpace(line))
		},
	}
	if mode == "csp" {
		options.Roles[0].Path = "/csp-fixture"
		options.AppRoutes = []AppRoute{{Path: "/csp-fixture", Handler: handler, CSP: appCSP, Untrusted: true}}
	}
	if mode == "sink" {
		// Wails uses its fallback GTK application ID for this value.
		options.ID = "suite-native-probe"
		options.Roles[0].Path = "/sink-fixture"
		options.AppRoutes = []AppRoute{{Path: "/sink-fixture", Handler: handler, CSP: "default-src 'self'; style-src 'unsafe-inline'; connect-src 'self' " + origin + " " + strings.Replace(origin, "http:", "https:", 1)}}
	}
	var err error
	d, err = New(options)
	if err != nil {
		return err
	}
	d.app.Logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	window, err = d.Open("probe", "", nil)
	if err != nil {
		return err
	}
	return d.App().Run()
}

const nativeFixtureJS = `
import { Browser } from "/wails/runtime.js";
const report = (event) => fetch("/report?event=" + encodeURIComponent(event));
function button(label, top, action) {
	const node = document.createElement("button");
	node.textContent = label;
	node.style.top = top + "px";
	node.addEventListener("click", action);
	document.querySelector("main").append(node);
}
async function open(url) {
	let result = "resolved";
	try { await Browser.OpenURL(url); } catch { result = "rejected"; }
	await report("OPEN " + result + " " + url);
}
if (mode === "popover") button("Open menu", 60, () => report("SHOW MENU"));
if (mode === "navigate") {
	button("Try navigation", 60, () => { location.href = origin + "/off-origin"; });
	button("Same page", 100, () => report("STILL HERE"));
}
if (mode === "csp") {
	document.addEventListener("securitypolicyviolation", (e) => report("BLOCKED " + e.blockedURI));
	const script = document.createElement("script");
	script.textContent = "fetch('/report?event=INLINE_RAN')";
	document.head.append(script);
	const image = new Image();
	image.src = origin + "/forbidden.png";
	document.body.append(image);
}
if (mode === "sink") {
	const hint = document.createElement("link");
	hint.rel = "preconnect";
	hint.href = origin.replace("http:", "https:");
	document.head.append(hint);
	const link = document.createElement("a");
	link.href = origin + "/pressed";
	link.target = "_blank";
	link.textContent = "Press";
	link.style.top = "60px";
	link.addEventListener("click", async () => {
		await report("LINK PRESSED");
		try { await fetch(origin + "/control", {mode:"no-cors"}); } catch {}
		await report("CONTROL FINISHED");
	});
	document.body.append(link);
}
if (mode === "browser") {
	await open("https://example.invalid/no-press");
	button("Try blocked scheme", 60, () => open("suite-fixture:blocked"));
	button("Try allowed scheme", 100, () => open("https://example.invalid/allowed"));
}
await report("READY");
`
