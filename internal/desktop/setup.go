package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func (r Request) mode() daemon.Mode {
	if r.TwoWay {
		return daemon.ModeTwoWay
	}
	return daemon.ModeDownload
}

type Request struct {
	TwoWay      bool
	RootID      string
	Destination string
	FolderIDs   []string
	AtLogin     bool
}

type record struct {
	ResetKey      string `json:",omitempty"`
	ShowUnchanged bool
	MyDriveID     string
	Generation    string
	Disconnecting bool
	Version       int
	ProfileDir    string
	RegistryDir   string
	Request       Request
	Prepared      bool
	Complete      bool
}

type Manager interface {
	Preflight(context.Context, string, string, daemon.Mode) error
	Ensure(context.Context, string, string, daemon.Mode, bool) error
	State(context.Context, string, string, daemon.Mode) (string, error)
	ValidateDestination(string) error
}

type Setup struct {
	instance        string
	configRoot      string
	dir             string
	stateDir        string
	auth            auth.Service
	fileCredentials bool
	engine          syncengine.Service
	manager         Manager
}

type settingsReader interface {
	settings(context.Context, record) (daemon.Config, bool, error)
}
type Status struct {
	Shortcuts       []syncengine.ShortcutChoice
	SkippedFiles    []syncengine.SkippedFile
	ResetKey        string
	NeedsDownload   bool
	ConnectionKey   string
	OtherConfigured bool
	ShowUnchanged   bool
	AccountNumber   int
	HasGoogleClient bool
	Limits          drive.Limits
	IntervalSeconds int64
	WatchLocal      bool
	Paused, Queued  bool
	RecoveryPath    string
	ConflictPaths   []string
	TwoWay          bool
	SignedIn        bool
	CanEdit         bool
	Destination     string
	AtLogin         bool
	Draft           *Request
	Stage           string
	Service         string
	Sync            daemon.StatusReport
	Message         string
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
	engine.RecordActivity = true
	return &Setup{instance: "desktop", dir: dir, stateDir: stateDir, auth: authentication, engine: engine, manager: manager}, nil
}

func (s *Setup) token(saved record) string {
	return filepath.Join(s.dir, "token"+saved.suffix()+".json")
}
func (saved record) suffix() string {
	if saved.Generation == "" {
		return ""
	}
	return "-" + saved.Generation
}
func (saved record) blank() record {
	return record{Generation: saved.Generation, RegistryDir: saved.RegistryDir}
}
func (s *Setup) defaultProfile(saved record) string {
	return filepath.Join(s.stateDir, "profiles", s.instance+saved.suffix())
}
func (s *Setup) recordPath() string { return filepath.Join(s.dir, "setup.json") }

func (s *Setup) savedRecord() (record, error) {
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
	id, idErr := hex.DecodeString(saved.Generation)
	if saved.Generation != "" && (idErr != nil || len(id) != 16 || !filepath.IsAbs(saved.RegistryDir)) {
		return record{}, errors.New("invalid desktop connection")
	}
	if saved.ResetKey != "" && (!saved.Disconnecting || saved.ResetKey != connectionKey(saved)) {
		return record{}, errors.New("invalid reset record")
	}
	if saved.Version == 0 && saved.Generation != "" && !saved.Prepared && !saved.Complete && !saved.Disconnecting && saved.ProfileDir == "" {
		return saved, nil
	}
	if saved.Disconnecting && (!saved.Prepared || saved.Complete) {
		return record{}, errors.New("invalid pending disconnect")
	}
	if saved.Version != 2 || !filepath.IsAbs(saved.ProfileDir) || !filepath.IsAbs(saved.RegistryDir) || saved.Request.RootID == "" || !filepath.IsAbs(saved.Request.Destination) || (saved.Complete && !saved.Prepared) {
		return record{}, errors.New("invalid desktop setup record")
	}
	return saved, nil
}

