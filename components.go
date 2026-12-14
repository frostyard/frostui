package frostui

import (
	"hash/fnv"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is a panel: a column with padding and a hairline border, on the
// panel color. Chain Children to fill it.
func Card() ui.Element {
	return ui.Column().Style(s.Padding(18), s.Gap(SpaceM), s.Radius(RadiusCard), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Align(s.Stretch), panelFace())
}

// CardHeader is a card's title row: a heading, an optional subtitle under
// it, and trailing controls at the end.
func CardHeader(title, subtitle string, trailing func()) {
	ui.Row().Style(s.Gap(SpaceM), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			Heading(title)
			if subtitle != "" {
				Muted(subtitle)
			}
		})
		if trailing != nil {
			trailing()
		}
	})
}

// PageHeader is the top of a page: its title, a subtitle that says the
// page's state in one line, and the page's main actions at the end.
func PageHeader(title, subtitle string, actions func()) {
	ui.Row().Style(s.Gap(SpaceM), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			Title(title).Role(ui.RoleHeading)
			if subtitle != "" {
				Muted(subtitle).Style(textSize(13.5))
			}
		})
		if actions != nil {
			ui.Row().Style(s.Gap(SpaceS), s.Align(s.Center)).Children(actions)
		}
	})
}

// Pill is a small tag in a tone: a 1px outline in the tone's line around
// its text in capitals, in the tone's color (the tag text for Neutral).
func Pill(text string, tone Tone) ui.Element {
	return outlinedPill(text, themed(func(t *ui.Theme) s.Color { return pillColor(t, tone) }),
		themed(func(t *ui.Theme) s.Color { return ToneLine(t, tone) }), nil)
}

// IconPill is a pill that starts with an icon.
func IconPill(icon, text string, tone Tone) ui.Element {
	color := themed(func(t *ui.Theme) s.Color { return pillColor(t, tone) })
	return outlinedPill(text, color, themed(func(t *ui.Theme) s.Color { return ToneLine(t, tone) }), func() {
		Icon(icon).Style(s.TextColor(color), textSize(11))
	})
}

// ColorPill is a pill in a color of the app's own rather than a tone, as
// one color per kind of thing. Under SoftSelection the accent of the
// page's theme is a tint: pass a color of the page's own theme.
func ColorPill(text string, color s.Color) ui.Element {
	return outlinedPill(text, func() s.Color { return color }, func() s.Color { return color.Alpha(0.4) }, nil)
}

// DotPill is a pill that starts with a dot in its color, as a state that
// waits for the user: "Update".
func DotPill(text string, color s.Color) ui.Element {
	return outlinedPill(text, func() s.Color { return color }, func() s.Color { return color.Alpha(0.4) }, func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(color))
	})
}

// SquareAvatar is a square with the initials of name on a color the name
// picks, the same color for the same name every time: an app or a package
// without an icon of its own. size is the square's side.
func SquareAvatar(name string, size float32) ui.Element {
	c := ui.Current()
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(name)))
	hue := float32(h.Sum32() % 360)
	bg := func() s.Color {
		if c.Theme().Dark {
			return s.Oklch(0.36, 0.07, hue)
		}
		return s.Oklch(0.92, 0.05, hue)
	}
	fg := func() s.Color {
		if c.Theme().Dark {
			return s.Oklch(0.88, 0.09, hue)
		}
		return s.Oklch(0.42, 0.12, hue)
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(min(4, size/4)), s.Background(bg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		ui.Text(Initials(name)).Style(s.FontSize(size*0.36), s.FontWeight(s.Bold), s.TextColor(fg), s.SingleLine(true))
	})
}

// Initials are the first letters of name's first two words, upper case:
// "Mission Center" is "MC", "fzf" is "F", and a name without a letter or
// digit is "?".
func Initials(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var initials []rune
	for _, w := range words {
		if len(initials) == 2 {
			break
		}
		r, _ := utf8.DecodeRuneInString(w)
		initials = append(initials, unicode.ToUpper(r))
	}
	if len(initials) == 0 {
		return "?"
	}
	return string(initials)
}

// Tab is one tab of PillTabs.
type Tab struct {
	Title, Icon string
}

