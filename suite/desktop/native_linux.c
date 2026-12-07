//go:build linux && cgo && !gtk3 && !server

#include "native_linux.h"

extern void suiteConfigureView(WebKitWebView *, GtkWindow *, guint);
extern gboolean suiteAllowNavigation(char *);
extern void suiteRefusedNavigation(guint, gboolean, char *, gboolean);
extern void suitePress(guint);
extern void suiteClearPress(guint);
extern void suiteObserveProxyLifecycle(guint, gboolean);
extern int suiteClickAction(char *, double, double, gboolean);
extern void suiteMenuChoice(uintptr_t, char *);
extern void suiteDialogChoice(uintptr_t, gboolean);
extern void suiteGTKChromeChanged(guint);
extern gboolean suiteFileDropped(guint, char **, guint);

static gboolean accept_file_drop(GtkDropTarget *target, GdkDrop *drop, gpointer data) {
	// A local GdkDrag comes from this process, not a desktop file manager.
	if (gdk_drop_get_drag(drop) == NULL) {
		return gdk_content_formats_contain_gtype(gdk_drop_get_formats(drop), GDK_TYPE_FILE_LIST);
	}
	g_signal_stop_emission_by_name(target, "accept");
	return FALSE;
}

static gboolean receive_file_drop(GtkDropTarget *target, const GValue *value, double x, double y, gpointer id) {
	if (!G_VALUE_HOLDS(value, GDK_TYPE_FILE_LIST)) return FALSE;
	GdkFileList *list = g_value_get_boxed(value);
	GSList *files = list == NULL ? NULL : gdk_file_list_get_files(list);
	guint count = 0;
	char **paths = g_new(char *, g_slist_length(files));
	for (GSList *file = files; file != NULL; file = file->next) {
		char *path = g_file_get_path(G_FILE(file->data));
		if (path != NULL) paths[count++] = path;
	}
	g_slist_free(files);
	gboolean handled = count != 0 && suiteFileDropped(GPOINTER_TO_UINT(id), paths, count);
	for (guint i = 0; i < count; i++) g_free(paths[i]);
	g_free(paths);
	return handled;
}

void suite_file_drops(WebKitWebView *view, guint id) {
	GtkDropTarget *target = gtk_drop_target_new(GDK_TYPE_FILE_LIST, GDK_ACTION_COPY);
	gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(target), GTK_PHASE_CAPTURE);
	g_signal_connect(target, "accept", G_CALLBACK(accept_file_drop), NULL);
	g_signal_connect(target, "drop", G_CALLBACK(receive_file_drop), GUINT_TO_POINTER(id));
	gtk_widget_add_controller(GTK_WIDGET(view), GTK_EVENT_CONTROLLER(target));
}

static void confirm_chosen(GtkDialog *dialog, int response, gpointer token) {
	suiteDialogChoice((uintptr_t)token, response == GTK_RESPONSE_ACCEPT);
}

GtkWindow *suite_confirm(GtkWindow *win, const char *title, const char *description,
	const char *cancel, const char *affirm, gboolean warning, uintptr_t token) {
	GtkWidget *dialog = gtk_message_dialog_new(win, GTK_DIALOG_MODAL,
		warning ? GTK_MESSAGE_WARNING : GTK_MESSAGE_QUESTION, GTK_BUTTONS_NONE, "%s", title);
	gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(dialog), "%s", description);
	gtk_window_set_title(GTK_WINDOW(dialog), title);
	gtk_dialog_add_button(GTK_DIALOG(dialog), affirm, GTK_RESPONSE_ACCEPT);
	GtkWidget *cancel_button = gtk_dialog_add_button(GTK_DIALOG(dialog), cancel, GTK_RESPONSE_CANCEL);
	gtk_dialog_set_default_response(GTK_DIALOG(dialog), GTK_RESPONSE_CANCEL);
	gtk_window_set_focus(GTK_WINDOW(dialog), cancel_button);
	g_signal_connect(dialog, "response", G_CALLBACK(confirm_chosen), (gpointer)token);
	gtk_window_present(GTK_WINDOW(dialog));
	return GTK_WINDOW(dialog);
}

