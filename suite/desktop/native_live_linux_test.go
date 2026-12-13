//go:build integration && linux && cgo && !gtk3 && !server

package desktop

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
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
	switch mode {
	case "admission":
		return runAdmissionFixture()
	case "drop-receiver":
		return runDropReceiver()
	case "drop-source":
		runRemoteDropSource()
		return nil
	}
	if mode == "startup" {
		return checkNativeStartup()
	}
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
	observeNavigationRefusal = func(id uint, newWindow bool, target string) {
		if newWindow {
			reportOpener("REFUSED NEW " + target)
		} else {
			fmt.Printf("REFUSED NAVIGATION %d %s\n", id, target)
		}
	}
	observeProxyLifecycle = func(id uint, installed bool) {
		event := "FIRST LOAD"
		if installed {
			event = "PROXY INSTALLED"
		}
		fmt.Printf("VIEW %d %s\n", id, event)
	}
	origin, hint := os.Getenv("SUITE_NATIVE_CANARY"), os.Getenv("SUITE_NATIVE_HINT")
	frameFixture := csd || mode == "popover"
	if mode == "desktop" || mode == "popover" {
		x, xErr := strconv.Atoi(os.Getenv("SUITE_NATIVE_MENU_X"))
		y, yErr := strconv.Atoi(os.Getenv("SUITE_NATIVE_MENU_Y"))
		if xErr != nil || yErr != nil {
			return fmt.Errorf("native fixture requires integer SUITE_NATIVE_MENU_X and SUITE_NATIVE_MENU_Y: x=%v, y=%v", xErr, yErr)
		}
		observePopupOpened = fixturePopupObserver(x, y)
	}
	var sinkMu sync.Mutex
	var sinkRequests []string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !frameFixture {
			switch r.URL.Path {
			case "/", "/policy-fixture", "/probe", "/second":
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, `<!doctype html><style>body{margin:0}button,a{display:block;box-sizing:border-box;position:absolute;left:20px;width:180px;height:30px}</style><main></main>`)
				if r.URL.Path == "/probe" || r.URL.Path == "/second" {
					fmt.Fprintf(w, `<img hidden src="%s/first%s.png">`, origin, r.URL.Path)
				}
				fmt.Fprint(w, `<script type="module" src="/probe.js"></script>`)
			case "/probe.js":
				w.Header().Set("Content-Type", "text/javascript")
				fmt.Fprintf(w, "const mode=%q, origin=%q, hintOrigin=%q;\n%s", mode, origin, hint, nativePolicyFixtureJS)
			case "/report":
				event := r.URL.Query().Get("event")
				if strings.HasPrefix(event, "OPEN ") {
					reportOpener(event)
				} else if mode == "navigate" || mode == "two-views" {
					sinkMu.Lock()
					fmt.Printf("%s SINKS %q\n", event, sinkRequests)
					sinkMu.Unlock()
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
				line = strings.TrimSpace(line)
				sinkMu.Lock()
				sinkRequests = append(sinkRequests, line)
				fmt.Println("SINK " + line)
				sinkMu.Unlock()
			}
		},
	}
	switch mode {
	case "navigate", "two-views":
		options.Roles[0].Path = "/probe"
		if mode == "two-views" {
			options.Roles = append(options.Roles, Role{Name: "second", Title: "Suite Second Native Probe", Path: "/second", Width: 440, Height: 280})
		}
		csp := strings.NewReplacer("img-src 'self'", "img-src 'self' "+origin, "connect-src 'self'", "connect-src 'self' "+origin).Replace(appCSP)
		for _, role := range options.Roles {
			options.AppRoutes = append(options.AppRoutes, AppRoute{Path: role.Path, Handler: handler, CSP: csp})
		}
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
	fmt.Println("ROLE probe", window.ID())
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
			if commands.Text() == "second" && mode == "two-views" {
				second, err := d.Open("second", "", nil)
				if err != nil {
					fmt.Printf("FIXTURE ERROR opening second view: %v\n", err)
				} else {
					fmt.Println("ROLE second", second.ID())
				}
				continue
			}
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
			answer, err := popupMenu(ctx, window, []menuEntry{
				{id: "first", label: "Pick first"},
				{id: "second", label: "Pick second"},
				{id: "third", label: "Pick third"},
			}, 30, 65)
			cancel()
			fmt.Printf("CHOICE %q %v\n", answer, err)
		}
	}()
	return d.App().Run()
}

