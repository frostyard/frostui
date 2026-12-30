package frostui

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const (
	jobTitleExample = "Installing the Developer Tools bundle"
	jobStopLabel    = "Stop: drop the queued jobs and cancel this one"
)

// Set up an already running job without a worker or wall clock. The shell's
// real rail supplies the card's width and its share of the window height.
func jobCardTester(t *testing.T, title string, scale float32, items []NavItem) (*ui.Tester, *Shell, *Jobs) {
	t.Helper()
	if runtime.GOOS == "js" {
		t.Skip("headless wasm has no native glyph renderer for this layout check")
	}
	q := NewJobs(func(func()) {}, nil)
	q.current = &Job{ID: 1, Title: title, State: JobRunning, Status: "Working now"}
	q.batchTotal = 1
	var shell Shell
	shell.Brand.Name = "Example"
	shell.Select("page-00")
	tt := ui.NewTesterWith(func() {
		shell.View(Frame{
			Nav:        func() []NavSection { return []NavSection{{Title: "Pages", Items: items}} },
			RailFooter: func() { JobCard(q) },
			Content: func() {
				ui.DynamicOn(shell.Selected, func(page string) { Title(page) })
			},
		})
	}, 1040, 640, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale}})
	t.Cleanup(tt.Close)
	return tt, &shell, q
}

func jobTitleBounds(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	card, ok := tt.AccessByRole(ui.RoleStatus, title)
	if !ok || card.Name != title {
		t.Fatalf("card does not expose the whole title %q: %+v", title, card)
	}
	text, ok := tt.AccessByRole(ui.RoleText, title)
	if !ok || text.Bounds.Empty() || text.Bounds != text.UnclippedBounds {
		t.Fatalf("title text missing or clipped: %+v", text)
	}
	return text.Bounds
}

func jobStopBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	stop, ok := tt.AccessByRole(ui.RoleButton, jobStopLabel)
	if !ok {
		t.Fatal("the card's Stop button is missing")
	}
	return stop.Bounds
}

func checkInlineJobTitle(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	text := jobTitleBounds(t, tt, title)
	spin, stop := rect(t, tt, "Working"), jobStopBounds(t, tt)
	if text.X != spin.X+spin.W+SpaceS || text.X+text.W+SpaceS != stop.X ||
		text.Center().Y != spin.Center().Y || text.Center().Y != stop.Center().Y {
		t.Fatalf("title %+v is not centered between spinner %+v and stop %+v", text, spin, stop)
	}
	return text
}

func checkStackedJobTitle(t *testing.T, tt *ui.Tester, title string) ui.Rect {
	t.Helper()
	text := jobTitleBounds(t, tt, title)
	spin, stop, bar := rect(t, tt, "Working"), jobStopBounds(t, tt), rect(t, tt, "Progress")
	if text.Y <= max(spin.Y+spin.H, stop.Y+stop.H) || text.Y+text.H >= bar.Y || text.X != bar.X || text.W != bar.W {
		t.Fatalf("title %+v is not a full-width row between the icons %+v/%+v and progress %+v", text, spin, stop, bar)
	}
	return text
}

func TestJobCardShortTitleStaysInline(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			const title = "Sync"
			tt, _, _ := jobCardTester(t, title, scale, nil)
			checkInlineJobTitle(t, tt, title)
		})
	}
}

func TestJobCardLongTitleWraps(t *testing.T) {
	short, _, _ := jobCardTester(t, "Sync", 1.5, nil)
	line := checkInlineJobTitle(t, short, "Sync").H
	tt, _, _ := jobCardTester(t, jobTitleExample, 1.5, nil)
	text := checkStackedJobTitle(t, tt, jobTitleExample)
	if math.Abs(float64(text.H-3*line)) > 1 {
		t.Fatalf("title is %.1f high, want three lines of %.1f", text.H, line)
	}
}

func TestJobCardTitleRefitsInOneFrame(t *testing.T) {
	const title = "Installing tools"
	tt, _, _ := jobCardTester(t, title, 1, nil)
	inline := checkInlineJobTitle(t, tt, title)
	if err := tt.Focus(jobStopLabel); err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float32{1.5, 1} {
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		// SetPreferences paints one frame. The first frame at the new
		// size already has the right arrangement, with the same Stop.
		var want ui.Rect
		if scale == 1.5 {
			want = checkStackedJobTitle(t, tt, title)
		} else {
			want = checkInlineJobTitle(t, tt, title)
			if want != inline {
				t.Fatalf("restoring 100%% put the title at %+v, originally %+v", want, inline)
			}
		}
		if !tt.Focused(jobStopLabel) {
			t.Fatal("refitting the title moved focus off Stop")
		}
		arranged := tt.Stats().Arranged
		for range 8 {
			tt.Frame()
			if got := jobTitleBounds(t, tt, title); got != want || tt.Stats().Arranged != arranged {
				t.Fatalf("title layout did not settle: %+v, want %+v; arranged %d more nodes", got, want, tt.Stats().Arranged-arranged)
			}
		}
	}
}

