package main

import (
	"image"
	"image/color"
	"testing"
)

// TestLabelColoursSampling pins the sampler's determinism and its failures: a
// tie between two ink colours resolves by RGB, and a frame with no ink is an
// error rather than a zero-contrast pass.
func TestLabelColoursSampling(t *testing.T) {
	t.Run("a tied ink resolves by RGB", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 6, 4))
		track := color.NRGBA{R: 0xee, G: 0xee, B: 0xee, A: 255}
		dark, light := color.NRGBA{R: 0x20, G: 0x30, B: 0x40, A: 255}, color.NRGBA{R: 0x30, G: 0x20, B: 0x10, A: 255}
		for y := 0; y < 4; y++ {
			for x := 0; x < 6; x++ {
				c := track
				switch {
				case y == 1 && x < 3:
					c = dark
				case y == 2 && x < 3:
					c = light
				}
				img.SetNRGBA(x, y, c)
			}
		}
		bg, fg, solid, err := labelColours(img, image.Rect(0, 0, 6, 4))
		if err != nil {
			t.Fatalf("labelColours: %v", err)
		}
		if bg != track {
			t.Errorf("background = #%02x%02x%02x, want the track", bg.R, bg.G, bg.B)
		}
		// Both inks repeat 3 times; the total tie-break picks the lower red.
		if fg != dark || solid != 3 {
			t.Errorf("ink = #%02x%02x%02x with %d pixels, want the lower-red tied colour with 3", fg.R, fg.G, fg.B, solid)
		}
	})

	t.Run("a frame with no ink is an error", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
		for y := 0; y < 3; y++ {
			for x := 0; x < 4; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: 0xd0, G: 0xd0, B: 0xd0, A: 255})
			}
		}
		if _, _, _, err := labelColours(img, image.Rect(0, 0, 4, 3)); err == nil {
			t.Fatal("labelColours found ink in a frame of one colour")
		}
	})
}
