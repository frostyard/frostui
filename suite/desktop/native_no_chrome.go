//go:build !windows && (!linux || !cgo || gtk3 || server)

package desktop

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func windowMenu(application.Window) {}

func nativeTrayProbe(context.Context) func() bool { return nil }
