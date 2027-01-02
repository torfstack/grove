//go:build (linux && grove_desktop) || (darwin && (grove_preview || grove_desktop))

package main

import (
	"embed"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed assets/*
var assets embed.FS

//go:embed launcher.png
var launcherIcon []byte

func companionWindow(title string, visible bool) application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title: title, URL: "/", Width: 460, Height: 560, MinWidth: 420, MinHeight: 440,
		Hidden: !visible,
	}
}
