package desktop

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type fakeWindow struct {
	application.Window
	options application.WebviewWindowOptions
	closing func(*application.WindowEvent)
	raised  []string
	closes  int
}

func (w *fakeWindow) Name() string { return w.options.Name }
func (w *fakeWindow) Show() application.Window {
	w.raised = append(w.raised, "show")
	return w
}
func (w *fakeWindow) UnMinimise() { w.raised = append(w.raised, "unminimise") }
func (w *fakeWindow) Focus()      { w.raised = append(w.raised, "focus") }
func (w *fakeWindow) Close() {
	w.closes++
	w.closing(nil)
}

func (w *fakeWindow) OnWindowEvent(event events.WindowEventType, fn func(*application.WindowEvent)) func() {
	if event == events.Common.WindowClosing {
		w.closing = fn
	}
	return func() {}
}

func fixtureDesktop(t *testing.T, options Options) *Desktop {
	t.Helper()
	options.ID = "org.example.fixture"
	d, err := newDesktop(options)
	if err != nil {
		t.Fatal(err)
	}
	d.create = func(options application.WebviewWindowOptions) application.Window {
		window := &fakeWindow{options: options}
		d.windowCreated(window)
		return window
	}
	return d
}

func openFixture(t *testing.T, d *Desktop, role, key string, data any) *fakeWindow {
	t.Helper()
	window, err := d.Open(role, key, data)
	if err != nil {
		t.Fatal(err)
	}
	return window.(*fakeWindow)
}

func TestRoleWindowsOpenOnceOrMany(t *testing.T) {
	d := fixtureDesktop(t, Options{
		CSD: true,
		Roles: []Role{
			{Name: "editor", Title: "Editor", Width: 960, Height: 640, MinWidth: 600, MinHeight: 400},
			{Name: "preview", Many: true},
		},
	})
	editor := openFixture(t, d, "editor", "a", nil)
	if again := openFixture(t, d, "editor", "b", "later"); editor != again {
		t.Fatal("singleton role opened a second window")
	}
	if !slices.Equal(editor.raised, []string{"unminimise", "show", "focus"}) {
		t.Fatalf("raising a singleton did %v", editor.raised)
	}
	o := editor.options
	if o.Title != "Editor" || o.Width != 960 || o.Height != 640 || o.MinWidth != 600 || o.MinHeight != 400 || !o.Frameless || o.URL != "/" {
		t.Fatalf("role options did not reach the window: %+v", o)
	}

	first := openFixture(t, d, "preview", "1", nil)
	if again := openFixture(t, d, "preview", "1", nil); first != again {
		t.Fatal("named instance opened a second window")
	}
	second := openFixture(t, d, "preview", "2", nil)
	if first == second || first.Name() == second.Name() {
		t.Fatal("different keys did not open distinct windows")
	}
	anonymous := openFixture(t, d, "preview", "", nil)
	another := openFixture(t, d, "preview", "", nil)
	if anonymous == another {
		t.Fatal("anonymous instances did not open distinct windows")
	}
	editor.Close()
	if reopened := openFixture(t, d, "editor", "", nil); editor == reopened {
		t.Fatal("closed singleton was raised instead of reopened")
	}
}

func TestClosesWith(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{
		{Name: "owner"},
		{Name: "dependent", Many: true, ClosesWith: "owner"},
		{Name: "independent"},
	}})
	owner := openFixture(t, d, "owner", "", nil)
	first := openFixture(t, d, "dependent", "a", nil)
	second := openFixture(t, d, "dependent", "b", nil)
	independent := openFixture(t, d, "independent", "", nil)
	first.Close()
	if owner.closes != 0 || second.closes != 0 {
		t.Fatal("closing a dependent also closed its owner or sibling")
	}
	first = openFixture(t, d, "dependent", "a", nil)
	owner.Close()
	if first.closes != 1 || second.closes != 1 || independent.closes != 0 {
		t.Fatalf("dependent close counts: first %d, second %d, independent %d", first.closes, second.closes, independent.closes)
	}
	if reopened := openFixture(t, d, "dependent", "b", nil); reopened == second {
		t.Fatal("dependent window is still registered after it closed")
	}
}

func TestRoleURL(t *testing.T) {
	d := fixtureDesktop(t, Options{DevelopmentURL: "http://localhost:1234/dev?theme=dark#view", Roles: []Role{{Name: "preview"}}})
	window := openFixture(t, d, "preview", "", map[string]string{"selection": `<tag>"a&b"`})
	got, err := url.Parse(window.options.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Scheme != "http" || got.Host != "localhost:1234" || got.Path != "/dev" || got.Fragment != "view" ||
		got.Query().Get("theme") != "dark" || got.Query().Get("role") != `{"selection":"\u003ctag\u003e\"a\u0026b\""}` ||
		strings.ContainsAny(window.options.URL, `<>"`) {
		t.Fatalf("role URL = %q", window.options.URL)
	}
	if window.options.Frameless {
		t.Fatal("native decoration was disabled without the CSD option")
	}
	if _, err := roleURL(url.URL{Path: "/"}, make(chan int)); err == nil {
		t.Fatal("unsupported role data was accepted")
	}
}
