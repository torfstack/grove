package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type Request struct {
	RootID      string
	Destination string
	FolderIDs   []string
	AtLogin     bool
}

type record struct {
	Version     int
	ProfileDir  string
	RegistryDir string
	Request     Request
	Prepared    bool
	Complete    bool
}

type Manager interface {
	Preflight(context.Context, string, string) error
	Ensure(context.Context, string, string, bool) error
	State(context.Context, string, string) (string, error)
	ValidateDestination(string) error
}

type Setup struct {
	dir      string
	stateDir string
	auth     auth.Service
	engine   syncengine.Service
	manager  Manager
}

type Status struct {
	SignedIn    bool
	CanEdit     bool
	Destination string
	AtLogin     bool
	Draft       *Request
	Stage       string
	Service     string
	Sync        daemon.StatusReport
	Message     string
}

func New(dir, stateDir string, authentication auth.Service, engine syncengine.Service, manager Manager) (*Setup, error) {
	if engine.RegistryDir == "" {
		engine.RegistryDir = filepath.Join(stateDir, "destinations")
	}
	for _, path := range []*string{&dir, &stateDir, &engine.RegistryDir} {
		if !filepath.IsAbs(*path) {
			return nil, errors.New("absolute desktop configuration and state paths are required")
		}
		canonical, err := privatefs.Canonical(*path)
		if err != nil {
			return nil, err
		}
		if err := privatefs.OutsideGit(canonical); err != nil {
			return nil, err
		}
		*path = canonical
	}
	return &Setup{dir: dir, stateDir: stateDir, auth: authentication, engine: engine, manager: manager}, nil
}

func (s *Setup) token() string          { return filepath.Join(s.dir, "token.json") }
func (s *Setup) defaultProfile() string { return filepath.Join(s.stateDir, "profiles", "desktop") }
func (s *Setup) recordPath() string     { return filepath.Join(s.dir, "setup.json") }

func (s *Setup) readRecord() (record, error) {
	var saved record
	if _, err := os.Lstat(s.recordPath()); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Lstat(filepath.Join(s.dir, "profile")); !errors.Is(err, os.ErrNotExist) {
			return record{}, errors.New("legacy desktop profile requires operator action")
		}
		return saved, nil
	}
	if err := privatefs.ReadJSON(s.recordPath(), &saved); err != nil {
		return saved, err
	}
	if saved.Version == 1 {
		return record{}, errors.New("legacy desktop setup requires operator action")
	}
	if saved.Version != 2 || !filepath.IsAbs(saved.ProfileDir) || !filepath.IsAbs(saved.RegistryDir) || saved.Request.RootID == "" || !filepath.IsAbs(saved.Request.Destination) || (saved.Complete && !saved.Prepared) {
		return record{}, errors.New("invalid desktop setup record")
	}
	return saved, nil
}

func (s *Setup) TrayProfile() (string, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Prepared {
		return "", err
	}
	return saved.ProfileDir, nil
}

func (s *Setup) SignIn(ctx context.Context, clientPath string) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	if err != nil {
		return err
	}
	if saved.Version != 0 && !s.canEdit(saved) {
		return errors.New("a profile is already configured")
	}
	if _, err := os.Lstat(s.defaultProfile()); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
		return errors.New("desktop profile directory already exists")
	}
	_, err = s.auth.Authenticate(ctx, auth.Options{ClientSecret: clientPath, Access: "read-only", TokenFile: s.token()})
	return err
}

func (s *Setup) Browse(ctx context.Context) (syncengine.FolderTree, error) {
	return s.engine.BrowseMyDrive(ctx, s.token())
}

func (s *Setup) Start(ctx context.Context, req Request) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	if err != nil {
		return err
	}
	if saved.Version != 0 && !s.canEdit(saved) {
		return errors.New("setup already exists; continue it from status")
	}
	if !filepath.IsAbs(req.Destination) {
		return errors.New("choose an absolute local destination")
	}
	if info, err := os.Lstat(req.Destination); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return errors.New("destination cannot be a symlink")
	}
	req.Destination, err = privatefs.Canonical(req.Destination)
	if err != nil {
		return err
	}
	if err := s.manager.ValidateDestination(req.Destination); err != nil {
		return err
	}
	if _, err := os.Lstat(s.defaultProfile()); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
		return errors.New("desktop profile directory already exists")
	}
	tree, err := s.Browse(ctx)
	if err != nil {
		return errors.New("could not verify My Drive folders; refresh and retry")
	}
	req.FolderIDs, err = selectedFolders(tree, req.RootID, req.FolderIDs)
	if err != nil {
		return err
	}
	if saved.Version == 0 {
		profile, err := privatefs.Canonical(s.defaultProfile())
		if err != nil {
			return err
		}
		if err := privatefs.OutsideGit(profile); err != nil {
			return err
		}
		saved = record{Version: 2, ProfileDir: profile, RegistryDir: s.engine.RegistryDir}
	}
	for _, directory := range []string{s.dir, saved.ProfileDir, saved.RegistryDir} {
		if overlaps(directory, req.Destination) {
			return errors.New("destination overlaps desktop configuration or state")
		}
	}
	saved.Request = req
	return s.finish(ctx, saved)
}

