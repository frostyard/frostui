package frostui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingRow is a setting's line: its title, an optional line under it,
// and the control at its end, as SwitchRow lays them out.
func settingRow(title, subtitle string, control func()) {
	ui.Row().Style(style.Gap(SpaceM), style.Align(style.Center)).Children(func() {
		if subtitle == "" {
			Body(title).Style(style.Grow(1), style.MinWidth(0), style.Wrap(true))
		} else {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				Strong(title).Style(style.Wrap(true))
				Muted(subtitle).Style(style.Wrap(true))
			})
		}
		control()
	})
}

// SelectRow is a setting with a drop-down of options at its end, labelled
// with the title, laid out as SwitchRow. It returns the drop-down, for
// Disabled, Tooltip and OnChange.
func SelectRow(title, subtitle string, selected *ui.Signal[string], options []string) ui.Element {
	var e ui.Element
	settingRow(title, subtitle, func() { e = ui.Select(selected, options).Label(title).Style(style.Width(200), style.NoShrink(true)) })
	return e
}

// TextRow is a setting with a text field at its end, labelled with the
// title, laid out as SwitchRow. It returns the field, for Placeholder,
// Disabled and OnChange.
func TextRow(title, subtitle string, value *ui.Signal[string]) *ui.TextInputElement {
	var e *ui.TextInputElement
	settingRow(title, subtitle, func() {
		e = ui.TextInput(value)
		e.Label(title).Style(style.Width(240), style.NoShrink(true))
	})
	return e
}

// NumberRow is a setting with a number field from lo to hi at its end,
// labelled with the title, laid out as SwitchRow. It returns the field,
// for Disabled and OnChange.
func NumberRow(title, subtitle string, value *ui.Signal[float64], lo, hi, step float64) ui.Element {
	var e ui.Element
	settingRow(title, subtitle, func() {
		e = ui.NumberInput(value, lo, hi, step).Label(title).Style(style.Width(120), style.NoShrink(true))
	})
	return e
}

// Setting is one row of a settings page: a title, an optional line under
// it, and one control at its end, which the first field set of Switch,
// Choice, Text, Number and Control says. With none it shows Value.
type Setting struct {
	// Title names the setting; Subtitle explains it under the title.
	Title, Subtitle string
	// Keywords are matched by the search with the title and the
	// subtitle, but not shown: other words for the setting.
	Keywords string
	// Switch draws a switch of the value.
	Switch *ui.Signal[bool]
	// Choice draws a drop-down of Options.
	Choice  *ui.Signal[string]
	Options []string
	// Text draws a text field, with Placeholder when it is empty.
	Text        *ui.Signal[string]
	Placeholder string
	// Number draws a number field from Min to Max, in Step's steps.
	Number         *ui.Signal[float64]
	Min, Max, Step float64
	// Control draws a control of the app's, as a button.
	Control func()
	// Value is a read-only value, as a version or a key.
	Value string
	// Disabled grays out the control.
	Disabled bool
	// OnChange runs as the user changes the control's value; for a text
	// or number field, as they type.
	OnChange func()
}

// SettingsGroup is a titled card of settings on a page.
type SettingsGroup struct {
	// Title heads the group; Note explains it under the title.
	Title, Note string
	// Settings are the card's rows.
	Settings []Setting
	// Values are read-only lines under the card, drawn with KeyValues.
	Values []KeyValue
}

// SettingsPage is one section of a settings layout: an entry of the list
// at the left, and what shows at the right as it is chosen.
type SettingsPage struct {
	// ID identifies the page, for Settings.Select.
	ID string
	// Title names the page, in the list and over its content; Icon is a
	// freedesktop icon name.
	Title, Icon string
	// Keywords are matched by the search: a match on them or the title
	// shows the whole page.
	Keywords string
	// Groups are the page's cards of settings.
	Groups []SettingsGroup
	// Body, when set, draws what is not a row after the groups, as a
	// list of accounts. The search does not read it.
	Body func()
}

// Settings is a settings layout: a list of sections at the left and the
// chosen section's rows at the right, for a settings window (View) or a
// dialog (Dialog). Its zero value is ready; keep one in the app's state.
// It belongs to the UI thread and to one window.
type Settings struct {
	// Search shows a field over the list, which finds settings on every
	// page (Query). Set it before View.
	Search bool

	selected, query *ui.Signal[string]
	open            *ui.Signal[bool]
}

