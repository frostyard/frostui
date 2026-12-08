//go:build integration && linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type nativeProbe struct {
	ctx    context.Context
	input  io.Writer
	events *bufio.Scanner
	window string
	pid    string
	canary *net.TCPListener
}

const (
	menuX     = "65"
	menuY     = "120"
	menuReady = "MENU READY HIT Pick second"
)

func newNativeProbe(t *testing.T, mode, action string) *nativeProbe {
	t.Helper()
	binary := os.Getenv("SUITE_NATIVE_FIXTURE_BIN")
	if binary == "" {
		t.Fatal("SUITE_NATIVE_FIXTURE_BIN is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Env = append(os.Environ(), "SUITE_NATIVE_FIXTURE="+mode)
	if mode == "popover" || mode == "desktop" {
		cmd.Env = append(cmd.Env, "SUITE_NATIVE_MENU_X="+menuX, "SUITE_NATIVE_MENU_Y="+menuY)
	}
	var canary *net.TCPListener
	if mode != "popover" && mode != "maximize" && mode != "desktop" {
		canary = localCanary(t)
		// Native test observers are inert, and the fixture cannot find a real opener.
		cmd.Env = append(cmd.Env, "SUITE_NATIVE_CANARY=http://"+canary.Addr().String(), "PATH="+t.TempDir())
	}
	if action != "" {
		config := t.TempDir()
		gtk := filepath.Join(config, "gtk-4.0")
		if err := os.Mkdir(gtk, 0o700); err != nil {
			t.Fatal(err)
		}
		settings := "[Settings]\ngtk-double-click-distance=5\ngtk-titlebar-double-click=" + action + "\n"
		if err := os.WriteFile(filepath.Join(gtk, "settings.ini"), []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd.Env = append(cmd.Env, "XDG_CONFIG_HOME="+config)
	}
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = input.Close()
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(diagnostics.String())
		}
	})
	p := &nativeProbe{ctx: ctx, input: input, events: bufio.NewScanner(output), pid: strconv.Itoa(cmd.Process.Pid), canary: canary}
	if canary != nil {
		return p
	}
	p.show(t)
	if mode == "desktop" {
		return p
	}
	if _, err := fmt.Fprintln(p.input, "frame"); err != nil {
		t.Fatal(err)
	}
	if mode == "popover" {
		p.expect(t, "FRAME decorated=true titlebar=false", "FRAME decorated=false titlebar=false")
	} else {
		p.expect(t, "FRAME decorated=true titlebar=true")
	}
	return p
}

func (p *nativeProbe) show(t *testing.T) {
	t.Helper()
	p.expect(t, "READY")
	p.window = p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--pid", p.pid)
	p.command(t, "xdotool", "windowactivate", "--sync", p.window)
}

func (p *nativeProbe) expect(t *testing.T, want ...string) {
	t.Helper()
	event, err := p.readExpected(want...)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(event)
}

func (p *nativeProbe) readExpected(want ...string) (string, error) {
	for p.events.Scan() {
		event := p.events.Text()
		if slices.Contains(want, event) {
			return event, nil
		}
		switch kind, _, _ := strings.Cut(event, " "); kind {
		case "CHOICE", "DECISION", "FRAME", "MENU", "Ask", "PopupMenu":
			return "", fmt.Errorf("wanted %s, fixture reported %s", strings.Join(want, " or "), event)
		}
	}
	return "", fmt.Errorf("fixture stopped while waiting for %s (scan error: %v, context: %v)", strings.Join(want, " or "), p.events.Err(), p.ctx.Err())
}

func TestDesktopProbeRejectsWrongReply(t *testing.T) {
	for _, pair := range [][2]string{
		{`Ask "cancel"`, `Ask "affirm"`},
		{`PopupMenu null`, `PopupMenu "second"`},
		{"MENU READY", menuReady},
		{"MENU READY HIT Pick first", menuReady},
	} {
		p := &nativeProbe{ctx: t.Context(), events: bufio.NewScanner(strings.NewReader(strings.Join(pair[:], "\n")))}
		if got, err := p.readExpected(pair[1]); err == nil || !strings.Contains(err.Error(), "wanted "+pair[1]+", fixture reported "+pair[0]) {
			t.Fatalf("wrong reply was not rejected immediately: %q, %v", got, err)
		}
	}
}

