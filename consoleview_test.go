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

// consoleControls are the names of the console's controls, as assistive
// technology reads them, with the console's own title.
func consoleControls() []string {
	names := append([]string{}, LevelNames[:]...)
	return append(names, "Filter lines", "Pause following", "Show the newest line",
		"Copy the lines shown", "Clear the console", "Close the console")
}

// TestConsoleControlsAllShowAndTakeClicks pins the console's toolbar to
// fit: in ChairLift's smallest window, 1040 DIPs wide, with the rail beside
// the console, at the usual and a larger text size, and in a narrower
// pane, every control shows whole inside the window and takes a click
// (Pause, then Close, the last). In ChairLift's usual 1360 DIP window the
// subtitle shows whole.
func TestConsoleControlsAllShowAndTakeClicks(t *testing.T) {
	const sub = "every command ChairLift runs, as it runs"
	cases := []struct {
		name          string
		shell         bool
		width, height int
		scale         float32
	}{
		{"shell 1040", true, 1040, 640, 1},
		{"shell 1040, larger text", true, 1040, 640, 1.5},
		{"shell 1360", true, 1360, 880, 1},
		{"pane 560", false, 560, 300, 1},
		{"pane 560, larger text", false, 560, 300, 1.25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sh Shell
			var v *ConsoleView
			con := NewConsole(50)
			con.Add(LevelInfo, "", "line one")
			view := func() {
				sh.Console.Subtitle = sub
				sh.Console.SetOpen(true)
				sh.View(Frame{ConsoleData: con, Content: func() { Title("Page") }})
			}
			v = &sh.Console
			if !tc.shell {
				view = func() {
					Adapt()
					v.Subtitle = sub
					v.SetOpen(true)
					v.View(con)
				}
			}
			tt := ui.NewTesterWith(view, float32(tc.width), float32(tc.height),
				ui.TesterOptions{Preferences: ui.Preferences{TextScale: tc.scale}})
			tt.Frame()
			tt.Frame()
			for _, name := range consoleControls() {
				a, ok := tt.AccessNamed(name)
				switch {
				case !ok:
					t.Errorf("%q is not there", name)
				case a.Bounds.W < 12 || a.Bounds.H < 12:
					t.Errorf("%q does not show: bounds %+v", name, a.Bounds)
				case a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(tc.width)+0.5 ||
					a.Bounds.Y < 0 || a.Bounds.Y+a.Bounds.H > float32(tc.height)+0.5:
					t.Errorf("%q is cut by the window, %dx%d: bounds %+v", name, tc.width, tc.height, a.Bounds)
				}
			}
			if t.Failed() {
				return
			}
			if tc.width >= 1360 {
				whole := ui.NewTesterWith(func() { Adapt(); ui.Row().Children(func() { Muted(sub) }) }, 2000, 100,
					ui.TesterOptions{Preferences: ui.Preferences{TextScale: tc.scale}})
				whole.Frame()
				want, _ := whole.AccessNamed(sub)
				got, ok := tt.AccessNamed(sub)
				if !ok || got.Bounds.W+0.5 < want.Bounds.W {
					t.Errorf("the subtitle is cut: %v wide of %v", got.Bounds.W, want.Bounds.W)
				}
			}
			if err := tt.Click("Pause following"); err != nil {
				t.Fatalf("Pause takes no click: %v", err)
			}
			tt.Frame()
			if !pauseToggle(t, tt).Checked {
				t.Errorf("a click on Pause did not pause")
			}
			if err := tt.Click("Close the console"); err != nil {
				t.Fatalf("Close takes no click: %v", err)
			}
			tt.Frame()
			if v.IsOpen() {
				t.Errorf("a click on Close left the console open")
			}
		})
	}
}

func TestConsoleViewTakesATitleAndItsLevels(t *testing.T) {
	v := ConsoleView{Title: "Activity", Subtitle: "what the service did", EmptyNote: "No activity yet."}
	v.Offered = 1<<LevelInfo | 1<<LevelWarn | 1<<LevelError | 1<<LevelDebug
	con := NewConsole(16)
	tt := ui.NewTester(func() { v.View(con) }, 1000, 300)
	tt.Frame()
	if !tt.HasText("Activity") || !tt.HasText("No activity yet.") || tt.HasText("Console") {
		t.Errorf("%q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Activity"); !ok {
		t.Error("the region is not named by the title")
	}
	for _, name := range []string{"Info", "Warn", "Error", "Debug"} {
		if !tt.HasText(name) {
			t.Errorf("no %s toggle in %q", name, tt.Texts())
		}
	}
	for _, name := range []string{"Output", "Command", "Dry run"} {
		if tt.HasText(name) {
			t.Errorf("%s is offered: %q", name, tt.Texts())
		}
	}
	if _, ok := tt.Find("Close Activity"); !ok {
		t.Error("no Close Activity button")
	}
	con.Add(LevelCommand, "x", "a line of a level not offered")
	con.Add(LevelInfo, "x", "a line of a level offered")
	tt.Frame()
	if tt.HasText("a line of a level not offered") || !tt.HasText("a line of a level offered") {
		t.Errorf("%q", tt.Texts())
	}
}

func TestConsoleViewDefaultsAreUnchanged(t *testing.T) {
	var v ConsoleView
	tt := ui.NewTester(func() { v.View(NewConsole(16)) }, 1000, 300)
	tt.Frame()
	for _, want := range []string{"Console", "every command the app runs, as it runs", "Commands and their output show here as they run.", "Output", "Command", "Dry run"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if _, ok := tt.Find("Close the console"); !ok {
		t.Error("no Close the console button")
	}
}
