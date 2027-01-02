//go:build grove_desktop && grove_sync && !grove_preview

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"time"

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

func (d *Desktop) Disconnect(ctx context.Context, reviewed desktop.Account, confirmed bool) error {
	return d.setup.Disconnect(ctx, reviewed, confirmed)
}
func (d *Desktop) Reset(ctx context.Context, reviewed desktop.Account, confirmed bool) error {
	return d.setup.Reset(ctx, reviewed, confirmed)
}

func (d *Desktop) OpenOtherAccount(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	binary, err := os.Executable()
	if err != nil {
		return errors.New("cannot locate Grove")
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), binary, "--account", strconv.Itoa(3-d.number))
	failure := errors.New("cannot open the other account")
	if err := cmd.Start(); err != nil {
		return failure
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return failure
		}
	case <-time.After(250 * time.Millisecond):
	}
	return nil
}
