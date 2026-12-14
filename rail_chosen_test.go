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

// Settings draws the same rail in the window's own theme. Its chosen item
// is the derived selected fill with the text on it, with and without the
// focus, in MyGo's light and dark themes with the desktop's accent and in
// a light theme whose text is barely readable on its background, with and
// without high contrast.
func TestSettingsRailChosenItemReadsInOtherThemes(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	type railCase struct {
		faint, dark, high bool
	}
	var cases []railCase
	for _, dark := range []bool{false, true} {
		for _, high := range []bool{false, true} {
			cases = append(cases, railCase{false, dark, high})
		}
	}
	cases = append(cases, railCase{true, false, false}, railCase{true, false, true})
	for _, tc := range cases {
		name := fmt.Sprintf("faint %v, dark %v, high contrast %v", tc.faint, tc.dark, tc.high)
		prefs := ui.Preferences{HighContrast: tc.high, Accent: s.Hex("#e01b24")}
		st := Settings{}
		var th *ui.Theme
		set := false
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			if !set {
				set = true
				base := ui.LightTheme()
				if tc.dark {
					base = ui.DarkTheme()
				}
				own := base.WithPreferences(prefs)
				if tc.faint {
					own.Text, own.TextMuted = s.Hex("#737373"), s.Hex("#767676")
					if tc.high {
						own.Text, own.TextMuted = s.Hex("#545454"), s.Hex("#595959")
					}
				}
				c.SetTheme(own)
			}
			th = c.Theme()
			st.View([]SettingsPage{
				{ID: "general", Title: "General", Icon: "preferences-system", Body: func() { ui.Button("Elsewhere") }},
				{ID: "sound", Title: "Sound", Icon: "audio-volume-high", Body: func() { ui.Button("Elsewhere") }},
			})
		}, 1000, 700, ui.TesterOptions{Dark: tc.dark, Preferences: prefs})
		tt.Frame()
		if _, ok := frostyardColors(th); ok {
			t.Fatalf("%s: the window's theme is Frostyard", name)
		}
		want := 4.5
		if tc.high {
			want = 7
		}
		check := func(state string) {
			title := rect(t, tt, "Sound")
			face := pixel(tt, title.X+title.W+6, title.Y+title.H/2)
			if colorDistance(face, th.Accent) <= 12 {
				t.Errorf("%s, %s: the chosen item is the solid accent %v; want the selected fill", name, state, face)
			}
			img := tt.Image()
			best, far := face, -1
			for y := title.Y; y < title.Y+title.H; y++ {
				for x := title.X; x < title.X+title.W; x++ {
					if p := pixelAt(img, x, y); colorDistance(p, face) > far {
						best, far = p, colorDistance(p, face)
					}
				}
			}
			if got := contrast(best, face, face); got < want {
				t.Errorf("%s, %s: the chosen title %v on %v reads at %.2f:1; want at least %.1f:1", name, state, best, face, got, want)
			} else {
				t.Logf("%s, %s: face %v, title %.2f:1", name, state, face, got)
			}
		}
		if err := tt.Click("Sound"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		check("with the focus")
		if err := tt.Click("Elsewhere"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		check("without the focus")
	}
}