static guint window_added;
static gulong window_hook;

static void view_added(GListModel *children, guint position, guint removed, guint added, GtkWindow *win) {
	for (guint i = 0; i < added; i++) {
		GtkWidget *child = g_list_model_get_item(children, position + i);
		if (WEBKIT_IS_WEB_VIEW(child)) {
			// Wails sets this ID before packing the view in its window.
			guint id = GPOINTER_TO_UINT(g_object_get_data(G_OBJECT(child), "windowid"));
			if (id != 0) suiteConfigureView(WEBKIT_WEB_VIEW(child), win, id);
		}
		g_object_unref(child);
	}
}

static void window_child_changed(GtkWindow *win) {
	GtkWidget *box = gtk_window_get_child(win);
	if (box == NULL) return;
	GListModel *children = gtk_widget_observe_children(box);
	g_signal_connect_object(children, "items-changed", G_CALLBACK(view_added), win, 0);
	g_object_set_data_full(G_OBJECT(win), "suite-children", children, g_object_unref);
	view_added(children, 0, 0, g_list_model_get_n_items(children), win);
}

static gboolean observe_window(GSignalInvocationHint *hint, guint n, const GValue *args, gpointer data) {
	// Wails may replace the requested application ID before creating GTK.
	// The view's window ID, available when it is packed, identifies its owner.
	GtkWindow *win = g_value_get_object(args + 1);
	g_signal_connect_swapped(win, "notify::child", G_CALLBACK(window_child_changed), win);
	return TRUE;
}

// Wails packs the GTK 4 view synchronously before its first load_uri call.
gboolean suite_install(void) {
	gpointer klass = g_type_class_ref(GTK_TYPE_APPLICATION);
	window_added = g_signal_lookup("window-added", GTK_TYPE_APPLICATION);
	if (window_added != 0) {
		window_hook = g_signal_add_emission_hook(window_added, 0, observe_window, NULL, NULL);
	}
	g_type_class_unref(klass);
	return window_hook != 0;
}

void suite_uninstall(void) {
	if (window_hook != 0) g_signal_remove_emission_hook(window_added, window_hook);
}

static gboolean decide(WebKitWebView *view, WebKitPolicyDecision *decision, WebKitPolicyDecisionType type, gpointer id) {
	gboolean new_window = type == WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION;
	if (!new_window && type != WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION) return FALSE;
	WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
	WebKitURIRequest *request = webkit_navigation_action_get_request(action);
	const char *uri = request == NULL ? NULL : webkit_uri_request_get_uri(request);
	if (!new_window && suiteAllowNavigation((char *)uri)) return FALSE;
	webkit_policy_decision_ignore(decision);
	suiteRefusedNavigation(GPOINTER_TO_UINT(id), new_window, (char *)uri, webkit_navigation_action_is_user_gesture(action));
	return TRUE;
}

static GtkWidget *create(WebKitWebView *view, WebKitNavigationAction *action, gpointer data) {
	// Only decide-policy can dispatch to the opener.
	return NULL;
}

static char *setting(const char *name) {
	GtkSettings *settings = gtk_settings_get_default();
	char *value = NULL;
	if (settings != NULL) g_object_get(settings, name, &value, NULL);
	return value;
}

char *suite_layout(void) { return setting("gtk-decoration-layout"); }
char *suite_click_setting(void) { return setting("gtk-titlebar-double-click"); }

static void show_window_menu(GtkWindow *win, GdkEvent *event) {
	GdkSurface *surface = gtk_native_get_surface(GTK_NATIVE(win));
	if (event != NULL && GDK_IS_TOPLEVEL(surface)) gdk_toplevel_show_window_menu(GDK_TOPLEVEL(surface), event);
}

void suite_window_menu(GtkWindow *win) {
	show_window_menu(win, g_object_get_data(G_OBJECT(win), "suite-last-press"));
}

