package frostui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The sizes of panes, in DIPs.
const (
	paneDefaultWidth = 240
	paneMinWidth     = 40
)

// Pane is one pane of a Panes split.
type Pane struct {
	// ID names the pane in PaneLayout and in Panes' methods. It must be
	// unique among the panes.
	ID string
	// Label names the pane for assistive technology, which sees the pane
	// as a region. Empty leaves the pane unnamed. The separators are
	// MyGo's splitters, which assistive technology calls "Divider".
	Label string
	// Width is the pane's width until the user or a restored PaneLayout
	// gives it another. The first pane whose Width is 0 takes the room
	// left, and when no pane does, the last one takes it. Another pane
	// without a width starts 240 DIPs wide.
	Width float32
	// Min and Max bound the pane's width. A Min of 0 is 40 DIPs; a Max of 0
	// is no limit. The pane that takes the room left uses only Min.
	Min, Max float32
	// Collapsible lets the pane hide, through Panes.Toggle and
	// Panes.SetCollapsed; a window too narrow for every pane's Min hides
	// such panes too, the last first. The pane that takes the room left
	// never hides. A hidden pane stays built, hidden, and keeps its state.
	Collapsible bool
	// Bar draws the pane's segment of a PaneShell's top bar, which is as
	// wide as the pane; nil leaves the segment empty. Panes.View does not
	// draw it. The bar's end (the palette field, the frame's End, the
	// console's button and the main menu) lies over the end of the last
	// pane's segment, and of the ones before it when that pane is too
	// narrow for it: a Bar's items give way there.
	Bar func()
	// Content draws the pane, which is full height and does not scroll.
	Content func()
}

// PaneLayout is what the user changed in a Panes split: the width given to
// each pane and the panes collapsed, by ID. An app saves it and restores it
// to bring the layout back; it holds plain values for encoding/json, and
// the kit stores nothing.
type PaneLayout struct {
	Widths    map[string]float32 `json:"widths,omitempty"`
	Collapsed map[string]bool    `json:"collapsed,omitempty"`
}

// Panes lays out panes side by side in MyGo splits, with a divider between
// each two that the user drags, or moves with the arrow keys once it has
// the focus. A double click puts its pane back at its Width. A divider
// resizes the pane on its far side from the pane that takes the room left.
// The zero value is ready; keep one Panes in the app's state and call View
// once, in the view.
type Panes struct {
	widths    map[string]*ui.Signal[float32]
	collapsed *ui.Set[string]
	// prefer is the pane the app showed last, hidden for room last.
	prefer *ui.Signal[string]
	// saved holds the widths SetLayout gave panes no view has made yet.
	saved map[string]float32
	// panes is what View was given, nil before it ran.
	panes func() []Pane
	// room follows the width of the row that holds the panes.
	room ui.Reader[ui.Size]
	// built changes once a View has made its panes, which the bar's
	// segments read to find the columns after them.
	built *ui.Signal[int]
	cols  map[string]ui.Reader[ui.Size]
}

func (p *Panes) init() {
	if p.collapsed != nil {
		return
	}
	p.widths = map[string]*ui.Signal[float32]{}
	p.collapsed = ui.NewSet[string]()
	p.prefer = ui.NewSignal("")
	p.built = ui.NewSignal(0)
	p.cols = map[string]ui.Reader[ui.Size]{}
}

// View draws the panes panes returns and gives back the box that holds
// them; give it a size, as Fill or Grow. It runs once: the panes are made
// again only when their IDs change.
func (p *Panes) View(panes func() []Pane) ui.Element {
	return p.view(panes, nil)
}

// Layout returns the state an app saves: the widths the user gave the
// panes, within their bounds, and the panes collapsed.
func (p *Panes) Layout() PaneLayout {
	p.init()
	var l PaneLayout
	for _, pn := range p.list() {
		if w, ok := p.widths[pn.ID]; ok {
			if v := clampPane(pn, w.Peek()); v != defaultPane(pn) {
				if l.Widths == nil {
					l.Widths = map[string]float32{}
				}
				l.Widths[pn.ID] = v
			}
		}
	}
	for id, w := range p.saved {
		if _, ok := p.widths[id]; !ok {
			if l.Widths == nil {
				l.Widths = map[string]float32{}
			}
			l.Widths[id] = w
		}
	}
	for _, id := range p.collapsed.PeekKeys() {
		if l.Collapsed == nil {
			l.Collapsed = map[string]bool{}
		}
		l.Collapsed[id] = true
	}
	return l
}

