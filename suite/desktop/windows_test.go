package desktop

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type fakeWindow struct {
	application.Window
	id            uint
	options       application.WebviewWindowOptions
	listeners     map[events.WindowEventType]func(*application.WindowEvent)
	hooks         map[events.WindowEventType]func(*application.WindowEvent)
	raised        []string
	closes        int
	width, height int
	maximised     bool
	scripts       []string
	onScript      func()
}

func (w *fakeWindow) ID() uint     { return w.id }
func (w *fakeWindow) Name() string { return w.options.Name }
func (w *fakeWindow) Show() application.Window {
	w.raised = append(w.raised, "show")
	return w
}
func (w *fakeWindow) UnMinimise() { w.raised = append(w.raised, "unminimise") }
func (w *fakeWindow) Focus()      { w.raised = append(w.raised, "focus") }
func (w *fakeWindow) Close() {
	event := application.NewWindowEvent()
	if hook := w.hooks[events.Common.WindowClosing]; hook != nil {
		hook(event)
	}
	if !event.IsCancelled() {
		w.closes++
		w.emit(events.Common.WindowClosing)
	}
}
func (w *fakeWindow) Hide() application.Window {
	w.raised = append(w.raised, "hide")
	return w
}

func (w *fakeWindow) RegisterHook(event events.WindowEventType, fn func(*application.WindowEvent)) func() {
	if w.hooks == nil {
		w.hooks = make(map[events.WindowEventType]func(*application.WindowEvent))
	}
	w.hooks[event] = fn
	return func() { delete(w.hooks, event) }
}

func (w *fakeWindow) Size() (int, int)  { return w.width, w.height }
func (w *fakeWindow) IsMaximised() bool { return w.maximised }
func (w *fakeWindow) ToggleMaximise()   { w.maximised = !w.maximised }
func (w *fakeWindow) ExecJS(js string) {
	w.scripts = append(w.scripts, js)
	if w.onScript != nil {
		w.onScript()
	}
}
func (w *fakeWindow) Minimise() application.Window {
	w.raised = append(w.raised, "minimise")
	return w
}

func (w *fakeWindow) emit(event events.WindowEventType) {
	if listener := w.listeners[event]; listener != nil {
		listener(nil)
	}
}

func (w *fakeWindow) OnWindowEvent(event events.WindowEventType, fn func(*application.WindowEvent)) func() {
	if w.listeners == nil {
		w.listeners = make(map[events.WindowEventType]func(*application.WindowEvent))
	}
	w.listeners[event] = fn
	return func() { delete(w.listeners, event) }
}

func fixtureDesktop(t *testing.T, options Options) *Desktop {
	t.Helper()
	options.ID = "org.example.fixture"
	d, err := newDesktop(options)
	if err != nil {
		t.Fatal(err)
	}
	d.invoke = func(fn func()) { fn() }
	d.create = func(options application.WebviewWindowOptions) application.Window {
		window := &fakeWindow{options: options}
		d.windowCreated(window)
		return window
	}
	return d
}

func afterFixtureCreation(d *Desktop, callback func(*fakeWindow)) func() {
	create := d.create
	d.create = func(options application.WebviewWindowOptions) application.Window {
		window := create(options).(*fakeWindow)
		callback(window)
		return window
	}
	return func() { d.create = create }
}

func openFixture(t *testing.T, d *Desktop, role, key string, data any) *fakeWindow {
	t.Helper()
	window, err := d.Open(role, key, data)
	if err != nil {
		t.Fatal(err)
	}
	return window.(*fakeWindow)
}

