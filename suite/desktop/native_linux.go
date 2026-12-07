//go:build linux && cgo && !gtk3 && !server

package desktop

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include "native_linux.h"
#include <fcntl.h>

static inline int suite_dup_socket(GIOStream *stream) {
	if (!G_IS_SOCKET_CONNECTION(stream)) return -1;
	GSocket *socket = g_socket_connection_get_socket(G_SOCKET_CONNECTION(stream));
	return fcntl(g_socket_get_fd(socket), F_DUPFD_CLOEXEC, 0);
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"runtime/cgo"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const nativePolicyProven = true

// The startup guard replaces the connector in an isolated test process.
var connectSystemQuitBus = openSystemQuitBus

func openSystemQuitBus(ctx context.Context, receive func(*dbus.Message)) (sessionPortalBus, error) {
	cancel := C.g_cancellable_new()
	defer C.g_object_unref(C.gpointer(unsafe.Pointer(cancel)))
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { C.g_cancellable_cancel(cancel); close(done) })
	defer func() {
		if !stop() {
			<-done
		}
	}()
	address := C.g_dbus_address_get_for_bus_sync(C.G_BUS_TYPE_SESSION, cancel, nil)
	if address == nil {
		return nil, errors.New("resolve the session bus address")
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(address)))
	stream := C.g_dbus_address_get_stream_sync(address, nil, cancel, nil)
	if stream == nil {
		return nil, errors.New("connect to the session bus socket")
	}
	defer C.g_object_unref(C.gpointer(unsafe.Pointer(stream)))
	fd := C.suite_dup_socket(stream)
	if fd < 0 {
		return nil, errors.New("duplicate the session bus socket")
	}
	file := os.NewFile(uintptr(fd), "session bus")
	conn, err := net.FileConn(file)
	err = errors.Join(err, file.Close())
	if conn == nil {
		return nil, err
	}
	bus, connectErr := newPortalConnection(conn, receive)
	return bus, errors.Join(err, connectErr)
}

var nativeDesktop atomic.Pointer[Desktop]

// Set only by the live fixture before GTK starts.
var (
	observeTitlebarDecision  func(x, y float64, draggable bool, action string)
	observeNavigationRefusal func(id uint, newWindow bool, target string)
	observeProxyLifecycle    func(id uint, installed bool)
	observePopupOpened       func(*C.GtkPopover)
)

func installNative(d *Desktop) error {
	if C.suite_install() == 0 {
		return errors.New("register GTK window integration and page policy")
	}
	nativeDesktop.Store(d)
	d.app.OnShutdown(func() {
		nativeDesktop.Store(nil)
		C.suite_uninstall()
	})
	go d.watchPortalAppearance()
	return nil
}

//export suiteConfigureView
func suiteConfigureView(view *C.WebKitWebView, win *C.GtkWindow, id C.guint) {
	d := nativeDesktop.Load()
	if d == nil {
		return
	}
	var proxy *C.char
	if d.policy.proxy != "" {
		proxy = C.CString(d.policy.proxy)
		defer C.free(unsafe.Pointer(proxy))
	}
	w, ok := d.app.Window.GetByID(uint(id))
	var role Role
	if ok {
		role, ok = d.nativeRole(w)
	}
	if !ok {
		C.suite_configure(view, win, id, proxy, nil, 0)
		return
	}
	if role.FileDrop {
		// Wails' drop hook receives filenames from a page runtime call.
		C.suite_file_drops(view, id)
	}
	var languages []*C.char
	names := C.g_get_language_names()
	seen := make(map[string]bool)
	for p := names; *p != nil; p = (**C.char)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(*p))) {
		name, _, _ := strings.Cut(C.GoString(*p), ".")
		name, _, _ = strings.Cut(name, "@")
		if name != "C" && name != "POSIX" && !seen[name] {
			seen[name] = true
			languages = append(languages, C.CString(name))
		}
	}
	if len(languages) == 0 {
		languages = append(languages, C.CString("en_US"))
	}
	defer func() {
		for _, language := range languages {
			C.free(unsafe.Pointer(language))
		}
	}()
	languages = append(languages, nil)
	C.suite_configure(view, win, id, proxy, &languages[0], gtkBool(d.options.CSD))
}

//export suiteFileDropped
func suiteFileDropped(id C.guint, paths **C.char, count C.guint) C.gboolean {
	d := nativeDesktop.Load()
	if d == nil {
		return 0
	}
	w, ok := d.app.Window.GetByID(uint(id))
	if !ok {
		return 0
	}
	local := make([]string, 0, int(count))
	for _, path := range unsafe.Slice(paths, int(count)) {
		local = append(local, C.GoString(path))
	}
	return gtkBool(d.fileDropped(w, local))
}

func gtkBool(v bool) C.gboolean {
	if v {
		return 1
	}
	return 0
}

//export suiteAllowNavigation
func suiteAllowNavigation(uri *C.char) C.gboolean {
	d := nativeDesktop.Load()
	return gtkBool(d != nil && d.policy.allowNavigation(C.GoString(uri)))
}