// init makes the layout's signals on first use.
func (s *Settings) init() {
	if s.open == nil {
		s.selected = ui.NewSignal("")
		s.query = ui.NewSignal("")
		s.open = ui.NewSignal(false)
	}
}

// Selected returns the ID of the page shown; a binding reading it
// follows it. Empty or unknown, View shows the first page, and makes it
// the one selected.
func (s *Settings) Selected() string {
	s.init()
	return s.selected.Get()
}

// Select shows the page with the ID.
func (s *Settings) Select(id string) {
	s.init()
	s.selected.Set(id)
}

// Query returns the search field's text; a binding reading it follows
// it.
func (s *Settings) Query() string {
	s.init()
	return s.query.Get()
}

// SetQuery puts text in the search field, which finds the settings that
// match it on every page.
func (s *Settings) SetQuery(text string) {
	s.init()
	s.query.Set(text)
}

// Show opens the dialog on the page with the ID, or as it was for "".
func (s *Settings) Show(id string) {
	s.init()
	s.query.Set("")
	if id != "" {
		s.selected.Set(id)
	}
	s.open.Set(true)
}

// Hide closes the dialog.
func (s *Settings) Hide() {
	s.init()
	s.open.Set(false)
}

// Showing reports whether Dialog shows; a binding reading it follows it.
func (s *Settings) Showing() bool {
	s.init()
	return s.open.Get()
}

// matchesSetting reports whether every word of query is in one of texts,
// ignoring case. Words, rather than Match's scattered letters: the
// subtitles are sentences, in which nearly any letters come in order.
func matchesSetting(query string, texts ...string) bool {
	all := strings.ToLower(strings.Join(texts, " "))
	for _, w := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(all, w) {
			return false
		}
	}
	return true
}

// rowKey identifies a group or a setting of a page whatever else shows:
// by titles, and by which of the same title it is. MyGo keeps a field's
// focus and caret by key, so a row's key must not move with the query.
type rowKey struct {
	page, group string
	groupNth    int
	title       string
	nth         int
}

// keyedSetting is a setting with its key.
type keyedSetting struct {
	Setting
	key rowKey
}

// keyedGroup is a group with its key and its settings' keys.
type keyedGroup struct {
	title, note string
	key         rowKey
	settings    []keyedSetting
	values      []KeyValue
}

// keyed gives the page's groups and settings their keys.
func (p SettingsPage) keyed() []keyedGroup {
	groups := make([]keyedGroup, len(p.Groups))
	seenGroups := map[string]int{}
	for i, g := range p.Groups {
		key := rowKey{page: p.ID, group: g.Title, groupNth: seenGroups[g.Title]}
		seenGroups[g.Title]++
		settings := make([]keyedSetting, len(g.Settings))
		seen := map[string]int{}
		for j, st := range g.Settings {
			k := key
			k.title, k.nth = st.Title, seen[st.Title]+1
			seen[st.Title]++
			settings[j] = keyedSetting{st, k}
		}
		groups[i] = keyedGroup{title: g.Title, note: g.Note, key: key, settings: settings, values: g.Values}
	}
	return groups
}

// found is what the search shows of a page: all of it when the page's
// title or keywords match, else its groups holding settings that match.
func (p SettingsPage) found(query string) (whole bool, groups []keyedGroup) {
	if matchesSetting(query, p.Title, p.Keywords) {
		return true, p.keyed()
	}
	for _, g := range p.keyed() {
		if matchesSetting(query, g.title, g.note) {
			groups = append(groups, g)
			continue
		}
		hit := keyedGroup{title: g.title, note: g.note, key: g.key}
		for _, st := range g.settings {
			if matchesSetting(query, st.Title, st.Subtitle, st.Keywords, st.Value) {
				hit.settings = append(hit.settings, st)
			}
		}
		for _, kv := range g.values {
			if matchesSetting(query, kv.Key, kv.Value) {
				hit.values = append(hit.values, kv)
			}
		}
		if len(hit.settings) > 0 || len(hit.values) > 0 {
			groups = append(groups, hit)
		}
	}
	return false, groups
}

