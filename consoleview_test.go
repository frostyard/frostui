package frostui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// consolePane draws a ConsoleView of a console keeping capacity lines,
// with lines lines in it, in a window about ten lines tall.
func consolePane(capacity, lines int) (*Console, *ui.Tester) {
	var v ConsoleView
	con := NewConsole(capacity)
	for i := range lines {
		con.Add(LevelInfo, "", fmt.Sprintf("line %03d", i))
	}
	tt := ui.NewTester(func() { v.View(con) }, 900, 300)
	tt.Frame()
	return con, tt
}

// consoleLineShown reports whether the console line reading text shows.
func consoleLineShown(tt *ui.Tester, text string) bool {
	a, ok := tt.AccessNamed(text)
	return ok && a.Bounds.H > 0
}

// pauseToggle returns the console's pause button as assistive technology
// reads it.
func pauseToggle(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleToggleButton, "Pause following")
	if !ok {
		t.Fatalf("no toggle button \"Pause following\": %v", tt.Texts())
	}
	return a
}

// TestConsolePauseHoldsTheLinesInView pins the console's pause: paused,
// the lines in view stay through a burst of new ones, with one line in
// the list as with several, as lines come one by one or all at once, and
// as the console's cap drops the oldest; the toggle shows pressed and
// "Paused" shows; resuming shows the newest line again. Both changes are
// announced.
func TestConsolePauseHoldsTheLinesInView(t *testing.T) {
	cases := []struct {
		name            string
		capacity, start int
		oneFrame        bool
	}{
		{"one line", 1000, 1, false},
		{"a few lines", 1000, 3, false},
		{"a few lines, one burst", 1000, 3, true},
		{"empty, one burst", 1000, 0, true},
		{"the cap drops lines", 40, 3, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			con, tt := consolePane(tc.capacity, tc.start)
			if pauseToggle(t, tt).Checked || tt.HasText("Paused") {
				t.Fatal("the console starts paused")
			}
			if err := tt.Click("Pause following"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !pauseToggle(t, tt).Checked || !tt.HasText("Paused") {
				t.Fatal("paused: the toggle is not pressed, or \"Paused\" does not show")
			}
			if !slices.Contains(tt.Announcements(), "Following paused") {
				t.Errorf("pausing was not announced: %q", tt.Announcements())
			}
			end := tc.start + 100
			for i := tc.start; i < end; i++ {
				con.Add(LevelInfo, "", fmt.Sprintf("line %03d", i))
				if !tc.oneFrame {
					tt.Frame()
				}
			}
			tt.Frame()
			first := 0
			if kept := tc.capacity; end > kept {
				first = end - kept
			}
			oldest, newest := fmt.Sprintf("line %03d", first), fmt.Sprintf("line %03d", end-1)
			if !consoleLineShown(tt, oldest) || consoleLineShown(tt, newest) {
				t.Errorf("paused through %d lines: %q shows %v (want true), %q shows %v (want false)",
					end-tc.start, oldest, consoleLineShown(tt, oldest), newest, consoleLineShown(tt, newest))
			}
			if err := tt.Click("Pause following"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if pauseToggle(t, tt).Checked || tt.HasText("Paused") {
				t.Error("resumed: the toggle is still pressed, or \"Paused\" shows")
			}
			if !slices.Contains(tt.Announcements(), "Following the newest line") {
				t.Errorf("resuming was not announced: %q", tt.Announcements())
			}
			if !consoleLineShown(tt, newest) {
				t.Errorf("resumed: %q does not show", newest)
			}
			con.Add(LevelInfo, "", "after resuming")
			tt.Frame()
			if !consoleLineShown(tt, "after resuming") {
				t.Error("resumed: the list does not follow a new line")
			}
		})
	}
}

// TestConsoleShowNewestResumes pins that "Show the newest line" ends a
// pause: it shows the newest line and the list follows on.
func TestConsoleShowNewestResumes(t *testing.T) {
	con, tt := consolePane(1000, 3)
	if err := tt.Click("Pause following"); err != nil {
		t.Fatal(err)
	}
	for i := 3; i < 60; i++ {
		con.Add(LevelInfo, "", fmt.Sprintf("line %03d", i))
		tt.Frame()
	}
	if consoleLineShown(tt, "line 059") {
		t.Fatal("paused: the newest line shows")
	}
	if err := tt.Click("Show the newest line"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if pauseToggle(t, tt).Checked || !consoleLineShown(tt, "line 059") {
		t.Errorf("after Show the newest line: paused %v, newest shows %v", pauseToggle(t, tt).Checked, consoleLineShown(tt, "line 059"))
	}
	con.Add(LevelInfo, "", "line 060")
	tt.Frame()
	if !consoleLineShown(tt, "line 060") {
		t.Error("the list does not follow after Show the newest line")
	}
}

// TestConsoleFollowsUnpaused pins that the console, not paused, shows the
// newest line as lines come.
func TestConsoleFollowsUnpaused(t *testing.T) {
	con, tt := consolePane(1000, 3)
	for i := 3; i < 103; i++ {
		con.Add(LevelInfo, "", fmt.Sprintf("line %03d", i))
		tt.Frame()
	}
	if !consoleLineShown(tt, "line 102") || consoleLineShown(tt, "line 000") {
		t.Error("the console does not follow the newest line")
	}
}