//export suiteRefusedNavigation
func suiteRefusedNavigation(id C.guint, newWindow C.gboolean, uri *C.char, gesture C.gboolean) {
	d := nativeDesktop.Load()
	if d == nil {
		return
	}
	target := C.GoString(uri)
	if newWindow != 0 && gesture != 0 {
		if _, err := d.policy.allowNewWindow(target, d.consumePress(uint(id), time.Now())); err != nil {
			d.app.Logger.Debug("refused web view opener dispatch", "err", err)
		}
	}
	if observeNavigationRefusal != nil {
		observeNavigationRefusal(uint(id), newWindow != 0, target)
	}
}

//export suiteObserveProxyLifecycle
func suiteObserveProxyLifecycle(id C.guint, installed C.gboolean) {
	if observeProxyLifecycle != nil {
		observeProxyLifecycle(uint(id), installed != 0)
	}
}

//export suitePress
func suitePress(id C.guint) {
	if d := nativeDesktop.Load(); d != nil {
		d.presses.Store(uint(id), time.Now())
	}
}

//export suiteClearPress
func suiteClearPress(id C.guint) {
	if d := nativeDesktop.Load(); d != nil {
		d.presses.Delete(uint(id))
	}
}

//export suiteClickAction
func suiteClickAction(setting *C.char, x, y C.double, draggable C.gboolean) C.int {
	action := "none"
	if draggable != 0 {
		action = doubleClickSetting(C.GoString(setting))
	}
	if observeTitlebarDecision != nil {
		observeTitlebarDecision(float64(x), float64(y), draggable != 0, action)
	}
	switch action {
	case "toggle-maximize":
		return 1
	case "minimize":
		return 2
	default:
		return 0
	}
}

func decorationSettings() (layout, action string) {
	application.InvokeSync(func() {
		l, a := C.suite_layout(), C.suite_click_setting()
		defer C.g_free(C.gpointer(l))
		defer C.g_free(C.gpointer(a))
		layout, action = C.GoString(l), C.GoString(a)
	})
	return layout, action
}

//export suiteGTKChromeChanged
func suiteGTKChromeChanged(id C.guint) {
	if d := nativeDesktop.Load(); d != nil {
		if w, ok := d.app.Window.GetByID(uint(id)); ok {
			d.chromeChanged(w)
		}
	}
}

const (
	portalService   = "org.freedesktop.portal.Desktop"
	portalPath      = "/org/freedesktop/portal/desktop"
	portalSettings  = "org.freedesktop.portal.Settings"
	appearanceGroup = "org.freedesktop.appearance"
)

func (d *Desktop) watchPortalAppearance() {
	bus, err := dbus.SessionBus()
	if err != nil {
		return // The kit uses its own palette when the portal is unavailable.
	}
	updates := make(chan *dbus.Signal, 1)
	bus.Signal(updates)
	defer bus.RemoveSignal(updates)
	match := []dbus.MatchOption{
		dbus.WithMatchSender(portalService), dbus.WithMatchObjectPath(portalPath),
		dbus.WithMatchInterface(portalSettings), dbus.WithMatchMember("SettingChanged"),
		dbus.WithMatchArg(0, appearanceGroup),
	}
	ctx, stop := context.WithTimeout(d.lifetime, time.Second)
	err = bus.AddMatchSignalContext(ctx, match...)
	stop()
	if err != nil {
		d.app.Logger.Debug("watching desktop appearance", "err", err)
		return
	}
	defer func() {
		ctx, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		if err := bus.RemoveMatchSignalContext(ctx, match...); err != nil {
			d.app.Logger.Debug("stopping desktop appearance watch", "err", err)
		}
	}()
	for {
		select {
		case <-d.lifetime.Done():
			return
		case signal, ok := <-updates:
			if !ok {
				return
			}
			if signal.Name != portalSettings+".SettingChanged" || len(signal.Body) != 3 || signal.Body[0] != appearanceGroup {
				continue
			}
			d.broadcastChromeChange()
		}
	}
}

