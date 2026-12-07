//go:build !linux || !cgo || gtk3 || server

package desktop

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const nativePolicyProven = false

func installNative(*Desktop) error                      { return nil }
func decorationSettings() (string, string)              { return "", "" }
func portalAppearance(context.Context) (string, uint32) { return "", 0 }
func windowMenu(application.Window)                     {}
func popupMenu(context.Context, application.Window, []menuEntry, int, int, func()) (string, error) {
	return "", nil
}

func confirmNative(context.Context, application.Window, dialogRequest, bool) (dialogAnswer, error) {
	return cancel, nil
}
