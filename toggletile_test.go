package frostui

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A tile's title wraps to a second line, as ChairLift's "Developer tools:
// compilers, debuggers and container tools", which one line cut to
// "Developer tools: compile…". The tile grows to hold the title and the
// line under it at 100% and 150% text, and the tiles of a row stay one
// height.
func TestToggleTileTitleWrapsToTwoLines(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	const long = "Developer tools: compilers, debuggers and container tools"
	for _, scale := range []float32{1, 1.5} {
		name := fmt.Sprintf("text at %.0f%%", scale*100)
		tt := ui.NewTesterWith(func() {
			Adapt()
			TileGrid().Children(func() {
				ToggleTile("applications-development", long, "Off", false, false, func() {})
				ToggleTile("application-x-addon", "Docker", "On · 28.5", true, false, func() {})
				ToggleTile("application-x-addon", "Incus", "Not installed", false, false, func() {})
			})
		}, 1000, 600, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale}})
		tt.Frame()
		tile, sub := rect(t, tt, long), rect(t, tt, "Off")
		img := tt.Image()
		// The tile's padding is 14 and its icon 34: the title is drawn
		// between them and the line under it.
		face := pixelAt(img, tile.X+tile.W-6, tile.Y+tile.H/2)
		lines, inLine := 0, false
		for y := tile.Y + 14 + 34; y < sub.Y; y++ {
			ink := false
			for x := tile.X + 14; x < tile.X+tile.W-14; x++ {
				if colorDistance(pixelAt(img, x, y), face) > 60 {
					ink = true
					break
				}
			}
			if ink && !inLine {
				lines++
			}
			inLine = ink
		}
		t.Logf("%s: tile %v, line under it %v, title on %d lines", name, tile, sub, lines)
		if lines != 2 {
			t.Errorf("%s: the title is drawn on %d lines; want 2", name, lines)
		}
		if bottom := tile.Y + tile.H - 14; sub.Y+sub.H > bottom+0.5 {
			t.Errorf("%s: the line under the title ends at %.1f, past the tile's padding at %.1f", name, sub.Y+sub.H, bottom)
		}
		for _, other := range []string{"Docker", "Incus"} {
			if r := rect(t, tt, other); r.Y != tile.Y || r.H != tile.H {
				t.Errorf("%s: the tile %q is %v; want the row's %v", name, other, r, tile)
			}
		}
	}
}
