package frostui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// The kit's look is frostyard's brand, in a dark theme (Frostyard) and a
	// light one (Frostyard light): ADR-0011. docs/specs/frostyard-theme.md
	// lists every value below, and frostyard_test.go measures their contrast.
	// Under the desktop's high contrast the kit adds a set of its own on top of
	// MyGo's mix, so that every text pair holds 7:1: ADR-0013
	// (frostyard/frostui#32).
)

// ThemeColors holds the colors of the kit's roles that ui.Theme has no field
// for. ColorsOf returns the one that goes with a theme.
type ThemeColors struct {
	// Chrome paints the top bar, the rail, pane bars, the status bar, the
	// console and source lists.
	Chrome s.Color
	// Panel paints cards, dialogs, the palette and toasts; a card's face
	// is the gradient from PanelFrom to PanelTo.
	Panel, PanelFrom, PanelTo s.Color
	// SelectedFill and SelectedText are the selected rail item's and
	// source-list row's face and text; the row takes a 1px accent rule on
	// its leading edge.
	SelectedFill, SelectedText s.Color
	// HoverText is the text color of a toast's action. Hovered controls
	// take MyGo's hover face instead: a hover state takes only constants.
	HoverText s.Color
	// GradientFrom and GradientTo are the primary button's face, at 135
	// degrees, and OnGradient its text.
	GradientFrom, GradientTo, OnGradient s.Color
	// Label colors uppercase section titles, TagText a neutral pill's text,
	// Code the face of fields and the console, and LineStrong the outline
	// of what floats over the window, as a toast.
	Label, TagText, Code, LineStrong s.Color

	fills, lines [toneCount]s.Color
}

// toneCount is the number of tones, Neutral to Danger.
const toneCount = int(Danger) + 1

// Fill is the soft face behind tone's foreground, as a banner's.
func (p ThemeColors) Fill(tone Tone) s.Color { return p.fills[clampTone(tone)] }

// Line is the 1px outline of a pill or badge in tone.
func (p ThemeColors) Line(tone Tone) s.Color { return p.lines[clampTone(tone)] }

func clampTone(tone Tone) Tone {
	if tone < Neutral || int(tone) >= toneCount {
		return Neutral
	}
	return tone
}

// FrostyardTheme returns the kit's dark theme (Frostyard) or its light one
// (Frostyard light), before the desktop's preferences. Adapt sets the one
// the desktop asks for each frame, and gives it the kit's high-contrast
// values when the desktop asks for high contrast. An app with its own light
// or dark setting passes its choice here, then the desktop's preferences
// without the accent:
//
//	p := c.Preferences()
//	p.Accent = ui.Color{}
//	c.SetTheme(frostui.FrostyardTheme(dark).WithPreferences(p))
func FrostyardTheme(dark bool) *ui.Theme {
	base := ui.LightTheme()
	t := &ui.Theme{
		Dark:            dark,
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Radius:          4,
		Spacing:         4,
		FontSize:        base.FontSize,
		Font:            FontFamily,
		TooltipDelay:    base.TooltipDelay,
	}
	if dark {
		t.Background = s.Hex("#06111d")
		t.Surface = s.Hex("#0d2a41")
		t.Border = s.RGBA(162, 222, 255, 0.18)
		t.Text = s.Hex("#edf8ff")
		t.TextMuted = s.Hex("#b6d0df")
		t.Accent = s.Hex("#47b8ef")
		t.AccentText = s.Hex("#02131f")
		t.Success = s.Hex("#7edafa")
		t.Warning = s.Hex("#e0b15c")
		t.Danger = s.Hex("#e07a72")
		t.Selection = s.RGBA(71, 184, 239, 0.35)
		t.Focus = s.Hex("#47b8ef")
		t.Scrollbar = s.RGBA(162, 222, 255, 0.35)
	} else {
		t.Background = s.Hex("#f5f9fc")
		t.Surface = s.Hex("#dfeaf2")
		t.Border = s.RGBA(6, 17, 29, 0.14)
		t.Text = s.Hex("#06111d")
		t.TextMuted = s.Hex("#3f5a6b")
		t.Accent = s.Hex("#0b6ea6")
		t.AccentText = s.Hex("#ffffff")
		t.Success = s.Hex("#076377")
		t.Warning = s.Hex("#8a5300")
		t.Danger = s.Hex("#b0322b")
		t.Selection = s.RGBA(11, 110, 166, 0.25)
		t.Focus = s.Hex("#0b6ea6")
		t.Scrollbar = s.RGBA(6, 17, 29, 0.32)
	}
	// On hover every control takes MyGo's hover face, which moves a
	// little toward the text, and the accent's too. MyGo 1.0 takes only
	// constants in a hover state, so no control changes its text color.
	t.SurfaceHover = t.Surface.Mix(t.Text, 0.06)
	t.SurfacePressed = t.Surface.Mix(t.Text, 0.12)
	if dark {
		t.AccentHover = t.Accent.Mix(t.Text, 0.2)
		t.AccentPressed = t.Accent.Mix(t.Background, 0.2)
	} else {
		t.AccentHover = t.Accent.Mix(t.Text, 0.15)
		t.AccentPressed = t.Accent.Mix(t.Text, 0.3)
	}
	t.InactiveAccent = t.Accent
	return t
}

