package frostui

import (
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The kit's text sizes are given at the platform's usual text size (14 on
// Linux and Windows, 13 on macOS) and scale with the theme's FontSize, so
// the desktop's text size reaches every style (ADR-0011). The text
// primitives take what ui.Text takes, a string or a function, signal or
// memo giving one, and follow it; their size and color follow the theme.

// TextSize returns size, in DIPs at the platform's usual text size, scaled
// to the theme's: what a kit style of that size draws at. Read in a
// binding, it follows the theme.
func TextSize(size float32) float32 {
	return scaleText(ui.Current().Theme(), size)
}

func scaleText(t *ui.Theme, size float32) float32 {
	base := ui.LightTheme().FontSize
	if base <= 0 || t.FontSize <= 0 {
		return size
	}
	return size * t.FontSize / base
}

// textSize is a font size attribute of size that follows the theme.
func textSize(size float32) s.Attr {
	c := ui.Current()
	return s.FontSize(func() float32 { return scaleText(c.Theme(), size) })
}

// themed is a color that follows the theme: pick reads it from the
// window's theme as it is now.
func themed(pick func(t *ui.Theme) s.Color) func() s.Color {
	c := ui.Current()
	return func() s.Color { return pick(c.Theme()) }
}

// stringOf returns a function giving v's value: v itself for a function,
// its Get for a signal, memo or Async, a constant for a string.
func stringOf[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case interface{ Get() string }:
		return x.Get
	}
	str := reflect.ValueOf(v).String()
	return func() string { return str }
}

// isConst reports whether v is a plain string, which makes no binding.
func isConst[V ui.StringValue](v V) bool {
	return reflect.TypeOf(v).Kind() == reflect.String
}

// Title is a page title, tightly spaced as the brand's.
func Title[V ui.StringValue](v V) ui.Element {
	c := ui.Current()
	return ui.Text(v).Style(textSize(24), s.FontWeight(s.Bold),
		s.LetterSpacing(func() float32 { return -0.05 * scaleText(c.Theme(), 24) }))
}

// Heading heads a card or section.
func Heading[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(textSize(14.5), s.FontWeight(s.Bold))
}

// Strong is text that stands out in a row: a name.
func Strong[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(textSize(13.5), s.FontWeight(s.Bold))
}

// Body is ordinary text.
func Body[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(textSize(13.5))
}

// Muted is secondary text.
func Muted[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(textSize(12.5), s.TextColor(s.Palette.TextMuted))
}

// Caption is small secondary text, as a label above a value.
func Caption[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(textSize(11.5), s.TextColor(s.Palette.TextMuted))
}

// Mono is text in the monospace font: versions, IDs, commands.
func Mono[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.Font("monospace"), textSize(12.5))
}

// Toned is text in a tone's color.
func Toned[V ui.StringValue](v V, tone Tone) ui.Element {
	return ui.Text(v).Style(textSize(12.5),
		s.TextColor(themed(func(t *ui.Theme) s.Color { return ToneColor(t, tone) })))
}

// Label is an uppercase monospace label with letter spacing, in the
// theme colors' Label: a section title in a rail or source list. It
// shows its text in capitals and keeps the text as its accessible name.
func Label[V ui.StringValue](v V) ui.Element {
	c := ui.Current()
	get := stringOf(v)
	var el ui.Element
	if isConst(v) {
		str := get()
		el = ui.Text(strings.ToUpper(str)).Label(str)
	} else {
		el = ui.Text(func() string { return strings.ToUpper(get()) }).Label(get)
	}
	return el.Style(s.Font("monospace"), textSize(9.5), s.FontWeight(700),
		s.LetterSpacing(func() float32 { return scaleText(c.Theme(), 9.5) * 0.14 }),
		s.TextColor(themed(func(t *ui.Theme) s.Color { return ColorsOf(t).Label })))
}
