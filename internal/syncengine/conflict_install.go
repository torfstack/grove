package syncengine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
)

func unchangedCandidate(before Completed, c Conflict) bool {
	return before == c.Baseline && before.SHA256 == c.LocalSHA256 && before.HeadRevisionID == c.RemoteRevisionID
}

func (e *conflictHandler) resolveConflictOperation(ctx context.Context, operation Operation) error {
	conflict := *operation.Conflict
	saved := findConflict(e.snapshot().Conflicts, conflict.ID)
	if saved == nil {
		return errors.New("pending conflict candidates are missing")
	}
	if saved.Deletion {
		if operation.ResolutionSide != SideCloud {
			return errors.New("deletion conflict must be resolved through its explicit trash plan")
		}
		next := e.snapshot()
		if err := applyBaseline(&next, saved.DeletionSubtree, nil); err != nil {
			return err
		}
		next.Conflicts = withoutConflict(next.Conflicts, saved.ID)
		next.PopulationComplete = false
		return e.persist(next)
	}
	if operation.ResolutionSide == SideLocal {
		if len(operation.Before) != 1 {
			return errors.New("local resolution for an untracked same-path addition is not supported")
		}
		if unchangedCandidate(operation.Before[0], *saved) {
			return e.forgetConflict(ctx, *saved)
		}
		selected := operation
		selected.Kind = OpUpload
		selected.Conflict = saved
		return e.upload(ctx, selected)
	}
	if operation.ResolutionSide != SideCloud {
		return errors.New("invalid conflict resolution side")
	}
	return e.resolveCloudConflict(ctx, saved, operation.Entry)
}

func (e *conflictHandler) resolveCloudConflict(ctx context.Context, saved *Conflict, entry Entry) error {
	selectedConflict := *saved
	if selectedConflict.SelectedCandidate == 0 && len(conflictCandidates(selectedConflict)) == 1 {
		selectedConflict.SelectedSide = SideCloud
		selectedConflict.SelectedCandidate = 1
	}
	if err := e.installCloudCandidate(ctx, selectedConflict, entry.Remote); err != nil {
		return fmt.Errorf("install selected cloud candidate: %w", err)
	}
	state := e.snapshot()
	var baseline *Completed
	for i := range state.Completed {
		if state.Completed[i].Path == saved.Path {
			baseline = &state.Completed[i]
			break
		}
	}
	if baseline == nil || baseline.Kind != "file" {
		return errors.New("cloud conflict resolution lost its remote baseline")
	}
	local, err := scanLocalFiltered(ctx, e.root, nil, state.localScope(), state.rules(), nil)
	if err != nil {
		return err
	}
	for _, candidate := range local {
		if candidate.Path == saved.Path && !matchesLocal(*baseline, candidate) {
			selected := Operation{Kind: OpUpload, Entry: entry, Local: candidate, Before: []Completed{*baseline}, Conflict: saved, ResolutionSide: SideLocal}
			if err := e.upload(ctx, selected); err != nil {
				return fmt.Errorf("upload selected cloud candidate: %w", err)
			}
			return nil
		}
	}
	return nil

}

func findConflict(conflicts []Conflict, id string) *Conflict {
	for i := range conflicts {
		if conflicts[i].ID == id {
			return &conflicts[i]
		}
	}
	return nil
}

func (e *conflictHandler) forgetConflict(ctx context.Context, conflict Conflict) error {
	next := e.snapshot()
	next.Conflicts = withoutConflict(next.Conflicts, conflict.ID)
	if err := e.persist(next); err != nil {
		return err
	}
	return e.removeConflictStages(ctx, conflict)
}

func (e *conflictHandler) removeConflictStages(ctx context.Context, conflict Conflict) error {
	for _, stage := range []struct {
		path     string
		identity *FileIdentity
	}{{conflict.LocalStagePath, conflict.LocalStageIdentity}} {
		if stage.path != "" && stage.identity != nil {
			if err := removeStage(e.profileDir, stage.path, stage.identity); err != nil {
				return err
			}
		}
	}
	for _, candidate := range conflictCandidates(conflict) {
		if candidate.StagePath != "" && candidate.StageIdentity != nil && !conflictUsesStage(e.snapshot().Conflicts, candidate.StagePath) {
			if err := removeVerifiedStageIfPresent(ctx, e.profileDir, candidate.StagePath, candidate.StageIdentity, candidate.SHA256, candidate.MD5, candidate.Size); err != nil {
				return fmt.Errorf("remove cloud candidate stage %q: %w", candidate.StagePath, err)
			}
		}
	}
	return nil
}

