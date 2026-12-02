package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A tour runs once in each theme, as a test of its own: on a target each
// test is a process, and on the web target only a process's first app
// writes its pictures.

// TestMain starts NSGo's test host, so the tours also run in a real window
// (make gallery-pictures), where each Screenshot is a PNG.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func start(t *testing.T, dark bool, width, height core.Points, observe ...func(*core.Scope)) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		for _, f := range observe {
			f(cx)
		}
		return root(cx)
	}, nsgotest.Size(width, height),
		nsgotest.Environment(core.Environment{OS: "linux", Idiom: core.IdiomDesktop, PixelRatio: 1, Dark: dark}))
}

func look(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

// The standard window with a message open, with none, and narrow.
func TestPicturesOfTheWindow(t *testing.T)       { picturesOfTheWindow(t, false) }
func TestPicturesOfTheWindowInDark(t *testing.T) { picturesOfTheWindow(t, true) }

func picturesOfTheWindow(t *testing.T, dark bool) {
	a := start(t, dark, 1280, 820)
	a.WaitFor("label:Your trip to Lisbon: itinerary", 5*time.Second)
	a.Screenshot("window-" + look(dark))
	// The filter is NSGo's segmented tabs, and the toolbar its toolbar:
	// a control of another kind fails here (rule 11).
	a.Find("role:tab Unread")
	a.Find("role:toolbar")
}

func TestPicturesOfANarrowWindow(t *testing.T)       { picturesOfANarrowWindow(t, false) }
func TestPicturesOfANarrowWindowInDark(t *testing.T) { picturesOfANarrowWindow(t, true) }

func picturesOfANarrowWindow(t *testing.T, dark bool) {
	a := start(t, dark, 620, 820)
	a.WaitFor("label:Your trip to Lisbon: itinerary", 5*time.Second)
	a.Screenshot("window-narrow-" + look(dark))
}

// Each page of controls, in both themes.
func TestPicturesOfThePages(t *testing.T)       { picturesOfThePages(t, false) }
func TestPicturesOfThePagesInDark(t *testing.T) { picturesOfThePages(t, true) }

func picturesOfThePages(t *testing.T, dark bool) {
	a := start(t, dark, 1280, 1100)
	a.Press("text:Controls and colors")
	for _, p := range pages {
		// A pipeline's running step turns a spinner, and a picture of it is
		// not the same twice; its own tour takes it under reduced motion.
		if p.id == "pipeline" {
			continue
		}
		a.Press("sidebar-panel >> text:" + p.title)
		a.Settle()
		a.Screenshot("page-" + p.id + "-" + look(dark))
	}
}

// The pipeline page: an update and an install run, every state, a failure
// with its error, and the bar with a fraction and at its start.
func TestPicturesOfThePipeline(t *testing.T)       { picturesOfThePipeline(t, false) }
func TestPicturesOfThePipelineInDark(t *testing.T) { picturesOfThePipeline(t, true) }

func picturesOfThePipeline(t *testing.T, dark bool) {
	// Reduced motion leaves the running step's ring where it starts, so two
	// takes of the picture are the same bytes.
	a := nsgotest.Start(t, root, nsgotest.Size(1280, 820),
		nsgotest.Environment(core.Environment{OS: "linux", Idiom: core.IdiomDesktop, PixelRatio: 1, Dark: dark, ReduceMotion: true}))
	a.Press("text:Controls and colors")
	a.Press("sidebar-panel >> text:A pipeline")
	for _, word := range []string{"Ready", "Queued", "Running", "Done", "Failed", "Held", "Skipped"} {
		if !a.Exists("text:" + word) {
			t.Errorf("the pipeline page does not show %q", word)
		}
	}
	if !a.Exists("label:Update run") || !a.Exists("label:Pipeline") {
		t.Errorf("the runs are not named")
	}
	a.Screenshot("pipeline-runs-" + look(dark))
}

// The open states: a confirmation, a form in a dialog, and a menu.
func TestPicturesOfTheOverlays(t *testing.T)       { picturesOfTheOverlays(t, false) }
func TestPicturesOfTheOverlaysInDark(t *testing.T) { picturesOfTheOverlays(t, true) }

func picturesOfTheOverlays(t *testing.T, dark bool) {
	a := start(t, dark, 1280, 820)
	a.Press("text:Controls and colors")
	a.Press("sidebar-panel >> text:Dialogs and menus")
	a.Press("text:Delete message…")
	a.WaitFor("role:alertdialog", 5*time.Second)
	a.Screenshot("overlay-confirm-" + look(dark))
	a.Press("role:button Cancel")
	a.Press("text:New mailbox…")
	a.WaitFor("label:Name", 5*time.Second)
	a.Screenshot("overlay-form-" + look(dark))
	a.Press("role:button Cancel")
	a.Press("role:button More")
	a.WaitFor("text:Show headers", 5*time.Second)
	a.Screenshot("overlay-menu-" + look(dark))
}

func TestCompactSortSelector(t *testing.T) {
	const (
		hostID   = "id:compact-selector-host"
		buttonID = "id:compact-selector"
		caption  = "id:compact-selector-caption"
		leading  = "id:compact-selector-icon"
		chevron  = "id:compact-selector-chevron"
		initial  = "Updated by the project team"
		short    = "Newest"
		iconless = "Alphabetical by project title"
	)
	var scope *core.Scope
	a := start(t, false, 1280, 820, func(cx *core.Scope) { scope = cx })
	a.Press("text:Controls and colors")
	a.Press("sidebar-panel >> text:Dialogs and menus")
	host := a.Find(hostID)
	if host.Props.Role != core.RoleToolbar || host.Bounds().Size.Width != 160 {
		t.Fatalf("host role = %v, width = %v; want a 160-point toolbar", host.Props.Role, host.Bounds().Size.Width)
	}
	anchor := a.Find(hostID + " >> " + buttonID).ID
	right := func(b core.Bounds) core.Points { return b.Origin.X + b.Size.Width }
	bottom := func(b core.Bounds) core.Points { return b.Origin.Y + b.Size.Height }
	inside := func(id string, outer core.Bounds) core.Bounds {
		t.Helper()
		b := a.Find(id).Bounds()
		if !(b.Size.Width > 0 && b.Size.Height > 0 && b.Origin.X >= outer.Origin.X && b.Origin.Y >= outer.Origin.Y &&
			right(b) <= right(outer) && bottom(b) <= bottom(outer)) {
			t.Fatalf("%s bounds %v do not fit in %v", id, b, outer)
		}
		return b
	}
	checkFace := func(name string, withIcon, fits bool) core.Bounds {
		t.Helper()
		button := a.Find("role:button " + name)
		if button.ID != anchor || button.Props.Label != name {
			t.Fatalf("button %q: got anchor %v, name %q; want anchor %v", name, button.ID, button.Props.Label, anchor)
		}
		bounds := inside(buttonID, host.Bounds())
		glyph := func(id string) core.Bounds {
			t.Helper()
			b := inside(id, bounds)
			if b.Size != (core.Size{Width: 14, Height: 14}) {
				t.Fatalf("%s size = %v; want 14 by 14 points", id, b.Size)
			}
			return b
		}
		text := a.Find(caption)
		if text.Text != name || text.MaxLines != 1 || text.Ellipsize != core.EllipsizeTail {
			t.Fatalf("caption = %q, max lines = %d, ellipsize = %v; want %q on one line with tail ellipsis", text.Text, text.MaxLines, text.Ellipsize, name)
		}
		b := inside(caption, bounds)
		if arrow := glyph(chevron); right(b) > arrow.Origin.X {
			t.Fatalf("caption %v overlaps chevron %v", b, arrow)
		}
		if withIcon {
			if icon := glyph(leading); right(icon) > b.Origin.X {
				t.Fatalf("leading icon %v overlaps caption %v", icon, b)
			}
		} else if a.Exists(leading) {
			t.Fatal("the iconless choice still shows a leading icon")
		}
		// Measure with this surface's text engine and the caption's resolved font.
		font := text.TextStyle.Font
		var natural core.Points
		a.Post(func() { natural = core.Points(scope.MeasureText(name, font).Width) })
		a.Settle()
		if natural <= 0 || (natural <= b.Size.Width) != fits {
			t.Fatalf("%q: natural width %v, caption width %v, want fits = %v", name, natural, b.Size.Width, fits)
		}
		return b
	}
	first := checkFace(initial, true, false)

	checkHint := func(name string) {
		t.Helper()
		// Query excludes the hidden, mounted tooltip before the hover.
		label := `text:"` + name + `"`
		if got := len(a.Query(label)); got != 1 {
			t.Fatalf("before hover, got %d visible copies of %q; want only the caption", got, name)
		}
		a.Hover(buttonID)
		a.Advance(time.Second)
		if got := len(a.Query(label)); got != 2 {
			t.Fatalf("after hover, got %d visible copies of %q; want caption and tooltip", got, name)
		}
		a.Hover("role:button More")
	}
	checkHint(initial)

	choose := func(name string) {
		t.Helper()
		a.Press(buttonID)
		a.Press("role:menu >> role:menuitem " + name)
		a.WaitForGone("role:menu", time.Second)
	}
	choose(short)
	checkFace(short, true, true)
	choose(iconless)
	last := checkFace(iconless, false, false)
	if first.Origin.X-last.Origin.X < 14 || last.Size.Width-first.Size.Width < 14 {
		t.Fatalf("removing the leading icon did not free its space: caption bounds %v → %v", first, last)
	}
	checkHint(iconless)

	choose(initial)
	a.Focus(`role:button "` + initial + `"`)
	if !a.Find(buttonID).Focused {
		t.Fatal("the initial button did not take keyboard focus")
	}
	a.Key("Return")
	a.Find("role:menu")
	a.Key("Escape")
	if a.Exists("role:menu") {
		t.Error("one Escape must close the open menu")
	}
	if button := a.Find(buttonID); button.ID != anchor || !button.Focused {
		t.Error("Escape did not return focus to the original button")
	}
}

// Opening the menu while its hover tooltip shows is one transition: the pointer
// stays on the trigger, the menu opens and the tooltip goes away.
func TestCompactSortSelectorOpensUnderHoverTooltip(t *testing.T) {
	const (
		buttonID = "id:compact-selector"
		initial  = "Updated by the project team"
	)
	a := start(t, false, 1280, 820)
	a.Press("text:Controls and colors")
	a.Press("sidebar-panel >> text:Dialogs and menus")

	// The tooltip's text repeats the trigger's caption and the menu option's,
	// and it stays mounted while hidden. Its overlay takes no pointer events,
	// which tells the tooltip apart from the caption and from the menu option.
	tooltip := func() *nsgotest.View {
		t.Helper()
		for _, text := range a.QueryMounted(`text:"` + initial + `"`) {
			for v := text.Parent; v != nil; v = v.Parent {
				if v.Props.PointerEvents == core.PointerEventsNone {
					return v
				}
			}
		}
		t.Fatal("the compact sort selector has no mounted tooltip")
		return nil
	}

	checkOpen := func() {
		t.Helper()
		a.Find("role:menu")
		a.Find("role:menu >> role:menuitem " + initial)
		if !tooltip().Style.Hidden {
			t.Fatal("the tooltip is still shown under the open menu")
		}
	}

	a.Hover(buttonID)
	a.Advance(time.Second) // past NSGo's half-second hover delay and its motion
	if tooltip().Style.Hidden {
		t.Fatal("the hover tooltip is hidden before the press")
	}
	a.Press(buttonID) // the pointer stays on the trigger
	checkOpen()
	a.Advance(time.Second) // no pointer movement: the menu and suppression hold
	checkOpen()
}

// More open states: a toast with its way back, a popover, and the palette.
func TestPicturesOfMoreOverlays(t *testing.T)       { picturesOfMoreOverlays(t, false) }
func TestPicturesOfMoreOverlaysInDark(t *testing.T) { picturesOfMoreOverlays(t, true) }

func picturesOfMoreOverlays(t *testing.T, dark bool) {
	a := start(t, dark, 1280, 820)
	a.Press("text:Controls and colors")
	a.Press("sidebar-panel >> text:Search, trees and popovers")
	a.Press("role:button Archive a message")
	a.WaitFor("text:Message archived", 5*time.Second)
	a.Screenshot("overlay-toast-" + look(dark))
	a.Press("role:button Remind me")
	a.WaitFor("text:Tomorrow at 8:00 AM", 5*time.Second)
	a.Screenshot("overlay-popover-" + look(dark))
	a.Key("Escape")
	a.Press("role:button Open the palette")
	a.WaitFor("text:Go to Calendar", 5*time.Second)
	a.Screenshot("overlay-palette-" + look(dark))
}
