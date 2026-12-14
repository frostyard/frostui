package frostui

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mailTree is a small tree of mailboxes by name.
var mailTree = map[string][]string{
	"Projects": {"Alpha", "Beta"},
	"Alpha":    {"Drafts"},
}

func mailSections() []SourceSection[string] {
	return []SourceSection[string]{
		{ID: "fav", Title: "Favorites", Items: []string{"Inbox", "Flagged"}},
		{ID: "work", Title: "Work", Items: []string{"Inbox", "Projects", "Spam"}},
	}
}

func mailList() *SourceList[string] {
	return &SourceList[string]{
		Label:    "Mailboxes",
		Children: func(item string) []string { return mailTree[item] },
		Row: func(item string) SourceRow {
			r := SourceRow{Title: item, Icon: "folder"}
			switch item {
			case "Inbox":
				r.Count, r.CountTone = "12", Accent
			case "Spam":
				r.Alert = "The server refused the login"
			case "Flagged":
				r.Busy, r.Tag = true, "VIP"
			}
			return r
		},
	}
}

func listTester(l *SourceList[string], sections []SourceSection[string]) *ui.Tester {
	return listTesterOf(l, sectionsOf(sections).Get)
}

// listTesterOf draws l with the sections that sections returns.
func listTesterOf(l *SourceList[string], sections func() []SourceSection[string]) *ui.Tester {
	return ui.NewTester(func() {
		Adapt()
		ui.Column().Style(s.Width(280), s.Height(600), s.Align(s.Stretch)).Children(func() {
			l.View(sections).Style(s.Grow(1))
		})
	}, 700, 640)
}

// sectionsOf holds sections in a signal, which a test sets to change them.
func sectionsOf[K comparable](sections []SourceSection[K]) *ui.Signal[[]SourceSection[K]] {
	return ui.NewSignalFunc(sections, nil)
}

// withItems returns sections with section i holding items.
func withItems(sections []SourceSection[string], i int, items ...string) []SourceSection[string] {
	sections = slices.Clone(sections)
	sections[i].Items = items
	return sections
}

func TestSourceListShowsSectionsAndRows(t *testing.T) {
	tt := listTester(mailList(), mailSections())
	for _, want := range []string{"Favorites", "Work", "Inbox", "12", "Flagged", "VIP", "Projects", "Spam"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if tt.HasText("Alpha") {
		t.Error("the child of a closed item shows")
	}
	for _, name := range []string{"Inbox, 12", "Spam, The server refused the login", "Flagged, VIP, busy"} {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
			t.Errorf("no tree item named %q", name)
		}
	}
}

func TestSourceListRowShowsItsTooltipOnHover(t *testing.T) {
	l := mailList()
	row := l.Row
	l.Row = func(item string) SourceRow {
		r := row(item)
		if item == "Projects" {
			r.Tooltip = "Repositories: frostyard/snow"
		}
		return r
	}
	tt := listTester(l, mailSections())
	if tt.HasText("Repositories: frostyard/snow") {
		t.Fatal("the tooltip shows before the pointer rests on the row")
	}
	at, ok := tt.Find("Projects")
	if !ok {
		t.Fatalf("no Projects row in %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2})
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("Repositories: frostyard/snow") {
		t.Errorf("hovering the row shows no tooltip: %q", tt.Texts())
	}
}

// hoverText rests the pointer on the text until a tooltip would show, and
// returns the texts on screen then.
func hoverText(t *testing.T, tt *ui.Tester, text string) []string {
	t.Helper()
	at, ok := tt.Find(text)
	if !ok {
		t.Fatalf("no %q in %q", text, tt.Texts())
	}
	tt.MoveTo(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2})
	tt.Advance(2 * time.Second)
	tt.Frame()
	return tt.Texts()
}

func TestSourceListSectionHeaderShowsItsTooltipOnHover(t *testing.T) {
	const tip = "Messages that wait for an answer"
	sections := mailSections()
	sections[1].Tooltip = tip
	tt := listTester(mailList(), sections)
	if tt.HasText(tip) {
		t.Fatal("the tooltip shows before the pointer rests on the header")
	}
	if texts := hoverText(t, tt, "Favorites"); slices.Contains(texts, tip) {
		t.Errorf("hovering another section's header shows its tooltip: %q", texts)
	}
	if texts := hoverText(t, tt, "Work"); !slices.Contains(texts, tip) {
		t.Errorf("hovering the header shows no tooltip: %q", texts)
	}
}

func TestSourceListSectionHeaderWithoutTooltipShowsNone(t *testing.T) {
	tt := listTester(mailList(), mailSections())
	before := slices.Clone(tt.Texts())
	if after := hoverText(t, tt, "Work"); !slices.Equal(before, after) {
		t.Errorf("hovering a header without a tooltip changed the texts:\nbefore %q\nafter  %q", before, after)
	}
}

func TestSourceListSectionHeaderHidesItsItems(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Projects") || l.SectionOpen("work") {
		t.Errorf("Work did not close: %q", tt.Texts())
	}
	if !tt.HasText("Flagged") {
		t.Error("closing Work closed Favorites")
	}
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Projects") || !l.SectionOpen("work") {
		t.Errorf("Work did not open: %q", tt.Texts())
	}
	l.SetSectionOpen("fav", false)
	tt.Frame()
	if tt.HasText("Flagged") {
		t.Error("SetSectionOpen did not hide the section")
	}
}