// SetLayout restores a layout Layout returned: it sets the widths of the
// panes and which are collapsed, now or as View makes them.
func (p *Panes) SetLayout(l PaneLayout) {
	p.init()
	p.saved = map[string]float32{}
	for id, w := range l.Widths {
		if sig, ok := p.widths[id]; ok {
			sig.Set(w)
		} else {
			p.saved[id] = w
		}
	}
	var ids []string
	for id, on := range l.Collapsed {
		if on {
			ids = append(ids, id)
		}
	}
	p.collapsed.Replace(ids...)
}

// Shown reports whether the pane shows: it is not collapsed, and the last
// frame had room for it. Before View runs every ID shows. It is tracked.
func (p *Panes) Shown(id string) bool {
	p.init()
	panes := p.list()
	for i, ok := range p.shown(panes) {
		if panes[i].ID == id {
			return ok
		}
	}
	return true
}

// SetCollapsed hides or shows a Collapsible pane. A pane shown this way is
// the last to hide for want of room. It ignores an ID that cannot hide: one
// not Collapsible, the pane that takes the room left, one View was not
// given, and so every ID before View ran. To start with a pane collapsed,
// use SetLayout.
func (p *Panes) SetCollapsed(id string, collapsed bool) {
	p.init()
	panes := ui.Untrack(p.list)
	flex := flexPane(panes)
	can := false
	for i, pn := range panes {
		if pn.ID == id && pn.Collapsible && i != flex {
			can = true
		}
	}
	if !can {
		return
	}
	p.collapsed.Set(id, collapsed)
	if collapsed {
		if p.prefer.Peek() == id {
			p.prefer.Set("")
		}
		return
	}
	p.prefer.Set(id)
}

// Toggle hides a pane that shows and shows one that does not.
func (p *Panes) Toggle(id string) {
	p.SetCollapsed(id, ui.Untrack(func() bool { return p.Shown(id) }))
}

func (p *Panes) list() []Pane {
	if p.panes == nil {
		return nil
	}
	return p.panes()
}

// flexPane is the index of the pane that takes the room left.
func flexPane(panes []Pane) int {
	for i, pn := range panes {
		if pn.Width == 0 {
			return i
		}
	}
	return len(panes) - 1
}

func paneMin(pn Pane) float32 {
	if pn.Min > 0 {
		return pn.Min
	}
	return paneMinWidth
}

// defaultPane is the width a pane has until the user gives it another.
func defaultPane(pn Pane) float32 {
	return clampPane(pn, 0)
}

// clampPane is w, or the pane's default when w is 0, within its bounds.
func clampPane(pn Pane, w float32) float32 {
	if w <= 0 {
		w = pn.Width
	}
	if w <= 0 {
		w = paneDefaultWidth
	}
	if pn.Max > 0 {
		w = min(w, pn.Max)
	}
	return max(w, paneMin(pn))
}

// width returns the signal that holds the pane's width, made with what
// SetLayout gave it or its default.
func (p *Panes) width(pn Pane) *ui.Signal[float32] {
	if w, ok := p.widths[pn.ID]; ok {
		return w
	}
	w := ui.NewSignal(clampPane(pn, p.saved[pn.ID]))
	delete(p.saved, pn.ID)
	p.widths[pn.ID] = w
	return w
}

// shown tells which panes show: not collapsed, and with room for them in
// the row as last laid out. It is tracked.
func (p *Panes) shown(panes []Pane) []bool {
	shown := make([]bool, len(panes))
	if len(panes) == 0 {
		return shown
	}
	flex := flexPane(panes)
	for i, pn := range panes {
		shown[i] = i == flex || !pn.Collapsible || !p.collapsed.Has(pn.ID)
	}
	var total float32
	if p.room != nil {
		total = p.room.Get().Width
	}
	if total > 0 {
		squeeze(panes, flex, total, p.prefer.Get(), shown)
	}
	return shown
}

// squeeze hides collapsible panes, the last first and the one the app
// showed last after them, until the minimums of those left fit in total.
func squeeze(panes []Pane, flex int, total float32, prefer string, shown []bool) {
	fits := func() bool {
		var need, lines float32
		for i, pn := range panes {
			if shown[i] {
				need += paneMin(pn)
				lines++
			}
		}
		return need+lines-1 <= total
	}
	hide := func(preferred bool) {
		for i := len(panes) - 1; i >= 0 && !fits(); i-- {
			if shown[i] && i != flex && panes[i].Collapsible && (panes[i].ID == prefer) == preferred {
				shown[i] = false
			}
		}
	}
	hide(false)
	hide(true)
}

// segment tells a pane's top-bar segment where it is: first and last say
// whether it is the first or the last pane shown, and after is how much
// room the panes shown after it take with their dividers, toward the bar's
// end. All three are tracked.
type segment struct {
	first, last func() bool
	after       func() float32
}