func portalAppearance(ctx context.Context) (string, uint32) {
	bus, err := dbus.SessionBus()
	if err != nil {
		return "", 0
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	obj := bus.Object(portalService, portalPath)
	read := func(key string) any {
		var v dbus.Variant
		if err := obj.CallWithContext(ctx, portalSettings+".ReadOne", 0, appearanceGroup, key).Store(&v); err != nil {
			return nil
		}
		return appearanceValue(v)
	}
	scheme, _ := read("color-scheme").(uint32)
	if scheme > 2 {
		scheme = 0
	}
	return accentHex(read("accent-color")), scheme
}

func appearanceValue(value any) any {
	for {
		v, ok := value.(dbus.Variant)
		if !ok {
			return value
		}
		value = v.Value()
	}
}

func accentHex(value any) string {
	var components []float64
	switch rgb := appearanceValue(value).(type) {
	case []float64:
		components = rgb
	case []any:
		for _, part := range rgb {
			f, ok := part.(float64)
			if !ok {
				return ""
			}
			components = append(components, f)
		}
	}
	if len(components) != 3 {
		return ""
	}
	var rgb [3]int
	for i, part := range components {
		if math.IsNaN(part) || part < 0 || part > 1 {
			return ""
		}
		rgb[i] = int(math.Round(part * 255))
	}
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
}

func windowMenu(w application.Window) {
	application.InvokeSync(func() {
		if win := (*C.GtkWindow)(w.NativeWindow()); win != nil {
			C.suite_window_menu(win)
		}
	})
}

func nativeFrame(w application.Window) (decorated, titlebar bool, err error) {
	application.InvokeSync(func() {
		win := (*C.GtkWindow)(w.NativeWindow())
		if win == nil {
			err = errors.New("inspect frame: GTK window unavailable")
			return
		}
		decorated = C.gtk_window_get_decorated(win) != 0
		titlebar = C.gtk_window_get_titlebar(win) != nil
	})
	return
}

func popupMenu(ctx context.Context, w application.Window, entries []menuEntry, x, y int) (string, error) {
	if len(entries) == 0 {
		return "", nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	choice := make(chan string, 1)
	token := cgo.NewHandle(choice)
	var popover *C.GtkPopover
	application.InvokeSync(func() {
		win := (*C.GtkWindow)(w.NativeWindow())
		if win == nil {
			return
		}
		actions := C.g_simple_action_group_new()
		defer C.g_object_unref(C.gpointer(actions))
		var index int
		menu := linuxMenu(actions, entries, token, &index)
		defer C.g_object_unref(C.gpointer(menu))
		popover = C.suite_popup(win, menu, actions, C.int(x), C.int(y), C.uintptr_t(token))
		if popover != nil && observePopupOpened != nil {
			observePopupOpened(popover)
		}
	})
	if popover == nil {
		token.Delete()
		return "", nil
	}
	defer application.InvokeSync(func() { C.suite_close_popup(popover) })
	select {
	case answer := <-choice:
		return answer, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func linuxMenu(actions *C.GSimpleActionGroup, entries []menuEntry, token cgo.Handle, index *int) *C.GMenu {
	menu := C.g_menu_new()
	for _, entry := range entries {
		label := C.CString(entry.label)
		if len(entry.children) != 0 {
			sub := linuxMenu(actions, entry.children, token, index)
			C.g_menu_append_submenu(menu, label, (*C.GMenuModel)(unsafe.Pointer(sub)))
			C.g_object_unref(C.gpointer(sub))
		} else {
			id := C.CString(entry.id)
			*index++
			action := C.CString("item" + strconv.Itoa(*index))
			checked := C.int(-1)
			if entry.checked != nil {
				checked = 0
				if *entry.checked {
					checked = 1
				}
			}
			C.suite_add_action(actions, menu, action, id, label, checked, gtkBool(entry.disabled), C.uintptr_t(token))
			C.free(unsafe.Pointer(action))
			C.free(unsafe.Pointer(id))
		}
		C.free(unsafe.Pointer(label))
	}
	return menu
}

//export suiteMenuChoice
func suiteMenuChoice(raw C.uintptr_t, id *C.char) {
	token := cgo.Handle(raw)
	choice := token.Value().(chan string)
	if id == nil {
		token.Delete()
	}
	select {
	case choice <- C.GoString(id):
	default:
	}
}

func confirmNative(ctx context.Context, w application.Window, request dialogRequest, warning bool) (dialogAnswer, error) {
	if err := ctx.Err(); err != nil {
		return cancel, err
	}
	var dialog *C.GtkWindow
	choice := make(chan dialogAnswer, 1)
	token := cgo.NewHandle(choice)
	defer token.Delete()
	application.InvokeSync(func() {
		win := (*C.GtkWindow)(w.NativeWindow())
		if win == nil || ctx.Err() != nil {
			return
		}
		title, description := C.CString(request.Title), C.CString(request.Description)
		no, yes := C.CString(request.CancelLabel), C.CString(request.ConfirmLabel)
		defer C.free(unsafe.Pointer(title))
		defer C.free(unsafe.Pointer(description))
		defer C.free(unsafe.Pointer(no))
		defer C.free(unsafe.Pointer(yes))
		dialog = C.suite_confirm(win, title, description, no, yes, gtkBool(warning), C.uintptr_t(token))
	})
	if dialog == nil {
		return cancel, errors.New("desktop confirmation requires a native role window")
	}
	defer application.InvokeSync(func() { C.gtk_window_destroy(dialog) })
	select {
	case answer := <-choice:
		return answer, ctx.Err()
	case <-ctx.Done():
		return cancel, ctx.Err()
	}
}

//export suiteDialogChoice
func suiteDialogChoice(raw C.uintptr_t, confirmed C.gboolean) {
	token := cgo.Handle(raw)
	choice := token.Value().(chan dialogAnswer)
	answer := cancel
	if confirmed != 0 {
		answer = affirm
	}
	select {
	case choice <- answer:
	default:
	}
}
