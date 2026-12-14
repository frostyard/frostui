package repocheck

import (
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pendingTag parks a file of the MyGo 0.x kit while the stacked
// mygo-1.0-part branches port the kit to MyGo 1.0 a few files at a time.
// A parked file builds only with the tag, which nothing sets, so the go
// tool, the linter and these guards see only the ported kit. The last part
// ports the last parked file and removes this file and both uses of
// pendingFile (kitFiles and exportedAPI).
const pendingTag = "mygo1pending"

// pendingFile reports whether a Go file's build constraint needs
// pendingTag: a file parked until its port lands.
func pendingFile(src []byte) bool {
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			return false
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return false
		}
		return !expr.Eval(func(tag string) bool { return tag != pendingTag })
	}
	return false
}

// pendingPath is pendingFile for the file at path. A file it cannot read
// is not parked, so the guard that reads it next reports the error.
func pendingPath(path string) bool {
	src, err := os.ReadFile(path)
	return err == nil && pendingFile(src)
}

// TestPendingFileNeedsTheTag proves pendingFile parks only a file that
// cannot build without pendingTag: an untagged file, a platform file and
// a file that merely names the tag in a comment stay in the guards.
func TestPendingFileNeedsTheTag(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{"//go:build mygo1pending\n\npackage frostui\n", true},
		{"//go:build (linux) && mygo1pending\n\npackage frostui\n", true},
		{"package frostui\n", false},
		{"//go:build linux\n\npackage frostui\n", false},
		{"//go:build linux || mygo1pending\n\npackage frostui\n", false},
		{"//go:build !mygo1pending\n\npackage frostui\n", false},
		{"// mygo1pending\n\npackage frostui\n", false},
		{"package frostui\n\n//go:build mygo1pending\n", false},
	} {
		if got := pendingFile([]byte(tc.src)); got != tc.want {
			t.Errorf("pendingFile(%q) = %v, want %v", tc.src, got, tc.want)
		}
	}
}

// pendingDecls counts what the parked files of the kit's packages export,
// for TestExportedAPIIsUnchanged's floor: the walk read them, and they are
// in the API again once ported.
func pendingDecls(t *testing.T, root string) int {
	t.Helper()
	n := 0
	for dir, pkg := range kitPackages {
		paths, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") || !pendingPath(path) {
				continue
			}
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			n += len(fileAPI(fset, pkg, file))
		}
	}
	return n
}
