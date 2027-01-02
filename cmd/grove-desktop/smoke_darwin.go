//go:build grove_preview

package main

import (
	_ "embed"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed smoke.js
var smokeScript string

func configureSmoke(app *application.App, window *application.WebviewWindowOptions) {
	window.JS = smokeScript
	app.Event.On("preview-passed", func(*application.CustomEvent) {
		fmt.Println("Grove preview navigation passed")
		app.Quit()
	})
}
