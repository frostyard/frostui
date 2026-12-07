package desktop

import "strings"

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
