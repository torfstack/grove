//go:build grove_desktop && (linux || (darwin && grove_sync && !grove_preview))

package main

import (
	"context"
	"errors"
	"os/exec"
	"time"

	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
)

func (d *Desktop) Account(ctx context.Context) (desktop.Account, error) { return d.setup.Account(ctx) }
func (d *Desktop) Change(ctx context.Context, key string, c desktop.Change) error {
	return d.setup.ChangeForConnection(ctx, key, c)
}
func (d *Desktop) Ignore(ctx context.Context, draft *string) (syncengine.IgnorePreview, error) {
	return d.setup.Ignore(ctx, draft)
}
func (d *Desktop) Shortcuts(ctx context.Context) ([]syncengine.ShortcutChoice, error) {
	return d.setup.Shortcuts(ctx)
}
func (d *Desktop) Folders(ctx context.Context) (desktop.FolderSettings, error) {
	return d.setup.Folders(ctx)
}

func (d *Desktop) Conflicts(ctx context.Context) ([]desktop.ConflictReview, error) {
	return d.setup.Conflicts(ctx)
}

func (d *Desktop) Activity(key string) ([]syncengine.Activity, error) {
	return d.setup.ActivityForConnection(key)
}

func (d *Desktop) BrowseShared(ctx context.Context, key string, trail []string) ([]syncengine.SharedItem, error) {
	return d.setup.BrowseShared(ctx, key, trail)
}
func (d *Desktop) PreviewShared(ctx context.Context, key string, trail []string) (syncengine.SharedPreview, error) {
	return d.setup.PreviewShared(ctx, key, trail)
}
func (d *Desktop) OpenShared(ctx context.Context, key string, trail []string) error {
	return d.setup.OpenShared(ctx, key, trail, "", browser.Open)
}
func (d *Desktop) OpenSharedLocal(ctx context.Context, key, choice string) error {
	if choice == "" {
		return errOpenFolder
	}
	return d.setup.OpenShared(ctx, key, nil, choice, func(ctx context.Context, path string) error {
		cmd, err := launchFolder(ctx, path)
		if err != nil {
			return err
		}
		return awaitFolderLaunch(cmd)
	})
}

func (d *Desktop) OpenShortcut(ctx context.Context, key, shortcut string) error {
	return d.setup.OpenShortcut(ctx, key, shortcut, browser.Open)
}
func (d *Desktop) OpenFolder(ctx context.Context, key string) error {
	var cmd *exec.Cmd
	err := d.setup.OpenFolder(ctx, key, func(ctx context.Context, path string) (err error) {
		cmd, err = launchFolder(ctx, path)
		return err
	})
	if cmd == nil {
		return err
	}
	return errors.Join(err, awaitFolderLaunch(cmd))
}

var errOpenFolder = errors.New("cannot open the local sync folder")

func launchFolder(ctx context.Context, path string) (*exec.Cmd, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), folderOpener, path)
	if err := cmd.Start(); err != nil {
		return nil, errOpenFolder
	}
	return cmd, nil
}

func awaitFolderLaunch(cmd *exec.Cmd) error {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	// xdg-open can run the file manager in the foreground.
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			return errOpenFolder
		}
	case <-timer.C:
	}
	return nil
}

func (d *Desktop) ExportDiagnostics(ctx context.Context) (string, error) {
	return d.setup.ExportDiagnostics(ctx)
}
