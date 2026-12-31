//go:build linux && grove_desktop

package main

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <webkit/webkit.h>

static gboolean disable_scroll_animation(GtkWidget *widget) {
	if (WEBKIT_IS_WEB_VIEW(widget)) {
		WebKitSettings *settings = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(widget));
		webkit_settings_set_enable_smooth_scrolling(settings, FALSE);
		return !webkit_settings_get_enable_smooth_scrolling(settings);
	}
	for (GtkWidget *child = gtk_widget_get_first_child(widget); child; child = gtk_widget_get_next_sibling(child)) {
		if (disable_scroll_animation(child)) return TRUE;
	}
	return FALSE;
}
*/
import "C"

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails exposes the GTK window but not its WebKit settings. Run on the GTK thread.
func configureScrolling(window *application.WebviewWindow) {
	if native := window.NativeWindow(); native != nil && C.disable_scroll_animation((*C.GtkWidget)(native)) == 0 {
		log.Print("Grove could not disable WebKit scroll animation")
	}
}
