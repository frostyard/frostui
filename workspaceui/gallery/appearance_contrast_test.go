package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestAppearanceChoiceLabelContrast measures the unselected label of the
// AppearanceChoice where the gallery places it — the shell header's Actions,
// the fields page's Appearance row, and the settings page's Appearance item —
// in both appearances and both shell layouts. It asserts WCAG AA's 4.5:1 for
// this small text in the light appearance, where frostui#93 measured 3.70 to
// 4.17:1 with NSGo's unselected alpha, and holds the dark appearance at its
// measured baseline (5.2741 to 5.5380:1): the dark floor below is a tolerance,
// not a claim about the measured values, which are logged exactly.
//
// Method, comparable with the frostui#93 baseline: the label is the "Light"
// tab of each Appearance tablist, with "System" selected and "Light" not; its
// own text frame is the sample (no hand-picked coordinates); the background is
// the modal RGB in it, and the glyph the most frequent colour that repeats at
// least 3 times and lies at least half the maximum colour distance from the
// background, which prefers the glyph's rendered core over its thin
// antialias fringe.
//
// That colour is a representative core of the ink as actually rasterized, not
// the palette's value: a label drawn over a tinted ground, as the header's
// Actions and the settings page's item are, can rasterize tinted subpixel
// pixels, so its sampled core carries that tint while the fields page's label
// over a neutral card stays neutral. The recorded ratios are therefore
// measurements of this rendering, kept to compare like with like.
//
// Relative luminance is WCAG 2's, unrounded. Ties sort by count, then by R, G
// and B, so the sample is deterministic; a frame whose colours are uniform has
// no ink and fails.
//
// This is a manually run native pixel check, not a gate. It needs real
// pixels, so it requires the native target and skips headless; regular CI
// runs the modeled checks instead: TestAppearanceChoiceLabelContrast in
// workspaceui/theme_test.go over the palettes' composed colours, and
// TestAppearanceChoiceLabelStylesAcrossSwitches in
// workspaceui/appearance_test.go over the labels' reactive styles. From the
// repository root, the same environment the gallery's other real-window
// targets use (GTK 4 under Xvfb, on X11); `go tool nsgo test` has no verbose
// flag, so the run prints its result line and the per-case ratios appear only
// with a failure:
//
//	cd workspaceui/gallery && env -u WAYLAND_DISPLAY GDK_BACKEND=x11 \
//	  XDG_SESSION_TYPE=x11 XDG_CONFIG_DIRS=/etc/xdg:$(pwd -P)/testdata/xdg \
//	  xvfb-run -a -s "-screen 0 1600x1200x24" go tool nsgo test -target linux \
//	  -run TestAppearanceChoiceLabelContrast .
func TestAppearanceChoiceLabelContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, size := range []struct {
			name string
			w, h core.Points
		}{{"wide", 1280, 820}, {"compact", 620, 820}} {
			for _, page := range []struct{ id, title string }{
				{"fields", "Fields and forms"},
				{"settings", "Settings"},
			} {
				t.Run(fmt.Sprintf("%s-%s-%s", page.id, size.name, look(dark)), func(t *testing.T) {
					a := start(t, dark, size.w, size.h)
					if !a.Exists("text:Controls and colors") {
						a.Press("role:button Navigation")
						a.Settle()
					}
					a.Press("text:Controls and colors")
					a.Settle()
					title := page.title
					if a.Exists("role:button Navigation") {
						a.Press("role:button Navigation")
						a.Settle()
					}
					selector := "sidebar-panel >> text:" + title
					if !a.Exists(selector) {
						selector = "text:" + title
					}
					a.Press(selector)
					a.Settle()

					img := a.Capture() // headless runs skip here

					// The two Appearance tablists: the header's Actions and the
					// page's own. Each has System selected and Light not.
					labels := appearanceLightFrames(t, a)
					if len(labels) != 2 {
						t.Fatalf("%d Appearance \"Light\" tabs, want the header's and the page's", len(labels))
					}
					for _, name := range []string{"header Actions", "page"} {
						frame := labels[name]
						if frame.Min.X < img.Bounds().Min.X || frame.Min.Y < img.Bounds().Min.Y ||
							frame.Max.X > img.Bounds().Max.X || frame.Max.Y > img.Bounds().Max.Y || frame.Empty() {
							t.Fatalf("%s label frame %v is empty or outside the capture %v", name, frame, img.Bounds())
						}
						bg, fg, solid, err := labelColours(img, frame)
						if err != nil {
							t.Fatalf("%s: %v", name, err)
						}
						ratio := contrastRatio(fg, bg)
						t.Logf("%s %s %s %s: fg #%02x%02x%02x on #%02x%02x%02x, %d ink pixels, %.4f:1",
							page.id, size.name, look(dark), name, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B, solid, ratio)
						if dark {
							// Tolerance under the measured dark baseline, which
							// is 5.2741 to 5.5380:1 on this renderer.
							const darkFloor = 5.0
							if ratio < darkFloor {
								t.Errorf("%s %s %s: unselected label is %.4f:1 (fg #%02x%02x%02x on #%02x%02x%02x), under the dark baseline tolerance %.1f:1",
									page.id, size.name, name, ratio, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B, darkFloor)
							}
							continue
						}
						if ratio < 4.5 {
							t.Errorf("%s %s %s: unselected label is %.4f:1 (fg #%02x%02x%02x on #%02x%02x%02x), under WCAG AA's 4.5:1 for this text",
								page.id, size.name, name, ratio, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B)
						}
					}
				})
			}
		}
	}
}

