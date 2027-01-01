package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func (m *Systemd) settings(ctx context.Context, saved record) (daemon.Config, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir {
		return cfg, false, errors.New("cannot verify desktop configuration")
	}
	unit, err := m.properties(ctx)
	if err != nil || !m.matches(unit) || (unit["UnitFileState"] != "enabled" && unit["UnitFileState"] != "disabled") {
		return cfg, false, errors.New("cannot verify desktop login setting")
	}
	return cfg, unit["UnitFileState"] == "enabled", nil
}

type Change struct {
	SharedTrail        []string
	SharedPreview      syncengine.SharedPreview
	ShortcutKey        string
	SharedConflict     string
	KeepOffline        bool
	expectedConnection string
	SelectionRevision  string
	Limits             *drive.Limits
	Action             string
	Ignore             *syncengine.IgnorePreview
	Resolution         *Resolution
	Seconds            int64
	FolderIDs          []string
}

func (s *Setup) ChangeForConnection(ctx context.Context, key string, c Change) error {
	if key == "" {
		return errors.New("desktop account changed")
	}
	c.expectedConnection = key
	return s.Change(ctx, c)
}

func (s *Setup) Change(ctx context.Context, c Change) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	m, ok := s.manager.(*Systemd)
	if !ok || err != nil || !saved.Complete {
		return errors.New("complete desktop setup first")
	}
	if c.expectedConnection != "" && connectionKey(saved) != c.expectedConnection {
		return errors.New("desktop account changed")
	}
	if c.Action == "show-unchanged" || c.Action == "hide-unchanged" {
		saved.ShowUnchanged = c.Action == "show-unchanged"
		return privatefs.WriteExistingJSON(s.recordPath(), saved)
	}
	cfg, login, err := m.settings(ctx, saved)
	if err != nil {
		return err
	}
	state, err := m.State(ctx, cfg.ProfileDir, cfg.RegistryDir, cfg.Mode)
	if err == nil && c.Action == "watch-off" && cfg.WatchLocal && (state == "failed" || state == "inactive") {
		cfg.WatchLocal = false
		return cfg.SaveDesktop()
	}
	if err != nil || state != "active" {
		return errors.New("start the verified Grove service first")
	}
	switch c.Action {
	case "login-on", "login-off":
		return m.setLogin(ctx, login, c.Action == "login-on")
	case "pause", "resume", "sync":
		return control(cfg, c.Action)
	case "bandwidth":
		if c.Limits == nil || !c.Limits.Valid() {
			return errors.New("choose whole numbers from 0 to 1048576 KiB/s")
		}
		cfg.Limits = *c.Limits
		return cfg.SaveDesktop()
	case "watch-on", "watch-off":
		if cfg.Mode != daemon.ModeTwoWay {
			return errors.New("local watching requires two-way sync")
		}
		cfg.WatchLocal = c.Action == "watch-on"
		return cfg.SaveDesktop()
	case "interval":
		if c.Seconds < 1 || c.Seconds > int64((1<<63-1)/time.Second) {
			return errors.New("choose a positive interval in seconds")
		}
		cfg.Interval = time.Duration(c.Seconds) * time.Second
		return cfg.SaveDesktop()
	}
	return s.changeProfile(ctx, c, cfg, saved)
}