func TestSourceListChoosesNothingAtFirst(t *testing.T) {
	l := mailList()
	fired := 0
	l.OnSelect = func(string) { fired++ }
	// Calls before the first frame must not make the first row a choice.
	l.SetSectionOpen("files", true)
	l.SetOpen("files", "Projects", true)
	tt := listTester(l, []SourceSection[string]{{ID: "files", Items: []string{"Projects", "Spam"}}})
	tt.Frame()
	if item, _, ok := l.Selected(); ok || fired != 0 {
		t.Errorf("Selected = %q, %v; OnSelect ran %d times", item, ok, fired)
	}
}

func TestSourceListF2WhileRenamingKeepsTheDraft(t *testing.T) {
	l := mailList()
	l.Rename = func(string, string) {}
	tt := listTester(l, mailSections())
	l.StartRename("work", "Spam")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Junk")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	if l.draft.Peek() != "Junk" {
		t.Errorf("draft = %q after F2 in the field", l.draft.Peek())
	}
}

func TestSourceListWithoutATitleHasNoHeader(t *testing.T) {
	l := mailList()
	tt := listTester(l, []SourceSection[string]{{ID: "files", Items: []string{"Projects", "Spam"}}})
	if !tt.HasText("Projects") || !tt.HasText("Spam") {
		t.Errorf("%q", tt.Texts())
	}
	a, ok := tt.AccessByRole(ui.RoleTreeItem, "Projects")
	if !ok || a.Level != 1 {
		t.Errorf("Projects = %+v, %v; want level 1", a, ok)
	}
}

func TestSourceListChoosesByClickAndKeys(t *testing.T) {
	l := mailList()
	var chosen []string
	l.OnSelect = func(item string) { chosen = append(chosen, item) }
	tt := listTester(l, mailSections())
	if err := tt.Click("Flagged"); err != nil {
		t.Fatal(err)
	}
	if item, section, ok := l.Selected(); !ok || item != "Flagged" || section != "fav" {
		t.Fatalf("Selected = %q, %q, %v", item, section, ok)
	}
	// Down passes the Work header, which is never chosen.
	tt.Key(0, ui.KeyDown)
	if item, section, ok := l.Selected(); !ok || item != "Inbox" || section != "work" {
		t.Fatalf("after Down: %q, %q, %v", item, section, ok)
	}
	tt.Key(0, ui.KeyDown)
	if item, _, _ := l.Selected(); item != "Projects" {
		t.Fatalf("after Down twice: %q", item)
	}
	tt.Key(0, ui.KeyRight)
	if !l.IsOpen("work", "Projects") || !tt.HasText("Alpha") {
		t.Errorf("Right did not open Projects: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if item, _, _ := l.Selected(); item != "Alpha" {
		t.Errorf("Right on an open item chose %q, want its first child", item)
	}
	tt.Key(0, ui.KeyLeft)
	if item, _, _ := l.Selected(); item != "Projects" {
		t.Errorf("Left on a leaf chose %q, want its parent", item)
	}
	tt.Key(0, ui.KeyLeft)
	if l.IsOpen("work", "Projects") || tt.HasText("Alpha") {
		t.Error("Left did not close Projects")
	}
	want := []string{"Flagged", "Inbox", "Projects", "Alpha", "Projects"}
	if !reflect.DeepEqual(chosen, want) {
		t.Errorf("OnSelect saw %q, want %q", chosen, want)
	}
}

func TestSourceListKeepsTheChoiceThroughAClosedSection(t *testing.T) {
	l := mailList()
	fired := 0
	tt := listTester(l, mailSections())
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	l.OnSelect = func(string) { fired++ }
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if item, _, ok := l.Selected(); !ok || item != "Projects" {
		t.Errorf("closing the section lost the choice: %q, %v", item, ok)
	}
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleTreeItem, "Projects"); !a.Selected {
		t.Errorf("the choice does not show again: %+v", a)
	}
	if fired != 0 {
		t.Errorf("OnSelect ran %d times: the user chose nothing", fired)
	}
}

func TestSourceListForgetsAChoiceThatIsGone(t *testing.T) {
	l := mailList()
	sections := sectionsOf(mailSections())
	tt := listTesterOf(l, sections.Get)
	if err := tt.Click("Spam"); err != nil {
		t.Fatal(err)
	}
	sections.Set(withItems(sections.Peek(), 1, "Inbox", "Projects"))
	tt.Frame()
	tt.Frame()
	if item, _, ok := l.Selected(); ok {
		t.Errorf("a removed item is still chosen: %q", item)
	}
}

func TestSourceListTellsAnItemInTwoSectionsApart(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	l.Select("work", "Inbox")
	tt.Frame()
	if _, section, ok := l.Selected(); !ok || section != "work" {
		t.Errorf("section = %q, %v", section, ok)
	}
	l.Select("", "Inbox")
	tt.Frame()
	if _, section, _ := l.Selected(); section != "fav" {
		t.Errorf("Select in any section chose %q, want the first that holds it", section)
	}
}