func (s *Setup) readRecord() (record, error) {
	saved, err := s.savedRecord()
	if err != nil || saved.Version == 0 {
		return saved, err
	}
	// A reconnect can commit new credentials before the editable draft is cleared.
	if s.canEdit(saved) {
		if token, err := auth.LoadRecord(s.token(saved)); err == nil {
			scope, _ := auth.Scope("read-write")
			if saved.Request.TwoWay != slices.Contains(token.Scopes, scope) {
				return saved.blank(), nil
			}
		}
	}
	return saved, nil
}

func (s *Setup) TrayProfile() (string, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Prepared || saved.Disconnecting {
		return "", err
	}
	return saved.ProfileDir, nil
}

func (s *Setup) SignIn(ctx context.Context, clientPath string, twoWay bool) (err error) {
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
	if _, err := os.Lstat(s.defaultProfile(saved)); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
		return errors.New("desktop profile directory already exists")
	}
	access := "read-only"
	if twoWay {
		access = "read-write"
	}
	_, err = s.auth.Authenticate(ctx, auth.Options{ClientSecret: clientPath, Access: access, TokenFile: s.token(saved), Native: !s.fileCredentials})
	if err == nil && saved.Version != 0 {
		if saved.Generation != "" {
			return privatefs.WriteJSON(s.recordPath(), saved.blank())
		}
		return os.Remove(s.recordPath())
	}
	return err
}

func (s *Setup) Browse(ctx context.Context) (syncengine.FolderTree, error) {
	saved, err := s.readRecord()
	if err != nil || saved.Disconnecting {
		return syncengine.FolderTree{}, errors.New("desktop setup unavailable")
	}
	return s.engine.BrowseMyDrive(ctx, s.token(saved))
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
	if saved.Generation != "" {
		if _, err := auth.LoadRecord(s.token(saved)); err != nil {
			return errors.New("sign in again before setting up the new account")
		}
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
	if _, err := os.Lstat(s.defaultProfile(saved)); saved.Version == 0 && !errors.Is(err, os.ErrNotExist) {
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
		profile, err := privatefs.Canonical(s.defaultProfile(saved))
		if err != nil {
			return err
		}
		if err := privatefs.OutsideGit(profile); err != nil {
			return err
		}
		saved.Version = 2
		saved.ProfileDir = profile
		if saved.RegistryDir == "" {
			saved.RegistryDir = s.engine.RegistryDir
		}
	}
	if err := s.checkDestinationOverlap(saved, req.Destination); err != nil {
		return err
	}
	saved.MyDriveID = tree.RootID
	saved.Request = req
	return s.finish(ctx, saved)
}

func (s *Setup) checkDestinationOverlap(saved record, destination string) error {
	if s.configRoot != "" && (overlaps(s.configRoot, destination) || overlaps(s.stateDir, destination)) {
		return errors.New("destination overlaps Grove configuration or state")
	}
	for _, directory := range []string{s.dir, saved.ProfileDir, saved.RegistryDir} {
		if overlaps(directory, destination) {
			return errors.New("destination overlaps desktop configuration or state")
		}
	}
	return nil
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
	if saved.Disconnecting {
		return errors.New("finish disconnecting this account first")
	}
	if saved.Version == 0 {
		return errors.New("no recorded setup to retry")
	}
	if m, ok := s.manager.(settingsReader); ok && saved.Complete {
		cfg, login, err := m.settings(ctx, saved)
		if err != nil {
			return err
		}
		saved.Request.TwoWay = cfg.Mode == daemon.ModeTwoWay
		saved.Request.AtLogin = login
		saved.Request.FolderIDs = nil
	}
	return s.finish(ctx, saved)
}

// Both accounts must reserve destinations in the same registry even if
// the desktop was restarted with a different XDG_STATE_HOME.
func (s *Setup) sharedRegistry(saved record) (path string, err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.configRoot, "accounts.lock"))
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	file := filepath.Join(s.configRoot, "accounts.json")
	var settings struct{ RegistryDir string }
	if err := privatefs.ReadJSON(file, &settings); err != nil {
		if _, statErr := os.Lstat(file); !errors.Is(statErr, os.ErrNotExist) {
			return "", err
		}
		settings.RegistryDir = saved.RegistryDir
		for _, name := range []string{"desktop", "desktop2"} {
			var peer record
			peerFile := filepath.Join(s.configRoot, name, "setup.json")
			if _, err := os.Lstat(peerFile); errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err := privatefs.ReadJSON(peerFile, &peer); err != nil {
				return "", err
			}
			if !filepath.IsAbs(peer.RegistryDir) {
				return "", errors.New("invalid account registry")
			}
			settings.RegistryDir = peer.RegistryDir
		}
		if err := privatefs.WriteJSON(file, settings); err != nil {
			return "", err
		}
	}
	if !filepath.IsAbs(settings.RegistryDir) || (saved.Prepared && saved.RegistryDir != settings.RegistryDir) {
		return "", errors.New("cannot verify shared account registry")
	}
	return settings.RegistryDir, nil
}

