package suite

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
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

// importProblems checks one file against ADR-0015 decision 7's import rule
// and returns 1 line per import outside it.
func importProblems(rel string, src []byte) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), rel, src, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if !allowedImport(path) {
			problems = append(problems, fmt.Sprintf("%s imports %s; the suite may import only the standard library, Wails v3, godbus and its own packages", rel, path))
		}
	}
	return problems, nil
}

// TestKitImportsOnlyWailsAndGodbus keeps every file of the module, tests
// included, to ADR-0015 decision 7's imports: the standard library, Wails v3,
// godbus and the suite's own packages. An app that imports the suite takes no
// other requirement from it, and never MyGo, NSGo, the root module or
// workspaceui. It walks the whole module, so a subpackage is covered too.
//
// The root's guard already skips a directory with its own go.mod, and
// workspaceui's guard reads only its own directory, so the 2 older kits need
// no change for the separation; this test holds the suite's side of it.
func TestKitImportsOnlyWailsAndGodbus(t *testing.T) {
	files, err := moduleGoFiles(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 3 {
		t.Fatalf("found %d Go files in the module: %q", len(files), files)
	}
	for _, file := range files {
		src, err := os.ReadFile(file.path)
		if err != nil {
			t.Fatal(err)
		}
		problems, err := importProblems(file.rel, src)
		if err != nil {
			t.Fatalf("parse %s: %v", file.rel, err)
		}
		for _, problem := range problems {
			t.Error(problem)
		}
	}
}

// TestAllowedImport proves the rule accepts what it should and refuses the
// other kits, a module that only shares a prefix, and the repository's
// guards.
func TestAllowedImport(t *testing.T) {
	for path, want := range map[string]bool{
		"strings":                                   true,
		suiteModule:                                 true,
		suiteModule + "/desktop":                    true,
		wailsModule:                                 true,
		wailsModule + "/pkg/application":            true,
		godbusModule:                                true,
		wailsModule + "-extras":                     false,
		"github.com/egoist/mygo/ui":                 false,
		"github.com/nsgo-dev/nsgo/ui":               false,
		"github.com/frostyard/frostui":              false,
		"github.com/frostyard/frostui/workspaceui":  false,
		"github.com/frostyard/frostui/suite-extras": false,
		"golang.org/x/sys/unix":                     false,
	} {
		if got := allowedImport(path); got != want {
			t.Errorf("allowedImport(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestNestedPackageImportsAreGuarded proves the live guard's walk reaches a
// subpackage: a fixture file in a new package, kept out of the build by a
// build tag, still fails the import rule when it imports another kit.
func TestNestedPackageImportsAreGuarded(t *testing.T) {
	dir := t.TempDir()
	rel := "newpkg/unexpected.go"
	src := `//go:build ignore

package newpkg

import "github.com/frostyard/frostui/workspaceui"

func UnexpectedExport() {}
`
	writeFixtureTree(t, dir, map[string]string{rel: src})
	files, err := moduleGoFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].rel != rel {
		t.Fatalf("moduleGoFiles found %q, want %q", files, rel)
	}
	problems, err := importProblems(files[0].rel, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "workspaceui") {
		t.Fatalf("importProblems reported %q, want the workspaceui import", problems)
	}
}

// TestModuleRequiresNothingYet keeps go.mod dependency-free until the first
// part moves in: that part adds Wails v3 and godbus, and no other.
func TestModuleRequiresNothingYet(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "module "+suiteModule+"\n") {
		t.Errorf("go.mod does not declare module %s:\n%s", suiteModule, text)
	}
	if strings.Contains(text, "\nrequire ") || strings.Contains(text, "require (") {
		t.Errorf("go.mod requires a module directly, want none until the first part moves in:\n%s", text)
	}
}
