//go:build !linux || !cgo || gtk3 || server

package desktop

import (
	"context"
	"errors"
	"net"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const nativePolicyProven = false

func sessionPortalSocket(context.Context) (net.Conn, error) {
	return nil, errors.New("bounded session bus transport is unavailable on this build")
}

func installNative(*Desktop) error                      { return nil }
func decorationSettings() (string, string)              { return "", "" }
func portalAppearance(context.Context) (string, uint32) { return "", 0 }
func windowMenu(application.Window)                     {}
func popupMenu(context.Context, application.Window, []menuEntry, int, int) (string, error) {
	return "", nil
}

func confirmNative(context.Context, application.Window, dialogRequest, bool) (dialogAnswer, error) {
	return cancel, nil
}

func nativeTrayProbe(context.Context) func() bool { return nil }

func launchDesktopEntry(string) error {
	return errors.New("desktop entry launch is unavailable on this build")
}

func nativeNotifications(*Desktop) notificationSender {
	return func(context.Context, notificationIdentity, notificationRequest, func()) error {
		return errors.New("desktop notifications are unavailable on this build")
	}
}
