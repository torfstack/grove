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
	Version  int
	Request  Request
	Prepared bool
	Complete bool
}

type Manager interface {
	Ensure(context.Context, string, bool) error
	State(context.Context, string) (string, error)
	ValidateDestination(string) error
}

type Setup struct {
	dir     string
	auth    auth.Service
	engine  syncengine.Service
	manager Manager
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

func New(dir string, authentication auth.Service, engine syncengine.Service, manager Manager) (*Setup, error) {
	dir, err := privatefs.Canonical(dir)
	if err != nil {
		return nil, err
	}
	if err := privatefs.OutsideGit(dir); err != nil {
		return nil, err
	}
	return &Setup{dir: dir, auth: authentication, engine: engine, manager: manager}, nil
}

func (s *Setup) token() string      { return filepath.Join(s.dir, "token.json") }
func (s *Setup) profile() string    { return filepath.Join(s.dir, "profile") }
func (s *Setup) recordPath() string { return filepath.Join(s.dir, "setup.json") }

func (s *Setup) readRecord() (record, error) {
	var saved record
	if _, err := os.Lstat(s.recordPath()); errors.Is(err, os.ErrNotExist) {
		return saved, nil
	}
	if err := privatefs.ReadJSON(s.recordPath(), &saved); err != nil {
		return saved, err
	}
	if saved.Version != 1 || saved.Request.RootID == "" || !filepath.IsAbs(saved.Request.Destination) || (saved.Complete && !saved.Prepared) {
		return record{}, errors.New("invalid desktop setup record")
	}
	return saved, nil
}

func (s *Setup) TrayProfile() (string, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Prepared {
		return "", err
	}
	return s.profile(), nil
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
	if _, err := os.Lstat(s.profile()); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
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
	if _, err := os.Lstat(s.profile()); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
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
	return s.finish(ctx, record{Version: 1, Request: req})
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
	if !saved.Prepared {
		if err := privatefs.WriteJSON(s.recordPath(), saved); err != nil {
			return err
		}
		err := s.engine.PrepareDownload(ctx, syncengine.Options{
			ProfileDir: s.profile(), TokenFile: s.token(), RemoteRoot: req.RootID,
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
	summary, err := s.engine.InspectProfile(ctx, s.profile())
	if errors.Is(err, privatefs.ErrLocked) {
		return errors.New("profile is busy; wait for sync and try again")
	}
	if err != nil {
		return errors.New("profile verification failed")
	}
	if summary.Binding.RemoteRoot != req.RootID || summary.Binding.LocalDir != req.Destination || summary.Binding.TokenFile != s.token() {
		return errors.New("profile binding no longer matches setup")
	}
	if err := s.manager.Ensure(ctx, s.profile(), req.AtLogin); err != nil {
		return err
	}
	saved.Complete = true
	return privatefs.WriteJSON(s.recordPath(), saved)
}

func (s *Setup) canEdit(saved record) bool {
	if saved.Prepared {
		return false
	}
	_, err := os.Lstat(filepath.Join(s.profile(), "state.json"))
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
		view.Sync, err = daemon.Inspect(ctx, s.profile(), s.engine)
		if err != nil {
			view.Message = "Profile status unavailable. Check the user service and Grove recovery status."
		}
		view.Service, err = s.manager.State(ctx, s.profile())
		if err != nil {
			view.Message = "Could not read the Grove user service."
		}
	}
	if saved.Complete {
		view.Stage = "ready"
	}
	return view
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