// PillTabs draws tabs as a row of pills, each an icon and a title, the
// chosen one filled with the surface color. selected is the chosen index;
// a click, the arrows, Home and End write it. It returns the tab list.
func PillTabs(selected *ui.Signal[int], tabs []Tab) ui.Element {
	parts := ui.TabsBase(selected)
	return parts.List.Style(s.Direction(s.Horizontal), s.Gap(SpaceXS)).Children(func() {
		for _, tab := range tabs {
			parts.Tab().Label(tab.Title).Style(s.Direction(s.Horizontal), s.Gap(6), s.Padding(6, 12), s.Radius(RadiusChip),
				s.Align(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Checked(s.Background(s.Palette.Surface))).Children(func() {
				Icon(tab.Icon)
				ui.Text(tab.Title).Style(textSize(13.5), s.SingleLine(true))
			})
		}
	})
}

// SoftSelection is t with the accent of chosen rows softened to a tint of
// it on a card, and the text on them left as it is, so the pills on a
// chosen row of a table still show. Draw the table under it with
// ui.Themed, and take the cells' colors from t. The chosen row of an
// unfocused List or Table is gray by default; the list's KeepAccent keeps
// the soft tint.
func SoftSelection(t *ui.Theme) *ui.Theme {
	tt := *t
	tint := Panel(t).Mix(t.Accent, 0.2)
	if !t.Dark {
		tint = Panel(t).Mix(t.Accent, 0.14)
	}
	if k, ok := frostyardColors(t); ok {
		tint = k.SelectedFill.Over(k.Panel)
	}
	tt.Accent, tt.InactiveAccent, tt.AccentText = tint, tint, t.Text
	return &tt
}

// IconTile is an icon on a square, as rows and cards lead with. size is
// the square's side.
func IconTile(icon string, tone Tone, size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(min(4, size/4)),
		s.Background(themed(func(t *ui.Theme) s.Color { return ToneFill(t, tone) })),
		s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		Icon(icon).Style(s.TextColor(themed(func(t *ui.Theme) s.Color { return ToneColor(t, tone) })), s.FontSize(size*0.5))
	})
}

// IconButton is a flat button showing only an icon. Callers must pass a
// nonempty label for the accessible name and tooltip. An empty label is
// passed through unchanged, without validation or a fallback.
// It is a ghost: a hairline and no face until the pointer is over it.
func IconButton(icon, label string) ui.Element {
	return ui.Button("").Style(ghostStyle()).Label(label).Tooltip(label).Children(func() {
		Icon(icon)
	})
}

// QuietIconButton is an icon-only button with no resting face or border.
// As with [IconButton], callers must pass a nonempty label for the
// accessible name and tooltip. An empty label is passed through unchanged,
// without validation or a fallback. Hover and press show the theme's
// surface faces; MyGo keeps focus, activation and disabled behavior.
func QuietIconButton(icon, label string) ui.Element {
	return ui.Button("").Style(s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed))).Label(label).Tooltip(label).Children(func() {
		Icon(icon)
	})
}

// PrimaryButton is the main action as a button with a text label: MyGo's
// PrimaryButton, in the accent. Its label is what ui.Text takes. Disabled,
// AutoFocus, Tooltip and OnClick chain on it as on MyGo's.
func PrimaryButton[V ui.StringValue](label V) ui.Element {
	return ui.PrimaryButton(label)
}

// PrimaryIconButton is an icon-only button in the accent, as
// PrimaryButton. As with [IconButton], callers must pass a nonempty label
// for the accessible name and tooltip. An empty label is passed through
// unchanged, without validation or a fallback.
func PrimaryIconButton(icon, label string) ui.Element {
	return ui.PrimaryButton("").Label(label).Tooltip(label).Children(func() {
		Icon(icon)
	})
}

