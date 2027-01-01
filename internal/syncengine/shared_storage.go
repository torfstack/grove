package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
)

func sharedDir(b Binding) string { return filepath.Join(filepath.Dir(b.LocalDir), sharedDirectory) }

func (s State) leaseShared(registry, profile string) (*destinationLease, error) {
	dir := sharedDir(s.Binding)
	if registry == "" || privatefs.NoSymlinks(dir) != nil || physicalWithin(dir, s.Binding.LocalDir) || physicalWithin(s.Binding.LocalDir, dir) || physicalWithin(dir, profile) || physicalWithin(profile, dir) || physicalWithin(dir, s.Binding.TokenFile) || physicalWithin(registry, dir) {
		return nil, errSharedOverlap
	}
	if s.SharedRoot == nil {
		if err := checkInitialDestination(dir); err != nil {
			return nil, errors.New("the Shared with me folder must be empty before first use")
		}
	}
	return registerDestination(registry, profile, dir)
}

func (s State) openSibling() (*os.Root, error) {
	path := sharedDir(s.Binding)
	if s.SharedRoot == nil || privatefs.NoSymlinks(path) != nil {
		return nil, errSharedUnavailable
	}
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, errSharedUnavailable
	}
	defer func() { _ = parent.Close() }()
	return openIdentifiedRoot(parent, sharedDirectory, *s.SharedRoot)
}

func (s State) ensureSiblingMarker(root *os.Root) error {
	if markedSharedRoot(root) {
		return nil
	}
	parent, err := os.OpenRoot(filepath.Dir(s.Binding.LocalDir))
	if err != nil {
		return errSharedUnavailable
	}
	defer func() { _ = parent.Close() }()
	return markSharedRoot(parent, sharedDirectory, *s.SharedRoot)
}

func (s *State) prepareSibling(lease *destinationLease) error {
	if s.SharedRoot != nil {
		return nil
	}
	dir := sharedDir(s.Binding)
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return errSharedUnavailable
	}
	if err := lease.attachDirectory(dir); err != nil {
		return err
	}
	if err := checkInitialDestination(dir); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return errSharedUnavailable
	}
	id, err := fileIdentity(info)
	if err != nil {
		return err
	}
	parent, err := os.Open(filepath.Dir(dir))
	if err != nil {
		return errSharedUnavailable
	}
	if errors.Join(parent.Sync(), parent.Close()) != nil {
		return errors.New("cannot sync shared destination parent")
	}
	s.SharedRoot = &id
	return nil
}

func (s Service) KeepShared(ctx context.Context, profile string, binding Binding, trail []string, reviewed SharedPreview) (err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if !s.SharedAccess || state.Binding != binding || !state.canChangeShares() || state.sharedRecovery() {
		return errSharedUnavailable
	}
	l, closeAPI, err := s.openListing(ctx, opts, state, trail)
	if err != nil {
		return err
	}
	f, preview, err := l.preview(ctx)
	if err = errors.Join(err, closeAPI()); err != nil {
		return err
	}
	if preview != reviewed {
		return errors.New("shared item changed, review the download again")
	}
	lease, err := state.leaseShared(s.RegistryDir, opts.ProfileDir)
	if err != nil {
		return err
	}
	defer closeResult(lease.Close, &err)
	if err = state.prepareSibling(lease); err != nil {
		return err
	}
	root, err := state.openSibling()
	if err != nil {
		return err
	}
	defer closeResult(root.Close, &err)
	if _, err = root.Lstat(f.Path); !errors.Is(err, os.ErrNotExist) {
		return errSharedOverlap
	}
	if f.single() {
		f.Root = state.SharedRoot
	}
	state.Shared = append(state.Shared, f)
	if err = state.validateShared(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = saveState(opts.ProfileDir, state); err != nil {
		return err
	}
	return state.ensureSiblingMarker(root)
}

func (r *syncRun) syncDirect(ctx context.Context, index int, f SharedFolder) (warnings []SkippedFile, err error) {
	if !f.Enabled {
		return nil, nil
	}
	state := r.ex.state
	lease, err := state.leaseShared(r.opts.registry, r.opts.ProfileDir)
	if err != nil {
		return nil, err
	}
	defer closeResult(lease.Close, &err)
	root, err := state.openSibling()
	if err != nil {
		return nil, err
	}
	defer closeResult(root.Close, &err)
	if err = state.ensureSiblingMarker(root); err != nil {
		return nil, err
	}
	direct := *r
	owner := *r.ex
	owner.root = root
	direct.ex = &owner
	if err = owner.recoverShared(ctx, index); err != nil {
		return nil, err
	}
	if r.sharedRoots == nil {
		r.sharedRoots, err = listedRoots(ctx, owner.api)
		if err != nil {
			return nil, err
		}
	}
	source, ok := r.sharedRoots[f.Direct[0]]
	if !ok {
		return nil, errSharedUnavailable
	}
	ctx = sharedContext(ctx, source)
	scan, err := scanDirect(ctx, owner.api, f, r.rules)
	if err != nil {
		return nil, err
	}
	return direct.applyShared(ctx, index, scan)
}
