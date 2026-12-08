package desktop

import (
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// errNoWebView means Wails has not created the window's web view yet.
var errNoWebView = errors.New("the window has no web view yet")

// webViewOf reads Wails' ICoreWebView2 pointer on the window's UI thread.
// Wails does not expose it. The pointer is borrowed from the live window.
func webViewOf(w application.Window) (unsafe.Pointer, error) {
	return webViewAt(w, "impl", "chromium", "webview")
}

func webViewAt(w application.Window, path ...string) (unsafe.Pointer, error) {
	window, ok := w.(*application.WebviewWindow)
	if !ok || window == nil {
		return nil, fmt.Errorf("a %T is no web view window", w)
	}
	v := reflect.ValueOf(window).Elem()
	for i, name := range path {
		if v.Kind() != reflect.Struct {
			return nil, fmt.Errorf("wails: %q is in a %s, expected a struct", name, v.Kind())
		}
		v = v.FieldByName(name)
		if !v.IsValid() {
			return nil, fmt.Errorf("wails: no field %q on the way to a window's web view", name)
		}
		if v.Kind() == reflect.Interface {
			if v.IsNil() {
				return nil, errNoWebView
			}
			v = v.Elem()
		}
		if v.Kind() != reflect.Pointer {
			return nil, fmt.Errorf("wails: field %q is a %s, expected a pointer", name, v.Kind())
		}
		if v.IsNil() {
			return nil, errNoWebView
		}
		if i == len(path)-1 {
			return v.UnsafePointer(), nil
		}
		v = v.Elem()
	}
	return nil, errors.New("wails: no path to a window's web view")
}

// guid puts the first three fields of a COM interface ID in little-endian
// order. An invalid ID is a programming error.
func guid(text string) [16]byte {
	b, err := hex.DecodeString(strings.ReplaceAll(text, "-", ""))
	if err != nil || len(b) != 16 {
		panic("no interface id: " + text)
	}
	return [16]byte{b[3], b[2], b[1], b[0], b[5], b[4], b[7], b[6], b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15]}
}
