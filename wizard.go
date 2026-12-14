package frostui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeroSize is the side of a Hero's icon tile, in DIPs.
const HeroSize = 64

// HeroIcon is what tops a Hero: a named icon on a tile in a tone (the
// accent for Neutral), the app's logo on the accent, or a spinner while
// busy. Logo wins over Busy, Busy over Name.
type HeroIcon struct {
	Name string
	Tone Tone
	Logo *ui.SVG
	Busy bool
}

// Hero is the centered top of a wizard's step or of a page that says one
// thing: a large icon, a title and a description under it.
func Hero(icon HeroIcon, title, description string) ui.Element {
	return ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		switch {
		case icon.Logo != nil:
			ui.Box().Style(s.Width(HeroSize), s.Height(HeroSize), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent)).Children(func() {
				ui.Icon(icon.Logo).Style(s.FontSize(38), s.TextColor(s.Palette.AccentText))
			})
		case icon.Busy:
			ui.Box().Style(s.Width(HeroSize), s.Height(HeroSize), s.Radius(4), s.Background(themed(func(t *ui.Theme) s.Color { return ToneFill(t, Accent) })), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Spinner().Style(s.Width(30), s.Height(30)).Label(title)
			})
		default:
			tone := icon.Tone
			if tone == Neutral {
				tone = Accent
			}
			IconTile(icon.Name, tone, HeroSize)
		}
		ui.Text(title).Style(textSize(24), s.FontWeight(s.Bold), s.TextAlign(s.Center)).Role(ui.RoleHeading)
		if description != "" {
			ui.Text(description).Style(textSize(13.5), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxWidth(500))
		}
	})
}

// StepDots is a wizard's step indicator: one dot per step, the current one
// (counted from 0) drawn long in the accent, the steps before it in a
// lighter accent. Screen readers hear it as a progress, "2 / 5".
func StepDots(n, current int) ui.Element {
	return ui.Row().Style(s.Gap(6), s.Justify(s.Center), s.Align(s.Center)).Role(ui.RoleProgress).
		Range(1, float64(n), float64(current+1)).Label(fmt.Sprintf("%d / %d", current+1, n)).
		Children(func() {
			for i := range n {
				dot := ui.Box().Style(s.Height(6), s.Radius(3))
				switch {
				case i == current:
					dot.Style(s.Width(22), s.Background(s.Palette.Accent))
				case i < current:
					dot.Style(s.Width(6), s.Background(s.Palette.Accent.Alpha(0.45)))
				default:
					dot.Style(s.Width(6), s.Background(s.Palette.Border))
				}
			}
		})
}
