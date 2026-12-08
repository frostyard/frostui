//go:build linux && cgo && !gtk3 && !server

package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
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

const monitorSource = "system_quit_linux.go"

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
	for _, problem := range productionMonitorWiring(fset, files) {
		t.Error(problem)
	}

	source, err := os.ReadFile(monitorSource)
	if err != nil {
		t.Fatal(err)
	}
	startupSource := strings.Replace(string(source), "package desktop\n", `package desktop

import "github.com/wailsapp/wails/v3/pkg/application"
`, 1)
	const startup = `
func (p *pageDesktop) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	go runSystemQuitMonitor(ctx, connectSystemQuitBus, time.Now, func(portalStateChange) {})
	return nil
}
`
	for _, tc := range []struct {
		name, mutant, method, receiver string
	}{
		{
			name: "rejects lifecycle hook in monitor file", mutant: startupSource + startup,
			method: "ServiceStartup", receiver: "pageDesktop",
		},
		{
			name: "rejects pointer alias startup hook",
			mutant: startupSource + "\ntype monitorHookPage = pageDesktop\n" +
				strings.Replace(startup, "*pageDesktop", "*monitorHookPage", 1),
			method: "ServiceStartup", receiver: "monitorHookPage",
		},
		{
			name: "rejects grouped alias value shutdown hook",
			mutant: string(source) + `
type (
	monitorHookPage = pageDesktop
)

func (p monitorHookPage) ServiceShutdown() error {
	go runSystemQuitMonitor(context.Background(), connectSystemQuitBus, time.Now, func(portalStateChange) {})
	return nil
}
`,
			method: "ServiceShutdown", receiver: "monitorHookPage",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := parser.ParseFile(fset, monitorSource, tc.mutant, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files[monitorSource] = file
			problems := productionMonitorWiring(fset, files)
			want := fmt.Sprintf("monitor method %s has receiver %s that does not name a type defined in the monitor file",
				tc.method, tc.receiver)
			if len(problems) != 1 || !strings.HasSuffix(problems[0], ": "+want) {
				t.Fatalf("lifecycle mutant: want %q, got %v", want, problems)
			}
			t.Log(problems[0])
		})
	}
}

func productionMonitorWiring(fset *token.FileSet, files map[string]*ast.File) []string {
	var problems []string
	monitor := files[monitorSource]
	if monitor == nil {
		return []string{"missing monitor source: " + monitorSource}
	}
	monitorTypes := make(map[string]bool)
	for _, decl := range monitor.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.TYPE {
			for _, spec := range gen.Specs {
				typ := spec.(*ast.TypeSpec)
				// Methods on aliases belong to the type named by the alias.
				monitorTypes[typ.Name.Name] = !typ.Assign.IsValid()
			}
		}
	}
	blocked := map[string]bool{"connectSystemQuitBus": true, "openSystemQuitBus": true}
	for name := range monitorTypes {
		blocked[name] = true
	}
	for _, decl := range monitor.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fn.Recv == nil {
			if fn.Name.Name != "init" {
				blocked[fn.Name.Name] = true
			}
		} else if receiver := receiverType(fn); !monitorTypes[receiver] {
			problems = append(problems, fmt.Sprintf("%s: monitor method %s has receiver %s that does not name a type defined in the monitor file",
				fset.Position(fn.Pos()), fn.Name.Name, receiver))
		}
	}
	for path, file := range files {
		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if path == monitorSource && (isFunc && fn.Name.Name != "init" || !isFunc && decl.(*ast.GenDecl).Tok != token.VAR) {
				continue
			}
			var adapterRefs map[*ast.Ident]bool
			if path == "native_linux.go" && isFunc {
				adapterRefs = nativeConnectorRefs(fn)
			}
			ast.Inspect(decl, func(node ast.Node) bool {
				if nativeConnectorAlias(path, node) {
					return false
				}
				id, ok := node.(*ast.Ident)
				if !ok || !blocked[id.Name] || adapterRefs[id] {
					return true
				}
				problems = append(problems, fmt.Sprintf("%s: production monitor wiring references %s",
					fset.Position(id.Pos()), id.Name))
				return true
			})
		}
	}
	return problems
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

func nativeConnectorRefs(fn *ast.FuncDecl) map[*ast.Ident]bool {
	if fn.Name.Name != "openSystemQuitBus" || fn.Recv != nil || fn.Body == nil ||
		!matchesSource(fn.Type, "func(ctx context.Context, receive func(*dbus.Message)) (sessionPortalBus, error)") {
		return nil
	}
	for _, stmt := range fn.Body.List {
		if matchesSource(stmt, "bus, connectErr := newPortalConnection(conn, receive)") {
			assignment := stmt.(*ast.AssignStmt)
			call := assignment.Rhs[0].(*ast.CallExpr)
			return map[*ast.Ident]bool{
				fn.Name: true, fn.Type.Results.List[0].Type.(*ast.Ident): true,
				call.Fun.(*ast.Ident): true,
			}
		}
	}
	return nil
}

func matchesSource(node ast.Node, want string) bool {
	var text bytes.Buffer
	return format.Node(&text, token.NewFileSet(), node) == nil && text.String() == want
}