func checkNativeStartup() error {
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		return err
	}
	d, err := New(Options{ID: "org.example.suitestartup", Name: "Startup", Tray: TrayCallbacks{Icon: icon.Bytes()}})
	if err != nil {
		return err
	}
	defer d.sink.close()
	var launcherWired bool
	for _, registered := range d.App().Config().Services {
		if service, ok := registered.Instance().(*pageDesktop); ok {
			launcherWired = service.launch != nil &&
				reflect.ValueOf(service.launch).Pointer() == reflect.ValueOf(launchDesktopEntry).Pointer()
		}
	}
	if !launcherWired {
		return errors.New("startup did not wire the Desktop service to the native GIO launcher")
	}
	if d.quit == nil || reflect.ValueOf(d.quit).Pointer() != reflect.ValueOf(d.App().Quit).Pointer() {
		return errors.New("startup did not wire the Wails quit callback")
	}
	if d.notify == nil {
		return errors.New("startup did not wire the native notification sender")
	}
	if d.trayHosted == nil {
		return errors.New("startup did not wire the native tray host probe")
	}
	tray, ok := d.tray.(*application.SystemTray)
	if !ok || tray.Label() != "Startup" {
		return errors.New("startup did not create and refresh the Wails tray")
	}
	// Before App.Run, Wails has stored these settings but has not exported
	// a tray on the bus. Inspect them without starting a real tray service.
	value := reflect.ValueOf(tray).Elem()
	if stored := value.FieldByName("icon"); !stored.IsValid() || !bytes.Equal(stored.Bytes(), icon.Bytes()) {
		return errors.New("startup did not set the Wails tray icon")
	}
	if click := value.FieldByName("clickHandler"); !click.IsValid() || click.Pointer() != reflect.ValueOf(d.trayClicked).Pointer() {
		return errors.New("startup did not wire the Wails tray click callback")
	}
	return checkNativePortalStartup(d)
}

func checkNativePortalStartup(d *Desktop) error {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer func() { _ = bus.Close() }()
	if reply, err := bus.RequestName(sessionPortal, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("private fixture could not own the portal name: %v (%d)", err, reply)
	}
	var session atomic.Pointer[dbus.ObjectPath]
	var acknowledged atomic.Bool
	if err := bus.ExportMethodTable(map[string]any{"Get": func(iface, property string) (dbus.Variant, *dbus.Error) {
		if iface != portalInhibit || property != "version" {
			return dbus.Variant{}, dbus.MakeFailedError(errors.New("unexpected portal property"))
		}
		return dbus.MakeVariant(uint32(3)), nil
	}}, portalDesktop, busDaemon+".Properties"); err != nil {
		return err
	}
	if err := bus.ExportMethodTable(map[string]any{
		"CreateMonitor": func(sender dbus.Sender, _ string, options map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
			token, _ := options["handle_token"].Value().(string)
			sessionToken, _ := options["session_handle_token"].Value().(string)
			if !strings.HasPrefix(token, "frostui_") || sessionToken != token {
				return "/", dbus.MakeFailedError(errors.New("unexpected monitor tokens"))
			}
			client := strings.ReplaceAll(strings.TrimPrefix(string(sender), ":"), ".", "_")
			request := dbus.ObjectPath(portalDesktop + "/request/" + client + "/" + token)
			path := dbus.ObjectPath(portalDesktop + "/session/" + client + "/" + sessionToken)
			session.Store(&path)
			if err := bus.Emit(request, portalRequest+".Response", uint32(0),
				map[string]dbus.Variant{"session_handle": dbus.MakeVariant(string(path))}); err != nil {
				return "/", dbus.MakeFailedError(err)
			}
			if err := bus.Emit(portalDesktop, portalInhibit+".StateChanged", path,
				map[string]dbus.Variant{"session-state": dbus.MakeVariant(sessionQueryEnd)}); err != nil {
				return "/", dbus.MakeFailedError(err)
			}
			return request, nil
		},
		"QueryEndResponse": func(path dbus.ObjectPath) *dbus.Error {
			if expected := session.Load(); expected == nil || path != *expected {
				return dbus.MakeFailedError(errors.New("unexpected Query End session"))
			}
			acknowledged.Store(true)
			d.App().Quit()
			return nil
		},
	}, portalDesktop, portalInhibit); err != nil {
		return err
	}
	defer time.AfterFunc(4*time.Second, d.App().Quit).Stop()
	if err := d.App().Run(); err != nil {
		return err
	}
	if !acknowledged.Load() {
		return errors.New("native startup did not register and answer Query End on the private portal")
	}
	fmt.Println("NATIVE SESSION MONITOR ACKNOWLEDGED")
	fmt.Println("NATIVE STARTUP WIRED")
	return nil
}

