package desktop

import (
	"context"
	"errors"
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

func TestWindowsRoleWindow(t *testing.T) {
	role := Role{Name: "main", Width: 1200, Height: 780, MinWidth: 500, MinHeight: 400}
	d := fixtureDesktop(t, Options{CSD: true, Roles: []Role{role}})
	d.fitInitialSize = func(width, height int) (int, int) {
		return fitWorkArea(width, height, 1100, 340, 96)
	}
	w := openFixture(t, d, role.Name, "", nil)
	o := w.options
	if !o.Frameless || o.Windows.DisableFramelessWindowDecorations ||
		o.Width != 1100 || o.Height != 400 || o.MinWidth != 500 || o.MinHeight != 400 {
		t.Fatalf("unexpected Windows window options: %+v", o)
	}
	ctx := context.WithValue(t.Context(), application.WindowKey, w)
	service := newPageDesktop(d)
	service.appearance = func(context.Context) (string, uint32) { return "#0078d4", 1 }
	chrome, err := service.Chrome(ctx)
	if err != nil || !chrome.WindowMenu || chrome.Accent != "#0078d4" || chrome.Scheme != "dark" ||
		!slices.Equal(chrome.Layout.Right, []string{"minimize", "maximize", "close"}) ||
		chrome.DoubleClick == nil || *chrome.DoubleClick != "toggleMaximize" {
		t.Fatalf("unexpected Windows chrome: %+v, %v", chrome, err)
	}
}

func TestWindowsTaskbarWindowKeepsItsOwner(t *testing.T) {
	d := fixtureDesktop(t, Options{
		Roles: []Role{{Name: "main"}, {Name: "alternate"}},
		Tray:  TrayCallbacks{Count: func() int { return 1 }},
	})
	alternate := openFixture(t, d, "alternate", "", nil)
	if got := d.taskbarWindow(); got != nil {
		t.Fatalf("taskbar owner before readiness = %v, want nil", got)
	}
	alternate.emit(events.Common.WindowRuntimeReady)
	if got := d.taskbarWindow(); got != alternate {
		t.Fatalf("first taskbar owner = %v, want the ready window", got)
	}
	main := openFixture(t, d, "main", "", nil)
	main.emit(events.Common.WindowRuntimeReady)
	if got := d.taskbarWindow(); got != alternate {
		t.Fatalf("second window took the taskbar badge from its owner: %v", got)
	}
	alternate.Close()
	if got := d.taskbarWindow(); got != main {
		t.Fatalf("taskbar owner after close = %v, want the remaining window", got)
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
