package desktop

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestWindowStateReadsFrostmailsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	fixture, err := os.ReadFile("testdata/window.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	role := Role{Name: "workspace", Width: 1200, Height: 780, MinWidth: 800, MinHeight: 500, KeepSize: true}
	options := Options{Roles: []Role{role}, WindowStatePath: path}
	d := fixtureDesktop(t, options)
	got := openFixture(t, d, "workspace", "", nil).options
	if got.Width != 1500 || got.Height != 900 || (got.StartState == application.WindowStateMaximised) == windowsChrome {
		t.Fatalf("fixture did not restore: %dx%d, start state %v", got.Width, got.Height, got.StartState)
	}

	watchKeeper(t, d.keeper)
	d.keeper.observe(1400, 880, false)
	d.keeper.observe(1, 1, false)
	d.keeper.observe(1920, 1048, true)
	d.keeper.flush()
	assertStateFile(t, path, 1400, 880, !windowsChrome)

	d = fixtureDesktop(t, options)
	watchKeeper(t, d.keeper)
	d.keeper.observe(1400, 880, false)
	d.keeper.flush()
	assertStateFile(t, path, 1400, 880, false)
}

func TestCloseFlushesWindowState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	d := fixtureDesktop(t, Options{
		Roles:           []Role{{Name: "workspace", KeepSize: true}},
		WindowStatePath: path,
	})
	flushes := watchKeeper(t, d.keeper)
	w := openFixture(t, d, "workspace", "", nil)
	w.width, w.height = 1250, 840
	w.emit(events.Common.WindowDidResize)
	w.width, w.height, w.maximised = 1920, 1080, true
	w.emit(events.Common.WindowMaximise)
	wantWrites := 2
	if windowsChrome {
		wantWrites = 1
	}
	if len(*flushes) != wantWrites {
		t.Fatalf("observations queued %d writes, want %d", len(*flushes), wantWrites)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("state file changed before close or timer: %v", err)
	}

	w.Close()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("window close did not flush state: %v", err)
	}
	assertStateFile(t, path, 1250, 840, !windowsChrome)
}

func TestWindowStateKeepsResizeAndMaximiseDuringCreation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	d := fixtureDesktop(t, Options{
		Roles:           []Role{{Name: "workspace", KeepSize: true}},
		WindowStatePath: path,
	})
	watchKeeper(t, d.keeper)
	afterFixtureCreation(d, func(window *fakeWindow) {
		window.width, window.height = 1250, 840
		window.emit(events.Common.WindowDidResize)
		window.width, window.height, window.maximised = 1920, 1080, true
		window.emit(events.Common.WindowMaximise)
	})
	window := openFixture(t, d, "workspace", "", nil)
	window.Close()
	assertStateFile(t, path, 1250, 840, !windowsChrome)
}

func TestWindowStateSize(t *testing.T) {
	role := Role{Name: "workspace", Width: 1200, Height: 780, MinWidth: 800, MinHeight: 500, KeepSize: true}
	for _, tc := range []struct {
		state         windowState
		width, height int
	}{
		{windowState{}, 1200, 780},
		{windowState{Width: 800, Height: 500}, 800, 500},
		{windowState{Width: 1500, Height: 499}, 1200, 780},
		{windowState{Width: -5, Height: 900}, 1200, 780},
		{windowState{Width: 1 << 30, Height: 900, Maximised: true}, 1200, 780},
	} {
		d := fixtureDesktop(t, Options{Roles: []Role{role}, WindowStatePath: filepath.Join(t.TempDir(), "state")})
		d.keeper.state = tc.state
		got := openFixture(t, d, "workspace", "", nil).options
		if got.Width != tc.width || got.Height != tc.height || (got.StartState == application.WindowStateMaximised) != (tc.state.Maximised && !windowsChrome) {
			t.Errorf("%+v restored %dx%d, start state %v", tc.state, got.Width, got.Height, got.StartState)
		}
	}
}

func TestWindowKeeper(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "window.json")
	k := newWindowKeeper(path, Role{})
	flushes := watchKeeper(t, k)
	k.flush()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unobserved state touched the file: %v", err)
	}

	k.observe(900, 600, false)
	k.observe(1200, 780, false)
	(*flushes)[0]() // A cancelled timer already queued at the time of the second observation.
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale timer wrote the latest state early: %v", err)
	}
	(*flushes)[1]()
	assertStateFile(t, path, 1200, 780, false)
	if info, err := os.Stat(path); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("state file permissions: %v, %v", info, err)
	}
	if err := os.WriteFile(path, []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readWindowState(path); got != (windowState{}) {
		t.Fatalf("invalid JSON produced %+v", got)
	}
}

func watchKeeper(t *testing.T, k *windowKeeper) *[]func() {
	t.Helper()
	var flushes []func()
	k.schedule = func(delay time.Duration, flush func()) func() {
		if delay != keepAfter {
			t.Errorf("delay = %v, want %v", delay, keepAfter)
		}
		flushes = append(flushes, flush)
		return func() {}
	}
	k.warn = func(err error) { t.Error(err) }
	return &flushes
}

func assertStateFile(t *testing.T, path string, width, height int, maximised bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	count := 2
	if maximised {
		count++
	}
	if len(fields) != count || string(fields["width"]) != stringJSON(t, width) ||
		string(fields["height"]) != stringJSON(t, height) || (string(fields["maximised"]) == "true") != maximised {
		t.Fatalf("state file schema or values differ: %s", data)
	}
}

func stringJSON(t *testing.T, value int) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
