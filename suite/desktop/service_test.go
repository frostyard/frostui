package desktop

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestDesktopMethodNames(t *testing.T) {
	d := new(Desktop)
	services := d.wailsConfiguration().Services
	if len(services) != 1 {
		t.Fatalf("desktop services = %v, want exactly one", services)
	}
	service := services[0]
	serviceType := reflect.TypeOf(service.Instance()).Elem()
	source, err := os.ReadFile("../web/src/desktop/wails.ts")
	if err != nil {
		t.Fatal(err)
	}
	prefix := regexp.MustCompile(`const service = "([^"]+)"`).FindSubmatch(source)
	list := regexp.MustCompile(`(?s)const methods = \{(.*?)\} as const`).FindSubmatch(source)
	if len(prefix) != 2 || len(list) != 2 {
		t.Fatal("cannot read the Wails adapter's binding table")
	}
	if want := serviceType.PkgPath() + "." + serviceType.Name() + "."; string(prefix[1]) != want {
		t.Errorf("TypeScript service prefix = %q, want %q", prefix[1], want)
	}
	var ts, goNames []string
	for _, entry := range regexp.MustCompile(`:\s*"(\w+)"`).FindAllSubmatch(list[1], -1) {
		ts = append(ts, string(entry[1]))
	}
	for method := range reflect.TypeOf(service.Instance()).Methods() {
		goNames = append(goNames, method.Name)
	}
	slices.Sort(ts)
	if !slices.Equal(ts, goNames) {
		t.Fatalf("TypeScript methods = %v, Go methods = %v", ts, goNames)
	}
}

func TestDesktopServiceRejectsForeignWindow(t *testing.T) {
	d, err := newDesktop(Options{ID: "org.example.service"})
	if err != nil {
		t.Fatal(err)
	}
	foreign := &fakeWindow{options: application.WebviewWindowOptions{Name: "foreign"}}
	ctx := context.WithValue(t.Context(), application.WindowKey, foreign)
	service := newPageDesktop(d)
	if err := service.Window(ctx, windowCommand{Kind: "close"}); err == nil {
		t.Fatal("desktop service accepted a foreign window")
	}
	if err := service.AnswerClose(ctx, closeAnswer{ID: 1, Kind: "allow"}); err == nil {
		t.Fatal("desktop service accepted a close answer from a foreign window")
	}
	if shown, err := service.Print(ctx); shown || err == nil {
		t.Fatalf("foreign print returned (%v, %v), want an error", shown, err)
	}
}

func TestLaunchRefusesUnlistedID(t *testing.T) {
	const allowed = "org.example.Allowed.desktop"
	ids := []string{allowed}
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main"}}, LaunchIDs: ids})
	ids[0] = "org.example.NotAllowed.desktop"
	window := openFixture(t, d, "main", "", nil)
	ctx := context.WithValue(t.Context(), application.WindowKey, window)
	s := newPageDesktop(d)
	var called []string
	s.launch = func(id string) error {
		called = append(called, id)
		return fs.ErrNotExist
	}
	for _, id := range []string{ids[0], "org.example.Allowed", "org.example.allowed.desktop", "./" + allowed} {
		if err := s.Launch(ctx, id); err == nil || errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unlisted ID %q got %v, want allow-list refusal", id, err)
		}
	}
	foreign := context.WithValue(t.Context(), application.WindowKey, &fakeWindow{options: window.options})
	if err := s.Launch(foreign, allowed); err == nil || len(called) != 0 {
		t.Fatalf("unlisted or foreign calls invoked launch: calls=%v foreign error=%v", called, err)
	}
	if err := s.Launch(ctx, allowed); !errors.Is(err, fs.ErrNotExist) || !slices.Equal(called, []string{allowed}) {
		t.Fatalf("allowed missing entry: error=%v calls=%v", err, called)
	}
	window.Close()
	if err := s.Launch(ctx, allowed); err == nil || len(called) != 1 {
		t.Fatalf("closed window invoked launch: calls=%v error=%v", called, err)
	}
}

