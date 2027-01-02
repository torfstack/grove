//go:build (linux || darwin) && grove_desktop && !grove_preview

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/syncengine"
)

func configuredClient(override, installed string) string {
	if override != "" {
		return override
	}
	if _, err := os.Lstat(installed); errors.Is(err, os.ErrNotExist) {
		return ""
	}
	return installed
}

func (d *Desktop) SignIn(ctx context.Context, twoWay, chooseFile bool) (bool, error) {
	path := d.clientPath
	if chooseFile {
		selected, err := d.app.Dialog.OpenFile().SetTitle("Choose Google desktop OAuth client JSON").
			AddFilter("JSON files", "*.json").PromptForSingleSelection()
		if err != nil || selected == "" {
			return false, err
		}
		path = selected
	} else {
		info, err := os.Stat(path)
		if !filepath.IsAbs(path) || err != nil || !info.Mode().IsRegular() {
			//nolint:staticcheck // Wails displays this complete message directly to the user.
			return false, errors.New("Google sign-in is not configured correctly. Choose a Google desktop client file or contact the package provider.")
		}
	}
	if err := d.setup.SignIn(ctx, path, twoWay); err != nil {
		return false, err
	}
	return true, nil
}

func (d *Desktop) chooseDestination() (string, error) {
	return d.app.Dialog.OpenFile().SetTitle("Choose an empty sync folder").
		CanChooseDirectories(true).CanCreateDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
}

func (d *Desktop) Browse(ctx context.Context) (syncengine.FolderTree, error) {
	return d.setup.Browse(ctx)
}
