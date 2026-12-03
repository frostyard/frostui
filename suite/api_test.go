package suite

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite api.txt from the module's source")

// apiFile pins the module's exported API, one declaration per line, sorted,
// as the root module's internal/repocheck/testdata/api.txt does. It is empty
// while the module exports nothing; the first part to move in writes its
// lines here in the same change.
const apiFile = "api.txt"

// exportedAPI lists what the packages in dir export: every exported
// function, method, type, struct field, interface method, constant and
// variable, with its type and without parameter names, one per line,
// sorted. It reads the non-test files only, whatever their build tags.
func exportedAPI(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var lines []string
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		lines = append(lines, fileAPI(fset, file.Name.Name, file)...)
	}
	slices.Sort(lines)
	return lines, nil
}

// fileAPI lists the exported declarations of one file.
func fileAPI(fset *token.FileSet, pkg string, file *ast.File) []string {
	var lines []string
	add := func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv == nil {
				add("func %s.%s%s", pkg, d.Name.Name, signature(fset, d.Type))
				continue
			}
			recv := d.Recv.List[0].Type
			if !ast.IsExported(baseType(recv)) {
				continue
			}
			add("method (%s) %s.%s%s", node(fset, recv), pkg, d.Name.Name, signature(fset, d.Type))
		case *ast.GenDecl:
			var lastType ast.Expr
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !s.Name.IsExported() {
						continue
					}
					name := pkg + "." + s.Name.Name
					tparams := ""
					if s.TypeParams != nil {
						var params []string
						for _, f := range s.TypeParams.List {
							var names []string
							for _, n := range f.Names {
								names = append(names, n.Name)
							}
							params = append(params, strings.Join(names, ", ")+" "+node(fset, f.Type))
						}
						tparams = "[" + strings.Join(params, ", ") + "]"
					}
					switch tt := s.Type.(type) {
					case *ast.StructType:
						add("type %s%s struct", name, tparams)
						for _, f := range tt.Fields.List {
							if len(f.Names) == 0 {
								if ast.IsExported(baseType(f.Type)) {
									add("embed %s %s", name, node(fset, f.Type))
								}
								continue
							}
							for _, n := range f.Names {
								if n.IsExported() {
									add("field %s.%s %s", name, n.Name, node(fset, f.Type))
								}
							}
						}
					case *ast.InterfaceType:
						add("type %s%s interface", name, tparams)
						for _, m := range tt.Methods.List {
							for _, n := range m.Names {
								add("imethod %s.%s%s", name, n.Name, signature(fset, m.Type.(*ast.FuncType)))
							}
							if len(m.Names) == 0 {
								add("imethod %s %s", name, node(fset, m.Type))
							}
						}
					default:
						assign := " "
						if s.Assign.IsValid() {
							assign = " = "
						}
						add("type %s%s%s%s", name, tparams, assign, node(fset, s.Type))
					}
				case *ast.ValueSpec:
					if d.Tok == token.CONST && s.Type == nil && len(s.Values) == 0 {
						// An implicit repetition: the spec takes the type of
						// the last one that named it.
					} else {
						lastType = s.Type
					}
					for i, n := range s.Names {
						if !n.IsExported() {
							continue
						}
						kind := strings.ToLower(d.Tok.String())
						switch {
						case lastType != nil:
							add("%s %s.%s %s", kind, pkg, n.Name, node(fset, lastType))
						case i < len(s.Values):
							v := s.Values[i]
							if lit, ok := v.(*ast.CompositeLit); ok && lit.Type != nil {
								add("%s %s.%s %s", kind, pkg, n.Name, node(fset, lit.Type))
							} else {
								add("%s %s.%s = %s", kind, pkg, n.Name, node(fset, v))
							}
						default:
							add("%s %s.%s", kind, pkg, n.Name)
						}
					}
				}
			}
		}
	}
	return lines
}

