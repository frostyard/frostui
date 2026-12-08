//go:build !windows

package desktop

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const windowsChrome = false

func desktopOptions(*application.Options, Options, func() (string, error)) {}
func (*Desktop) watchWindowsChrome()                                       {}
func windowsAppearance(context.Context) (string, uint32)                   { return "", 0 }
func fitScreen(width, height int) (int, int)                               { return width, height }
func (*Desktop) updateTaskbarCount()                                       {}
