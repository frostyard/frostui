package frostui

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Metrics of the kit, in DIPs. Pages use them instead of numbers of their
// own so that every frostyard app has the same rhythm.

const (
	SpaceXS = 4
	SpaceS  = 8
	SpaceM  = 12
	SpaceL  = 16
	SpaceXL = 24

	// RadiusCard rounds cards and panels; RadiusChip rounds chips, pills,
	// fields, banners and small tiles. The brand is nearly square
	// (ADR-0011): buttons take the theme's Radius, 4.
	RadiusCard = 0
	RadiusChip = 2

	// RailWidth is the width of the left rail.
	RailWidth = 232
	// TopBarHeight is the height of the top bar.
	TopBarHeight = 52
)

// Tone is the meaning a color carries.
type Tone int

const (
	// Neutral is the default: muted text on the surface.
	Neutral Tone = iota
	// Accent is the desktop's accent.
	Accent
	// Success is what went well or is on.
	Success
	// Warning is what needs attention.
	Warning
	// Danger is a failure or a destructive action.
	Danger
)

// ToneColor is the foreground color of tone.
func ToneColor(t *ui.Theme, tone Tone) s.Color {
	switch tone {
	case Accent:
		return t.Accent
	case Success:
		return t.Success
	case Warning:
		return t.Warning
	case Danger:
		return t.Danger
	}
	return t.TextMuted
}

// ToneFill is the soft background behind tone's foreground, as a pill's.
func ToneFill(t *ui.Theme, tone Tone) s.Color { return ColorsOf(t).Fill(tone) }

// Adapt has the window take the kit's theme and returns it: Frostyard when
// the desktop is dark, Frostyard light otherwise (ADR-0011). The desktop's
// high contrast and text size still apply, but not its accent: the accent
// is the brand's, and it stays in windows without the focus. With high
// contrast the kit adds its own values, so that every text pair holds
// 7:1, also over a Frostyard theme an app set itself (ADR-0013,
// frostyard/frostui#32).
//
// MyGo 1.0 keeps a theme until it is set again, so Adapt sets the pair of
// themes the window follows (ui.Context.SetThemes) and sets it again
// whenever the desktop's preferences change, for as long as the calling
// component lives. A Frostyard theme the app set itself is kept, given the
// kit's high-contrast values when the desktop asks for them. Call it once,
// at the top of the root view; Shell.View and PaneShell.View do. A second
// call changes nothing. The first call registers the kit's font.
func Adapt() *ui.Theme {
	c := ui.Current()
	registerInter()
	ui.Watch(c.Preferences, func(p, _ ui.Preferences) { adaptTo(c, p) })
	return ui.Untrack(c.Theme)
}

// adaptTo sets the kit's theme for the desktop's preferences p.
func adaptTo(c *ui.Context, p ui.Preferences) {
	p.Accent = s.Color{}
	t := ui.Untrack(c.Theme)
	if _, ok := frostyardColors(t); ok && !madeByAdapt(t) {
		// The app's own Frostyard theme.
		if p.HighContrast && !frostyardHighComplete(t) {
			c.SetTheme(frostyardHighContrast(t))
		}
		return
	}
	if madeByAdapt(t) && adaptedFor(t) == p {
		return
	}
	light, dark := FrostyardTheme(false).WithPreferences(p), FrostyardTheme(true).WithPreferences(p)
	if p.HighContrast {
		light, dark = frostyardHighContrast(light), frostyardHighContrast(dark)
	}
	rememberAdapted(light, p)
	rememberAdapted(dark, p)
	c.SetThemes(light, dark)
}

// adapted holds the themes Adapt made and the preferences each was made
// for, so that every Adapt of every window tells them from a Frostyard
// theme the app set itself. Adapt makes a pair per change of the desktop's
// preferences: a handful in a session.
var (
	adaptedMu sync.Mutex
	adapted   = map[*ui.Theme]ui.Preferences{}
)

func rememberAdapted(t *ui.Theme, p ui.Preferences) {
	adaptedMu.Lock()
	defer adaptedMu.Unlock()
	adapted[t] = p
}

func madeByAdapt(t *ui.Theme) bool {
	adaptedMu.Lock()
	defer adaptedMu.Unlock()
	_, ok := adapted[t]
	return ok
}

func adaptedFor(t *ui.Theme) ui.Preferences {
	adaptedMu.Lock()
	defer adaptedMu.Unlock()
	return adapted[t]
}

// Chrome is the color of the top bar, rail, pane bars and status bar.
func Chrome(t *ui.Theme) s.Color { return ColorsOf(t).Chrome }

// Panel is the face of cards.
func Panel(t *ui.Theme) s.Color { return ColorsOf(t).Panel }
