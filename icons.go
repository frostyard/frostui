package frostui

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons finds icons by their freedesktop names. On Linux it looks in the
// desktop's own icon theme, so an app shows Adwaita's symbolic icons on
// GNOME and Breeze's on KDE; a theme without an icon falls back to
// Adwaita, then hicolor. Elsewhere (Windows, macOS, a browser) there is no
// freedesktop theme. Everywhere, a name nothing else has comes from the
// kit's own set of Lucide icons, for the names the kit and frostyard's
// apps draw. Lookups are lazy and cached; an icon nobody has is nil, which
// Icon draws as an empty box of the same size.
type Icons struct {
	Theme string

	roots    []string
	themes   []string
	mu       sync.Mutex
	cache    map[string]*ui.SVG
	embedded map[string][]byte
}

// NewIcons returns the icons of the desktop's theme. embedded holds icons
// the app ships itself, by name, which win over the theme's; the kit's own
// set comes last, after the theme on Linux and after embedded elsewhere.
func NewIcons(embedded map[string][]byte) *Icons {
	theme, roots, themes := iconSearch()
	return &Icons{Theme: theme, roots: roots, themes: themes, cache: map[string]*ui.SVG{}, embedded: embedded}
}

// DesktopIconTheme is the icon theme the desktop uses. On Linux it is the
// FROSTUI_ICON_THEME environment variable when set, else KDE's from
// kdeglobals, GNOME's from gsettings, and Adwaita when neither answers.
// Off Linux it is "": the desktop has no freedesktop icon theme.
func DesktopIconTheme() string { return desktopIconTheme() }

// Get returns the named icon, preferring its symbolic form, or nil.
func (ic *Icons) Get(name string) *ui.SVG {
	if ic == nil || name == "" {
		return nil
	}
	ic.mu.Lock()
	defer ic.mu.Unlock()
	if svg, ok := ic.cache[name]; ok {
		return svg
	}
	var svg *ui.SVG
	base := strings.TrimSuffix(name, "-symbolic")
	for _, n := range []string{base + "-symbolic", base} {
		if data, ok := ic.embedded[n]; ok {
			if s, err := ui.ParseSVG(data); err == nil {
				svg = s
				break
			}
		}
	}
	if svg == nil {
		if path := ic.find(name); path != "" {
			if data, err := os.ReadFile(path); err == nil { //nolint:gosec // icon theme files
				if s, err := ui.ParseSVG(data); err == nil {
					svg = s
				}
			}
		}
	}
	if svg == nil {
		if data := kitIcon(name); data != nil {
			if s, err := ui.ParseSVG(data); err == nil {
				svg = s
			}
		}
	}
	ic.cache[name] = svg
	return svg
}

// find looks for name in the themes in order, symbolic first, in the
// directory layouts of Adwaita (symbolic/<context>, scalable/<context>),
// Breeze (<context>/16, <context>/symbolic) and hicolor.
func (ic *Icons) find(name string) string {
	base := strings.TrimSuffix(name, "-symbolic")
	names := []string{base + "-symbolic", base}
	layouts := []string{"symbolic/*", "scalable/*", "16x16/*", "*/16", "*/symbolic", "*/scalable", "*/22", "*/24", "*/32", "48x48/*"}
	for _, theme := range ic.themes {
		for _, n := range names {
			for _, root := range ic.roots {
				for _, layout := range layouts {
					matches, _ := filepath.Glob(filepath.Join(root, theme, layout, n+".svg"))
					if len(matches) > 0 {
						return matches[0]
					}
				}
			}
		}
	}
	return ""
}

// icons is the kit's icon source, set by SetIcons.
var icons *Icons

// SetIcons makes ic the icons the kit's components draw.
func SetIcons(ic *Icons) { icons = ic }

// IconSVG returns the named icon from the kit's icons, or nil.
func IconSVG(name string) *ui.SVG { return icons.Get(name) }

// Icon draws the named icon at the text size, in the text color, which
// TextColor changes. A missing icon is an empty box of the text size, as a
// drawn icon is, so layouts do not move.
func Icon(name string) ui.Element {
	c := ui.Current()
	if svg := icons.Get(name); svg != nil {
		return ui.Icon(svg)
	}
	// Read in the bindings, so that the box follows the text size.
	size := func() float32 {
		if fs := c.Theme().FontSize; fs > 0 {
			return fs
		}
		return 14
	}
	return ui.Box().Style(style.Width(size), style.Height(size))
}
