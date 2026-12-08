package desktop

import (
	"context"
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

const windowsChrome = true

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	getDpiForSystem      = user32.NewProc("GetDpiForSystem")
	enableMenuItem       = user32.NewProc("EnableMenuItem")
	setMenuDefaultItem   = user32.NewProc("SetMenuDefaultItem")
)

// The app ID keeps each instance's WebView2 files separate. A tray app
// may outlive its windows and exits through the desktop's quit handler.
func desktopOptions(o *application.Options, options Options, cacheDir func() (string, error)) {
	o.Windows.DisableQuitOnLastWindowClosed = len(options.Tray.Icon) != 0
	local, err := cacheDir()
	if err == nil && local != "" && filepath.IsLocal(options.ID) && filepath.Base(options.ID) == options.ID {
		o.Windows.WebviewUserDataPath = filepath.Join(local, options.ID, "WebView2")
	}
}

var (
	listenWindowsTheme = (*application.EventManager).OnApplicationEvent
	readWindowsTheme   = func() (string, bool) {
		rgb, _ := w32.GetAccentColor()
		return rgb, w32.IsCurrentlyDarkMode()
	}
	dispatchTaskbarOverlay = (*Desktop).showTaskbarOverlay
)

func (d *Desktop) watchWindowsChrome() {
	listenWindowsTheme(d.app.Event, events.Windows.SystemThemeChanged, func(*application.ApplicationEvent) {
		d.broadcastChromeChange()
	})
}

func windowsAppearance(context.Context) (string, uint32) {
	rgb, dark := readWindowsTheme()
	if dark {
		return rgbHex(rgb), 1
	}
	return rgbHex(rgb), 2
}

// spiGetWorkArea asks SystemParametersInfo for the main screen's work
// area.
const spiGetWorkArea = 0x0030

// fitScreen is a window's first size, no larger than the work area of the
// main screen: the screen without the taskbar. Wails centers a window, so
// one taller than the work area would start with its title bar above the
// screen. The sizes are in the units Wails takes, which it scales by the
// screen's DPI; the work area is in pixels.
func fitScreen(width, height int) (int, int) {
	var area struct{ left, top, right, bottom int32 }
	ok, _, _ := systemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	if ok == 0 {
		return width, height
	}
	dpi := 96
	if getDpiForSystem.Find() == nil {
		if d, _, _ := getDpiForSystem.Call(); d != 0 {
			dpi = int(d)
		}
	}
	return fitWorkArea(width, height, int(area.right-area.left), int(area.bottom-area.top), dpi)
}

// windowMenu shows Windows' system menu of a window at the pointer, as a
// right click on a title bar that Windows draws does: Restore, Move,
// Size, Minimize, Maximize, Close. The page draws the title bar, so the
// press reaches the page and the page asks for the menu
// (the page desktop service). Windows keeps the menu's items in step with the
// window only when it opens the menu itself, so the ones a maximized
// window has no use for are grayed here. The command chosen goes to the
// window as Windows' own would.
func windowMenu(w application.Window) {
	application.InvokeAsync(func() {
		hwnd := w32.HWND(uintptr(w.NativeWindow()))
		if hwnd == 0 {
			return
		}
		menu := w32.GetSystemMenu(hwnd, false)
		if menu == 0 {
			return
		}
		x, y, ok := w32.GetCursorPos()
		if !ok {
			return
		}
		for command, on := range systemMenuState(w32.IsZoomed(hwnd)) {
			state := uintptr(w32.MF_BYCOMMAND | w32.MF_ENABLED)
			if !on {
				state = w32.MF_BYCOMMAND | w32.MF_GRAYED
			}
			_, _, _ = enableMenuItem.Call(uintptr(menu), uintptr(command), state)
		}
		_, _, _ = setMenuDefaultItem.Call(uintptr(menu), w32.SC_CLOSE, 0)
		w32.SetForegroundWindow(hwnd)
		command := w32.TrackPopupMenuCommand(menu, w32.TPM_LEFTALIGN|w32.TPM_TOPALIGN|w32.TPM_RIGHTBUTTON, int32(x), int32(y), hwnd, nil)
		if command != 0 {
			w32.PostMessage(hwnd, w32.WM_SYSCOMMAND, command, 0)
		}
	})
}

// systemMenuState says which commands of the system menu a window can
// take: a maximized one is restored and neither moved, sized nor
// maximized, and one that is not has nothing to restore.
func systemMenuState(maximized bool) map[uint32]bool {
	return map[uint32]bool{
		w32.SC_RESTORE:  maximized,
		w32.SC_MOVE:     !maximized,
		w32.SC_SIZE:     !maximized,
		w32.SC_MAXIMIZE: !maximized,
		w32.SC_MINIMIZE: true,
		w32.SC_CLOSE:    true,
	}
}

// The Windows notification area is part of the shell.
func nativeTrayProbe(context.Context) func() bool { return func() bool { return true } }

// Taskbar overlays belong to a window's button. Keep the first ready
// singleton as the owner until it closes, even when focus moves.
func (d *Desktop) taskbarWindow() application.Window {
	d.mu.Lock()
	defer d.mu.Unlock()
	if entry := d.taskbarOwner; entry != nil {
		return entry.window
	}
	for _, role := range d.options.Roles {
		if role.Many {
			continue
		}
		for _, entry := range d.opened {
			if entry.role.Name == role.Name && entry.lifetime != nil && entry.lifetime.taskbarReady && !entry.lifetime.closed {
				d.taskbarOwner = entry
				return entry.window
			}
		}
	}
	return nil
}

func (d *Desktop) updateTaskbarCount() {
	// App.Run must have created a native window before Wails can dispatch
	// to the main thread. RefreshTray also runs during desktop startup.
	if d.app == nil || d.options.Tray.Count == nil || d.lifetime.Err() != nil || d.taskbarWindow() == nil {
		return
	}
	dispatchTaskbarOverlay(d, func() (application.Window, int64) {
		return d.taskbarWindow(), d.trayCount.Load()
	})
}

func (d *Desktop) showTaskbarOverlay(current func() (application.Window, int64)) {
	application.InvokeAsync(func() {
		window, count := current()
		if window == nil {
			return
		}
		hwnd := w32.HWND(uintptr(window.NativeWindow()))
		if hwnd == 0 {
			return
		}
		if err := showTaskbarCount(hwnd, count); err != nil {
			d.app.Logger.Warn("updating taskbar count", "err", err)
		}
	})
}

func showTaskbarCount(hwnd w32.HWND, count int64) error {
	list, err := w32.NewTaskbarList3()
	if err != nil {
		return err
	}
	defer list.Release()
	return setTaskbarCount(list.SetOverlayIcon, hwnd, count)
}

func setTaskbarCount(setOverlay func(w32.HWND, w32.HICON, *uint16) error, hwnd w32.HWND, count int64) error {
	label := badgeLabel(count)
	if label == "" {
		return setOverlay(hwnd, 0, nil)
	}
	data, err := badgePNG(label, w32.GetSystemMetrics(w32.SM_CXSMICON))
	if err != nil {
		return err
	}
	icon, err := w32.CreateSmallHIconFromImage(data)
	if err != nil {
		return err
	}
	if icon == 0 {
		return fmt.Errorf("creating taskbar count icon returned an empty handle")
	}
	defer w32.DestroyIcon(icon)
	description, _ := syscall.UTF16PtrFromString(fmt.Sprint(count))
	return setOverlay(hwnd, icon, description)
}
