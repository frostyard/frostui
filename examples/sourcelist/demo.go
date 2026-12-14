package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/frostyard/frostui"
)

// folderPrefix starts the IDs of folders in the tree; other items are
// notes.
const folderPrefix = "folder:"

// note is one note of the example. Its body is a signal, as the editor
// writes it.
type note struct {
	id, title, folder string
	body              *ui.Signal[string]
	pinned            bool
}

// folder is one folder of the example.
type folder struct {
	name, problem string
	syncing       bool
}

// demo is the example's state. It belongs to the UI thread, as frostui's
// models do; the palette source's worker reads only its own copy. The
// state is plain: what changes it calls changed, and the parts of the view
// that show it follow rev.
type demo struct {
	post func(func())

	list     frostui.SourceList[string]
	palette  frostui.Palette
	info     frostui.Info
	settings frostui.Settings
	table    *frostui.CommandTable
	editor   ui.Element
	opener   frostui.Opener
	rev      *ui.Signal[uint64]

	linkPending bool
	linkStatus  string

	folders []*folder
	notes   []*note
	current *note
	nextID  int

	spellcheck, sync *ui.Signal[bool]
	theme, author    *ui.Signal[string]
	fontSize         *ui.Signal[float64]
}

// newDemo returns the example's state. post hands work to the UI thread
// (Window.Update in the program, a frostuitest.Loop in the tests).
func newDemo(post func(func())) *demo {
	d := &demo{post: post, rev: ui.NewSignal[uint64](0), theme: ui.NewSignal("System"), author: ui.NewSignal("Ada"), fontSize: ui.NewSignal(14.0),
		sync: ui.NewSignal(true), spellcheck: ui.NewSignal(false)}
	d.folders = []*folder{{name: "Projects"}, {name: "Journal", syncing: true}, {name: "Archive", problem: "The hub refused this folder"}}
	for _, n := range []struct{ title, folder, body string }{
		{"Garden plan", "Projects", "Tomatoes along the south wall.\n\nPress Ctrl K here to insert a link."},
		{"Reading list", "Projects", "Books for the winter."},
		{"Monday", "Journal", "Rain all day."},
		{"Old ideas", "Archive", ""},
	} {
		d.addNote(n.title, n.folder, n.body)
	}
	d.notes[0].pinned = true
	d.setUpList()
	d.setUpCommands()
	d.settings.Search = true
	d.palette.Sources = []frostui.PaletteSource{d.noteSource()}
	d.list.SetOpen("vault", folderPrefix+"Projects", true)
	d.open(d.notes[0])
	return d
}

// changed says the state changed: what shows it is made anew.
func (d *demo) changed() { d.rev.Update(func(v uint64) uint64 { return v + 1 }) }

// version reads rev, so that what calls it follows the state.
func (d *demo) version() uint64 { return d.rev.Get() }

func (d *demo) addNote(title, folder, body string) *note {
	d.nextID++
	n := &note{id: fmt.Sprintf("note:%d", d.nextID), title: title, folder: folder, body: ui.NewSignal(body)}
	d.notes = append(d.notes, n)
	d.changed()
	return n
}

func (d *demo) note(id string) *note {
	for _, n := range d.notes {
		if n.id == id {
			return n
		}
	}
	return nil
}

func (d *demo) open(n *note) {
	d.current = n
	d.list.Select("vault", n.id)
	d.changed()
}

