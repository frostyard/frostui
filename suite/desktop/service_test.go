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
	service := &pageDesktop{desktop: d}
	if err := service.Window(ctx, windowCommand{Kind: "close"}); err == nil {
		t.Fatal("desktop service accepted a foreign window")
	}
	if shown, err := service.Print(ctx); shown || err == nil {
		t.Fatalf("foreign print returned (%v, %v), want an error", shown, err)
	}
}
