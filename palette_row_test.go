package frostui

import (
	"fmt"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The palette's chosen row is drawn in the pale selected fill, as the
// source list's is, so its title, its muted detail and its key hints read
// on it, light and dark, in Frostyard and in MyGo's own themes with an
// accent of the desktop's, with and without high contrast, and in a light
// theme whose text is barely readable on its background. On the solid
// accent the detail kept its muted gray and could not be read. The title
// and the detail are held to the kit's targets for text, 4.5:1 and 7:1
// under high contrast, and each key hint to the same on its own cap.
func TestPaletteChosenRowKeepsItsDetailReadable(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	notes := PaletteSource{ID: "notes", Title: "Notes", Query: func(q *PaletteQuery) {
		q.Reply([]PaletteItem{{ID: "garden", Title: "Garden plan", Detail: "Projects", Keys: []string{"Ctrl", "M"}, Run: func() {}}})
	}}
	red := s.Hex("#e01b24")
	// A theme is "frostyard" (Adapt), "mygo" (MyGo's own with the desktop's
	// accent) or "faint": MyGo's light one with its text and muted text
	// just over the floor on white, 4.74:1 and 4.54:1, or 7.57:1 and
	// 7:1 under high contrast.
	type paletteCase struct {
		theme      string
		dark, high bool
	}
	var cases []paletteCase
	for _, theme := range []string{"frostyard", "mygo"} {
		for _, dark := range []bool{false, true} {
			for _, high := range []bool{false, true} {
				cases = append(cases, paletteCase{theme, dark, high})
			}
		}
	}
	cases = append(cases, paletteCase{"faint", false, false}, paletteCase{"faint", false, true})
	for _, tc := range cases {
		name := fmt.Sprintf("%s, dark %v, high contrast %v", tc.theme, tc.dark, tc.high)
		// Text at twice the size: at 1x a thin font (Noto Sans) covers no pixel
		// of the detail fully, and its ink reads lighter than the color drawn.
		prefs := ui.Preferences{HighContrast: tc.high, TextScale: 2}
		if tc.theme != "frostyard" {
			prefs.Accent = red
		}
		p := &Palette{Sources: []PaletteSource{notes}}
		var th *ui.Theme
		set := false
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			if tc.theme == "frostyard" {
				Adapt()
			} else if !set {
				set = true
				base := ui.LightTheme()
				if tc.dark {
					base = ui.DarkTheme()
				}
				own := base.WithPreferences(prefs)
				if tc.theme == "faint" {
					own.Text, own.TextMuted = s.Hex("#737373"), s.Hex("#767676")
					if tc.high {
						own.Text, own.TextMuted = s.Hex("#545454"), s.Hex("#595959")
					}
				}
				c.SetTheme(own)
			}
			th = c.Theme()
			Title("Page")
			p.View(func() []Command { return nil })
		}, 1000, 700, ui.TesterOptions{Dark: tc.dark, Preferences: prefs})
		p.ShowSource("notes")
		tt.Frame()
		tt.Frame()
		tt.Type("gar")
		tt.Frame()
		if _, ok := frostyardColors(th); ok != (tc.theme == "frostyard") {
			t.Fatalf("%s: the window's theme is Frostyard: %v", name, ok)
		}
		if a, ok := tt.AccessByRole(ui.RoleListItem, "Garden plan, Projects"); !ok || !a.Selected {
			t.Fatalf("%s: the only row is not chosen: %+v, %v", name, a, ok)
		}
		want := 4.5
		if tc.high {
			want = 7
		}
		detail := rect(t, tt, "Projects")
		img := tt.Image()
		// The detail grows to the key hints; its far end is the row's fill.
		fill := pixelAt(img, detail.X+detail.W-3, detail.Y+detail.H/2)
		if colorDistance(fill, th.Accent) <= 12 {
			t.Errorf("%s: the chosen row is the solid accent %v; want the selected fill", name, fill)
		}
		// ink is the color in b that is farthest from ground: the core of
		// a glyph.
		ink := func(b ui.Rect, ground s.Color) s.Color {
			best, far := ground, -1
			for y := b.Y; y < b.Y+b.H; y++ {
				for x := b.X; x < b.X+b.W; x++ {
					if p := pixelAt(img, x, y); colorDistance(p, ground) > far {
						best, far = p, colorDistance(p, ground)
					}
				}
			}
			return best
		}
		title := rect(t, tt, "Garden plan")
		got := contrast(ink(title, fill), fill, fill)
		t.Logf("%s: row %v, title %.2f:1", name, fill, got)
		if got < want {
			t.Errorf("%s: the title's ink %v on the chosen row %v is %.2f:1; want at least %.1f:1", name, ink(title, fill), fill, got, want)
		}
		words := detail
		words.W = min(words.W, 140) // "Projects" itself, not the empty rest.
		got = contrast(ink(words, fill), fill, fill)
		t.Logf("%s: row %v, detail %.2f:1", name, fill, got)
		if got < want {
			t.Errorf("%s: the detail's ink %v on the chosen row %v is %.2f:1; want at least %.1f:1", name, ink(words, fill), fill, got, want)
		}
		// A key hint's cap has a face of its own, in its padding just
		// before the letter.
		m := rect(t, tt, "M")
		face := pixelAt(img, m.X-3, m.Y+m.H/2)
		got = contrast(ink(m, face), face, face)
		t.Logf("%s: cap %v, key hint %.2f:1", name, face, got)
		if got < want {
			t.Errorf("%s: the key hint on its cap %v reads at %.2f:1; want at least %.1f:1", name, face, got, want)
		}
	}
}