func TestLaunchRejectsInvalidConfiguredIDs(t *testing.T) {
	for _, id := range []string{"", ".desktop", "App", "../App.desktop", `dir\App.desktop`, "bad\x00.desktop", "bad\n.desktop", "\xff.desktop"} {
		_, err := newDesktop(Options{ID: "org.example.fixture", Roles: []Role{{Name: "main"}}, LaunchIDs: []string{id}})
		if err == nil || !strings.Contains(err.Error(), "invalid desktop entry ID") {
			t.Errorf("invalid configured desktop entry ID %q: got %v, want launch ID validation error", id, err)
		}
	}
}

func TestSchemeOverrideReachesEveryWindow(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main"}, {Name: "editor"}, {Name: "preview"}}, Scheme: "light"})
	s := newPageDesktop(d)
	s.appearance = func(context.Context) (string, uint32) { return "#767676", 1 }
	first := openFixture(t, d, "main", "", nil)
	second := openFixture(t, d, "editor", "", nil)
	ctx := context.WithValue(t.Context(), application.WindowKey, first)
	check := func(w *fakeWindow, want string, changes int) {
		t.Helper()
		chrome, err := s.Chrome(context.WithValue(t.Context(), application.WindowKey, w))
		if err != nil || chrome.Scheme != want || chrome.Accent != "#767676" || len(w.scripts) != changes {
			t.Fatalf("%s: scheme=%q accent=%q changes=%v err=%v; want %q and %d changes",
				w.Name(), chrome.Scheme, chrome.Accent, w.scripts, err, want, changes)
		}
	}
	check(first, "light", 0)
	check(second, "light", 0)
	dark := "dark"
	foreign := context.WithValue(t.Context(), application.WindowKey, &fakeWindow{options: first.options})
	if err := s.SetScheme(foreign, &dark); err == nil {
		t.Fatal("foreign window set the scheme")
	}
	for _, invalid := range []string{"", "system", "Dark"} {
		if err := s.SetScheme(ctx, &invalid); err == nil {
			t.Errorf("accepted invalid page scheme %q", invalid)
		}
	}
	check(first, "light", 0)
	check(second, "light", 0)
	if err := s.SetScheme(ctx, &dark); err != nil {
		t.Fatal(err)
	}
	check(first, "dark", 1)
	check(second, "dark", 1)
	third := openFixture(t, d, "preview", "", nil)
	check(third, "dark", 0)
	s.appearance = func(context.Context) (string, uint32) { return "#767676", 2 }
	if err := s.SetScheme(ctx, nil); err != nil {
		t.Fatal(err)
	}
	check(first, "light", 2)
	check(second, "light", 2)
	check(third, "light", 1)
	first.Close()
	if err := s.SetScheme(ctx, &dark); err == nil {
		t.Fatal("closed window set the scheme")
	}
	if err := d.SetScheme("dark"); err != nil {
		t.Fatal(err)
	}
	if len(first.scripts) != 2 {
		t.Fatalf("closed window received a scheme change: %v", first.scripts)
	}
	check(second, "dark", 3)
	check(third, "dark", 2)
	_, err := newDesktop(Options{ID: "org.example.fixture", Roles: []Role{{Name: "main"}}, Scheme: "system"})
	if err == nil || !strings.Contains(err.Error(), "invalid desktop scheme") {
		t.Fatalf("invalid initial scheme: got %v, want scheme validation error", err)
	}
}

func TestNotifyRefusesForeignWindow(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "main"}}})
	owner := openFixture(t, d, "main", "", nil)
	calls := 0
	d.notify = func(context.Context, notificationIdentity, notificationRequest, func()) error {
		calls++
		return nil
	}
	service := newPageDesktop(d)
	req := notificationRequest{ID: "saved", Title: "Saved"}
	foreign := &fakeWindow{options: owner.options}
	err := service.Notify(context.WithValue(t.Context(), application.WindowKey, foreign), req)
	if err == nil || calls != 0 {
		t.Fatalf("foreign Notify: error=%v sender calls=%d, want refusal without dispatch", err, calls)
	}
	if err := service.Notify(context.WithValue(t.Context(), application.WindowKey, owner), req); err != nil || calls != 1 {
		t.Fatalf("role Notify: error=%v sender calls=%d, want one dispatch", err, calls)
	}
}

