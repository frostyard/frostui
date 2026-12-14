package frostui

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// threePanes is a sidebar, a list and a reader that takes the room left.
func threePanes() []Pane {
	text := func(s string) func() { return func() { ui.Text(s) } }
	return []Pane{
		{ID: "side", Label: "Sidebar", Width: 200, Min: 160, Max: 320, Collapsible: true, Content: text("side body")},
		{ID: "list", Label: "List", Width: 300, Min: 200, Max: 500, Content: text("list body")},
		{ID: "read", Label: "Reader", Min: 300, Content: text("read body")},
	}
}

// panesTester draws threePanes in a window width wide.
func panesTester(p *Panes, width int) *ui.Tester {
	return ui.NewTester(func() { p.View(threePanes).Style(style.Width(style.Fill), style.Height(style.Fill)) }, float32(width), 400)
}

func x(t *testing.T, tt *ui.Tester, s string) float32 {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("no %q in %q", s, tt.Texts())
	}
	return r.X
}

func drag(tt *ui.Tester, fromX, fromY, toX, toY float32) {
	tt.PressButton(ui.Point{X: fromX, Y: fromY}, 0, 1)
	tt.MoveTo(ui.Point{X: toX, Y: toY})
	tt.ReleaseButton(ui.Point{X: toX, Y: toY}, 0)
}

// layoutWidth is the width Layout gives the pane, which it leaves out
// while the pane has its default width def.
func layoutWidth(p *Panes, id string, def float32) float32 {
	if w, ok := p.Layout().Widths[id]; ok {
		return w
	}
	return def
}

// splitters counts the dividers assistive technology sees.
func splitters(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSplitter {
			n++
		}
	}
	return n
}

func TestPanesLayOutAtTheirWidths(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	if got := x(t, tt, "side body"); got != 0 {
		t.Errorf("side starts at %v", got)
	}
	if got := x(t, tt, "list body"); got != 201 {
		t.Errorf("list starts at %v, want 201", got)
	}
	if got := x(t, tt, "read body"); got != 502 {
		t.Errorf("reader starts at %v, want 502", got)
	}
}

func TestSeparatorDragsWithinItsBounds(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	drag(tt, 200, 100, 250, 100)
	if got := p.Layout().Widths["side"]; got != 250 {
		t.Errorf("dragged 50 right: side is %v", got)
	}
	if got := x(t, tt, "list body"); got != 251 {
		t.Errorf("the list follows to %v", got)
	}
	drag(tt, 250, 100, 900, 100)
	if got := p.Layout().Widths["side"]; got != 320 {
		t.Errorf("dragged past Max: side is %v", got)
	}
	drag(tt, 320, 100, 0, 100)
	if got := p.Layout().Widths["side"]; got != 160 {
		t.Errorf("dragged past Min: side is %v", got)
	}
}

// TestSeparatorKeepsTheFlexiblePaneItsMinimum stops a drag where the pane
// taking the room left reaches its Min, below the dragged pane's Max.
func TestSeparatorKeepsTheFlexiblePaneItsMinimum(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 900) // reader: 900-200-300-2 = 398
	drag(tt, 501, 100, 880, 100)
	if got := p.Layout().Widths["list"]; got != 398 {
		t.Errorf("list is %v: the reader was to keep its 300", got)
	}
}

func TestSeparatorIsASeparatorWithAValue(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	tt.Frame()
	// The first divider is the sidebar's: MyGo names every splitter
	// "Divider" and moves it 10 DIPs a step.
	a, ok := tt.AccessByRole(ui.RoleSplitter, "Divider")
	if !ok {
		t.Fatal("no splitter named Divider")
	}
	if a.Min != 160 || a.Max != 320 || a.Now != 200 || a.Step != 10 {
		t.Errorf("range %v..%v now %v step %v", a.Min, a.Max, a.Now, a.Step)
	}
	// MyGo's splitter tells no orientation.
	if !a.Focusable {
		t.Errorf("focusable %v", a.Focusable)
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Reader"); !ok {
		t.Error("the reader is not a region")
	}
}

func TestSeparatorMovesWithTheKeyboard(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Divider") {
		t.Fatal("Tab did not reach the first separator")
	}
	want := func(key ui.Key, w float32) {
		t.Helper()
		tt.Key(0, key)
		if got := layoutWidth(&p, "side", 200); got != w {
			t.Errorf("key %v: side is %v, want %v", key, got, w)
		}
		if a, _ := tt.AccessByRole(ui.RoleSplitter, "Divider"); a.Now != float64(w) {
			t.Errorf("key %v: the separator reads %v, want %v", key, a.Now, w)
		}
	}
	want(ui.KeyRight, 210)
	want(ui.KeyLeft, 200)
	want(ui.KeyHome, 160)
	want(ui.KeyEnd, 320)
	want(ui.KeyRight, 320)
}

