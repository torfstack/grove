package syncengine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

type selectedAPI struct {
	*uploadAPI
	parent        drive.File
	created       drive.File
	changedParent bool
	moveAfterPin  bool
}

func (a *selectedAPI) SetRevisionKeepForever(ctx context.Context, fileID, revisionID string, keep bool) error {
	if a.moveAfterPin && keep {
		a.changedParent = true
	}
	return a.uploadAPI.SetRevisionKeepForever(ctx, fileID, revisionID, keep)
}

func (a *selectedAPI) Get(ctx context.Context, id string) (drive.File, error) {
	if id == a.parent.ID {
		f := a.parent
		if a.changedParent {
			f.Parents = []string{"outside"}
		}
		return f, nil
	}
	if id == a.created.ID {
		return a.created, nil
	}
	return a.uploadAPI.Get(ctx, id)
}
func (a *selectedAPI) List(_ context.Context, q, _ string) (drive.Page, error) {
	switch q {
	case drive.ChildrenQuery("root"):
		return drive.Page{Files: []drive.File{a.parent, file("excluded", "excluded")}}, nil
	case drive.ChildrenQuery("chosen"):
		files := []drive.File{a.file}
		if a.created.ID != "" {
			files = append(files, a.created)
		}
		return drive.Page{Files: files}, nil
	}
	return drive.Page{}, nil
}
func (a *selectedAPI) GenerateIDs(context.Context, int) ([]string, error) {
	return []string{"new"}, nil
}
func (a *selectedAPI) CreateWithID(_ context.Context, id string, c drive.Create, r io.Reader, size int64) (drive.File, error) {
	if c.ParentID != "chosen" || a.created.ID != "" {
		return drive.File{}, errors.New("unexpected create")
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return drive.File{}, err
	}
	a.created = file(id, c.Name)
	a.created.MIMEType = c.MIMEType
	a.created.Parents = []string{c.ParentID}
	a.created.Size = size
	a.created.MD5 = md5Hex(data)
	return a.created, nil
}
func selectedFixture(t *testing.T) (Service, Options, *selectedAPI) {
	t.Helper()
	opts, registry := options(t)
	f := file("doc", "doc")
	f.Parents = []string{"chosen"}
	f.Size, f.MD5 = 3, md5Hex([]byte("old"))
	api := &selectedAPI{uploadAPI: &uploadAPI{file: f, data: []byte("old"), revisions: []drive.Revision{{ID: f.HeadRevisionID, MD5: f.MD5, ModifiedTime: f.ModifiedTime, Size: 3, HasSize: true}}, pinned: map[string]bool{}}, parent: drive.File{ID: "chosen", Name: "chosen", MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}, Version: "1", ModifiedTime: f.ModifiedTime}}
	s := Service{RegistryDir: registry, OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return api, func() error { return nil }, nil
	}}
	opts.InitialFolderIDs = []string{"chosen"}
	if _, err := s.Run(t.Context(), opts); err != nil {
		t.Fatal(err)
	}
	opts.InitialFolderIDs = nil
	opts.TwoWay = true
	return s, opts, api
}

