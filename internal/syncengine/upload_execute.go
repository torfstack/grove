package syncengine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
)

func (e *uploadWriter) upload(ctx context.Context, op Operation) error {
	if e.writes == nil {
		return errors.New("two-way sync requires a mutation-capable Drive API")
	}
	if op.Kind == OpCreate {
		if err := e.allocateUpload(ctx, &op); err != nil {
			return err
		}
	}
	if op.Kind == OpUpload {
		if len(op.Before) != 1 || op.Entry.Remote.HeadRevisionID == "" || op.Entry.Remote.ModifiedTime == "" {
			return errors.New("remote revision metadata is required before upload")
		}
		if err := e.currentUploadRemote(ctx, op.Entry); err != nil {
			return err
		}
	}
	if err := e.verifyWriteParent(ctx, op.Entry); err != nil {
		return err
	}
	if err := e.prepareUpload(ctx, op); err != nil {
		return err
	}
	if op.Kind == OpCreate {
		if err := e.verifyWriteParent(ctx, op.Entry); err != nil {
			return err
		}
	}
	j := *e.snapshot().Transaction
	var input drive.Create
	input.Name = filepath.Base(op.Local.Path)
	input.MIMEType = op.Entry.Remote.MIMEType
	if op.Kind == OpCreate {
		input.ParentID = op.Entry.Remote.Parents[0]
		input.Properties = map[string]string{"grove_operation": op.OperationMarker}
	}
	result, err := e.sendUpload(ctx, op, &j, input)
	if err != nil {
		return err
	}
	return e.finishUpload(ctx, op, j, input, result)
}

func (e *uploadWriter) allocateUpload(ctx context.Context, op *Operation) error {
	ids, err := e.writes.GenerateIDs(ctx, 1)
	if err != nil {
		return err
	}
	if len(ids) != 1 || ids[0] == "" {
		return errors.New("drive returned an invalid create ID")
	}
	parentID := e.remoteRoot
	parentPath := filepath.Dir(op.Local.Path)
	if parentPath != "." {
		found := false
		for _, baseline := range e.snapshot().Completed {
			if baseline.Path == parentPath && baseline.Kind == "folder" {
				parentID, found = baseline.RemoteID, true
				break
			}
		}
		if !found {
			return errors.New("local upload parent is not tracked")
		}
	}
	marker := nonce()
	if marker == "" {
		return errors.New("cannot create upload operation identity")
	}
	name := filepath.Base(op.Local.Path)
	mime := binaryUploadMIME
	if op.Local.Kind == "folder" {
		mime = drive.FolderMIME
	}
	op.Entry = Entry{Path: op.Local.Path, Remote: drive.File{ID: ids[0], Name: name, MIMEType: mime, Parents: []string{parentID}, OwnedByMe: true}}
	op.OperationMarker = marker
	return nil

}

func (e *uploadWriter) sendUpload(ctx context.Context, op Operation, j *Journal, input drive.Create) (drive.File, error) {
	if op.Local.Kind != "file" {
		j.Phase = "create-intent"
		if err := e.journal(*j); err != nil {
			return drive.File{}, err
		}
		created, createErr := e.writes.CreateWithID(ctx, j.AllocatedID, input, nil, 0)
		if createErr != nil {
			return drive.File{}, failedPrivately("remote folder creation outcome is uncertain", createErr)
		}
		return created, nil
	}
	stageRoot, err := os.OpenRoot(e.profileDir)
	if err != nil {
		return drive.File{}, errors.New("cannot open upload stage")
	}
	stage, err := stageRoot.Open(j.StagePath)
	if err != nil {
		_ = stageRoot.Close()
		return drive.File{}, errors.New("cannot open upload stage")
	}
	if err = e.prepareUploadWrite(ctx, op, j); err != nil {
		_ = stage.Close()
		_ = stageRoot.Close()
		return drive.File{}, err
	}
	var result drive.File
	if op.Kind == OpUpload {
		result, err = e.writes.UpdateContent(ctx, op.Entry.Remote.ID, drive.Update{ContentChanged: true}, stage, j.StageSize)
	} else {
		result, err = e.writes.CreateWithID(ctx, j.AllocatedID, input, stage, j.StageSize)
	}
	stageCloseErr := stage.Close()
	rootCloseErr := stageRoot.Close()
	if err != nil || stageCloseErr != nil || rootCloseErr != nil {
		return drive.File{}, failedPrivately("remote upload outcome is uncertain", err, stageCloseErr, rootCloseErr)
	}
	return result, nil
}

