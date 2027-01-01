package syncengine

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

type bandAPI struct {
	*uploadAPI
	remote       *remoteHTTP
	creates      int
	access       string
	lostResponse bool
}

func (a *bandAPI) Get(_ context.Context, id string) (drive.File, error) {
	if f, ok := a.remote.files[id]; ok {
		return f, nil
	}
	return drive.File{}, drive.ErrNotFound
}
func (a *bandAPI) List(_ context.Context, q, token string) (drive.Page, error) {
	var page drive.Page
	for _, f := range a.remote.files {
		if len(f.Parents) == 1 && q == drive.ChildrenQuery(f.Parents[0]) {
			page.Files = append(page.Files, f)
		}
	}
	return page, nil
}
func (a *bandAPI) Download(_ context.Context, id string, w io.Writer) error {
	_, err := io.WriteString(w, a.remote.data[id])
	return err
}
func (a *bandAPI) UpdateContent(ctx context.Context, id string, input drive.Update, content io.Reader, size int64) (drive.File, error) {
	if id != "song" {
		panic("unexpected update")
	}
	f, err := a.uploadAPI.UpdateContent(ctx, id, input, content, size)
	a.remote.files[id] = f
	a.remote.data[id] = string(a.data)
	if a.lostResponse {
		return drive.File{}, io.ErrUnexpectedEOF
	}
	return f, err
}
func (a *bandAPI) GenerateIDs(context.Context, int) ([]string, error) {
	return []string{"new" + strconv.Itoa(a.creates)}, nil
}
func (a *bandAPI) CreateWithID(_ context.Context, id string, input drive.Create, content io.Reader, size int64) (drive.File, error) {
	a.creates++
	f := file(id, input.Name)
	f.MIMEType = input.MIMEType
	f.Parents = []string{input.ParentID}
	f.Properties = input.Properties
	f.CanAddChildren = true
	f.CanModifyContent = true
	if content != nil {
		data, err := io.ReadAll(content)
		if err != nil {
			return drive.File{}, err
		}
		f.MD5 = md5Hex(data)
		f.Size = int64(len(data))
		a.remote.data[id] = string(data)
	}
	a.remote.files[id] = f
	if a.lostResponse {
		return drive.File{}, io.ErrUnexpectedEOF
	}
	return f, nil
}

