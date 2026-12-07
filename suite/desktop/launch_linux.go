//go:build cgo && !gtk3 && !server

package desktop

/*
#cgo pkg-config: gio-unix-2.0
#include <gio/gdesktopappinfo.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"io/fs"
	"unsafe"
)

func launchDesktopEntry(id string) error {
	name := C.CString(id)
	defer C.free(unsafe.Pointer(name))
	info := C.g_desktop_app_info_new(name)
	if info == nil {
		return fmt.Errorf("desktop entry %q not found or not launchable: %w", id, fs.ErrNotExist)
	}
	defer C.g_object_unref(C.gpointer(info))

	var failure *C.GError
	if C.g_app_info_launch((*C.GAppInfo)(unsafe.Pointer(info)), nil, nil, &failure) == 0 {
		if failure == nil {
			return fmt.Errorf("could not launch desktop entry %q", id)
		}
		defer C.g_error_free(failure)
		return fmt.Errorf("could not launch desktop entry %q: %s", id, C.GoString(failure.message))
	}
	return nil
}