func (e *uploadWriter) prepareUploadWrite(ctx context.Context, op Operation, j *Journal) error {
	if op.Kind != OpUpload {
		j.Phase = "create-intent"
		return e.journal(*j)
	}
	wasKept, err := e.preflightRevisionWasKept(ctx, op.Entry.Remote.ID, j.PreflightRevisionID)
	if err != nil {
		return err
	}
	j.PreflightPinWasKept = &wasKept
	j.Phase = "pin-intent"
	if err = e.journal(*j); err != nil {
		return err
	}
	if err = e.mutation.SetRevisionKeepForever(ctx, op.Entry.Remote.ID, j.PreflightRevisionID, true); err != nil {
		return err
	}
	j.PinnedRevisionID = j.PreflightRevisionID
	j.Phase = "pinned"
	if err = e.journal(*j); err != nil {
		return err
	}
	if e.shared || e.snapshot().filtered() {
		if err = e.verifyWriteParent(ctx, op.Entry); err == nil {
			err = e.currentUploadRemote(ctx, op.Entry)
		}
		if err != nil {
			return err
		}
	}
	j.Phase = "upload-intent"
	return e.journal(*j)
}

func (e *uploadWriter) finishUpload(ctx context.Context, op Operation, j Journal, input drive.Create, result drive.File) error {
	if op.Kind == OpCreate && result.MIMEType != input.MIMEType {
		return e.verifyAndFinishCreate(ctx, j, result)
	}
	if result.ID != op.Entry.Remote.ID || result.Name != input.Name || result.MIMEType != input.MIMEType || (op.Local.Kind == "file" && (result.Size != j.StageSize || result.MD5 != j.StageMD5)) {
		return errors.New("remote upload result did not match staged content")
	}
	if op.Kind == OpUpload {
		if result.HeadRevisionID == "" || result.ModifiedTime == "" {
			return errors.New("remote upload result has no revision identity")
		}
		j.Phase = "uploaded"
		j.After = []Completed{{Path: op.Entry.Path, RemoteID: result.ID, Version: result.Version, ModifiedTime: result.ModifiedTime, HeadRevisionID: result.HeadRevisionID, MD5: result.MD5, SHA256: j.StageSHA256, Kind: "file", Size: j.StageSize}}
	} else {
		j.Phase = "verified"
		hash := ""
		if op.Local.Kind == "file" {
			hash = j.StageSHA256
		}
		j.After = []Completed{{Path: op.Local.Path, RemoteID: result.ID, Version: result.Version, ModifiedTime: result.ModifiedTime, HeadRevisionID: result.HeadRevisionID, MD5: result.MD5, SHA256: hash, Kind: op.Local.Kind, Size: result.Size}}
	}
	if err := e.journal(j); err != nil {
		return err
	}
	if op.Kind == OpUpload {
		return e.finishUploadedRevision(ctx, j, result)
	}
	return e.commitUpload(ctx, j)
}

func (e *uploadWriter) finishUploadedRevision(ctx context.Context, j Journal, result drive.File) error {
	revisions, err := e.mutation.ListRevisions(ctx, result.ID)
	if err != nil {
		return fmt.Errorf("cannot verify uploaded revision history: %w", err)
	}
	foundOld, foundHead := false, false
	competitors, historyVerified := competingRevisionIDs(revisions, j.Operation.Entry.Remote.ModifiedTime, j.PreflightRevisionID, result.HeadRevisionID)
	for _, revision := range revisions {
		foundOld = foundOld || revision.ID == j.PreflightRevisionID
		foundHead = foundHead || revision.ID == result.HeadRevisionID
	}
	if !foundOld || !foundHead || result.HeadRevisionID == "" {
		return errors.New("uploaded revision history is incomplete")
	}
	if len(competitors) > 0 || !historyVerified {
		j.CompetingRevisionIDs = competitors
		j.RevisionHistoryUnverified = !historyVerified
		if err = e.journal(j); err != nil {
			return err
		}
		for _, revisionID := range competitors {
			if err = e.mutation.SetRevisionKeepForever(ctx, result.ID, revisionID, true); err != nil {
				return &RecoveryError{Message: "cannot preserve concurrent remote revision; upload recovery is pending", Cause: err}
			}
		}
		if !historyVerified {
			return blockedRecovery("history-incomplete")
		}
		return e.captureCompetingRevisions(ctx, j, revisions)
	}
	return e.commitUpload(ctx, j)
}

func (e *uploadWriter) commitUpload(ctx context.Context, j Journal) error {
	if err := e.commitJournal(j); err != nil {
		return err
	}
	return e.cleanupRecoveredUpload(ctx, *e.snapshot().Transaction)

}

func (e *uploadWriter) preflightRevisionWasKept(ctx context.Context, fileID, revisionID string) (bool, error) {
	revisions, err := e.mutation.ListRevisions(ctx, fileID)
	if err != nil {
		return false, err
	}
	for _, revision := range revisions {
		if revision.ID == revisionID {
			return revision.KeepForever, nil
		}
	}
	return false, errors.New("preflight revision is missing before pinning")
}

func removeStage(profileDir, path string, identity *FileIdentity) error {
	if identity == nil {
		return errors.New("upload stage identity is missing")
	}
	root, err := os.OpenRoot(profileDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err = removeOwnedStage(root, path, *identity); err != nil {
		return err
	}
	return syncProfileRoot(root)
}