func TestSourceListSelectOpensTheWayToAnItem(t *testing.T) {
	l := mailList()
	fired := 0
	l.OnSelect = func(string) { fired++ }
	tt := listTester(l, mailSections())
	l.SetSectionOpen("work", false)
	tt.Frame()
	l.Select("work", "Drafts")
	tt.Frame()
	if !l.SectionOpen("work") || !l.IsOpen("work", "Projects") || !l.IsOpen("work", "Alpha") {
		t.Errorf("the way to Drafts is not open: %v", l.OpenItems("work"))
	}
	if !tt.HasText("Drafts") {
		t.Errorf("Drafts does not show: %q", tt.Texts())
	}
	if item, _, ok := l.Selected(); !ok || item != "Drafts" {
		t.Errorf("Selected = %q, %v", item, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Drafts"); !ok || !a.Selected {
		t.Errorf("Drafts = %+v, %v, want the row chosen", a, ok)
	}
	if fired != 0 {
		t.Errorf("Select ran OnSelect %d times", fired)
	}
	l.ClearSelection()
	tt.Frame()
	if _, _, ok := l.Selected(); ok {
		t.Error("ClearSelection left a choice")
	}
	l.Select("work", "Missing")
	tt.Frame()
	if _, _, ok := l.Selected(); ok {
		t.Error("selecting an item no section holds chose one")
	}
}

func TestSourceListCollapseAndExpandAll(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	l.ExpandAll()
	tt.Frame()
	if !tt.HasText("Drafts") {
		t.Errorf("ExpandAll: %q", tt.Texts())
	}
	got := l.OpenItems("work")
	slices.Sort(got)
	if !reflect.DeepEqual(got, []string{"Alpha", "Projects"}) {
		t.Errorf("OpenItems = %q", got)
	}
	l.CollapseAll()
	tt.Frame()
	if tt.HasText("Alpha") || !tt.HasText("Projects") {
		t.Errorf("CollapseAll: %q", tt.Texts())
	}
}

func TestSourceListActivates(t *testing.T) {
	l := mailList()
	var got []string
	l.OnActivate = func(item string, mods ui.Modifiers) { got = append(got, fmt.Sprint(item, "/", mods)) }
	tt := listTester(l, mailSections())
	if err := tt.Click("Spam"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Cmd, ui.KeyEnter)
	want := []string{fmt.Sprint("Spam/", ui.Modifiers(0)), fmt.Sprint("Spam/", ui.Cmd)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OnActivate saw %q, want %q", got, want)
	}
}

func TestSourceListBuildsContextMenus(t *testing.T) {
	l := mailList()
	got := ""
	l.Menu = func(m *ui.Menu, item, section string) {
		m.Item("Empty " + item).OnClick(func() {
			got = section + "/" + item
		})
	}
	tt := listTester(l, mailSections())
	if err := tt.RightClick("Spam"); err != nil {
		t.Fatal(err)
	}
	if m := tt.Menu(); len(m) != 1 || m[0] != "Empty Spam" {
		t.Fatalf("menu = %q", m)
	}
	if err := tt.ChooseMenuItem("Empty Spam"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got != "work/Spam" {
		t.Errorf("menu acted on %q", got)
	}
}

// dragTo drags from the center of the element named from to the one named
// to, and lets go.
func dragTo(t *testing.T, tt *ui.Tester, from, to string, hold func()) {
	t.Helper()
	a, ok := tt.Find(from)
	b, ok2 := tt.Find(to)
	if !ok || !ok2 {
		t.Fatalf("cannot find %q or %q in %q", from, to, tt.Texts())
	}
	ax, ay, bx, by := a.X+a.W/2, a.Y+a.H/2, b.X+b.W/2, b.Y+b.H/2
	tt.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
	tt.MoveTo(ui.Point{X: ax + 8, Y: ay + 8})
	tt.MoveTo(ui.Point{X: bx, Y: by})
	tt.Frame()
	if hold != nil {
		hold()
	}
	tt.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
	tt.Frame()
}

type message struct{ subject string }

func TestSourceListTakesDrops(t *testing.T) {
	l := mailList()
	type dropped struct {
		box  string
		subj string
		mods ui.Modifiers
	}
	var got []dropped
	DropOn(l, func(item string, _ message) bool { return item != "Flagged" }, func(item string, m message, mods ui.Modifiers) {
		got = append(got, dropped{item, m.subject, mods})
	})
	sections := mailSections()
	tt := ui.NewTester(func() {
		Adapt()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Width(280), s.Align(s.Stretch)).Children(func() { l.View(sectionsOf(sections).Get).Style(s.Grow(1)) })
			ui.Box().Style(s.Width(120), s.Height(40)).Drag(message{"Hello"}).Children(func() { ui.Text("A message") })
		})
	}, 700, 640)
	tint := func(name string) any {
		r, _ := tt.Find(name)
		return tt.Image().RGBAAt(int(r.X+r.W)-2, int(r.Y+r.H/2))
	}
	before := tint("Spam")
	var during any
	dragTo(t, tt, "A message", "Spam", func() { during = tint("Spam") })
	if len(got) != 1 || got[0].box != "Spam" || got[0].subj != "Hello" {
		t.Fatalf("drops = %+v", got)
	}
	if during == before {
		t.Error("the row does not show that it takes the value")
	}
	got = nil
	before = tint("Flagged")
	dragTo(t, tt, "A message", "Flagged", func() { during = tint("Flagged") })
	if len(got) != 0 {
		t.Errorf("a row that refuses the value took it: %+v", got)
	}
	if during != before {
		t.Error("a row that refuses the value shows it would take it")
	}
}

func TestSourceListDragsItsItems(t *testing.T) {
	l := mailList()
	l.DragItems = func(items []string) any { return items }
	var moved []string
	var into string
	DropOn(l, func(item string, _ []string) bool { return mailTree[item] != nil },
		func(item string, v []string, _ ui.Modifiers) { into, moved = item, v })
	tt := listTester(l, mailSections())
	dragTo(t, tt, "Spam", "Projects", nil)
	if into != "Projects" || !reflect.DeepEqual(moved, []string{"Spam"}) {
		t.Errorf("into %q moved %q", into, moved)
	}
}

