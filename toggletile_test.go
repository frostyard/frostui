package frostui

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A tile's title wraps to a second line, as ChairLift's "Developer tools:
// compilers, debuggers and container tools", which one line cut to
// "Developer tools: compile…". The tile grows to hold the title and the
// line under it at 100% and 150% text, widens with the text, and the
// tiles of a row stay one height.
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
		// The tile widens with the text, so a larger text shows as much.
		if tile.W != 210*scale {
			t.Errorf("%s: the tile is %.0f wide; want %.0f", name, tile.W, 210*scale)
		}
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

// A title that is one long word, as feature metadata can be, stays inside
// its tile: none of its ink reaches the tile's right padding, the gap to
// the next tile or that tile, at 100% and 150% text.
func TestToggleTileKeepsALongWordInside(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	const word = "containerdevelopmenttoolchainscompilersanddebuggers"
	for _, scale := range []float32{1, 1.5} {
		name := fmt.Sprintf("text at %.0f%%", scale*100)
		tt := ui.NewTesterWith(func() {
			Adapt()
			TileGrid().Children(func() {
				ToggleTile("applications-development", word, "Off", false, false, func() {})
				ToggleTile("application-x-addon", "Docker", "On · 28.5", true, false, func() {})
			})
		}, 730, 500, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale}})
		tt.Frame()
		tile, sub, next := rect(t, tt, word), rect(t, tt, "Off"), rect(t, tt, "Docker")
		img := tt.Image()
		face := pixelAt(img, tile.X+tile.W-6, tile.Y+4)
		ground := pixelAt(img, tile.X+tile.W+2, tile.Y+tile.H+4)
		// The title's lines lie between the icon and the line under it.
		top, bottom := tile.Y+14+34, sub.Y
		inside, past := float32(-1), float32(-1)
		for y := top; y < bottom; y++ {
			for x := tile.X + 14; x < tile.X+tile.W-1; x++ {
				if colorDistance(pixelAt(img, x, y), face) > 60 {
					inside = max(inside, x)
				}
			}
			if next.Y == tile.Y {
				for x := tile.X + tile.W + 1; x < next.X; x++ {
					if colorDistance(pixelAt(img, x, y), ground) > 30 {
						past = max(past, x)
					}
				}
			}
		}
		t.Logf("%s: tile %v, next %v, title ink to x %.0f, in the gap to %.0f", name, tile, next, inside, past)
		if edge := tile.X + tile.W - 14; inside >= edge {
			t.Errorf("%s: the title's ink reaches x %.0f, into the tile's padding from %.0f", name, inside, edge)
		}
		if past >= 0 {
			t.Errorf("%s: the title's ink crosses the gap to x %.0f", name, past)
		}
	}
}

// In a grid narrower than a tile's width at the text's size, as a 300
// window with 10 of padding at 150% text, the tile shrinks to the grid and
// its title stays inside it.
func TestToggleTileShrinksToANarrowGrid(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	const long = "Developer tools: compilers, debuggers and container tools"
	for _, scale := range []float32{1, 1.5} {
		name := fmt.Sprintf("text at %.0f%%", scale*100)
		tt := ui.NewTesterWith(func() {
			Adapt()
			ui.Column().Style(style.Width(style.Fill), style.Padding(10), style.Align(style.Stretch)).Children(func() {
				TileGrid().Children(func() {
					ToggleTile("applications-development", long, "Off", false, false, func() {})
					ToggleTile("application-x-addon", "Docker", "On · 28.5", true, false, func() {})
				})
			})
		}, 300, 500, ui.TesterOptions{Preferences: ui.Preferences{TextScale: scale}})
		tt.Frame()
		img := tt.Image()
		for _, title := range []string{long, "Docker"} {
			tile := rect(t, tt, title)
			t.Logf("%s: %q tile %v", name, title, tile)
			if tile.X < 10 || tile.X+tile.W > 290 {
				t.Errorf("%s: the tile %q is %v, outside the grid from 10 to 290", name, title, tile)
			}
		}
		tile, sub := rect(t, tt, long), rect(t, tt, "Off")
		face := pixelAt(img, tile.X+tile.W-6, tile.Y+4)
		ground := pixelAt(img, 295, tile.Y+4)
		for y := tile.Y + 14 + 34; y < sub.Y; y++ {
			for x := float32(0); x < 300; x++ {
				p := pixelAt(img, x, y)
				if x >= tile.X+tile.W-14 && x < tile.X+tile.W-1 && colorDistance(p, face) > 60 ||
					x >= tile.X+tile.W+1 && colorDistance(p, ground) > 30 {
					t.Fatalf("%s: the title's ink %v at (%.0f, %.0f) is past the tile's padding at %.0f", name, p, x, y, tile.X+tile.W-14)
				}
			}
		}
	}
}
