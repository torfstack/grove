package syncengine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

type sharedAPI struct {
	*bandAPI
	downloads  int
	incomplete bool
}

func (a *sharedAPI) List(ctx context.Context, query, token string) (drive.Page, error) {
	if query != sharedQuery {
		return a.bandAPI.List(ctx, query, token)
	}
	if token == "" {
		return drive.Page{NextToken: "more", Incomplete: a.incomplete}, nil
	}
	if token != "more" {
		return drive.Page{}, errors.New("bad page")
	}
	return drive.Page{Files: []drive.File{a.remote.files["band"], a.remote.files["song"], a.remote.files["native"]}}, nil
}

func (a *sharedAPI) Download(ctx context.Context, id string, w io.Writer) error {
	a.downloads++
	return a.bandAPI.Download(ctx, id, w)
}

func browserFixture(t *testing.T) (Service, Options, *sharedAPI, Binding) {
	t.Helper()
	s, o, r := httpService(t)
	s.SharedAccess = true
	ctx := t.Context()
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	b := testProfileState(t, o).Binding
	r.files["band"] = drive.File{ID: "band", Name: "Scores", MIMEType: drive.FolderMIME, Owner: "Band", CanEdit: true, CanAddChildren: true}
	r.files["native"] = drive.File{ID: "native", Name: "Plan", MIMEType: "application/vnd.google-apps.document"}
	r.put("song", "song.pdf", "band", "notes")
	f := r.files["song"]
	f.OwnedByMe = false
	f.CanModifyContent = true
	r.files["song"] = f
	a := &sharedAPI{bandAPI: &bandAPI{remote: r, uploadAPI: &uploadAPI{file: f, data: []byte("notes"), revisions: []drive.Revision{{ID: f.HeadRevisionID, MD5: f.MD5, ModifiedTime: f.ModifiedTime, Size: f.Size, HasSize: true}}, pinned: map[string]bool{}}}}
	s.OpenAPI = func(_ context.Context, _, access string) (drive.API, func() error, error) {
		a.access = access
		return a, func() error { return nil }, nil
	}
	return s, o, a, b
}

func TestSharedBrowser(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	items, err := s.BrowseShared(ctx, o.ProfileDir, b, nil)
	if err != nil || len(items) != 3 || items[0].Name != "Scores" || !items[0].Editable || items[0].Owner != "Band" || items[1].Reason == "" {
		t.Fatal(items, err)
	}
	path := []string{items[0].Key}
	nested, err := s.BrowseShared(ctx, o.ProfileDir, b, path)
	if err != nil || len(nested) != 1 || nested[0].Name != "song.pdf" {
		t.Fatal(nested, err)
	}
	url, err := s.SharedURL(ctx, o.ProfileDir, b, append(path, nested[0].Key))
	if err != nil || url != driveURL("song") {
		t.Fatal("wrong open", err)
	}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil || preview.Bytes != 5 || preview.Count != 1 || preview.Destination != filepath.Join(sharedDir(b), "Scores") {
		t.Fatal(preview, err)
	}
	if _, err := os.Stat(sharedDir(b)); !errors.Is(err, os.ErrNotExist) || a.downloads != 0 || a.access != "read-only" {
		t.Fatal("browser touched disk or media")
	}
	if _, err := s.PreviewShared(ctx, o.ProfileDir, b, []string{items[1].Key}); err == nil {
		t.Fatal("native offline")
	}
	if _, err := s.BrowseShared(ctx, o.ProfileDir, Binding{}, nil); err == nil {
		t.Fatal("cross-account browse")
	}
	a.incomplete = true
	if err := s.KeepShared(ctx, o.ProfileDir, b, path, preview); err == nil {
		t.Fatal("partial listing accepted")
	}
	a.incomplete = false
	dir := a.remote.files["band"]
	dir.Name = "Moved"
	a.remote.files["band"] = dir
	if err := s.KeepShared(ctx, o.ProfileDir, b, path, preview); err == nil {
		t.Fatal("stale item accepted")
	}
	if len(testProfileState(t, o).Shared) > 0 || a.downloads > 0 {
		t.Fatal("unexpected download")
	}
}

func TestSharedBrowserOffline(t *testing.T) {
	for _, id := range []string{"song", "band"} {
		t.Run(id, func(t *testing.T) {
			s, o, a, b := browserFixture(t)
			ctx := t.Context()
			path := []string{sharedKey(a.remote.files[id])}
			preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
				t.Fatal(err)
			}
			if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
				t.Fatal(err)
			}
			state := testProfileState(t, o)
			f := state.Shared[0]
			if !f.Ready || f.TwoWay || a.downloads != 1 {
				t.Fatalf("download failed %v %+v", state.SkippedFiles, f)
			}
			local := filepath.Join(sharedDir(b), f.localRoot(), "song.pdf")
			if data, err := os.ReadFile(local); err != nil || string(data) != "notes" {
				t.Fatal("missing shared file", err)
			}
			other := "song"
			if id == "song" {
				other = "band"
			}
			if _, err = s.PreviewShared(ctx, o.ProfileDir, b, []string{sharedKey(a.remote.files[other])}); err == nil {
				t.Fatal("nested duplicate allowed")
			}
			if err = s.SetSharedWrites(ctx, o.ProfileDir, b, f.key(), true); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(local, []byte("edit"), 0600); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(sharedDir(b), "private"), []byte("private"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
				t.Fatal(err)
			}
			state = testProfileState(t, o)
			if a.updates != 1 || a.creates != 0 || a.remote.data["song"] != "edit" || len(state.SkippedFiles) != 0 {
				t.Fatal("write failed", state.SkippedFiles)
			}
			if err = s.SetShortcut(ctx, o.ProfileDir, b, f.key(), false); err != nil {
				t.Fatal(err)
			}
			if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(local); err != nil || string(data) != "edit" {
				t.Fatal("lost retained copy", err)
			}
		})
	}
}