func (e *conflictHandler) installCloudCandidate(ctx context.Context, conflict Conflict, head drive.File) error {
	candidate, err := selectedCloudCandidate(conflict)
	if err != nil {
		return err
	}
	cloudSize := candidate.Size
	if err := verifyPrivateStage(e.profileDir, candidate.StagePath, candidate.StageIdentity, candidate.SHA256, candidate.MD5, cloudSize); err != nil {
		return err
	}
	current, err := e.inspectFile(ctx, conflict.Path, Completed{Kind: "file", Size: conflict.LocalSize, SHA256: conflict.LocalSHA256})
	if err != nil {
		cloudPresent, cloudErr := e.inspectFile(ctx, conflict.Path, Completed{Kind: "file", Size: cloudSize, SHA256: candidate.SHA256})
		if cloudErr != nil || !cloudPresent {
			return failedPrivately("local conflict candidate changed", err)
		}
	} else if !current {
		return errors.New("local conflict candidate is missing")
	}
	temp := filepath.Join(filepath.Dir(conflict.Path), ".grove-conflict-"+nonce())
	if err = rootPath(e.root, temp); err != nil {
		return err
	}
	if err := e.copyCloudStage(temp, candidate); err != nil {
		return err
	}
	if err = e.root.Rename(temp, conflict.Path); err != nil {
		_ = e.root.Remove(temp)
		return errors.New("cannot install cloud conflict candidate")
	}
	if err = e.parentSync(conflict.Path); err != nil {
		return err
	}
	return e.commitCloudCandidate(ctx, conflict, candidate, head)
}

func (e *conflictHandler) copyCloudStage(temp string, candidate CloudCandidate) error {
	profileRoot, err := os.OpenRoot(e.profileDir)
	if err != nil {
		return errors.New("cannot open cloud conflict stage")
	}
	source, err := profileRoot.Open(candidate.StagePath)
	if err != nil {
		_ = profileRoot.Close()
		return errors.New("cannot open cloud conflict stage")
	}
	target, err := e.root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = source.Close()
		_ = profileRoot.Close()
		return errors.New("cannot create conflict resolution temporary file")
	}
	sha := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(target, sha), source)
	syncErr := target.Sync()
	closeTargetErr := target.Close()
	closeSourceErr := source.Close()
	closeRootErr := profileRoot.Close()
	if copyErr != nil || syncErr != nil || closeTargetErr != nil || closeSourceErr != nil || closeRootErr != nil || hex.EncodeToString(sha.Sum(nil)) != candidate.SHA256 {
		_ = e.root.Remove(temp)
		return errors.New("cannot verify cloud conflict candidate")
	}
	return nil

}

func (e *conflictHandler) commitCloudCandidate(ctx context.Context, conflict Conflict, candidate CloudCandidate, head drive.File) error {
	baselineSHA, baselineSize := candidate.SHA256, candidate.Size
	if candidate.RevisionID != conflict.RemoteRevisionID {
		baselineSHA, baselineSize = conflict.LocalSHA256, conflict.LocalSize
	}
	after := Completed{Path: conflict.Path, RemoteID: conflict.RemoteID, Version: conflict.RemoteVersion, HeadRevisionID: conflict.RemoteRevisionID, MD5: conflict.RemoteMD5, SHA256: baselineSHA, Kind: "file", Size: baselineSize}
	if head.HeadRevisionID == conflict.RemoteRevisionID {
		after.ModifiedTime = head.ModifiedTime
	}
	var before []Completed
	if conflict.Baseline.RemoteID != "" {
		before = []Completed{conflict.Baseline}
	}
	next := e.snapshot()
	if err := applyBaseline(&next, before, []Completed{after}); err != nil {
		return err
	}
	// A pending conflict must match its baseline in every recoverable snapshot.
	next.Conflicts = withoutConflict(next.Conflicts, conflict.ID)
	if err := e.persist(next); err != nil {
		return err
	}
	return e.removeConflictStages(ctx, conflict)
}