// setUpList says how the tree shows and what it does.
func (d *demo) setUpList() {
	l := &d.list
	l.Label = "Notes"
	l.Children = func(item string) []string {
		name, ok := strings.CutPrefix(item, folderPrefix)
		if !ok {
			return nil
		}
		ids := []string{}
		for _, n := range d.notes {
			if n.folder == name {
				ids = append(ids, n.id)
			}
		}
		return ids
	}
	l.Row = func(item string) frostui.SourceRow {
		if name, ok := strings.CutPrefix(item, folderPrefix); ok {
			f := d.folderNamed(name)
			return frostui.SourceRow{Title: name, Icon: "folder", Count: fmt.Sprint(len(l.Children(item))),
				Busy: f.syncing, Alert: f.problem}
		}
		n := d.note(item)
		if n == nil {
			return frostui.SourceRow{Title: item}
		}
		return frostui.SourceRow{Title: n.title, Icon: "text-x-generic", Dim: n.body.Peek() == ""}
	}
	l.OnSelect = func(item string) {
		if n := d.note(item); n != nil {
			d.current = n
			d.changed()
		}
	}
	l.Menu = func(m *ui.Menu, item, section string) {
		n := d.note(item)
		if n == nil {
			d.table.MenuItem(m, "new")
			return
		}
		m.Item("Rename").Shortcut(0, ui.KeyF2).OnClick(func() {
			l.StartRename(section, item)
		})
		m.Item("Pinned").Checked(n.pinned).OnClick(func() {
			n.pinned = !n.pinned
			d.changed()
		})
	}
	l.CanRename = func(item string) bool { return d.note(item) != nil }
	l.Rename = func(item, name string) {
		d.note(item).title = name
		d.changed()
	}
	l.DragItems = func(items []string) any {
		for _, id := range items {
			if d.note(id) == nil {
				return nil
			}
		}
		return items
	}
	frostui.DropOn(l, func(item string, _ []string) bool { return strings.HasPrefix(item, folderPrefix) },
		func(item string, ids []string, _ ui.Modifiers) {
			for _, id := range ids {
				d.note(id).folder = strings.TrimPrefix(item, folderPrefix)
			}
			d.changed()
		})
}

func (d *demo) folderNamed(name string) *folder {
	for _, f := range d.folders {
		if f.name == name {
			return f
		}
	}
	return &folder{name: name}
}

// sections are the tree's sections: the pinned notes and the folders.
func (d *demo) sections() []frostui.SourceSection[string] {
	pinned := []string{}
	for _, n := range d.notes {
		if n.pinned {
			pinned = append(pinned, n.id)
		}
	}
	folders := make([]string, len(d.folders))
	for i, f := range d.folders {
		folders[i] = folderPrefix + f.name
	}
	return []frostui.SourceSection[string]{
		{ID: "pinned", Title: "Pinned", Items: pinned,
			Tooltip: "Notes pinned from a note's menu or with Pin Note"},
		{ID: "vault", Title: "Vault", Items: folders},
	}
}