func (s *Setup) finish(ctx context.Context, saved record) error {
	if s.configRoot != "" && !saved.Prepared {
		registry, err := s.sharedRegistry(saved)
		if err != nil {
			return err
		}
		if overlaps(registry, saved.Request.Destination) {
			return errors.New("destination overlaps account registry")
		}
		saved.RegistryDir = registry
	}
	req := saved.Request
	engine := s.engine
	engine.SharedAccess = true
	engine.SkipUnsupportedDownloads = !req.TwoWay
	engine.RegistryDir = saved.RegistryDir
	if req.TwoWay {
		token, err := auth.LoadRecord(s.token(saved))
		scope, _ := auth.Scope("read-write")
		if err != nil || !slices.Contains(token.Scopes, scope) {
			return errors.New("sign in with read-write access for two-way sync")
		}
	}
	if !saved.Prepared {
		if err := s.manager.Preflight(ctx, saved.ProfileDir, saved.RegistryDir, saved.Request.mode()); err != nil {
			return err
		}
		if err := privatefs.WriteJSON(s.recordPath(), saved); err != nil {
			return err
		}
		err := engine.PrepareDownload(ctx, syncengine.Options{
			ProfileDir: saved.ProfileDir, TokenFile: s.token(saved), RemoteRoot: req.RootID,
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
	if err := s.verifyPreparedProfile(ctx, engine, saved); err != nil {
		return err
	}
	if err := s.manager.Ensure(ctx, saved.ProfileDir, saved.RegistryDir, saved.Request.mode(), req.AtLogin); err != nil {
		return err
	}
	saved.Complete = true
	return privatefs.WriteJSON(s.recordPath(), saved)
}

func (s *Setup) verifyPreparedProfile(ctx context.Context, engine syncengine.Service, saved record) error {
	req := saved.Request
	summary, err := engine.InspectProfile(ctx, saved.ProfileDir)
	if errors.Is(err, privatefs.ErrLocked) {
		return errors.New("profile is busy; wait for sync and try again")
	}
	if err != nil {
		return errors.New("profile verification failed")
	}
	if summary.Binding.RemoteRoot != req.RootID || summary.Binding.LocalDir != req.Destination || summary.Binding.TokenFile != s.token(saved) {
		return errors.New("profile binding no longer matches setup")
	}
	if req.TwoWay && !summary.PopulationComplete {
		if _, err := engine.RunExisting(ctx, saved.ProfileDir, summary.Binding, false); err != nil {
			return errors.New("initial download failed, retry setup: " + err.Error())
		}
		populated, err := engine.InspectProfile(ctx, saved.ProfileDir)
		if err != nil || populated.Binding != summary.Binding || !populated.PopulationComplete {
			return errors.New("initial download incomplete, retry setup before enabling uploads")
		}
	}
	return nil
}

func (s *Setup) canEdit(saved record) bool {
	if saved.Prepared {
		return false
	}
	_, err := os.Lstat(filepath.Join(saved.ProfileDir, "state.json"))
	return errors.Is(err, os.ErrNotExist)
}

func connectionKey(saved record) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(saved.ProfileDir+"\x00"+saved.Generation+"\x00"+saved.Request.Destination+"\x00"+saved.Request.RootID)))
}

