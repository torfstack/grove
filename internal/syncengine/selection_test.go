package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

type selectionAPI struct {
	drive.API
	pages map[string]map[string]drive.Page
}

func (a selectionAPI) Get(_ context.Context, id string) (drive.File, error) {
	return drive.File{ID: id, MIMEType: drive.FolderMIME, OwnedByMe: true}, nil
}

func (a selectionAPI) List(_ context.Context, query, token string) (drive.Page, error) {
	return a.pages[query][token], nil
}

func TestDiscoverSelectionFolders(t *testing.T) {
	folder := drive.File{ID: "a", Name: "A", MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}}
	nested := drive.File{ID: "b", Name: "B", MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"a"}}
	pages := map[string]map[string]drive.Page{
		drive.ChildrenQuery("root"): {"": {NextToken: "next"}, "next": {Files: []drive.File{folder}}},
		drive.ChildrenQuery("a"):    {"": {Files: []drive.File{nested, {ID: "doc", Name: "Untouched", MIMEType: "application/vnd.google-apps.document"}}}},
	}
	api := selectionAPI{pages: pages}
	folders, err := discoverSelectionFolders(context.Background(), api, "root")
	if err != nil || len(folders) != 2 || folders[1].Path != "A/B" {
		t.Fatalf("folders = %+v, error = %v", folders, err)
	}
	pages[drive.ChildrenQuery("root")]["next"] = drive.Page{Incomplete: true}
	folders, err = discoverSelectionFolders(context.Background(), api, "root")
	if err == nil || len(folders) != 0 {
		t.Fatalf("incomplete listing returned %+v, error = %v", folders, err)
	}
}

func TestScanSelectedFolders(t *testing.T) {
	files := []drive.File{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		files = append(files, drive.File{ID: name, Name: name, MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}})
	}
	api := selectionAPI{pages: map[string]map[string]drive.Page{
		drive.ChildrenQuery("root"): {"": {Files: files}},
		drive.ChildrenQuery("e"):    {"": {Files: []drive.File{{ID: "doc", Name: "Google Doc", MIMEType: "application/vnd.google-apps.document"}}}},
	}}
	snapshot, err := scanSelectedFolders(context.Background(), api, "root", []string{"a", "b", "c", "d"})
	if err != nil || len(snapshot.Entries) != 4 {
		t.Fatalf("scan got %d entries, error = %v", len(snapshot.Entries), err)
	}
	for i, entry := range snapshot.Entries {
		if entry.Remote.ID != files[i].ID {
			t.Fatalf("unexpected selected entry: %q", entry.Path)
		}
	}
	if _, err := scanSelectedFolders(context.Background(), api, "root", []string{"missing"}); err == nil {
		t.Fatal("scan accepted missing folder")
	}
}

func TestScopedLocalScanSkipsExcludedSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "selected"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(dir, "excluded")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	entries, err := scanLocalScope(context.Background(), root, nil, func(path string) bool {
		return within("selected", path)
	})
	if err != nil || len(entries) != 1 || entries[0].Path != "selected" {
		t.Fatalf("entries = %+v, error = %v", entries, err)
	}
}

func TestExcludedDuplicateNamesDoNotBlockSelection(t *testing.T) {
	folder := func(id, parent, name string) drive.File {
		return drive.File{ID: id, Name: name, MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{parent}}
	}
	api := selectionAPI{pages: map[string]map[string]drive.Page{
		drive.ChildrenQuery("root"): {"": {Files: []drive.File{folder("a", "root", "A"), folder("b", "root", "B")}}},
		drive.ChildrenQuery("b"):    {"": {Files: []drive.File{folder("c", "b", "duplicate"), folder("d", "b", "duplicate")}}},
	}}
	ctx := context.Background()
	folders, err := discoverSelectionFolders(ctx, api, "root")
	if err != nil || len(folders) != 2 || folders[0].ID != "a" || folders[1].ID != "b" {
		t.Fatalf("discovery = %+v, %v", folders, err)
	}
	snapshot, err := scanSelectedFolders(ctx, api, "root", []string{"a"})
	if err != nil || len(snapshot.Entries) != 1 || snapshot.Entries[0].Remote.ID != "a" {
		t.Fatalf("selected scan = %+v, %v", snapshot, err)
	}
	for _, id := range []string{"b", "c"} {
		if _, err := scanSelectedFolders(ctx, api, "root", []string{id}); err == nil {
			t.Fatalf("selected scope %q accepted a duplicate", id)
		}
	}
}

func TestSelectionRejectsMismatchedParentAndIncompleteDescendants(t *testing.T) {
	folder := drive.File{ID: "child", Name: "child", MIMEType: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}}
	for _, badParent := range []bool{false, true} {
		child := file("file", "file")
		child.Parents = []string{"child"}
		if badParent {
			folder.Parents = []string{"other"}
		}
		api := selectionAPI{pages: map[string]map[string]drive.Page{
			drive.ChildrenQuery("root"):  {"": {Files: []drive.File{folder}}},
			drive.ChildrenQuery("child"): {"": {Files: []drive.File{child}, NextToken: "last"}, "last": {Incomplete: !badParent}},
		}}
		if got, err := discoverSelectionFolders(t.Context(), api, "root"); err == nil || len(got) != 0 {
			t.Fatalf("folders %+v, error %v", got, err)
		}
		if got, err := Scan(t.Context(), api, "root"); err == nil || len(got.Entries) != 0 {
			t.Fatalf("snapshot %+v, error %v", got, err)
		}
	}
}