// setUpCommands fills the one table behind the keys, the menu, the
// palette and the shortcuts dialog.
func (d *demo) setUpCommands() {
	hasNote := func() (bool, string) { return d.current != nil, "No note is open" }
	d.table = frostui.NewCommandTable(
		frostui.Command{ID: "new", Title: "New Note", Group: "Notes", Icon: "document-new",
			Bindings: []frostui.KeyBinding{{Mods: ui.Cmd, Key: ui.KeyN, Scope: frostui.Everywhere}},
			Run: func() {
				n := d.addNote("Untitled", "Projects", "")
				d.open(n)
			}},
		frostui.Command{ID: "rename", Title: "Rename Note", Group: "Notes", Icon: "document-edit", Enabled: hasNote,
			Run: func() { d.list.StartRename("vault", d.current.id) }},
		frostui.Command{ID: "pin", Title: "Pin Note", Group: "Notes", Enabled: hasNote,
			Checked: func() bool { return d.current != nil && d.current.pinned },
			Run: func() {
				d.current.pinned = !d.current.pinned
				d.changed()
			}},
		frostui.Command{ID: "switcher", Title: "Quick Switcher", Group: "Go to", Icon: "system-search",
			Bindings: []frostui.KeyBinding{{Mods: ui.Cmd, Key: ui.KeyO, Scope: frostui.Everywhere}},
			Run:      func() { d.palette.ShowSource("notes") }},
		frostui.Command{ID: "commands", Title: "Commands", Group: "Go to", Unlisted: true,
			Bindings: []frostui.KeyBinding{{Mods: ui.Cmd, Key: ui.KeyP, Scope: frostui.Everywhere}},
			Run:      func() { d.palette.ShowSource(frostui.PaletteCommands) }},
		frostui.Command{ID: "open-example-link", Title: "Open Example Link", Group: "App",
			Enabled: func() (bool, string) { return !d.linkPending, "A link is still opening" },
			Run:     func() { d.openLink("https://example.org") }},
		frostui.Command{ID: "settings", Title: "Settings", Group: "App", Icon: "preferences-system",
			Bindings: []frostui.KeyBinding{{Mods: ui.Cmd, Key: ui.KeyComma, Scope: frostui.Everywhere}},
			Run:      func() { d.settings.Show("") }},
		frostui.Command{ID: "shortcuts", Title: "Keyboard Shortcuts", Group: "App",
			Bindings: []frostui.KeyBinding{{Key: ui.KeyF1, Scope: frostui.Everywhere}},
			Run:      func() { d.info.Show("Keyboard shortcuts", frostui.ShortcutsBody(d.table.Shortcuts())) }},
	)
	d.table.Editing = func() bool { return d.editor.FocusWithin() }
}

// openLink opens raw on a worker and keeps its status on the UI thread.
func (d *demo) openLink(raw string) {
	if d.linkPending {
		return
	}
	d.linkPending = true
	d.linkStatus = "Opening " + raw + "…"
	d.changed()
	opener, post := d.opener, d.post
	go func() {
		err := opener.OpenURL(raw)
		post(func() {
			defer d.changed()
			d.linkPending = false
			if err != nil {
				d.linkStatus = fmt.Sprintf("Could not open %s: %v", raw, err)
				return
			}
			d.linkStatus = "Sent " + raw + " to the system handler"
		})
	}()
}

// noteSource finds notes by title on a worker, and posts them back.
func (d *demo) noteSource() frostui.PaletteSource {
	type found struct{ id, title, folder string }
	return frostui.PaletteSource{ID: "notes", Title: "Vault", Placeholder: "Find a note", Limit: 5, Query: func(q *frostui.PaletteQuery) {
		all := make([]found, len(d.notes))
		for i, n := range d.notes {
			all[i] = found{n.id, n.title, n.folder}
		}
		go func() {
			hits := frostui.Rank(all, q.Text, 50, func(f found) string { return f.title })
			items := make([]frostui.PaletteItem, len(hits))
			for i, h := range hits {
				items[i] = frostui.PaletteItem{ID: h.id, Title: h.title, Detail: h.folder, Icon: "text-x-generic", Run: func() {
					if n := d.note(h.id); n != nil {
						d.open(n)
					}
				}}
			}
			d.post(func() { q.Reply(items) })
		}()
	}}
}

// settingsPages are the settings dialog's sections.
func (d *demo) settingsPages() []frostui.SettingsPage {
	return []frostui.SettingsPage{
		{ID: "editor", Title: "Editor", Icon: "accessories-text-editor", Groups: []frostui.SettingsGroup{{
			Title: "Writing", Settings: []frostui.Setting{
				{Title: "Spell check", Subtitle: "Underline words it does not know", Switch: d.spellcheck},
				{Title: "Font size", Keywords: "text", Number: d.fontSize, Min: 8, Max: 32, Step: 1},
				{Title: "Author", Text: d.author, Placeholder: "Your name"},
			},
		}}},
		{ID: "appearance", Title: "Appearance", Icon: "preferences-desktop-theme", Groups: []frostui.SettingsGroup{{
			Settings: []frostui.Setting{{Title: "Theme", Keywords: "dark light", Choice: d.theme, Options: []string{"System", "Light", "Dark"}}},
		}}},
		{ID: "sync", Title: "Sync", Icon: "emblem-synchronizing", Keywords: "hub", Groups: []frostui.SettingsGroup{{
			Title: "Hub", Settings: []frostui.Setting{{Title: "Sync in the background", Switch: d.sync}},
			Values: []frostui.KeyValue{{Key: "Host", Value: "hub.example.org"}, {Key: "Device", Value: "laptop"}},
		}}},
	}
}