func (s *Setup) otherConfigured() bool {
	if s.configRoot == "" {
		return false
	}
	sibling := "desktop2"
	if s.instance == "desktop2" {
		sibling = "desktop"
	}
	peer := Setup{dir: filepath.Join(s.configRoot, sibling)}
	saved, err := peer.savedRecord()
	if err != nil || saved.Version != 0 {
		return true
	}
	_, err = os.Lstat(peer.token(saved))
	return !errors.Is(err, os.ErrNotExist)
}

func (s *Setup) Status(ctx context.Context) Status {
	view := Status{Stage: "setup", OtherConfigured: s.otherConfigured()}
	saved, err := s.readRecord()
	if err != nil {
		view.Stage, view.Message = "error", err.Error()
		return view
	}
	if saved.ResetKey != "" {
		view.Stage, view.ResetKey = "reset", saved.ResetKey
		view.Message = "Sync stopped. Finish resetting Grove before signing in again."
		return view
	}
	if saved.Disconnecting {
		view.Stage = "disconnect"
		view.Message = "Sync stopped. Finish disconnecting before signing in again."
		return view
	}
	if saved.Version == 0 {
		token, err := auth.LoadRecord(s.token(saved))
		view.SignedIn = err == nil
		scope, _ := auth.Scope("read-write")
		view.TwoWay = view.SignedIn && slices.Contains(token.Scopes, scope)
		return view
	}
	if saved.Prepared {
		view.ConnectionKey = connectionKey(saved)
	}
	view.ShowUnchanged = saved.ShowUnchanged
	if m, ok := s.manager.(settingsReader); ok && saved.Complete {
		cfg, login, err := m.settings(ctx, saved)
		if err != nil {
			view.Stage = "error"
			view.Destination = saved.Request.Destination
			view.Sync, _ = daemon.Inspect(ctx, saved.ProfileDir, s.engine)
			view.Message = err.Error()
			return view
		}
		view.Limits = cfg.Limits
		view.IntervalSeconds = int64(cfg.Interval / time.Second)
		view.WatchLocal = cfg.WatchLocal
		view.Paused = cfg.Paused
		if last, err := daemon.LoadRecord(saved.ProfileDir); err == nil && last != nil {
			view.Queued = last.RequestID != cfg.RequestID
		}
		saved.Request.TwoWay = cfg.Mode == daemon.ModeTwoWay
		saved.Request.AtLogin = login
	}
	view.TwoWay = saved.Request.TwoWay
	view.Destination, view.AtLogin = saved.Request.Destination, saved.Request.AtLogin
	view.Stage = "pending"
	view.CanEdit = s.canEdit(saved)
	if view.CanEdit {
		view.Draft = &saved.Request
	}
	if saved.Prepared {
		s.readServiceStatus(ctx, saved, &view)
	}
	if saved.Complete {
		view.Stage = "ready"
	}
	return view
}

func (s *Setup) readServiceStatus(ctx context.Context, saved record, view *Status) {
	var err error
	view.Stage = "service"
	view.Sync, err = daemon.Inspect(ctx, saved.ProfileDir, s.engine)
	if err != nil {
		view.Message = "Profile status unavailable. Check the user service and Grove recovery status."
	}
	if profile := view.Sync.Profile; profile != nil {
		view.Shortcuts = profile.Shortcuts
		view.SkippedFiles = profile.SkippedFiles
		view.NeedsDownload = profile.NeedsDownload
		view.RecoveryPath = profile.RecoveryPath
		view.ConflictPaths = profile.ConflictPaths
	}
	view.Service, err = s.manager.State(ctx, saved.ProfileDir, saved.RegistryDir, saved.Request.mode())
	if err != nil {
		view.Message = "Could not read the Grove user service."
	}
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

func (s *Setup) ConfigDir() string { return s.dir }
