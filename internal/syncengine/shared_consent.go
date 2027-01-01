package syncengine

import (
	"context"
	"errors"
	"os"

	"github.com/torfstack/grove/internal/drive"
)

// SetSharedWrites is separate from both My Drive direction and offline consent.
func (s Service) SetSharedWrites(ctx context.Context, profile string, binding Binding, key string, enable bool) (err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != binding || !s.SharedAccess {
		return errors.New("shared folder connection changed")
	}
	for i, f := range state.Shared {
		if f.key() != key || !f.Enabled || f.AliasOf != "" {
			continue
		}
		if f.uploadPending() {
			return errors.New("finish shared upload recovery first")
		}
		if enable {
			if !state.PopulationComplete || state.Selection.NeedsDownload() || state.sharedRecovery() || !f.Ready || f.Root == nil || f.Missing || len(f.Conflicts) > 0 {
				return errors.New("finish the shared download and resolve any changes first")
			}
			if _, err = s.shortcutLinks(ctx, opts, state, key, true); err != nil {
				return err
			}
			if err = f.verifyClean(ctx, state); err != nil {
				return err
			}
		}
		state.Shared[i].TwoWay = enable
		if err = ctx.Err(); err != nil {
			return err
		}
		return saveState(opts.ProfileDir, state)
	}
	return errors.New("keep this shared folder offline first")
}

func (f SharedFolder) verifyClean(ctx context.Context, state State) error {
	var parent *os.Root
	var err error
	if f.direct() {
		parent, err = state.openSibling()
	} else {
		parent, err = os.OpenRoot(state.Binding.LocalDir)
	}
	if err != nil {
		return errSharedUnavailable
	}
	defer func() { _ = parent.Close() }()
	if err = rootPath(parent, f.Path); err != nil {
		return err
	}
	root, err := openIdentifiedRoot(parent, f.localRoot(), *f.Root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if !markedSharedRoot(root) {
		return errSharedUnavailable
	}
	local, err := scanLocalScope(ctx, root, map[string]bool{sharedMarker: true}, f.include())
	if err != nil {
		return err
	}
	if err = validateLocal(local, f.Completed); err != nil || len(local) != len(f.Completed) {
		return errors.New("move existing local changes outside this folder and sync again before allowing uploads")
	}
	return nil
}

// ReviewSharedConflict releases local staging only after the user reviewed the
// exact conflict and Drive still retains the competing revisions.
func (s Service) ReviewSharedConflict(ctx context.Context, profile string, binding Binding, key, reviewed string) (err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if !s.SharedAccess || state.Binding != binding || reviewed == "" {
		return errSharedUnavailable
	}
	for i, f := range state.Shared {
		if f.key() != key || f.TwoWay || !f.Enabled || f.Root == nil || f.Missing || f.Transaction != nil || len(f.Conflicts) != 1 || f.Conflicts[0].ID != reviewed {
			continue
		}
		c := f.Conflicts[0]
		if err = f.verifyClean(ctx, state); err != nil {
			return err
		}
		if err = verifyConflictStages(profile, c, conflictCandidates(c)); err != nil {
			return err
		}
		if err = s.verifySharedRevisions(ctx, opts, state, f, c); err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		parent := executor{profileDir: profile, state: &state, save: func() error { return saveState(profile, state) }}
		return parent.sharedExecutor(i, nil).conflicts().forgetConflict(ctx, c)
	}
	return errors.New("stop uploads and review the current shared edit first")
}

func (s Service) verifySharedRevisions(ctx context.Context, opts Options, state State, f SharedFolder, c Conflict) (err error) {
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeAPI, err := open(ctx, opts.TokenFile, "read-only")
	if err != nil {
		return err
	}
	defer closeResult(closeAPI, &err)
	revisions, ok := api.(drive.SyncMutationAPI)
	if !ok {
		return errSharedUnavailable
	}
	if f.direct() {
		scan, err := scanDirect(ctx, api, f, state.rules())
		if err != nil || scan.paths[c.Path].ID != c.RemoteID {
			return errSharedUnavailable
		}
		return verifyKeptRevisions(ctx, revisions, c)
	}
	snapshot, err := state.scanForRun(ctx, api, opts.RemoteRoot, true)
	if err != nil {
		return err
	}
	for _, link := range snapshot.shortcuts {
		if !f.matches(link) {
			continue
		}
		ctx = drive.WithTargetKey(ctx, link.Remote)
		scan, err := scanShared(ctx, api, link, state.rules())
		if err != nil || scan.paths[c.Path].ID != c.RemoteID {
			return errSharedUnavailable
		}
		return verifyKeptRevisions(ctx, revisions, c)
	}
	return errSharedUnavailable
}

func verifyKeptRevisions(ctx context.Context, revisions drive.SyncMutationAPI, c Conflict) error {
	list, err := revisions.ListRevisions(ctx, c.RemoteID)
	if err != nil {
		return err
	}
	kept := map[string]drive.Revision{}
	for _, rev := range list {
		if rev.KeepForever {
			kept[rev.ID] = rev
		}
	}
	for _, candidate := range conflictCandidates(c) {
		rev := kept[candidate.RevisionID]
		if rev.MD5 != candidate.MD5 || !rev.HasSize || rev.Size != candidate.Size {
			return errors.New("cannot verify that Drive still has every saved edit")
		}
	}
	return nil
}