func (p *nativeProbe) expectEvent(t *testing.T, description string, match func(string) bool) string {
	t.Helper()
	for p.events.Scan() {
		if event := p.events.Text(); match(event) {
			t.Log(event)
			return event
		}
	}
	t.Fatalf("fixture stopped while waiting for %s (scan error: %v, context: %v)", description, p.events.Err(), p.ctx.Err())
	return ""
}

func (p *nativeProbe) command(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(p.ctx, name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (p *nativeProbe) openMenu(t *testing.T) {
	t.Helper()
	if _, err := fmt.Fprintln(p.input, "menu"); err != nil {
		t.Fatal(err)
	}
	p.expect(t, menuReady)
}

func TestDesktopStartupWiresNativeServices(t *testing.T) {
	binary := os.Getenv("SUITE_NATIVE_FIXTURE_BIN")
	if binary == "" {
		t.Fatal("SUITE_NATIVE_FIXTURE_BIN is required")
	}
	cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", binary)
	cmd.Env = append(os.Environ(), "SUITE_NATIVE_FIXTURE=startup")
	if output, err := cmd.CombinedOutput(); err != nil || !bytes.Contains(output, []byte("NATIVE STARTUP WIRED")) ||
		!bytes.Contains(output, []byte("NATIVE SESSION MONITOR ACKNOWLEDGED")) {
		t.Fatalf("native startup fixture: %v\n%s", err, output)
	}
}

func TestNativePopoverReturnsChoice(t *testing.T) {
	p := newNativeProbe(t, "popover", "")
	p.openMenu(t)
	p.click(t, menuX, menuY, "1")
	p.expect(t, `CHOICE "second" <nil>`)
	p.openMenu(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "280", "120", "click", "1")
	p.expect(t, `CHOICE "" <nil>`)
}

func TestDesktopServiceReachesPage(t *testing.T) {
	p := newNativeProbe(t, "desktop", "")
	p.click(t, "70", "35", "1")
	p.expect(t, menuReady)
	p.click(t, menuX, menuY, "1")
	p.expect(t, `PopupMenu "second"`)
	for _, key := range []string{"Return", "Escape", ""} {
		p.click(t, "70", "155", "1")
		dialog := p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--name", "^Native question$")
		p.command(t, "xdotool", "windowactivate", "--sync", dialog)
		if key != "" {
			p.command(t, "xdotool", "key", key)
			p.expect(t, `Ask "cancel"`)
		} else {
			dimensions := p.command(t, "xdotool", "getwindowgeometry", "--shell", dialog)
			_, size, _ := strings.Cut(dimensions, "WIDTH=")
			var width, height int
			_, err := fmt.Sscanf(size, "%d\nHEIGHT=%d", &width, &height)
			if err != nil || width <= 120 || height <= 26 {
				t.Fatalf("cannot locate the affirmative button: %s (%v)", dimensions, err)
			}
			p.command(t, "xdotool", "mousemove", "--window", dialog, strconv.Itoa(width-120), strconv.Itoa(height-26), "click", "1")
			p.expect(t, `Ask "affirm"`)
		}
	}
	p.click(t, "70", "215", "1")
	p.expect(t, "CHROME maximized")
}

func TestGalleryWizardRefusesCloseWhileRunning(t *testing.T) {
	dir := os.Getenv("SUITE_NATIVE_GALLERY_DIR")
	if dir == "" {
		t.Fatal("SUITE_NATIVE_GALLERY_DIR is required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "gallery"),
		"-probe", "wizard-close", "-dist", filepath.Join(dir, "dist"), "-events", "/proc/self/fd/1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(stderr.String())
		}
	}()
	p := &nativeProbe{ctx: ctx, events: bufio.NewScanner(out), pid: strconv.Itoa(cmd.Process.Pid)}
	next := func(prefix string) string {
		t.Helper()
		for p.events.Scan() {
			line := p.events.Text()
			if strings.HasPrefix(line, "invalid") || strings.HasPrefix(line, "violation") {
				t.Fatal(line)
			}
			if strings.Contains(line, prefix) {
				return line
			}
		}
		t.Fatalf("wizard stopped waiting for %q: %v, %v", prefix, p.events.Err(), ctx.Err())
		return ""
	}
	coords := strings.Fields(next("wizard-close-ready "))
	if len(coords) != 3 {
		t.Fatalf("wizard close target coordinates: %v", coords)
	}
	p.window = p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--pid", p.pid)
	p.command(t, "xdotool", "windowactivate", "--sync", p.window)
	p.click(t, coords[1], coords[2], "1")
	if line := next(`msg="desktop close refused"`); !strings.Contains(line, `role=wizard reason="Applying device settings."`) {
		t.Fatalf("Go did not record the wizard refusal reason: %s", line)
	}
	p.command(t, "xdotool", "key", "F8")
	if line := next("wizard-reason "); line != "wizard-reason Applying device settings." {
		t.Fatalf("wizard did not show the refusal reason: %q", line)
	}
}

const (
	maxVert = "_NET_WM_STATE_MAXIMIZED_VERT"
	maxHorz = "_NET_WM_STATE_MAXIMIZED_HORZ"
	hidden  = "_NET_WM_STATE_HIDDEN"
)

func (p *nativeProbe) click(t *testing.T, x, y, count string) {
	t.Helper()
	p.command(t, "xdotool", "mousemove", "--window", p.window, x, y, "click", "--repeat", count, "--delay", "40", "1")
}

func (p *nativeProbe) waitForState(t *testing.T, atoms ...string) string {
	t.Helper()
	ticks := time.NewTicker(20 * time.Millisecond)
	defer ticks.Stop()
	var state string
	for {
		current, err := exec.CommandContext(p.ctx, "xprop", "-id", p.window, "_NET_WM_STATE").Output()
		if err == nil {
			state = strings.TrimSpace(string(current))
		} else if p.ctx.Err() == nil {
			t.Fatalf("read X11 window state: %v", err)
		}
		present := true
		for _, atom := range atoms {
			present = present && strings.Contains(state, atom)
		}
		if present {
			t.Log(state)
			return state
		}
		select {
		case <-ticks.C:
		case <-p.ctx.Done():
			t.Fatalf("did not observe window state %v; last X11 state: %s", atoms, state)
		}
	}
}

func TestDoubleClickMaximizes(t *testing.T) {
	p := newNativeProbe(t, "maximize", "toggle-maximize")
	state := p.command(t, "xprop", "-id", p.window, "_NET_WM_STATE")
	if strings.Contains(state, maxVert) || strings.Contains(state, maxHorz) {
		t.Fatalf("window started maximized: %s", state)
	}
	// If a single press acts, its decision precedes the distant double-click.
	p.click(t, "40", "20", "1")
	p.click(t, "130", "20", "2")
	p.expect(t, "DECISION 130 20 true toggle-maximize")
	maximized := p.waitForState(t, maxVert, maxHorz)

	p.click(t, "130", "120", "2")
	p.expect(t, "DECISION 130 120 false none")
	if state := p.command(t, "xprop", "-id", p.window, "_NET_WM_STATE"); state != maximized {
		t.Fatalf("non-draggable double-click changed window state from %s to %s", maximized, state)
	}
}

func TestDoubleClickHonorsGTKSetting(t *testing.T) {
	p := newNativeProbe(t, "maximize", "minimize")
	if state := p.command(t, "xprop", "-id", p.window, "_NET_WM_STATE"); strings.Contains(state, hidden) {
		t.Fatalf("window started hidden: %s", state)
	}
	p.click(t, "130", "20", "2")
	p.expect(t, "DECISION 130 20 true minimize")
	p.waitForState(t, hidden)
}

func TestNavigationPolicyHookRefuses(t *testing.T) {
	p := newNativeProbe(t, "navigate", "")
	id := p.awaitRoleView(t, "probe", "^Suite Native Probe$")
	p.checkNavigation(t, "probe", id)
}

func TestProxyInstalledBeforeFirstLoad(t *testing.T) {
	p := newNativeProbe(t, "navigate", "")
	p.awaitRoleView(t, "probe", "^Suite Native Probe$")
}

func TestPagePolicyAppliesToBothRoleViews(t *testing.T) {
	p := newNativeProbe(t, "two-views", "")
	first := p.awaitRoleView(t, "probe", "^Suite Native Probe$")
	firstWindow := p.window
	p.checkNavigation(t, "probe", first)
	if _, err := fmt.Fprintln(p.input, "second"); err != nil {
		t.Fatal(err)
	}
	second := p.awaitRoleView(t, "second", "^Suite Second Native Probe$")
	if second == first || p.window == firstWindow {
		t.Fatalf("second role reused the first view: first ID/window %s/%s; second %s/%s", first, firstWindow, second, p.window)
	}
	p.checkNavigation(t, "second", second)
}

func (p *nativeProbe) awaitRoleView(t *testing.T, role, title string) string {
	t.Helper()
	var id, ready string
	var got []string
	p.expectEvent(t, role+" role ID and READY", func(event string) bool {
		switch {
		case strings.HasPrefix(event, "ROLE "+role+" "):
			id = strings.TrimPrefix(event, "ROLE "+role+" ")
		case strings.HasPrefix(event, "READY "+role+" SINKS "):
			ready = event
		case strings.HasPrefix(event, "VIEW "):
			got = append(got, event)
		case strings.HasPrefix(event, "FIXTURE ERROR "):
			t.Fatal(event)
		}
		return ready != "" && id != ""
	})
	noCanaryConnection(t, p.canary)
	if !strings.Contains(ready, strconv.Quote("GET http://"+p.canary.Addr().String()+"/first/"+role+".png HTTP/1.1")) {
		t.Fatalf("first document's image missed the sink: %s", ready)
	}
	if want := []string{"VIEW " + id + " PROXY INSTALLED", "VIEW " + id + " FIRST LOAD"}; !slices.Equal(got, want) {
		t.Fatalf("role %s view %s lifecycle: got %q, want %q", role, id, got, want)
	}
	t.Log(got)
	p.window = p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--pid", p.pid, "--name", "--all", title)
	p.command(t, "xdotool", "windowactivate", "--sync", p.window)
	return id
}

func (p *nativeProbe) checkNavigation(t *testing.T, role, id string) {
	t.Helper()
	origin := "http://" + p.canary.Addr().String()
	target := origin + "/off-origin-" + role
	p.click(t, "70", "73", "1")
	p.expect(t, "REFUSED NAVIGATION "+id+" "+target)
	// Each marker comes from the same document after its own sink request settles.
	for _, step := range []string{"-1", "-2"} {
		marker := role + step
		p.click(t, "70", "110", "1")
		prefix := "SETTLED " + marker + " SINKS "
		event := p.expectEvent(t, prefix, func(event string) bool { return strings.HasPrefix(event, prefix) })
		if !strings.Contains(event, strconv.Quote("GET "+origin+"/sink-"+marker+" HTTP/1.1")) || strings.Contains(event, target) {
			t.Fatalf("role %s must reach the sink for its barrier, not the refused navigation: %s", role, event)
		}
		noCanaryConnection(t, p.canary)
	}
}

func TestCSPIsEnforced(t *testing.T) {
	p := newNativeProbe(t, "csp", "")
	var inline, remote, ready bool
	for p.events.Scan() {
		event := p.events.Text()
		switch {
		case event == "INLINE_RAN":
			t.Fatal("inline script ran")
		case event == "BLOCKED inline":
			inline = true
			t.Log(event)
		case strings.HasPrefix(event, "BLOCKED http://"+p.canary.Addr().String()):
			remote = true
			t.Log(event)
		case event == "READY":
			ready = true
		}
		if inline && remote && ready {
			noCanaryConnection(t, p.canary)
			return
		}
	}
	t.Fatalf("missing CSP evidence: inline=%t remote=%t ready=%t (scan error: %v)", inline, remote, ready, p.events.Err())
}

func TestAWebViewHasNoRouteOut(t *testing.T) {
	hint := localCanary(t)
	t.Setenv("SUITE_NATIVE_HINT", "https://"+hint.Addr().String())
	p := newNativeProbe(t, "sink", "")
	p.show(t)
	p.expect(t, "SINK CONNECT "+hint.Addr().String()+" HTTP/1.1")
	p.click(t, "70", "73", "1")
	press := "LINK PRESSED true https://" + p.canary.Addr().String() + "/pressed"
	connect := "SINK CONNECT " + p.canary.Addr().String() + " HTTP/1.1"
	found := map[string]bool{}
	for p.events.Scan() {
		event := p.events.Text()
		if event == press || event == connect {
			found[event] = true
			t.Log(event)
		}
		if found[press] && found[connect] {
			noCanaryConnection(t, hint)
			noCanaryConnection(t, p.canary)
			return
		}
	}
	t.Fatalf("missing trusted link press or matching sink request: %v (scan error: %v)", found, p.events.Err())
}

func TestBrowserDispatchFollowsOpenerPolicy(t *testing.T) {
	p := newNativeProbe(t, "browser", "")
	p.expectOpener(t, "OPEN resolved https://example.invalid/no-press", `[]`)
	p.show(t)
	p.click(t, "70", "73", "1")
	p.expectOpener(t, "OPEN rejected suite-fixture:blocked", `[]`)
	p.expectOpener(t, "OPEN resolved https://example.invalid/after-denial", `[]`)
	p.click(t, "70", "115", "1")
	p.expectOpener(t, "OPEN resolved https://example.invalid/allowed", `["https://example.invalid/allowed"]`)
	p.expectOpener(t, "OPEN resolved https://example.invalid/repeated", `["https://example.invalid/allowed"]`)
}

func TestNativeNewWindowFollowsOpenerPolicy(t *testing.T) {
	p := newNativeProbe(t, "new-window", "")
	p.expect(t, "FOCUSED https://example.invalid/keyboard")
	p.show(t)
	before := p.command(t, "xdotool", "search", "--pid", p.pid)
	p.command(t, "xdotool", "key", "Return")
	p.expectOpener(t, "REFUSED NEW https://example.invalid/keyboard", `[]`)
	p.assertUnchangedWindows(t, before)
	p.click(t, "70", "73", "1")
	p.expectOpener(t, "REFUSED NEW suite-fixture:blocked", `[]`)
	p.assertUnchangedWindows(t, before)
	p.click(t, "70", "115", "1")
	p.expectOpener(t, "REFUSED NEW https://example.invalid/allowed", `["https://example.invalid/allowed"]`)
	p.click(t, "70", "155", "1")
	p.expect(t, "STILL HERE")
	p.assertUnchangedWindows(t, before)
}

func (p *nativeProbe) assertUnchangedWindows(t *testing.T, before string) {
	t.Helper()
	if windows := p.command(t, "xdotool", "search", "--pid", p.pid); windows != before {
		t.Fatalf("new-window request changed the app's X11 windows: %q, want %q", windows, before)
	}
}

func TestDragReleaseDoesNotAuthorizeBrowserDispatch(t *testing.T) {
	p := newNativeProbe(t, "drag", "toggle-maximize")
	p.show(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "60", "73", "mousedown", "1",
		"mousemove", "--window", p.window, "140", "73", "mouseup", "1")
	p.expectOpener(t, "OPEN resolved pointer=true:80 https://example.invalid/drag", `[]`)
	p.click(t, "60", "73", "1")
	p.expectOpener(t, "OPEN resolved pointer=true:0 https://example.invalid/click", `["https://example.invalid/click"]`)
}

func (p *nativeProbe) expectOpener(t *testing.T, decision, opened string) {
	t.Helper()
	target := decision[strings.LastIndexByte(decision, ' ')+1:]
	want := decision + " OPENED " + opened
	event := p.expectEvent(t, want, func(event string) bool {
		return (strings.HasPrefix(event, "OPEN ") || strings.HasPrefix(event, "REFUSED NEW ")) &&
			strings.Contains(event, " "+target+" OPENED ")
	})
	if event != want {
		t.Fatalf("opener decision and calls: got %q, want %q", event, want)
	}
}

func localCanary(t *testing.T) *net.TCPListener {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func noCanaryConnection(t *testing.T, listener *net.TCPListener) {
	t.Helper()
	if err := listener.SetDeadline(time.Now().Add(150 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if conn != nil {
		_ = conn.Close()
		t.Fatalf("web view connected to loopback canary %s", listener.Addr())
	}
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("read canary connections: %v", err)
	}
}
