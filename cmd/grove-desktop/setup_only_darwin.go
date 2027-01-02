//go:build grove_desktop && !grove_preview && !grove_sync

package main

import "github.com/wailsapp/wails/v3/pkg/application"

const syncEnabled = false
const appName = "Grove Setup"

func (d *Desktop) attach(opts application.Options, window application.WebviewWindowOptions, smoke bool, ready func()) {
	d.app = application.New(opts)
	if smoke {
		d.app.Event.On("setup-ready", func(*application.CustomEvent) { ready() })
	}
	d.app.Window.NewWithOptions(window)
}
