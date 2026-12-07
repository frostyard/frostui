//go:build integration && linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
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
}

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
	p := &nativeProbe{ctx: ctx, input: input, events: bufio.NewScanner(output)}
	p.expect(t, "READY")
	p.window = p.command(t, "xdotool", "search", "--sync", "--onlyvisible", "--limit", "1", "--pid", strconv.Itoa(cmd.Process.Pid))
	p.command(t, "xdotool", "windowactivate", "--sync", p.window)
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

func (p *nativeProbe) expect(t *testing.T, want ...string) {
	t.Helper()
	for p.events.Scan() {
		event := p.events.Text()
		if slices.Contains(want, event) {
			t.Log(event)
			return
		}
		if strings.HasPrefix(event, "CHOICE ") || strings.HasPrefix(event, "DECISION ") || strings.HasPrefix(event, "FRAME ") {
			t.Fatalf("wanted %s, fixture reported %s", strings.Join(want, " or "), event)
		}
	}
	t.Fatalf("fixture stopped while waiting for %s (scan error: %v, context: %v)", strings.Join(want, " or "), p.events.Err(), p.ctx.Err())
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
	p.expect(t, "MENU READY")
}

func TestNativePopoverReturnsChoice(t *testing.T) {
	p := newNativeProbe(t, "popover", "")
	p.openMenu(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "65", "89", "click", "1")
	p.expect(t, `CHOICE "picked" <nil>`)
	p.openMenu(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "280", "120", "click", "1")
	p.expect(t, `CHOICE "" <nil>`)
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
