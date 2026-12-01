package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"slices"
	"testing"

	"github.com/torfstack/grove/internal/syncengine"
)

func TestReviewedSelection(t *testing.T) {
	tree := syncengine.FolderTree{RootID: "root", Folders: []syncengine.SelectionFolder{
		{ID: "a", Path: "A"}, {ID: "child", Path: "A/Child"}, {ID: "b", Path: "B"},
	}}
	got, err := selectedFolders(tree, "root", []string{"child", "a", "a"})
	if err != nil || !slices.Equal(got, []string{"a"}) {
		t.Fatalf("selection = %v, error = %v", got, err)
	}
	for _, ids := range [][]string{{"b"}, {"missing"}, {}} {
		if _, err := selectedFolders(tree, "a", ids); err == nil {
			t.Fatalf("accepted out-of-scope or empty selection %v", ids)
		}
	}
}

type setupDrive struct {
	drive.API
	incomplete bool
}

func (d *setupDrive) Get(_ context.Context, id string) (drive.File, error) {
	if id == "root" {
		id = "my-drive"
	}
	return drive.File{ID: id, MIMEType: drive.FolderMIME, OwnedByMe: true}, nil
}

func (d *setupDrive) List(_ context.Context, query, token string) (drive.Page, error) {
	folder := func(id, parent string) drive.File {
		return drive.File{ID: id, Name: id, Parents: []string{parent}, OwnedByMe: true, MIMEType: drive.FolderMIME}
	}
	switch query {
	case drive.ChildrenQuery("my-drive"):
		if token == "" {
			return drive.Page{Files: []drive.File{folder("A", "my-drive")}, NextToken: "page2"}, nil
		}
		return drive.Page{Files: []drive.File{folder("B", "my-drive")}, Incomplete: d.incomplete}, nil
	case drive.ChildrenQuery("A"):
		return drive.Page{Files: []drive.File{folder("child", "A")}}, nil
	default:
		return drive.Page{}, nil
	}
}

type retryManager struct {
	calls   int
	atLogin bool
}

func (m *retryManager) ValidateDestination(string) error { return nil }

func (m *retryManager) State(context.Context, string) (string, error) { return "active", nil }
func (m *retryManager) Ensure(_ context.Context, _ string, atLogin bool) error {
	m.calls++
	m.atLogin = atLogin
	if m.calls == 1 {
		return errors.New("startup error")
	}
	return nil
}

func TestSetupResumesWithReviewedSelection(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	provider := &setupDrive{incomplete: true}
	engine := syncengine.Service{RegistryDir: filepath.Join(dir, "registry"), OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return provider, func() error { return nil }, nil
	}}
	manager := &retryManager{}
	config := filepath.Join(dir, "config")
	setup, err := New(config, auth.Service{}, engine, manager)
	if err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(dir, "sync")
	request := Request{RootID: "my-drive", Destination: destination, FolderIDs: []string{"child", "A"}, AtLogin: true}
	if err := setup.Start(ctx, request); err == nil {
		t.Fatal("accepted incomplete folder listing")
	}
	if got := setup.Status(ctx); got.Stage != "setup" {
		t.Fatalf("status after discovery error = %+v", got)
	}
	provider.incomplete = false
	if err := setup.Start(ctx, request); err == nil || err.Error() != "startup error" {
		t.Fatalf("expected startup error, got %v", err)
	}
	if got := setup.Status(ctx); got.Stage != "service" {
		t.Fatalf("status after startup error = %+v", got)
	}
	reopened, err := New(config, auth.Service{}, engine, manager)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := privatefs.Acquire(filepath.Join(reopened.profile(), "profile.lock"))
	if err != nil {
		t.Fatal(err)
	}
	busyErr := reopened.Retry(ctx)
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	if busyErr == nil || manager.calls != 1 {
		t.Fatalf("busy profile reached service control: %v, %d calls", busyErr, manager.calls)
	}
	if err := reopened.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	if got := reopened.Status(ctx); got.Stage != "ready" || !got.AtLogin || !manager.atLogin {
		t.Fatalf("reopened status = %+v", got)
	}
	summary, err := engine.InspectProfile(ctx, reopened.profile())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.RunExisting(ctx, reopened.profile(), summary.Binding, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destination, "A", "child")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destination, "B")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("excluded folder stat = %v", err)
	}
}
