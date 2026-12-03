package suite

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// releaseHeading matches a web package changelog's release heading,
// "## 0.8.0 (2026-12-03)" (suite/web/CHANGELOG.md).
var releaseHeading = regexp.MustCompile(`(?m)^## ([0-9]+\.[0-9]+\.[0-9]+)`)

// firstReleaseHeading returns the version of a changelog's first release
// heading, or "" when it has none.
func firstReleaseHeading(changelog string) string {
	m := releaseHeading.FindStringSubmatch(changelog)
	if m == nil {
		return ""
	}
	return m[1]
}

// suiteVersionParity checks that the web package's package.json version
// equals the version of its CHANGELOG.md's first release heading: 1 tag,
// suite/vX.Y.Z, carries both halves (ADR-0015 decision 5), so its 2 version
// numbers are written together.
func suiteVersionParity(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return err
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("%s/package.json: %w", dir, err)
	}
	if pkg.Version == "" {
		return fmt.Errorf("%s/package.json names no version", dir)
	}
	changelog, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	heading := firstReleaseHeading(string(changelog))
	if heading == "" {
		return fmt.Errorf("%s/CHANGELOG.md has no release heading", dir)
	}
	if pkg.Version != heading {
		return fmt.Errorf("%s/package.json is %s and %s/CHANGELOG.md's first release is %s: make them equal", dir, pkg.Version, dir, heading)
	}
	return nil
}

// TestSuiteVersionParity holds suite/web's package.json and CHANGELOG.md to
// one version, so the PR before a tag sets both and make bump-suite's
// version check can hold.
func TestSuiteVersionParity(t *testing.T) {
	if err := suiteVersionParity("web"); err != nil {
		t.Error(err)
	}
}

// TestSuiteVersionParityFixture proves the parity check fails on a
// mismatched fixture, and passes one that matches.
func TestSuiteVersionParityFixture(t *testing.T) {
	for _, tc := range []struct {
		name, packageVersion, changelog, want string
	}{
		{
			name:           "mismatch",
			packageVersion: "0.8.0",
			changelog:      "# Changelog\n\n## 0.9.0 (2026-12-03)\n",
			want:           "0.8.0 and",
		},
		{
			name:           "equal",
			packageVersion: "0.8.0",
			changelog:      "# Changelog\n\n## 0.8.0 (2026-12-03)\n\n## 0.7.0 (2026-11-10)\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			pkg, err := json.Marshal(map[string]string{"name": "@frostyard/frostui", "version": tc.packageVersion})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "package.json"), pkg, 0o644); err != nil { //nolint:gosec // a temporary fixture
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(tc.changelog), 0o644); err != nil { //nolint:gosec // a temporary fixture
				t.Fatal(err)
			}
			err = suiteVersionParity(dir)
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("suiteVersionParity reported %v, want none", err)
			case tc.want != "" && err == nil:
				t.Fatalf("suiteVersionParity passed, want an error containing %q", tc.want)
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("suiteVersionParity error %q does not contain %q", err, tc.want)
			}
		})
	}
}

// TestFirstReleaseHeadingSkipsFreeText keeps the parser to a release
// heading: a line that only starts with "##" is no version.
func TestFirstReleaseHeadingSkipsFreeText(t *testing.T) {
	for changelog, want := range map[string]string{
		"# Changelog\n\n## Rules\n\n## 0.8.0 (2026-12-03)\n": "0.8.0",
		"# Changelog\n\nNo release yet.\n":                   "",
		"## 1.2.3\n":                                         "1.2.3",
	} {
		if got := firstReleaseHeading(changelog); got != want {
			t.Errorf("firstReleaseHeading(%q) = %q, want %q", changelog, got, want)
		}
	}
}