// appearanceLightFrames returns the text frame of the unselected "Light" tab in
// each Appearance tablist, keyed by placement, header first. It fails when a
// tablist does not have System selected and Light unselected, so a stray text
// cannot stand in for a tab.
func appearanceLightFrames(t *testing.T, a *nsgotest.App) map[string]image.Rectangle {
	t.Helper()
	type tab struct {
		view *nsgotest.View
		y    int
	}
	var lights, systems []tab
	for _, v := range a.Query("role:tablist >> role:tab Light") {
		if !v.Props.Selected {
			b := v.Bounds()
			lights = append(lights, tab{v, int(b.Origin.Y)})
		}
	}
	for _, v := range a.Query("role:tablist >> role:tab System") {
		if v.Props.Selected {
			b := v.Bounds()
			systems = append(systems, tab{v, int(b.Origin.Y)})
		}
	}
	sort.Slice(lights, func(i, j int) bool { return lights[i].y < lights[j].y })
	sort.Slice(systems, func(i, j int) bool { return systems[i].y < systems[j].y })
	if len(lights) != 2 || len(systems) != 2 {
		t.Fatalf("%d unselected Light tabs and %d selected System tabs, want 2 and 2", len(lights), len(systems))
	}
	// Every Light tab sits in the same tablist as a selected System tab.
	for _, light := range lights {
		paired := false
		for _, system := range systems {
			if light.view.Parent != nil && system.view.Parent == light.view.Parent {
				paired = true
			}
		}
		if !paired {
			t.Fatalf("a Light tab is not in a tablist whose System tab is selected")
		}
	}
	frame := func(v *nsgotest.View) image.Rectangle {
		text := textWithin(v, "Light")
		if text == nil {
			t.Fatalf("the Light tab has no text view")
		}
		b := text.Bounds()
		return image.Rect(int(b.Origin.X), int(b.Origin.Y), int(b.Origin.X)+int(b.Size.Width), int(b.Origin.Y)+int(b.Size.Height))
	}
	return map[string]image.Rectangle{"header Actions": frame(lights[0].view), "page": frame(lights[1].view)}
}

// textWithin returns the first text view under v showing content.
func textWithin(v *nsgotest.View, content string) *nsgotest.View {
	for _, child := range v.Children {
		if child.Text == content {
			return child
		}
		if found := textWithin(child, content); found != nil {
			return found
		}
	}
	return nil
}

// labelColours returns the label's background and solid glyph colours, and how
// many pixels made the glyph, from one capture. A frame with one colour has no
// ink, which is an error rather than a zero-contrast pass.
func labelColours(img image.Image, frame image.Rectangle) (bg, fg color.NRGBA, solid int, err error) {
	counts := map[color.NRGBA]int{}
	for y := frame.Min.Y; y < frame.Max.Y; y++ {
		for x := frame.Min.X; x < frame.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			c.A = 255
			counts[c]++
		}
	}
	if len(counts) == 0 {
		return bg, fg, 0, fmt.Errorf("no pixels in %v", frame)
	}
	type entry struct {
		c color.NRGBA
		n int
	}
	entries := make([]entry, 0, len(counts))
	for c, n := range counts {
		entries = append(entries, entry{c, n})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].n != entries[j].n {
			return entries[i].n > entries[j].n
		}
		if entries[i].c.R != entries[j].c.R {
			return entries[i].c.R < entries[j].c.R
		}
		if entries[i].c.G != entries[j].c.G {
			return entries[i].c.G < entries[j].c.G
		}
		return entries[i].c.B < entries[j].c.B
	})
	bg = entries[0].c
	distance := func(c color.NRGBA) float64 {
		dr, dg, db := float64(int(c.R)-int(bg.R)), float64(int(c.G)-int(bg.G)), float64(int(c.B)-int(bg.B))
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}
	maxDistance := 0.0
	for c := range counts {
		maxDistance = math.Max(maxDistance, distance(c))
	}
	if maxDistance == 0 {
		return bg, fg, 0, fmt.Errorf("the frame %v is one colour; it holds no ink", frame)
	}
	for _, e := range entries {
		if e.n < 3 || distance(e.c) < 0.5*maxDistance {
			continue
		}
		return bg, e.c, e.n, nil
	}
	return bg, fg, 0, fmt.Errorf("no solid glyph colour in %v; the frame may miss the label", frame)
}

// contrastRatio is WCAG 2's contrast ratio of two opaque colours, unrounded.
func contrastRatio(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if lb > la {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// relativeLuminance is WCAG 2's relative luminance of an sRGB colour.
func relativeLuminance(c color.NRGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}
