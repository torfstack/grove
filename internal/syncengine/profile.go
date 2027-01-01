package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

type ProfileSummary struct {
	Shortcuts          []ShortcutChoice `json:"-"`
	SharedWrites       bool             `json:"-"`
	SkippedFiles       []SkippedFile    `json:"-"`
	Selection          *Selection
	RecoveryPath       string
	ConflictIDs        []string
	ConflictPaths      []string
	Binding            Binding
	PopulationComplete bool
	ConflictCount      int
	RecoveryPending    bool
}

func existingProfile(ctx context.Context, dir string) (Options, State, *privatefs.Lock, error) {
	if err := ctx.Err(); err != nil {
		return Options{}, State{}, nil, err
	}
	if dir == "" {
		return Options{}, State{}, nil, errors.New("profile directory is required")
	}
	profile, err := privatefs.Canonical(dir)
	if err != nil {
		return Options{}, State{}, nil, err
	}
	if err := privatefs.OutsideGit(profile); err != nil {
		return Options{}, State{}, nil, err
	}
	info, err := os.Lstat(profile)
	if err != nil || !info.IsDir() {
		return Options{}, State{}, nil, errors.New("existing profile directory is required")
	}
	info, err = os.Lstat(filepath.Join(profile, "state.json"))
	if err != nil || !info.Mode().IsRegular() {
		return Options{}, State{}, nil, errors.New("existing profile state is required")
	}
	lock, err := privatefs.AcquireLease(filepath.Join(profile, "profile.lock"))
	if err != nil {
		return Options{}, State{}, nil, err
	}
	success := false
	defer func() {
		if !success {
			_ = lock.Close()
		}
	}()
	state, err := readState(profile)
	if err != nil {
		return Options{}, State{}, nil, err
	}
	opts, err := canonicalOptions(Options{ProfileDir: profile, RemoteRoot: state.Binding.RemoteRoot, LocalDir: state.Binding.LocalDir, TokenFile: state.Binding.TokenFile})
	if err != nil {
		return Options{}, State{}, nil, err
	}
	binding := Binding{RemoteRoot: opts.RemoteRoot, LocalDir: opts.LocalDir, TokenFile: opts.TokenFile}
	state, err = validateState(state, binding)
	if err != nil {
		return Options{}, State{}, nil, err
	}
	if err := ctx.Err(); err != nil {
		return Options{}, State{}, nil, err
	}
	success = true
	return opts, state, lock, nil
}

func (s Service) InspectProfile(ctx context.Context, profileDir string) (summary ProfileSummary, err error) {
	_, state, lock, err := existingProfile(ctx, profileDir)
	if err != nil {
		return summary, err
	}
	defer closeResult(lock.Close, &err)
	switch {
	case state.Transaction != nil:
		op := state.Transaction.Operation
		summary.RecoveryPath = op.Entry.Path
		if summary.RecoveryPath == "" {
			summary.RecoveryPath = op.Local.Path
		}
	case state.Pending != nil:
		summary.RecoveryPath = state.Pending.Entry.Path
	default:
		summary.RecoveryPath = state.ProbePath
	}
	for _, c := range state.Conflicts[:min(5, len(state.Conflicts))] {
		summary.ConflictPaths = append(summary.ConflictPaths, c.Path)
	}
	summary.Shortcuts = state.shortcutChoices()
	summary.SharedWrites = state.hasSharedWrites()
	summary.SkippedFiles = state.SkippedFiles
	summary.Selection = state.Selection
	for _, c := range state.Conflicts {
		summary.ConflictIDs = append(summary.ConflictIDs, c.ID)
	}
	summary.Binding = state.Binding
	summary.PopulationComplete = state.PopulationComplete
	summary.ConflictCount = len(state.Conflicts)
	summary.RecoveryPending = state.Pending != nil || state.Transaction != nil || state.ProbePath != ""
	return summary, nil
}

func (s Service) RunExisting(ctx context.Context, profileDir string, expected Binding, twoWay bool) (result Result, err error) {
	opts, state, lock, err := existingProfile(ctx, profileDir)
	if err != nil {
		return result, err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != expected {
		return result, errors.New("profile binding changed")
	}
	if twoWay && !state.PopulationComplete {
		return result, errors.New("two-way sync requires a populated profile")
	}
	opts.sharedAccess = s.SharedAccess
	opts.recordActivity = s.RecordActivity
	opts.skipUnsupported = s.SkipUnsupportedDownloads && !twoWay
	opts.progress = s.Progress
	opts.beginTransfers = s.BeginTransfers
	opts.TwoWay = twoWay && !state.Selection.NeedsDownload()
	registry := s.RegistryDir
	if registry == "" {
		registry, err = registryPath()
		if err != nil {
			return result, err
		}
	}
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	access := "read-only"
	if opts.TwoWay || opts.sharedAccess && state.hasSharedWrites() {
		access = "read-write"
	}
	return runLocked(ctx, opts, registry, state, false, false, func(ctx context.Context) (drive.API, func() error, error) { return open(ctx, opts.TokenFile, access) })
}

// LockForDisconnect keeps the verified profile idle until its credentials are detached.
func (s Service) LockForDisconnect(ctx context.Context, dir string, expected Binding) (*privatefs.Lock, error) {
	_, state, lock, err := existingProfile(ctx, dir)
	if err != nil {
		return nil, err
	}
	switch {
	case state.Binding != expected:
		err = errors.New("desktop profile binding changed")
	case len(state.Conflicts) > 0:
		err = errors.New("review and resolve sync conflicts before disconnecting")
	case !state.PopulationComplete || state.sharedRecovery() || state.Pending != nil || state.Transaction != nil || state.ProbePath != "" || state.Selection.NeedsDownload():
		err = errors.New("finish the current download or sync recovery before disconnecting")
	default:
		return lock, nil
	}
	return nil, errors.Join(err, lock.Close())
}
