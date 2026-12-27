package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
)

type folderDrive struct {
	drive.SyncMutationAPI
	child     bool
	failAfter int
}

func (d *folderDrive) Get(_ context.Context, id string) (drive.File, error) {
	parent := "my-drive"
	if id == "child" {
		parent = "folder"
	}
	return drive.File{ID: id, Name: id, MIMEType: drive.FolderMIME, OwnedByMe: true, Version: "1", ModifiedTime: "2026-01-02T00:00:00Z", Parents: []string{parent}}, nil
}

func (d *folderDrive) List(ctx context.Context, query, _ string) (drive.Page, error) {
	if d.failAfter > 0 {
		d.failAfter--
		if d.failAfter == 0 {
			return drive.Page{}, errors.New("offline")
		}
	}
	var id string
	if query == drive.ChildrenQuery("my-drive") {
		id = "folder"
	} else if query == drive.ChildrenQuery("folder") && d.child {
		id = "child"
	} else {
		return drive.Page{}, nil
	}
	f, err := d.Get(ctx, id)
	return drive.Page{Files: []drive.File{f}}, err
}

func TestDesktopConflictReview(t *testing.T) {
	s, m, profile, req := desktopFixture(t)
	remote := &folderDrive{}
	s.engine.OpenAPI = func(context.Context, string, string) (drive.API, func() error, error) {
		return remote, func() error { return nil }, nil
	}
	opts := profileOptions(record{ProfileDir: profile, Request: req}, s.token(record{}))
	ctx := t.Context()
	if _, err := s.engine.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(req.Destination, "folder")); err != nil {
		t.Fatal(err)
	}
	remote.child = true
	opts.TwoWay = true
	if _, err := s.engine.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	reviews, err := s.Conflicts(ctx)
	if err != nil || len(reviews) != 1 || !reviews[0].Deletion || len(reviews[0].DrivePaths) != 2 {
		t.Fatalf("review %+v %v", reviews, err)
	}
	detail := reviews[0].Detail
	choice := &Resolution{ID: detail.ID, Side: "cloud", Ordinal: 1, Confirmed: true}
	resolve := func() error { return s.Change(ctx, Change{Action: "resolve", Resolution: choice}) }
	if resolve() == nil {
		t.Fatal("allowed download-only resolution")
	}
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Mode = daemon.ModeTwoWay
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	if err := s.Change(ctx, Change{Action: "pause"}); err != nil {
		t.Fatal(err)
	}
	if resolve() == nil {
		t.Fatal("resolved during pause")
	}
	if err := s.Change(ctx, Change{Action: "resume"}); err != nil {
		t.Fatal(err)
	}
	guard, err := cfg.LockSettings()
	if err != nil {
		t.Fatal(err)
	}
	if resolve() == nil {
		t.Fatal("resolved during daemon attempt")
	}
	if err := guard.Close(); err != nil {
		t.Fatal(err)
	}
	choice.Confirmed = false
	if resolve() == nil {
		t.Fatal("unconfirmed resolution")
	}
	choice.Confirmed = true
	remote.child = false
	if resolve() == nil {
		t.Fatal("stale tree accepted")
	}
	remote.child = true
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.Change(canceled, Change{Action: "resolve", Resolution: choice}); err == nil {
		t.Fatal("accepted canceled request")
	}
	if got := s.Status(ctx).Sync.Profile; got == nil || got.ConflictCount != 1 {
		t.Fatal("conflict lost")
	}
	// Fail the second scan, after the restoration decision was persisted.
	remote.failAfter = 4
	if resolve() == nil {
		t.Fatal("interruption ignored")
	}
	if got := s.Status(ctx).Sync.Profile; got == nil || got.PopulationComplete {
		t.Fatal("missing recovery state")
	}
	if err := s.Change(ctx, Change{Action: "restore"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Status(ctx).Sync.Profile; got == nil || !got.PopulationComplete || got.ConflictCount != 0 {
		t.Fatal("stale status")
	}
	if _, err := os.Stat(filepath.Join(req.Destination, "folder", "child")); err != nil {
		t.Fatal(err)
	}
	if resolve() == nil {
		t.Fatal("accepted repeated resolution")
	}
}