var (
	frostyardDark = ThemeColors{
		Chrome:       s.Hex("#081b2d"),
		Panel:        s.Hex("#0d263b"),
		PanelFrom:    s.Hex("#0f3048"),
		PanelTo:      s.Hex("#091c2d"),
		SelectedFill: s.RGBA(71, 184, 239, 0.08),
		SelectedText: s.Hex("#aee9ff"),
		HoverText:    s.Hex("#aee9ff"),
		GradientFrom: s.Hex("#5ac9f7"),
		GradientTo:   s.Hex("#1584ca"),
		OnGradient:   s.Hex("#02131f"),
		Label:        s.Hex("#82b6d0"),
		TagText:      s.Hex("#b9e9fb"),
		Code:         s.Hex("#061826"),
		LineStrong:   s.Hex("#2c6380"),
		fills: [toneCount]s.Color{
			Neutral: s.RGBA(162, 222, 255, 0.10),
			Accent:  s.RGBA(71, 184, 239, 0.08),
			Success: s.Hex("#0e3247"),
			Warning: s.RGBA(0x33, 0x29, 0x14, 0.2),
			Danger:  s.Hex("#3a181e"),
		},
		lines: [toneCount]s.Color{
			Neutral: s.RGBA(166, 223, 250, 0.22),
			Accent:  s.RGBA(71, 184, 239, 0.3),
			Success: s.RGBA(71, 184, 239, 0.3),
			Warning: s.RGBA(224, 177, 92, 0.33),
			Danger:  s.RGBA(224, 122, 114, 0.33),
		},
	}
	frostyardLight = ThemeColors{
		Chrome:       s.Hex("#e8f0f6"),
		Panel:        s.Hex("#ffffff"),
		PanelFrom:    s.Hex("#ffffff"),
		PanelTo:      s.Hex("#eef5fa"),
		SelectedFill: s.RGBA(11, 110, 166, 0.10),
		SelectedText: s.Hex("#064a72"),
		HoverText:    s.Hex("#064a72"),
		GradientFrom: s.Hex("#5ac9f7"),
		GradientTo:   s.Hex("#1584ca"),
		OnGradient:   s.Hex("#02131f"),
		Label:        s.Hex("#3b6680"),
		TagText:      s.Hex("#24485e"),
		Code:         s.Hex("#ffffff"),
		LineStrong:   s.Hex("#2c6380"),
		fills: [toneCount]s.Color{
			Neutral: s.RGBA(6, 17, 29, 0.06),
			Accent:  s.RGBA(11, 110, 166, 0.08),
			Success: s.Hex("#ddf1f6"),
			Warning: s.Hex("#f8ecd6"),
			Danger:  s.Hex("#f9e2df"),
		},
		lines: [toneCount]s.Color{
			Neutral: s.RGBA(6, 17, 29, 0.22),
			Accent:  s.RGBA(11, 110, 166, 0.4),
			Success: s.RGBA(7, 99, 119, 0.4),
			Warning: s.RGBA(138, 83, 0, 0.4),
			Danger:  s.RGBA(176, 50, 43, 0.4),
		},
	}
)