static void titlebar_action(GObject *object, GAsyncResult *result, gpointer data) {
	GdkEvent *event = data;
	WebKitWebView *view = WEBKIT_WEB_VIEW(object);
	JSCValue *value = webkit_web_view_evaluate_javascript_finish(view, result, NULL);
	GtkRoot *root = gtk_widget_get_root(GTK_WIDGET(view));
	if (value != NULL && GTK_IS_WINDOW(root)) {
		GtkWindow *win = GTK_WINDOW(root);
		gboolean draggable = jsc_value_to_boolean(value);
		if (gdk_button_event_get_button(event) == GDK_BUTTON_SECONDARY) {
			if (draggable) show_window_menu(win, event);
		} else {
			double x = 0, y = 0;
			gdk_event_get_position(event, &x, &y);
			char *action = suite_click_setting();
			switch (suiteClickAction(action, x, y, draggable)) {
			case 1:
				if (gtk_window_is_maximized(win)) gtk_window_unmaximize(win);
				else gtk_window_maximize(win);
				break;
			case 2: gtk_window_minimize(win); break;
			}
			g_free(action);
		}
	}
	g_clear_object(&value);
	gdk_event_unref(event);
}

typedef struct { gint64 at; double x, y; } Press;

static void pressed(GtkGestureClick *click, int count, double x, double y, WebKitWebView *view) {
	GtkRoot *root = gtk_widget_get_root(GTK_WIDGET(view));
	GdkEvent *event = gtk_event_controller_get_current_event(GTK_EVENT_CONTROLLER(click));
	if (!GTK_IS_WINDOW(root) || event == NULL) return;
	g_object_set_data_full(G_OBJECT(root), "suite-last-press", gdk_event_ref(event), (GDestroyNotify)gdk_event_unref);
	if (g_object_get_data(G_OBJECT(view), "suite-csd") == NULL) return;
	guint button = gtk_gesture_single_get_current_button(GTK_GESTURE_SINGLE(click));
	if (button == GDK_BUTTON_PRIMARY) {
		// A compositor move can take the first click away from GTK's gesture.
		Press *last = g_object_get_data(G_OBJECT(view), "suite-first-press");
		if (last == NULL) {
			last = g_new0(Press, 1);
			g_object_set_data_full(G_OBJECT(view), "suite-first-press", last, g_free);
		}
		int time = 400, distance = 5;
		g_object_get(gtk_settings_get_default(), "gtk-double-click-time", &time, "gtk-double-click-distance", &distance, NULL);
		gint64 now = g_get_monotonic_time();
		double dx = x - last->x, dy = y - last->y;
		if (last->at == 0 || now - last->at > (gint64)time * 1000 || dx*dx + dy*dy > distance*distance) {
			*last = (Press){now, x, y};
			return;
		}
		last->at = 0;
	} else if (button != GDK_BUTTON_SECONDARY) {
		return;
	}
	double zoom = webkit_web_view_get_zoom_level(view);
	char *js = g_strdup_printf("(()=>{const el=document.elementFromPoint(%d,%d);return !!el && getComputedStyle(el).getPropertyValue('--wails-draggable').trim()==='drag'})()", (int)(x/zoom), (int)(y/zoom));
	webkit_web_view_evaluate_javascript(view, js, -1, "suite-titlebar", NULL, NULL, titlebar_action, gdk_event_ref(event));
	g_free(js);
}

static gboolean browser_input(GtkEventControllerLegacy *controller, GdkEvent *event, gpointer id) {
	GdkEventType type = gdk_event_get_event_type(event);
	if ((type != GDK_BUTTON_PRESS && type != GDK_BUTTON_RELEASE) || gdk_button_event_get_button(event) != GDK_BUTTON_PRIMARY) return FALSE;
	if (type == GDK_BUTTON_PRESS) {
		g_object_set_data_full(G_OBJECT(controller), "suite-down", gdk_event_ref(event), (GDestroyNotify)gdk_event_unref);
		suiteClearPress(GPOINTER_TO_UINT(id));
	} else {
		GdkEvent *down = g_object_steal_data(G_OBJECT(controller), "suite-down");
		if (down != NULL) {
			double x1, y1, x2, y2;
			GtkWidget *view = gtk_event_controller_get_widget(GTK_EVENT_CONTROLLER(controller));
			if (gdk_event_get_surface(down) == gdk_event_get_surface(event) &&
			    gdk_event_get_position(down, &x1, &y1) && gdk_event_get_position(event, &x2, &y2) &&
			    !gtk_drag_check_threshold(view, (int)x1, (int)y1, (int)x2, (int)y2)) {
				suitePress(GPOINTER_TO_UINT(id));
			}
			gdk_event_unref(down);
		}
	}
	return FALSE;
}