// view is the window: a bar, the tree and the open note. It runs once.
func (d *demo) view() {
	frostui.Adapt()
	c := ui.Current()
	chrome := func() s.Color { return frostui.Chrome(c.Theme()) }
	d.table.BindKeys(frostui.PaletteBindings(), d.palette.Show)
	d.table.Bind()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background)).Children(func() {
		d.bar(chrome)
		ui.Box().Style(s.Height(1), s.Background(s.Palette.Border))
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Width(260), s.Align(s.Stretch), s.Background(chrome)).Children(func() {
				d.list.View(func() []frostui.SourceSection[string] {
					d.version()
					return d.sections()
				}).Style(s.Grow(1), s.Padding(frostui.SpaceS))
			})
			ui.Box().Style(s.Width(1), s.Background(s.Palette.Border))
			d.page()
		})
		ui.Show(func() bool { d.version(); return d.linkStatus != "" }, func() {
			frostui.Body(func() string { d.version(); return d.linkStatus }).Style(s.Padding(frostui.SpaceS, frostui.SpaceL))
		})
	})
	d.info.View()
	d.settings.Dialog("Settings", d.settingsPages())
	d.palette.View(func() []frostui.Command { d.version(); return d.table.Commands() })
}

// bar is the top bar: the palette's button and the main menu, built from
// the table.
func (d *demo) bar(chrome func() s.Color) {
	ui.Row().Style(s.Height(frostui.TopBarHeight), s.Padding(0, frostui.SpaceL), s.Gap(frostui.SpaceM), s.Align(s.Center), s.Background(chrome)).Children(func() {
		ui.Text("Source list").Style(s.FontWeight(s.Bold))
		ui.Spacer()
		frostui.LabeledButton("system-search", "Search or run a command", false).OnClick(d.palette.Show)
		ui.Spacer()
		ui.MenuButton("", func(m *ui.Menu) {
			d.table.Menu("new", "", "switcher", "open-example-link", "settings", "shortcuts")(m)
			m.Submenu("Note", d.table.Menu("rename", "pin"))
		}).Label("Main menu").Tooltip("Main menu").Children(func() { frostui.Icon("open-menu") })
	})
}

// page draws the open note: an editor that keeps Ctrl K for itself. It is
// made anew when the state changes; the editor keeps its focus and caret,
// as MyGo carries them to the element of the same key.
func (d *demo) page() {
	ui.Column().Style(s.Grow(1), s.Padding(frostui.SpaceXL), s.Gap(frostui.SpaceM), s.Align(s.Stretch)).Children(func() {
		ui.Dynamic(func() {
			d.version()
			if d.current == nil {
				frostui.Empty("text-x-generic", "No note is open", "Choose one on the left, or press Ctrl O.")
				return
			}
			n := d.current
			frostui.Title(n.title)
			frostui.Muted(n.folder + " · Ctrl K here inserts a link; Ctrl+Shift+P opens the palette")
			ui.TextArea(n.body).OnTextKey(func(k ui.TextKey) bool {
				if k.Mods == ui.Cmd && k.Key == ui.KeyK {
					k.SetText(k.Text() + "[link](https://example.org)")
					return true
				}
				return false
			}).Key(n.id).Label("Note").Style(s.Grow(1)).Ref(&d.editor)

			frostui.Caption(func() string { return fmt.Sprintf("%d words", len(strings.Fields(n.body.Get()))) })
		})
	})
}
