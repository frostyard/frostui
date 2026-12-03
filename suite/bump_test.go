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

// The fixture's mock commands record each call in $MOCK_LOG and answer from
// the MOCK_* variables. Mock git reads the phase file mock make writes when
// suite-check passes, so MOCK_*_AFTER models the state after the long gate.
const (
	mockGit = `#!/bin/sh
printf 'git %s\n' "$*" >> "$MOCK_LOG"
phase="$MOCK_DIR/checked"
case "$1" in
status)
	[ "${MOCK_STATUS_EXIT:-0}" = 0 ] || exit "${MOCK_STATUS_EXIT}"
	status=${MOCK_STATUS:-}
	[ -f "$phase" ] && status=${MOCK_STATUS_AFTER:-$status}
	printf '%s' "$status"
	;;
rev-parse)
	case "$2" in
	HEAD)
		head=${MOCK_HEAD:-abc}
		[ -f "$phase" ] && head=${MOCK_HEAD_AFTER:-$head}
		printf '%s\n' "$head"
		;;
	origin/main)
		origin=${MOCK_ORIGIN:-abc}
		[ -f "$phase" ] && origin=${MOCK_ORIGIN_AFTER:-$origin}
		printf '%s\n' "$origin"
		;;
	*) exit 1 ;;
	esac
	;;
tag)
	case "$2" in
	--list) printf '%s' "${MOCK_TAGS:-}" ;;
	*) : ;;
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
[ "${MOCK_MAKE_STATUS:-0}" = 0 ] && : > "$MOCK_PHASE"
exit "${MOCK_MAKE_STATUS:-0}"
`

	mockSVU = `#!/bin/sh
printf 'svu %s\n' "$*" >> "$MOCK_LOG"
printf '%s\n' "${MOCK_SVU_NEXT:-}"
`
	mockNode = `#!/bin/sh
printf 'node %s\n' "$*" >> "$MOCK_LOG"
[ "${MOCK_NODE_EXIT:-0}" = 0 ] || exit "${MOCK_NODE_EXIT}"
printf '%s' "${MOCK_PACKAGE_VERSION:-}"
`
)

// bumpFixture is an isolated repository with a copy of the bump script, a
// manifest, a changelog and the mock commands.
type bumpFixture struct {
	root           string
	log            string
	packageVersion string
}

// newBumpFixture writes the fixture with the given package version and
// changelog text.
func newBumpFixture(t *testing.T, packageVersion, changelog string) *bumpFixture {
	t.Helper()
	root := t.TempDir()
	f := &bumpFixture{root: root, log: filepath.Join(root, "calls.log"), packageVersion: packageVersion}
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
	for name, body := range map[string]string{"git": mockGit, "make": mockMake, "svu": mockSVU, "node": mockNode} {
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

// run executes the script with absolute mock commands and every VERSION and
// MOCK_* value set here: no inherited variable selects a real command.
func (f *bumpFixture) run(t *testing.T, env map[string]string) (string, error) {
	t.Helper()
	mock := filepath.Join(f.root, "mock")
	cmd := exec.Command("sh", filepath.Join(f.root, "scripts", "bump-suite.sh"))
	cmd.Dir = f.root
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"MOCK_DIR=" + f.root,
		"MOCK_PHASE=" + filepath.Join(f.root, "checked"),
		"MOCK_LOG=" + f.log,
		"MOCK_PACKAGE_VERSION=" + f.packageVersion,
		"GIT=" + filepath.Join(mock, "git"),
		"MAKE=" + filepath.Join(mock, "make"),
		"SVU=" + filepath.Join(mock, "svu"),
		"NODE=" + filepath.Join(mock, "node"),
		"VERSION=",
	}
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

const fixtureChangelog = "# Changelog\n\n## 0.8.0 (2026-12-03)\n\n- Moved.\n"

// TestBumpSuiteRefusesToTag proves no failed check reaches a tag or a push.
// An empty pkg or changelog takes the fixture's defaults.
func TestBumpSuiteRefusesToTag(t *testing.T) {
	for _, tc := range []struct {
		name, pkg, changelog string
		env                  map[string]string
		want                 string
	}{
		{"a dirty tree", "", "", map[string]string{"MOCK_STATUS": "M Makefile", "VERSION": "suite/v0.8.0"}, "not clean"},
		{"a status command that fails", "", "", map[string]string{"MOCK_STATUS_EXIT": "42", "VERSION": "suite/v0.8.0"}, "git status failed"},
		{"a HEAD that is not origin/main", "", "", map[string]string{"MOCK_HEAD": "aaa", "MOCK_ORIGIN": "bbb", "VERSION": "suite/v0.8.0"}, "is not origin/main"},
		{"a prerelease package.json version", "", "", map[string]string{"MOCK_PACKAGE_VERSION": "0.8.0-rc.1", "VERSION": "suite/v0.8.0"}, "is not MAJOR.MINOR.PATCH"},
		{"a package.json that is not valid JSON", "", "", map[string]string{"MOCK_NODE_EXIT": "1", "VERSION": "suite/v0.8.0"}, "cannot read suite/web/package.json"},
		{"a version that differs from package.json", "", "", map[string]string{"VERSION": "suite/v0.8.1"}, "does not match suite/web/package.json"},
		{"a prerelease changelog heading", "", "# Changelog\n\n## 0.8.0-rc.1 (2026-12-03)\n\n## 0.7.0 (2026-11-10)\n", map[string]string{"VERSION": "suite/v0.8.0"}, "first release heading '0.8.0-rc.1' is not MAJOR.MINOR.PATCH"},
		{"a version that differs from the changelog", "", "# Changelog\n\n## 0.7.0 (2026-11-10)\n", map[string]string{"VERSION": "suite/v0.8.0"}, "does not match suite/web/CHANGELOG.md"},
		{"no first VERSION and no suite tag", "", "", map[string]string{}, "name the first one"},
		{"a failing suite-check", "", "", map[string]string{"VERSION": "suite/v0.8.0", "MOCK_MAKE_STATUS": "1"}, "suite-check failed"},
		{"a tree that changed during suite-check", "", "", map[string]string{"VERSION": "suite/v0.8.0", "MOCK_STATUS_AFTER": "M Makefile"}, "working tree changed during suite-check"},
		{"a HEAD that moved during suite-check", "", "", map[string]string{"VERSION": "suite/v0.8.0", "MOCK_HEAD_AFTER": "def"}, "HEAD moved during suite-check"},
		{"an origin/main that moved during suite-check", "", "", map[string]string{"VERSION": "suite/v0.8.0", "MOCK_ORIGIN_AFTER": "def"}, "origin/main moved during suite-check"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg, changelog := tc.pkg, tc.changelog
			if pkg == "" {
				pkg = "0.8.0"
			}
			if changelog == "" {
				changelog = fixtureChangelog
			}
			f := newBumpFixture(t, pkg, changelog)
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
		"git tag -a suite/v0.8.0 abc -m Version suite/v0.8.0",
		"git push origin suite/v0.8.0",
	)
}

// TestBumpSuiteDerivesTheNextVersion proves that after the first tag the
// version is svu's next one over the suite/v* tags and suite/ commits.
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
		"git tag -a suite/v0.9.0 abc -m Version suite/v0.9.0",
		"git push origin suite/v0.9.0",
	)
}
