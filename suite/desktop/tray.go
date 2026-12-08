package desktop

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type trayPresentation interface {
	SetLabel(string)
	SetMenu(*application.Menu) *application.SystemTray
}

func (d *Desktop) startTray() {
	if len(d.options.Tray.Icon) == 0 {
		if windowsChrome {
			d.RefreshTray()
		}
		return
	}
	d.trayHosted = nativeTrayProbe(d.lifetime)
	if d.trayHosted == nil {
		return
	}
	d.tray = d.app.SystemTray.New().SetIcon(d.options.Tray.Icon).OnClick(d.trayClicked)
	d.RefreshTray()
}

// RefreshTray reads the app's current menu and count. The first refresh is
// automatic; call this after the app changes either value.
func (d *Desktop) RefreshTray() {
	if d.tray == nil && !windowsChrome {
		return
	}
	var n int
	if count := d.options.Tray.Count; count != nil {
		n = count()
	}
	if windowsChrome {
		d.trayCount.Store(int64(n))
		d.updateTaskbarCount()
	}
	if d.tray == nil {
		return
	}
	label := d.options.Name
	if label == "" {
		label = d.options.ID
	}
	if n > 0 {
		label = fmt.Sprintf("%s (%d)", label, n)
	}
	d.tray.SetLabel(label)
	if makeMenu := d.options.Tray.Menu; makeMenu != nil {
		menu := makeMenu()
		if menu == nil {
			// Wails publishes the Linux tray's Menu property at startup.
			menu = application.NewMenu()
		}
		d.tray.SetMenu(menu)
	}
}

func (d *Desktop) trayClicked() {
	if click := d.options.Tray.Click; click != nil {
		click()
		return
	}
	d.mu.Lock()
	var windows []application.Window
	for _, entry := range d.opened {
		if entry.role.CloseToTray && entry.window != nil {
			windows = append(windows, entry.window)
		}
	}
	d.mu.Unlock()
	for _, window := range windows {
		if _, owned := d.WindowContext(window); owned {
			window.UnMinimise()
			window.Show()
			window.Focus()
		}
	}
}