static void forget_press(WebKitWebView *view, WebKitLoadEvent event, GtkEventController *input) {
	if (event == WEBKIT_LOAD_STARTED) {
		g_object_set_data(G_OBJECT(input), "suite-down", NULL);
		suiteClearPress(GPOINTER_TO_UINT(g_object_get_data(G_OBJECT(view), "windowid")));
	}
}

static void view_disposed(gpointer id, GObject *view) { suiteClearPress(GPOINTER_TO_UINT(id)); }

static void first_load(WebKitWebView *view, WebKitLoadEvent event, gpointer id) {
	if (event != WEBKIT_LOAD_STARTED) return;
	g_signal_handlers_disconnect_by_func(view, first_load, id);
	suiteObserveProxyLifecycle(GPOINTER_TO_UINT(id), FALSE);
}

static void decorate_after_wails(GtkWindow *win) {
	if (gtk_window_get_decorated(win)) return;
	g_signal_handlers_disconnect_by_func(win, decorate_after_wails, win);
	gtk_window_set_decorated(win, TRUE);
}

static void decoration_changed(GtkSettings *settings, GParamSpec *property, WebKitWebView *view) {
	suiteGTKChromeChanged(GPOINTER_TO_UINT(g_object_get_data(G_OBJECT(view), "windowid")));
}

void suite_configure(WebKitWebView *view, GtkWindow *win, guint id, const char *proxy, char **languages, gboolean csd) {
	if (g_object_get_data(G_OBJECT(view), "suite-configured") != NULL) return;
	g_object_set_data(G_OBJECT(view), "suite-configured", GINT_TO_POINTER(1));
	gpointer key = GUINT_TO_POINTER(id);
	g_signal_connect(view, "load-changed", G_CALLBACK(first_load), key);
	if (proxy != NULL) {
		WebKitNetworkProxySettings *settings = webkit_network_proxy_settings_new(proxy, NULL);
		webkit_network_session_set_proxy_settings(webkit_web_view_get_network_session(view), WEBKIT_NETWORK_PROXY_MODE_CUSTOM, settings);
		webkit_network_proxy_settings_free(settings);
		suiteObserveProxyLifecycle(id, TRUE);
	}
	g_object_weak_ref(G_OBJECT(view), view_disposed, key);
	g_signal_connect(view, "decide-policy", G_CALLBACK(decide), key);
	g_signal_connect(view, "create", G_CALLBACK(create), NULL);
	GtkEventController *input = gtk_event_controller_legacy_new();
	gtk_event_controller_set_propagation_phase(input, GTK_PHASE_CAPTURE);
	g_signal_connect(input, "event", G_CALLBACK(browser_input), key);
	gtk_widget_add_controller(GTK_WIDGET(view), input);
	g_signal_connect_object(view, "load-changed", G_CALLBACK(forget_press), input, 0);

	if (languages == NULL) return;
	g_object_set_data(G_OBJECT(win), "suite-webview", view);
	WebKitWebContext *context = webkit_web_view_get_context(view);
	webkit_web_context_set_spell_checking_languages(context, (const char *const *)languages);
	webkit_web_context_set_spell_checking_enabled(context, TRUE);
	GtkGesture *click = gtk_gesture_click_new();
	gtk_gesture_single_set_button(GTK_GESTURE_SINGLE(click), 0);
	gtk_event_controller_set_propagation_phase(GTK_EVENT_CONTROLLER(click), GTK_PHASE_CAPTURE);
	g_signal_connect(click, "pressed", G_CALLBACK(pressed), view);
	gtk_widget_add_controller(GTK_WIDGET(view), GTK_EVENT_CONTROLLER(click));
	if (csd) {
		GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
		gtk_widget_set_visible(bar, FALSE);
		gtk_window_set_titlebar(win, bar);
		gtk_window_set_decorated(win, TRUE);
		g_signal_connect_swapped(win, "notify::decorated", G_CALLBACK(decorate_after_wails), win);
		g_object_set_data(G_OBJECT(view), "suite-csd", GINT_TO_POINTER(1));
		GtkSettings *settings = gtk_settings_get_default();
		if (settings != NULL) {
			g_signal_connect_object(settings, "notify::gtk-decoration-layout", G_CALLBACK(decoration_changed), view, 0);
			g_signal_connect_object(settings, "notify::gtk-titlebar-double-click", G_CALLBACK(decoration_changed), view, 0);
		}
	}
}