func TestJobCardLongStatusKeepsRailPagesReachable(t *testing.T) {
	title := strings.Repeat("Installing system tools and dependencies for offline use; ", 5) + "finishing installation"
	status := strings.Repeat("The update server rejected the installation transaction with a detailed storage error; ", 12) + "End of the detailed error."
	items := make([]NavItem, 20)
	for i := range items {
		items[i] = NavItem{ID: fmt.Sprintf("page-%02d", i), Title: fmt.Sprintf("Page %02d", i+1), Icon: "folder"}
	}
	tt, shell, q := jobCardTester(t, title, 1.5, items)
	tt.UseScreenReader()
	text := checkStackedJobTitle(t, tt, title)
	short, _, _ := jobCardTester(t, "Sync", 1.5, nil)
	line := checkInlineJobTitle(t, short, "Sync").H
	if math.Abs(float64(text.H-3*line)) > 1 {
		t.Fatalf("overlong title is %.1f high, want it capped at three lines of %.1f", text.H, line)
	}
	single := rect(t, tt, "Working now")
	q.Current().Status = status
	q.changed()
	tt.Frame()
	long := rect(t, tt, status)
	if math.Abs(float64(long.H-4*single.H)) > 1 || long.Y+long.H > 640 {
		t.Fatalf("long status at %+v does not occupy four lines of %+v inside the 640-high window", long, single)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, status); !ok || a.Name != status || a.Description != "Open the full job status" {
		t.Fatalf("the screen reader does not get the whole status: found %v, %+v", ok, a)
	}
	if err := tt.Click(status); err != nil {
		t.Fatalf("open the full status: %v", err)
	}
	if dialog, ok := tt.AccessByRole(ui.RoleDialog, title+" status"); !ok {
		t.Fatalf("the full status dialog did not open: %+v", dialog)
	}
	before, ok := tt.AccessByRole(ui.RoleText, status)
	if !ok || before.Name != status {
		t.Fatalf("the dialog does not expose the whole status: found %v, %+v", ok, before)
	}
	tt.Scroll(before.Bounds.Center(), 0, 10000)
	after, ok := tt.AccessByRole(ui.RoleText, status)
	if !ok || after.UnclippedBounds.Y >= before.UnclippedBounds.Y {
		t.Fatalf("the full status does not scroll: before %+v, after %+v", before, after)
	}
	if after.UnclippedBounds.Y+after.UnclippedBounds.H > after.Bounds.Y+after.Bounds.H+1 {
		t.Errorf("the end of the status is still below the dialog: %+v", after)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("close the full status: %v", err)
	}
	if err := tt.Focus(status); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if dialog, ok := tt.AccessByRole(ui.RoleDialog, title+" status"); !ok {
		t.Errorf("Enter did not open the full status dialog: %+v", dialog)
	}
	// Tab from Close reaches the text; End alone scrolls it to the end.
	if !tt.Focused("Close") {
		t.Error("the reopened full status did not start with Close focused")
	}
	idle := tt.Image()
	tt.Key(0, ui.KeyTab)
	keyboardBefore, ok := tt.AccessByRole(ui.RoleText, status)
	if !ok || !keyboardBefore.Focused {
		t.Fatalf("Tab did not focus the full status text: found %v, %+v", ok, keyboardBefore)
	}
	// Check the painted edge inside the viewport, not just the focus state:
	// the dialog's ScrollView clips a ring that is outside the text box.
	focused := tt.Image()
	r := keyboardBefore.Bounds
	y := r.Y + r.H/2
	best := 0.0
	for x := r.X; x < r.X+5; x++ {
		base := pixelAt(idle, x, y)
		best = max(best, contrast(pixelAt(focused, x, y), base, base))
	}
	if best < 3 {
		t.Errorf("focused status edge contrast = %.2f:1, want at least 3:1", best)
	}
	tt.Key(0, ui.KeyEnd)
	keyboardAfter, ok := tt.AccessByRole(ui.RoleText, status)
	if !ok || keyboardAfter.UnclippedBounds.Y >= keyboardBefore.UnclippedBounds.Y {
		t.Errorf("End did not scroll the full status: before %+v, after %+v", keyboardBefore, keyboardAfter)
	}
	if keyboardAfter.UnclippedBounds.Y+keyboardAfter.UnclippedBounds.H > keyboardAfter.Bounds.Y+keyboardAfter.Bounds.H+1 {
		t.Errorf("the end of the status is still below the dialog after End: %+v", keyboardAfter)
	}
	tt.Key(0, ui.KeyEscape)

	if err := tt.Click("Page 01"); err != nil {
		t.Fatalf("the first page is not clickable beside the card: %v", err)
	}
	tt.Scroll(ui.Point{X: 100, Y: 300}, 0, 10000)
	if err := tt.Click("Page 20"); err != nil {
		t.Fatalf("the last page is not clickable after scrolling: %v", err)
	}
	if shell.Selected() != "page-19" {
		t.Errorf("clicking the last page selected %q", shell.Selected())
	}
	tt.Scroll(ui.Point{X: 100, Y: 300}, 0, -10000)
	if err := tt.Click("Page 01"); err != nil {
		t.Fatalf("the first page is not clickable after scrolling back: %v", err)
	}
	if shell.Selected() != "page-00" {
		t.Errorf("clicking the first page after scrolling back selected %q", shell.Selected())
	}
	if err := tt.Focus("Page 01"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	for i, item := range items {
		if shell.Selected() != item.ID || !tt.HasText(item.ID) {
			t.Errorf("keyboard page %d: selected %q, content has its ID %v", i, shell.Selected(), tt.HasText(item.ID))
		}
		if i+1 < len(items) {
			tt.Key(0, ui.KeyDown)
		}
	}
}