func TestSharedBrowserReuse(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	path := []string{sharedKey(a.remote.files["band"])}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
		t.Fatal(err)
	}
	a.remote.files["link"] = drive.File{ID: "link", Name: "Shortcut", TargetID: "band", TargetMIME: drive.FolderMIME, MIMEType: drive.ShortcutMIME, OwnedByMe: true, Parents: []string{"root"}}
	for range 2 {
		if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(filepath.Join(o.LocalDir, "Shortcut", "song.pdf")); err != nil || string(data) != "notes" || a.downloads != 1 || a.creates > 0 {
		t.Fatal("missing link or duplicate download", err, testProfileState(t, o).SkippedFiles)
	}
}

func TestSharedBrowserOccupied(t *testing.T) {
	s, o, a, b := browserFixture(t)
	path := []string{sharedKey(a.remote.files["band"])}
	preview, err := s.PreviewShared(t.Context(), o.ProfileDir, b, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(sharedDir(b), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(sharedDir(b), "private"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.KeepShared(t.Context(), o.ProfileDir, b, path, preview); err == nil {
		t.Fatal("adopted existing directory")
	}
}

func TestSharedBrowserReusesOfflineShortcut(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	a.remote.files["link"] = drive.File{ID: "link", Name: "Shortcut", TargetID: "band", TargetMIME: drive.FolderMIME, MIMEType: drive.ShortcutMIME, OwnedByMe: true, Parents: []string{"root"}}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	items, err := s.BrowseShared(ctx, o.ProfileDir, b, nil)
	if err != nil || items[0].Choice == nil || items[0].Choice.Path != "Shortcut" {
		t.Fatal("missing shortcut", err)
	}
	if err = s.SetShortcut(ctx, o.ProfileDir, b, items[0].Choice.Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	items, err = s.BrowseShared(ctx, o.ProfileDir, b, nil)
	if err != nil || items[0].Choice == nil || !items[0].Choice.Ready || a.downloads != 1 {
		t.Fatal("lost offline choice", err)
	}
	if _, err = s.PreviewShared(ctx, o.ProfileDir, b, []string{items[0].Key}); err == nil {
		t.Fatal("duplicate enabled")
	}
	if _, err = os.Stat(sharedDir(b)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("created duplicate sibling")
	}
}

func TestSharedBrowserRecoveryAndScopeLoss(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	path := []string{sharedKey(a.remote.files["band"]), sharedKey(a.remote.files["song"])}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
		t.Fatal(err)
	}
	run := func() State {
		if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
			t.Fatal(err)
		}
		return testProfileState(t, o)
	}
	f := run().Shared[0]
	if err = s.SetSharedWrites(ctx, o.ProfileDir, b, f.key(), true); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(preview.Destination, []byte("revision"), 0600); err != nil {
		t.Fatal(err)
	}
	a.incomplete = true
	if len(run().SkippedFiles) == 0 || a.updates > 0 {
		t.Fatal("incomplete listing authorized write")
	}
	a.incomplete = false
	song := a.remote.files["song"]
	song.Parents = []string{"elsewhere"}
	a.remote.files["song"] = song
	if len(run().SkippedFiles) == 0 || a.updates > 0 {
		t.Fatal("moved file authorized write")
	}
	song.Parents = []string{"band"}
	a.remote.files["song"] = song
	a.lostResponse = true
	if !run().Shared[0].uploadPending() {
		t.Fatal("lost response discarded journal")
	}
	a.lostResponse = false
	if run().Shared[0].uploadPending() || a.updates != 1 {
		t.Fatal("did not recover exactly once")
	}
	if err = os.Rename(sharedDir(b), sharedDir(b)+"-old"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(sharedDir(b), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(preview.Destination, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if len(run().SkippedFiles) == 0 || a.updates != 1 {
		t.Fatal("adopted replacement directory")
	}
}

func TestSharedBrowserIgnore(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	rules := "*.private\nShared with me/song.pdf"
	view, err := s.PreviewIgnore(ctx, o.ProfileDir, b, &rules)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReplaceManagedIgnore(ctx, o.ProfileDir, b, view); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PreviewShared(ctx, o.ProfileDir, b, []string{sharedKey(a.remote.files["song"])}); err == nil {
		t.Fatal("ignored direct file accepted")
	}
	a.remote.put("hidden", "hidden.private", "band", "private")
	path := []string{sharedKey(a.remote.files["band"])}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil || preview.Count != 1 {
		t.Fatal(preview, err)
	}
	if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil || a.downloads != 1 {
		t.Fatal(a.downloads, err)
	}
	if err = s.SetSharedWrites(ctx, o.ProfileDir, b, testProfileState(t, o).Shared[0].key(), true); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(preview.Destination, "notes.private"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil || a.creates != 0 {
		t.Fatal("ignored addition uploaded", err)
	}
}

func TestSharedBrowserSameWarningPath(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	s.SkipUnsupportedDownloads = true
	path := []string{sharedKey(a.remote.files["song"])}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
		t.Fatal(err)
	}
	a.incomplete = true
	a.remote.files["personal"] = drive.File{ID: "personal", Name: sharedDirectory, MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}}
	a.remote.files["form"] = drive.File{ID: "form", Name: "song.pdf", MIMEType: "application/vnd.google-apps.form", OwnedByMe: true, Parents: []string{"personal"}}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	state, err := s.InspectProfile(ctx, o.ProfileDir)
	if err != nil || len(state.SkippedFiles) != 2 || state.SkippedFiles[0].Path != state.SkippedFiles[1].Path {
		t.Fatal("cannot read both warnings", err)
	}
}