func TestChromeChangeTargetsOnlyLiveRole(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", Many: true}}})
	owner := openFixture(t, d, "editor", "one", nil)
	peer := openFixture(t, d, "editor", "two", nil)
	foreign := &fakeWindow{options: owner.options}
	d.windowCreated(foreign)
	event := events.Common.WindowMaximise
	owner.emit(event)
	const script = `window.dispatchEvent(new Event("frostui:chrome-change"))`
	if !slices.Equal(owner.scripts, []string{script}) || len(peer.scripts) != 0 {
		t.Fatalf("owned change did not reach just its window: owner=%v peer=%v", owner.scripts, peer.scripts)
	}
	d.chromeChanged(foreign)
	owner.Close()
	owner.emit(event)
	if len(owner.scripts) != 1 || len(foreign.scripts) != 0 {
		t.Fatalf("change reached closed or foreign window: closed=%v foreign=%v", owner.scripts, foreign.scripts)
	}
}

func TestFileDropOnlyToOptedInRole(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", FileDrop: true, Many: true}, {Name: "preview"}}})
	owner := openFixture(t, d, "editor", "one", nil)
	peer := openFixture(t, d, "editor", "two", nil)
	optedOut := openFixture(t, d, "preview", "", nil)
	paths := []string{`/tmp/one"'.txt`, "/tmp/two\n.txt"}
	if !d.fileDropped(owner, paths) {
		t.Fatal("drop was rejected by the opted-in origin")
	}
	if d.fileDropped(optedOut, paths) || d.fileDropped(&fakeWindow{options: owner.options}, paths) {
		t.Error("drop was accepted by an opted-out or foreign window")
	}
	owner.Close()
	replacement := openFixture(t, d, "editor", "one", nil)
	if d.fileDropped(owner, paths) || d.fileDropped(peer, []string{"", "\xff"}) {
		t.Fatal("drop was accepted after close or without a valid path")
	}
	const script = `window.dispatchEvent(new CustomEvent("frostui:file-drop",{detail:{"paths":["/tmp/one\"'.txt","/tmp/two\n.txt"]}}))`
	if !slices.Equal(owner.scripts, []string{script}) || len(peer.scripts) != 0 ||
		len(optedOut.scripts) != 0 || len(replacement.scripts) != 0 {
		t.Fatalf("drop did not reach just its origin: owner=%v peer=%v opted-out=%v replacement=%v",
			owner.scripts, peer.scripts, optedOut.scripts, replacement.scripts)
	}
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

func TestBridgeWindowContextFollowsDesktopLifecycle(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", Many: true}}})
	appLifetime, shutDown := context.WithCancel(t.Context())
	defer shutDown()
	d.lifetime = appLifetime
	afterFixtureCreation(d, func(window *fakeWindow) {
		if window.listeners[events.Common.WindowClosing] == nil {
			t.Error("window creation hook did not attach close handling before the page can run")
		}
		if _, ok := d.WindowContext(window); ok {
			t.Error("the context was published before exact creation was confirmed")
		}
	})
	first := openFixture(t, d, "editor", "first", nil)
	second := openFixture(t, d, "editor", "second", nil)
	firstCtx, firstOK := d.WindowContext(first)
	secondCtx, secondOK := d.WindowContext(second)
	if !firstOK || !secondOK || firstCtx == secondCtx {
		t.Fatal("role windows do not have separate contexts")
	}
	foreign := &fakeWindow{options: first.options}
	if _, ok := d.WindowContext(foreign); ok {
		t.Fatal("a foreign window reused the role window's context by name")
	}
	if _, ok := d.WindowContext(nil); ok {
		t.Fatal("a windowless stream received a role window context")
	}
	first.Close()
	if firstCtx.Err() == nil {
		t.Fatal("desktop close hook did not cancel the owning window context")
	}
	if _, ok := d.WindowContext(first); ok {
		t.Fatal("a closed window still accepts streams")
	}
	if secondCtx.Err() != nil {
		t.Fatal("desktop close hook canceled the surviving window")
	}
	reopened := openFixture(t, d, "editor", "first", nil)
	reopenedCtx, ok := d.WindowContext(reopened)
	if !ok || reopenedCtx == firstCtx {
		t.Fatal("reopened role window did not receive a fresh context")
	}
	shutDown()
	if secondCtx.Err() != context.Canceled || reopenedCtx.Err() != context.Canceled {
		t.Fatal("app shutdown did not cancel both live role contexts")
	}
	if _, ok := d.WindowContext(second); ok {
		t.Fatal("a window accepted streams after app shutdown")
	}
	second.Close()
	reopened.Close()
}

type marshalRoleData func()

func (m marshalRoleData) MarshalJSON() ([]byte, error) {
	m()
	return []byte(`{"key":"value"}`), nil
}

func TestBridgeWindowContextRejectsNameCollision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor"}, {Name: "dependent", ClosesWith: "editor"}}})
		dependent := openFixture(t, d, "dependent", "", nil)
		foreign := &fakeWindow{options: application.WebviewWindowOptions{Name: "role-2"}}
		concurrent := &fakeWindow{options: foreign.options}
		var attached []application.Window
		d.attach = func(w application.Window, _ windowPolicy) { attached = append(attached, w) }
		create := d.create
		var startupOwner context.Context
		var concurrentOwner context.Context
		d.create = func(options application.WebviewWindowOptions) application.Window {
			d.windowCreated(concurrent)
			go func() { concurrentOwner, _ = d.AwaitWindowContext(t.Context(), concurrent) }()
			window := create(options)
			go func() { startupOwner, _ = d.AwaitWindowContext(t.Context(), window) }()
			synctest.Wait()
			if startupOwner != nil {
				t.Error("the startup stream got an owner before window creation was confirmed")
			}
			return window
		}
		window := openFixture(t, d, "editor", "", marshalRoleData(func() {
			d.windowCreated(foreign)
			if _, ok := d.WindowContext(foreign); ok {
				t.Error("a same-name window gained ownership during role-data encoding")
			}
		}))
		synctest.Wait()
		ctx, ok := d.WindowContext(window)
		if !ok || window.Name() != foreign.Name() || startupOwner != ctx {
			t.Fatal("the exact window did not own the context for its startup stream")
		}
		if concurrentOwner != nil {
			t.Fatal("a same-name window gained ownership during native creation")
		}
		if !slices.Equal(attached, []application.Window{foreign, concurrent, window}) {
			t.Fatal("the creation hook did not attach policy to every window")
		}
		foreign.Close()
		concurrent.Close()
		if ctx.Err() != nil {
			t.Fatal("closing the same-name window canceled the actual role owner")
		}
		if again := openFixture(t, d, "editor", "", nil); again != window {
			t.Error("closing the same-name candidate evicted the actual role owner")
		}
		if dependent.closes != 0 {
			t.Error("closing the same-name candidate also closed the dependent")
		}
		window.Close()
		if ctx.Err() != context.Canceled {
			t.Fatal("the actual role owner did not cancel on close")
		}
	})
}

func TestAwaitWindowContextHonorsCallerCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor"}}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		afterFixtureCreation(d, func(window *fakeWindow) {
			var returned, admitted bool
			go func() {
				owner, ok := d.AwaitWindowContext(ctx, window)
				admitted, returned = ok || owner != nil, true
			}()
			synctest.Wait()
			if returned {
				t.Error("AwaitWindowContext returned before cancellation or confirmation")
			}
			cancel()
			synctest.Wait()
			if !returned {
				t.Error("canceled caller remained blocked on window creation")
			} else if admitted {
				t.Error("canceled caller was admitted while creation was pending")
			}
		})
		window := openFixture(t, d, "editor", "", nil)
		if owner, ok := d.AwaitWindowContext(ctx, window); ok || owner != nil {
			t.Error("already-canceled caller was admitted after confirmation")
		}
		window.Close()
	})
}

func TestBridgeOwnerCloseDuringCreation(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor"}, {Name: "dependent", ClosesWith: "editor"}}})
	dependent := openFixture(t, d, "dependent", "", nil)
	restore := afterFixtureCreation(d, (*fakeWindow).Close)
	closed := openFixture(t, d, "editor", "", nil)
	restore()
	if again := openFixture(t, d, "editor", "", nil); again == closed {
		t.Error("closing the role during creation left the singleton registered")
	}
	if dependent.closes != 1 {
		t.Errorf("closing the role during creation closed its dependent %d times, want 1", dependent.closes)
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

func TestCloseWithOwnerBypassesHostedTray(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{
		{Name: "owner"},
		{Name: "dependent", ClosesWith: "owner", CloseToTray: true},
	}})
	d.trayHosted = func() bool { return true }
	quits := 0
	d.quit = func() { quits++ }
	owner := openFixture(t, d, "owner", "", nil)
	dependent := openFixture(t, d, "dependent", "", nil)
	lifetime, live := d.WindowContext(dependent)
	if !live {
		t.Fatal("dependent was not open")
	}
	dependent.Close()
	if dependent.closes != 0 || !slices.Equal(dependent.raised, []string{"hide"}) || lifetime.Err() != nil || quits != 0 {
		t.Fatal("direct close did not hide the dependent without closing it or quitting")
	}
	owner.Close()
	if _, live := d.WindowContext(dependent); live || lifetime.Err() != context.Canceled || dependent.closes != 1 {
		t.Fatalf("owner close did not close the dependent and its lifetime: live=%v err=%v closes=%d",
			live, lifetime.Err(), dependent.closes)
	}
	d.trayClicked()
	if quits != 0 || !slices.Equal(dependent.raised, []string{"hide"}) {
		t.Fatalf("owner close quit the app or tray click raised the closed dependent: quits=%d actions=%v", quits, dependent.raised)
	}
}

