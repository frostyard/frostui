package workspaceui

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// AppearanceChoice is the setting that shows an app light, dark or as the
// system does: a segmented control of the three. A press shows the choice
// at once (Scope.SetAppearance) and then calls OnChange, where the app
// saves it. At its start an app sets a saved choice itself, with
// SetAppearance, after Apply.
// appearanceLabelAlphaLight is the unselected label's opacity in the light
// appearance. NSGo draws it at Alpha(text, 0.6) (ui/tabs.go, tabLook), which
// renders at 3.70 to 4.17:1 against the segmented track in the gallery's
// placements, under WCAG AA's 4.5:1 for this small text (frostui#93). The dark
// appearance keeps NSGo's 0.6: its track is dark and the label already clears
// the threshold there.
const appearanceLabelAlphaLight = 0.72

type AppearanceChoice struct {
	// Value is the appearance chosen; nil is the system's.
	Value    func() core.Appearance
	OnChange func(core.Appearance)
}

func (a AppearanceChoice) Render(cx *core.Scope) core.Node {
	// TabStyle.Color reaches the unselected tab only: NSGo merges it over
	// tabLook's unselected color and keeps the selected tab's own color, its
	// thumb and its focus ring. cx.Dark() is the appearance shown, not the
	// choice's value, so a switch re-renders the right label color.
	labels := core.Style{}
	if !cx.Dark() {
		labels.Color = ui.Alpha(ui.ColorsOf(cx).Text(), appearanceLabelAlphaLight)
	}
	return ui.Tabs[core.Appearance]{
		Variant: ui.TabsSegmented, Label: "Appearance", TabStyle: labels,
		Options: []ui.Option[core.Appearance]{
			{Value: core.AppearanceSystem, Label: "System"},
			{Value: core.AppearanceLight, Label: "Light"},
			{Value: core.AppearanceDark, Label: "Dark"},
		},
		Value: func() core.Appearance {
			if a.Value == nil {
				return core.AppearanceSystem
			}
			return a.Value()
		},
		OnChange: func(chosen core.Appearance) {
			cx.SetAppearance(chosen)
			if a.OnChange != nil {
				a.OnChange(chosen)
			}
		},
	}
}
