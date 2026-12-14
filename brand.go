package frostui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The kit's components in the brand (ADR-0011, ADR-0022): cards on the
// panel color, the primary face in the accent as MyGo's PrimaryButton, the
// selected row on a tint, and outlined pills. Each helper takes its colors
// from ColorsOf of the window's theme as it is now, so a change of theme
// recolors what is already made, and a theme that is not Frostyard gets
// the colors ColorsOf derives for it. The helpers are style attributes,
// MyGo 1.0's way: a page adds them to an element's Style.

// themeColor is a color of the theme colors that follows the theme.
func themeColor(pick func(k ThemeColors) s.Color) func() s.Color {
	return themed(func(t *ui.Theme) s.Color { return pick(ColorsOf(t)) })
}

// panelFace is a card's face: the panel color.
func panelFace() s.Attr {
	return s.Background(themeColor(func(k ThemeColors) s.Color { return k.Panel }))
}

// railTheme is t for a rail's items. In Frostyard the chosen item is the
// selected row: the selected fill over the chrome, with the selected text,
// whether the rail has the focus or not. MyGo draws the chosen item on the
// accent while the sidebar has the focus and on SurfacePressed otherwise;
// the accent stays for the other items' icons, so the fill goes in
// SurfacePressed, which railItem also takes while it is chosen. Another
// theme keeps MyGo's own drawing, whose change of face shows the focus.
func railTheme(t *ui.Theme) *ui.Theme {
	k, ok := frostyardColors(t)
	if !ok {
		return t
	}
	r := *t
	r.SurfacePressed = k.SelectedFill.Over(k.Chrome)
	r.AccentText = k.SelectedText
	r.FocusRingOffset = -2
	return &r
}

// railChosen is a Frostyard rail's chosen item: the selected fill and text
// of railTheme with a 1px accent rule on its leading edge.
var railChosen = s.Of(s.Checked(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.AccentText),
	s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Accent)))

// railItem is a rail's item for id: square, with MyGo's own hover face,
// and, in Frostyard while it is chosen, railChosen. The sidebar it is in
// chooses it.
func railItem(id, icon, title string) ui.Element {
	c := ui.Current()
	return ui.SidebarItem(id, IconSVG(icon), title).Key(id).Style(s.Radius(0), s.Dynamic(func() s.Attr {
		if _, ok := frostyardColors(c.Theme()); ok {
			return railChosen
		}
		return s.Attr{}
	}))
}

// pillText is a pill's label: the text in capitals, monospace, bold and
// letter-spaced, named as written.
func pillText(text string, color func() s.Color) ui.Element {
	c := ui.Current()
	return ui.Text(strings.ToUpper(text)).Style(s.Font("monospace"), textSize(9), s.FontWeight(700),
		s.LetterSpacing(func() float32 { return scaleText(c.Theme(), 9) * 0.08 }),
		s.TextColor(color), s.SingleLine(true)).Label(text)
}

// outlinedPill is a pill: a 1px outline in line around lead, if any, and
// text in fg.
func outlinedPill(text string, fg, line func() s.Color, lead func()) ui.Element {
	return ui.Row().Style(s.Gap(5), s.Padding(3, 6), s.Radius(RadiusChip), s.BorderWidth(1), s.BorderColor(line), s.Align(s.Center)).Children(func() {
		if lead != nil {
			lead()
		}
		pillText(text, fg)
	})
}

// pillColor is the text color of a pill in tone: the tag text for Neutral.
func pillColor(t *ui.Theme, tone Tone) s.Color {
	if tone == Neutral {
		return ColorsOf(t).TagText
	}
	return ToneColor(t, tone)
}

// selectedPill is a pill on a selected row, in the selected text, whatever
// its tone: a tone's color can be too faint on the selected fill
// (frostyard/frostui#15).
func selectedPill(text string) ui.Element {
	fg := themeColor(func(k ThemeColors) s.Color { return k.SelectedText })
	return outlinedPill(text, fg, func() s.Color { return fg().Alpha(0.4) }, nil)
}

// ghostStyle makes a button a ghost: no face of its own, so the hairline
// MyGo draws is all of it until the pointer is over it, when MyGo's hover
// face shows. MyGo 1.0 takes only constants in a state, so the text keeps
// its color.
func ghostStyle() s.Attr {
	return s.Of(s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
}

// choiceTheme is t for a list whose chosen row MyGo paints with the accent
// and the accent's text: the selected fill, over the chrome, and the
// selected text. For a theme other than Frostyard, whose text is held to
// no tint, the text and the muted text are moved until they read on the
// fill as they do on the background (readableOn). The brand's text holds
// its own on its fill (docs/specs/frostyard-theme.md).
func choiceTheme(t *ui.Theme) *ui.Theme {
	k := ColorsOf(t)
	r := *t
	r.Accent = k.SelectedFill.Over(k.Chrome)
	r.InactiveAccent = r.Accent
	r.AccentText = k.SelectedText
	if _, ok := frostyardColors(t); !ok {
		r.Text = readableOn(t.Text, t.Text, t.Background, r.Accent)
		r.AccentText = r.Text
		r.TextMuted = readableOn(t.TextMuted, r.Text, t.Background, r.Accent)
	}
	return &r
}

// readableOn is fg for text on fill: moved toward via, then past it toward
// black or white, whichever stands out more on fill, until it reads on fill
// as fg does on background, at least 4.5:1 and at most 7:1 asked, as under
// high contrast (WCAG 2).
func readableOn(fg, via, background, fill s.Color) s.Color {
	want := min(max(contrast(fg, background, background), 4.5), 7)
	end := s.Hex("#000000")
	if white := s.Hex("#ffffff"); contrast(white, fill, fill) > contrast(end, fill, fill) {
		end = white
	}
	c := fg
	for i := 1; i <= 20 && contrast(c, fill, fill) < want; i++ {
		if i <= 10 {
			c = fg.Mix(via, float32(i)/10)
		} else {
			c = via.Mix(end, float32(i-10)/10)
		}
	}
	return c
}

// railLabel heads a group of a rail's items: the brand's uppercase label,
// with room above it unless it is first.
func railLabel(title string, first bool) ui.Element {
	top := float32(16)
	if first {
		top = 4
	}
	return Label(title).Style(s.Padding(top, 10, 5, 10)).Role(ui.RoleHeading)
}
