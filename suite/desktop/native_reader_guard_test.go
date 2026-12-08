package desktop

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestWindowsReaderHasNoProductionCaller(t *testing.T) {
	if err := checkWindowsReaderDormancy(os.DirFS(".")); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsReaderDormancyFixtures(t *testing.T) {
	const desktopFile = "desktop_windows.go"
	for _, fixture := range []struct {
		name   string
		file   string
		code   string
		symbol string
	}{
		{"direct_call", desktopFile, "func startReader() { _, _ = webViewOf(nil) }", "webViewOf"},
		{"indirect_hook", desktopFile, "var readHook = webViewOf", "webViewOf"},
		{"web_view_at_reference", desktopFile, "var readAtHook = webViewAt", "webViewAt"},
		{"guid_call", desktopFile, "func readInterfaceID() { _ = guid(\"9E8F0CF8-E670-4B5E-B2BC-73E061E3184C\") }", "guid"},
		{"non_exempt_wrapper", "native_windows.go", "func startReader() { _, _ = webViewOf(nil) }", "webViewOf"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			source, err := os.ReadFile(fixture.file)
			if err != nil {
				t.Fatal(err)
			}
			production := fstest.MapFS{fixture.file: {Data: []byte(string(source) + "\n" + fixture.code + "\n")}}
			err = checkWindowsReaderDormancy(production)
			want := "production reference to " + fixture.symbol
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("%s: got %v, want %q", fixture.file, err, want)
			}
			t.Log(err)
		})
	}
}

func checkWindowsReaderDormancy(source fs.FS) error {
	files, err := fs.ReadDir(source, ".")
	if err != nil {
		return err
	}
	guards := map[string]bool{"webViewOf": true, "webViewAt": true, "guid": true}
	positions := token.NewFileSet()
	var violations []error
	for _, entry := range files {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(positions, name, data, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if name == "native_windows.go" {
					if node.Recv != nil {
						violations = append(violations, fmt.Errorf("%s: method %s in the dormant reader file", positions.Position(node.Pos()), node.Name))
					} else if guards[node.Name.Name] {
						// Allow the three dormant declarations, including
						// the reader's own call from webViewOf to webViewAt.
						return false
					}
				}
			case *ast.Ident:
				if guards[node.Name] {
					violations = append(violations, fmt.Errorf("%s: production reference to %s", positions.Position(node.Pos()), node.Name))
				}
			}
			return true
		})
	}
	return errors.Join(violations...)
}