func TestSelectedTransfers(t *testing.T) {
	s, o, api := selectedFixture(t)
	ctx := t.Context()
	if err := os.Symlink("missing", filepath.Join(o.LocalDir, "excluded")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"chosen/doc", "chosen/add", "outside"} {
		if err := os.WriteFile(filepath.Join(o.LocalDir, path), []byte("edit"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	state := testProfileState(t, o)
	result, err := s.RunExisting(ctx, o.ProfileDir, state.Binding, true)
	if err != nil || result.Updated != 1 || result.Uploaded != 1 || api.updates != 1 || api.created.Name != "add" || string(api.data) != "edit" {
		t.Fatalf("transfers %+v %v", result, err)
	}
	if err := os.WriteFile(filepath.Join(o.LocalDir, "chosen/doc"), []byte("later"), 0600); err != nil {
		t.Fatal(err)
	}
	api.moveAfterPin = true
	if _, err = s.Run(ctx, o); err == nil || api.updates != 1 {
		t.Fatal("unverified ancestry allowed upload")
	}
}

func TestSelectedDeletionNeedsReview(t *testing.T) {
	for _, side := range []ConflictSide{SideCloud, SideLocal} {
		s, o, remote := httpService(t)
		ctx := t.Context()
		o.InitialFolderIDs = []string{"folder"}
		if _, err := s.Run(ctx, o); err != nil {
			t.Fatal(err)
		}
		o.InitialFolderIDs = nil
		o.TwoWay = true
		if err := s.SetConflictPolicy(ctx, o, ConflictKeepLocal); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(o.LocalDir, "old/a"), filepath.Join(o.LocalDir, "excluded")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("missing", filepath.Join(o.LocalDir, "ignored")); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if _, err := s.Run(ctx, o); err != nil {
				t.Fatal(err)
			}
		}
		conflicts, err := s.ListConflicts(ctx, o)
		if err != nil || len(conflicts) != 1 || !conflicts[0].Deletion || remote.mutations != 0 {
			t.Fatalf("deletion %+v %v", conflicts, err)
		}
		ordinal := 0
		if side == SideCloud {
			ordinal = 1
		}
		if err := s.ResolveReviewedConflict(ctx, o, conflicts[0].ID, side, ordinal); err != nil {
			t.Fatal(err)
		}
		if remote.files["a"].Trashed != (side == SideLocal) || remote.files["b"].Trashed {
			t.Fatal("wrong trash target")
		}
		if data, err := os.ReadFile(filepath.Join(o.LocalDir, "excluded")); err != nil || string(data) != "old" {
			t.Fatal("excluded file changed")
		}
		if side == SideCloud {
			if data, err := os.ReadFile(filepath.Join(o.LocalDir, "old/a")); err != nil || string(data) != "old" {
				t.Fatal("restore failed")
			}
		}
	}
}

func TestSelectedBoundaries(t *testing.T) {
	for _, scenario := range []string{"missing root", "incomplete", "moved out", "moved root", "busy"} {
		t.Run(scenario, func(t *testing.T) {
			s, o, r := httpService(t)
			ctx := t.Context()
			o.InitialFolderIDs = []string{"folder"}
			if _, err := s.Run(ctx, o); err != nil {
				t.Fatal(err)
			}
			o.InitialFolderIDs = nil
			o.TwoWay = true
			switch scenario {
			case "missing root":
				if err := os.Rename(filepath.Join(o.LocalDir, "old"), filepath.Join(o.LocalDir, "elsewhere")); err != nil {
					t.Fatal(err)
				}
			case "incomplete":
				r.incomplete = true
			case "moved out":
				r.put("a", "a", "root", "moved")
			case "moved root":
				f := r.files["folder"]
				f.Name = "new"
				r.files["folder"] = f
			case "busy":
				lock, err := privatefs.AcquireLease(filepath.Join(o.ProfileDir, "profile.lock"))
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = lock.Close() }()
			}
			if _, err := s.Run(ctx, o); err == nil || r.mutations != 0 {
				t.Fatal("unsafe operation")
			}
			if len(testProfileState(t, o).Conflicts) != 0 {
				t.Fatal("protected root was offered for trash")
			}
		})
	}
}

func TestSelectedReselectionAndRecovery(t *testing.T) {
	s, o, a := selectedFixture(t)
	ctx := t.Context()
	path := filepath.Join(o.LocalDir, "chosen/doc")
	if err := s.ReplaceSelection(ctx, o.ProfileDir, []string{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("offline edit"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := s.ReplaceSelection(ctx, o.ProfileDir, []string{"chosen"}); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	if _, err := s.RunExisting(ctx, o.ProfileDir, state.Binding, true); err == nil || a.updates != 0 {
		t.Fatal("retained edit uploaded")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, state.Binding, true); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "old" {
		t.Fatal("missing retained file not restored")
	}
	if err := os.WriteFile(path, []byte("new edit"), 0600); err != nil {
		t.Fatal(err)
	}
	a.pinErr = errors.New("interrupted")
	if _, err := s.Run(ctx, o); err == nil {
		t.Fatal("expected interruption")
	}
	state = testProfileState(t, o)
	if state.Transaction == nil || state.Transaction.SelectionRevision != state.Selection.Revision {
		t.Fatal("lost selection revision")
	}
	if s.ReplaceSelection(ctx, o.ProfileDir, nil) == nil {
		t.Fatal("changed selection during recovery")
	}
	a.pinErr = nil
	if _, err := s.Run(ctx, o); err != nil || a.updates != 1 {
		t.Fatalf("recovery %v updates %d", err, a.updates)
	}
}

func TestSelectedContentConflictAndRetainedSibling(t *testing.T) {
	s, o, r := httpService(t)
	ctx := t.Context()
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := s.ReplaceSelection(ctx, o.ProfileDir, []string{"folder"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	for _, name := range []string{"old/a", "b"} {
		if err := os.WriteFile(filepath.Join(o.LocalDir, name), []byte("local"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r.put("a", "a", "folder", "cloud")
	r.put("b", "b", "root", "excluded")
	r.put("c", "c", "folder", "added")
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	conflicts, err := s.ListConflicts(ctx, o)
	if err != nil || len(conflicts) != 1 || conflicts[0].Path != "old/a" {
		t.Fatalf("conflicts %v %v", conflicts, err)
	}
	if err := s.ResolveReviewedConflict(ctx, o, conflicts[0].ID, SideCloud, 1); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"old/a": "cloud", "old/c": "added", "b": "local"} {
		if data, err := os.ReadFile(filepath.Join(o.LocalDir, name)); err != nil || string(data) != want {
			t.Fatalf("unexpected %s %s %v", name, data, err)
		}
	}
	if r.mutations != 0 || len(testProfileState(t, o).Completed) != 4 {
		t.Fatal("lost retained baseline or mutated remote")
	}
}
