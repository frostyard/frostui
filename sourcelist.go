package frostui

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceSection is a titled group of a SourceList's items, as Favorites
// or an account's mailboxes.
type SourceSection[K comparable] struct {
	// ID identifies the section among the list's.
	ID string
	// Title heads the section; a click on it hides and shows its items.
	// Empty, the section has no header and its items always show.
	Title string
	// Tooltip, when set, is what hovering the section's header shows, as
	// the rule that chooses its items. Empty, the header shows none.
	Tooltip string
	// Items are the section's items at the top of its tree. One item may
	// show in several sections, as a favorite mailbox does.
	Items []K
}

// SourceRow is how a SourceList shows an item.
type SourceRow struct {
	// Title is the item's name, which assistive technology reads and
	// typing its first letters chooses; Icon is a freedesktop icon name.
	Title, Icon string
	// Count is the badge at the row's end, as an unread count, "" for
	// none; CountTone colors it.
	Count     string
	CountTone Tone
	// Tag is a small label after the title, as a file's extension.
	Tag string
	// Busy shows a spinner at the row's end, as while a mailbox syncs.
	Busy bool
	// Alert, when set, shows a warning sign at the row's end with the
	// text as its tooltip and name, as why a mailbox fails to sync.
	Alert string
	// Dim draws the row muted, as an item not loaded or not supported.
	Dim bool
	// Tooltip, when set, is what hovering the row shows, as the places
	// an item stands for. The alert's own tooltip shows over its sign.
	Tooltip string
	// Spoken, when set, is what assistive technology reads after the
	// title, as "12 unread, syncing"; empty, it reads the tag, the count,
	// "busy" and the alert.
	Spoken string
}

// accessName is the name assistive technology reads for the row: a tree
// item is one name, which holds no elements of its own.
func (r SourceRow) accessName() string {
	parts := []string{r.Title}
	switch {
	case r.Spoken != "":
		parts = append(parts, r.Spoken)
	default:
		if r.Tag != "" {
			parts = append(parts, r.Tag)
		}
		if r.Count != "" {
			parts = append(parts, r.Count)
		}
		if r.Busy {
			parts = append(parts, "busy")
		}
		if r.Alert != "" {
			parts = append(parts, r.Alert)
		}
	}
	return strings.Join(parts, ", ")
}