func TestOpenFromCreationCallback(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{
		{Name: "owner", Title: "Owner"},
		{Name: "companion", ClosesWith: "owner"},
	}})
	create := d.create
	var companion application.Window
	d.create = func(options application.WebviewWindowOptions) application.Window {
		if !d.mu.TryLock() {
			t.Error("registry lock held across the creation callback")
			return &fakeWindow{options: options}
		}
		d.mu.Unlock()

		window := create(options) // Wails invokes the kit's OnCreate hook first.
		if options.Title == "Owner" {
			match, err := d.Open("owner", "different key", nil)
			if match != nil || !errors.Is(err, ErrWindowOpening) {
				t.Errorf("reentrant request for the pending owner returned %v, %v", match, err)
			}
			companion, err = d.Open("companion", "", nil)
			if err != nil || companion == nil {
				t.Errorf("inline companion open returned %v, %v", companion, err)
			}
		}
		return window
	}
	owner := openFixture(t, d, "owner", "", nil)
	if companion == nil {
		t.Fatal("creation callback did not open a companion")
	}
	owner.Close()
	if companion.(*fakeWindow).closes != 1 {
		t.Fatal("the companion did not close with its owner")
	}
}

func TestOpenWhileMatchingWindowIsPending(t *testing.T) {
	for _, tc := range []struct {
		name, secondKey string
		many            bool
	}{
		{"singleton", "different", false},
		{"keyed", "same", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor", Many: tc.many}}})
				create := d.create
				entered, resume := make(chan struct{}), make(chan struct{})
				var creations atomic.Int32
				d.create = func(options application.WebviewWindowOptions) application.Window {
					window := create(options)
					if creations.Add(1) == 1 {
						close(entered)
						<-resume
					}
					return window
				}
				var first application.Window
				var firstErr error
				go func() { first, firstErr = d.Open("editor", "same", nil) }()
				<-entered
				got, err := d.Open("editor", tc.secondKey, nil)
				close(resume)
				synctest.Wait()

				if got != nil || !errors.Is(err, ErrWindowOpening) || creations.Load() != 1 {
					t.Fatalf("matching call during creation returned %v, %v after %d creations", got, err, creations.Load())
				}
				if firstErr != nil || first == nil {
					t.Fatalf("original open returned %v, %v", first, firstErr)
				}
				if again := openFixture(t, d, "editor", tc.secondKey, nil); again != first {
					t.Fatal("matching call did not raise the completed window")
				}
			})
		})
	}
}