func TestSourceListRenamesInPlace(t *testing.T) {
	l := mailList()
	var renamed [][2]string
	l.Rename = func(item, name string) { renamed = append(renamed, [2]string{item, name}) }
	l.CanRename = func(item string) bool { return item != "Inbox" }
	tt := listTester(l, mailSections())
	if err := tt.Click("Spam"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF2)
	if !l.Renaming() {
		t.Fatal("F2 did not start renaming")
	}
	if !tt.Focused("Name") {
		t.Fatal("the field did not take the focus")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Junk")
	tt.Key(0, ui.KeyEnter)
	if l.Renaming() {
		t.Fatal("Enter did not end renaming")
	}
	if want := [][2]string{{"Spam", "Junk"}}; !reflect.DeepEqual(renamed, want) {
		t.Errorf("renamed = %v, want %v", renamed, want)
	}
	if a, ok := tt.AccessByRole(ui.RoleTree, "Mailboxes"); !ok || !a.Focused && !tt.Focused("Mailboxes") {
		t.Errorf("the focus did not go back to the tree: %+v, %v", a, ok)
	}

	renamed = nil
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Other")
	tt.Key(0, ui.KeyEscape)
	if l.Renaming() || renamed != nil {
		t.Errorf("Escape: renaming %v, renamed %v", l.Renaming(), renamed)
	}

	l.StartRename("work", "Inbox")
	if l.Renaming() {
		t.Error("an item CanRename refuses started renaming")
	}
	l.StartRename("work", "Projects")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if renamed != nil {
		t.Errorf("keeping the name renamed it: %v", renamed)
	}
}

func TestSourceListRenamesAnItemFoundInAnySection(t *testing.T) {
	l := mailList()
	var renamed []string
	l.Rename = func(item, name string) { renamed = append(renamed, item+"="+name) }
	tt := listTester(l, mailSections())
	l.StartRename("", "Spam")
	tt.Frame()
	if !tt.Focused("Name") {
		t.Fatalf("no field took the focus: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Junk")
	tt.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(renamed, []string{"Spam=Junk"}) {
		t.Errorf("renamed = %q", renamed)
	}
	l.StartRename("", "Missing")
	tt.Frame()
	if l.Renaming() {
		t.Error("renaming an item no section holds stays on with no field")
	}
}

func TestSourceListRenameEndsWhenItsRowGoes(t *testing.T) {
	l := mailList()
	var renamed, activated []string
	l.Rename = func(item, name string) { renamed = append(renamed, item+"="+name) }
	l.OnActivate = func(item string, _ ui.Modifiers) { activated = append(activated, item) }
	sections := sectionsOf(mailSections())
	tt := listTesterOf(l, sections.Get)
	l.StartRename("work", "Spam")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Junk")
	sections.Set(withItems(sections.Peek(), 1, "Inbox", "Projects"))
	tt.Frame()
	tt.Frame()
	if l.Renaming() {
		t.Fatal("the rename stayed on after its row went")
	}
	if renamed != nil {
		t.Errorf("a rename whose row went called Rename: %q", renamed)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(activated, []string{"Projects"}) {
		t.Errorf("Enter after the rename activated %q", activated)
	}
	tt.Key(0, ui.KeyF2)
	if !l.Renaming() {
		t.Error("F2 after the rename did not start another")
	}
}

func TestSourceListTrimsANewName(t *testing.T) {
	for _, tc := range []struct {
		typed string
		want  []string
	}{
		{"  Junk  ", []string{"Spam=Junk"}},
		{"   ", nil},
		{"  Spam ", nil},
	} {
		l := mailList()
		var renamed []string
		l.Rename = func(item, name string) { renamed = append(renamed, item+"="+name) }
		tt := listTester(l, mailSections())
		l.StartRename("work", "Spam")
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(tc.typed)
		tt.Key(0, ui.KeyEnter)
		if !reflect.DeepEqual(renamed, tc.want) {
			t.Errorf("typed %q: renamed %q, want %q", tc.typed, renamed, tc.want)
		}
	}
}

func TestSourceListRenameEndsWhenTheFocusLeaves(t *testing.T) {
	l := mailList()
	var renamed []string
	l.Rename = func(_, name string) { renamed = append(renamed, name) }
	other := ui.NewSignal("")
	sections := mailSections()
	tt := ui.NewTester(func() {
		Adapt()
		ui.Column().Style(s.Width(280), s.Height(600), s.Align(s.Stretch)).Children(func() {
			ui.TextInput(other).Label("Other")
			l.View(sectionsOf(sections).Get).Style(s.Grow(1))
		})
	}, 700, 640)
	l.StartRename("work", "Spam")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Junk")
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if l.Renaming() || !reflect.DeepEqual(renamed, []string{"Junk"}) {
		t.Errorf("renaming %v, renamed %v", l.Renaming(), renamed)
	}
}

func TestSourceListTagUsesTheSelectedTextOnlyWhileEmphasized(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	l := mailList()
	other := ui.NewSignal("")
	var selected, muted s.Color
	tt := ui.NewTester(func() {
		c := ui.Current()
		Adapt()
		// The palette's colors are the theme's: resolved, they are what shows.
		selected, muted = c.Theme().Resolve(ColorsOf(c.Theme()).SelectedText), c.Theme().Resolve(s.Palette.TextMuted)
		ui.Column().Style(s.Width(280), s.Height(600), s.Align(s.Stretch)).Children(func() {
			ui.TextInput(other).Label("Other")
			l.View(mailSections).Style(s.Grow(1))
		})
	}, 700, 640)
	colorInTag := func(want s.Color) bool {
		rect, ok := tt.Find("VIP")
		if !ok {
			t.Fatal("missing VIP tag")
		}
		frame := tt.Image()
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				p := frame.RGBAAt(x, y)
				if colorDistance(s.RGB(p.R, p.G, p.B), want) <= 5 {
					return true
				}
			}
		}
		return false
	}
	if err := tt.Click("Flagged"); err != nil {
		t.Fatal(err)
	}
	if !colorInTag(selected) {
		t.Fatal("focused selection does not use selected text for the tag")
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if item, _, ok := l.Selected(); !ok || item != "Flagged" {
		t.Fatalf("focus change cleared the selection: %q, %v", item, ok)
	}
	if !colorInTag(muted) || colorInTag(selected) {
		t.Fatal("unfocused selection does not use normal muted tag text")
	}
}

func TestSourceListIsATreeForAssistiveTechnology(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	if _, ok := tt.AccessByRole(ui.RoleTree, "Mailboxes"); !ok {
		t.Fatal("no tree named Mailboxes")
	}
	head, ok := tt.AccessByRole(ui.RoleTreeItem, "Work")
	if !ok || head.Level != 1 || !head.Expandable || !head.Expanded {
		t.Errorf("Work = %+v, %v; want level 1, open", head, ok)
	}
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Projects")
	if !ok || item.Level != 2 || !item.Expandable || item.Expanded {
		t.Errorf("Projects = %+v, %v; want level 2, closed", item, ok)
	}
	l.SetOpen("work", "Projects", true)
	tt.Frame()
	if item, _ = tt.AccessByRole(ui.RoleTreeItem, "Projects"); !item.Expanded {
		t.Errorf("Projects open = %+v", item)
	}
	if leaf, ok := tt.AccessByRole(ui.RoleTreeItem, "Beta"); !ok || leaf.Level != 3 || leaf.Expandable {
		t.Errorf("Beta = %+v, %v; want level 3, a leaf", leaf, ok)
	}
	if err := tt.Click("Spam"); err != nil {
		t.Fatal(err)
	}
	if spam, _ := tt.AccessByRole(ui.RoleTreeItem, "Spam, The server refused the login"); !spam.Selected {
		t.Errorf("Spam = %+v, want selected", spam)
	}
}

func TestSourceListSpokenReplacesTheStateRead(t *testing.T) {
	l := mailList()
	row := l.Row
	l.Row = func(item string) SourceRow {
		r := row(item)
		if item == "Inbox" {
			r.Spoken = "12 unread"
		}
		return r
	}
	tt := listTester(l, mailSections())
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox, 12 unread"); !ok {
		t.Errorf("no tree item reads the spoken count")
	}
}

func TestSourceListBuildsOnlyTheRowsInView(t *testing.T) {
	items := make([]int, 10000)
	for i := range items {
		items[i] = i
	}
	rows := 0
	l := &SourceList[int]{
		Label:    "Files",
		Children: func(int) []int { return nil },
		Row: func(i int) SourceRow {
			rows++
			return SourceRow{Title: fmt.Sprintf("Note %d", i)}
		},
	}
	sections := []SourceSection[int]{{ID: "v", Title: "Vault", Items: items}}
	tt := ui.NewTester(func() {
		Adapt()
		ui.Column().Style(s.Width(280), s.Height(400), s.Align(s.Stretch)).Children(func() { l.View(sectionsOf(sections).Get).Style(s.Grow(1)) })
	}, 700, 420)
	// The view runs once: the rows it builds are those it asked for.
	tt.Frame()
	if rows == 0 || rows > 500 {
		t.Errorf("the list asked for %d rows of 10000", rows)
	}
	l.Select("v", 9000)
	tt.Frame()
	if !tt.HasText("Note 9000") {
		t.Errorf("Select did not scroll to a far row: %q", tt.Texts())
	}
}

func TestSourceListClickIsIndependentOfKeyboardSelection(t *testing.T) {
	l := mailList()
	var clicked []string
	l.OnClick = func(item string, _ ui.Modifiers) { clicked = append(clicked, item) }
	tt := listTester(l, mailSections())
	if err := tt.Click("Inbox"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 1000, Y: 1000})
	tt.Key(0, ui.KeyDown)
	if !slices.Equal(clicked, []string{"Inbox"}) {
		t.Fatalf("clicks %v", clicked)
	}
}

