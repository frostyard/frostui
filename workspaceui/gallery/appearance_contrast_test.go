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
// baseline (5.27 to 5.54:1), so a dark change shows here too.
//
// Method, comparable with the frostui#93 baseline: the label's own nsgotest
// frame is the sample (no hand-picked coordinates); the background is the
// modal RGB in it, and the glyph is the most frequent colour that repeats at
// least 3 times and lies at least half the maximum colour distance from the
// background, which leaves out single-pixel subpixel-antialias fringes.
// Relative luminance is WCAG 2's, unrounded. Ties sort by count, then RGB, so
// the sample is deterministic.
//
// It needs real pixels, so it requires the native target and skips headless:
//
//	make gallery-contrast
//
// which runs, from workspaceui/gallery,
//
//	GDK_BACKEND=x11 xvfb-run -a go tool nsgo test -target linux -run TestAppearanceChoiceLabelContrast .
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

					// The unselected label: "System" is chosen, so "Light" is
					// unselected. Its frame is 18 high; the page's own prose can
					// contain the word, so only the compact labels count.
					labels := labelFrames(t, a, "Light")
					if len(labels) != 2 {
						t.Fatalf("%d compact \"Light\" labels, want the header's and the page's", len(labels))
					}
					header, placement := labels[0], labels[1]
					for name, frame := range map[string]image.Rectangle{"header Actions": header, "page": placement} {
						if frame.Dx() <= 0 || frame.Dy() <= 0 || frame.Max.X > img.Bounds().Max.X || frame.Max.Y > img.Bounds().Max.Y {
							t.Fatalf("%s label frame %v is empty or outside the capture %v", name, frame, img.Bounds())
						}
						bg, fg, solid, err := labelColours(img, frame)
						if err != nil {
							t.Fatalf("%s: %v", name, err)
						}
						ratio := contrastRatio(fg, bg)
						if dark {
							// The dark baseline, measured on frostui#93's
							// renderer: 5.2741 (header, settings) to 5.5380
							// (fields). A lower value means a dark regression.
							const darkFloor = 5.0
							if ratio < darkFloor {
								t.Errorf("%s %s %s: unselected label is %.4f:1 (fg #%02x%02x%02x on #%02x%02x%02x), under the dark baseline floor %.1f:1",
									page.id, size.name, name, ratio, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B, darkFloor)
							}
							continue
						}
						if ratio < 4.5 {
							t.Errorf("%s %s %s: unselected label is %.4f:1 (fg #%02x%02x%02x on #%02x%02x%02x), under WCAG AA's 4.5:1 for this text",
								page.id, size.name, name, ratio, fg.R, fg.G, fg.B, bg.R, bg.G, bg.B)
						}
						_ = solid
					}
				})
			}
		}
	}
}

// labelFrames returns the frames of the compact text views showing word, the
// header's first, so a page's prose with the same word is left out.
func labelFrames(t *testing.T, a *nsgotest.App, word string) []image.Rectangle {
	t.Helper()
	var frames []image.Rectangle
	for _, v := range a.Query("text:" + word) {
		b := v.Bounds()
		w, h := int(b.Size.Width), int(b.Size.Height)
		// The segmented labels are 28 to 45 wide and 18 high at scale 1; the
		// page's own sentences are much wider or taller.
		if h != 18 || w < 20 || w > 50 {
			continue
		}
		frames = append(frames, image.Rect(int(b.Origin.X), int(b.Origin.Y), int(b.Origin.X)+w, int(b.Origin.Y)+h))
	}
	sort.Slice(frames, func(i, j int) bool { return frames[i].Min.Y < frames[j].Min.Y })
	return frames
}

// labelColours returns the label's background and solid glyph colours, and how
// many pixels made the glyph, from one capture.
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
		return entries[i].c.R < entries[j].c.R || entries[i].c.R == entries[j].c.R && entries[i].c.G < entries[j].c.G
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