// signature prints a function type without its parameter and result names:
// renaming a parameter changes no caller.
func signature(fset *token.FileSet, ft *ast.FuncType) string {
	strip := func(fl *ast.FieldList) *ast.FieldList {
		if fl == nil {
			return nil
		}
		out := &ast.FieldList{}
		for _, f := range fl.List {
			for range max(1, len(f.Names)) {
				out.List = append(out.List, &ast.Field{Type: f.Type})
			}
		}
		return out
	}
	s := node(fset, &ast.FuncType{TypeParams: ft.TypeParams, Params: strip(ft.Params), Results: strip(ft.Results)})
	return strings.TrimPrefix(s, "func")
}

// baseType is the name of a type expression's named type: T for T, *T, T[P]
// and pkg.T.
func baseType(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return baseType(t.X)
	case *ast.IndexExpr:
		return baseType(t.X)
	case *ast.IndexListExpr:
		return baseType(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

// node prints n on one line.
func node(fset *token.FileSet, n any) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, n); err != nil {
		return fmt.Sprintf("<%v>", err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// apiLines splits a pinned API file into its lines: an empty file pins
// nothing.
func apiLines(data string) []string {
	text := strings.TrimSuffix(data, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// compareAPI returns the pinned lines the source no longer has and the lines
// it gained: the 2 cases an API change is read as.
func compareAPI(want, got []string) (removed, added []string) {
	for _, line := range want {
		if !slices.Contains(got, line) {
			removed = append(removed, line)
		}
	}
	for _, line := range got {
		if !slices.Contains(want, line) {
			added = append(added, line)
		}
	}
	return removed, added
}

// TestSuiteExportedAPIIsUnchanged pins the module's exported API to api.txt.
// An added line is a minor change; a removed or changed line breaks callers
// and needs a major version (a minor one while the module is v0), with the
// spec updated in the same change (AGENTS.md, "API stability"). After a
// deliberate change, rewrite the file with
//
//	go test ./suite -run TestSuiteExportedAPIIsUnchanged -update
func TestSuiteExportedAPIIsUnchanged(t *testing.T) {
	got, err := exportedAPI(".")
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(apiFile, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil { //nolint:gosec // a tracked text file
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(apiFile)
	if err != nil {
		t.Fatal(err)
	}
	removed, added := compareAPI(apiLines(string(data)), got)
	for _, line := range removed {
		t.Errorf("removed or changed (breaks callers: a major version, or a minor one in v0, with the spec): %s", line)
	}
	for _, line := range added {
		t.Errorf("added (a minor version): %s", line)
	}
	if len(removed)+len(added) > 0 {
		t.Log("after a deliberate API change: go test ./suite -run TestSuiteExportedAPIIsUnchanged -update")
	}
}

// TestSuiteExportedAPIFixture proves the pin reports a new export on the
// same path the real test uses: a fixture with one exported function,
// compared with an empty pin, must report exactly that line as added.
func TestSuiteExportedAPIFixture(t *testing.T) {
	dir := t.TempDir()
	src := `package suite

// Exported is the fixture's export: the API pin must report it.
func Exported() {}

func unexported() {}
`
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(src), 0o644); err != nil { //nolint:gosec // a temporary fixture
		t.Fatal(err)
	}
	got, err := exportedAPI(dir)
	if err != nil {
		t.Fatal(err)
	}
	removed, added := compareAPI(nil, got)
	if len(removed) != 0 {
		t.Fatalf("compareAPI reported removed %q, want none", removed)
	}
	if len(added) != 1 || !strings.HasPrefix(added[0], "func suite.Exported(") {
		t.Fatalf("compareAPI reported added %q, want the fixture's func suite.Exported", added)
	}
}

// TestAPILinesOfAnEmptyPin keeps an empty api.txt at no lines, not one
// empty declaration.
func TestAPILinesOfAnEmptyPin(t *testing.T) {
	for data, want := range map[string]int{"": 0, "\n": 0, "func suite.F()\n": 1} {
		if got := len(apiLines(data)); got != want {
			t.Errorf("apiLines(%q) returned %d lines, want %d", data, got, want)
		}
	}
}
