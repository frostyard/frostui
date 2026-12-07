//go:build integration && linux && cgo && !gtk3 && !server

package desktop

/*
#include "native_linux.h"

typedef struct { int x, y; } FixtureClickPoint;

static const char *fixture_widget_label(GtkWidget *widget) {
	if (GTK_IS_LABEL(widget)) return gtk_label_get_text(GTK_LABEL(widget));
	for (GtkWidget *child = gtk_widget_get_first_child(widget); child != NULL;
			child = gtk_widget_get_next_sibling(child)) {
		const char *label = fixture_widget_label(child);
		if (label != NULL) return label;
	}
	return NULL;
}

static const char *fixture_popup_hit(GtkWidget *widget, const FixtureClickPoint *point) {
	GtkNative *native = GTK_NATIVE(widget);
	GdkSurface *surface = gtk_native_get_surface(native);
	if (!GDK_IS_POPUP(surface) || !gdk_surface_get_mapped(surface)) return NULL;

	int x = point->x - gdk_popup_get_position_x(GDK_POPUP(surface));
	int y = point->y - gdk_popup_get_position_y(GDK_POPUP(surface));
	if (x < 0 || y < 0 || x >= gdk_surface_get_width(surface) || y >= gdk_surface_get_height(surface))
		return NULL;

	double dx, dy;
	gtk_native_get_surface_transform(native, &dx, &dy);
	for (GtkWidget *hit = gtk_widget_pick(widget, x + dx, y + dy, GTK_PICK_DEFAULT);
			hit != NULL && hit != widget; hit = gtk_widget_get_parent(hit)) {
		if (gtk_accessible_get_accessible_role(GTK_ACCESSIBLE(hit)) == GTK_ACCESSIBLE_ROLE_MENU_ITEM &&
				gtk_widget_get_mapped(hit) && gtk_widget_is_sensitive(hit))
			return fixture_widget_label(hit);
	}
	return NULL;
}

static gboolean fixture_popup_ready(GtkWidget *widget, GdkFrameClock *clock, gpointer point) {
	if (!gtk_widget_get_mapped(widget)) return G_SOURCE_REMOVE;
	const char *label = fixture_popup_hit(widget, point);
	if (label == NULL) return G_SOURCE_CONTINUE;
	g_print("MENU READY HIT %s\n", label);
	return G_SOURCE_REMOVE;
}

static void fixture_watch_popup(GtkPopover *popover, int x, int y) {
	// GTK can map the popover before its surface and menu item are allocated.
	FixtureClickPoint *point = g_new(FixtureClickPoint, 1);
	*point = (FixtureClickPoint){x, y};
	gtk_widget_add_tick_callback(GTK_WIDGET(popover), fixture_popup_ready, point, g_free);
}
*/
import "C"

func fixturePopupObserver(x, y int) func(*C.GtkPopover) {
	return func(popover *C.GtkPopover) {
		C.fixture_watch_popup(popover, C.int(x), C.int(y))
	}
}