// SourceList is a sidebar of items in a tree, under section headers, as
// a mail app's mailboxes or a notes app's files. It draws on MyGo's Tree,
// which builds only the rows in view, so a tree of thousands of items is
// as fast as a small one. A click or the arrows choose an item; Left and
// Right close and open it; a click on a section's header hides and shows
// its items. Rows show an icon, the title, a tag, a spinner or an alert,
// and a count. Items take context menus (Menu), values dropped on them
// (DropOn) and new names typed in place (Rename). Assistive technology
// sees a tree of items with their levels, open or closed.
//
// The zero value is ready. Keep one SourceList per window in the app's
// state, set its fields, and call View once, in the view: the fields are
// read as View runs, and Row and Children again as what they read
// changes. What is chosen, open and being renamed are signals, which
// Selected, IsOpen, SectionOpen and Renaming read tracked.
type SourceList[K comparable] struct {
	// Label names the tree for assistive technology, as "Mailboxes".
	Label string
	// Children returns an item's children, nil for an item without any
	// (a leaf); an empty, non-nil slice for a branch that holds nothing
	// now. The tree asks it for every item open as what it reads
	// changes: keep it cheap.
	Children func(item K) []K
	// Row returns how an item shows; a row follows what it reads.
	Row func(item K) SourceRow
	// Menu, when set, builds the context menu of item, as it shows in
	// section.
	Menu func(m *ui.Menu, item K, section string)
	// OnSelect runs as the user chooses an item, by a click or the keys.
	OnSelect func(item K)
	// OnClick handles an item's primary click or accessible activation,
	// independently of arrow-key selection. When OnActivate is nil, Enter,
	// Cmd+Enter, Cmd+Alt+Enter and the second click of a double click also
	// call OnClick for the chosen item.
	OnClick func(item K, mods ui.Modifiers)
	// OnMiddleClick handles a middle-button press on a row released over
	// the same row, unless canceled, without changing selection.
	OnMiddleClick func(item K, mods ui.Modifiers)
	// OnActivate runs on Enter or a double click on an item, with the
	// modifier keys held: Ctrl+Enter opens a note in a new tab.
	OnActivate func(item K, mods ui.Modifiers)
	// Rename, when set, lets the user rename items in place: F2 on the
	// item chosen, or StartRename, shows a field of its title; Enter, or
	// the focus leaving it, keeps the name, and Escape gives up. Rename
	// gets the new name, trimmed, unless it is empty or the title. A
	// rename whose row goes away ends without a call.
	Rename func(item K, name string)
	// CanRename, with Rename, reports whether an item can be renamed; nil
	// lets every item be.
	CanRename func(item K) bool
	// DragItems, when set, lets the user drag items out of the list,
	// onto an item of it (DropOn) or elsewhere: it returns the value they
	// drag, as Element.OnDrop takes it, nil for items that do not drag.
	DragItems func(items []K) any

	// sel is the row chosen, none for no choice; quiet is a choice the app
	// made, which OnSelect does not hear of.
	sel   *ui.Signal[sourceKey[K]]
	quiet sourceKey[K]
	// open holds the rows that show what is under them: items, and the
	// headers of the sections that show their items.
	open *ui.Set[sourceKey[K]]
	// seen holds the sections that have had a header, open until hidden.
	seen map[string]bool

	openSnapshot   map[sourceKey[K]]struct{}
	openGeneration uint64

	sections func() []SourceSection[K]
	tree     *ui.TreeElement[sourceKey[K], sourceKey[K]]
	// accent is the accent of the theme around the tree, for the rows'
	// icons and marks: inside the tree's choiceTheme, Palette.Accent and
	// the context's Theme are the selected fill's.
	accent *ui.Signal[style.Color]
	// want is a choice Select made before View ran.
	want    *sourceKey[K]
	wantAny bool
	drops   []func(row ui.Element, item K) func() bool

	// renaming is the row whose name is being typed, none for none.
	renaming   *ui.Signal[sourceKey[K]]
	renameFrom string
	draft      *ui.Signal[string]

	// press is the row a primary press went down on; middle the row a
	// middle-button press went down on, until its release.
	press, middle sourceKey[K]
	// via is what last moved the choice, which tells a header the keys
	// reached, which they pass, from one a click or Left reached.
	via sourceVia
}

// sourceVia is what moved a SourceList's choice.
type sourceVia uint8

const (
	// viaOther is a click on an item, the app, or a section closing.
	viaOther sourceVia = iota
	// viaKey is a key that moves along the rows: arrows, Home, End, Page
	// Up and Down, and typing a title.
	viaKey
	// viaParent is Left, which goes up to an item's parent.
	viaParent
	// viaPointer is a press on a section's header.
	viaPointer
)

// sourceKey is a row of a SourceList: a section's header, or an item in a
// section, which tells apart an item shown in two sections. none is no
// row, which a choice of none holds.
type sourceKey[K comparable] struct {
	section string
	item    K
	header  bool
	none    bool
}

func noRow[K comparable]() sourceKey[K] { return sourceKey[K]{none: true} }

func (s *SourceList[K]) init() {
	if s.sel != nil {
		return
	}
	s.sel = ui.NewSignal(noRow[K]())
	s.quiet = noRow[K]()
	s.open = ui.NewSet[sourceKey[K]]()
	s.seen = map[string]bool{}
	s.renaming = ui.NewSignal(noRow[K]())
	s.draft = ui.NewSignal("")
	s.press, s.middle = noRow[K](), noRow[K]()
}

// DropOn makes the items of l take values of type T dropped on them, as
// messages on a mailbox or notes on a folder: accept reports whether item
// takes v, and the row shows that it does while v is over it; drop gets
// what is dropped there, with the modifier keys held (Ctrl or Alt to copy
// rather than move). Call it once, as the list is set up, before View;
// call it again for other types.
func DropOn[K comparable, T any](l *SourceList[K], accept func(item K, v T) bool, drop func(item K, v T, mods ui.Modifiers)) {
	l.drops = append(l.drops, func(row ui.Element, item K) func() bool {
		c := ui.Current()
		over := ui.NewSignal(false)
		row.OnDragOver(func(v T, in bool) {
			over.Set(in && (accept == nil || accept(item, v)))
		})
		row.OnDrop(func(v T, _ ui.Point) {
			over.Set(false)
			if (accept == nil || accept(item, v)) && drop != nil {
				drop(item, v, c.Modifiers())
			}
		})
		return over.Get
	})
}

