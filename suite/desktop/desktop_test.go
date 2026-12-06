package desktop

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestSecondLaunchArgs(t *testing.T) {
	var got []string
	options := Options{ID: "org.example.fixture", OnSecondLaunch: func(args []string) { got = args }}
	app := wailsOptions(options)
	if app.SingleInstance == nil || app.SingleInstance.UniqueID != options.ID ||
		app.Linux.ApplicationID != options.ID || app.Linux.ProgramName != options.ID {
		t.Fatalf("Wails identity differs from the explicit ID: %+v", app.SingleInstance)
	}
	want := []string{"launcher", "--choice", "with spaces", "", "--", "scheme:argument"}
	app.SingleInstance.OnSecondInstanceLaunch(application.SecondInstanceData{Args: want, WorkingDir: "/unused"})
	if !slices.Equal(got, want) {
		t.Fatalf("second launch args = %q, want %q", got, want)
	}

	withoutCallback := wailsOptions(Options{ID: options.ID})
	withoutCallback.SingleInstance.OnSecondInstanceLaunch(application.SecondInstanceData{Args: want})
}

func TestKitReadsNoEnvironment(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		envPackages := map[string]bool{}
		for _, imp := range file.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if name == "os" || name == "syscall" {
				if imp.Name != nil {
					name = imp.Name.Name
				}
				envPackages[name] = true
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			var name string
			switch expr := node.(type) {
			case *ast.SelectorExpr:
				if pkg, ok := expr.X.(*ast.Ident); ok && envPackages[pkg.Name] {
					name = expr.Sel.Name
				}
			case *ast.Ident:
				if envPackages["."] {
					name = expr.Name
				}
			}
			switch name {
			case "Getenv", "LookupEnv", "Environ", "ExpandEnv":
				t.Errorf("%s reads the environment via %s", path, name)
			}
			return true
		})
	}
}

func TestNewDesktopOptions(t *testing.T) {
	const id = "org.example.fixture"
	for _, tc := range []struct {
		name, want string
		options    Options
	}{
		{name: "empty ID", want: "desktop ID is required"},
		{name: "non-HTTP URL", want: "development URL must be an absolute HTTP or HTTPS URL",
			options: Options{ID: id, DevelopmentURL: "ftp://example.org/dev"}},
		{name: "duplicate roles", want: "duplicate desktop role",
			options: Options{ID: id, Roles: []Role{{Name: "owner"}, {Name: "owner"}}}},
		{name: "unknown owner", want: "closes with unknown role",
			options: Options{ID: id, Roles: []Role{{Name: "child", ClosesWith: "absent"}}}},
		{name: "many kept windows", want: "only one singleton desktop role",
			options: Options{ID: id, Roles: []Role{{Name: "editor", Many: true, KeepSize: true}}}},
		{name: "multiple kept roles", want: "only one singleton desktop role",
			options: Options{ID: id, Roles: []Role{{Name: "editor", KeepSize: true}, {Name: "preview", KeepSize: true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := newDesktop(tc.options); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("newDesktop error = %v, want %q", err, tc.want)
			}
		})
	}
	t.Run("singleton kept window", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "window.json")
		d, err := newDesktop(Options{
			ID:              id,
			DevelopmentURL:  "https://example.org/dev",
			Roles:           []Role{{Name: "owner", KeepSize: true}, {Name: "child", ClosesWith: "owner"}},
			WindowStatePath: path,
		})
		if err != nil {
			t.Fatal(err)
		}
		if d.keeper == nil || d.keeper.path != path || d.keeper.role.Name != "owner" {
			t.Fatal("valid singleton did not get the caller's window-state path")
		}
	})
}

func TestWebKitWorkarounds(t *testing.T) {
	const dmabuf = "WEBKIT_DISABLE_DMABUF_RENDERER=1"
	const skia = "WEBKIT_SKIA_ENABLE_CPU_RENDERING=1"
	for _, tc := range []struct {
		name    string
		options WebKitWorkarounds
		want    []string
	}{
		{"disabled", WebKitWorkarounds{}, nil},
		{"dmabuf", WebKitWorkarounds{DisableDMABUFRenderer: true}, []string{dmabuf}},
		{"skia", WebKitWorkarounds{EnableSKIACPURendering: true}, []string{skia}},
		{"both", WebKitWorkarounds{DisableDMABUFRenderer: true, EnableSKIACPURendering: true}, []string{dmabuf, skia}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var set []string
			if err := tc.options.apply(func(name, value string) error {
				set = append(set, name+"="+value)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			slices.Sort(set)
			if !slices.Equal(set, tc.want) {
				t.Fatalf("workarounds set %q, want %q", set, tc.want)
			}
		})
	}
}