// frostyardColors returns the colors of a Frostyard theme, found by its
// background, which neither the desktop's preferences nor a scope that
// recolors the accent (SoftSelection) changes, and by its text: a theme
// with the kit's high-contrast text takes the high-contrast colors
// (ADR-0013).
func frostyardColors(t *ui.Theme) (ThemeColors, bool) {
	switch {
	case t.Dark && t.Background == s.Hex("#06111d"):
		if frostyardHigh(t) {
			return frostyardDarkHigh.colors, true
		}
		return frostyardDark, true
	case !t.Dark && t.Background == s.Hex("#f5f9fc"):
		if frostyardHigh(t) {
			return frostyardLightHigh.colors, true
		}
		return frostyardLight, true
	}
	return ThemeColors{}, false
}

// frostyardHighSet is what the kit changes under the desktop's high
// contrast: the fields of ui.Theme that differ from the brand's, and the
// theme colors that go with them. MyGo's own mix leaves several text pairs
// under 7:1, so the kit sets its own values
// (frostyard/frostui#32, ADR-0013, docs/specs/frostyard-theme.md).
type frostyardHighSet struct {
	text, textMuted                    s.Color
	accent, accentHover, accentPressed s.Color
	accentText, selection              s.Color
	success, warning, danger           s.Color
	colors                             ThemeColors
}

var (
	frostyardDarkHigh  = frostyardHighValues(true)
	frostyardLightHigh = frostyardHighValues(false)
)

// frostyardHighValues builds the high-contrast set of Frostyard (dark) or
// Frostyard light: the brand's values with the fields that need more
// contrast replaced.
func frostyardHighValues(dark bool) frostyardHighSet {
	if dark {
		h := frostyardHighSet{colors: frostyardDark}
		h.text, h.textMuted = s.Hex("#ffffff"), s.Hex("#cce0ec")
		// The hover goes 20% toward the text, as the brand's; the press goes
		// 10% toward the background, not 20%, so the accent text holds 7:1.
		h.accent, h.accentHover, h.accentPressed = s.Hex("#71c8f3"), s.Hex("#8dd3f5"), s.Hex("#66b6de")
		h.success, h.warning, h.danger = s.Hex("#7edafa"), s.Hex("#e0b15c"), s.Hex("#e89e98")
		h.accentText, h.selection = s.Hex("#02131f"), s.RGBA(71, 184, 239, 0.35)
		h.colors.GradientTo = s.Hex("#3baae3")
		return h
	}
	h := frostyardHighSet{colors: frostyardLight}
	h.text, h.textMuted = s.Hex("#000000"), s.Hex("#283d4c")
	h.accent, h.accentHover, h.accentPressed = s.Hex("#08517b"), s.Hex("#074569"), s.Hex("#063956")
	h.success, h.warning, h.danger = s.Hex("#065465"), s.Hex("#704300"), s.Hex("#862621")
	h.accentText, h.selection = s.Hex("#ffffff"), s.RGBA(11, 110, 166, 0.25)
	h.colors.Label, h.colors.GradientTo = s.Hex("#2f5266"), s.Hex("#3baae3")
	return h
}

// frostyardHigh reports whether t carries the kit's high-contrast values.
// Its text tells: neither the desktop's preferences nor SoftSelection
// change it, and the brand has no text color like it in either theme.
func frostyardHigh(t *ui.Theme) bool {
	if t.Dark {
		return t.Text == frostyardDarkHigh.text
	}
	return t.Text == frostyardLightHigh.text
}