// Selected returns the item chosen and the section it shows in; ok is
// false when none is. It is tracked.
func (s *SourceList[K]) Selected() (item K, section string, ok bool) {
	s.init()
	k := s.sel.Get()
	if k.none {
		return item, "", false
	}
	return k.item, k.section, true
}

// Select chooses item in section, or in the first section that holds it
// for "": it opens the items above it and scrolls to it, now or as View
// runs. OnSelect does not run.
func (s *SourceList[K]) Select(section string, item K) {
	s.init()
	s.want = &sourceKey[K]{section: section, item: item}
	s.wantAny = section == ""
	if s.sections != nil {
		s.reveal()
	}
}

// ClearSelection chooses no item.
func (s *SourceList[K]) ClearSelection() {
	s.init()
	s.want = nil
	s.choose(noRow[K]())
}

// choose makes k the choice, which OnSelect does not hear of.
func (s *SourceList[K]) choose(k sourceKey[K]) {
	if s.sel.Peek() == k {
		return
	}
	s.quiet = k
	s.sel.Set(k)
}

// SetOpen opens or closes item in section, showing or hiding its
// children.
func (s *SourceList[K]) SetOpen(section string, item K, open bool) {
	s.init()
	s.open.Set(sourceKey[K]{section: section, item: item}, open)
}

// IsOpen reports whether item in section shows its children. It is
// tracked.
func (s *SourceList[K]) IsOpen(section string, item K) bool {
	s.init()
	return s.open.Has(sourceKey[K]{section: section, item: item})
}

// OpenItems returns the items of section that show their children, to
// keep them open the next time the app starts (SetOpen). It is tracked.
func (s *SourceList[K]) OpenItems(section string) []K {
	s.init()
	var out []K
	for _, k := range s.open.Keys() {
		if !k.header && k.section == section {
			out = append(out, k.item)
		}
	}
	return out
}

// OpenGeneration changes when the set of open items changes, including
// changes made by the arrows, assistive technology, Select and SetOpen.
// It is tracked.
func (s *SourceList[K]) OpenGeneration() uint64 {
	s.init()
	keys := s.open.Keys()
	changed := len(s.openSnapshot) != len(keys)
	if !changed {
		for _, k := range keys {
			if _, ok := s.openSnapshot[k]; !ok {
				changed = true
				break
			}
		}
	}
	if changed {
		if s.openSnapshot == nil {
			s.openSnapshot = make(map[sourceKey[K]]struct{})
		}
		clear(s.openSnapshot)
		for _, k := range keys {
			s.openSnapshot[k] = struct{}{}
		}
		s.openGeneration++
	}
	return s.openGeneration
}

// SetSectionOpen shows or hides the items of the section with the ID, as
// a click on its header does.
func (s *SourceList[K]) SetSectionOpen(id string, open bool) {
	s.init()
	s.seen[id] = true
	s.open.Set(sourceKey[K]{section: id, header: true}, open)
}

// SectionOpen reports whether the section with the ID shows its items. A
// section shows them until the user or SetSectionOpen hides them. It is
// tracked.
func (s *SourceList[K]) SectionOpen(id string) bool {
	s.init()
	return s.open.Has(sourceKey[K]{section: id, header: true}) || !s.seen[id]
}

// CollapseAll closes every item, leaving the sections as they are.
func (s *SourceList[K]) CollapseAll() {
	s.init()
	var headers []sourceKey[K]
	for _, k := range s.open.PeekKeys() {
		if k.header {
			headers = append(headers, k)
		}
	}
	s.open.Replace(headers...)
}

