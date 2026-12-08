package suite

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

const suite0100Pending = "**Pending for 0.10.0**"

var pendingReleaseHeading = regexp.MustCompile(`^\*\*Pending for [0-9]+\.[0-9]+\.[0-9]+\*\*$`)

// suite0100Disclosures only reads the entry that will become the 0.10.0 release.
func suite0100Disclosures(changelog string) error {
	var section []string
	for _, line := range strings.Split(changelog, "\n") {
		line = strings.TrimRight(line, " \t\r")
		heading := releaseHeading.FindStringSubmatch(line)
		if section != nil && (heading != nil || pendingReleaseHeading.MatchString(line)) {
			break
		}
		if section != nil || line == suite0100Pending || (heading != nil && heading[1] == "0.10.0") {
			section = append(section, line)
		}
	}
	if section == nil {
		return errors.New("changelog has no 0.10.0 section")
	}
	summary := strings.Join(strings.Fields(strings.Join(section, "\n")), " ")
	var missing []error
	for _, disclosure := range []string{
		"`./keymap`",
		"`--focus-ring-width`",
		"`--focus-ring-offset`",
		"`--radius-menu-row`",
		"`cmdk` 1.1.1",
		"`react-resizable-panels` 4.27.0",
		"`LICENSES/cmdk.txt`",
		"`LICENSES/cmdk-dependencies.txt`",
		"`LICENSES/react-resizable-panels.txt`",
		"`Button` keyboard focus outline now uses a 2 px width",
		"offset moves from zero to 2 px",
		"[#162](https://github.com/frostyard/frostui/pull/162)",
	} {
		if !strings.Contains(summary, disclosure) {
			missing = append(missing, fmt.Errorf("0.10.0 changelog is missing %q", disclosure))
		}
	}
	return errors.Join(missing...)
}

func TestSuite0100ChangelogDisclosesControls(t *testing.T) {
	t.Run("real changelog", func(t *testing.T) {
		changelog, err := os.ReadFile("web/CHANGELOG.md")
		if err != nil {
			t.Fatal(err)
		}
		if err := suite0100Disclosures(string(changelog)); err != nil {
			t.Error(err)
		}
	})

	const panesOnly = "- `./controls` adds Resizable with app-supplied pane percentages, named\n" +
		"  keyboard handles and resize requests, and SourceList with labeled\n" +
		"  sections, item counts and app-owned selection. Resizable uses the exact\n" +
		"  MIT-licensed react-resizable-panels 4.27.0 pin. The package ships its\n" +
		"  license in `LICENSES/react-resizable-panels.txt`.\n"
	const button = "- The `Button` keyboard focus outline now uses a 2 px width. Its offset moves from zero to 2 px.\n" +
		"  ([#162](https://github.com/frostyard/frostui/pull/162))\n"
	const complete = "- `Resizable` uses `react-resizable-panels` 4.27.0 with `LICENSES/react-resizable-panels.txt`.\n" +
		"- `./keymap`, `--focus-ring-width`, `--focus-ring-offset` and `--radius-menu-row`.\n" +
		"- `cmdk` 1.1.1 ships `LICENSES/cmdk.txt` and `LICENSES/cmdk-dependencies.txt`.\n" + button
	const newer = "# Changelog\n\n## 0.11.0 (2026-12-10)\n\n" + complete
	const older = "\n## 0.9.0 (2026-12-04)\n\n" + complete
	for _, heading := range []struct{ name, text string }{
		{"pending", suite0100Pending},
		{"dated", "## 0.10.0 (2026-12-06)"},
	} {
		for _, tc := range []struct{ name, body, want string }{
			{"complete", complete, ""},
			{"panes only", panesOnly, "`./keymap`"},
			{"missing cmdk dependency notice", strings.Replace(complete, "`LICENSES/cmdk-dependencies.txt`", "", 1), "`LICENSES/cmdk-dependencies.txt`"},
			{"missing Button disclosure", strings.TrimSuffix(complete, button), "`Button` keyboard focus outline"},
			{"missing Button link", strings.Replace(complete, "[#162](https://github.com/frostyard/frostui/pull/162)", "#162", 1), "[#162](https://github.com/frostyard/frostui/pull/162)"},
		} {
			t.Run(heading.name+"/"+tc.name, func(t *testing.T) {
				err := suite0100Disclosures(newer + "\n" + heading.text + "\n\n### Added\n\n" + tc.body + older)
				if tc.want == "" && err != nil {
					t.Fatalf("disclosure check reported %v, want none", err)
				}
				if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
					t.Fatalf("disclosure check reported %v, want an error containing %q", err, tc.want)
				}
			})
		}
	}
	t.Run("missing 0.10.0 heading", func(t *testing.T) {
		err := suite0100Disclosures(newer + older)
		if err == nil || err.Error() != "changelog has no 0.10.0 section" {
			t.Fatalf("disclosure check reported %v, want missing 0.10.0 section", err)
		}
	})
}