func TestSourceListClickIncludesEnter(t *testing.T) {
	l := mailList()
	var clicked []string
	l.OnActivate = nil
	l.OnClick = func(item string, _ ui.Modifiers) { clicked = append(clicked, item) }
	tt := listTester(l, mailSections())
	if err := tt.Click("Inbox"); err != nil {
		t.Fatal(err)
	}
	for _, mods := range []ui.Modifiers{0, ui.Cmd, ui.Cmd | ui.Alt} {
		tt.Key(mods, ui.KeyEnter)
	}
	if !slices.Equal(clicked, []string{"Inbox", "Inbox", "Inbox", "Inbox"}) {
		t.Fatalf("click and Enter: %v", clicked)
	}
}

func TestSourceListMiddleClick(t *testing.T) {
	for _, ending := range []string{"inside", "outside", "canceled"} {
		t.Run(ending, func(t *testing.T) {
			l := mailList()
			var clicked string
			selected := 0
			l.OnSelect = func(string) { selected++ }
			l.OnMiddleClick = func(item string, _ ui.Modifiers) { clicked = item }
			tt := listTester(l, mailSections())
			if err := tt.Click("Projects"); err != nil {
				t.Fatal(err)
			}
			item, section, chosen := l.Selected()
			before := selected
			r, ok := tt.Find("Inbox")
			if !ok {
				t.Fatal("no Inbox")
			}
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.PressButton(ui.Point{X: x, Y: y}, 2, 1)
			if clicked != "" {
				t.Fatal("middle press activated before release")
			}
			switch ending {
			case "inside":
				tt.ReleaseButton(ui.Point{X: x, Y: y}, 2)
			case "outside":
				tt.MoveTo(ui.Point{X: 600, Y: 620})
				tt.ReleaseButton(ui.Point{X: 600, Y: 620}, 2)
			case "canceled":
				tt.CancelPress()
			}
			want := ""
			if ending == "inside" {
				want = "Inbox"
			}
			if clicked != want {
				t.Fatalf("middle click %q, want %q", clicked, want)
			}
			afterItem, afterSection, afterChosen := l.Selected()
			if item != afterItem || section != afterSection || chosen != afterChosen || before != selected {
				t.Fatalf("middle click changed selection: %q/%q/%v (%d callbacks) -> %q/%q/%v (%d callbacks)", item, section, chosen, before, afterItem, afterSection, afterChosen, selected)
			}
		})
	}
}

