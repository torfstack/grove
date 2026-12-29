package syncengine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

func TestActivityDownloadAndRetry(t *testing.T) {
	t.Run("default", func(t *testing.T) { checkActivityRetry(t, false) })
	t.Run("named", func(t *testing.T) { checkActivityRetry(t, true) })
}

func checkActivityRetry(t *testing.T, named bool) {
	s, opts, remote := httpService(t)
	if named {
		open := s.OpenAPI
		s.OpenAPI = func(ctx context.Context, token, access string) (drive.API, func() error, error) {
			api, closeSession, err := open(ctx, token, access)
			return struct{ drive.API }{api}, closeSession, err
		}
	}
	s.RecordActivity = true
	remote.failDownloadID = "a"
	if _, err := s.Run(t.Context(), opts); err == nil {
		t.Fatal("expected transfer failure")
	}
	rows, err := RecentActivity(opts.ProfileDir)
	if err != nil || len(rows) == 0 || rows[0].Path != "old/a" || rows[0].Outcome != "failed" {
		t.Fatalf("failure %+v %v", rows, err)
	}
	remote.failDownloadID = ""
	summary, err := s.InspectProfile(t.Context(), opts.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := s.RunExisting(t.Context(), opts.ProfileDir, summary.Binding, false); err != nil {
			t.Fatal(err)
		}
	}
	rows, err = RecentActivity(opts.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for i, a := range rows {
		if i > 0 && a.Time.After(rows[i-1].Time) {
			t.Fatal("out of order")
		}
		if a.Path == "old/a" {
			got[a.Direction+"/"+a.Outcome+"/"+a.Reason] = true
		}
	}
	if named && !summary.RecoveryPending || got["recovery/completed/"] != summary.RecoveryPending {
		t.Fatalf("recovery activity disagrees with pending work: %+v", rows)
	}
	for _, want := range []string{"download/failed/unverified", "download/completed/", "sync/skipped/unchanged"} {
		if !got[want] {
			t.Fatalf("missing %s in %+v", want, rows)
		}
	}
}

func TestActivityInterruptionAndPrivacy(t *testing.T) {
	profile := t.TempDir()
	lock, err := privatefs.AcquireLease(filepath.Join(profile, "profile.lock"))
	if err != nil {
		t.Fatal(err)
	}
	log := openActivity(profile, true)
	op := Operation{Kind: OpCreate, Local: LocalEntry{Path: "doc.txt", Kind: "file", SHA256: "private-hash"}}
	op.Entry.Remote.ID = "private-drive-id"
	done := log.begin(fileActivity(op))
	assertOutcome := func(want string) {
		t.Helper()
		rows, err := RecentActivity(profile)
		if err != nil || len(rows) == 0 || rows[0].Outcome != want || rows[0].Direction != "upload" || rows[0].Path != "doc.txt" {
			t.Fatalf("want %s, got %+v %v", want, rows, err)
		}
	}
	assertOutcome("pending")
	done(errors.New("private-token file content"), false)
	assertOutcome("failed")
	done = log.begin(fileActivity(op))
	done(context.Canceled, false)
	assertOutcome("interrupted")
	log.begin(fileActivity(op))
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	assertOutcome("interrupted")
	path := filepath.Join(profile, "activity.json")
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "private-") || strings.Contains(string(data), "file content") {
		t.Fatal("unexpected history data")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("history is not private")
	}
	if rows, err := RecentActivity(t.TempDir()); err != nil || len(rows) != 0 {
		t.Fatal("profile histories mixed")
	}
}

func TestActivityRetention(t *testing.T) {
	profile := t.TempDir()
	l := openActivity(profile, true)
	for i := range maxEvents + 2 {
		a := fileActivity(Operation{Kind: OpDownload, Entry: Entry{Path: fmt.Sprint(i)}})
		done := l.begin(a)
		done(nil, false)
	}
	for i := range maxSkips * 3 {
		l.begin(fileActivity(Operation{Kind: OpSkip, Entry: Entry{Path: fmt.Sprint(i)}}))
	}
	l.flush()
	h, err := readHistory(profile)
	if err != nil || len(h.Events) != maxEvents || len(h.Skips) != maxSkips || h.Events[0].Path != "2" {
		t.Fatal("history exceeded retention or lost transfers")
	}
}

func TestInvalidHistoryDoesNotBlockSync(t *testing.T) {
	s, opts, _ := httpService(t)
	s.RecordActivity = true
	if err := os.MkdirAll(opts.ProfileDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(opts.ProfileDir, "activity.json")
	if err := os.WriteFile(path, []byte(`{"events":[{"path":"../escape"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	if _, err := RecentActivity(opts.ProfileDir); err == nil {
		t.Fatal("malformed history exposed or overwritten")
	}
}
