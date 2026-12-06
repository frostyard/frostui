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

func TestWebKitWorkarounds(t *testing.T) {
	var set []string
	setenv := func(name, value string) error {
		set = append(set, name+"="+value)
		return nil
	}
	if err := (WebKitWorkarounds{}).apply(setenv); err != nil || len(set) != 0 {
		t.Fatalf("zero workarounds set %v: %v", set, err)
	}
	if err := (WebKitWorkarounds{EnableSKIACPURendering: true}).apply(setenv); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(set, []string{"WEBKIT_SKIA_ENABLE_CPU_RENDERING=1"}) {
		t.Fatalf("explicit workaround set %v", set)
	}
}