// segmentFunc draws a pane's top-bar segment.
type segmentFunc func(pn Pane, at segment)

// view draws the panes; bar, when set, draws each one's top-bar segment.
// The segments are in the panes' columns, so they are always as wide as the
// panes under them.
func (p *Panes) view(panes func() []Pane, bar segmentFunc) ui.Element {
	p.init()
	p.panes = panes
	box := ui.Column().Style(s.Align(s.Stretch), s.Overflow(s.Clip), s.MinWidth(0), s.MinHeight(0))
	p.room = box.Size()
	box.Children(func() {
		// The panes are made again only when the IDs change; their widths,
		// and which show, are signals the splits follow.
		ui.DynamicOn(func() string {
			var ids []string
			for _, pn := range panes() {
				ids = append(ids, pn.ID)
			}
			return strings.Join(ids, "\x00")
		}, func(string) {
			list := ui.Untrack(panes)
			if len(list) == 0 {
				return
			}
			p.cols = map[string]ui.Reader[ui.Size]{}
			p.chain(list, flexPane(list), 0, len(list)-1, bar)
			p.built.Set(ui.Untrack(p.built.Get) + 1)
		})
	})
	return box
}

// chain lays out panes lo to hi, which hold the flexible pane: a split
// for the pane at either end, nested around the rest.
func (p *Panes) chain(panes []Pane, flex, lo, hi int, bar segmentFunc) {
	fill := []s.Attr{s.Width(s.Fill), s.Height(s.Fill)}
	switch {
	case lo < flex:
		pn := panes[lo]
		rest := func() { p.chain(panes, flex, lo+1, hi, bar) }
		lim := ui.SplitLimits{FirstMin: paneMin(pn), FirstMax: pn.Max, SecondMin: paneMin(panes[flex])}
		ui.Split(p.width(pn), func() { p.column(panes, lo, bar) }, rest).
			Reset(defaultPane(pn)).Limits(lim).
			Collapsed(func() bool { return !p.Shown(pn.ID) }).
			Style(fill...)
	case hi > flex:
		pn := panes[hi]
		rest := func() { p.chain(panes, flex, lo, hi-1, bar) }
		lim := ui.SplitLimits{SecondMin: paneMin(pn), SecondMax: pn.Max, FirstMin: paneMin(panes[flex])}
		ui.Split(p.width(pn), rest, func() { p.column(panes, hi, bar) }).Second().
			Reset(defaultPane(pn)).Limits(lim).
			Collapsed(func() bool { return !p.Shown(pn.ID) }).
			Style(fill...)
	default:
		p.column(panes, flex, bar)
	}
}

// column draws pane i: its top-bar segment, when bar is set, over its
// content.
func (p *Panes) column(panes []Pane, i int, bar segmentFunc) {
	pn := panes[i]
	col := ui.Column().Key(pn.ID).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Overflow(s.Clip))
	p.cols[pn.ID] = col.Size()
	col.Children(func() {
		if bar != nil {
			bar(pn, p.segmentOf(i))
		}
		body := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Overflow(s.Clip))
		if pn.Label != "" {
			body.Role(ui.RoleRegion).Label(pn.Label)
		}
		if pn.Content != nil {
			body.Children(pn.Content)
		}
	})
}

// lastShown returns the width of the last pane shown, as last laid out,
// and whether it is the only one shown. It is tracked.
func (p *Panes) lastShown() (width float32, alone bool) {
	p.init()
	p.built.Get()
	panes := p.list()
	sh := p.shown(panes)
	n := 0
	for i := len(panes) - 1; i >= 0; i-- {
		if !sh[i] {
			continue
		}
		if n == 0 {
			if r, ok := p.cols[panes[i].ID]; ok {
				width = r.Get().Width
			}
		}
		n++
	}
	return width, n == 1
}

// segmentOf tells pane i's segment where it is, as the panes show now.
func (p *Panes) segmentOf(i int) segment {
	shownAt := func() []bool { return p.shown(p.list()) }
	return segment{
		first: func() bool {
			sh := shownAt()
			for j := 0; j < i && j < len(sh); j++ {
				if sh[j] {
					return false
				}
			}
			return true
		},
		last: func() bool {
			sh := shownAt()
			for j := i + 1; j < len(sh); j++ {
				if sh[j] {
					return false
				}
			}
			return true
		},
		after: func() float32 {
			p.built.Get()
			panes := p.list()
			sh := p.shown(panes)
			var sum float32
			for j := i + 1; j < len(panes) && j < len(sh); j++ {
				if !sh[j] {
					continue
				}
				if r, ok := p.cols[panes[j].ID]; ok {
					sum += r.Get().Width + 1
				}
			}
			return sum
		},
	}
}