// pageOf returns the page with the ID, else the first, nil without
// pages.
func pageOf(pages []SettingsPage, id string) *SettingsPage {
	for i := range pages {
		if pages[i].ID == id {
			return &pages[i]
		}
	}
	if len(pages) == 0 {
		return nil
	}
	return &pages[0]
}

// View draws the layout, filling its parent, and returns its row: call
// it once, with the pages, which it reads as it is made. What changes
// on a page is its settings' signals, and what a page's Body or a
// Setting's Control draws.
func (s *Settings) View(pages []SettingsPage) ui.Element {
	s.init()
	c := ui.Current()
	// An unknown page shows the first: select it, for the list.
	ui.Watch(s.selected.Get, func(id, _ string) {
		if p := pageOf(pages, id); p != nil && p.ID != id {
			s.selected.Set(p.ID)
		}
	})
	chrome := themeColor(func(k ThemeColors) style.Color { return k.Chrome })
	return ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Width(208), style.NoShrink(true), style.Align(style.Stretch), style.Background(chrome)).Children(func() {
			if s.Search {
				ui.Box().Style(style.Padding(SpaceS, SpaceS, 0, SpaceS)).Children(func() {
					ui.SearchField(s.query).Placeholder("Search settings").Label("Search settings")
				})
			}
			ui.Themed(func() *ui.Theme { return railTheme(c.Theme()) }).Style(style.Grow(1), style.Align(style.Stretch), style.Background(style.Transparent)).Children(func() {
				ui.Sidebar(s.selected, func() {
					for _, p := range pages {
						railItem(p.ID, p.Icon, p.Title)
					}
				}).OnChange(func() {
					// Choosing a page ends the search.
					s.query.Set("")
				}).Style(style.Grow(1), style.Padding(SpaceS, SpaceS), style.Background(chrome)).Label("Settings sections")
			})
		})
		ui.Box().Style(style.Width(1), style.Background(style.Palette.Border))
		// Made anew for what it shows, so a new page starts at its top.
		ui.DynamicOn(func() string {
			if strings.TrimSpace(s.query.Get()) != "" {
				return "\x00search"
			}
			if p := pageOf(pages, s.selected.Get()); p != nil {
				return p.ID
			}
			return ""
		}, func(key string) {
			ui.ScrollView().Style(style.Grow(1), style.Padding(SpaceXL, 28), style.Gap(18)).Children(func() {
				ui.Column().Style(style.Gap(18), style.Align(style.Stretch)).Children(func() {
					if key == "\x00search" {
						s.results(pages)
						return
					}
					if page := pageOf(pages, key); page != nil {
						Title(page.Title).Role(ui.RoleHeading).Level(1)
						s.groups(page.keyed())
						if page.Body != nil {
							page.Body()
						}
					}
				})
			})
		})
	})
}

// results draws what the search for the query found, page by page. It
// follows the query and keeps the rows that stay found by their keys, so
// a field keeps its focus and its caret as the query changes.
func (s *Settings) results(pages []SettingsPage) {
	shown := func() []int {
		q := s.query.Get()
		var found []int
		for i, p := range pages {
			if whole, groups := p.found(q); whole || len(groups) > 0 {
				found = append(found, i)
			}
		}
		return found
	}
	ui.For(shown, func(i int) int { return i }, func(i int) {
		p := pages[i]
		ui.Column().Style(style.Gap(18), style.Align(style.Stretch)).Children(func() {
			Title(p.Title).Role(ui.RoleHeading).Level(1)
			groups := func() []keyedGroup {
				_, groups := p.found(s.query.Get())
				return groups
			}
			ui.For(func() []rowKey {
				var keys []rowKey
				for _, g := range groups() {
					keys = append(keys, g.key)
				}
				return keys
			}, func(k rowKey) rowKey { return k }, func(k rowKey) {
				// The group as found now, with its settings and values.
				found := func() keyedGroup {
					for _, g := range groups() {
						if g.key == k {
							return g
						}
					}
					return keyedGroup{}
				}
				foundGroup(found)
			})
			if p.Body != nil {
				ui.Show(func() bool {
					whole, _ := p.found(s.query.Get())
					return whole
				}, func() { p.Body() })
			}
		})
	})
	ui.Show(func() bool { return len(shown()) == 0 }, func() {
		Empty("edit-find", "No setting matches", "")
	})
}

