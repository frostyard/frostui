package repocheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// fieldReaders are the reflect calls that reach into a struct's fields.
// The kit uses MyGo through its exported API only: a field of one of
// MyGo's types, read this way, would change or vanish with a MyGo bump
// and nothing would fail to build.
var fieldReaders = map[string]bool{
	"Field": true, "FieldByName": true, "FieldByNameFunc": true,
	"FieldByIndex": true, "FieldByIndexErr": true, "NumField": true,
}

// fieldProblems returns one line for each place a non-test file of the
// kit reads a struct's fields by reflection, or takes an offset with
// unsafe.Offsetof.
func fieldProblems(rel string, src []byte) ([]string, error) {
	if strings.HasSuffix(rel, "_test.go") {
		return nil, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, rel, src, 0)
	if err != nil {
		return nil, err
	}
	var problems []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if fieldReaders[n.Sel.Name] && importsPackage(file, "reflect") {
				problems = append(problems, fmt.Sprintf("%s: %s reads a struct's fields by reflection; use MyGo's exported API", fset.Position(n.Pos()), n.Sel.Name))
			}
			if x, ok := n.X.(*ast.Ident); ok && x.Name == "unsafe" && n.Sel.Name == "Offsetof" {
				problems = append(problems, fmt.Sprintf("%s: unsafe.Offsetof reaches into a struct's layout; use MyGo's exported API", fset.Position(n.Pos())))
			}
		}
		return true
	})
	return problems, nil
}

// importsPackage reports whether file imports the package at path.
func importsPackage(file *ast.File, path string) bool {
	for _, imp := range file.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == path {
			return true
		}
	}
	return false
}

// TestKitReadsNoFieldByReflection keeps the kit on MyGo's exported API: no
// file of the kit outside its tests reads a struct's fields by reflection
// or its layout with unsafe, as reading a field of a private MyGo type
// would. text.go's reflect use, which reads only a value's kind and
// string, passes.
func TestKitReadsNoFieldByReflection(t *testing.T) {
	root := repoRoot(t)
	checked := 0
	for _, f := range kitFiles(t, root) {
		src, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		problems, err := fieldProblems(f.rel, src)
		if err != nil {
			t.Fatalf("parse %s: %v", f.rel, err)
		}
		if !strings.HasSuffix(f.rel, "_test.go") {
			checked++
		}
		for _, problem := range problems {
			t.Error(problem)
		}
	}
	if checked < 20 {
		t.Fatalf("checked %d files of the kit, too few", checked)
	}
}

// TestKitFieldFixtures proves fieldProblems can fail.
func TestKitFieldFixtures(t *testing.T) {
	fixtures := []struct {
		name, rel, src string
		fail           bool
	}{
		{"a field read by name", "sourcelist.go", `package frostui
import "reflect"
func f(e any) bool { return reflect.ValueOf(e).FieldByName("header").Bool() }`, true},
		{"fields walked by index", "sourcelist.go", `package frostui
import "reflect"
func f(e any) { v := reflect.ValueOf(e); for i := 0; i < v.NumField(); i++ { _ = v.Field(i) } }`, true},
		{"an offset taken", "list.go", `package frostui
import "unsafe"
type s struct{ a, b int }
var off = unsafe.Offsetof(s{}.b)`, true},
		{"a value's kind and string", "text.go", `package frostui
import "reflect"
func f(v any) string { if reflect.TypeOf(v).Kind() == reflect.String { return reflect.ValueOf(v).String() }; return "" }`, false},
		{"a method named Field without reflect", "form.go", `package frostui
type form struct{}
func (form) Field(int) {}
func f() { form{}.Field(1) }`, false},
		{"a test reading fields", "sourcelist_test.go", `package frostui
import "reflect"
func f(e any) bool { return reflect.ValueOf(e).FieldByName("header").Bool() }`, false},
	}
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			problems, err := fieldProblems(fx.rel, []byte(fx.src))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			switch {
			case fx.fail && len(problems) == 0:
				t.Errorf("%s was not reported", fx.name)
			case !fx.fail && len(problems) > 0:
				t.Errorf("%s was reported: %q", fx.name, problems)
			}
		})
	}
}
