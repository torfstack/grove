//go:build grove_desktop && grove_sync && !grove_preview

package main

import (
	"context"
	"errors"

	"github.com/torfstack/grove/internal/desktop"
)

const syncEnabled = true
const appName = "Grove"
const folderOpener = "/usr/bin/open"

func (d *Desktop) Start(ctx context.Context, req desktop.Request) error {
	if req.AtLogin {
		return errors.New("start at login is unavailable")
	}
	path, err := d.setup.ReviewDestination(req.Destination)
	if err != nil {
		return err
	}
	req.Destination = path
	return d.setupResult(ctx, d.setup.Start(ctx, req))
}

func (d *Desktop) Retry(ctx context.Context) error {
	return d.setupResult(ctx, d.setup.Retry(ctx))
}

func (d *Desktop) setupResult(ctx context.Context, err error) error {
	if errors.Is(err, desktop.ErrManualLoad) && d.setup.NeedsManualLoad(ctx, d.setup.Status(ctx)) {
		return nil
	}
	return err
}
