package desktop

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func TestDesktopOptions(t *testing.T) {
	options := Options{ID: "org.example.app", Name: "Example", Tray: TrayCallbacks{Icon: []byte{1}}}
	cache := func() (string, error) { return `C:\Users\ann\AppData\Local`, nil }
	o := application.Options{Name: options.Name}
	desktopOptions(&o, options, cache)
	if !o.Windows.DisableQuitOnLastWindowClosed {
		t.Error("the tray app would end with the last window")
	}
	if got, want := o.Windows.WebviewUserDataPath, `C:\Users\ann\AppData\Local\org.example.app\WebView2`; got != want {
		t.Errorf("WebView2 data path = %q, want %q", got, want)
	}
	if o.Name != options.Name {
		t.Errorf("app name = %q, want %q", o.Name, options.Name)
	}
	options.ID += ".test"
	options.Tray = TrayCallbacks{}
	o = application.Options{Name: options.Name}
	desktopOptions(&o, options, cache)
	if got, want := o.Windows.WebviewUserDataPath, `C:\Users\ann\AppData\Local\org.example.app.test\WebView2`; got != want {
		t.Errorf("test instance WebView2 data path = %q, want %q", got, want)
	}
	if o.Windows.DisableQuitOnLastWindowClosed {
		t.Error("without a tray the last window would leave the app running")
	}
	o = application.Options{}
	desktopOptions(&o, options, func() (string, error) { return "", errors.New("no local folder") })
	if o.Windows.WebviewUserDataPath != "" {
		t.Errorf("WebView2 data path = %q with no local folder", o.Windows.WebviewUserDataPath)
	}
}

func TestWindowsPopupMenuAnswersNull(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main"}}})
	w := openFixture(t, d, "main", "", nil)
	ctx := context.WithValue(context.Background(), application.WindowKey, w)
	got, err := newPageDesktop(d).PopupMenu(ctx, popupRequest{X: 4, Y: 8})
	if err != nil || got != nil {
		t.Fatalf("PopupMenu = %v, %v, want nil, nil", got, err)
	}
}

// Isolate Wails' singleton and native hooks, and check the hook before replacing it.
func windowsFixtureChild(t *testing.T, binding, want any) bool {
	t.Helper()
	const child = "FROSTUI_WINDOWS_FIXTURE"
	if os.Getenv(child) == t.Name() {
		if reflect.ValueOf(binding).Pointer() != reflect.ValueOf(want).Pointer() {
			t.Fatalf("Windows default binding = %p, want %p", binding, want)
		}
		return true
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), child+"="+t.Name())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Windows fixture: %v\n%s", err, output)
	}
	return false
}

func TestWindowsStartup(t *testing.T) {
	if !windowsFixtureChild(t, listenWindowsTheme, (*application.EventManager).OnApplicationEvent) {
		return
	}
	d := fixtureDesktop(t, Options{CSD: true, Roles: []Role{{Name: "main", Width: 1200, Height: 780, MinWidth: 500, MinHeight: 400}}})
	create, invoke := d.create, d.invoke
	rgb, dark := "rgb(0,120,212)", true
	readWindowsTheme = func() (string, bool) { return rgb, dark }
	var themeChanged func(*application.ApplicationEvent)
	listenWindowsTheme = func(_ *application.EventManager, event events.ApplicationEventType, handler func(*application.ApplicationEvent)) func() {
		if event != events.Windows.SystemThemeChanged {
			t.Errorf("Windows theme listener event = %v, want SystemThemeChanged", event)
		}
		themeChanged = handler
		return func() {}
	}
	var service *pageDesktop
	if err := d.startWails(func(o application.Options) *application.App {
		service = o.Services[0].Instance().(*pageDesktop)
		o.SingleInstance = nil
		return application.New(o)
	}); err != nil {
		t.Fatal(err)
	}
	d.create, d.invoke = create, invoke
	if d.fitInitialSize == nil || reflect.ValueOf(d.fitInitialSize).Pointer() != reflect.ValueOf(fitScreen).Pointer() {
		t.Error("Wails startup did not install the Windows work-area fitter")
	}
	// The fitter selected at startup is now known. Supply fixed work-area
	// dimensions for the role-options assertion instead of reading a monitor.
	d.fitInitialSize = func(width, height int) (int, int) {
		return fitWorkArea(width, height, 1100, 340, 96)
	}
	w := openFixture(t, d, "main", "", nil)
	o := w.options
	if !o.Frameless || o.Windows.DisableFramelessWindowDecorations ||
		o.Width != 1100 || o.Height != 400 || o.MinWidth != 500 || o.MinHeight != 400 {
		t.Fatalf("unexpected Windows window options: %+v", o)
	}
	ctx := context.WithValue(t.Context(), application.WindowKey, w)
	chrome, err := service.Chrome(ctx)
	if err != nil || !chrome.WindowMenu || chrome.Accent != "#0078d4" || chrome.Scheme != "dark" ||
		!slices.Equal(chrome.Layout.Right, []string{"minimize", "maximize", "close"}) ||
		chrome.DoubleClick == nil || *chrome.DoubleClick != "toggleMaximize" {
		t.Fatalf("unexpected Windows chrome: %+v, %v", chrome, err)
	}
	if themeChanged == nil {
		t.Fatal("Wails startup did not register the Windows theme listener")
	}
	rgb, dark = "rgb(16,32,48)", false
	themeChanged(nil)
	const change = `window.dispatchEvent(new Event("frostui:chrome-change"))`
	if !slices.Equal(w.scripts, []string{change}) {
		t.Fatalf("system theme change sent %v, want a Chrome notification", w.scripts)
	}
	chrome, err = service.Chrome(ctx)
	if err != nil || chrome.Accent != "#102030" || chrome.Scheme != "light" {
		t.Fatalf("Windows Chrome after system theme change = %+v, %v", chrome, err)
	}
}

