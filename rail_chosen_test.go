package frostui

import (
	"fmt"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The rail's chosen item is drawn in the pale selected fill with the
// selected text, whether the rail has the focus or not, light and dark,
// with and without high contrast. With the focus, MyGo drew it on the
// solid accent under the selected text, at 1.70:1. Its title and its
// badge are held to the kit's targets for text: 4.5:1, and 7:1 under high
// contrast.
func TestRailChosenItemReadsWithAndWithoutFocus(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	for _, dark := range []bool{false, true} {
		for _, high := range []bool{false, true} {
			name := fmt.Sprintf("dark %v, high contrast %v", dark, high)
			var sh Shell
			sh.Select("overview")
			var th *ui.Theme
			tt := ui.NewTesterWith(func() {
				sh.View(Frame{
					Nav: func() []NavSection {
						return []NavSection{{Title: "System", Items: []NavItem{
							{ID: "overview", Title: "Overview", Icon: "view-grid"},
							{ID: "updates", Title: "Updates", Icon: "software-update-available", Badge: "12", BadgeTone: Accent},
						}}}
					},
					Content: func() {
						th = ui.Current().Theme()
						Title(sh.Selected())
						ui.Button("Elsewhere")
					},
				})
			}, 1280, 800, ui.TesterOptions{Dark: dark, Preferences: ui.Preferences{HighContrast: high}})
			want := 4.5
			if high {
				want = 7
			}
			// ink is the color in b that is farthest from ground: the core
			// of a glyph.
			ink := func(b ui.Rect, ground s.Color) s.Color {
				img := tt.Image()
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
			check := func(state string) {
				title := rect(t, tt, "Updates")
				// The item's face, between its title and its badge.
				face := pixel(tt, title.X+title.W+6, title.Y+title.H/2)
				if colorDistance(face, th.Accent) <= 12 {
					t.Errorf("%s, %s: the chosen item is the solid accent %v; want the selected fill", name, state, face)
				}
				if got := contrast(ink(title, face), face, face); got < want {
					t.Errorf("%s, %s: the chosen title on %v reads at %.2f:1; want at least %.1f:1", name, state, face, got, want)
				} else {
					t.Logf("%s, %s: face %v, title %.2f:1", name, state, face, got)
				}
				badge := rect(t, tt, "12")
				ground := pixel(tt, badge.X-2, badge.Y+badge.H/2)
				if got := contrast(ink(badge, ground), ground, ground); got < want {
					t.Errorf("%s, %s: the chosen item's badge on %v reads at %.2f:1; want at least %.1f:1", name, state, ground, got, want)
				}
			}
			if err := tt.Click("Updates"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if sh.Selected() != "updates" {
				t.Fatalf("%s: Selected = %q after clicking Updates", name, sh.Selected())
			}
			check("with the focus")
			if err := tt.Click("Elsewhere"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			check("without the focus")
		}
	}
}

// The keyboard's Tab onto the rail, with the pointer away, shows that the
// rail has the focus, and Tab off it that it has lost it. The chosen item
// stays the selected fill, its title held to 4.5:1 (7:1 under high
// contrast), and a focus ring drawn inside the rail stands out from its
// chrome by at least 3:1.
func TestRailShowsTheKeyboardFocus(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	type railCase struct {
		name string
		dark bool
		high bool
	}
	for _, tc := range []railCase{
		{name: "Frostyard light"},
		{name: "Frostyard dark", dark: true},
		{name: "Frostyard light, high contrast", high: true},
	} {
		prefs := ui.Preferences{HighContrast: tc.high}
		var sh Shell
		sh.Select("general")
		var th *ui.Theme
		tt := ui.NewTesterWith(func() {
			sh.View(Frame{
				Nav: func() []NavSection {
					return []NavSection{{Items: []NavItem{
						{ID: "general", Title: "General", Icon: "preferences-system"},
						{ID: "sound", Title: "Sound", Icon: "audio-volume-high"},
					}}}
				},
				Content: func() { ui.Button("Elsewhere") },
			})
			th = ui.Current().Theme()
		}, 1000, 700, ui.TesterOptions{Dark: tc.dark, Preferences: prefs})
		tt.MoveTo(ui.Point{X: 900, Y: 650})
		tt.Frame()
		if _, ok := frostyardColors(th); !ok {
			t.Fatalf("%s: the window's theme is not Frostyard", tc.name)
		}
		want := 4.5
		if tc.high {
			want = 7
		}
		title := rect(t, tt, "General")
		face := func() s.Color { return pixel(tt, title.X+title.W+6, title.Y+title.H/2) }
		// edge is the rail's left edge at mid height, where a ring drawn
		// inside it goes.
		edge := func() []s.Color {
			var px []s.Color
			for x := float32(0); x < 8; x++ {
				px = append(px, pixel(tt, x, 350))
			}
			return px
		}
		before, idle := face(), edge()
		// The top bar's palette field comes before the rail.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("General") {
			t.Fatalf("%s: Tab did not put the focus in the rail", tc.name)
		}
		focused, ring := face(), edge()
		tt.Key(0, ui.KeyTab)
		if tt.Focused("General") {
			t.Fatalf("%s: another Tab left the focus in the rail", tc.name)
		}
		after, left := face(), edge()
		k := ColorsOf(th)
		fill := k.SelectedFill.Over(k.Chrome)
		for _, f := range []s.Color{before, focused, after} {
			if colorDistance(f, fill) > 12 {
				t.Errorf("%s: the chosen item is %v; want the selected fill %v with and without the focus", tc.name, f, fill)
			}
		}
		best := 0.0
		for i := range ring {
			best = max(best, contrast(ring[i], idle[i], idle[i]))
		}
		t.Logf("%s: focus ring inside the rail %.2f:1 on its chrome", tc.name, best)
		if best < 3 {
			t.Errorf("%s: with the focus, the rail's left edge %v differs from %v by %.2f:1; want a ring of at least 3:1", tc.name, ring, idle, best)
		}
		for i := range left {
			if left[i] != idle[i] {
				t.Errorf("%s: after Tab off the rail its edge is %v; want %v as before", tc.name, left, idle)
				break
			}
		}
		img := tt.Image()
		ink, far := focused, -1
		for y := title.Y; y < title.Y+title.H; y++ {
			for x := title.X; x < title.X+title.W; x++ {
				if p := pixelAt(img, x, y); colorDistance(p, focused) > far {
					ink, far = p, colorDistance(p, focused)
				}
			}
		}
		if got := contrast(ink, focused, focused); got < want {
			t.Errorf("%s: the chosen title on %v reads at %.2f:1; want at least %.1f:1", tc.name, focused, got, want)
		}
	}
}
