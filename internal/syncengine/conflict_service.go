package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

func (s Service) SetConflictPolicy(ctx context.Context, opts Options, policy ConflictPolicy) error {
	if err := validateConflictPolicy(policy); err != nil {
		return err
	}
	canonical, state, lock, err := s.lockedState(opts)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err = ctx.Err(); err != nil {
		return err
	}
	state.ConflictPolicy = policy
	return saveState(canonical.ProfileDir, state)
}

func (s Service) ListConflicts(_ context.Context, opts Options) ([]Conflict, error) {
	_, state, lock, err := s.lockedState(opts)
	if err != nil {
		return nil, err
	}
	defer func() { _ = lock.Close() }()
	return append([]Conflict(nil), state.Conflicts...), nil
}

func (s Service) ConflictDetails(ctx context.Context, opts Options, id string) (ConflictDetail, error) {
	conflicts, err := s.ListConflicts(ctx, opts)
	if err != nil {
		return ConflictDetail{}, err
	}
	for _, conflict := range conflicts {
		if conflict.ID != id {
			continue
		}
		return conflict.Detail(), nil
	}
	return ConflictDetail{}, errors.New("pending conflict not found")
}

// Detail omits private staging paths and provider identifiers.
func (c Conflict) Detail() ConflictDetail {
	d := ConflictDetail{ID: c.ID, Path: c.Path}
	local := ConflictCandidateView{Side: SideLocal, Size: c.LocalSize, Selected: c.SelectedSide == SideLocal}
	if c.Deletion {
		local.Description = "deletion"
		d.Candidates = []ConflictCandidateView{local, {Side: SideCloud, Ordinal: 1, Description: "remote tree", Selected: c.SelectedSide == SideCloud}}
		return d
	}
	d.Candidates = append(d.Candidates, local)
	for i, candidate := range conflictCandidates(c) {
		d.Candidates = append(d.Candidates, ConflictCandidateView{Ordinal: i + 1, Side: SideCloud, ModifiedTime: candidate.ModifiedTime, Size: candidate.Size, Selected: c.SelectedSide == SideCloud && c.SelectedCandidate == i+1})
	}
	return d
}

func (s Service) ResolveConflict(ctx context.Context, opts Options, id string, side ConflictSide, candidateOrdinal int) error {
	return s.resolveConflict(ctx, opts, id, side, candidateOrdinal, false)
}

// ResolveReviewedConflict requires the exact ordinal displayed by Detail.
func (s Service) ResolveReviewedConflict(ctx context.Context, opts Options, id string, side ConflictSide, ordinal int) error {
	return s.resolveConflict(ctx, opts, id, side, ordinal, true)
}

func (s Service) resolveConflict(ctx context.Context, opts Options, id string, side ConflictSide, candidateOrdinal int, reviewed bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if id == "" || (side != SideLocal && side != SideCloud) || candidateOrdinal < 0 || (side == SideLocal && candidateOrdinal != 0) {
		return errors.New("invalid conflict resolution")
	}
	canonical, state, lock, err := s.lockedState(opts)
	if err != nil {
		return err
	}
	conflict, local, err := prepareResolution(ctx, canonical, state, id, side, candidateOrdinal, reviewed)
	if err != nil {
		_ = lock.Close()
		return err
	}
	candidates := conflictCandidates(*conflict)
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeAPI, err := open(ctx, canonical.TokenFile, "read-only")
	if err != nil {
		_ = lock.Close()
		return err
	}
	apiClosed := false
	defer func() {
		if !apiClosed {
			_ = closeAPI()
		}
	}()
	snapshot, err := inspectConflictRemote(ctx, canonical, state, *conflict, local, api)
	if err != nil {
		_ = lock.Close()
		return err
	}
	if !conflict.Deletion && side == SideCloud && len(candidates) > 1 {
		if err := verifySelectedRevision(ctx, api, conflict.RemoteID, candidates[conflict.SelectedCandidate-1]); err != nil {
			_ = lock.Close()
			return err
		}
	}
	closeAPIErr := closeAPI()
	apiClosed = true
	if closeAPIErr != nil {
		_ = lock.Close()
		return errors.New("cannot close remote candidate check")
	}
	if err := saveResolution(ctx, canonical, state, *conflict, snapshot); err != nil {
		_ = lock.Close()
		return err
	}
	if err = lock.Close(); err != nil {
		return errors.New("cannot release sync profile lock")
	}
	canonical.TwoWay = true
	if conflict.Deletion {
		canonical.TwoWay = side == SideLocal
		if side == SideLocal {
			canonical.deletionResolutionID = conflict.ID
		}
	}
	_, err = s.Run(ctx, canonical)
	return err
}