func (s *Setup) Retry(ctx context.Context) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	if err != nil {
		return err
	}
	if saved.Version == 0 {
		return errors.New("no recorded setup to retry")
	}
	return s.finish(ctx, saved)
}

func (s *Setup) finish(ctx context.Context, saved record) error {
	req := saved.Request
	engine := s.engine
	engine.RegistryDir = saved.RegistryDir
	if !saved.Prepared {
		if err := s.manager.Preflight(ctx, saved.ProfileDir, saved.RegistryDir); err != nil {
			return err
		}
		if err := privatefs.WriteJSON(s.recordPath(), saved); err != nil {
			return err
		}
		err := engine.PrepareDownload(ctx, syncengine.Options{
			ProfileDir: saved.ProfileDir, TokenFile: s.token(), RemoteRoot: req.RootID,
			LocalDir: req.Destination, InitialFolderIDs: req.FolderIDs,
		})
		if err != nil {
			return errors.New("profile preparation failed: " + err.Error())
		}
		saved.Prepared = true
		if err := privatefs.WriteJSON(s.recordPath(), saved); err != nil {
			return err
		}
	}
	summary, err := engine.InspectProfile(ctx, saved.ProfileDir)
	if errors.Is(err, privatefs.ErrLocked) {
		return errors.New("profile is busy; wait for sync and try again")
	}
	if err != nil {
		return errors.New("profile verification failed")
	}
	if summary.Binding.RemoteRoot != req.RootID || summary.Binding.LocalDir != req.Destination || summary.Binding.TokenFile != s.token() {
		return errors.New("profile binding no longer matches setup")
	}
	if err := s.manager.Ensure(ctx, saved.ProfileDir, saved.RegistryDir, req.AtLogin); err != nil {
		return err
	}
	saved.Complete = true
	return privatefs.WriteJSON(s.recordPath(), saved)
}

func (s *Setup) canEdit(saved record) bool {
	if saved.Prepared {
		return false
	}
	_, err := os.Lstat(filepath.Join(saved.ProfileDir, "state.json"))
	return errors.Is(err, os.ErrNotExist)
}

func (s *Setup) Status(ctx context.Context) Status {
	view := Status{Stage: "setup"}
	saved, err := s.readRecord()
	if err != nil {
		view.Stage, view.Message = "error", err.Error()
		return view
	}
	if saved.Version == 0 {
		_, err := auth.LoadRecord(s.token())
		view.SignedIn = err == nil
		return view
	}
	view.Destination, view.AtLogin = saved.Request.Destination, saved.Request.AtLogin
	view.Stage = "pending"
	view.CanEdit = s.canEdit(saved)
	if view.CanEdit {
		view.Draft = &saved.Request
	}
	if saved.Prepared {
		view.Stage = "service"
		view.Sync, err = daemon.Inspect(ctx, saved.ProfileDir, s.engine)
		if err != nil {
			view.Message = "Profile status unavailable. Check the user service and Grove recovery status."
		}
		view.Service, err = s.manager.State(ctx, saved.ProfileDir, saved.RegistryDir)
		if err != nil {
			view.Message = "Could not read the Grove user service."
		}
	}
	if saved.Complete {
		view.Stage = "ready"
	}
	return view
}

func overlaps(first, second string) bool {
	for _, pair := range [][2]string{{first, second}, {second, first}} {
		relative, err := filepath.Rel(pair[0], pair[1])
		if err == nil && (relative == "." || filepath.IsLocal(relative)) {
			return true
		}
	}
	return false
}

func selectedFolders(tree syncengine.FolderTree, rootID string, ids []string) ([]string, error) {
	paths := map[string]string{tree.RootID: ""}
	for _, folder := range tree.Folders {
		paths[folder.ID] = folder.Path
	}
	root, exists := paths[rootID]
	if !exists || rootID == "" {
		return nil, errors.New("choose an available My Drive root")
	}
	if ids == nil {
		return nil, nil
	}
	if len(ids) == 0 {
		return nil, errors.New("choose at least one folder")
	}
	chosen := make(map[string]string, len(ids))
	for _, id := range ids {
		path, exists := paths[id]
		relative, err := filepath.Rel("/"+root, "/"+path)
		if !exists || err != nil || relative == "." || !filepath.IsLocal(relative) {
			return nil, errors.New("a selected folder is no longer under the chosen root")
		}
		chosen[path] = id
	}
	result := make([]string, 0, len(chosen))
	for path, id := range chosen {
		if !hasSelectedParent(path, chosen) {
			result = append(result, id)
		}
	}
	slices.Sort(result)
	return result, nil
}

func hasSelectedParent(path string, chosen map[string]string) bool {
	for path = filepath.Dir(path); path != "."; path = filepath.Dir(path) {
		if _, ok := chosen[path]; ok {
			return true
		}
	}
	return false
}
