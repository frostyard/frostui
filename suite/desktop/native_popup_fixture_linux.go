//go:build integration && linux && cgo && !gtk3 && !server

package desktop

/*
#include "native_linux.h"

static gboolean fixture_popup_hit(GtkWidget *widget) {
	GtkNative *native = GTK_NATIVE(widget);
	GdkSurface *surface = gtk_native_get_surface(native);
	if (!GDK_IS_POPUP(surface) || !gdk_surface_get_mapped(surface)) return FALSE;

	// Match the gallery probe's click in role-window coordinates.
	int x = 65 - gdk_popup_get_position_x(GDK_POPUP(surface));
	int y = 89 - gdk_popup_get_position_y(GDK_POPUP(surface));
	if (x < 0 || y < 0 || x >= gdk_surface_get_width(surface) || y >= gdk_surface_get_height(surface))
		return FALSE;

	double dx, dy;
	gtk_native_get_surface_transform(native, &dx, &dy);
	for (GtkWidget *hit = gtk_widget_pick(widget, x + dx, y + dy, GTK_PICK_DEFAULT);
			hit != NULL && hit != widget; hit = gtk_widget_get_parent(hit)) {
		if (gtk_accessible_get_accessible_role(GTK_ACCESSIBLE(hit)) == GTK_ACCESSIBLE_ROLE_MENU_ITEM)
			return gtk_widget_get_mapped(hit) && gtk_widget_is_sensitive(hit);
	}
	return FALSE;
}

static gboolean fixture_popup_ready(GtkWidget *widget, GdkFrameClock *clock, gpointer unused) {
	if (!gtk_widget_get_mapped(widget)) return G_SOURCE_REMOVE;
	if (!fixture_popup_hit(widget)) return G_SOURCE_CONTINUE;
	g_print("MENU READY\n");
	return G_SOURCE_REMOVE;
}

static void fixture_watch_popup(GtkPopover *popover) {
	// GTK can map the popover before its surface and menu item are allocated.
	gtk_widget_add_tick_callback(GTK_WIDGET(popover), fixture_popup_ready, NULL, NULL);
}
*/
import "C"

func watchFixturePopup(popover *C.GtkPopover) {
	C.fixture_watch_popup(popover)
}
