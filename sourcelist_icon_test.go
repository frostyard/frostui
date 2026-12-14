package frostui

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A row's icon and an Accent count show in the window's accent, as on
// 0.11: inside the tree's own theme, whose accent is the selected fill,
// Palette.Accent drew them in the gray of the sidebar, light and dark.
func TestSourceListIconsAndCountsShowInTheAccent(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	SetIcons(&Icons{cache: map[string]*ui.SVG{}}) // The kit's own icons, no desktop theme.
	t.Cleanup(func() { SetIcons(nil) })
	for _, dark := range []bool{false, true} {
		var accent s.Color
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			Adapt()
			accent = c.Theme().Resolve(s.Palette.Accent)
			ui.Column().Style(s.Width(280), s.Height(600), s.Align(s.Stretch)).Children(func() {
				mailList().View(mailSections).Style(s.Grow(1))
			})
		}, 700, 640, ui.TesterOptions{Dark: dark})
		row := rect(t, tt, "Projects")
		frame := tt.Image()
		best := 255
		// The icon is at the row's start, after the arrow.
		for y := int(row.Y); y < int(row.Y+row.H); y++ {
			for x := int(row.X); x < int(row.X)+60; x++ {
				p := frame.RGBAAt(x, y)
				best = min(best, colorDistance(s.RGB(p.R, p.G, p.B), accent))
			}
		}
		if best > 24 {
			t.Errorf("dark %v: no pixel of the Projects icon is near the accent %v (closest %d off)", dark, accent, best)
		}
		// Inbox's count has the Accent tone.
		count := rect(t, tt, "12")
		best = 255
		for y := int(count.Y); y < int(count.Y+count.H); y++ {
			for x := int(count.X); x < int(count.X+count.W); x++ {
				p := frame.RGBAAt(x, y)
				best = min(best, colorDistance(s.RGB(p.R, p.G, p.B), accent))
			}
		}
		if best > 24 {
			t.Errorf("dark %v: no pixel of Inbox's count %+v is near the accent %v (closest %d off)", dark, count, accent, best)
		}
	}
}