func TestWindowsTaskbarCount(t *testing.T) {
	if !windowsFixtureChild(t, dispatchTaskbarOverlay, (*Desktop).showTaskbarOverlay) {
		return
	}
	count, reads := 3, 0
	d := fixtureDesktop(t, Options{
		Roles: []Role{{Name: "main"}, {Name: "alternate"}},
		Tray:  TrayCallbacks{Count: func() int { reads++; return count }},
	})
	d.app = new(application.App)
	var pending []func() (application.Window, int64)
	dispatchTaskbarOverlay = func(_ *Desktop, current func() (application.Window, int64)) {
		pending = append(pending, current)
	}
	delivered := func(stage string, wantCalls int, owner application.Window, wantCount int64) {
		t.Helper()
		if len(pending) != wantCalls {
			t.Fatalf("%s: queued %d overlays, want %d", stage, len(pending), wantCalls)
		}
		for _, current := range pending {
			if gotOwner, gotCount := current(); gotOwner != owner || gotCount != wantCount {
				t.Fatalf("%s: overlay = (%v, %d), want (%v, %d)", stage, gotOwner, gotCount, owner, wantCount)
			}
		}
		pending = nil
	}

	d.startTray()
	if reads != 1 || d.tray != nil || d.trayCount.Load() != 3 {
		t.Fatalf("no-icon startup: count reads = %d, tray = %v, cached count = %d", reads, d.tray, d.trayCount.Load())
	}
	restore := afterFixtureCreation(d, func(w *fakeWindow) {
		w.emit(events.Common.WindowShow)
		delivered("shown before registration", 0, nil, 0)
	})
	alternate := openFixture(t, d, "alternate", "", nil)
	restore()
	delivered("shown window registered", 1, alternate, 3)

	main := openFixture(t, d, "main", "", nil)
	delivered("second window opened", 1, alternate, 3)
	main.emit(events.Common.WindowRuntimeReady)
	delivered("second window ready", 1, alternate, 3)

	count = 9
	d.RefreshTray()
	count = 14
	d.RefreshTray()
	delivered("refreshes use the latest count", 2, alternate, 14)
	alternate.Close()
	delivered("owner closed", 1, main, 14)
	count = 0
	d.RefreshTray()
	delivered("zero reaches the overlay", 1, main, 0)

	const hwnd w32.HWND = 17
	cleared := false
	err := setTaskbarCount(func(window w32.HWND, icon w32.HICON, description *uint16) error {
		cleared = window == hwnd && icon == 0 && description == nil
		return nil
	}, hwnd, 0)
	if err != nil || !cleared {
		t.Fatalf("zero did not clear the taskbar icon: cleared = %v, err = %v", cleared, err)
	}
}

// A maximized window is restored, and not moved, sized or maximized; one
// that is not has nothing to restore. Both are minimized and closed.
func TestSystemMenuState(t *testing.T) {
	for _, maximized := range []bool{false, true} {
		state := systemMenuState(maximized)
		for command, want := range map[uint32]bool{
			w32.SC_RESTORE: maximized, w32.SC_MOVE: !maximized, w32.SC_SIZE: !maximized,
			w32.SC_MAXIMIZE: !maximized, w32.SC_MINIMIZE: true, w32.SC_CLOSE: true,
		} {
			if on, known := state[command]; !known || on != want {
				t.Errorf("maximized %v: command %#x is %v (known %v), want %v", maximized, command, on, known, want)
			}
		}
	}
}
