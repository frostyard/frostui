package desktop

import (
	"context"
	"os"
	"reflect"
	"regexp"
	"slices"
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
	if shown, err := service.Print(ctx); shown || err == nil {
		t.Fatalf("foreign print returned (%v, %v), want an error", shown, err)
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
