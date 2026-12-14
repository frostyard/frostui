package repocheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// myGoUI is MyGo's widget package.
const myGoUI = "github.com/egoist/mygo/ui"

// scopeMakers are the calls of MyGo's ui package that make a reactive
// scope: an effect, a memo, a part of the element tree or a window
// shortcut. Made in a component's body, the component owns it and it goes
// with the component. Made anywhere else, nothing owns it: it stays, and
// keeps running, until the window closes.
var scopeMakers = []string{
	"Watch", "WatchFunc", "Effect", "NewMemo", "NewMemoFunc",
	"Dynamic", "DynamicOn", "Show", "For", "Shortcut", "OnCleanup",
}

// handlerCalls are the methods and functions that take a function to run
// later, outside the component's body: an event handler, a timer, a post
// to the UI thread, a goroutine's work. Any method named On followed by a
// capital letter counts too (OnClick, OnChange, OnActivate, OnClose), and
// so does the function given to MyGo's own ui.Shortcut, which runs on a
// key press.
var handlerCalls = []string{"After", "Post", "Update", "AfterFunc"}

// handlerFields are the struct fields of the kit's own types (and MyGo's)
// that hold a function the kit runs on an event: Command.Run, Job.Run
// and Done, TrayItem.Click, and any field named On followed by a capital
// letter (Confirm.OnConfirm, Jobs.OnIdle).
var handlerFields = []string{"Run", "Done", "Click"}

// isOnName reports whether name is On followed by a capital letter.
func isOnName(name string) bool {
	return len(name) > 2 && strings.HasPrefix(name, "On") && name[2] >= 'A' && name[2] <= 'Z'
}

// scopeProblems checks one Go file of the kit against the rule that it
// never makes a reactive scope in a handler. MyGo 1.0 has no ui.Handle to
// pile up, as 0.x had; its matching risk is a scope nothing owns. A
// component's body owns the Watch, Dynamic or Shortcut it makes, and
// disposes it when the component goes. A handler (a click, a change, a
// timer, a post, a goroutine) runs outside any body, so a scope it makes
// is owned by nothing: each click adds another, which runs on every
// change of what it reads until the window closes.
//
// A handler is a function literal passed to a method named On…, to
// After, Post, Update, time.AfterFunc or ui.Shortcut, started with go, or given to a
// field named On…, Run, Done or Click (in a composite literal or an
// assignment). Only the handler's own body is read: a function literal
// inside it is a handler only by the same rule, since one passed on (a
// dialog's body given to Info.Show) runs as a view. It returns the
// number of handlers it saw and one line per scope made in one.
func scopeProblems(rel string, src []byte) (handlers int, problems []string, err error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution)
	if err != nil {
		return 0, nil, err
	}
	ui := ""
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return 0, nil, err
		}
		if p == myGoUI {
			ui = "ui"
			if imp.Name != nil {
				ui = imp.Name.Name
			}
		}
	}
	if ui == "" || ui == "_" {
		return 0, nil, nil
	}
	// maker returns the ui function a call makes a scope with, or "".
	maker := func(call *ast.CallExpr) string {
		fun := call.Fun
		switch f := fun.(type) {
		case *ast.IndexExpr:
			fun = f.X
		case *ast.IndexListExpr:
			fun = f.X
		}
		switch x := fun.(type) {
		case *ast.SelectorExpr:
			if p, ok := x.X.(*ast.Ident); ok && p.Name == ui && slices.Contains(scopeMakers, x.Sel.Name) {
				return x.Sel.Name
			}
		case *ast.Ident:
			if ui == "." && slices.Contains(scopeMakers, x.Name) {
				return x.Name
			}
		}
		return ""
	}
	// handlerLits finds the function literals the file passes as handlers.
	handlerLits := map[*ast.FuncLit]string{}
	mark := func(e ast.Expr, why string) {
		if lit, ok := e.(*ast.FuncLit); ok {
			handlerLits[lit] = why
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			name := ""
			switch f := x.Fun.(type) {
			case *ast.SelectorExpr:
				name = f.Sel.Name
			case *ast.Ident:
				name = f.Name
			}
			if maker(x) == "Shortcut" {
				// ui.Shortcut's function runs on a key press, outside
				// any body, like a click's.
				for _, a := range x.Args {
					mark(a, "a Shortcut")
				}
			} else if name == "OnCleanup" {
				// ui.OnCleanup's function runs as its owner goes: a
				// scope made there has no owner either.
				for _, a := range x.Args {
					mark(a, "an OnCleanup")
				}
			} else if isOnName(name) || slices.Contains(handlerCalls, name) {
				for _, a := range x.Args {
					mark(a, name)
				}
			}
		case *ast.GoStmt:
			mark(x.Call.Fun, "a goroutine")
		case *ast.KeyValueExpr:
			if k, ok := x.Key.(*ast.Ident); ok && (isOnName(k.Name) || slices.Contains(handlerFields, k.Name)) {
				mark(x.Value, "the field "+k.Name)
			}
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				if sel, ok := lhs.(*ast.SelectorExpr); ok && i < len(x.Rhs) &&
					(isOnName(sel.Sel.Name) || slices.Contains(handlerFields, sel.Sel.Name)) {
					mark(x.Rhs[i], "the field "+sel.Sel.Name)
				}
			}
		}
		return true
	})
	for lit, why := range handlerLits {
		handlers++
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				return false // a handler only by its own place
			case *ast.CallExpr:
				if m := maker(x); m != "" {
					problems = append(problems, fmt.Sprintf("%s: ui.%s in a function given to %s; a scope made outside a component's body is owned by nothing and runs until the window closes, so make it in the body", fset.Position(x.Pos()), m, why))
				}
			}
			return true
		})
	}
	slices.Sort(problems)
	return handlers, problems, nil
}