func (s *Setup) changeProfile(ctx context.Context, c Change, cfg daemon.Config, saved record) (err error) {
	guard, err := cfg.LockSettings()
	if err != nil {
		return errors.New("wait for the current sync to finish and try again")
	}
	defer func() { err = errors.Join(err, guard.Close()) }()
	engine := s.engine
	engine.RegistryDir = cfg.RegistryDir
	engine.SharedAccess = true
	engine.SkipUnsupportedDownloads = cfg.Mode == daemon.ModeDownload
	engine.Bandwidth = cfg.Bandwidth()
	summary, err := engine.InspectProfile(ctx, cfg.ProfileDir)
	if err != nil || summary.Binding != (syncengine.Binding{RemoteRoot: saved.Request.RootID, LocalDir: saved.Request.Destination, TokenFile: s.token(saved)}) {
		return errors.New("cannot verify the sync profile")
	}
	if c.Action == "reauthorize" {
		if summary.SharedWrites {
			cfg.Mode = daemon.ModeTwoWay
		}
		return s.reauthorize(ctx, cfg, saved)
	}
	if c.Action == "restore" {
		if cfg.Mode != daemon.ModeTwoWay || cfg.Paused || summary.PopulationComplete {
			return errors.New("no active interrupted restoration")
		}
		_, err := engine.RunExisting(ctx, cfg.ProfileDir, summary.Binding, false)
		return err
	}
	if c.Action == "resolve" {
		if cfg.Mode != daemon.ModeTwoWay || cfg.Paused {
			return errors.New("resolution requires active two-way sync")
		}
		if c.Resolution == nil || !c.Resolution.Confirmed {
			return errors.New("confirm the selected version first")
		}
		choice := c.Resolution
		if err := engine.ResolveReviewedConflict(ctx, profileOptions(saved, s.token(saved)), choice.ID, choice.Side, choice.Ordinal); err != nil {
			return errors.New("cannot verify resolution. Check sync status and review the current versions before retrying")
		}
		return nil
	}
	if c.SelectionRevision != "" && c.SelectionRevision != selectionRevision(summary.Selection) {
		return errors.New("folder selection changed, review settings again")
	}
	return s.changePopulatedProfile(ctx, c, cfg, saved, engine, summary)
}

func (s *Setup) changePopulatedProfile(ctx context.Context, c Change, cfg daemon.Config, saved record, engine syncengine.Service, summary syncengine.ProfileSummary) error {
	if summary.RecoveryPending || summary.ConflictCount != 0 || !summary.PopulationComplete {
		return errors.New("finish the initial download and resolve recovery or conflicts first")
	}
	switch c.Action {
	case "keep-shared":
		return engine.KeepShared(ctx, cfg.ProfileDir, summary.Binding, c.SharedTrail, c.SharedPreview)
	case "shared-reviewed":
		return engine.ReviewSharedConflict(ctx, cfg.ProfileDir, summary.Binding, c.ShortcutKey, c.SharedConflict)
	case "shared-upload", "shared-download":
		return s.changeSharedWrites(ctx, c, cfg, saved, engine, summary.Binding)
	case "shortcut":
		return engine.SetShortcut(ctx, cfg.ProfileDir, summary.Binding, c.ShortcutKey, c.KeepOffline)
	case "ignore":
		if c.Ignore == nil {
			return errors.New("preview ignore rules first")
		}
		return engine.ReplaceManagedIgnore(ctx, cfg.ProfileDir, summary.Binding, *c.Ignore)
	case "folders":
		if c.FolderIDs != nil && len(c.FolderIDs) == 0 {
			return errors.New("choose at least one folder or the entire root")
		}
		return engine.ReplaceManagedSelection(ctx, cfg.ProfileDir, &summary.Binding, c.FolderIDs)
	case "download":
		cfg.WatchLocal = false
		cfg.Mode = daemon.ModeDownload
		return cfg.SaveDesktop()
	case "two-way":
		if len(summary.SkippedFiles) > 0 {
			return errors.New("resolve or exclude the skipped files, then sync again before enabling uploads")
		}
		if summary.Selection.NeedsDownload() {
			return errors.New("finish downloading the selected folders before enabling uploads")
		}
		cfg.Mode = daemon.ModeTwoWay
		return s.enableUploads(ctx, cfg, saved)
	default:
		return errors.New("unknown desktop action")
	}
}