const suite0110Pending = "**Pending for 0.11.0**"

var suite0110Dated = regexp.MustCompile(`^## 0\.11\.0 \([0-9]{4}-[0-9]{2}-[0-9]{2}\)$`)

// suite0110Disclosures reads the release body under either heading so the
// same check applies before and after the notes are promoted.
func suite0110Disclosures(changelog string) error {
	var section []string
	for _, line := range strings.Split(changelog, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if section != nil {
			if releaseHeading.MatchString(line) || pendingReleaseHeading.MatchString(line) {
				break
			}
			section = append(section, line)
		} else if line == suite0110Pending || suite0110Dated.MatchString(line) {
			section = []string{}
		}
	}
	if section == nil {
		return errors.New("changelog has no 0.11.0 section")
	}

	body := strings.Join(section, "\n")
	var titleBar string
	for _, entry := range strings.Split(body, "\n- ") {
		if strings.Contains(entry, "`TitleBar`") || strings.Contains(entry, "`TitleBarProps`") {
			titleBar = entry
			break
		}
	}
	var missing []error
	for _, disclosure := range []struct {
		body  string
		terms []string
	}{
		{body, []string{
			"`./desktop`", "`PaneWorkspace`", "`CommandCenter`", "`ConsoleView`", "`Wizard`",
			"`github.com/frostyard/frostui/suite/jobs`", "`jobs.New`", "`jobs.WailsEmitter`",
			"`jobs.EventName`", "`suite:jobs`", "`jobsEventName`",
			"`JobsSource`", "`JobsTransport`", "`JobCard`",
		}},
		{titleBar, []string{
			"`TitleBar`", "`TitleBarProps`", "`./controls`", "`./controls.css`",
			"`--wails-draggable`", "`data-title-bar-no-drag`",
		}},
	} {
		for _, term := range disclosure.terms {
			if !strings.Contains(disclosure.body, term) {
				missing = append(missing, fmt.Errorf("0.11.0 changelog is missing %q", term))
			}
		}
	}
	return errors.Join(missing...)
}