// foundGroup draws a group the search found, as groups does, following
// found as the query changes: the settings that stay keep their rows.
func foundGroup(found func() keyedGroup) {
	g := ui.Untrack(found)
	ui.Column().Style(style.Gap(SpaceS), style.Align(style.Stretch)).Children(func() {
		if g.title != "" {
			Heading(g.title).Role(ui.RoleHeading).Level(2)
		}
		if g.note != "" {
			Muted(g.note).Style(style.Wrap(true))
		}
		keys := func() []rowKey {
			var keys []rowKey
			for _, st := range found().settings {
				keys = append(keys, st.key)
			}
			return keys
		}
		ui.Show(func() bool { return len(keys()) > 0 }, func() {
			Card().Children(func() {
				ui.For(keys, func(k rowKey) rowKey { return k }, func(k rowKey) {
					ui.Show(func() bool { ks := keys(); return len(ks) > 0 && ks[0] != k }, func() { RowDivider() })
					// The row is made while its setting is found.
					for _, st := range ui.Untrack(found).settings {
						if st.key == k {
							setting(st.Setting)
						}
					}
				})
			})
		})
		ui.Dynamic(func() {
			if values := found().values; len(values) > 0 {
				KeyValues(values)
			}
		})
	})
}

// groups draws a page's cards.
func (s *Settings) groups(groups []keyedGroup) {
	for _, g := range groups {
		ui.Column().Style(style.Gap(SpaceS), style.Align(style.Stretch)).Children(func() {
			if g.title != "" {
				Heading(g.title).Role(ui.RoleHeading).Level(2)
			}
			if g.note != "" {
				Muted(g.note).Style(style.Wrap(true))
			}
			if len(g.settings) > 0 {
				Card().Children(func() {
					for i, st := range g.settings {
						if i > 0 {
							RowDivider()
						}
						setting(st.Setting)
					}
				})
			}
			if len(g.values) > 0 {
				KeyValues(g.values)
			}
		})
	}
}

// setting draws one row.
func setting(st Setting) {
	var control ui.Element
	switch {
	case st.Switch != nil:
		control = SwitchRow(st.Title, st.Subtitle, st.Switch)
	case st.Choice != nil:
		control = SelectRow(st.Title, st.Subtitle, st.Choice, st.Options)
	case st.Text != nil:
		control = TextRow(st.Title, st.Subtitle, st.Text).Placeholder(st.Placeholder).Element
	case st.Number != nil:
		control = NumberRow(st.Title, st.Subtitle, st.Number, st.Min, st.Max, st.Step)
	case st.Control != nil:
		settingRow(st.Title, st.Subtitle, func() { st.Control() })
		return
	default:
		settingRow(st.Title, st.Subtitle, func() {
			ui.Text(st.Value).Style(textSize(13), style.TextColor(style.Palette.TextMuted)).Selectable()
		})
		return
	}
	if st.Disabled {
		control.Disabled(true)
	}
	if st.OnChange != nil {
		control.OnChange(st.OnChange)
	}
}

// Dialog draws the layout in a dialog while Showing, under a title and a
// close button: call it once, in the window's view.
func (s *Settings) Dialog(title string, pages []SettingsPage) {
	s.init()
	ui.Dialog(s.open, func(panel ui.Element) {
		// Its own width, past the 560 the dialog look caps a panel at:
		// in a narrower card a text row's field squeezes its title.
		panel.Style(style.Width(760), style.MaxWidth(style.Percent(100)), style.Height(540), style.Align(style.Stretch)).Label(title)
		ui.Row().Style(style.Align(style.Center), style.Padding(0, 0, SpaceM, 0)).Children(func() {
			ui.Text(title).Style(textSize(18), style.FontWeight(style.Bold), style.Grow(1))
			IconButton("window-close", "Close").OnClick(s.Hide)
		})
		RowDivider()
		ui.Column().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() { s.View(pages) })
	})
}
