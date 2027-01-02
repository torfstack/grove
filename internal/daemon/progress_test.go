package daemon

import (
	"context"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestTransferSnapshots(t *testing.T) {
	var m transferMeter
	var service syncengine.Service
	m.attach(&service)
	service.Transfers.DownloadBytes(99)
	plan := syncengine.TransferPlan{Files: syncengine.PendingTransfers{Downloads: 4, Uploads: 1}, DownloadBytes: 512, UploadBytes: 18}
	service.BeginTransfers(plan)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { service.Transfers.DownloadBytes(64) })
	}
	wg.Wait()
	service.Progress(syncengine.PendingTransfers{Downloads: 3, Uploads: 1})
	first := m.snapshot(m.last.Add(2 * time.Second))
	if first.Downloads.Bytes != 256 || first.Downloads.Rate != 128 || first.Downloads.Total != 512 || first.Downloads.Files != 4 || first.Pending.Downloads != 3 || first.Uploads.Bytes != 0 {
		t.Fatalf("first sample %+v", first)
	}
	if stalled := m.snapshot(m.last.Add(time.Second)); stalled.Downloads.Rate != 0 {
		t.Fatalf("stale rate %+v", stalled)
	}
	service.Transfers.UploadBytes(18)
	if next := m.snapshot(m.last.Add(time.Second)); next.Uploads.Bytes != 18 || next.Pending.Uploads != 1 {
		t.Fatalf("unconfirmed upload %+v", next)
	}
	service.BeginTransfers(plan)
	if next := m.snapshot(m.last.Add(time.Second)); next.Uploads.Bytes != 0 || next.Downloads.Bytes != 0 || next.Pending != plan.Files {
		t.Fatalf("stale bytes after replan %+v", next)
	}
}

type slowDownload struct {
	drive.API
	file drive.File
}

func (d slowDownload) Get(_ context.Context, id string) (drive.File, error) {
	if id == "root" {
		return drive.File{ID: id, Name: "root", MIMEType: drive.FolderMIME, OwnedByMe: true}, nil
	}
	return d.file, nil
}

func (d slowDownload) List(context.Context, string, string) (drive.Page, error) {
	return drive.Page{Files: []drive.File{d.file}}, nil
}

func (d slowDownload) Download(_ context.Context, _ string, dst io.Writer) error {
	time.Sleep(2500 * time.Millisecond)
	_, err := io.WriteString(dst, "abc")
	return err
}

func daemonProfile(t *testing.T) (string, syncengine.Binding) {
	t.Helper()
	tempDir := func() string {
		t.Helper()
		dir, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return dir
	}
	profile := tempDir()
	binding := syncengine.Binding{RemoteRoot: "root", LocalDir: tempDir(), TokenFile: filepath.Join(tempDir(), "token.json")}
	if err := privatefs.WriteJSON(filepath.Join(profile, "state.json"), syncengine.State{Version: 2, Binding: binding, PopulationComplete: true}); err != nil {
		t.Fatal(err)
	}
	return profile, binding
}

func TestDesktopProgressDuringSync(t *testing.T) {
	profile, binding := daemonProfile(t)
	service := syncengine.Service{RegistryDir: t.TempDir(), OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		file := drive.File{ID: "file", Name: "example.txt", MIMEType: "text/plain", Version: "1", ModifiedTime: "2026-01-01T00:00:00Z", HeadRevisionID: "rev", OwnedByMe: true, CanDownload: true, HasSize: true, Size: 3, MD5: "900150983cd24fb0d6963f7d28e17f72", Parents: []string{"root"}}
		return slowDownload{file: file}, func() error { return nil }, nil
	}}
	synctest.Test(t, func(t *testing.T) {
		stamp := time.Now().UTC()
		r := Record{Version: 1, SessionID: "fixture", Mode: ModeDownload, Interval: time.Minute, Phase: "syncing", Outcome: "never", UpdatedAt: stamp, AttemptStartedAt: &stamp}
		job := scheduledJob{cfg: &Config{ProfileDir: profile, Desktop: true, Mode: ModeDownload}, binding: binding, service: service, r: &r}
		writes := 0
		job.save = func(phase string) error {
			writes++
			if phase != "syncing" || writes == 1 {
				return recordError()
			}
			return SaveRecord(profile, r)
		}
		result, err := job.runSync(t.Context())
		if err != nil || result.Downloaded != 1 || writes != 2 {
			t.Fatalf("sync %+v with %d writes: %v", result, writes, err)
		}
		got, err := LoadRecord(profile)
		if err != nil || got.Transfers == nil || got.Transfers.Downloads.Total != 3 || got.Pending.Downloads != 1 {
			t.Fatalf("progress on disk %+v: %v", got, err)
		}
		recordAttempt(&r, result, nil, nil)
		if r.Transfers != nil || r.Pending != nil {
			t.Fatal("progress survived completion")
		}
	})
}
