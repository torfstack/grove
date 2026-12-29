package syncengine

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"

	"github.com/torfstack/grove/internal/drive"
)

func (e *conflictHandler) recordConflict(ctx context.Context, op Operation) error {
	if op.Conflict == nil {
		return errors.New("conflict operation has no conflict record")
	}
	conflict := *op.Conflict
	if conflict.Deletion {
		return e.recordDeletionConflict(conflict)
	}
	if conflict.Baseline.RemoteID != "" {
		if err := e.requireFile(ctx, conflict.Path, Completed{Kind: "file", Size: conflict.LocalSize, SHA256: conflict.LocalSHA256}); err != nil {
			return failedPrivately("local conflict candidate changed", err)
		}
	}
	for _, existing := range e.snapshot().Conflicts {
		if existing.ID == conflict.ID {
			return nil
		}
	}
	local, err := e.source.stageUpload(ctx, op.Local)
	if err != nil {
		return err
	}
	conflict.LocalStagePath = local.Path
	conflict.LocalStageIdentity = &local.Identity
	if op.Entry.Remote.MIMEType == drive.FolderMIME {
		return errors.New("folder conflict candidates are unsupported")
	}
	if err := e.stageCloudConflict(ctx, &conflict); err != nil {
		return err
	}
	conflict.RemoteRevisionID = op.Entry.Remote.HeadRevisionID
	conflict.CloudRevisionID = conflict.RemoteRevisionID
	conflict.CloudMD5 = conflict.RemoteMD5
	conflict.CloudSize = conflict.RemoteSize
	conflict = normalizeConflict(conflict)
	conflict.ID = conflictID(conflict)
	*op.Conflict = conflict
	next := e.snapshot()
	next.Conflicts = append(next.Conflicts, conflict)
	return e.persist(next)
}

func (e *conflictHandler) recordDeletionConflict(conflict Conflict) error {
	for _, existing := range e.snapshot().Conflicts {
		if existing.ID == conflict.ID {
			return nil
		}
	}
	next := e.snapshot()
	filtered := make([]Conflict, 0, len(next.Conflicts)+1)
	for _, existing := range next.Conflicts {
		if existing.Deletion && existing.Path == conflict.Path {
			continue
		}
		filtered = append(filtered, existing)
	}
	next.Conflicts = append(filtered, conflict)
	return e.persist(next)

}

func (e *conflictHandler) stageCloudConflict(ctx context.Context, conflict *Conflict) error {
	cloudPath := ".grove-cloud-conflict-" + nonce()
	if cloudPath == ".grove-cloud-conflict-" {
		return errors.New("cannot create cloud conflict stage identity")
	}
	profileRoot, err := os.OpenRoot(e.profileDir)
	if err != nil {
		return errors.New("cannot open private conflict profile")
	}
	cloudFile, err := profileRoot.OpenFile(cloudPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = profileRoot.Close()
		return errors.New("cannot create private cloud conflict stage")
	}
	info, err := cloudFile.Stat()
	if err != nil {
		_ = cloudFile.Close()
		_ = profileRoot.Close()
		return errors.New("cannot identify cloud conflict stage")
	}
	identity, err := fileIdentity(info)
	if err != nil {
		_ = cloudFile.Close()
		_ = profileRoot.Close()
		return err
	}
	sha, md5sum := sha256.New(), md5.New()
	w := io.MultiWriter(cloudFile, sha, md5sum)
	count := &countWriter{writer: w}
	err = e.api.Download(ctx, conflict.RemoteID, count)
	syncErr := cloudFile.Sync()
	closeErr := cloudFile.Close()
	rootSyncErr := syncProfileRoot(profileRoot)
	rootCloseErr := profileRoot.Close()
	cloudSHA := hex.EncodeToString(sha.Sum(nil))
	cloudMD5 := hex.EncodeToString(md5sum.Sum(nil))
	if err != nil || syncErr != nil || closeErr != nil || rootSyncErr != nil || rootCloseErr != nil || count.count != conflict.RemoteSize || cloudMD5 != conflict.RemoteMD5 {
		return failedPrivately("cannot verify cloud conflict candidate", err, syncErr, closeErr, rootSyncErr, rootCloseErr)
	}
	conflict.CloudStagePath = cloudPath
	conflict.CloudStageIdentity = &identity
	conflict.CloudSHA256 = cloudSHA
	return nil

}