func TestClosesWithPendingDependent(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{
		{Name: "owner"},
		{Name: "dependent", ClosesWith: "owner", CloseToTray: true},
	}})
	d.trayHosted = func() bool { return true }
	d.quit = func() { t.Error("closing a pending dependent quit the app") }
	owner := openFixture(t, d, "owner", "", nil)
	create := d.create
	d.create = func(options application.WebviewWindowOptions) application.Window {
		window := create(options)
		owner.Close()
		return window
	}
	dependent := openFixture(t, d, "dependent", "", nil)
	if dependent.closes != 1 {
		t.Fatalf("dependent closed %d times after creation, want 1", dependent.closes)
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
	if _, err := roleURL("/", make(chan int)); err == nil {
		t.Fatal("unsupported role data was accepted")
	}
}

func TestRolePaths(t *testing.T) {
	for _, tc := range []struct {
		name, dev, defaultPage, origin, firstPath string
	}{
		{"embedded", "", "/", "", "/first"},
		{"development", "HTTP://localhost:1234/dev/index?theme=dark#view",
			"HTTP://localhost:1234/dev/index?theme=dark#view", "http://localhost:1234", "/dev/first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fixtureDesktop(t, Options{DevelopmentURL: tc.dev, Roles: []Role{
				{Name: "default", Many: true},
				{Name: "first", Many: true, Path: "first?role=old&theme=light#panel"},
				{Name: "second", Path: "/second?role=old&theme=light#panel"},
			}})
			for _, payload := range []any{nil, struct{}{}} {
				if got := openFixture(t, d, "default", "", payload).options.URL; got != tc.defaultPage {
					t.Errorf("omitted role path = %q, want exact base %q", got, tc.defaultPage)
				}
			}
			if got, want := openFixture(t, d, "first", "", nil).options.URL,
				tc.origin+tc.firstPath+"?role=old&theme=light#panel"; got != want {
				t.Errorf("role page without payload = %q, want %q", got, want)
			}
			for _, role := range []struct{ name, path string }{{"first", tc.firstPath}, {"second", "/second"}} {
				got := openFixture(t, d, role.name, "", map[string]int{"id": 7}).options.URL
				want := tc.origin + role.path + "?role=%7B%22id%22%3A7%7D&theme=light#panel"
				if got != want {
					t.Errorf("role %q page = %q, want %q", role.name, got, want)
				}
			}
		})
	}
}

func TestRejectInvalidRolePaths(t *testing.T) {
	for _, mode := range []struct{ name, dev string }{
		{"embedded", ""},
		{"development", "http://localhost:1234/dev/index?theme=dark"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, target := range []struct{ name, path string }{
				{"absolute", "http://localhost:1234/same-origin"},
				{"cross-origin", "https://outside.example/page"},
				{"network-path", "//outside.example/page"},
				{"opaque", "javascript:void(0)"},
				{"backslash", "/%5coutside.example/page"},
				{"encoded-network-path", "/%2foutside.example/page"},
				{"bad-escape", "/%zz"},
			} {
				t.Run(target.name, func(t *testing.T) {
					_, err := newDesktop(Options{
						ID: "org.example.fixture", DevelopmentURL: mode.dev,
						Roles: []Role{{Name: "editor", Path: target.path}},
					})
					if err == nil || !strings.Contains(err.Error(), `role "editor"`) {
						t.Fatalf("invalid role path %q: got %v, want an error naming the role", target.path, err)
					}
				})
			}
		})
	}
}