// ExpandAll opens every item of the sections View shows that has
// children, walking the whole tree.
func (s *SourceList[K]) ExpandAll() {
	s.init()
	if s.Children == nil {
		return
	}
	var walk func(section string, items []K)
	walk = func(section string, items []K) {
		for _, it := range items {
			if kids := s.Children(it); kids != nil {
				s.open.Add(sourceKey[K]{section: section, item: it})
				walk(section, kids)
			}
		}
	}
	for _, sec := range s.sectionsNow() {
		walk(sec.ID, sec.Items)
	}
}

// StartRename chooses item in section, or in the first section that
// holds it for "", and shows a field of its title in its row, when Rename
// is set and CanRename lets it.
func (s *SourceList[K]) StartRename(section string, item K) {
	s.init()
	if s.Rename == nil || s.CanRename != nil && !s.CanRename(item) {
		return
	}
	s.Select(section, item)
	k := sourceKey[K]{section: section, item: item}
	if cur := s.sel.Peek(); !cur.none && cur.item == item {
		k = cur
	}
	if s.sections != nil && s.rowOf(k) < 0 {
		return
	}
	s.renameFrom = ui.Untrack(func() string { return s.title(k) })
	s.draft.Set(s.renameFrom)
	s.renaming.Set(k)
}

// Renaming reports whether an item's name is being typed. It is tracked.
func (s *SourceList[K]) Renaming() bool {
	s.init()
	return !s.renaming.Get().none
}

// sectionsNow returns the sections View shows, untracked.
func (s *SourceList[K]) sectionsNow() []SourceSection[K] {
	if s.sections == nil {
		return nil
	}
	return ui.Untrack(s.sections)
}

// section returns the first section with the ID, or nil if none matches.
func (s *SourceList[K]) section(id string) *SourceSection[K] {
	if s.sections == nil {
		return nil
	}
	secs := s.sections()
	for i := range secs {
		if secs[i].ID == id {
			return &secs[i]
		}
	}
	return nil
}

// title is the text of a row: a section's title, or an item's.
func (s *SourceList[K]) title(k sourceKey[K]) string {
	if k.header {
		if sec := s.section(k.section); sec != nil {
			return sec.Title
		}
		return ""
	}
	if s.Row == nil {
		return ""
	}
	return s.Row(k.item).Title
}

// children returns the rows under a row: a section's items, or an item's
// children in its section.
func (s *SourceList[K]) children(k sourceKey[K]) []sourceKey[K] {
	var items []K
	if k.header {
		if sec := s.section(k.section); sec != nil {
			items = sec.Items
		}
		if items == nil {
			items = []K{}
		}
	} else if s.Children != nil {
		items = s.Children(k.item)
	}
	if items == nil {
		return nil
	}
	out := make([]sourceKey[K], len(items))
	for i, it := range items {
		out[i] = sourceKey[K]{section: k.section, item: it}
	}
	return out
}

// roots are the rows at the top: the sections' headers, or the items of
// sections without one.
func (s *SourceList[K]) roots() []sourceKey[K] {
	var roots []sourceKey[K]
	if s.sections == nil {
		return nil
	}
	for _, sec := range s.sections() {
		if sec.Title == "" {
			for _, it := range sec.Items {
				roots = append(roots, sourceKey[K]{section: sec.ID, item: it})
			}
			continue
		}
		roots = append(roots, sourceKey[K]{section: sec.ID, header: true})
	}
	return roots
}

// openNew opens the header of each section with a title seen for the
// first time: a section shows its items until hidden.
func (s *SourceList[K]) openNew(secs []SourceSection[K]) {
	for _, sec := range secs {
		if sec.Title != "" && !s.seen[sec.ID] {
			s.seen[sec.ID] = true
			s.open.Add(sourceKey[K]{section: sec.ID, header: true})
		}
	}
}

