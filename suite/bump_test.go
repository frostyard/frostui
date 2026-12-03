//go:build !windows

package suite

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// bumpScript is the release command under test, relative to the suite
// directory. The fixture copies it into a temporary repository, so the real
// repository is never read for its status, tagged or pushed.
const bumpScript = "../scripts/bump-suite.sh"

// The fixture's mock commands. Each appends its call to $MOCK_LOG, and the
// MOCK_* variables decide what it answers, so a test can prove that no
// failed check reaches git tag or git push.
const (
	mockGit = `#!/bin/sh
printf 'git %s\n' "$*" >> "$MOCK_LOG"
case "$1" in
status)
	printf '%s' "${MOCK_STATUS:-}"
	;;
rev-parse)
	case "$2" in
	HEAD) printf '%s\n' "${MOCK_HEAD:-abc}" ;;
	origin/main) printf '%s\n' "${MOCK_ORIGIN:-abc}" ;;
	*) exit 1 ;;
	esac
	;;
tag)
	case "$2" in
	--list) printf '%s' "${MOCK_TAGS:-}" ;;
	*) exit 0 ;;
	esac
	;;
push)
	exit "${MOCK_PUSH_STATUS:-0}"
	;;
esac
exit 0
`

	mockMake = `#!/bin/sh
printf 'make %s\n' "$*" >> "$MOCK_LOG"
exit "${MOCK_MAKE_STATUS:-0}"
`

	mockSVU = `#!/bin/sh
printf 'svu %s\n' "$*" >> "$MOCK_LOG"
printf '%s\n' "${MOCK_SVU_NEXT:-}"
`
)

// bumpFixture is an isolated repository holding a copy of the bump script,
// a web package manifest and changelog, and the mock commands.
type bumpFixture struct {
	root string
	log  string
}

// newBumpFixture writes the fixture with the given package.json version and
// changelog text.
func newBumpFixture(t *testing.T, packageVersion, changelog string) *bumpFixture {
	t.Helper()
	root := t.TempDir()
	f := &bumpFixture{root: root, log: filepath.Join(root, "calls.log")}
	for _, dir := range []string{"scripts", "suite/web", "mock"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile(bumpScript)
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(root, "scripts", "bump-suite.sh"), string(script))
	writeFixtureFile(t, filepath.Join(root, "suite", "web", "package.json"),
		`{"name":"@frostyard/frostui","version":"`+packageVersion+`"}`+"\n")
	writeFixtureFile(t, filepath.Join(root, "suite", "web", "CHANGELOG.md"), changelog)
	for name, body := range map[string]string{"git": mockGit, "make": mockMake, "svu": mockSVU} {
		writeFixtureFile(t, filepath.Join(f.root, "mock", name), body)
	}
	return f
}

// writeFixtureFile writes one executable fixture file.
func writeFixtureFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil { //nolint:gosec // a temporary fixture command
		t.Fatal(err)
	}
}