func TestSuite0110ChangelogDisclosesShells(t *testing.T) {
	t.Run("real changelog", func(t *testing.T) {
		changelog, err := os.ReadFile("web/CHANGELOG.md")
		if err != nil {
			t.Fatal(err)
		}
		if err := suite0110Disclosures(string(changelog)); err != nil {
			t.Error(err)
		}
	})

	const desktopOnly = "- The framework-free `./desktop` entry point provides the browser adapter.\n" +
		"  `DesktopProvider`, `useDesktop` and `useChrome` are available from `./controls`.\n"
	const complete = desktopOnly +
		"- Import `TitleBar` and `TitleBarProps` from `./controls` and its desktop drag styles from\n" +
		"  `./controls.css` (`--wails-draggable`, with `data-title-bar-no-drag` for custom controls).\n" +
		"- `PaneWorkspace`, `CommandCenter`, `ConsoleView` and `Wizard` are shell controls.\n" +
		"- `github.com/frostyard/frostui/suite/jobs` exports `jobs.New` and `jobs.WailsEmitter`.\n" +
		"  The event is `suite:jobs` (`jobs.EventName` in Go, `jobsEventName` on the web).\n" +
		"  The web exports are `JobsSource`, `JobsTransport` and `JobCard`.\n"
	const newer = "# Changelog\n\n## 0.12.0 (2026-12-12)\n\n" + complete
	const older = "\n## 0.10.0 (2026-12-06)\n\n" + complete

	for _, heading := range []struct{ name, text string }{
		{"pending", suite0110Pending},
		{"dated", "## 0.11.0 (2026-12-10)"},
	} {
		prefix := newer + "\n" + heading.text + "\n\n### Added\n\n"
		t.Run(heading.name+"/complete", func(t *testing.T) {
			if err := suite0110Disclosures(prefix + complete + older); err != nil {
				t.Fatal(err)
			}
		})
		t.Run(heading.name+"/desktop only", func(t *testing.T) {
			err := suite0110Disclosures(prefix + desktopOnly + older)
			if err == nil || !strings.Contains(err.Error(), "0.11.0 changelog is missing \"`TitleBar`\"") {
				t.Fatalf("disclosure check reported %v, want missing TitleBar", err)
			}
		})
		for _, term := range []string{
			"./desktop", "TitleBar", "TitleBarProps", "./controls", "./controls.css",
			"--wails-draggable", "data-title-bar-no-drag", "PaneWorkspace", "CommandCenter", "ConsoleView", "Wizard",
			"github.com/frostyard/frostui/suite/jobs", "jobs.New", "jobs.WailsEmitter", "jobs.EventName", "suite:jobs",
			"jobsEventName", "JobsSource", "JobsTransport", "JobCard",
		} {
			t.Run(heading.name+"/missing "+term, func(t *testing.T) {
				disclosure := "`" + term + "`"
				// Keep the desktop bullet's controls import when removing TitleBar's.
				body := strings.Replace(complete, disclosure, "", 1)
				if term == "./controls" {
					body = strings.Replace(complete, "from "+disclosure+" and", "and", 1)
				}
				err := suite0110Disclosures(prefix + body + older)
				want := fmt.Sprintf("0.11.0 changelog is missing %q", disclosure)
				if err == nil || err.Error() != want {
					t.Fatalf("disclosure check reported %v, want %s", err, want)
				}
			})
		}
	}
	t.Run("missing 0.11.0 heading", func(t *testing.T) {
		err := suite0110Disclosures(newer + older)
		if err == nil || err.Error() != "changelog has no 0.11.0 section" {
			t.Fatalf("disclosure check reported %v, want missing 0.11.0 section", err)
		}
	})
}

const suite0120Pending = "**Pending for 0.12.0**"

var suite0120Dated = regexp.MustCompile(`^## 0\.12\.0 \([0-9]{4}-[0-9]{2}-[0-9]{2}\)$`)

func suite0120Disclosures(changelog string) error {
	var section []string
	for _, line := range strings.Split(changelog, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if section != nil {
			if releaseHeading.MatchString(line) || pendingReleaseHeading.MatchString(line) {
				break
			}
			section = append(section, line)
		} else if line == suite0120Pending || suite0120Dated.MatchString(line) {
			section = []string{}
		}
	}
	if section == nil {
		return errors.New("changelog has no 0.12.0 section")
	}

	entries := strings.Split("\n"+strings.Join(section, "\n"), "\n- ")
	for i, entry := range entries {
		entries[i] = strings.Join(strings.Fields(entry), " ")
	}
	var missing []error
	for _, disclosure := range []struct {
		name  string
		terms []string
	}{
		{"GTK 4 Linux page-policy limits", []string{
			"On GTK 4 Linux builds with cgo, WebKitGTK restricts navigation to the app origin and refuses new WebView windows.",
			"On those GTK builds, native new-window requests and Wails browser opens require a completed press",
			"Other builds, including Windows and macOS, still enforce CSP on assets and routes.",
			"`desktop.New` rejects routes marked `AppRoute.Untrusted` on those builds.",
		}},
		{"required web Desktop adapter methods", []string{
			"The web `Desktop` interface now requires `print`, `openFile`, `saveFile`, `onFileDrop`, `launch`, `notify` and `setScheme`.",
			"Injected 0.11.0 custom adapters and test doubles must implement all seven methods.",
			"`FileDrop`, `NotificationRequest`, `OpenFileRequest` and `SaveFileRequest` types.",
			"`Chrome` adds optional `accent`, `scheme` and `nativeDoubleClick` fields.",
		}},
		{"host-served Wails runtime and optional peer", []string{
			"`@wailsio/runtime` ^3.0.0 as an optional peer.",
			"The adapter imports the host-served `/wails/runtime.js` in a top-level Wails window, independently of the npm peer.",
		}},
	} {
		found := slices.ContainsFunc(entries, func(entry string) bool {
			for _, term := range disclosure.terms {
				if !strings.Contains(entry, term) {
					return false
				}
			}
			return true
		})
		if !found {
			missing = append(missing, fmt.Errorf("0.12.0 changelog must disclose %s", disclosure.name))
		}
	}
	return errors.Join(missing...)
}