// reveal opens the rows above the item Select asked for, chooses it and
// scrolls to it; an item no section holds ends a rename and chooses
// nothing new.
func (s *SourceList[K]) reveal() {
	if s.want == nil {
		return
	}
	want, anySection := *s.want, s.wantAny
	s.want = nil
	// The path from a section's items down to the item.
	var path []sourceKey[K]
	var find func(section string, items []K) bool
	find = func(section string, items []K) bool {
		for _, it := range items {
			k := sourceKey[K]{section: section, item: it}
			if it == want.item {
				path = append(path, k)
				return true
			}
			if s.Children == nil {
				continue
			}
			if kids := s.Children(it); kids != nil {
				path = append(path, k)
				if find(section, kids) {
					return true
				}
				path = path[:len(path)-1]
			}
		}
		return false
	}
	found := false
	ui.Untrack(func() bool {
		for _, sec := range s.sections() {
			if (anySection || sec.ID == want.section) && find(sec.ID, sec.Items) {
				found = true
				if sec.Title != "" {
					s.seen[sec.ID] = true
					s.open.Add(sourceKey[K]{section: sec.ID, header: true})
				}
				break
			}
		}
		return found
	})
	if !found {
		s.renaming.Set(noRow[K]())
		return
	}
	for _, k := range path[:len(path)-1] {
		s.open.Add(k)
	}
	target := path[len(path)-1]
	s.choose(target)
	if s.tree != nil {
		if row := s.rowOf(target); row >= 0 {
			s.tree.ScrollTo(row, 0)
		}
	}
}

// rowOf returns the row that shows target as the tree lays the rows out,
// -1 when none does. It is untracked.
func (s *SourceList[K]) rowOf(target sourceKey[K]) int {
	row, at := 0, -1
	var walk func(keys []sourceKey[K]) bool
	walk = func(keys []sourceKey[K]) bool {
		for _, k := range keys {
			if k == target {
				at = row
				return true
			}
			row++
			if s.open.PeekHas(k) {
				if kids := s.children(k); kids != nil && walk(kids) {
					return true
				}
			}
		}
		return false
	}
	ui.Untrack(func() bool { return walk(s.roots()) })
	return at
}

// holds reports whether k's section holds k, at any depth, shown or not.
func (s *SourceList[K]) holds(k sourceKey[K]) bool {
	sec := s.section(k.section)
	if sec == nil || k.header {
		return sec != nil
	}
	seen := map[K]bool{}
	var find func(items []K) bool
	find = func(items []K) bool {
		for _, it := range items {
			if it == k.item {
				return true
			}
			if s.Children == nil || seen[it] {
				continue
			}
			seen[it] = true
			if find(s.Children(it)) {
				return true
			}
		}
		return false
	}
	return find(sec.Items)
}

// rows returns the rows the tree shows, in order, untracked.
func (s *SourceList[K]) rows() []sourceKey[K] {
	var out []sourceKey[K]
	var walk func(keys []sourceKey[K])
	walk = func(keys []sourceKey[K]) {
		for _, k := range keys {
			out = append(out, k)
			if s.open.PeekHas(k) {
				if kids := s.children(k); kids != nil {
					walk(kids)
				}
			}
		}
	}
	ui.Untrack(func() bool { walk(s.roots()); return true })
	return out
}

// pastHeader returns the item a key that reached header h from prev
// goes on to: the nearest item past h in the way the key went, else the
// nearest the other way, as Home reaching a header at the top goes down
// to the first item, looking down first when no row shows prev (or
// nothing was chosen, as when Home is the first key after Tab). ok is
// false when the choice goes back to prev: a header a click, Left or a
// section closing reached, or no item past it but prev.
func (s *SourceList[K]) pastHeader(h, prev sourceKey[K], via sourceVia) (to sourceKey[K], row int, ok bool) {
	if via != viaKey || prev.header {
		return to, -1, false
	}
	rows := s.rows()
	ih, ip := slices.Index(rows, h), slices.Index(rows, prev)
	if ih < 0 {
		return to, -1, false
	}
	// From a choice in a closed section, which no row shows, the keys
	// look down first.
	step := 1
	if ip >= 0 && ih < ip {
		step = -1
	}
	for _, d := range []int{step, -step} {
		for i := ih + d; i >= 0 && i < len(rows); i += d {
			if !rows[i].header {
				return rows[i], i, rows[i] != prev
			}
		}
	}
	return to, -1, false
}

