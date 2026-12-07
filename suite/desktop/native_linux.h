#include <gtk/gtk.h>
#include <webkit/webkit.h>
#include <stdint.h>

gboolean suite_install(const char *app_id);
void suite_uninstall(void);
void suite_configure(WebKitWebView *, GtkWindow *, guint, const char *, char **, gboolean);
char *suite_layout(void);
char *suite_click_setting(void);
void suite_window_menu(GtkWindow *);
GtkPopover *suite_popup(GtkWindow *, GMenu *, GSimpleActionGroup *, int x, int y, uintptr_t token);
void suite_add_action(GSimpleActionGroup *, GMenu *, const char *, const char *, const char *, int, gboolean, uintptr_t);
void suite_close_popup(GtkPopover *);