func sharedWritableFixture(t *testing.T) (Service, Options, *bandAPI, Binding, ShortcutChoice) {
	t.Helper()
	s, o, r, b, c := sharedFixture(t)
	s.SharedAccess = true
	ctx := context.Background()
	f := r.files["song"]
	f.CanModifyContent = true
	r.files["song"] = f
	for _, id := range []string{"band", "set"} {
		dir := r.files[id]
		dir.CanAddChildren = true
		r.files[id] = dir
	}
	api := &bandAPI{remote: r, uploadAPI: &uploadAPI{file: f, data: []byte("notes"), revisions: []drive.Revision{{ID: f.HeadRevisionID, MD5: f.MD5, ModifiedTime: f.ModifiedTime, Size: f.Size, HasSize: true}}, pinned: map[string]bool{}}}
	s.OpenAPI = func(_ context.Context, _, access string) (drive.API, func() error, error) {
		api.access = access
		return api, func() error { return nil }, nil
	}
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSharedWrites(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	return s, o, api, b, c
}

func TestSharedWritesIndependentOfPersonalMode(t *testing.T) {
	s, o, a, b, c := sharedWritableFixture(t)
	ctx := context.Background()
	dir := filepath.Join(o.LocalDir, c.Path)
	song := filepath.Join(dir, "Set", "song.pdf")
	if err := os.Mkdir(filepath.Join(dir, "New"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{song, filepath.Join(dir, "New", "score.txt")} {
		if err := os.WriteFile(p, []byte("new"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
			t.Fatal(err)
		}
		state := testProfileState(t, o)
		if a.access != "read-write" || a.updates != 1 || !a.pinned["rev-1"] || a.creates != 2 || a.remote.data["new1"] != "new" || a.remote.data["song"] != "new" || len(state.SkippedFiles) > 0 || state.Shared[0].Transaction != nil {
			t.Fatalf("updates %d creates %d state %+v", a.updates, a.creates, state)
		}
	}
	if err := os.Remove(song); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil || a.trashCalls != 0 {
		t.Fatal("shared deletion", err)
	}
	if err := s.SetSharedWrites(ctx, o.ProfileDir, b, c.Key, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(song, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil || a.access != "read-only" || a.updates != 1 {
		t.Fatal("uploads remained active", err)
	}
}

func TestSharedWritesPreserveConflicts(t *testing.T) {
	for _, condition := range []string{"permission", "concurrent", "race", "lost edit", "lost create"} {
		t.Run(condition, func(t *testing.T) {
			s, o, a, b, c := sharedWritableFixture(t)
			ctx := context.Background()
			path := filepath.Join(o.LocalDir, c.Path, "Set", "song.pdf")
			f := a.file
			switch condition {
			case "permission":
				f.CanModifyContent = false
			case "concurrent":
				f.HeadRevisionID = "other"
				f.Version = "2"
				f.MD5 = md5Hex([]byte("other"))
				a.remote.data["song"] = "other"
			case "race":
				a.race = true
				a.revisionData = map[string][]byte{"rev-racer": []byte("competing bytes")}
			case "lost create":
				path = filepath.Join(o.LocalDir, c.Path, "new.pdf")
				a.lostResponse = true
			case "lost edit":
				a.lostResponse = true
			}
			a.remote.files["song"] = f
			if err := os.WriteFile(path, []byte("edit"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
				t.Fatal(err)
			}
			state := testProfileState(t, o)
			if len(state.SkippedFiles) == 0 {
				t.Fatal("missing warning")
			}
			if a.lostResponse {
				a.lostResponse = false
				if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
					t.Fatal(err)
				}
				state = testProfileState(t, o)
				if a.updates+a.creates != 1 || state.Shared[0].Transaction != nil || len(state.SkippedFiles) != 0 {
					t.Fatalf("recovery %+v", state.Shared)
				}
			} else if a.race {
				if len(state.Shared[0].Conflicts) == 0 || !a.pinned["rev-racer"] {
					t.Fatalf("missing conflict %+v", state.Shared)
				}
				if err := s.SetSharedWrites(ctx, o.ProfileDir, b, c.Key, false); err != nil {
					t.Fatal(err)
				}
				if err := s.ReviewSharedConflict(ctx, o.ProfileDir, b, c.Key, "stale"); err == nil {
					t.Fatal("accepted stale review")
				}
				id := state.Shared[0].Conflicts[0].ID
				if err := s.ReviewSharedConflict(ctx, o.ProfileDir, b, c.Key, id); err != nil {
					t.Fatal(err)
				}
				got := testProfileState(t, o).Shared[0]
				if got.TwoWay || len(got.Conflicts) != 0 {
					t.Fatal("review did not resume downloads safely")
				}
			} else if a.updates+a.creates+a.trashCalls != 0 {
				t.Fatal("unexpected mutation")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "edit" {
				t.Fatal("lost local edit", err)
			}
		})
	}
}

func TestSharedCreateTraversalLimits(t *testing.T) {
	scan := sharedScan{paths: map[string]drive.File{}}
	for i := range sharedItemLimit - 1 {
		scan.paths[strconv.Itoa(i)] = drive.File{}
	}
	create := func(path, kind string) Operation {
		return Operation{Kind: OpCreate, Local: LocalEntry{Path: path, Kind: kind}}
	}
	deep := strings.Repeat("x/", sharedDepthLimit)
	folder := create(filepath.Clean(deep), "folder")
	file := create(deep+"lyrics", "file")
	for _, op := range []Operation{folder, file} {
		if !scan.fitsSharedLimit(nil, Plan{Operations: []Operation{op}}) {
			t.Fatal("rejected last permitted item or level")
		}
	}
	if scan.fitsSharedLimit(nil, Plan{Operations: []Operation{folder, file}}) {
		t.Fatal("accepted item beyond scan limit")
	}
	for _, op := range []Operation{create(deep+"more", "folder"), create(deep+"more/notes", "file")} {
		if scan.fitsSharedLimit(nil, Plan{Operations: []Operation{op}}) {
			t.Fatal("accepted excessive nesting")
		}
	}
}

func TestSharedOverLimitBlocksWholeBatch(t *testing.T) {
	s, o, a, b, c := sharedWritableFixture(t)
	dir := filepath.Join(o.LocalDir, c.Path)
	if err := os.WriteFile(filepath.Join(dir, "Set", "song.pdf"), []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, strings.Repeat("x/", sharedDepthLimit+1)), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(t.Context(), o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	if len(state.SkippedFiles) != 1 || state.SkippedFiles[0].Reason != "shared-limit" || a.creates != 0 || a.updates != 0 || len(a.pinned) != 0 || state.Shared[0].Transaction != nil {
		t.Fatal("over-limit batch sent a change or left pending work")
	}
}
