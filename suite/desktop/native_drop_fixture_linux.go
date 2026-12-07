//go:build integration && linux && cgo && !gtk3 && !server

package desktop

/*
#include "native_linux.h"

static void fixture_drag_finished(GdkDrag *drag, gpointer data) {
	gdk_drag_drop_done(drag, TRUE);
	g_object_unref(drag);
	g_print("DRAG FINISHED accepted=1\n");
}

static void fixture_drag_cancelled(GdkDrag *drag, GdkDragCancelReason reason, gpointer data) {
	gdk_drag_drop_done(drag, FALSE);
	g_object_unref(drag);
	g_print("DRAG FINISHED accepted=0\n");
}

static gboolean fixture_drag_press(GtkEventControllerLegacy *controller, GdkEvent *event, GdkContentProvider *provider) {
	if (gdk_event_get_event_type(event) != GDK_BUTTON_PRESS) return FALSE;
	// Start at the native button event without GTK's gesture timing threshold.
	GdkDrag *drag = gdk_drag_begin(gdk_event_get_surface(event), gdk_event_get_device(event),
			provider, GDK_ACTION_COPY, 0, 0);
	if (drag == NULL) {
		g_print("DRAG STARTED failed\n");
		return FALSE;
	}
	g_signal_connect(drag, "dnd-finished", G_CALLBACK(fixture_drag_finished), NULL);
	g_signal_connect(drag, "cancel", G_CALLBACK(fixture_drag_cancelled), NULL);
	g_print("DRAG STARTED\n");
	return TRUE;
}

static GtkWindow *fixture_drag_source(void) {
	GtkWidget *win = gtk_window_new();
	gtk_window_set_title(GTK_WINDOW(win), "Suite Drop Source");
	gtk_window_set_default_size(GTK_WINDOW(win), 180, 110);
	GtkWidget *label = gtk_label_new("Inert file drag source");
	gtk_window_set_child(GTK_WINDOW(win), label);

	GFile *files[] = {
		g_file_new_for_path("/suite-inert-drop.txt"),
		g_file_new_for_uri("https://example.invalid/suite-inert-drop.txt"),
		g_file_new_for_path("/suite-inert-second.txt"),
	};
	GValue value = G_VALUE_INIT;
	g_value_init(&value, GDK_TYPE_FILE_LIST);
	g_value_take_boxed(&value, gdk_file_list_new_from_array(files, G_N_ELEMENTS(files)));
	for (guint i = 0; i < G_N_ELEMENTS(files); i++) g_object_unref(files[i]);
	GdkContentProvider *provider = gdk_content_provider_new_for_value(&value);
	g_value_unset(&value);
	GtkEventController *press = gtk_event_controller_legacy_new();
	gtk_event_controller_set_propagation_phase(press, GTK_PHASE_CAPTURE);
	g_signal_connect_object(press, "event", G_CALLBACK(fixture_drag_press), provider, 0);
	g_object_set_data_full(G_OBJECT(press), "fixture-provider", provider, g_object_unref);
	gtk_widget_add_controller(win, press);
	gtk_window_present(GTK_WINDOW(win));
	return GTK_WINDOW(win);
}

static void fixture_remote_drag_source(void) {
	gtk_init();
	fixture_drag_source();
	g_main_loop_run(g_main_loop_new(NULL, FALSE));
}

static void fixture_check_accept(GtkDropControllerMotion *motion, double x, double y, GtkDropTarget *target) {
	GdkDrop *drop = gtk_drop_controller_motion_get_drop(motion);
	gboolean accepted = FALSE;
	g_signal_emit_by_name(target, "accept", drop, &accepted);
	g_print("DROP ACCEPT local=%d accepted=%d\n", gdk_drop_get_drag(drop) != NULL, accepted);
}

static int fixture_inspect_drop(GtkWindow *win, gboolean watch) {
	GtkWidget *view = g_object_get_data(G_OBJECT(win), "suite-webview");
	if (view == NULL) return -1;
	GListModel *controllers = gtk_widget_observe_controllers(view);
	GtkEventController *watched = NULL;
	int count = 0;
	for (guint i = 0; i < g_list_model_get_n_items(controllers); i++) {
		GtkEventController *controller = g_list_model_get_item(controllers, i);
		if (GTK_IS_DROP_TARGET(controller) &&
				gtk_event_controller_get_propagation_phase(controller) == GTK_PHASE_CAPTURE) {
			gsize n = 0;
			const GType *types = gtk_drop_target_get_gtypes(GTK_DROP_TARGET(controller), &n);
			if (n == 1 && types[0] == GDK_TYPE_FILE_LIST) {
				count++;
				if (watch && watched == NULL) watched = g_object_ref(controller);
			}
		}
		g_object_unref(controller);
	}
	g_object_unref(controllers);
	if (watched != NULL) {
		GtkEventController *motion = gtk_drop_controller_motion_new();
		gtk_event_controller_set_propagation_phase(motion, GTK_PHASE_CAPTURE);
		g_signal_connect_object(motion, "enter", G_CALLBACK(fixture_check_accept), watched, 0);
		gtk_widget_add_controller(view, motion);
		g_object_unref(watched);
	}
	return count;
}
*/
import "C"

import (
	"errors"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func runRemoteDropSource() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	C.fixture_remote_drag_source()
}

func openLocalDropSource() func() {
	var win *C.GtkWindow
	application.InvokeSync(func() { win = C.fixture_drag_source() })
	return func() {
		application.InvokeSync(func() { C.gtk_window_destroy(win) })
	}
}

func inspectNativeDrop(w application.Window, watch bool) (int, error) {
	count := -1
	application.InvokeSync(func() {
		if win := (*C.GtkWindow)(w.NativeWindow()); win != nil {
			count = int(C.fixture_inspect_drop(win, gtkBool(watch)))
		}
	})
	if count < 0 {
		return 0, errors.New("inspect drop: GTK WebKit view unavailable")
	}
	return count, nil
}
