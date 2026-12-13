//go:build integration && linux && cgo && !gtk3 && !server

package desktop

/*
#include "native_linux.h"
#include <stdlib.h>

static void fixture_admission_eval(GtkWindow *win, const char *js) {
	WebKitWebView *view = g_object_get_data(G_OBJECT(win), "suite-webview");
	if (view != NULL) {
		webkit_web_view_evaluate_javascript(view, js, -1, NULL, NULL, NULL, NULL, NULL);
	}
}
*/
import "C"

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var holdLinuxPolicy func(report func()) // Configured only by the test binary.

func reportLinuxPolicy(d *Desktop, w application.Window) {
	if holdLinuxPolicy != nil {
		holdLinuxPolicy(func() { d.reportPagePolicy(w, policyInstalled, nil) })
		return
	}
	d.reportPagePolicy(w, policyInstalled, nil)
}

func evalAdmissionFixture(w application.Window, script string) {
	application.InvokeSync(func() {
		if win := (*C.GtkWindow)(w.NativeWindow()); win != nil {
			js := C.CString(script)
			defer C.free(unsafe.Pointer(js))
			C.fixture_admission_eval(win, js)
		}
	})
}