const nativePolicyFixtureJS = `
import { Browser, Call } from "/wails/runtime.js";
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
async function open(url, input = "") {
	let result = "resolved";
	try { await Browser.OpenURL(url); } catch { result = "rejected"; }
	await report("OPEN " + result + " " + input + url);
}
if (["navigate", "two-views"].includes(mode)) {
	const page = location.pathname.slice(1);
	let count = 0;
	button("Try navigation", 60, () => { location.href = origin + "/off-origin-" + page; });
	button("Check same document", 100, async () => {
		const marker = page + "-" + ++count;
		await fetch(origin + "/sink-" + marker, { mode: "no-cors" }).catch(() => {});
		await report("SETTLED " + marker);
	});
	await document.querySelector("img").decode().catch(() => {});
	await report("READY " + page);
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
	link("https://example.invalid/keyboard", 20).focus();
	await report("FOCUSED " + document.activeElement.href);
	link("suite-fixture:blocked", 60);
	link("https://example.invalid/allowed", 100);
	button("Same page", 140, () => report("STILL HERE"));
}
if (mode === "drag") {
	const area = control("button", "Dispatch on pointer release", 60);
	area.style.userSelect = "none";
	let x;
	area.addEventListener("pointerdown", (event) => {
		x = event.clientX;
		area.setPointerCapture(event.pointerId);
	});
	area.addEventListener("pointerup", (event) => {
		const delta = Math.abs(event.clientX - x);
		const target = delta >= 40 ? "drag" : "click";
		void open("https://example.invalid/" + target, "pointer=" + event.isTrusted + ":" + delta + " ");
	});
}
if (mode === "sink") {
	const node = link(origin.replace("http:", "https:") + "/pressed", 60);
	node.addEventListener("click", (event) => report("LINK PRESSED " + event.isTrusted + " " + node.href));
}
if (mode === "desktop") {
	const call = (name, ...args) => Call.ByName("github.com/frostyard/frostui/suite/desktop.pageDesktop." + name, ...args);
	const check = (name, label, top, request) => button(label, top, async () => {
		try {
			await report(name + " " + JSON.stringify(await call(name, request)));
		} catch (error) {
			await report(name + " ERROR " + error);
		}
	});
	check("PopupMenu", "Open native menu", 20, { x: 30, y: 65, items: [
		{ id: "first", label: "Pick first" }, { id: "second", label: "Pick second" },
		{ id: "third", label: "Pick third" },
	] });
	check("Ask", "Open native question", 140, { title: "Native question" });
	window.addEventListener("frostui:chrome-change", async () => {
		if ((await call("Chrome")).maximized) await report("CHROME maximized");
	});
	button("Maximize", 200, () => call("Window", { kind: "toggleMaximize" }));
}
if (!["navigate", "two-views"].includes(mode)) await report("READY");
if (mode === "sink") {
	const hint = document.createElement("link");
	hint.rel = "preconnect";
	hint.href = hintOrigin;
	document.head.append(hint);
}
`