// TestSourceListMiddleClickSurvivesRowsBuiltAgain middle-clicks rows after
// the list built them anew many times, as they scrolled far away and back
// and as their sections closed and opened: a row keeps nothing of its own
// for the click (no ui.Handle, which would stay registered with the window
// each time), and each click still fires exactly once, released over its
// own row. A release over the next row, outside the list or over the
// section header just above the row, or a canceled press, fires none.
func TestSourceListMiddleClickSurvivesRowsBuiltAgain(t *testing.T) {
	notes := make([]string, 2000)
	for i := range notes {
		notes[i] = fmt.Sprintf("Note %d", i)
	}
	sections := []SourceSection[string]{
		{ID: "pinned", Title: "Pinned", Items: []string{"Today", "Ideas"}},
		{ID: "vault", Title: "Vault", Items: notes},
	}
	l := &SourceList[string]{
		Label:    "Notes",
		Children: func(string) []string { return nil },
		Row:      func(item string) SourceRow { return SourceRow{Title: item, Icon: "text-x-generic"} },
	}
	var clicked []string
	selected := 0
	l.OnSelect = func(string) { selected++ }
	l.OnMiddleClick = func(item string, _ ui.Modifiers) { clicked = append(clicked, item) }
	tt := ui.NewTester(func() {
		Adapt()
		ui.Column().Style(s.Width(280), s.Height(400), s.Align(s.Stretch)).Children(func() { l.View(sectionsOf(sections).Get).Style(s.Grow(1)) })
	}, 700, 420)
	if err := tt.Click("Ideas"); err != nil {
		t.Fatal(err)
	}
	item, section, chosen := l.Selected()
	before := selected

	center := func(name string) (float32, float32) {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no %q in %q", name, tt.Texts())
		}
		return r.X + r.W/2, r.Y + r.H/2
	}
	for cycle := range 5 {
		tt.Scroll(ui.Point{X: 140, Y: 200}, 0, 40000)
		if tt.HasText("Note 3") || tt.HasText("Today") {
			t.Fatalf("cycle %d: the list did not scroll far down: %q", cycle, tt.Texts())
		}
		tt.Scroll(ui.Point{X: 140, Y: 200}, 0, -60000)
		if !tt.HasText("Note 3") || !tt.HasText("Today") {
			t.Fatalf("cycle %d: the list did not scroll back: %q", cycle, tt.Texts())
		}
		for _, header := range []string{"Vault", "Pinned"} {
			for range 2 {
				if err := tt.Click(header); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !l.SectionOpen("vault") || !l.SectionOpen("pinned") || !tt.HasText("Note 3") || !tt.HasText("Today") {
			t.Fatalf("cycle %d: the sections did not close and open again: %q", cycle, tt.Texts())
		}
	}
	tt.MoveTo(ui.Point{X: 600, Y: 400})

	var want []string
	for _, name := range []string{"Note 3", "Today", "Note 3"} {
		x, y := center(name)
		tt.PressButton(ui.Point{X: x, Y: y}, 2, 1)
		if !slices.Equal(clicked, want) {
			t.Fatalf("a middle press on %s clicked %q before its release", name, clicked)
		}
		tt.ReleaseButton(ui.Point{X: x, Y: y}, 2)
		want = append(want, name)
		if !slices.Equal(clicked, want) {
			t.Fatalf("middle click on %s: clicked %q, want %q", name, clicked, want)
		}
	}

	x, y := center("Note 3")
	nx, ny := center("Note 4")
	for _, ending := range []string{"over the next row", "outside the list", "canceled"} {
		tt.PressButton(ui.Point{X: x, Y: y}, 2, 1)
		switch ending {
		case "over the next row":
			tt.MoveTo(ui.Point{X: nx, Y: ny})
			tt.ReleaseButton(ui.Point{X: nx, Y: ny}, 2)
		case "outside the list":
			tt.MoveTo(ui.Point{X: 600, Y: 400})
			tt.ReleaseButton(ui.Point{X: 600, Y: 400}, 2)
		case "canceled":
			tt.CancelPress()
		}
		if !slices.Equal(clicked, want) {
			t.Fatalf("a middle press on Note 3 released %s clicked %q, want %q", ending, clicked, want)
		}
	}

	// Scrolled by less than a row, the section's header shows in part
	// above Today's row: a release there is over the header, not the row.
	// (Headers scroll with the rows: MyGo's sticky headers need a list's
	// Header, which a Tree does not take.)
	tt.Scroll(ui.Point{X: 140, Y: 200}, 0, 10)
	today, _ := tt.Find("Today")
	title, _ := tt.Find("Pinned")
	// The header's row is 28 DIPs tall, its title centered in it.
	header := ui.Rect{Y: title.Y + title.H/2 - 14, H: 28}
	ry := (max(header.Y, 0) + today.Y) / 2
	if !(header.Y < ry && ry < header.Y+header.H && ry < today.Y) {
		t.Fatalf("the Pinned header %+v (its title %+v) is not shown above Today's row %+v", header, title, today)
	}
	tt.PressButton(ui.Point{X: x, Y: today.Y + today.H - 6}, 2, 1)
	tt.MoveTo(ui.Point{X: x, Y: ry})
	tt.ReleaseButton(ui.Point{X: x, Y: ry}, 2)
	if !slices.Equal(clicked, want) {
		t.Fatalf("a middle press on Today released over the header above it clicked %q, want %q", clicked, want)
	}
	tt.Scroll(ui.Point{X: 140, Y: 200}, 0, -10)

	tt.PressButton(ui.Point{X: x, Y: y}, 2, 1)
	tt.ReleaseButton(ui.Point{X: x, Y: y}, 2)
	if want = append(want, "Note 3"); !slices.Equal(clicked, want) {
		t.Fatalf("a middle click after the missed ones: clicked %q, want %q", clicked, want)
	}

	afterItem, afterSection, afterChosen := l.Selected()
	if item != afterItem || section != afterSection || chosen != afterChosen || before != selected {
		t.Fatalf("middle clicks changed the selection: %q/%q/%v (%d callbacks) -> %q/%q/%v (%d callbacks)", item, section, chosen, before, afterItem, afterSection, afterChosen, selected)
	}
}

func TestSourceListOpenGeneration(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	before := l.OpenGeneration()
	tt.Frame()
	if l.OpenGeneration() != before {
		t.Fatal("idle frame changed open state")
	}
	l.SetOpen("work", "Projects", true)
	opened := l.OpenGeneration()
	if opened == before {
		t.Fatal("opening did not change generation")
	}
	l.SetOpen("work", "Projects", true)
	if l.OpenGeneration() != opened {
		t.Fatal("idempotent open changed generation")
	}
	l.SetOpen("work", "Projects", false)
	closed := l.OpenGeneration()
	if closed == opened {
		t.Fatal("closing did not change generation")
	}
	l.SetOpen("work", "Projects", false)
	if l.OpenGeneration() != closed {
		t.Fatal("idempotent close changed generation")
	}
	// Replacing one member with another changes the set without changing its size.
	l.SetOpen("work", "Projects", true)
	before = l.OpenGeneration()
	l.SetOpen("work", "Projects", false)
	l.SetOpen("work", "Alpha", true)
	if l.OpenGeneration() == before {
		t.Fatal("same-sized membership change was missed")
	}
}

func TestSourceListKeyboardChangesOpenGeneration(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	before := l.OpenGeneration()
	tt.Key(0, ui.KeyRight)
	opened := l.OpenGeneration()
	if opened == before || !l.IsOpen("work", "Projects") {
		t.Fatal("Right did not advance the open generation")
	}
	tt.Key(0, ui.KeyLeft)
	if l.OpenGeneration() == opened || l.IsOpen("work", "Projects") {
		t.Fatal("Left did not advance the open generation")
	}
}

func TestSourceListEnterPrefersOnActivate(t *testing.T) {
	for _, mods := range []ui.Modifiers{0, ui.Cmd, ui.Cmd | ui.Alt} {
		l := mailList()
		clicks, activates := 0, 0
		l.OnClick = func(string, ui.Modifiers) { clicks++ }
		l.OnActivate = func(_ string, got ui.Modifiers) {
			activates++
			if got != mods {
				t.Errorf("mods %v, want %v", got, mods)
			}
		}
		tt := listTester(l, mailSections())
		if err := tt.Click("Inbox"); err != nil {
			t.Fatal(err)
		}
		tt.Key(mods, ui.KeyEnter)
		if clicks != 1 || activates != 1 {
			t.Fatalf("mods %v: %d clicks, %d activations", mods, clicks, activates)
		}
	}
}

func TestSourceListDoubleClickCallsOnClickTwice(t *testing.T) {
	l := mailList()
	clicks := 0
	l.OnClick = func(string, ui.Modifiers) { clicks++ }
	tt := listTester(l, mailSections())
	for range 2 {
		if err := tt.Click("Inbox"); err != nil {
			t.Fatal(err)
		}
	}
	if clicks != 2 {
		t.Fatalf("double click called OnClick %d times", clicks)
	}
}

// TestSourceListKeysPassTheHeaders checks that no key chooses a section's
// header: the keys that move along the rows pass it to the nearest item the
// way they went, or the other way at an end, and stay put when no item is
// past it; Left on an item at the top of a section stays on it. OnSelect
// hears only of items.
func TestSourceListKeysPassTheHeaders(t *testing.T) {
	l := mailList()
	var chosen []string
	l.OnSelect = func(item string) { chosen = append(chosen, item) }
	tt := listTester(l, mailSections())
	at := func(step, wantSection, wantItem string) {
		t.Helper()
		item, section, ok := l.Selected()
		if !ok || item != wantItem || section != wantSection {
			t.Fatalf("after %s: Selected = %q, %q, %v; want %q in %q", step, item, section, ok, wantItem, wantSection)
		}
		for _, name := range []string{"Favorites", "Work"} {
			if a, _ := tt.AccessByRole(ui.RoleTreeItem, name); a.Selected {
				t.Fatalf("after %s: the %s header reads as chosen", step, name)
			}
		}
	}
	if err := tt.Click("Spam"); err != nil {
		t.Fatal(err)
	}
	at("a click", "work", "Spam")
	// Home reaches the Favorites header at the top and goes down past it.
	tt.Key(0, ui.KeyHome)
	at("Home", "fav", "Inbox")
	// Up at the top has no item past the header: the choice stays.
	tt.Key(0, ui.KeyUp)
	at("Up at the top", "fav", "Inbox")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	at("Down past the Work header", "work", "Inbox")
	tt.Key(0, ui.KeyUp)
	at("Up past the Work header", "fav", "Flagged")
	// Left on an item of the top level goes to no parent: the header is not
	// one to choose.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	at("Left on an item at the top of a section", "work", "Inbox")
	// Closing Work hides the choice, which stays; the keys go on from the
	// top. End then reaches the last row, Work's header, and the choice
	// goes back up past it.
	l.SetSectionOpen("work", false)
	tt.Frame()
	at("closing the section with the choice", "work", "Inbox")
	tt.Key(0, ui.KeyHome)
	at("Home with the choice hidden", "fav", "Inbox")
	tt.Key(0, ui.KeyEnd)
	at("End with the last section closed", "fav", "Flagged")
	want := []string{"Spam", "Inbox", "Flagged", "Inbox", "Flagged", "Inbox", "Inbox", "Flagged"}
	if !reflect.DeepEqual(chosen, want) {
		t.Errorf("OnSelect saw %q, want %q", chosen, want)
	}
}

// TestSourceListClickOnAHeaderKeepsTheChoice checks that a click on a
// section's header opens or closes it and chooses nothing, with the choice
// in another section staying as it was.
func TestSourceListClickOnAHeaderKeepsTheChoice(t *testing.T) {
	l := mailList()
	tt := listTester(l, mailSections())
	if err := tt.Click("Flagged"); err != nil {
		t.Fatal(err)
	}
	fired := 0
	l.OnSelect = func(string) { fired++ }
	for range 2 {
		if err := tt.Click("Work"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if item, section, ok := l.Selected(); !ok || item != "Flagged" || section != "fav" {
			t.Fatalf("a click on the Work header moved the choice: %q, %q, %v", item, section, ok)
		}
	}
	if !l.SectionOpen("work") {
		t.Error("two clicks on the Work header left it closed")
	}
	// The keys go on from the choice, not from the header clicked.
	tt.Key(0, ui.KeyDown)
	if item, section, _ := l.Selected(); item != "Inbox" || section != "work" {
		t.Errorf("Down after the clicks chose %q in %q, want Inbox in work", item, section)
	}
	if fired != 1 {
		t.Errorf("OnSelect ran %d times, want once for Down", fired)
	}
}

// TestSourceListKeysPassAHeaderWithNothingChosen checks that the first key
// after Tab, with nothing chosen yet, passes a header too: Home goes to the
// first item, Down to the first item and End to the last.
func TestSourceListKeysPassAHeaderWithNothingChosen(t *testing.T) {
	for _, tc := range []struct {
		name          string
		key           ui.Key
		section, item string
	}{
		{"Home", ui.KeyHome, "fav", "Inbox"},
		{"Down", ui.KeyDown, "fav", "Inbox"},
		{"End", ui.KeyEnd, "work", "Spam"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := mailList()
			var chosen []string
			l.OnSelect = func(item string) { chosen = append(chosen, item) }
			tt := listTester(l, mailSections())
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			if a, ok := tt.AccessByRole(ui.RoleTree, "Mailboxes"); !ok || !a.Focused {
				t.Fatalf("Tab did not reach the list: %+v, %v", a, ok)
			}
			tt.Key(0, tc.key)
			item, section, ok := l.Selected()
			if !ok || item != tc.item || section != tc.section {
				t.Fatalf("Tab then %s: Selected = %q, %q, %v; want %q in %q", tc.name, item, section, ok, tc.item, tc.section)
			}
			if !reflect.DeepEqual(chosen, []string{tc.item}) {
				t.Errorf("OnSelect saw %q, want %q", chosen, tc.item)
			}
		})
	}
}

// TestSourceListAccentCountKeepsItsOutlineInOtherThemes draws a source
// list in MyGo's own themes with the desktop's accent: the accent count
// of a row not chosen keeps the outline of the window's accent, not one
// of the pale selected fill the tree's theme has for its accent.
func TestSourceListAccentCountKeepsItsOutlineInOtherThemes(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("Headless wasm has no native glyph renderer for this pixel check")
	}
	for _, dark := range []bool{false, true} {
		prefs := ui.Preferences{Accent: s.Hex("#e01b24")}
		l := mailList()
		set := false
		tt := ui.NewTesterWith(func() {
			if !set {
				set = true
				base := ui.LightTheme()
				if dark {
					base = ui.DarkTheme()
				}
				ui.Current().SetTheme(base.WithPreferences(prefs))
			}
			ui.Column().Style(s.Width(280), s.Height(600), s.Align(s.Stretch)).Children(func() {
				l.View(mailSections).Style(s.Grow(1))
			})
		}, 700, 640, ui.TesterOptions{Dark: dark, Preferences: prefs})
		if err := tt.Click("Flagged"); err != nil {
			t.Fatal(err)
		}
		r := rect(t, tt, "12")
		ground := pixel(tt, r.X+r.W+12, r.Y+r.H/2)
		far := 0
		for x := r.X - 9; x < r.X-1; x++ {
			far = max(far, colorDistance(pixel(tt, x, r.Y+r.H/2), ground))
		}
		if far < 40 {
			t.Errorf("dark %v: the accent count's outline is %d from the row's ground %v; want the window's accent", dark, far, ground)
		}
	}
}