// View draws the list of the sections' trees, which sections returns and
// it follows, filling the height its parent gives it (Grow it in a
// column), and returns the box that holds the tree. It runs once.
func (s *SourceList[K]) View(sections func() []SourceSection[K]) ui.Element {
	s.init()
	c := ui.Current()
	s.sections = sections
	// A section shows its items until hidden.
	ui.Watch(func() int {
		secs := sections()
		ui.Untrack(func() bool { s.openNew(secs); return true })
		return len(secs)
	}, func(int, int) {})
	// The choice, as the user moves it: OnSelect hears of it. A header is
	// never chosen: the keys pass it to the next item, and the choice a
	// click on it, Left or a section closing moved to it goes back.
	ui.Watch(s.sel.Get, func(k, prev sourceKey[K]) {
		via := s.via
		s.via = viaOther
		switch {
		case k == s.quiet:
			s.quiet = noRow[K]()
		case k.header:
			if to, row, ok := s.pastHeader(k, prev, via); ok {
				s.sel.Set(to)
				if s.tree != nil {
					s.tree.ScrollTo(row, 0)
				}
				return
			}
			s.quiet = prev
			s.sel.Set(prev)
		case !k.none && s.OnSelect != nil:
			s.OnSelect(k.item)
		}
	})
	// A choice no section holds any more, open or closed, is forgotten,
	// which OnSelect does not hear of.
	ui.Watch(func() bool {
		k := s.sel.Get()
		if k.none {
			return true
		}
		sections()
		return ui.Untrack(func() bool { return s.rowOf(k) >= 0 || s.holds(k) })
	}, func(ok, _ bool) {
		if !ok {
			s.choose(noRow[K]())
		}
	})
	// A rename whose row is gone ends without a call: the field that
	// would end it went with the row.
	ui.Watch(func() bool {
		k := s.renaming.Get()
		if k.none {
			return true
		}
		s.open.Keys()
		s.roots()
		return s.rowOf(k) >= 0
	}, func(ok, _ bool) {
		if !ok {
			s.renaming.Set(noRow[K]())
		}
	})
	// A watch computes where it is made, outside the tree's theme.
	s.accent = ui.NewSignal(ui.Untrack(c.Theme).Accent)
	ui.Watch(func() style.Color { return c.Theme().Accent }, func(a, _ style.Color) { s.accent.Set(a) })
	box := ui.Themed(func() *ui.Theme { return choiceTheme(c.Theme()) }).
		Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch), style.Background(style.Transparent))
	box.Children(func() {
		key := func(k sourceKey[K]) sourceKey[K] { return k }
		t := ui.Tree(s.roots, key, s.children, func(k sourceKey[K], r ui.TreeRow) {
			if k.header {
				s.header(k, r)
			} else {
				s.item(k, r)
			}
		})
		s.tree = t
		// The rows draw their own indentation and arrow.
		t.Prefix(func(ui.TreeRow) {})
		t.Expanded(s.open).Select(s.sel).Label(s.Label).Style(style.Grow(1), style.MinHeight(0))
		// The headers are rows of the tree, which pastHeader keeps from
		// being chosen: it needs to know what moved the choice. This runs
		// before the tree's own keys.
		t.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyLeft {
				s.via = viaParent
			} else {
				s.via = viaKey
			}
			return false
		})
		t.RowLabel(func(k sourceKey[K]) string {
			// A header is named by its title; an item's name also tells
			// its count and state.
			if k.header {
				return s.title(k)
			}
			if s.Row == nil {
				return ""
			}
			return s.Row(k.item).accessName()
		})
		if s.DragItems != nil {
			t.DragRows(func(rows []int) any {
				all := s.rows()
				var items []K
				for _, i := range rows {
					if i >= 0 && i < len(all) && !all[i].header {
						items = append(items, all[i].item)
					}
				}
				if len(items) == 0 {
					return nil
				}
				return s.DragItems(items)
			})
		}
		chosen := func() (sourceKey[K], bool) {
			k := s.sel.Peek()
			return k, !k.none && !k.header && s.renaming.Peek().none
		}
		// Enter and a double click: OnActivate, or OnClick without it, for
		// which the second click of a double click is this call.
		if s.OnActivate != nil || s.OnClick != nil {
			t.OnActivate(func(k sourceKey[K]) {
				if k.header || !s.renaming.Peek().none {
					return
				}
				if s.OnActivate != nil {
					s.OnActivate(k.item, c.Modifiers())
				} else {
					s.OnClick(k.item, c.Modifiers())
				}
			})
			for _, mods := range []ui.Modifiers{ui.Cmd, ui.Cmd | ui.Alt} {
				t.OnShortcut(mods, ui.KeyEnter, func() {
					k, ok := chosen()
					switch {
					case !ok:
					case s.OnActivate != nil:
						s.OnActivate(k.item, mods)
					default:
						s.OnClick(k.item, mods)
					}
				})
			}
		}
		if s.Rename != nil {
			t.OnShortcut(0, ui.KeyF2, func() {
				if k, ok := chosen(); ok {
					s.StartRename(k.section, k.item)
				}
			})
		}
	})
	s.reveal()
	return box
}

