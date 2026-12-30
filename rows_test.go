package frostui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDisclosureCardShowsKeyboardFocus(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
	}{{name: "light"}, {name: "dark", dark: true}} {
		t.Run(tc.name, func(t *testing.T) {
			first, second := ui.NewSignal(false), ui.NewSignal(false)
			tt := ui.NewTesterWith(func() {
				Adapt()
				ui.Column().Children(func() {
					ui.Button("Reload")
					DisclosureCard(first, Disclosure{Title: "First row", Subtitle: "Details"})
					DisclosureCard(second, Disclosure{Title: "Second row", Subtitle: "Details"})
				})
			}, 420, 220, ui.TesterOptions{Dark: tc.dark})
			t.Cleanup(tt.Close)
			button, ok := tt.AccessByRole(ui.RoleButton, "First row")
			if !ok {
				t.Fatal("first disclosure button not found")
			}
			r := button.Bounds
			idle := tt.Image()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Reload") {
				t.Fatal("Tab did not focus Reload")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("First row") {
				t.Fatal("Tab did not focus the first disclosure")
			}
			focused := tt.Image()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Second row") {
				t.Fatal("Tab did not focus the second disclosure")
			}
			next := tt.Image()
			y := r.Y + r.H/2
			best := 0.0
			for x := r.X; x < r.X+5; x++ {
				base := pixelAt(idle, x, y)
				best = max(best, contrast(pixelAt(focused, x, y), base, base))
				if pixelAt(next, x, y) != base {
					t.Errorf("first row still marked after Tab at x=%v", x)
				}
			}
			if best < 3 {
				t.Errorf("focused edge contrast = %.2f:1, want at least 3:1", best)
			}
			tt.Key(0, ui.KeyEnter)
			if first.Peek() || !second.Peek() {
				t.Error("Enter did not open only the focused disclosure")
			}
		})
	}
}