// TestKitMakesNoScopeInAHandler keeps the kit's reactive scopes in
// component bodies: no file of the kit, tests included, makes a Watch,
// memo, Dynamic, Show, For, Shortcut or cleanup in a handler
// (scopeProblems), where each event would add one that nothing disposes.
// It is MyGo 1.0's counterpart of the 0.x guard that kept ui.Handles out
// of views.
func TestKitMakesNoScopeInAHandler(t *testing.T) {
	root := repoRoot(t)
	files, handlers := 0, 0
	for _, f := range kitFiles(t, root) {
		src, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		n, problems, err := scopeProblems(f.rel, src)
		if err != nil {
			t.Fatalf("parse %s: %v", f.rel, err)
		}
		files++
		handlers += n
		for _, p := range problems {
			t.Error(p)
		}
	}
	t.Logf("%d files of the kit hold %d handlers", files, handlers)
	if files < 20 || handlers < 50 {
		t.Fatalf("saw %d handlers in %d files of the kit, too few: the check no longer finds the handlers", handlers, files)
	}
}

// TestScopeFixtures proves scopeProblems can fail: each fixture that makes
// a scope in a handler must be reported, and each that makes its scopes
// in a body, or passes a view on from a handler, must pass.
func TestScopeFixtures(t *testing.T) {
	fixtures := []struct {
		name, src string
		fail      bool
	}{
		{"a Watch made on a click", `package frostui
import "github.com/egoist/mygo/ui"
func View(src *ui.Signal[int]) {
	ui.Button("Make").OnClick(func() {
		ui.Watch(src.Get, func(int, int) {})
	})
}
`, true},
		{"a Dynamic made in a timer", `package frostui
import "github.com/egoist/mygo/ui"
func View() {
	ui.Current().After(1, func() { ui.Dynamic(func() {}) })
}
`, true},
		{"a Shortcut made in a post", `package frostui
import "github.com/egoist/mygo/ui"
func View(post func(func())) {
	post(func() {})
	ui.Current().Post(func() { ui.Shortcut(ui.Cmd, ui.KeyK, func() {}) })
}
`, true},
		{"a Watch made in a Shortcut", `package frostui
import "github.com/egoist/mygo/ui"
func View(s *ui.Signal[int]) {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { ui.Watch(s.Get, func(int, int) {}) })
}
`, true},
		{"a Dynamic made in a renamed Shortcut", `package frostui
import mui "github.com/egoist/mygo/ui"
func View() {
	mui.Shortcut(mui.Cmd, mui.KeyK, func() { mui.Dynamic(func() {}) })
}
`, true},
		{"a memo made in a goroutine", `package frostui
import "github.com/egoist/mygo/ui"
func Start(s *ui.Signal[int]) {
	go func() { _ = ui.NewMemo(s.Get) }()
}
`, true},
		{"a Show made in a command's Run", `package frostui
import "github.com/egoist/mygo/ui"
type Command struct{ Run func() }
func Commands() []Command {
	return []Command{{Run: func() { ui.Show(func() bool { return true }, func() {}, nil) }}}
}
`, true},
		{"a Watch made in an OnIdle assigned later", `package frostui
import "github.com/egoist/mygo/ui"
type Jobs struct{ OnIdle func() }
func Wire(q *Jobs, s *ui.Signal[int]) {
	q.OnIdle = func() { ui.Watch(s.Get, func(int, int) {}) }
}
`, true},
		{"a cleanup made in a cleanup", `package frostui
import "github.com/egoist/mygo/ui"
func View() {
	ui.OnCleanup(func() { ui.OnCleanup(func() {}) })
}
`, true},
		{"a renamed import", `package frostui
import mui "github.com/egoist/mygo/ui"
func View(s *mui.Signal[int]) {
	mui.Button("x").OnChange(func() { mui.WatchFunc(s.Get, func(int, int) {}, nil) })
}
`, true},
		{"a generic memo made on activate", `package frostui
import "github.com/egoist/mygo/ui"
func View(s *ui.Signal[[]int]) {
	ui.Button("x").OnActivate(func() { _ = ui.NewMemoFunc[[]int](s.Get, nil) })
}
`, true},
		{"scopes made in the body", `package frostui
import "github.com/egoist/mygo/ui"
func View(src *ui.Signal[int], open *ui.Signal[bool]) {
	ui.Watch(src.Get, func(int, int) {})
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { open.Set(true) })
	ui.Show(open.Get, func() {
		ui.Dynamic(func() { _ = src.Get() })
	}, nil)
	ui.Button("Open").OnClick(func() { open.Set(!open.Peek()) })
}
`, false},
		{"a view handed on from a handler runs as a view", `package frostui
import "github.com/egoist/mygo/ui"
type Info struct{}
func (i *Info) Show(title string, body func()) {}
func View(info *Info, open *ui.Signal[bool]) {
	ui.Button("Help").OnClick(func() {
		info.Show("Help", func() {
			ui.Show(open.Get, func() {}, nil)
		})
	})
}
`, false},
		{"a handler that only sets signals and calls the kit", `package frostui
import "github.com/egoist/mygo/ui"
func View(s *ui.Signal[int]) {
	ui.Button("x").OnClick(func() { s.Set(s.Peek() + 1) })
	ui.Current().After(1, func() { s.Set(0) })
}
`, false},
		{"a file without MyGo's ui", `package frostui
func View(on func(func())) {
	on(func() {})
}
`, false},
		{"the kit's own Shortcut, whose function is a view", `package frostui
import "github.com/egoist/mygo/ui"
func Shortcut(body func()) {}
func View(s *ui.Signal[int]) {
	Shortcut(func() { ui.Watch(s.Get, func(int, int) {}) })
}
`, false},
		{"the kit's own Watch, not MyGo's", `package frostui
import "github.com/egoist/mygo/ui"
func Watch() {}
func View() {
	ui.Button("x").OnClick(func() { Watch() })
}
`, false},
	}
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			_, problems, err := scopeProblems("fixture.go", []byte(fx.src))
			if err != nil {
				t.Fatalf("parse: %v\n%s", err, fx.src)
			}
			switch {
			case fx.fail && len(problems) == 0:
				t.Errorf("not reported:\n%s", fx.src)
			case !fx.fail && len(problems) > 0:
				t.Errorf("reported %q", problems)
			}
		})
	}
}
