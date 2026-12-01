//go:build linux && grove_desktop

package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/oauth2/google"
)

//go:embed assets/*
var assets embed.FS

type Desktop struct {
	setup *desktop.Setup
	app   *application.App
}

func (d *Desktop) SignIn(ctx context.Context) (bool, error) {
	path, err := d.app.Dialog.OpenFile().SetTitle("Choose Google desktop OAuth client JSON").
		AddFilter("JSON files", "*.json").PromptForSingleSelection()
	if err != nil || path == "" {
		return false, err
	}
	if err := d.setup.SignIn(ctx, path); err != nil {
		return false, err
	}
	return true, nil
}

func (d *Desktop) Destination() (string, error) {
	return d.app.Dialog.OpenFile().SetTitle("Choose an empty sync folder").
		CanChooseDirectories(true).CanCreateDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
}

func (d *Desktop) Browse(ctx context.Context) (syncengine.FolderTree, error) {
	return d.setup.Browse(ctx)
}

func (d *Desktop) Start(ctx context.Context, req desktop.Request) error {
	return d.setup.Start(ctx, req)
}
func (d *Desktop) Retry(ctx context.Context) error           { return d.setup.Retry(ctx) }
func (d *Desktop) Status(ctx context.Context) desktop.Status { return d.setup.Status(ctx) }

func main() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("Cannot determine the user configuration directory")
	}
	binary, err := os.Executable()
	if err != nil {
		log.Fatal("Cannot resolve the desktop application location")
	}
	manager, err := desktop.NewSystemd(dir, filepath.Join(filepath.Dir(binary), "groved"))
	if err != nil {
		log.Fatal(err)
	}
	setup, err := desktop.New(filepath.Join(dir, "grove", "desktop"), auth.Service{
		Flow: auth.Flow{Endpoint: google.Endpoint, OpenBrowser: browser.Open, RequireBrowser: true},
	}, syncengine.Service{}, manager)
	if err != nil {
		log.Fatal(err)
	}
	service := &Desktop{setup: setup}
	service.app = application.New(application.Options{
		Name:     "Grove",
		Services: []application.Service{application.NewService(service)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
	})
	service.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Grove", URL: "/", Width: 760, Height: 650, MinWidth: 420, MinHeight: 440,
	})
	if err := service.app.Run(); err != nil {
		log.Fatal(err)
	}
}