func TestDesktopWindowCommands(t *testing.T) {
	d := fixtureDesktop(t, Options{CSD: true, Roles: []Role{{Name: "editor", Many: true}}})
	window := openFixture(t, d, "editor", "one", nil)
	other := openFixture(t, d, "editor", "two", nil)
	ctx := context.WithValue(t.Context(), application.WindowKey, window)
	s := newPageDesktop(d)
	s.decorations = func() (string, string) { return ":close", "toggle-maximize" }
	var menuOwner application.Window
	s.showMenu = func(w application.Window) { menuOwner = w }
	chrome, err := s.Chrome(ctx)
	if err != nil || chrome.DoubleClick == nil || *chrome.DoubleClick != "toggleMaximize" || !chrome.NativeDoubleClick {
		t.Fatalf("GTK maximize action did not become a native page command: %+v, %v", chrome, err)
	}
	for _, command := range []windowCommand{{Kind: *chrome.DoubleClick}, {Kind: "minimize"}, {Kind: "windowMenu", X: 8, Y: 13}, {Kind: "close"}} {
		if err := s.Window(ctx, command); err != nil {
			t.Fatalf("window command %q failed: %v", command.Kind, err)
		}
	}
	if !window.maximised || !slices.Equal(window.raised, []string{"minimise"}) || menuOwner != window || window.closes != 1 {
		t.Fatalf("window command missing: maximised=%v raised=%v menu=%v closes=%d", window.maximised, window.raised, menuOwner == window, window.closes)
	}
	if other.maximised || len(other.raised) != 0 || other.closes != 0 {
		t.Fatal("a command changed another role window")
	}
}

func TestDesktopChooserOptions(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor"}}})
	window := openFixture(t, d, "editor", "", nil)
	ctx := context.WithValue(t.Context(), application.WindowKey, window)
	s := newPageDesktop(d)
	req := fileRequest{Title: "Choose", Directory: "/docs", Filename: "draft.txt"}
	var open application.OpenFileDialogOptions
	var save application.SaveFileDialogOptions
	s.openFile = func(options *application.OpenFileDialogOptions) (string, error) {
		open = *options
		return "/docs/open.txt", nil
	}
	s.saveFile = func(options *application.SaveFileDialogOptions) (string, error) { save = *options; return "", nil }
	if got, err := s.OpenFile(ctx, req); err != nil || got == nil || *got != "/docs/open.txt" {
		t.Fatalf("open chooser did not return its selection: %v, %v", got, err)
	}
	if got, err := s.SaveFile(ctx, req); err != nil || got != nil {
		t.Fatalf("cancelled save chooser did not return null: %v, %v", got, err)
	}
	if open.Window != window || open.Title != req.Title || open.Directory != req.Directory || !open.CanChooseFiles || open.CanChooseDirectories {
		t.Fatalf("wrong open chooser options: %+v", open)
	}
	if save.Window != window || save.Title != req.Title || save.Directory != req.Directory || save.Filename != req.Filename {
		t.Fatalf("wrong save chooser options: %+v", save)
	}
}

func TestDesktopWarnUsesWarning(t *testing.T) {
	d := fixtureDesktop(t, Options{Roles: []Role{{Name: "editor"}}})
	window := openFixture(t, d, "editor", "", nil)
	ctx := context.WithValue(t.Context(), application.WindowKey, window)
	s := newPageDesktop(d)
	var flags []bool
	s.showConfirm = func(_ context.Context, parent application.Window, request dialogRequest, warning bool) (dialogAnswer, error) {
		if parent != window || request.Title != "Confirm" || request.CancelLabel != "Cancel" {
			t.Fatalf("wrong confirmation owner or request: %+v", request)
		}
		flags = append(flags, warning)
		return affirm, nil
	}
	for _, call := range []func(context.Context, dialogRequest) (dialogAnswer, error){s.Ask, s.Warn} {
		if answer, err := call(ctx, dialogRequest{Title: "Confirm"}); answer != affirm || err != nil {
			t.Fatalf("confirmation answer = %q, %v", answer, err)
		}
	}
	if !slices.Equal(flags, []bool{false, true}) {
		t.Fatalf("ask and warn flags = %v, want [false true]", flags)
	}
}
