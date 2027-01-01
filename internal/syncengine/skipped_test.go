package syncengine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

func TestDownloadOmissions(t *testing.T) {
	service, opts, remote := httpService(t)
	ctx := t.Context()
	service.SkipUnsupportedDownloads = true
	remote.put("hidden", "blocked", "folder", "secret")
	blocked := remote.files["hidden"]
	blocked.CanDownload = false
	remote.files["hidden"] = blocked
	remote.files["form"] = drive.File{ID: "form", Name: "Survey", Parents: []string{"root"}, OwnedByMe: true, MIMEType: "application/vnd.google-apps.form"}
	want := []SkippedFile{{Path: "Survey", Reason: "form"}, {Path: "old/blocked", Reason: "permission"}}
	if err := service.PrepareDownload(ctx, opts); err != nil {
		t.Fatal(err)
	}
	summary, err := service.InspectProfile(ctx, opts.ProfileDir)
	if err != nil || !slices.Equal(summary.SkippedFiles, want) {
		t.Fatalf("preparation %+v: %v", summary.SkippedFiles, err)
	}
	run := func(twoWay bool) error {
		_, err := service.RunExisting(ctx, opts.ProfileDir, summary.Binding, twoWay)
		return err
	}
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if remote.downloads != 2 || remote.mutations != 0 {
		t.Fatalf("downloads %d, mutations %d", remote.downloads, remote.mutations)
	}
	for _, item := range want {
		if _, err := os.Stat(filepath.Join(opts.LocalDir, item.Path)); !os.IsNotExist(err) {
			t.Fatalf("unexpected skipped file: %v", err)
		}
	}
	if err := run(true); err == nil || remote.mutations != 0 {
		t.Fatalf("two-way accepted unsupported files: %v", err)
	}
	remote.incomplete = true
	delete(remote.files, "form")
	if err := run(false); err == nil {
		t.Fatal("accepted incomplete scan")
	}
	if got, err := service.InspectProfile(ctx, opts.ProfileDir); err != nil || !slices.Equal(got.SkippedFiles, want) {
		t.Fatalf("incomplete scan changed warning %+v: %v", got.SkippedFiles, err)
	}
	remote.incomplete = false
	blocked.CanDownload = true
	remote.files["hidden"] = blocked
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if got, err := service.InspectProfile(ctx, opts.ProfileDir); err != nil || len(got.SkippedFiles) != 0 || remote.downloads != 3 {
		t.Fatalf("supported file not restored %+v: %v", got.SkippedFiles, err)
	}
}

func TestUnavailableTrackedFile(t *testing.T) {
	service, opts, remote := httpService(t)
	service.SkipUnsupportedDownloads = true
	run := func() error { _, err := service.Run(t.Context(), opts); return err }
	if err := run(); err != nil {
		t.Fatal(err)
	}
	remote.put("a", "a", "folder", "changed")
	remote.put("new", "new", "root", "new")
	f := remote.files["a"]
	f.MD5 = ""
	remote.files["a"] = f
	if err := run(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(opts.LocalDir, "old", "a")
	if got, err := os.ReadFile(path); err != nil || string(got) != "old" || remote.downloads != 3 {
		t.Fatalf("did not preserve previous copy: %q, %v", got, err)
	}
	f.Name = "moved"
	remote.files["a"] = f
	if err := run(); err == nil {
		t.Fatal("accepted unverified move")
	}
	f.Name = "a"
	remote.files["a"] = f
	if err := os.WriteFile(path, []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("ignored local edit under skipped file")
	}
}

func TestSkippedFilesStillRequireSafeListing(t *testing.T) {
	for _, change := range []func(*drive.File){
		func(f *drive.File) { f.Name = "../unsafe" },
		func(f *drive.File) { f.Name = "b" },
		func(f *drive.File) { f.OwnedByMe = false },
		func(f *drive.File) { f.ID = "b" },
		func(f *drive.File) { f.Parents = nil },
		func(f *drive.File) { f.DriveID = "shared" },
		func(f *drive.File) { f.Trashed = true },
	} {
		a := tree()
		a.children[0].CanDownload = false
		change(&a.children[0])
		if _, err := (State{}).scanForRun(t.Context(), a, "root", true); err == nil {
			t.Fatal("unsafe or ambiguous item skipped")
		}
	}
}

func TestDownloadIssueReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		change func(*drive.File)
	}{
		{"shortcut", func(f *drive.File) { f.MIMEType = "application/vnd.google-apps.shortcut" }},
		{"form", func(f *drive.File) { f.MIMEType = "application/vnd.google-apps.form" }},
		{"drawing", func(f *drive.File) { f.MIMEType = "application/vnd.google-apps.drawing" }},
		{"google-file", func(f *drive.File) { f.MIMEType = "application/vnd.google-apps.other" }},
		{"permission", func(f *drive.File) { f.CanDownload = false }},
		{"checksum", func(f *drive.File) { f.MD5 = "invalid" }},
		{"size", func(f *drive.File) { f.HasSize = false }},
		{"version", func(f *drive.File) { f.Version = "" }},
		{"type", func(f *drive.File) { f.MIMEType = "" }},
	} {
		a := tree()
		tc.change(&a.children[0])
		got, err := (State{}).scanForRun(t.Context(), a, "root", true)
		if err != nil || len(got.Entries) != 1 || len(got.skipped) != 1 || !got.skipped[0].valid() || got.skipped[0].Reason != tc.reason {
			t.Errorf("%s: skipped %+v, %v", tc.reason, got.skipped, err)
		}
	}
}

func TestDownloadExclusions(t *testing.T) {
	s, opts, api := httpService(t)
	s.SkipUnsupportedDownloads = true
	api.put("drawing", "diagram", "folder", "")
	item := api.files["drawing"]
	item.MIMEType = "application/vnd.google-apps.drawing"
	api.files[item.ID] = item
	if _, err := s.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	if err := s.ReplaceManagedSelection(t.Context(), opts.ProfileDir, nil, []string{"folder"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	if got := testProfileState(t, opts); len(got.SkippedFiles) != 1 {
		t.Fatal("selection lost warning")
	}
	applyIgnore(t, s, opts, "old/diagram")
	if _, err := s.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	if got := testProfileState(t, opts); len(got.SkippedFiles) != 0 {
		t.Fatal("excluded item still reported")
	}
}

func TestSkippedIdentityCannotCompletePendingDownload(t *testing.T) {
	a := tree()
	entry := Entry{Path: "a", Remote: a.children[0]}
	a.children[0].CanDownload = false
	snapshot, err := (State{}).scanForRun(t.Context(), a, "root", true)
	if err != nil {
		t.Fatal(err)
	}
	if validatePendingRemote(snapshot, &Pending{Entry: entry}) == nil {
		t.Fatal("skipped entry accepted for pending download")
	}
	if _, err := BuildTwoWayPlan(snapshot, nil, State{}); err == nil {
		t.Fatal("skipped entry accepted for uploads")
	}
}

func TestStoredSkipWarningsRequireUniqueSafePaths(t *testing.T) {
	for _, files := range [][]SkippedFile{
		{{Path: "a", Reason: "form"}, {Path: "a", Reason: "permission"}},
		{{Path: "../outside", Reason: "form"}},
		{{Path: "a", Reason: "unexpected"}},
	} {
		if _, err := validateState(State{Version: 2, SkippedFiles: files}, Binding{}); err == nil {
			t.Fatalf("invalid warning accepted: %+v", files)
		}
	}
}
