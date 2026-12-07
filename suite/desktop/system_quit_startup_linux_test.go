//go:build linux && cgo && !gtk3 && !server

package desktop

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestProductionDoesNotStartTheMonitorYet(t *testing.T) {
	const child = "FROSTUI_TEST_DORMANT_MONITOR"
	if os.Getenv(child) != "1" {
		// Wails owns a process-global app and needs a bus for its
		// single-instance name. Neither should escape this test.
		cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated desktop startup: %v\n%s", err, output)
		}
		return
	}

	var starts atomic.Int32
	connectSystemQuitBus = func(context.Context, func(*dbus.Message)) (sessionPortalBus, error) {
		starts.Add(1)
		return nil, errors.New("monitor bus disabled by startup guard")
	}
	d, err := New(Options{ID: "org.example.frostui.DormantMonitor"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.sink.close)
	// New returns only after startWails and its constructor hooks return.
	if got := starts.Load(); got != 0 {
		t.Fatalf("desktop.New started the session monitor %d time(s); want zero", got)
	}
}
