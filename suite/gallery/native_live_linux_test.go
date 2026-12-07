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

func newNativeProbe(t *testing.T, mode string) *nativeProbe {
	t.Helper()
	binary := os.Getenv("SUITE_NATIVE_FIXTURE_BIN")
	if binary == "" {
		t.Fatal("SUITE_NATIVE_FIXTURE_BIN is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Env = append(os.Environ(), "SUITE_NATIVE_FIXTURE="+mode)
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
	return p
}

func (p *nativeProbe) expect(t *testing.T, want string) {
	t.Helper()
	for p.events.Scan() {
		event := p.events.Text()
		if event == want {
			t.Log(event)
			return
		}
		if strings.HasPrefix(event, "CHOICE ") {
			t.Fatalf("wanted %s, fixture reported %s", want, event)
		}
	}
	t.Fatalf("fixture stopped while waiting for %s (scan error: %v, context: %v)", want, p.events.Err(), p.ctx.Err())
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
	p := newNativeProbe(t, "popover")
	p.openMenu(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "65", "89", "click", "1")
	p.expect(t, `CHOICE "picked" <nil>`)
	p.openMenu(t)
	p.command(t, "xdotool", "mousemove", "--window", p.window, "280", "120", "click", "1")
	p.expect(t, `CHOICE "" <nil>`)
}

func TestDoubleClickMaximizes(t *testing.T) {
	p := newNativeProbe(t, "maximize")
	p.command(t, "xdotool", "mousemove", "--window", p.window, "130", "20", "click", "--repeat", "2", "--delay", "40", "1")
	ticks := time.NewTicker(20 * time.Millisecond)
	defer ticks.Stop()
	var state []byte
	for {
		current, err := exec.CommandContext(p.ctx, "xprop", "-id", p.window, "_NET_WM_STATE").Output()
		if err == nil {
			state = current
		} else if p.ctx.Err() == nil {
			t.Fatalf("read X11 window state: %v", err)
		}
		if bytes.Contains(state, []byte("_NET_WM_STATE_MAXIMIZED_VERT")) &&
			bytes.Contains(state, []byte("_NET_WM_STATE_MAXIMIZED_HORZ")) {
			t.Log(strings.TrimSpace(string(state)))
			return
		}
		select {
		case <-ticks.C:
		case <-p.ctx.Done():
			t.Fatalf("did not observe both maximize atoms; last X11 state: %s", state)
		}
	}
}
