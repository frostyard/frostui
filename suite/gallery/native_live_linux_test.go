//go:build integration && linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type nativeProbe struct {
	pid    int
	ctx    context.Context
	events <-chan string
	opener string
	window string
	canary net.Listener
}

func newNativeProbe(t *testing.T, mode string) *nativeProbe {
	t.Helper()
	binary := os.Getenv("SUITE_NATIVE_FIXTURE_BIN")
	if binary == "" {
		t.Fatal("SUITE_NATIVE_FIXTURE_BIN is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	t.Cleanup(cancel)
	canary, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = canary.Close() })
	tmp := t.TempDir()
	opener := filepath.Join(tmp, "opened")
	if err := os.WriteFile(filepath.Join(tmp, "xdg-open"), []byte("#!/bin/sh\nprintf '%s\\n' \"$1\" >> \"$SUITE_NATIVE_OPENED\"\n"), 0700); err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(ctx, binary)
	cmd.Env = append(os.Environ(),
		"SUITE_NATIVE_FIXTURE="+mode,
		"SUITE_NATIVE_CANARY=http://"+canary.Addr().String(),
		"SUITE_NATIVE_OPENED="+opener,
		"PATH="+tmp+":"+os.Getenv("PATH"))
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 128)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(events)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "time=") || strings.Contains(line, "refused web view navigation") {
				select {
				case events <- line:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(diagnostics.String())
		}
	})
	return &nativeProbe{ctx: ctx, events: events, opener: opener, canary: canary, pid: cmd.Process.Pid}
}

func (p *nativeProbe) wait(t *testing.T, wants ...string) string {
	t.Helper()
	var observed []string
	for {
		select {
		case line, ok := <-p.events:
			if !ok {
				t.Fatalf("probe exited awaiting %q; observed %q", wants, observed)
			}
			for _, want := range wants {
				if strings.Contains(line, want) {
					t.Log(line)
					return line
				}
			}
			observed = append(observed, line)
		case <-p.ctx.Done():
			t.Fatalf("probe did not report %q; observed %q", wants, observed)
		}
	}
}

func (p *nativeProbe) command(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(p.ctx, name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (p *nativeProbe) show(t *testing.T) {
	t.Helper()
	p.wait(t, "READY")
	p.window = p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--pid", strconv.Itoa(p.pid))
	p.command(t, "xdotool", "windowactivate", "--sync", p.window)
}

func (p *nativeProbe) click(t *testing.T, x, y string, extra ...string) {
	t.Helper()
	args := append([]string{"mousemove", "--window", p.window, x, y, "click"}, extra...)
	p.command(t, "xdotool", append(args, "1")...)
}

func TestNativePopoverReturnsChoice(t *testing.T) {
	p := newNativeProbe(t, "popover")
	p.show(t)
	p.click(t, "70", "73")
	p.wait(t, "MENU READY")
	p.click(t, "65", "89")
	p.wait(t, `CHOICE "picked" <nil>`)
	p.click(t, "70", "73")
	p.wait(t, "MENU READY")
	p.click(t, "280", "120")
	p.wait(t, `CHOICE "" <nil>`)
}

func TestDoubleClickMaximizes(t *testing.T) {
	p := newNativeProbe(t, "maximize")
	p.show(t)
	p.click(t, "130", "20", "--repeat", "2", "--delay", "40")
	p.poll(t, "both maximize atoms", func() bool {
		state, err := exec.CommandContext(p.ctx, "xprop", "-id", p.window, "_NET_WM_STATE").Output()
		if err != nil && p.ctx.Err() == nil {
			t.Fatalf("read X11 window state: %v", err)
		}
		return bytes.Contains(state, []byte("_NET_WM_STATE_MAXIMIZED_VERT")) &&
			bytes.Contains(state, []byte("_NET_WM_STATE_MAXIMIZED_HORZ"))
	})
}

func TestNavigationPolicyHookRefuses(t *testing.T) {
	p := newNativeProbe(t, "navigate")
	p.show(t)
	p.click(t, "70", "73")
	p.wait(t, "refused web view navigation")
	p.click(t, "70", "110")
	p.wait(t, "STILL HERE")
	noCanaryConnection(t, p.canary)
}

func TestCSPIsEnforced(t *testing.T) {
	p := newNativeProbe(t, "csp")
	found := make(map[string]bool)
	for len(found) < 2 {
		select {
		case event, ok := <-p.events:
			if !ok {
				t.Fatalf("fixture exited with CSP violations %v", found)
			}
			switch {
			case event == "INLINE_RAN":
				t.Fatal("inline script ran")
			case event == "BLOCKED inline":
				found["inline"] = true
			case strings.HasPrefix(event, "BLOCKED http://"+p.canary.Addr().String()):
				found["remote"] = true
			}
		case <-p.ctx.Done():
			t.Fatalf("missing CSP violations: got %v", found)
		}
	}
	noCanaryConnection(t, p.canary)
}

func TestAWebViewHasNoRouteOut(t *testing.T) {
	hint, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer hint.Close()
	t.Setenv("SUITE_NATIVE_HINT", "https://"+hint.Addr().String())
	p := newNativeProbe(t, "sink")
	p.show(t)
	p.wait(t, "SINK CONNECT "+hint.Addr().String()+" HTTP/1.1")
	p.click(t, "70", "73")
	press := "LINK PRESSED true https://" + p.canary.Addr().String() + "/pressed"
	connect := "SINK CONNECT " + p.canary.Addr().String() + " HTTP/1.1"
	if p.wait(t, press, connect) == press {
		p.wait(t, connect)
	} else {
		p.wait(t, press)
	}
	noCanaryConnection(t, hint)
	noCanaryConnection(t, p.canary)
}

func TestBrowserDispatchFollowsOpenerPolicy(t *testing.T) {
	p := newNativeProbe(t, "browser")
	p.wait(t, "OPEN resolved https://example.invalid/no-press")
	p.show(t)
	p.click(t, "70", "73")
	if result := p.wait(t, " suite-fixture:blocked"); result != "OPEN rejected suite-fixture:blocked" {
		t.Fatalf("unlisted browser scheme was accepted: %q", result)
	}
	if data, err := os.ReadFile(p.opener); err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected opener dispatch before an allowed press: %q (%v)", data, err)
	}
	p.click(t, "70", "115")
	p.wait(t, "OPEN resolved https://example.invalid/allowed")
	p.poll(t, "allowed opener dispatch", func() bool {
		data, _ := os.ReadFile(p.opener)
		return len(data) != 0
	})
	quiet := time.NewTimer(500 * time.Millisecond)
	defer quiet.Stop()
	select {
	case <-quiet.C:
	case <-p.ctx.Done():
		t.Fatal("opener observation ended before the duplicate check")
	}
	data, err := os.ReadFile(p.opener)
	if err != nil || string(data) != "https://example.invalid/allowed\n" {
		t.Fatalf("expected exactly one allowed opener dispatch, got %q (%v)", data, err)
	}
}

func (p *nativeProbe) poll(t *testing.T, label string, ready func() bool) {
	t.Helper()
	ticks := time.NewTicker(20 * time.Millisecond)
	defer ticks.Stop()
	for !ready() {
		select {
		case <-ticks.C:
		case <-p.ctx.Done():
			t.Fatalf("did not observe %s", label)
		}
	}
}

func noCanaryConnection(t *testing.T, canary net.Listener) {
	t.Helper()
	listener := canary.(*net.TCPListener)
	if err := listener.SetDeadline(time.Now().Add(150 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if conn != nil {
		conn.Close()
		t.Fatal("web view connected to the canary")
	}
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("read canary connections: %v", err)
	}
}