func (s *Setup) changeSharedWrites(ctx context.Context, c Change, cfg daemon.Config, saved record, engine syncengine.Service, binding syncengine.Binding) error {
	enable := c.Action == "shared-upload"
	if enable {
		record, err := auth.LoadRecord(s.token(saved))
		if err != nil {
			return err
		}
		scope, _ := auth.Scope("read-write")
		if !slices.Contains(record.Scopes, scope) {
			cfg.Mode = daemon.ModeTwoWay
			if err = s.reauthorize(ctx, cfg, saved); err != nil {
				return err
			}
		}
	}
	return engine.SetSharedWrites(ctx, cfg.ProfileDir, binding, c.ShortcutKey, enable)
}

func control(cfg daemon.Config, action string) error {
	switch action {
	case "pause":
		cfg.Paused = true
	case "resume":
		if !cfg.Paused {
			return nil
		}
		cfg.Paused = false
		cfg.RequestID++
	case "sync":
		if cfg.Paused {
			return errors.New("resume sync first")
		}
		last, err := daemon.LoadRecord(cfg.ProfileDir)
		if err != nil || last == nil {
			return errors.New("cannot verify sync status")
		}
		if last.RequestID != cfg.RequestID || last.Phase == "syncing" && last.Manual {
			return nil
		}
		cfg.RequestID++
	}
	return cfg.SaveDesktop()
}

func (m *Systemd) setLogin(ctx context.Context, old, next bool) error {
	if old == next {
		return nil
	}
	apply := func(ctx context.Context, enabled bool) error {
		action, want := "disable", "disabled"
		if enabled {
			action, want = "enable", "enabled"
		}
		if _, err := m.command(ctx, action, filepath.Base(m.unitPath)); err != nil {
			return err
		}
		unit, err := m.properties(ctx)
		if err != nil || !m.matches(unit) || unit["UnitFileState"] != want {
			return errors.New("cannot verify start at login")
		}
		return nil
	}
	if err := apply(ctx, next); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		return errors.Join(err, apply(cleanup, old))
	}
	return nil
}

