package desktop

import (
	"context"
	"errors"
	"github.com/torfstack/grove/internal/daemon"
	"golang.org/x/oauth2"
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
	mode     daemon.Mode
	calls    int
	atLogin  bool
	registry string
}

func (m *retryManager) ValidateDestination(string) error { return nil }

func (*retryManager) Preflight(context.Context, string, string, daemon.Mode) error { return nil }

func (m *retryManager) State(context.Context, string, string, daemon.Mode) (string, error) {
	return "active", nil
}
func (m *retryManager) Ensure(_ context.Context, _, registry string, mode daemon.Mode, atLogin bool) error {
	m.mode = mode
	m.calls++
	m.atLogin = atLogin
	m.registry = registry
	if m.calls == 1 {
		return errors.New("startup error")
	}
	return nil
}

func TestSetupResumesWithReviewedSelection(t *testing.T) {
	dir, err := privatefs.Canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	provider := &setupDrive{incomplete: true}
	engine := syncengine.Service{RegistryDir: filepath.Join(dir, "registry"), OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return provider, func() error { return nil }, nil
	}}
	manager := &retryManager{}
	config := filepath.Join(dir, "config")
	stateDir := filepath.Join(dir, "state")
	profiles := filepath.Join(dir, "profile-storage")
	for _, path := range []string{stateDir, profiles} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(profiles, filepath.Join(stateDir, "profiles")); err != nil {
		t.Fatal(err)
	}

	setup, err := New(config, stateDir, auth.Service{}, engine, manager)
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
	movedEngine := engine
	movedEngine.RegistryDir = filepath.Join(dir, "wrong-registry")
	reopened, err := New(config, filepath.Join(dir, "different-state"), auth.Service{}, movedEngine, manager)
	if err != nil {
		t.Fatal(err)
	}
	profilePath, err := reopened.TrayProfile()
	if err != nil || profilePath != filepath.Join(profiles, "desktop") {
		t.Fatalf("reopened profile path = %q, error = %v", profilePath, err)
	}
	lock, err := privatefs.Acquire(filepath.Join(profilePath, "profile.lock"))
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
	if got := reopened.Status(ctx); got.Stage != "ready" || !got.AtLogin || !manager.atLogin || manager.registry != engine.RegistryDir {
		t.Fatalf("reopened status = %+v", got)
	}
	summary, err := engine.InspectProfile(ctx, profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.RunExisting(ctx, profilePath, summary.Binding, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destination, "A", "child")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destination, "B")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("excluded folder stat = %v", err)
	}
}

func TestLegacyDesktopSetupLeavesStateIntact(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config")
	state := filepath.Join(dir, "state")
	setup, err := New(config, state, auth.Service{}, syncengine.Service{}, &retryManager{})
	if err != nil {
		t.Fatal(err)
	}
	legacy := []byte("{\"Version\":1}\n")
	if err := os.MkdirAll(config, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(setup.recordPath(), legacy, 0600); err != nil {
		t.Fatal(err)
	}
	if got := setup.Status(context.Background()); got.Stage != "error" {
		t.Fatalf("legacy setup was accepted: %+v", got)
	}
	if err := setup.Start(context.Background(), Request{}); err == nil {
		t.Fatal("created replacement for legacy profile")
	}
	data, err := os.ReadFile(setup.recordPath())
	if err != nil || string(data) != string(legacy) {
		t.Fatalf("legacy record changed: %v", err)
	}
	if _, err := os.Stat(state); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new state created during legacy refusal: %v", err)
	}
}

func TestInterruptedSetupUsesRecordedStatePaths(t *testing.T) {
	dir, err := privatefs.Canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "config")
	state := filepath.Join(dir, "old-state")
	profile := filepath.Join(state, "profiles", "desktop")
	registry := filepath.Join(state, "destinations")
	manager := &retryManager{calls: 1}
	engine := syncengine.Service{OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return &setupDrive{}, func() error { return nil }, nil
	}}
	newState := filepath.Join(dir, "new-state")
	setup, err := New(config, newState, auth.Service{}, engine, manager)
	if err != nil {
		t.Fatal(err)
	}
	saved := record{Version: 2, ProfileDir: profile, RegistryDir: registry, Request: Request{
		RootID: "empty", Destination: filepath.Join(dir, "local"),
	}}
	if err := privatefs.WriteJSON(setup.recordPath(), saved); err != nil {
		t.Fatal(err)
	}
	if err := setup.Retry(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := setup.TrayProfile()
	if err != nil || got != profile || manager.registry != registry {
		t.Fatalf("interrupted setup used new defaults: %q, %q, %v", got, manager.registry, err)
	}
	if _, err := os.Stat(filepath.Join(registry, "registry.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(newState); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new state directory used during retry: %v", err)
	}
}

func TestTwoWaySetup(t *testing.T) {
	t.Run("entire root", func(t *testing.T) { checkTwoWaySetup(t, "B", nil) })
	t.Run("selected", func(t *testing.T) { checkTwoWaySetup(t, "my-drive", []string{"A"}) })
}

