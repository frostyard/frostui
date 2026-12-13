package suite

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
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

// importProblems returns 1 line per import outside ADR-0015 decision 7.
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

// TestKitImportsOnlyWailsAndGodbus keeps every file of the module, tests and
// subpackages included, to ADR-0015 decision 7: the standard library, Wails
// v3, godbus and the suite's own packages, never MyGo, NSGo, the root module
// or workspaceui. The root's guard skips a nested go.mod; this holds the
// suite's side.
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
// other kits and a module that only shares a prefix.
func TestAllowedImport(t *testing.T) {
	for path, want := range map[string]bool{
		suiteModule: true, suiteModule + "/desktop": true,
		wailsModule + "/pkg/application": true, godbusModule: true,
		wailsModule + "-extras": false, "github.com/egoist/mygo/ui": false,
		"github.com/nsgo-dev/nsgo/ui": false, "github.com/frostyard/frostui": false,
		"github.com/frostyard/frostui/workspaceui": false, "golang.org/x/sys/unix": false,
	} {
		if got := allowedImport(path); got != want {
			t.Errorf("allowedImport(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestNestedPackageImportsAreGuarded proves the walk reaches a subpackage: a
// build-tagged fixture there still fails when it imports another kit.
func TestNestedPackageImportsAreGuarded(t *testing.T) {
	dir := t.TempDir()
	rel := "newpkg/unexpected.go"
	src := `//go:build ignore

package newpkg

import "github.com/frostyard/frostui/workspaceui"

func UnexpectedExport() {}
`
	writeFixtureSource(t, filepath.Join(dir, filepath.FromSlash(rel)), src)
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

// moduleRequireProblems checks the module line and the two direct
// requirements. Transitive dependencies may appear with // indirect.
func moduleRequireProblems(gomod []byte) []string {
	text := strings.ReplaceAll(string(gomod), "\r\n", "\n")
	var problems []string
	if !strings.HasPrefix(text, "module "+suiteModule+"\n") {
		problems = append(problems, fmt.Sprintf("go.mod does not declare module %s", suiteModule))
	}

	var direct []string
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		spec, comment, _ := strings.Cut(line, "//")
		fields := strings.Fields(spec)
		switch {
		case len(fields) == 0:
			continue
		case fields[0] == "require":
			fields = fields[1:]
			if len(fields) == 1 && fields[0] == "(" {
				inBlock = true
				continue
			}
		case inBlock && fields[0] == ")":
			inBlock = false
			continue
		case !inBlock:
			continue
		}
		if len(fields) == 2 && strings.TrimSpace(comment) != "indirect" {
			direct = append(direct, fields[0])
		}
	}
	slices.Sort(direct)
	if !slices.Equal(direct, []string{godbusModule, wailsModule}) {
		problems = append(problems, fmt.Sprintf("go.mod requires %q directly; the desktop core requires %s and %s directly", direct, wailsModule, godbusModule))
	}
	return problems
}

// TestModuleRequiresOnlyWailsAndGodbus checks the desktop dependencies.
func TestModuleRequiresOnlyWailsAndGodbus(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range moduleRequireProblems(data) {
		t.Error(problem)
	}
}

// TestWailsPinsMatch keeps the kit, gallery and browser runtime on the
// same release. The gallery's Go module can otherwise select a newer
// Wails than the fixtures built directly from the kit module.
func TestWailsPinsMatch(t *testing.T) {
	goPin := regexp.MustCompile(`(?m)^[ \t]*(?:require[ \t]+)?` + regexp.QuoteMeta(wailsModule) + `[ \t]+v([^ \t\r\n]+)[ \t\r]*$`)
	// Match the runtime entry under pnpm's root importer, which records
	// the selected version for this package, not the peer range.
	webPin := regexp.MustCompile(`(?m)^      '@wailsio/runtime':\r?
        specifier: [^\r\n]+\r?
        version: ([^ \t\r\n]+)\r?$`)
	readPin := func(path string, pattern *regexp.Regexp) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		matches := pattern.FindAllSubmatch(data, 2)
		if len(matches) != 1 {
			t.Fatalf("%s must record exactly one Wails pin", path)
		}
		return string(matches[0][1])
	}
	kit := readPin("go.mod", goPin)
	gallery := readPin("gallery/go.mod", goPin)
	runtime := readPin("web/pnpm-lock.yaml", webPin)
	if kit != gallery || kit != runtime {
		t.Fatalf("Wails pins differ: suite/go.mod = v%s, suite/gallery/go.mod = v%s, suite/web/pnpm-lock.yaml runtime = %s", kit, gallery, runtime)
	}
}

func TestModuleRequireProblemsFixture(t *testing.T) {
	module := "module " + suiteModule + "\n\ngo 1.27.4\n\n"
	wails := "require " + wailsModule + " v3.1.0\n"
	godbus := "require " + godbusModule + " v5.2.2\n"
	block := "require (\n\t" + wailsModule + " v3.1.0\n\t" + godbusModule + " v5.2.2"
	extra := "example.org/elsewhere v1.0.0\n"
	for text, want := range map[string]int{
		module + wails: 1,
		strings.ReplaceAll(module+block+"\n)\n", "\n", "\r\n"): 0,
		module + block + " // indirect\n)\n":                   1,
		module + block + "\n)\n":                               0,
		"module example.org/other\n" + block + "\n)\n":         1,
		"module example.org/other\r\n" + block + "\n)\n":       1,
		module:                                  1,
		module + godbus:                         1,
		module + wails + godbus:                 0,
		module + block + "\n\t" + extra + ")\n": 1,
		module + wails + godbus + "require " + extra: 1,
	} {
		if got := len(moduleRequireProblems([]byte(text))); got != want {
			t.Errorf("moduleRequireProblems(%q) reported %d problems, want %d", text, got, want)
		}
	}
}
