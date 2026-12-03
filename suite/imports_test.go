package suite

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The modules, beside the standard library, that a file of the suite may
// import (ADR-0015 decision 7): the kit's own packages, Wails v3 and godbus,
// the last for the desktop's portals on Linux.
const (
	suiteModule  = "github.com/frostyard/frostui/suite"
	wailsModule  = "github.com/wailsapp/wails/v3"
	godbusModule = "github.com/godbus/dbus/v5"
)

// allowedModules are the third-party modules the suite may import. The root
// module and workspaceui are deliberately absent: they are other kits, and
// the suite shares no code with them.
var allowedModules = []string{wailsModule, godbusModule}

// allowedImport reports whether a file of the suite may import path: the
// standard library (no dot in the first path element), the suite's own
// packages, Wails v3 and godbus.
func allowedImport(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	if !strings.Contains(first, ".") {
		return true // standard library
	}
	if path == suiteModule || strings.HasPrefix(path, suiteModule+"/") {
		return true
	}
	for _, module := range allowedModules {
		if path == module || strings.HasPrefix(path, module+"/") {
			return true
		}
	}
	return false
}

// TestKitImportsOnlyWailsAndGodbus keeps every file of the module, tests
// included, to ADR-0015 decision 7's imports: the standard library, Wails v3,
// godbus and the suite's own packages. An app that imports the suite takes no
// other requirement from it, and never MyGo, NSGo, the root module or
// workspaceui.
//
// The root's guard already skips a directory with its own go.mod, and
// workspaceui's guard reads only its own directory, so the 2 older kits need
// no change for the separation; this test holds the suite's side of it.
func TestKitImportsOnlyWailsAndGodbus(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 2 {
		t.Fatalf("found %d Go files in the module's directory: %q", len(files), files)
	}
	for _, file := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if !allowedImport(path) {
				t.Errorf("%s imports %q, want only the standard library, Wails v3, godbus and the suite's own packages", file, path)
			}
		}
	}
}

// TestAllowedImport proves the rule accepts what it should and refuses the
// other kits, a module that only shares a prefix, and the repository's
// guards.
func TestAllowedImport(t *testing.T) {
	for path, want := range map[string]bool{
		"strings":                                         true,
		"go/ast":                                          true,
		suiteModule:                                       true,
		suiteModule + "/desktop":                          true,
		suiteModule + "/bridge":                           true,
		wailsModule:                                       true,
		wailsModule + "/pkg/application":                  true,
		godbusModule:                                      true,
		godbusModule + "/pkg/prop":                        true,
		wailsModule + "-extras":                           false,
		godbusModule + "-extras":                          false,
		"github.com/egoist/mygo/ui":                       false,
		"github.com/nsgo-dev/nsgo/ui":                     false,
		"github.com/frostyard/frostui":                    false,
		"github.com/frostyard/frostui/workspaceui":        false,
		"github.com/frostyard/frostui/suite-extras":       false,
		"github.com/frostyard/frostui/internal/repocheck": false,
		"golang.org/x/sys/unix":                           false,
	} {
		if got := allowedImport(path); got != want {
			t.Errorf("allowedImport(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestModuleRequiresNothingYet keeps go.mod dependency-free until the first
// part moves in: the module takes Wails v3 and godbus with that part, and no
// app that imports the suite downloads a module before it does.
func TestModuleRequiresNothingYet(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	var direct []string
	inBlock := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "require (":
			inBlock = true
			continue
		case line == ")":
			inBlock = false
			continue
		case strings.HasPrefix(line, "require "):
			line = strings.TrimPrefix(line, "require ")
		case !inBlock:
			continue
		}
		if line == "" || strings.HasPrefix(line, "//") || strings.HasSuffix(line, "// indirect") {
			continue
		}
		direct = append(direct, strings.Fields(line)[0])
	}
	if len(direct) != 0 {
		t.Errorf("go.mod requires %q directly, want none until the first part moves in", direct)
	}
	if !slices.Contains(strings.Split(string(data), "\n"), "module "+suiteModule) {
		t.Errorf("go.mod does not declare module %s", suiteModule)
	}
}
