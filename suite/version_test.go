package suite

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// releaseHeading takes the first "##" heading's whole first word ("0.8.0" in
// "## 0.8.0 (2026-12-03)"), held to canonical semver so a prerelease such as
// "0.8.0-rc.1" is refused rather than read as "0.8.0".
var releaseHeading = regexp.MustCompile(`(?m)^##[ \t]+(\S+)`)

// canonicalVersion is a tag version without "suite/v": MAJOR.MINOR.PATCH.
var canonicalVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// firstReleaseHeading returns the version of a changelog's first release
// heading. It fails when that heading is missing or carries anything but a
// canonical version: an older release below it is never taken in its place.
func firstReleaseHeading(changelog string) (string, error) {
	m := releaseHeading.FindStringSubmatch(changelog)
	if m == nil {
		return "", errors.New("has no release heading")
	}
	if !canonicalVersion.MatchString(m[1]) {
		return "", fmt.Errorf("first release heading %q is not MAJOR.MINOR.PATCH", m[1])
	}
	return m[1], nil
}

// suiteVersionParity checks that the web package's package.json version
// equals its CHANGELOG.md's first release heading: 1 tag carries both halves
// (ADR-0015 decision 5), so the 2 version numbers are written together.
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
	if !canonicalVersion.MatchString(pkg.Version) {
		return fmt.Errorf("%s/package.json's version %q is not MAJOR.MINOR.PATCH", dir, pkg.Version)
	}
	changelog, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	heading, err := firstReleaseHeading(string(changelog))
	if err != nil {
		return fmt.Errorf("%s/CHANGELOG.md: %w", dir, err)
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

// TestSuiteVersionParityFixture proves the check reads the top-level JSON
// version and refuses a mismatched or prerelease one.
func TestSuiteVersionParityFixture(t *testing.T) {
	for _, tc := range []struct{ name, packageJSON, changelog, want string }{
		{"mismatch", `{"version":"0.8.0"}`, "# Changelog\n\n## 0.9.0 (2026-12-03)\n", "0.8.0 and"},
		{"a prerelease package version", `{"version":"0.8.0-rc.1"}`, "# Changelog\n\n## 0.8.0 (2026-12-03)\n", `"0.8.0-rc.1" is not MAJOR.MINOR.PATCH`},
		{"a prerelease changelog heading", `{"version":"0.8.0"}`, "# Changelog\n\n## 0.8.0-rc.1 (2026-12-03)\n\n## 0.7.0 (2026-11-10)\n", `heading "0.8.0-rc.1" is not MAJOR.MINOR.PATCH`},
		{"a nested version is not the package's", `{"publishConfig":{"version":"9.9.9"},"version":"0.8.0"}`, "# Changelog\n\n## 0.8.0 (2026-12-03)\n", ""},
		{"equal", `{"version":"0.8.0"}`, "# Changelog\n\n## 0.8.0 (2026-12-03)\n\n## 0.7.0 (2026-11-10)\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range map[string]string{"package.json": tc.packageJSON, "CHANGELOG.md": tc.changelog} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil { //nolint:gosec // a temporary fixture
					t.Fatal(err)
				}
			}
			err := suiteVersionParity(dir)
			if tc.want == "" && err != nil {
				t.Fatalf("suiteVersionParity reported %v, want none", err)
			}
			if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("suiteVersionParity reported %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

// TestFirstReleaseHeadingRequiresACanonicalVersion keeps the parser to the
// first heading's whole token: a prerelease or a plain heading is an error.
func TestFirstReleaseHeadingRequiresACanonicalVersion(t *testing.T) {
	for changelog, want := range map[string]string{
		"## 0.8.0 (2026-12-03)\n":             "0.8.0",
		"## 0.8.0-rc.1 (x)\n\n## 0.7.0 (x)\n": "!first release heading \"0.8.0-rc.1\" is not MAJOR.MINOR.PATCH",
		"## 0.8 (x)\n":                        "!first release heading \"0.8\" is not MAJOR.MINOR.PATCH",
		"## Rules\n\n## 0.8.0 (x)\n":          "!first release heading \"Rules\" is not MAJOR.MINOR.PATCH",
		"# Changelog\n":                       "!has no release heading",
	} {
		got, err := firstReleaseHeading(changelog)
		switch {
		case strings.HasPrefix(want, "!"):
			if err == nil || !strings.Contains(err.Error(), want[1:]) {
				t.Errorf("firstReleaseHeading(%q) = %q, %v; want an error containing %q", changelog, got, err, want[1:])
			}
		case err != nil || got != want:
			t.Errorf("firstReleaseHeading(%q) = %q, %v; want %q", changelog, got, err, want)
		}
	}
}

// This disclosure belongs to the release that introduced Base UI.
// Read 0.9.0 by version so the check still works when a new release is added.
func TestSuite090ChangelogDisclosesBaseUI(t *testing.T) {
	changelog, err := os.ReadFile("web/CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	_, release, found := strings.Cut(string(changelog), "\n## 0.9.0 ")
	if !found {
		t.Fatal("changelog has no 0.9.0 release")
	}
	release, _, _ = strings.Cut(release, "\n## ")
	summary := strings.Join(strings.Fields(release), " ")
	for _, disclosure := range []string{
		"`@base-ui/react` 1.9.0",
		"required React and React DOM peers even for look-only use",
		"`LICENSES/base-ui.txt`",
		"`LICENSES/shadcn-ui.txt`",
	} {
		if !strings.Contains(summary, disclosure) {
			t.Errorf("0.9.0 changelog is missing %q", disclosure)
		}
	}
}