// frostyardHighComplete reports whether every field frostyardHighContrast
// sets holds the kit's high-contrast value in t. The text alone does not
// tell: an app can set it, or a later WithPreferences can change the
// accent, and Adapt must then set the rest.
func frostyardHighComplete(t *ui.Theme) bool {
	h := frostyardLightHigh
	if t.Dark {
		h = frostyardDarkHigh
	}
	return t.Text == h.text && t.TextMuted == h.textMuted &&
		t.Accent == h.accent && t.AccentHover == h.accentHover && t.AccentPressed == h.accentPressed &&
		t.InactiveAccent == h.accent && t.Focus == h.accent &&
		t.AccentText == h.accentText && t.Selection == h.selection &&
		t.Success == h.success && t.Warning == h.warning && t.Danger == h.danger
}

// frostyardHighContrast returns a copy of the Frostyard theme t with the
// kit's high-contrast values set, and t itself for any other theme. Every
// field it does not name stays as t has it, the desktop's text size too.
func frostyardHighContrast(t *ui.Theme) *ui.Theme {
	if _, ok := frostyardColors(t); !ok {
		return t
	}
	h := frostyardLightHigh
	if t.Dark {
		h = frostyardDarkHigh
	}
	u := *t
	u.Text, u.TextMuted = h.text, h.textMuted
	u.Accent, u.AccentHover, u.AccentPressed = h.accent, h.accentHover, h.accentPressed
	u.InactiveAccent, u.Focus = h.accent, h.accent
	u.AccentText, u.Selection = h.accentText, h.selection
	u.Success, u.Warning, u.Danger = h.success, h.warning, h.danger
	return &u
}

// ColorsOf returns the theme colors that go with t: the Frostyard colors of
// a Frostyard theme, and for any other theme (MyGo's own, or an app's) one
// derived from it as the kit drew before ADR-0011, except that the selected
// fill is a pale tint of the accent with the text on it, as the brand's: the
// solid accent left a chosen row's muted text unreadable.
func ColorsOf(t *ui.Theme) ThemeColors {
	if p, ok := frostyardColors(t); ok {
		return p
	}
	chrome := t.Background.Mix(t.Surface, 0.55)
	panel := t.Background.Mix(t.Surface, 0.7)
	p := ThemeColors{
		Chrome: chrome, Panel: panel, PanelFrom: panel, PanelTo: panel,
		SelectedFill: t.Accent.Alpha(0.1), SelectedText: t.Text, HoverText: t.Text,
		GradientFrom: t.Accent, GradientTo: t.Accent, OnGradient: t.AccentText,
		Label: t.TextMuted, TagText: t.TextMuted, Code: t.Background, LineStrong: t.Border,
	}
	for tone := Neutral; int(tone) < toneCount; tone++ {
		if tone == Neutral {
			p.fills[tone] = t.Border.Alpha(0.6)
			p.lines[tone] = t.Border
			continue
		}
		p.fills[tone] = ToneColor(t, tone).Alpha(0.16)
		p.lines[tone] = ToneColor(t, tone).Alpha(0.35)
	}
	return p
}

// ToneLine is the 1px outline of a pill or badge in tone.
func ToneLine(t *ui.Theme, tone Tone) s.Color { return ColorsOf(t).Line(tone) }

// luminance is a color's relative luminance, as WCAG 2 defines it.
func luminance(c s.Color) float64 {
	ch := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// contrast is the WCAG 2 contrast ratio of fg drawn on bg, each composited
// over the opaque base first when it is translucent.
func contrast(fg, bg, base s.Color) float64 {
	if bg.A < 255 {
		bg = bg.Over(base)
	}
	if fg.A < 255 {
		fg = fg.Over(bg)
	}
	a, b := luminance(fg), luminance(bg)
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}