// chevron draws the arrow of a row that opens: pointing at the row
// closed, down open.
func chevron(r ui.TreeRow, color func() style.Color) {
	ui.Show(r.Expanded, func() {
		Icon("pan-down").Style(textSize(11), style.TextColor(color))
	}, func() {
		Icon("go-next").Style(textSize(11), style.TextColor(color))
	})
}

// header draws a section's header: its title, which hides and shows the
// section's items, with an arrow that shows as the pointer rests on it,
// and the section's tooltip when it has one.
func (s *SourceList[K]) header(k sourceKey[K], r ui.TreeRow) {
	hover := ui.NewSignal(false)
	head := r.Arrow().Style(style.Grow(1), style.Height(28), style.Direction(style.Horizontal), style.Gap(SpaceS),
		style.Padding(0, SpaceS), style.Align(style.Center), style.Cursor(style.CursorPointer),
		style.Background(themeColor(func(k ThemeColors) style.Color { return k.Chrome })))
	head.OnHover(hover.Set)
	head.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			s.via = viaPointer
		}
	})
	head.Tooltip(func() string {
		if sec := s.section(k.section); sec != nil {
			return sec.Tooltip
		}
		return ""
	})
	head.Children(func() {
		Label(func() string { return s.title(k) }).Style(style.Grow(1), style.SingleLine(true))
		ui.Box().Style(style.Opacity(func() float32 {
			if hover.Get() {
				return 1
			}
			return 0
		})).Children(func() {
			chevron(r, func() style.Color { return style.Palette.TextMuted })
		})
	})
}

