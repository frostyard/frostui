package desktop

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func validateScheme(scheme string) error {
	switch scheme {
	case "", "light", "dark":
		return nil
	default:
		return fmt.Errorf("invalid desktop scheme %q", scheme)
	}
}

// SetScheme applies the app's override to all its windows. Pass "" to follow
// the desktop again. The app, not the kit, persists the choice if needed.
func (d *Desktop) SetScheme(scheme string) error {
	if err := validateScheme(scheme); err != nil {
		return err
	}
	d.mu.Lock()
	if d.scheme == scheme {
		d.mu.Unlock()
		return nil
	}
	d.scheme = scheme
	d.mu.Unlock()
	d.broadcastChromeChange()
	return nil
}

func (d *Desktop) broadcastChromeChange() {
	d.mu.Lock()
	windows := make([]application.Window, 0, len(d.opened))
	for _, entry := range d.opened {
		if entry.window != nil {
			windows = append(windows, entry.window)
		}
	}
	d.mu.Unlock()
	for _, window := range windows {
		d.chromeChanged(window)
	}
}

func buttonsFromLayout(layout string) (left, right []string) {
	if strings.TrimSpace(layout) == "" {
		layout = ":minimize,maximize,close"
	}
	l, r, _ := strings.Cut(layout, ":")
	seen := make(map[string]bool)
	side := func(names string) []string {
		out := []string{}
		for _, name := range strings.Split(names, ",") {
			name = strings.TrimSpace(name)
			switch name {
			case "minimize", "maximize", "close":
				if !seen[name] {
					seen[name] = true
					out = append(out, name)
				}
			}
		}
		return out
	}
	return side(l), side(r)
}

func doubleClickSetting(action string) string {
	switch strings.TrimSpace(action) {
	case "", "toggle-maximize", "toggle-maximize-horizontally", "toggle-maximize-vertically":
		return "toggle-maximize"
	case "minimize", "lower":
		return "minimize"
	default:
		return "none"
	}
}

type menuEntry struct {
	id, label string
	children  []menuEntry
	disabled  bool
	checked   *bool
}