static void menu_choice(GSimpleAction *action, GVariant *parameter, gpointer token) {
	suiteMenuChoice((uintptr_t)token, g_object_get_data(G_OBJECT(action), "suite-choice"));
}

void suite_add_action(GSimpleActionGroup *group, GMenu *menu, const char *action_name, const char *id,
	const char *label, int checked, gboolean disabled, uintptr_t token) {
	GSimpleAction *action = checked < 0 ? g_simple_action_new(action_name, NULL) :
		g_simple_action_new_stateful(action_name, NULL, g_variant_new_boolean(checked));
	g_object_set_data_full(G_OBJECT(action), "suite-choice", g_strdup(id), g_free);
	g_simple_action_set_enabled(action, !disabled);
	g_signal_connect(action, "activate", G_CALLBACK(menu_choice), (gpointer)token);
	g_action_map_add_action(G_ACTION_MAP(group), G_ACTION(action));
	char *detailed = g_strconcat("suite-menu.", action_name, NULL);
	g_menu_append(menu, label, detailed);
	g_free(detailed);
	g_object_unref(action);
}

static gboolean menu_cleanup(gpointer data) {
	GtkWidget *popover = data;
	uintptr_t token = (uintptr_t)g_object_get_data(G_OBJECT(popover), "suite-menu-token");
	suiteMenuChoice(token, NULL);
	if (gtk_widget_get_parent(popover) != NULL) gtk_widget_unparent(popover);
	return G_SOURCE_REMOVE;
}

static void menu_closed(GtkPopover *popover) {
	// GTK may emit closed before activating the chosen action.
	if (g_object_get_data(G_OBJECT(popover), "suite-menu-closing") != NULL) return;
	g_object_set_data(G_OBJECT(popover), "suite-menu-closing", GINT_TO_POINTER(1));
	g_idle_add_full(G_PRIORITY_DEFAULT_IDLE, menu_cleanup, g_object_ref(popover), g_object_unref);
}

GtkPopover *suite_popup(GtkWindow *win, GMenu *menu, GSimpleActionGroup *actions, int x, int y, uintptr_t token) {
	GtkWidget *anchor = g_object_get_data(G_OBJECT(win), "suite-webview");
	if (anchor == NULL || !gtk_widget_get_mapped(anchor)) return NULL;
	GtkWidget *widget = gtk_popover_menu_new_from_model(G_MENU_MODEL(menu));
	GtkPopover *popover = GTK_POPOVER(widget);
	gtk_widget_insert_action_group(widget, "suite-menu", G_ACTION_GROUP(actions));
	gtk_widget_set_parent(widget, anchor);
	gtk_popover_set_pointing_to(popover, &(GdkRectangle){x, y, 1, 1});
	gtk_popover_set_has_arrow(popover, FALSE);
	gtk_widget_set_halign(widget, GTK_ALIGN_START);
	g_object_set_data(G_OBJECT(widget), "suite-menu-token", (gpointer)token);
	g_signal_connect(popover, "closed", G_CALLBACK(menu_closed), NULL);
	gtk_popover_popup(popover);
	return g_object_ref(popover);
}

void suite_close_popup(GtkPopover *popover) {
	gtk_popover_popdown(popover);
	menu_closed(popover);
	g_object_unref(popover);
}