// run executes the copied bump script with the mocks first on PATH. The
// script's own GIT, MAKE and SVU then resolve to them.
func (f *bumpFixture) run(t *testing.T, env map[string]string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", filepath.Join(f.root, "scripts", "bump-suite.sh"))
	cmd.Dir = f.root
	cmd.Env = append(os.Environ(),
		"PATH="+filepath.Join(f.root, "mock")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"MOCK_LOG="+f.log,
	)
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// calls returns the calls the mocks recorded, one per line.
func (f *bumpFixture) calls(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// assertNoTagOrPush fails when a mock saw git tag or git push: no check
// that failed may reach publication.
func (f *bumpFixture) assertNoTagOrPush(t *testing.T) {
	t.Helper()
	calls := f.calls(t)
	for _, forbidden := range []string{"git tag -a", "git push"} {
		if strings.Contains(calls, forbidden) {
			t.Errorf("the failed bump ran %q: %s", forbidden, calls)
		}
	}
}

// assertInOrder fails unless each call appears, in the given order.
func (f *bumpFixture) assertInOrder(t *testing.T, calls ...string) {
	t.Helper()
	log := f.calls(t)
	last := -1
	for _, call := range calls {
		index := strings.Index(log, call)
		if index < 0 {
			t.Fatalf("the calls have no %q: %s", call, log)
		}
		if index < last {
			t.Fatalf("%q came before an earlier call: %s", call, log)
		}
		last = index
	}
}

// The fixture's changelog, at the version most refusals use.
const fixtureChangelog = "# Changelog\n\n## 0.8.0 (2026-12-03)\n\n- Moved.\n"

// TestBumpSuiteRefusesToTag holds VERSION, the tree, main, the version
// parity and the checks' result, and proves that no failed one reaches a
// tag or a push.
func TestBumpSuiteRefusesToTag(t *testing.T) {
	for _, tc := range []struct {
		name, packageVersion, changelog string
		env                             map[string]string
		want                            string
	}{
		{
			name:           "a dirty tree",
			packageVersion: "0.8.0",
			changelog:      fixtureChangelog,
			env:            map[string]string{"MOCK_STATUS": "M Makefile", "VERSION": "suite/v0.8.0"},
			want:           "not clean",
		},
		{
			name:           "a HEAD that is not origin/main",
			packageVersion: "0.8.0",
			changelog:      fixtureChangelog,
			env:            map[string]string{"MOCK_HEAD": "aaa", "MOCK_ORIGIN": "bbb", "VERSION": "suite/v0.8.0"},
			want:           "is not origin/main",
		},
		{
			name:           "a version that differs from package.json",
			packageVersion: "0.8.0",
			changelog:      fixtureChangelog,
			env:            map[string]string{"VERSION": "suite/v0.8.1"},
			want:           "does not match suite/web/package.json",
		},
		{
			name:           "a version that differs from the changelog",
			packageVersion: "0.8.0",
			changelog:      "# Changelog\n\n## 0.7.0 (2026-11-10)\n",
			env:            map[string]string{"VERSION": "suite/v0.8.0"},
			want:           "does not match suite/web/CHANGELOG.md",
		},
		{
			name:           "no first VERSION and no suite tag",
			packageVersion: "0.8.0",
			changelog:      fixtureChangelog,
			env:            map[string]string{},
			want:           "name the first one",
		},
		{
			name:           "a failing suite-check",
			packageVersion: "0.8.0",
			changelog:      fixtureChangelog,
			env:            map[string]string{"VERSION": "suite/v0.8.0", "MOCK_MAKE_STATUS": "1"},
			want:           "suite-check failed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newBumpFixture(t, tc.packageVersion, tc.changelog)
			out, err := f.run(t, tc.env)
			if err == nil {
				t.Fatalf("the bump passed, want a refusal containing %q: %s", tc.want, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("the refusal %q does not contain %q", out, tc.want)
			}
			f.assertNoTagOrPush(t)
		})
	}
}

// TestBumpSuiteTagsAndPushesAfterChecks proves the command tags the version
// and pushes it, with make suite-check before both.
func TestBumpSuiteTagsAndPushesAfterChecks(t *testing.T) {
	f := newBumpFixture(t, "0.8.0", fixtureChangelog)
	out, err := f.run(t, map[string]string{"VERSION": "suite/v0.8.0"})
	if err != nil {
		t.Fatalf("the bump failed: %v\n%s", err, out)
	}
	f.assertInOrder(t,
		"make --no-print-directory suite-check",
		"git tag -a suite/v0.8.0",
		"git push origin suite/v0.8.0",
	)
}

// TestBumpSuiteDerivesTheNextVersion proves that after the first tag the
// version is svu's next one over the suite/v* tags and the suite/ commits,
// with the root's v* series left alone.
func TestBumpSuiteDerivesTheNextVersion(t *testing.T) {
	next := "# Changelog\n\n## 0.9.0 (2026-12-10)\n"
	f := newBumpFixture(t, "0.9.0", next)
	out, err := f.run(t, map[string]string{
		"MOCK_TAGS":     "suite/v0.8.0\n",
		"MOCK_SVU_NEXT": "suite/v0.9.0",
	})
	if err != nil {
		t.Fatalf("the bump failed: %v\n%s", err, out)
	}
	f.assertInOrder(t,
		"svu next --prefix suite/v --pattern suite/v* --directory suite",
		"make --no-print-directory suite-check",
		"git tag -a suite/v0.9.0",
		"git push origin suite/v0.9.0",
	)
}
