package frostui

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The palette's chosen row is drawn in the pale selected fill, as the
// source list's is, so its muted detail and its key hints read on it,
// light and dark. On MyGo's solid accent the detail kept its muted gray
// and could not be read.
func TestPaletteChosenRowKeepsItsDetailReadable(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	notes := PaletteSource{ID: "notes", Title: "Notes", Query: func(q *PaletteQuery) {
		q.Reply([]PaletteItem{{ID: "garden", Title: "Garden plan", Detail: "Projects", Keys: []string{"Ctrl", "M"}, Run: func() {}}})
	}}
	for _, dark := range []bool{false, true} {
		p := &Palette{Sources: []PaletteSource{notes}}
		var th *ui.Theme
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			Adapt()
			th = c.Theme()
			Title("Page")
			p.View(func() []Command { return nil })
		}, 1000, 700, ui.TesterOptions{Dark: dark})
		p.ShowSource("notes")
		tt.Frame()
		tt.Frame()
		tt.Type("gar")
		tt.Frame()
		if a, ok := tt.AccessByRole(ui.RoleListItem, "Garden plan, Projects"); !ok || !a.Selected {
			t.Fatalf("dark %v: the only row is not chosen: %+v, %v", dark, a, ok)
		}
		detail := rect(t, tt, "Projects")
		img := tt.Image()
		// The detail grows to the key hints; its far end is the row's fill.
		fill := pixelAt(img, detail.X+detail.W-3, detail.Y+detail.H/2)
		if colorDistance(fill, th.Accent) <= 12 {
			t.Errorf("dark %v: the chosen row is the solid accent %v; want the selected fill", dark, fill)
		}
		ink := func(b ui.Rect) s.Color {
			best, far := fill, -1
			for y := b.Y; y < b.Y+b.H; y++ {
				for x := b.X; x < b.X+b.W; x++ {
					if p := pixelAt(img, x, y); colorDistance(p, fill) > far {
						best, far = p, colorDistance(p, fill)
					}
				}
			}
			return best
		}
		words := detail
		words.W = min(words.W, 70) // "Projects" itself, not the empty rest.
		t.Logf("dark %v: row %v, detail %.2f:1", dark, fill, contrast(ink(words), fill, fill))
		if c := contrast(ink(words), fill, fill); c < 3 {
			t.Errorf("dark %v: the detail's ink %v on the chosen row %v is %.2f:1; want at least 3:1", dark, ink(words), fill, c)
		}
		if c := contrast(ink(rect(t, tt, "M")), fill, fill); c < 3 {
			t.Errorf("dark %v: the key hint on the chosen row reads at %.2f:1; want at least 3:1", dark, c)
		}
	}
}