func checkTwoWaySetup(t *testing.T, root string, folders []string) {
	dir := t.TempDir()
	ctx := context.Background()
	opens := 0
	interrupt := false
	manager := &retryManager{}
	engine := syncengine.Service{OpenAPI: func(_ context.Context, _, access string) (drive.API, func() error, error) {
		opens++
		if interrupt && opens == 3 {
			return nil, nil, errors.New("interrupted")
		}
		if access != "read-only" {
			t.Fatal("initial sync requested write access")
		}
		return &setupDrive{}, func() error { return nil }, nil
	}}
	setup, err := New(filepath.Join(dir, "config"), filepath.Join(dir, "state"), auth.Service{}, engine, manager)
	if err != nil {
		t.Fatal(err)
	}
	req := Request{RootID: root, FolderIDs: folders, Destination: filepath.Join(dir, "local"), TwoWay: true}
	const denied = "sign in with read-write access for two-way sync"
	if err := setup.Start(ctx, req); err == nil || err.Error() != denied || setup.Status(ctx).Stage != "setup" || manager.calls != 0 {
		t.Fatalf("missing authorization: %v", err)
	}
	scope, _ := auth.Scope("read-only")
	token := auth.Record{Version: 1, ClientID: "test", ClientSecretPath: filepath.Join(dir, "client"), Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "test", RefreshToken: "test"}}
	if err := privatefs.WriteJSON(setup.token(record{}), token); err != nil {
		t.Fatal(err)
	}
	if err := setup.Start(ctx, req); err == nil || err.Error() != denied || setup.Status(ctx).Stage != "setup" || manager.calls != 0 {
		t.Fatalf("read-only authorization: %v", err)
	}
	token.Scopes[0], _ = auth.Scope("read-write")
	if err := privatefs.WriteJSON(setup.token(record{}), token); err != nil {
		t.Fatal(err)
	}
	draft := record{Version: 2, ProfileDir: setup.defaultProfile(record{}), RegistryDir: setup.engine.RegistryDir, Request: Request{RootID: "B", Destination: req.Destination}}
	if err := privatefs.WriteJSON(setup.recordPath(), draft); err != nil {
		t.Fatal(err)
	}
	if view := setup.Status(ctx); view.Stage != "setup" || !view.TwoWay || view.Draft != nil {
		t.Fatal("stale draft after reconnect")
	}
	if err := setup.Retry(ctx); err == nil || err.Error() != "no recorded setup to retry" {
		t.Fatalf("stale retry: %v", err)
	}
	opens = 0
	interrupt = true
	if err := setup.Start(ctx, req); err == nil || err.Error() != "initial download failed, retry setup: interrupted" || manager.calls != 0 || setup.Status(ctx).Stage != "service" {
		t.Fatalf("interrupted population: %v", err)
	}
	if err := setup.Retry(ctx); err == nil || err.Error() != "startup error" {
		t.Fatalf("startup: %v", err)
	}
	view := setup.Status(ctx)
	if !view.TwoWay || view.Sync.Profile == nil || !view.Sync.Profile.PopulationComplete || manager.mode != daemon.ModeTwoWay {
		t.Fatalf("unexpected setup: %+v", view)
	}
	if err := setup.Retry(ctx); err != nil || manager.mode != daemon.ModeTwoWay {
		t.Fatalf("retry: %v", err)
	}
}

type shortcutDrive struct{ setupDrive }

func (d *shortcutDrive) List(ctx context.Context, query, token string) (drive.Page, error) {
	page, err := d.setupDrive.List(ctx, query, token)
	if query == drive.ChildrenQuery("A") {
		page.Files = append(page.Files, drive.File{
			ID: "shortcut-id", Name: "Link", Parents: []string{"A"}, OwnedByMe: true,
			MIMEType: "application/vnd.google-apps.shortcut",
		})
	}
	return page, err
}

func TestDownloadSetupWithShortcut(t *testing.T) {
	dir := t.TempDir()
	api := &shortcutDrive{}
	block := false
	engine := syncengine.Service{RegistryDir: filepath.Join(dir, "registry"), OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		if block {
			return nil, nil, errors.New("temporary outage")
		}
		return api, func() error { block = true; return nil }, nil
	}}
	setup, err := New(filepath.Join(dir, "config"), filepath.Join(dir, "state"), auth.Service{}, engine, &retryManager{calls: 1})
	if err != nil {
		t.Fatal(err)
	}
	req := Request{RootID: "my-drive", Destination: filepath.Join(dir, "local"), FolderIDs: []string{"A"}}
	if err := setup.Start(t.Context(), req); err == nil || setup.Status(t.Context()).Stage != "pending" {
		t.Fatalf("expected a retryable setup, got %v", err)
	}
	block = false
	if err := setup.Retry(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := setup.Status(t.Context()); got.Stage != "ready" {
		t.Fatalf("setup stopped at %s", got.Stage)
	} else if !slices.Equal(got.SkippedFiles, []syncengine.SkippedFile{{Path: "A/Link", Reason: "shortcut"}}) {
		t.Fatalf("missing shortcut warning: %+v", got.SkippedFiles)
	}
}
