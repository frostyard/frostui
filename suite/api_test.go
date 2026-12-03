package suite

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite api.txt from the module's source")

// apiFile pins the module's exported API, one declaration per line, sorted,
// as the root module's internal/repocheck/testdata/api.txt does. It is empty
// while the module exports nothing; the first part to move in writes its
// lines here in the same change. Each line is qualified by its package's
// path from the module root, so a declaration in "suite/desktop" cannot
// collide with one of the same name in "suite/jobs".
const apiFile = "api.txt"

// moduleFile is one Go file of the suite module: rel is its slash path from
// the module root.
type moduleFile struct {
	rel, path string
}

// moduleGoFiles walks the whole module, so a guard covers its subpackages
// too. It skips what the go tool skips and the guards must not read: dot and
// underscore directories, testdata, vendor, a nested module and node_modules.
func moduleGoFiles(root string) ([]moduleFile, error) {
	var files []moduleFile
	err := filepath.WalkDir(root, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if filePath == root {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "testdata" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(filePath, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(rel, ".go") {
			files = append(files, moduleFile{rel: rel, path: filePath})
		}
		return nil
	})
	return files, err
}

// packagePath is a file's package as api.txt names it: the suite module's
// own package for a root file, else the package's path from the module root.
func packagePath(rel string) string {
	if dir := path.Dir(rel); dir != "." {
		return "suite/" + dir
	}
	return "suite"
}

// exportedAPI lists what the module's packages export: every exported
// function, method, type, struct field, interface method, constant and
// variable, with its type and without parameter names, one per line,
// sorted, each qualified by its package's path. It reads the non-test files
// only, whatever their build tags.
func exportedAPI(root string) ([]string, error) {
	files, err := moduleGoFiles(root)
	if err != nil {
		return nil, err
	}
	var lines []string
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f.rel, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f.path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		lines = append(lines, fileAPI(fset, packagePath(f.rel), file)...)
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

// writeFixtureTree writes files, keyed by slash path, under root.
func writeFixtureTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		filePath := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filePath, []byte(body), 0o644); err != nil { //nolint:gosec // a temporary fixture
			t.Fatal(err)
		}
	}
}

// TestSuiteExportedAPIFixture proves the pin reports a new export in a root
// file and in a subpackage's, qualified by their package, on the same
// comparison path the real test uses.
func TestSuiteExportedAPIFixture(t *testing.T) {
	dir := t.TempDir()
	writeFixtureTree(t, dir, map[string]string{
		"fixture.go":           "package suite\n\nfunc Exported() {}\n\nfunc unexported() {}\n",
		"newpkg/unexpected.go": "//go:build ignore\n\npackage newpkg\n\nfunc UnexpectedExport() {}\n",
	})
	got, err := exportedAPI(dir)
	if err != nil {
		t.Fatal(err)
	}
	removed, added := compareAPI(nil, got)
	if len(removed) != 0 {
		t.Fatalf("compareAPI reported removed %q, want none", removed)
	}
	want := []string{"func suite.Exported()", "func suite/newpkg.UnexpectedExport()"}
	if !slices.Equal(added, want) {
		t.Fatalf("compareAPI reported added %q, want %q", added, want)
	}
}

// TestModuleGoFilesSkipsWhatTheGoToolSkips keeps the walk to the module's
// Go files: testdata, vendor, a nested module, node_modules and dot or
// underscore directories are not read, and a subpackage's file is.
func TestModuleGoFilesSkipsWhatTheGoToolSkips(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{}
	for _, rel := range []string{"go.mod", "doc.go", "doc_test.go", "newpkg/unexpected.go", "testdata/t.go",
		"vendor/v.go", "nested/go.mod", "nested/n.go", "web/node_modules/m/m.go", "web/index.ts", ".git/g.go", "_skip/s.go"} {
		files[rel] = "package x\n"
	}
	writeFixtureTree(t, root, files)
	found, err := moduleGoFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range found {
		got = append(got, f.rel)
	}
	if want := "doc.go,doc_test.go,newpkg/unexpected.go"; strings.Join(got, ",") != want {
		t.Errorf("moduleGoFiles = %q, want %q", got, want)
	}
}