// item draws an item's row: its indentation and arrow, icon, title (or
// the field renaming it), tag, spinner or alert, and count.
func (s *SourceList[K]) item(k sourceKey[K], r ui.TreeRow) {
	c := ui.Current()
	t := s.tree
	row := func() SourceRow {
		if s.Row == nil {
			return SourceRow{}
		}
		return s.Row(k.item)
	}
	// The row chosen is emphasized while the tree has the focus: its
	// icons and badges take the selected text.
	emphasized := func() bool { return r.Selected() && t.Focused() }
	muted := func() style.Color {
		if emphasized() {
			return ColorsOf(c.Theme()).SelectedText
		}
		return style.Palette.TextMuted
	}
	depth := r.Depth()
	if sec := ui.Untrack(func() *SourceSection[K] { return s.section(k.section) }); sec != nil && sec.Title != "" {
		depth--
	}
	content := ui.Row().Style(style.Grow(1), style.Height(28), style.Gap(6), style.Padding(0, SpaceS, 0, SpaceXS), style.Align(style.Center))
	var overs []func() bool
	for _, drop := range s.drops {
		overs = append(overs, drop(content, k.item))
	}
	over := func() bool {
		for _, o := range overs {
			if o() {
				return true
			}
		}
		return false
	}
	content.Style(style.Dynamic(func() style.Attr {
		var attrs []style.Attr
		if over() {
			attrs = append(attrs, style.Radius(c.Theme().Radius), style.Background(s.accent.Get().Alpha(0.22)),
				style.BorderWidth(1), style.BorderColor(s.accent.Get()))
		} else if r.Selected() {
			attrs = append(attrs, style.BorderWidth(style.Pad(0, 0, 0, 1)), style.BorderColor(s.accent.Get()))
		}
		if row().Dim {
			attrs = append(attrs, style.Opacity(0.55))
		}
		return style.Of(attrs...)
	}))
	content.Tooltip(func() string { return row().Tooltip })
	if s.Menu != nil {
		content.ContextMenu(func(m *ui.Menu) { s.Menu(m, k.item, k.section) })
	}
	// A primary click calls OnClick as it ends over the row it began on;
	// the second click of a double click is OnActivate's, or OnClick's
	// through it. A middle click calls OnMiddleClick and chooses nothing:
	// the list takes only the primary button.
	content.ObserveInput(func(ev ui.InputEvent) {
		switch {
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			s.press = k
		case ev.Kind == ui.InputPointerUp && ev.Button == 0:
			click := s.press == k && !ev.Canceled
			s.press = noRow[K]()
			if click && s.OnClick != nil && s.renaming.Peek().none && (ev.Clicks < 2 || s.OnActivate != nil) {
				s.OnClick(k.item, ev.Mods)
			}
		case ev.Kind == ui.InputPointerDown && ev.Button == 2:
			s.middle = k
		case ev.Kind == ui.InputPointerUp && ev.Button == 2:
			click := s.middle == k && !ev.Canceled
			s.middle = noRow[K]()
			if click && s.OnMiddleClick != nil {
				s.OnMiddleClick(k.item, ev.Mods)
			}
		}
	})
	content.Children(func() {
		if depth > 0 {
			ui.Box().Style(style.Width(16*float32(depth)), style.NoShrink(true))
		}
		arrow := r.Arrow().Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
		if r.HasChildren() {
			arrow.Style(style.Cursor(style.CursorPointer)).Children(func() { chevron(r, muted) })
		}
		accent := func() style.Color {
			if emphasized() {
				return ColorsOf(c.Theme()).SelectedText
			}
			return s.accent.Get()
		}
		ui.DynamicOn(func() string { return row().Icon }, func(name string) {
			Icon(name).Style(style.TextColor(accent))
		})
		ui.Show(func() bool { return s.renaming.Get() == k }, func() {
			s.renameField()
		}, func() {
			ui.Text(func() string { return row().Title }).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		})
		ui.Dynamic(func() {
			rw := row()
			if rw.Tag != "" {
				ui.Box().Style(style.Padding(0, 4), style.Radius(RadiusChip), style.BorderWidth(1), style.BorderColor(muted), style.NoShrink(true)).Children(func() {
					ui.Text(rw.Tag).Style(textSize(10), style.TextColor(muted), style.SingleLine(true))
				})
			}
			if rw.Busy {
				ui.Spinner().Style(style.Width(14), style.Height(14)).Label("Busy")
			}
			if rw.Alert != "" {
				Icon("dialog-warning").Label(rw.Alert).Tooltip(rw.Alert).Style(style.TextColor(func() style.Color {
					if emphasized() {
						return ColorsOf(c.Theme()).SelectedText
					}
					return style.Palette.Warning
				}))
			}
			if rw.Count != "" {
				count, tone := rw.Count, rw.CountTone
				ui.Show(emphasized, func() {
					selectedPill(count).Style(style.NoShrink(true))
				}, func() {
					if tone == Accent {
						// In the window's accent: the tree's theme has the
						// selected fill for it, and the outline too.
						line := func() style.Color {
							th := *c.Theme()
							th.Accent = s.accent.Get()
							return ToneLine(&th, tone)
						}
						outlinedPill(count, s.accent.Get, line, nil)
						return
					}
					Pill(count, tone)
				})
			}
		})
	})
}

// renameField draws the field of the name being typed.
func (s *SourceList[K]) renameField() {
	in := ui.TextInput(s.draft)
	in.Label("Name").AutoFocus().Style(style.Grow(1), style.MinWidth(0), style.Height(24))
	end := func(keep bool) {
		k := s.renaming.Peek()
		if k.none {
			return
		}
		s.renaming.Set(noRow[K]())
		if s.rowOf(k) < 0 {
			return
		}
		if name := strings.TrimSpace(s.draft.Peek()); keep && name != "" && name != s.renameFrom {
			s.Rename(k.item, name)
		}
	}
	in.OnShortcut(0, ui.KeyEscape, func() {
		end(false)
		s.tree.Focus()
	})
	in.OnSubmit(func() {
		end(true)
		s.tree.Focus()
	})
	in.OnFocusLeave(func() { end(true) })
}