func TestSuite0120ChangelogDisclosesDesktop(t *testing.T) {
	t.Run("real changelog", func(t *testing.T) {
		changelog, err := os.ReadFile("web/CHANGELOG.md")
		if err != nil {
			t.Fatal(err)
		}
		if err := suite0120Disclosures(string(changelog)); err != nil {
			t.Error(err)
		}
	})

	const policy = "- On GTK 4 Linux builds with cgo, WebKitGTK restricts navigation to the\n" +
		"  app origin and refuses new WebView windows. On those GTK builds, native\n" +
		"  new-window requests and Wails browser opens require a completed press.\n" +
		"  Other builds, including Windows and macOS, still enforce CSP on assets and routes.\n" +
		"  `desktop.New` rejects routes marked `AppRoute.Untrusted` on those builds.\n"
	const adapters = "- The web `Desktop` interface now requires `print`, `openFile`, `saveFile`,\n" +
		"  `onFileDrop`, `launch`, `notify` and `setScheme`. Injected 0.11.0 custom\n" +
		"  adapters and test doubles must implement all seven methods. The package adds\n" +
		"  `FileDrop`, `NotificationRequest`, `OpenFileRequest` and `SaveFileRequest` types.\n" +
		"  `Chrome` adds optional `accent`, `scheme` and `nativeDoubleClick` fields.\n"
	const runtime = "- The web package declares `@wailsio/runtime` ^3.0.0 as an optional peer.\n" +
		"  The adapter imports the host-served `/wails/runtime.js` in a top-level\n" +
		"  Wails window, independently of the npm peer.\n"
	const complete = policy + adapters + runtime
	const newer = "# Changelog\n\n**Pending for 0.13.0**\n\n" + complete
	const older = "\n## 0.11.0 (2026-12-06)\n\n" + complete

	for _, heading := range []struct{ name, text string }{
		{"pending", suite0120Pending},
		{"dated", "## 0.12.0 (2026-12-08)"},
	} {
		for _, tc := range []struct{ name, body, want string }{
			{"complete", complete, ""},
			{"missing policy", adapters + runtime, "GTK 4 Linux page-policy limits"},
			{"incorrect policy", strings.Replace(complete, "On GTK 4 Linux builds with cgo", "On every Wails build", 1), "GTK 4 Linux page-policy limits"},
			{"missing adapter requirements", policy + runtime, "required web Desktop adapter methods"},
			{"incorrect adapter requirements", strings.Replace(complete, "now requires", "can optionally implement", 1), "required web Desktop adapter methods"},
			{"missing runtime", policy + adapters, "host-served Wails runtime and optional peer"},
			{"incorrect runtime", strings.Replace(complete, "host-served `/wails/runtime.js`", "installed npm peer", 1), "host-served Wails runtime and optional peer"},
		} {
			t.Run(heading.name+"/"+tc.name, func(t *testing.T) {
				err := suite0120Disclosures(newer + "\n" + heading.text + "\n\n### Changed\n\n" + tc.body + older)
				if tc.want == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				want := "0.12.0 changelog must disclose " + tc.want
				if err == nil || err.Error() != want {
					t.Fatalf("disclosure check reported %v, want %q", err, want)
				}
			})
		}
	}
	t.Run("missing 0.12.0 section", func(t *testing.T) {
		err := suite0120Disclosures(newer + older)
		if err == nil || err.Error() != "changelog has no 0.12.0 section" {
			t.Fatalf("disclosure check reported %v, want missing 0.12.0 section", err)
		}
	})
}