func TestSeparatorAfterTheFlexiblePaneMovesTheWayItPoints(t *testing.T) {
	var p Panes
	tt := ui.NewTester(func() {
		p.View(func() []Pane {
			return []Pane{
				{ID: "work", Min: 100, Content: func() { ui.Text("work body") }},
				{ID: "right", Label: "Right", Width: 200, Min: 100, Content: func() { ui.Text("right body") }},
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 800, 300)
	drag(tt, 599, 100, 549, 100)
	if got := p.Layout().Widths["right"]; got != 250 {
		t.Errorf("dragged 50 left: the right pane is %v", got)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if got := p.Layout().Widths["right"]; got != 260 {
		t.Errorf("Left: the right pane is %v, want it to grow", got)
	}
}

func TestSeparatorRightToLeft(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	// The sidebar is on the right, so its line is 200 from the right edge.
	drag(tt, 799, 100, 749, 100)
	if got := p.Layout().Widths["side"]; got != 250 {
		t.Errorf("dragged 50 left: side is %v", got)
	}
}

func TestSeparatorDoubleClickResets(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	drag(tt, 200, 100, 250, 100)
	tt.ClickAt(ui.Point{X: 250, Y: 100})
	tt.ClickCount(ui.Point{X: 250, Y: 100}, 2)
	if _, ok := p.Layout().Widths["side"]; ok {
		t.Errorf("double click kept %v", p.Layout().Widths["side"])
	}
	if got := x(t, tt, "list body"); got != 201 {
		t.Errorf("the list is back at %v, want 201", got)
	}
}

func TestPanesCollapseAndShowAgain(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	p.Toggle("side")
	tt.Frame()
	if tt.HasText("side body") || p.Shown("side") || !p.Layout().Collapsed["side"] {
		t.Errorf("collapsed: %q, shown %v, layout %v", tt.Texts(), p.Shown("side"), p.Layout())
	}
	if got := x(t, tt, "list body"); got != 0 {
		t.Errorf("the list did not close up: %v", got)
	}
	if n := splitters(tt); n != 1 {
		t.Errorf("a collapsed pane keeps its divider: %d dividers", n)
	}
	p.Toggle("side")
	tt.Frame()
	if !tt.HasText("side body") || !p.Shown("side") || len(p.Layout().Collapsed) != 0 {
		t.Errorf("shown again: %q, layout %v", tt.Texts(), p.Layout())
	}
}

// TestSetCollapsedIgnoresWhatCannotHide leaves the saved layout and Shown
// alone for a pane not Collapsible, the pane that takes the room left and
// an ID no frame drew.
func TestSetCollapsedIgnoresWhatCannotHide(t *testing.T) {
	var p Panes
	tt := ui.NewTester(func() {
		panes := threePanes()
		panes[2].Collapsible = true // the pane that takes the room left
		p.View(func() []Pane { return panes }).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 1000, 400)
	tt.Frame()
	for _, id := range []string{"list", "read", "no-such-pane"} {
		p.SetCollapsed(id, true)
		if !p.Shown(id) {
			t.Errorf("%s reads as hidden", id)
		}
		p.Toggle(id)
		if !p.Shown(id) {
			t.Errorf("%s reads as hidden after a toggle", id)
		}
	}
	if len(p.Layout().Collapsed) != 0 {
		t.Errorf("the saved layout took %v", p.Layout().Collapsed)
	}
	tt.Frame()
	for _, want := range []string{"list body", "read body"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
}

// TestPanesBeforeTheFirstFrame applies the same rule while no pane is
// known: a stray saved entry does not read as hidden, and a saved collapsed
// pane hides from the first frame.
func TestPanesBeforeTheFirstFrame(t *testing.T) {
	var p Panes
	p.SetLayout(PaneLayout{Collapsed: map[string]bool{"list": true, "side": true}})
	if !p.Shown("list") || !p.Shown("side") {
		t.Errorf("before the first frame: list %v, side %v", p.Shown("list"), p.Shown("side"))
	}
	p.SetCollapsed("read", true)
	if p.Layout().Collapsed["read"] {
		t.Error("SetCollapsed wrote an ID no frame drew")
	}
	tt := panesTester(&p, 1000)
	tt.Frame()
	if p.Shown("side") || tt.HasText("side body") {
		t.Errorf("the saved collapsed pane shows: %q", tt.Texts())
	}
	if !p.Shown("list") || !tt.HasText("list body") {
		t.Errorf("the pane that cannot hide is hidden: %q", tt.Texts())
	}
}

func TestPanesGiveWayWhenNarrow(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	tt.Resize(700, 400) // 200+300+300+2 wanted: the panes give way
	if got := x(t, tt, "read body"); got < 399.5 || got > 400.5 {
		t.Errorf("reader starts at %v, want it to keep its minimum", got)
	}
	if !p.Shown("side") {
		t.Error("the sidebar hid while the minimums still fit")
	}
	tt.Resize(600, 400) // the minimums are 660: the collapsible pane hides
	if p.Shown("side") || tt.HasText("side body") {
		t.Errorf("no room: %q", tt.Texts())
	}
	if p.Layout().Collapsed["side"] {
		t.Error("hiding for room changed the saved layout")
	}
	tt.Resize(1000, 400)
	if !p.Shown("side") {
		t.Error("with room again the pane did not come back")
	}
}

// TestPanesShowTheOneTheAppAskedFor hides another pane first when the app
// shows one that lacked room.
func TestPanesShowTheOneTheAppAskedFor(t *testing.T) {
	var p Panes
	view := func() {
		p.View(func() []Pane {
			return []Pane{
				{ID: "left", Width: 200, Min: 200, Collapsible: true, Content: func() { ui.Text("left body") }},
				{ID: "mid", Min: 200, Content: func() { ui.Text("mid body") }},
				{ID: "right", Width: 200, Min: 200, Collapsible: true, Content: func() { ui.Text("right body") }},
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	tt := ui.NewTester(view, 500, 300)
	tt.Frame()
	if !p.Shown("left") || p.Shown("right") {
		t.Fatalf("the last pane should hide first: left %v, right %v", p.Shown("left"), p.Shown("right"))
	}
	p.Toggle("right")
	tt.Frame()
	if p.Shown("left") || !p.Shown("right") {
		t.Errorf("asked for the right pane: left %v, right %v", p.Shown("left"), p.Shown("right"))
	}
}

func TestPaneLayoutRoundTrips(t *testing.T) {
	var p Panes
	tt := panesTester(&p, 1000)
	drag(tt, 200, 100, 250, 100)
	p.SetCollapsed("side", true)
	data, err := json.Marshal(p.Layout())
	if err != nil {
		t.Fatal(err)
	}
	var saved PaneLayout
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	var restored Panes
	restored.SetLayout(saved)
	if restored.Layout().Widths["side"] != 250 || !restored.Layout().Collapsed["side"] {
		t.Errorf("restored %+v from %s", restored.Layout(), data)
	}
	delete(saved.Collapsed, "side")
	restored.SetLayout(saved)
	tt2 := panesTester(&restored, 1000)
	if got := x(t, tt2, "list body"); got != 251 {
		t.Errorf("restored: the list starts at %v, want 251", got)
	}
}

func TestPaneWidthsOutOfBoundsAreClamped(t *testing.T) {
	var p Panes
	p.SetLayout(PaneLayout{Widths: map[string]float32{"side": 9000, "list": -5}})
	tt := panesTester(&p, 1200)
	if got := x(t, tt, "list body"); got != 321 {
		t.Errorf("list starts at %v, want the sidebar at its Max", got)
	}
	if got := x(t, tt, "read body"); got != 622 {
		t.Errorf("reader starts at %v, want the list at its default", got)
	}
}

// TestPanesFollowAPaneThatChangesUnderItsID makes the panes again when the
// panes function reads a change: the same ID with a new label and content.
func TestPanesFollowAPaneThatChangesUnderItsID(t *testing.T) {
	var p Panes
	box := ui.NewSignal("Inbox")
	tt := ui.NewTester(func() {
		p.View(func() []Pane {
			name := box.Get()
			return []Pane{
				{ID: "side", Label: "Mailboxes", Width: 200, Min: 160, Content: func() { ui.Text("side body") }},
				{ID: "read", Label: name + " messages", Min: 300, Content: func() { ui.Text(name + " body") }},
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 800, 400)
	tt.Frame()
	if _, ok := tt.AccessNamed("Inbox messages"); !ok || !tt.HasText("Inbox body") {
		t.Fatalf("before the change: region %v, texts %q", ok, tt.Texts())
	}
	box.Set("Archive")
	tt.Frame()
	if _, ok := tt.AccessNamed("Archive messages"); !ok {
		t.Errorf("the region kept its old name after the pane changed under its ID")
	}
	if _, ok := tt.AccessNamed("Inbox messages"); ok {
		t.Errorf("the old region name is still there")
	}
	if !tt.HasText("Archive body") || tt.HasText("Inbox body") {
		t.Errorf("the pane kept its old content: %q", tt.Texts())
	}
	if !tt.HasText("side body") {
		t.Errorf("the other pane is gone: %q", tt.Texts())
	}
}

// A change to one pane leaves the others as they were: a long list in one
// keeps its place when only another pane is renamed.
func TestPanesKeepAListsPlaceWhenAnotherPaneChanges(t *testing.T) {
	var p Panes
	name := ui.NewSignal("Inbox")
	msgs := make([]string, 150)
	for i := range msgs {
		msgs[i] = fmt.Sprintf("Message %03d", i)
	}
	var list *ui.ListElement[string, string]
	made := 0
	tt := ui.NewTester(func() {
		p.View(func() []Pane {
			reader := name.Get() + " reader"
			return []Pane{
				{ID: "list", Label: "Messages", Width: 300, Min: 200, Content: func() {
					made++
					list = ui.List(msgs, func(m string) string { return m }, func(m string, _ ui.ListRow) {
						ui.Text(m)
					}).Style(style.Grow(1), style.MinHeight(0))
				}},
				{ID: "read", Label: reader, Min: 300, Content: func() { ui.Text(reader + " body") }},
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 800, 400)
	tt.Frame()
	list.ScrollToEnd()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Message 149") || tt.HasText("Message 000") {
		t.Fatalf("the list did not scroll to its end: %q", tt.Texts())
	}
	name.Set("Archive")
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessNamed("Archive reader"); !ok || !tt.HasText("Archive reader body") {
		t.Fatalf("the renamed pane did not change: %q", tt.Texts())
	}
	if !tt.HasText("Message 149") || tt.HasText("Message 000") {
		t.Errorf("renaming the other pane moved the list off Message 149: %q", tt.Texts())
	}
	if made != 1 {
		t.Errorf("the list's pane was made %d times; renaming another pane should leave it", made)
	}
}

// Opening a message puts other functions in the reader pane under the same
// ID and label: its Key tells Panes, which then shows the new bar and
// content, while the list beside it keeps its place.
func TestPanesShowANewContentWhenTheKeyChanges(t *testing.T) {
	var p Panes
	open := ui.NewSignal("")
	msgs := make([]string, 150)
	for i := range msgs {
		msgs[i] = fmt.Sprintf("Message %03d", i)
	}
	var list *ui.ListElement[string, string]
	made := 0
	reader := func(id string) (bar, content func()) {
		if id == "" {
			return func() { ui.Text("no tools") }, func() { ui.Text("Nothing open") }
		}
		return func() { ui.Text(id + " tools") }, func() { ui.Text(id + " body") }
	}
	tt := ui.NewTester(func() {
		p.view(func() []Pane {
			id := open.Get()
			bar, content := reader(id)
			return []Pane{
				{ID: "list", Label: "Messages", Width: 300, Min: 200, Content: func() {
					made++
					list = ui.List(msgs, func(m string) string { return m }, func(m string, _ ui.ListRow) {
						ui.Text(m)
					}).Style(style.Grow(1), style.MinHeight(0))
				}},
				{ID: "read", Label: "Message", Min: 300, Key: id, Bar: bar, Content: content},
			}
		}, func(pn Pane, _ segment) {
			if pn.Bar != nil {
				pn.Bar()
			}
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 800, 400)
	tt.Frame()
	list.ScrollToEnd()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Nothing open") || !tt.HasText("Message 149") {
		t.Fatalf("the panes did not start as set: %q", tt.Texts())
	}
	for _, id := range []string{"Message 010", "Message 020"} {
		open.Set(id)
		tt.Frame()
		tt.Frame()
		if !tt.HasText(id+" body") || !tt.HasText(id+" tools") {
			t.Fatalf("opening %s left the reader as it was: %q", id, tt.Texts())
		}
		if tt.HasText("Nothing open") || tt.HasText("Message 010 body") && id != "Message 010" {
			t.Errorf("the reader still shows the content before %s: %q", id, tt.Texts())
		}
		if !tt.HasText("Message 149") || tt.HasText("Message 000") {
			t.Errorf("opening %s moved the list off Message 149: %q", id, tt.Texts())
		}
	}
	if made != 1 {
		t.Errorf("the list's pane was made %d times; opening a message should leave it", made)
	}
}
