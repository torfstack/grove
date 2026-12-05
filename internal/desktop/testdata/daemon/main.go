package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

type emptyDrive struct{ drive.API }

func (emptyDrive) Get(_ context.Context, id string) (drive.File, error) {
	return drive.File{ID: id, MIMEType: drive.FolderMIME, OwnedByMe: true}, nil
}

func (emptyDrive) List(context.Context, string, string) (drive.Page, error) {
	return drive.Page{}, nil
}

type fixtureClock struct{}

func (fixtureClock) Now() time.Time { return time.Now() }
func (fixtureClock) Wait(ctx context.Context, _ time.Duration) error {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func main() {
	if len(os.Args) != 3 || os.Args[1] != "--config" {
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	engine := syncengine.Service{
		OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
			return emptyDrive{}, func() error { return nil }, nil
		},
	}
	if err := daemon.Run(ctx, os.Args[2], daemon.Dependencies{
		InspectProfile: engine.InspectProfile, RunExisting: func(ctx context.Context, profile string, binding syncengine.Binding, twoWay bool) (syncengine.Result, error) {
			cfg, err := daemon.LoadConfig(os.Args[2])
			if err != nil {
				return syncengine.Result{}, err
			}
			worker := engine
			worker.RegistryDir = cfg.RegistryDir
			return worker.RunExisting(ctx, profile, binding, twoWay)
		}, Clock: fixtureClock{},
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
