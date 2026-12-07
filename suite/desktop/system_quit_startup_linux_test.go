//go:build linux && cgo && !gtk3 && !server

package desktop

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestProductionDoesNotStartTheMonitorYet(t *testing.T) {
	const child = "FROSTUI_TEST_DORMANT_MONITOR"
	if os.Getenv(child) != "1" {
		t.Run("wiring", assertNoProductionMonitorWiring)
		// Wails owns a process-global app and needs a bus for its
		// single-instance name. Neither should escape this test.
		test := "^" + t.Name() + "$"
		t.Run("runtime", func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", os.Args[0], "-test.run="+test)
			cmd.Env = append(os.Environ(), child+"=1")
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("isolated desktop startup: %v\n%s", err, output)
			}
		})
		return
	}

	var starts atomic.Int32
	connectSystemQuitBus = func(context.Context, func(*dbus.Message)) (sessionPortalBus, error) {
		starts.Add(1)
		return nil, errors.New("monitor bus disabled by startup guard")
	}
	d, err := New(Options{ID: "org.example.frostui.DormantMonitor"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.sink.close)
	// New returns only after startWails and its constructor hooks return.
	if got := starts.Load(); got != 0 {
		t.Fatalf("desktop.New started the session monitor %d time(s); want zero", got)
	}
}

func assertNoProductionMonitorWiring(t *testing.T) {
	const monitor = "system_quit_linux.go"
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string]*ast.File)
	fset := token.NewFileSet()
	for _, path := range paths {
		if !strings.HasSuffix(path, "_test.go") {
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files[path] = file
		}
	}
	blocked := map[string]bool{"connectSystemQuitBus": true, "openSystemQuitBus": true}
	for _, decl := range files[monitor].Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if typ, ok := spec.(*ast.TypeSpec); ok {
					blocked[typ.Name.Name] = true
				}
			}
		case *ast.FuncDecl:
			// A method on a private monitor type requires a reference to
			// that type or one of its constructors. Don't block unrelated
			// methods with the same name (e.g. Close).
			if d.Name.Name != "init" && (d.Recv == nil || !blocked[receiverType(d)]) {
				blocked[d.Name.Name] = true
			}
		}
	}
	for path, file := range files {
		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if path == monitor && (isFunc && fn.Name.Name != "init" || !isFunc && decl.(*ast.GenDecl).Tok != token.VAR) {
				continue
			}
			ast.Inspect(decl, func(node ast.Node) bool {
				if nativeConnectorAlias(path, node) {
					return false
				}
				id, ok := node.(*ast.Ident)
				if !ok || !blocked[id.Name] || isFunc && id == fn.Name {
					return true
				}
				if path == "native_linux.go" && isFunc && fn.Name.Name == "openSystemQuitBus" &&
					(id.Name == "newPortalConnection" || id.Name == "sessionPortalBus") {
					return true
				}
				t.Errorf("%s: production monitor wiring references %s", fset.Position(id.Pos()), id.Name)
				return true
			})
		}
	}
}

func receiverType(fn *ast.FuncDecl) string {
	expr := fn.Recv.List[0].Type
	if ptr, ok := expr.(*ast.StarExpr); ok {
		expr = ptr.X
	}
	id, _ := expr.(*ast.Ident)
	if id != nil {
		return id.Name
	}
	return ""
}

func nativeConnectorAlias(path string, node ast.Node) bool {
	spec, ok := node.(*ast.ValueSpec)
	if !ok || path != "native_linux.go" || len(spec.Names) != 1 || spec.Names[0].Name != "connectSystemQuitBus" ||
		spec.Type != nil || len(spec.Values) != 1 {
		return false
	}
	id, ok := spec.Values[0].(*ast.Ident)
	return ok && id.Name == "openSystemQuitBus"
}