// LabeledButton is a button with an icon before its label. primary makes
// it the primary button, as PrimaryButton; otherwise it is a ghost, as
// IconButton.
func LabeledButton(icon, label string, primary bool) ui.Element {
	var b ui.Element
	if primary {
		b = ui.PrimaryButton("")
	} else {
		b = ui.Button("").Style(ghostStyle())
	}
	return b.Label(label).Children(func() {
		Icon(icon)
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// Banner is a full-width notice in a tone, with an optional action and a
// close button. onAction runs on a click of the action, which action
// names ("" draws none); onClose on a click of the close button, which
// only a non-nil onClose draws, named "Dismiss".
func Banner(tone Tone, icon, text, action string, onAction, onClose func()) ui.Element {
	closeLabel := ""
	if onClose != nil {
		closeLabel = "Dismiss"
	}
	return BannerClose(tone, icon, text, action, closeLabel, onAction, onClose)
}

// BannerClose is Banner with its close button named closeLabel, for
// assistive technology and its tooltip; "" or a nil onClose draws no close
// button.
func BannerClose(tone Tone, icon, text, action, closeLabel string, onAction, onClose func()) ui.Element {
	color := themed(func(t *ui.Theme) s.Color { return ToneColor(t, tone) })
	return ui.Row().Style(s.Gap(SpaceM), s.Padding(SpaceM, SpaceL), s.Radius(RadiusChip),
		s.Background(themed(func(t *ui.Theme) s.Color { return ToneFill(t, tone) })), s.BorderWidth(1),
		s.BorderColor(themed(func(t *ui.Theme) s.Color { return ToneLine(t, tone) })), s.Align(s.Center)).Role(ui.RoleAlert).
		Children(func() {
			Icon(icon).Style(s.TextColor(color))
			ui.Text(text).Style(textSize(13), s.Grow(1))
			if action != "" {
				ui.Button(action).Style(ghostStyle()).OnClick(func() {
					if onAction != nil {
						onAction()
					}
				})
			}
			if closeLabel != "" && onClose != nil {
				IconButton("window-close", closeLabel).OnClick(onClose)
			}
		})
}

// Empty is the placeholder of a list with nothing in it.
func Empty(icon, title, body string) ui.Element {
	return ui.Column().Style(s.Padding(SpaceXL), s.Gap(SpaceS), s.Align(s.Center)).Children(func() {
		Icon(icon).Style(s.FontSize(28), s.TextColor(s.Palette.TextMuted))
		Strong(title)
		if body != "" {
			Muted(body).Style(s.Wrap(true))
		}
	})
}

// Loading is a spinner with a line saying what loads.
func Loading(text string) ui.Element {
	return ui.Row().Style(s.Gap(SpaceS), s.Padding(SpaceM, 0), s.Align(s.Center)).Children(func() {
		ui.Spinner().Label(text)
		Muted(text)
	})
}

// Problem is an inline error line in a card.
func Problem(text string) ui.Element {
	return ui.Row().Style(s.Gap(SpaceS), s.Align(s.Start)).Children(func() {
		Icon("dialog-warning").Style(s.TextColor(s.Palette.Danger))
		ui.Text(text).Style(textSize(12.5), s.TextColor(s.Palette.Danger), s.Grow(1)).Selectable()
	})
}

// KeyValue is one line of a KeyValues list.
type KeyValue struct {
	Key, Value string
	// Mono shows the value in the monospace font.
	Mono bool
}

// KeyValuesStyle fits a KeyValues list to its place; its zero value is
// the list of a dialog. A narrow side panel takes a narrower names column
// and smaller values, as an inspector beside a table: KeyWidth 72, Gap 10,
// FontSize 12.5.
type KeyValuesStyle struct {
	// KeyWidth is the width of the names' column: 120 when zero.
	KeyWidth float32
	// Gap is the space between the lines: 6 when zero.
	Gap float32
	// FontSize is the size of the values: 13 when zero. A monospaced value
	// is half a point smaller. Like every kit size, it is given at the
	// platform's usual text size and follows the desktop's (TextSize).
	FontSize float32
}

// KeyValues is a two-column list of names and values. An optional style
// sets its metrics.
func KeyValues(rows []KeyValue, style ...KeyValuesStyle) ui.Element {
	st := KeyValuesStyle{KeyWidth: 120, Gap: 6, FontSize: 13}
	if len(style) > 0 {
		if o := style[0]; o.KeyWidth > 0 {
			st.KeyWidth = o.KeyWidth
		}
		if o := style[0]; o.Gap > 0 {
			st.Gap = o.Gap
		}
		if o := style[0]; o.FontSize > 0 {
			st.FontSize = o.FontSize
		}
	}
	return ui.Column().Style(s.Gap(st.Gap), s.Align(s.Stretch)).Children(func() {
		for _, kv := range rows {
			ui.Row().Style(s.Gap(SpaceM), s.Align(s.Start)).Children(func() {
				Muted(kv.Key).Style(s.Width(st.KeyWidth), s.NoShrink(true))
				if kv.Mono {
					ui.Text(kv.Value).Style(s.Font("monospace"), textSize(st.FontSize-0.5), s.Grow(1), s.MinWidth(0)).Selectable()
				} else {
					ui.Text(kv.Value).Style(textSize(st.FontSize), s.Grow(1), s.MinWidth(0)).Selectable()
				}
			})
		}
	})
}

// Figure is one figure of a Figures strip.
type Figure struct {
	Label, Value, Note string
	// Tone colors the note.
	Tone Tone
	// OnClick makes the figure a button, as one that opens its page.
	OnClick func()
}

// Figures is one strip of figures side by side, divided by hairlines.
func Figures(figs []Figure) ui.Element {
	c := ui.Current()
	return ui.Row().Style(s.Padding(14, 0), s.Radius(RadiusCard), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Stretch), panelFace()).Children(func() {
		for i, f := range figs {
			if i > 0 {
				ui.Box().Style(s.Width(1), s.Background(s.Palette.Border))
			}
			box := ui.Column().Style(s.Grow(1), s.Basis(0), s.Padding(4, 20), s.Gap(4))
			if f.OnClick != nil {
				box.Role(ui.RoleButton).Focusable().Style(s.Cursor(s.CursorPointer)).Label(f.Label + ": " + f.Value).OnClick(f.OnClick)
			}
			box.Children(func() {
				Muted(f.Label)
				ui.Text(f.Value).Style(textSize(23), s.FontWeight(s.Bold),
					s.LetterSpacing(func() float32 { return -0.05 * scaleText(c.Theme(), 23) }), s.SingleLine(true))
				if f.Note != "" {
					ui.Text(f.Note).Style(textSize(12), s.TextColor(themed(func(t *ui.Theme) s.Color { return ToneColor(t, f.Tone) })), s.SingleLine(true))
				}
			})
		}
	})
}

// Section is a labelled group inside a page: an icon, a title and a muted
// note on one line (SectionHeader), then fn's content.
func Section(icon, title, note string, fn func()) {
	ui.Column().Style(s.Gap(SpaceS), s.Align(s.Stretch)).Children(func() {
		SectionHeader(SectionHead{Icon: icon, Title: title, Note: note})
		fn()
	})
}

// SectionHead is what heads a group of a page.
type SectionHead struct {
	Icon, Title string
	// Note follows the title, muted, on one line.
	Note string
	// Aside is a caption at the end of the line: counts, a status.
	Aside string
	// Quiet sets the title in the muted color too, for a group whose items
	// carry the weight.
	Quiet bool
}

// SectionHeader is the line that heads a group of a page: an icon, a bold
// title, a note after it and an aside at the end. Section draws one over
// its content; a page that lays its group out itself draws it alone.
func SectionHeader(h SectionHead) ui.Element {
	return ui.Row().Style(s.Gap(SpaceS), s.Align(s.Center)).Children(func() {
		if h.Icon != "" {
			Icon(h.Icon).Style(s.TextColor(s.Palette.TextMuted))
		}
		title := ui.Text(h.Title).Style(textSize(13.5), s.FontWeight(s.Bold))
		if h.Quiet {
			title.Style(s.TextColor(s.Palette.TextMuted))
		}
		switch {
		case h.Note != "":
			Muted(h.Note).Style(s.Grow(1), s.SingleLine(true))
		case h.Aside != "":
			ui.Spacer()
		}
		if h.Aside != "" {
			Caption(h.Aside).Style(s.SingleLine(true))
		}
	})
}

// RowDivider is the hairline between rows of a card.
func RowDivider() ui.Element {
	return ui.Box().Style(s.Height(1), s.Background(s.Palette.Border))
}

// Kbd draws a keyboard key, as in "Ctrl K".
func Kbd(key string) ui.Element {
	return ui.Box().Style(s.Padding(1, 6), s.Radius(RadiusChip), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background)).Children(func() {
		ui.Text(key).Style(textSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

// Shortcut draws a key combination, as "Ctrl" "K".
func Shortcut(keys ...string) ui.Element {
	return ui.Row().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
		for _, k := range keys {
			Kbd(k)
		}
	})
}
