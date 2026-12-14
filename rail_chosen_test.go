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

// Settings draws the same rail in the window's own theme, and the
// keyboard's Tab onto it, with the pointer away, shows that the rail has
// the focus and Tab off it that it has lost it. In MyGo's own light theme,
// with its accent and with a light desktop accent, the rail keeps MyGo's
// drawing: the chosen item on the accent with the focus and on
// SurfacePressed without. In Frostyard the chosen item stays the selected
// fill, its title held to 4.5:1 (7:1 under high contrast), and a focus ring
// drawn inside the rail stands out from its chrome by at least 3:1.
func TestSettingsRailShowsTheKeyboardFocus(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	type railCase struct {
		name        string
		brand, dark bool
		high        bool
		accent      string
	}
	for _, tc := range []railCase{
		{name: "MyGo light"},
		{name: "MyGo light, accent #f5c211", accent: "#f5c211"},
		{name: "Frostyard light", brand: true},
		{name: "Frostyard dark", brand: true, dark: true},
		{name: "Frostyard light, high contrast", brand: true, high: true},
	} {
		prefs := ui.Preferences{HighContrast: tc.high}
		if tc.accent != "" {
			prefs.Accent = s.Hex(tc.accent)
		}
		st := Settings{}
		var th *ui.Theme
		set := false
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			if tc.brand {
				Adapt()
			} else if !set {
				set = true
				c.SetTheme(ui.LightTheme().WithPreferences(prefs))
			}
			th = c.Theme()
			st.View([]SettingsPage{
				{ID: "general", Title: "General", Icon: "preferences-system", Body: func() { ui.Button("Elsewhere") }},
				{ID: "sound", Title: "Sound", Icon: "audio-volume-high", Body: func() { ui.Button("Elsewhere") }},
			})
		}, 1000, 700, ui.TesterOptions{Dark: tc.dark, Preferences: prefs})
		tt.MoveTo(ui.Point{X: 900, Y: 650})
		tt.Frame()
		if _, ok := frostyardColors(th); ok != tc.brand {
			t.Fatalf("%s: the window's theme is Frostyard: %v", tc.name, ok)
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
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("General") {
			t.Fatalf("%s: Tab did not put the focus in the rail", tc.name)
		}
		focused, ring := face(), edge()
		tt.Key(0, ui.KeyTab)
		if tt.Focused("General") {
			t.Fatalf("%s: a second Tab left the focus in the rail", tc.name)
		}
		after, left := face(), edge()
		if !tc.brand {
			// MyGo's own drawing, untouched by the kit.
			if colorDistance(focused, th.Accent) > 12 || colorDistance(before, th.SurfacePressed) > 12 || colorDistance(after, th.SurfacePressed) > 12 {
				t.Errorf("%s: the chosen item is %v, then %v with the focus, then %v; want MyGo's %v, %v, %v",
					tc.name, before, focused, after, th.SurfacePressed, th.Accent, th.SurfacePressed)
			}
			t.Logf("%s: chosen item %v, %v with the focus (%.2f:1 between them)", tc.name, before, focused, contrast(before, focused, focused))
			continue
		}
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
