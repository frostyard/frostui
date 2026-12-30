package frostui

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestJobCardLongStatusKeepsRailPagesReachable(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("headless wasm has no native glyph renderer for this layout check")
	}
	const title = "Installing system update"
	status := strings.Repeat("The update server rejected the installation transaction with a detailed storage error; ", 12) + "End of the detailed error."
	q := NewJobs(func(func()) {}, nil)
	q.Enqueue(&Job{Title: title})
	q.Current().Status = "Working now"
	q.changed()
	items := make([]NavItem, 20)
	for i := range items {
		items[i] = NavItem{ID: fmt.Sprintf("page-%02d", i), Title: fmt.Sprintf("Page %02d", i+1), Icon: "folder"}
	}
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
	}, 1040, 640, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 1.5}})
	t.Cleanup(tt.Close)
	tt.UseScreenReader()
	tt.Frame()
	single := rect(t, tt, "Working now")
	q.Current().Status = status
	q.changed()
	tt.Frame()
	long := rect(t, tt, status)
	if long.H > 4*single.H+1 || long.Y+long.H > 640 {
		t.Fatalf("long status at %+v takes more than four lines of %+v in the 640-high window", long, single)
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
