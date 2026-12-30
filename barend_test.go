package frostui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The window and the window controls of frostyard/frostui#11.
const barTestWidth, barTestHeight = 1200, 700

var barTestControls = ui.TitleBar{Height: TopBarHeight, Left: 70, Right: 110}

// TestShellBarEndStaysInTheWindow guards frostyard/frostui#11 in
// the command center's bar: the field did not give way, and the trailing
// controls ran under the window controls and out of the window.
func TestShellBarEndStaysInTheWindow(t *testing.T) {
	for _, tc := range []struct {
		width   int
		compact bool
	}{{width: 900}, {width: 760, compact: true}} {
		var s Shell
		s.Brand.Name = "Example"
		tt := ui.NewTester(func() {
			s.View(Frame{
				Actions:     func() { IconButton("view-refresh", "App item") },
				Menu:        func(m *ui.Menu) { m.Item("About") },
				ConsoleData: NewConsole(16),
				Content:     func() {},
			})
		}, float32(tc.width), barTestHeight)
		tt.SetTitleBar(barTestControls)
		tt.Frame()
		barEndClear(t, tt, tc.width, barTestControls, "Example", paletteLabel, "App item", "Console (Ctrl J)", "Main menu")
		barApart(t, tt, tc.width, "Example", paletteLabel, "App item", "Console (Ctrl J)", "Main menu")
		paletteCompact(t, tt, tc.width, tc.compact, paletteFieldLeast)
		barEndWorks(t, tt, tc.width, &s.Palette, &s.Console)
	}
}

// barEndClear fails t unless each named element shows, inside the window
// and clear of its controls.
func barEndClear(t *testing.T, tt *ui.Tester, w int, controls ui.TitleBar, names ...string) {
	t.Helper()
	for _, name := range names {
		r := rect(t, tt, name)
		if r.W <= 0 || r.H <= 0 || r.X < controls.Left || r.X+r.W > float32(w)-controls.Right {
			t.Errorf("window %v: %q at %+v, not between the window controls (%v to %v)", w, name, r, controls.Left, float32(w)-controls.Right)
		}
	}
}

// barApart fails t when two of the named elements that show overlap.
func barApart(t *testing.T, tt *ui.Tester, w int, names ...string) {
	t.Helper()
	for i, a := range names {
		ra := rect(t, tt, a)
		for _, b := range names[i+1:] {
			rb := rect(t, tt, b)
			if ra.W > 0 && rb.W > 0 && ra.X < rb.X+rb.W && rb.X < ra.X+ra.W && ra.Y < rb.Y+rb.H && rb.Y < ra.Y+ra.H {
				t.Errorf("window %v: %q at %+v overlaps %q at %+v", w, a, ra, b, rb)
			}
		}
	}
}

// paletteCompact fails t unless the palette's control is the compact
// button when compact says so, with the field's name, tooltip and key, and
// otherwise the field, no narrower than least.
func paletteCompact(t *testing.T, tt *ui.Tester, w int, compact bool, least float32) {
	t.Helper()
	r := rect(t, tt, paletteLabel)
	_, key := tt.Find("Ctrl")
	if !compact {
		if r.W < least || !key {
			t.Errorf("window %v: the field is %v wide (least %v), key shown %v", w, r.W, least, key)
		}
		return
	}
	a, ok := tt.AccessByRole(ui.RoleButton, paletteLabel)
	if r.W >= least || key || !ok || a.Description != paletteTooltip || a.KeyShortcuts != "Ctrl+K" {
		t.Errorf("window %v: not the compact field: %v wide, key shown %v, %+v", w, r.W, key, a)
	}
}

// barEndWorks clicks the main menu, the palette's control and the
// console's button, and presses Ctrl K.
func barEndWorks(t *testing.T, tt *ui.Tester, w int, p *Palette, console *ConsoleView) {
	t.Helper()
	if err := tt.Click("Main menu"); err != nil {
		t.Fatalf("window %v: %v", w, err)
	}
	if !slices.Contains(tt.Menu(), "About") {
		t.Errorf("window %v: the main menu shows %v", w, tt.Menu())
	}
	tt.CloseMenu()
	if err := tt.Click(paletteLabel); err != nil {
		t.Fatalf("window %v: %v", w, err)
	}
	if !p.Showing() {
		t.Errorf("window %v: a click did not open the palette", w)
	}
	p.Hide()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	if !p.Showing() {
		t.Errorf("window %v: Ctrl K did not open the palette", w)
	}
	p.Hide()
	tt.Frame()
	if err := tt.Click("Console (Ctrl J)"); err != nil {
		t.Fatalf("window %v: %v", w, err)
	}
	if !console.IsOpen() {
		t.Errorf("window %v: the button did not open the console", w)
	}
}

func TestShellPaletteUsesAvailableRoom(t *testing.T) {
	var shell Shell
	shell.Brand.Name = "Example"
	const width = 1280
	tt := ui.NewTester(func() {
		shell.View(Frame{
			Actions:     func() { IconButton("view-refresh", "App item") },
			Menu:        func(m *ui.Menu) { m.Item("About") },
			ConsoleData: NewConsole(16),
			Content:     func() { Muted(paletteLabel).Style(style.AlignSelf(style.Start)).Label("Unconstrained label") },
		})
	}, width, 600)
	t.Cleanup(tt.Close)
	controls := ui.TitleBar{Height: TopBarHeight, Right: 120}
	tt.SetTitleBar(controls)
	for _, tc := range []struct {
		name  string
		scale float32
	}{{name: "default", scale: 1}, {name: "large text", scale: 2}} {
		t.Run(tc.name, func(t *testing.T) {
			tt.SetPreferences(ui.Preferences{TextScale: tc.scale})
			tt.Frame()
			barEndClear(t, tt, width, controls, "Example", paletteLabel, "App item", "Console (Ctrl J)", "Main menu")
			barApart(t, tt, width, "Example", paletteLabel, "App item", "Console (Ctrl J)", "Main menu")
			field := rect(t, tt, paletteLabel)
			label := rect(t, tt, "Unconstrained label")
			ctrl := rect(t, tt, "Ctrl")
			// The label needs room before the shortcut, in addition to the
			// leading inset, search icon, two gaps and Ctrl key padding.
			room := ctrl.X - field.X - (10 + 16*tc.scale + 2*SpaceS + 6)
			if room < label.W {
				t.Errorf("palette label has %.1f DIPs before the shortcut, needs %.1f", room, label.W)
			}
		})
	}
}
