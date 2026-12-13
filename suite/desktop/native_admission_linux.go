//go:build !integration && linux && cgo && !gtk3 && !server

package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

func reportLinuxPolicy(d *Desktop, w application.Window) {
	d.reportPagePolicy(w, policyInstalled, nil)
}