func prepareResolution(ctx context.Context, canonical Options, state State, id string, side ConflictSide, candidateOrdinal int, reviewed bool) (*Conflict, []LocalEntry, error) {
	conflict := findConflict(state.Conflicts, id)
	if conflict == nil {
		return nil, nil, errors.New("pending conflict not found")
	}
	candidateOrdinal, err := resolutionOrdinal(state, *conflict, side, candidateOrdinal, reviewed)
	if err != nil {
		return nil, nil, err
	}
	candidates := conflictCandidates(*conflict)
	if err := verifyConflictStages(canonical.ProfileDir, *conflict, candidates); err != nil {
		return nil, nil, err
	}
	local, err := inspectConflictLocal(ctx, canonical, state, *conflict)
	if err != nil {
		return nil, nil, err
	}
	selected := *conflict
	selected.SelectedSide = side
	selected.SelectedCandidate = candidateOrdinal
	return &selected, local, nil
}

func saveResolution(ctx context.Context, canonical Options, state State, conflict Conflict, snapshot Snapshot) error {
	state.Conflicts = replaceConflict(state.Conflicts, conflict)
	if conflict.Deletion && conflict.SelectedSide == SideCloud {
		var err error
		state, err = prepareCloudRestore(ctx, canonical, state, conflict, snapshot)
		if err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := saveState(canonical.ProfileDir, state); err != nil {
		return err
	}
	return nil
}

func resolutionOrdinal(state State, conflict Conflict, side ConflictSide, candidateOrdinal int, reviewed bool) (int, error) {
	if state.partial() && (!state.writablePath(conflict.Path) || state.Selection.NeedsDownload()) {
		return 0, errors.New("conflict is outside the active selection")
	}
	if reviewed {
		recovering := state.Pending != nil || state.Transaction != nil || state.ProbePath != "" || !state.PopulationComplete
		pendingSelection := state.Selection.NeedsDownload()
		if recovering || pendingSelection || conflict.SelectedSide != "" {
			return 0, errors.New("conflict unavailable during recovery or partial sync")
		}
		choices := conflict.Detail().Candidates
		if candidateOrdinal >= len(choices) || choices[candidateOrdinal].Side != side {
			return 0, errors.New("choose an available conflict version")
		}
		if conflict.Deletion {
			candidateOrdinal = 0
		}
	}
	if !conflict.Deletion && conflict.Baseline.RemoteID == "" && side == SideLocal {
		return 0, errors.New("local resolution is not supported for an untracked same-path addition")
	}
	candidates := conflictCandidates(conflict)
	if conflict.Deletion && candidateOrdinal != 0 {
		return 0, errors.New("deletion conflicts do not have revision candidates")
	}
	if !conflict.Deletion && side == SideCloud && (candidateOrdinal == 0 && len(candidates) > 1 || candidateOrdinal > len(candidates)) {
		return 0, errors.New("a valid cloud candidate ordinal is required")
	}
	if !conflict.Deletion && side == SideCloud && candidateOrdinal == 0 {
		candidateOrdinal = 1
	}
	return candidateOrdinal, nil
}

func verifyConflictStages(profile string, conflict Conflict, candidates []CloudCandidate) error {
	if !conflict.Deletion {
		if err := verifyPrivateStage(profile, conflict.LocalStagePath, conflict.LocalStageIdentity, conflict.LocalSHA256, "", conflict.LocalSize); err != nil {
			return err
		}
		for _, candidate := range candidates {
			if err := verifyPrivateStage(profile, candidate.StagePath, candidate.StageIdentity, candidate.SHA256, candidate.MD5, candidate.Size); err != nil {
				return err
			}
		}
	}
	return nil

}

func inspectConflictLocal(ctx context.Context, canonical Options, state State, conflict Conflict) ([]LocalEntry, error) {
	root, err := os.OpenRoot(canonical.LocalDir)
	if err != nil {
		return nil, errors.New("cannot open sync destination")
	}
	includes := state.localScope()
	local, scanErr := scanLocalFiltered(ctx, root, nil, includes, state.rules(), nil)
	closeRootErr := root.Close()
	localMatches := matchesLocalConflict(local, conflict)
	if conflict.Deletion {
		localMatches = true
		for _, entry := range local {
			if containsPath(conflict.Path, entry.Path) {
				localMatches = false
				break
			}
		}
	}
	if scanErr != nil || closeRootErr != nil || !localMatches {
		return nil, errors.New("local conflict candidate changed")
	}
	return local, nil
}

func inspectConflictRemote(ctx context.Context, canonical Options, state State, conflict Conflict, local []LocalEntry, api drive.API) (Snapshot, error) {
	snapshot, scanErr := state.scan(ctx, api, canonical.RemoteRoot)
	if scanErr == nil {
		scanErr = state.verifyRoots(snapshot, local)
	}
	remoteMatches := matchesRemoteConflict(snapshot, conflict)
	if conflict.Deletion {
		remoteMatches = matchesDeletionRemoteConflict(snapshot, conflict)
	}
	if scanErr != nil || !remoteMatches {
		return Snapshot{}, errors.New("remote conflict candidate changed")
	}
	return snapshot, nil
}

func verifySelectedRevision(ctx context.Context, api drive.API, remoteID string, selected CloudCandidate) error {
	mutationAPI, ok := api.(drive.SyncMutationAPI)
	if !ok {
		return errors.New("cloud candidate history cannot be verified")
	}
	revisions, revisionErr := mutationAPI.ListRevisions(ctx, remoteID)
	if revisionErr != nil {
		return errors.New("cloud candidate history cannot be verified")
	}
	found := false
	for _, revision := range revisions {
		if revision.ID == selected.RevisionID && revision.MD5 == selected.MD5 && revision.Size == selected.Size && revision.ModifiedTime == selected.ModifiedTime {
			found = true
			break
		}
	}
	if !found {
		return errors.New("selected cloud candidate changed")
	}
	return nil

}

func prepareCloudRestore(ctx context.Context, canonical Options, state State, conflict Conflict, snapshot Snapshot) (State, error) {
	includes := state.localScope()
	candidate := state
	if err := applyBaseline(&candidate, conflict.DeletionSubtree, nil); err != nil {
		return State{}, err
	}
	candidate.Conflicts = withoutConflict(candidate.Conflicts, conflict.ID)
	candidate.PopulationComplete = false
	ignored := map[string]bool{}
	if candidate.Pending != nil && candidate.Pending.TempPath != "" {
		ignored[filepath.Clean(candidate.Pending.TempPath)] = true
	}
	root, err := os.OpenRoot(canonical.LocalDir)
	if err != nil {
		return State{}, errors.New("cannot open sync destination")
	}
	local, scanErr := scanLocalFiltered(ctx, root, ignored, includes, state.rules(), snapshot.ignorePathKinds)
	closeRootErr := root.Close()
	if scanErr != nil || closeRootErr != nil {
		return State{}, errors.New("cannot inspect local restoration destination")
	}
	planning := candidate
	if state.filtered() {
		planning = scopedBaseline(candidate, snapshot, includes)
	}
	if _, err = BuildRestorationPlan(snapshot, local, planning); err != nil {
		return State{}, errors.New("unrelated local changes prevent cloud restoration")
	}
	return candidate, nil
}

func matchesDeletionRemoteConflict(snapshot Snapshot, conflict Conflict) bool {
	rootPath := ""
	for _, entry := range conflict.DeletionRemoteSubtree {
		if entry.RemoteID == conflict.RemoteID {
			rootPath = entry.Path
			break
		}
	}
	if rootPath == "" {
		return false
	}
	return sameDeletionRemoteSubtree(conflict.DeletionRemoteSubtree, remoteDeletionSubtree(snapshot.Entries, rootPath))
}

func (s Service) lockedState(opts Options) (Options, State, *privatefs.Lock, error) {
	canonical, err := canonicalOptions(opts)
	if err != nil {
		return Options{}, State{}, nil, err
	}
	lock, err := privatefs.Acquire(filepath.Join(canonical.ProfileDir, "profile.lock"))
	if err != nil {
		return Options{}, State{}, nil, err
	}
	state, err := loadState(canonical.ProfileDir, Binding{RemoteRoot: canonical.RemoteRoot, LocalDir: canonical.LocalDir, TokenFile: canonical.TokenFile})
	if err != nil {
		_ = lock.Close()
		return Options{}, State{}, nil, err
	}
	if !state.PopulationComplete && (state.Version != 3 || len(state.Conflicts) == 0) {
		_ = lock.Close()
		return Options{}, State{}, nil, errors.New("profile is not fully populated")
	}
	return canonical, state, lock, nil
}

func matchesLocalConflict(entries []LocalEntry, conflict Conflict) bool {
	for _, entry := range entries {
		if entry.Path == conflict.Path {
			return entry.Kind == "file" && entry.SHA256 == conflict.LocalSHA256 && entry.Size == conflict.LocalSize
		}
	}
	return false
}

func matchesRemoteConflict(snapshot Snapshot, conflict Conflict) bool {
	for _, entry := range snapshot.Entries {
		if entry.Path == conflict.Path {
			remote := entry.Remote
			return remote.ID == conflict.RemoteID && remote.MIMEType != drive.FolderMIME && !remote.Trashed && remote.OwnedByMe && remote.MD5 == conflict.RemoteMD5 && remote.Size == conflict.RemoteSize && (conflict.RemoteRevisionID == "" || remote.HeadRevisionID == conflict.RemoteRevisionID)
		}
	}
	return false
}

func replaceConflict(conflicts []Conflict, selected Conflict) []Conflict {
	result := append([]Conflict(nil), conflicts...)
	for i := range result {
		if result[i].ID == selected.ID {
			result[i] = selected
			break
		}
	}
	return result
}
