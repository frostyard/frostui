//go:build cgo && !gtk3 && !server

package desktop

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLaunchDesktopEntryFixture(t *testing.T) {
	const id = "org.example.SuiteInert.desktop"
	// GIO caches its XDG directories. A fresh process sees only the fixture.
	if os.Getenv("SUITE_LAUNCH_FIXTURE") == "1" {
		if err := launchDesktopEntry(id); err != nil {
			t.Fatal(err)
		}
		if err := launchDesktopEntry("org.example.SuiteMissing.desktop"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("missing desktop entry error = %v", err)
		}
		return
	}
	data := t.TempDir()
	apps := filepath.Join(data, "applications")
	if err := os.Mkdir(apps, 0700); err != nil {
		t.Fatal(err)
	}
	entry := "[Desktop Entry]\nType=Application\nName=Inert Suite Fixture\nExec=/bin/true\n"
	if err := os.WriteFile(filepath.Join(apps, id), []byte(entry), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(data, "system"))
	t.Setenv("SUITE_LAUNCH_FIXTURE", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if output, err := exec.CommandContext(t.Context(), exe, "-test.run=^TestLaunchDesktopEntryFixture$").CombinedOutput(); err != nil {
		t.Fatalf("isolated desktop launch: %v\n%s", err, output)
	}
}