func (s *Setup) enableUploads(ctx context.Context, cfg daemon.Config, saved record) (err error) {
	old, err := auth.LoadRecord(s.token(saved))
	if err != nil {
		return err
	}
	scope, _ := auth.Scope("read-write")
	if slices.Contains(old.Scopes, scope) {
		return cfg.SaveDesktop()
	}
	dir, err := os.MkdirTemp(s.dir, "consent-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	staged := filepath.Join(dir, "token.json")
	ctx, grant, err := auth.StageGrant(ctx, staged)
	if err != nil {
		return err
	}
	if _, err = s.auth.Authenticate(ctx, auth.Options{ClientSecret: old.ClientSecretPath, TokenFile: staged, Access: "read-write"}); err != nil {
		return err
	}
	if _, err = s.engine.DiscoverFolders(ctx, saved.Request.RootID, staged); err != nil {
		return errors.New("sign in with the account that owns the sync root")
	}
	granted := grant.Replacement(old)
	if !slices.Contains(granted.Scopes, scope) || granted.ClientID != old.ClientID {
		return errors.New("write consent could not be verified")
	}
	lock, err := privatefs.Acquire(s.token(saved) + ".lock")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	previous, err := auth.LoadRecord(s.token(saved))
	if err != nil {
		return err
	}
	if err = auth.ReplaceCredential(ctx, s.token(saved), granted); err != nil {
		return err
	}
	if err = cfg.SaveDesktop(); err != nil {
		return errors.Join(err, auth.ReplaceCredential(context.WithoutCancel(ctx), s.token(saved), previous))
	}
	return nil
}

func (s *Setup) Ignore(ctx context.Context, draft *string) (syncengine.IgnorePreview, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Complete {
		return syncengine.IgnorePreview{}, errors.New("complete desktop setup first")
	}
	binding := syncengine.Binding{RemoteRoot: saved.Request.RootID, LocalDir: saved.Request.Destination, TokenFile: s.token(saved)}
	engine := s.engine
	if m, ok := s.manager.(settingsReader); ok && draft != nil {
		cfg, _, err := m.settings(ctx, saved)
		if err != nil {
			return syncengine.IgnorePreview{}, err
		}
		engine.SkipUnsupportedDownloads = cfg.Mode == daemon.ModeDownload
	}
	return engine.PreviewIgnore(ctx, saved.ProfileDir, binding, draft)
}

func selectionRevision(selection *syncengine.Selection) string {
	if selection == nil {
		return "0"
	}
	return strconv.FormatUint(selection.Revision, 10)
}

type FolderSettings struct {
	Revision string
	Folders  []syncengine.SelectionFolder
	Selected []string
	All      bool
}

func (s *Setup) Shortcuts(ctx context.Context) ([]syncengine.ShortcutChoice, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Complete {
		return nil, errors.New("complete desktop setup first")
	}
	binding := syncengine.Binding{RemoteRoot: saved.Request.RootID, LocalDir: saved.Request.Destination, TokenFile: s.token(saved)}
	return s.engine.Shortcuts(ctx, saved.ProfileDir, binding)
}

func (s *Setup) Folders(ctx context.Context) (FolderSettings, error) {
	var view FolderSettings
	saved, err := s.readRecord()
	if err != nil || !saved.Complete {
		return view, errors.New("complete desktop setup first")
	}
	summary, err := s.engine.InspectProfile(ctx, saved.ProfileDir)
	if err != nil {
		return view, err
	}
	view.Revision = selectionRevision(summary.Selection)
	view.All = summary.Selection == nil || summary.Selection.Mode == "all"
	if !view.All {
		view.Selected = summary.Selection.FolderIDs
	}
	view.Folders, err = s.engine.DiscoverFolders(ctx, saved.Request.RootID, s.token(saved))
	return view, err
}

func (s *Setup) reauthorize(ctx context.Context, cfg daemon.Config, saved record) (err error) {
	if saved.MyDriveID == "" || saved.MyDriveID == "root" {
		return errors.New("this profile has no verified Google account identity")
	}
	path := s.token(saved)
	lock, err := privatefs.Acquire(path + ".lock")
	if err != nil {
		return errors.New("credentials are busy, try again")
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	old, err := auth.LoadRecord(path)
	if err != nil {
		return err
	}
	access := "read-only"
	if cfg.Mode == daemon.ModeTwoWay {
		access = "read-write"
	}
	dir, err := os.MkdirTemp(s.dir, "consent-")
	if err != nil {
		return errors.New("cannot prepare Google sign-in")
	}
	defer func() {
		if os.RemoveAll(dir) != nil {
			err = errors.Join(err, errors.New("cannot remove temporary sign-in files"))
		}
	}()
	staged := filepath.Join(dir, "token.json")
	ctx, grant, err := auth.StageGrant(ctx, staged)
	if err != nil {
		return err
	}
	if _, err = s.auth.Authenticate(ctx, auth.Options{ClientSecret: old.ClientSecretPath, TokenFile: staged, Access: access}); err != nil {
		return err
	}
	if err := verifyGrant(ctx, staged, access, saved.MyDriveID); err != nil {
		return errors.New("could not verify the original Google account, sign in with the same account")
	}
	granted := grant.Replacement(old)
	scope, _ := auth.Scope(access)
	if granted.ClientID != old.ClientID || !slices.Contains(granted.Scopes, scope) {
		return errors.New("cannot verify Google access")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return auth.ReplaceCredential(ctx, path, granted)
}

func verifyGrant(ctx context.Context, path, access, expected string) (err error) {
	session, err := auth.OpenSession(ctx, path, access)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, session.Close()) }()
	lookup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	root, err := drive.NewClient(session.HTTPClient, drive.ClientOptions{}).Get(lookup, "root")
	if err != nil || root.ID != expected || root.MIMEType != drive.FolderMIME || !root.OwnedByMe || root.DriveID != "" || root.Trashed || root.ExplicitlyTrashed {
		return errors.New("unverified account")
	}
	return nil
}
