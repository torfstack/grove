package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/privatefs"
)

func TestPrepareDownloadProfile(t *testing.T) {
	ctx := context.Background()
	service, opts, remote := httpService(t)
	opts.InitialFolderIDs = []string{"folder"}
	remote.failDownloadID = "a"
	if err := service.PrepareDownload(ctx, opts); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, opts)
	if state.PopulationComplete || state.Selection == nil || state.Selection.Subtrees["folder"].Phase != "pending" {
		t.Fatalf("unexpected prepared profile: %+v", state)
	}
	if err := service.PrepareDownload(ctx, opts); err != nil {
		t.Fatalf("repeat setup: %v", err)
	}
	different := opts
	different.InitialFolderIDs = nil
	if err := service.PrepareDownload(ctx, different); err == nil {
		t.Fatal("accepted a different selection")
	}
	lease, err := privatefs.AcquireLease(filepath.Join(opts.ProfileDir, "daemon.lock"))
	if err != nil {
		t.Fatal(err)
	}
	prepareErr := service.PrepareDownload(ctx, opts)
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(prepareErr, privatefs.ErrLocked) {
		t.Fatalf("prepare with daemon lease: %v", prepareErr)
	}
	if _, err := service.RunExisting(ctx, opts.ProfileDir, state.Binding, false); err == nil {
		t.Fatal("expected interrupted download")
	}
	remote.failDownloadID = ""
	if _, err := service.RunExisting(ctx, opts.ProfileDir, state.Binding, false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(opts.LocalDir, "old", "a")); err != nil || string(data) != "old" {
		t.Fatalf("selected file = %q, error = %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(opts.LocalDir, "b")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("excluded file stat = %v", err)
	}
}

func TestPrepareRejectsUnverifiedSelection(t *testing.T) {
	service, opts, _ := httpService(t)
	opts.InitialFolderIDs = []string{"missing"}
	if err := service.PrepareDownload(context.Background(), opts); err == nil {
		t.Fatal("accepted missing folder")
	}
	if _, err := os.Stat(filepath.Join(opts.ProfileDir, "state.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed setup persisted a profile: %v", err)
	}
}

func TestPrepareFailureDoesNotReserveDestination(t *testing.T) {
	service, opts, _ := httpService(t)
	ctx := context.Background()
	opts.InitialFolderIDs = []string{"missing"}
	if err := service.PrepareDownload(ctx, opts); err == nil {
		t.Fatal("expected invalid selection error")
	}
	opts.ProfileDir += "-other"
	opts.InitialFolderIDs = []string{"folder"}
	if err := service.PrepareDownload(ctx, opts); err != nil {
		t.Fatalf("failed preparation reserved the destination: %v", err)
	}
}
