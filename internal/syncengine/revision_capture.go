package syncengine

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"sort"
	"time"

	"github.com/torfstack/grove/internal/drive"
)

func competingRevisionIDs(revisions []drive.Revision, boundary, preflight, head string) ([]string, bool) {
	boundaryTime, boundaryErr := time.Parse(time.RFC3339Nano, boundary)
	verified := boundaryErr == nil
	var ids []string
	for _, revision := range revisions {
		modified, parseErr := time.Parse(time.RFC3339Nano, revision.ModifiedTime)
		if parseErr != nil {
			verified = false
		}
		if revision.ID == preflight || revision.ID == head {
			continue
		}
		if revision.ID == "" {
			verified = false
			continue
		}
		if parseErr != nil || boundaryErr != nil {
			verified = false
			ids = append(ids, revision.ID)
		} else if !modified.Before(boundaryTime) {
			ids = append(ids, revision.ID)
		}
	}
	byID := make(map[string]drive.Revision, len(revisions))
	for _, revision := range revisions {
		byID[revision.ID] = revision
	}
	sort.Slice(ids, func(i, j int) bool {
		return revisionLess(byID[ids[i]], byID[ids[j]])
	})
	return ids, verified
}

func revisionLess(left, right drive.Revision) bool {
	return cloudCandidateLess(
		CloudCandidate{RevisionID: left.ID, ModifiedTime: left.ModifiedTime},
		CloudCandidate{RevisionID: right.ID, ModifiedTime: right.ModifiedTime},
	)
}

func (e *uploadReplay) captureCompetingRevisions(ctx context.Context, j Journal, revisions []drive.Revision) error {
	byID := make(map[string]drive.Revision, len(revisions))
	for _, revision := range revisions {
		if revision.ID == "" || byID[revision.ID].ID != "" {
			return blockedRecovery("history-incomplete")
		}
		byID[revision.ID] = revision
	}
	for _, id := range j.CompetingRevisionIDs {
		revision, ok := byID[id]
		if !ok {
			return blockedRecovery("history-incomplete")
		}
		if err := e.captureCompetingRevision(ctx, &j, revision); err != nil {
			return err
		}
	}
	if len(j.CandidateCaptures) != len(j.CompetingRevisionIDs) {
		return blockedRecovery("capture-pending")
	}
	sort.Slice(j.CandidateCaptures, func(i, k int) bool {
		return cloudCandidateLess(j.CandidateCaptures[i].Candidate, j.CandidateCaptures[k].Candidate)
	})
	first := j.CandidateCaptures[0].Candidate
	j.CloudRevisionID, j.CloudMD5, j.CloudSize = first.RevisionID, first.MD5, first.Size
	j.CloudStagePath, j.CloudStageIdentity, j.CloudSHA256 = first.StagePath, first.StageIdentity, first.SHA256
	j.Phase = "conflict-captured"
	if err := e.journal(j); err != nil {
		return err
	}
	return e.finishCapturedConflict(ctx, j)
}

func (e *uploadReplay) captureCompetingRevision(ctx context.Context, j *Journal, revision drive.Revision) error {
	if len(j.After) != 1 || revision.ID == "" || revision.ID == j.PreflightRevisionID || revision.ID == j.After[0].HeadRevisionID || !validHash(revision.MD5, 16) || !revision.HasSize || revision.Size < 0 {
		return blockedRecovery("history-incomplete")
	}
	if revision.ModifiedTime != "" {
		if _, err := time.Parse(time.RFC3339Nano, revision.ModifiedTime); err != nil {
			return blockedRecovery("history-incomplete")
		}
	}
	capture, err := e.prepareCapture(j, revision)
	if err != nil {
		return err
	}
	if capture.Phase == "captured" {
		return verifyPrivateStageContext(ctx, e.profileDir, capture.Candidate.StagePath, capture.Candidate.StageIdentity, capture.Candidate.SHA256, capture.Candidate.MD5, capture.Candidate.Size)
	}
	if capture.Phase == "capture-intent" {
		if err := removeStageIfPresent(e.profileDir, capture.Candidate.StagePath, capture.Candidate.StageIdentity); err != nil {
			return blockedRecovery("stage-unavailable")
		}
		capture.Candidate.StageIdentity = nil
		capture.Candidate.SHA256 = ""
		capture.Phase = "pinned"
		if err := e.journal(*j); err != nil {
			return err
		}
	}
	if capture.Phase == "pin-intent" || capture.Phase == "pinned" {
		if err := e.mutation.SetRevisionKeepForever(ctx, j.Operation.Entry.Remote.ID, revision.ID, true); err != nil {
			return &RecoveryError{Message: "cannot preserve concurrent remote revision; upload recovery is pending", Cause: err}
		}
		capture.Phase = "pinned"
		if err := e.journal(*j); err != nil {
			return err
		}
	}
	return e.downloadCapture(ctx, j, capture, revision)
}

func (e *uploadReplay) prepareCapture(j *Journal, revision drive.Revision) (*CandidateCapture, error) {
	var capture *CandidateCapture
	for i := range j.CandidateCaptures {
		if j.CandidateCaptures[i].Candidate.RevisionID == revision.ID {
			capture = &j.CandidateCaptures[i]
			break
		}
	}
	if capture == nil {
		path := ".grove-cloud-conflict-" + nonce()
		if path == ".grove-cloud-conflict-" {
			return nil, errors.New("cannot create cloud conflict stage identity")
		}
		entry := CandidateCapture{
			Candidate: CloudCandidate{RevisionID: revision.ID, ModifiedTime: revision.ModifiedTime, MD5: revision.MD5, Size: revision.Size, StagePath: path},
			Phase:     "pin-intent",
		}
		at := sort.Search(len(j.CandidateCaptures), func(i int) bool {
			return cloudCandidateLess(entry.Candidate, j.CandidateCaptures[i].Candidate)
		})
		j.CandidateCaptures = append(j.CandidateCaptures, CandidateCapture{})
		copy(j.CandidateCaptures[at+1:], j.CandidateCaptures[at:])
		j.CandidateCaptures[at] = entry
		capture = &j.CandidateCaptures[at]
		if err := e.journal(*j); err != nil {
			return nil, err
		}
	} else if capture.Candidate.ModifiedTime != revision.ModifiedTime || capture.Candidate.MD5 != revision.MD5 || capture.Candidate.Size != revision.Size {
		return nil, blockedRecovery("history-incomplete")
	}
	return capture, nil
}

func (e *uploadReplay) downloadCapture(ctx context.Context, j *Journal, capture *CandidateCapture, revision drive.Revision) error {
	profileRoot, err := os.OpenRoot(e.profileDir)
	if err != nil {
		return errors.New("cannot open private conflict profile")
	}
	file, err := profileRoot.OpenFile(capture.Candidate.StagePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = profileRoot.Close()
		return errors.New("cannot create private cloud conflict stage")
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		_ = profileRoot.Close()
		return errors.New("cannot identify cloud conflict stage")
	}
	identity, err := fileIdentity(info)
	if err != nil {
		_ = file.Close()
		_ = profileRoot.Close()
		return err
	}
	capture.Candidate.StageIdentity = &identity
	capture.Phase = "capture-intent"
	if err = e.journal(*j); err != nil {
		_ = file.Close()
		_ = profileRoot.Close()
		_ = removeStage(e.profileDir, capture.Candidate.StagePath, &identity)
		return err
	}
	sha, md5sum := sha256.New(), md5.New()
	count := &countWriter{writer: io.MultiWriter(file, sha, md5sum)}
	err = e.mutation.DownloadRevision(ctx, j.Operation.Entry.Remote.ID, revision.ID, count)
	syncErr := file.Sync()
	closeErr := file.Close()
	rootSyncErr := syncProfileRoot(profileRoot)
	rootCloseErr := profileRoot.Close()
	cloudSHA, cloudMD5 := hex.EncodeToString(sha.Sum(nil)), hex.EncodeToString(md5sum.Sum(nil))
	if err != nil || syncErr != nil || closeErr != nil || rootSyncErr != nil || rootCloseErr != nil || count.count != revision.Size || cloudMD5 != revision.MD5 {
		cause := errors.Join(err, syncErr, closeErr, rootSyncErr, rootCloseErr)
		if cause != nil {
			return &RecoveryError{Message: "cannot verify competing cloud revision; upload recovery is pending", Cause: cause}
		}
		return blockedRecovery("capture-pending")
	}
	capture.Candidate.SHA256 = cloudSHA
	capture.Phase = "captured"
	return e.journal(*j)
}

func (e *uploadReplay) finishCapturedConflict(ctx context.Context, j Journal) error {
	if j.Phase != "conflict-captured" || len(j.After) != 1 || j.CloudRevisionID == "" {
		return errors.New("invalid captured conflict journal")
	}
	candidates := make([]CloudCandidate, 0, len(j.CandidateCaptures))
	if len(j.CandidateCaptures) == 0 {
		candidates = append(candidates, CloudCandidate{
			RevisionID: j.CloudRevisionID, MD5: j.CloudMD5, Size: j.CloudSize,
			SHA256: j.CloudSHA256, StagePath: j.CloudStagePath, StageIdentity: j.CloudStageIdentity,
		})
	} else {
		if len(j.CandidateCaptures) != len(j.CompetingRevisionIDs) {
			return blockedRecovery("capture-pending")
		}
		for _, capture := range j.CandidateCaptures {
			if capture.Phase != "captured" {
				return blockedRecovery("capture-pending")
			}
			candidate := capture.Candidate
			if err := verifyPrivateStageContext(ctx, e.profileDir, candidate.StagePath, candidate.StageIdentity, candidate.SHA256, candidate.MD5, candidate.Size); err != nil {
				return err
			}
			candidates = append(candidates, candidate)
		}
	}
	current, err := e.api.Get(ctx, j.Operation.Entry.Remote.ID)
	if err != nil {
		return err
	}
	if !e.recoveredStructure(j, current) || current.HeadRevisionID != j.After[0].HeadRevisionID || current.ModifiedTime != j.After[0].ModifiedTime || current.Size != j.After[0].Size || current.MD5 != j.After[0].MD5 {
		return blockedRecovery("remote-changed")
	}
	if err = ctx.Err(); err != nil {
		return err
	}

	sort.Slice(candidates, func(i, k int) bool { return cloudCandidateLess(candidates[i], candidates[k]) })
	first := candidates[0]
	conflict := Conflict{
		CandidateSetVersion: 1, CloudCandidates: candidates,
		Path: j.Operation.Entry.Path, Baseline: j.After[0],
		LocalSHA256: j.StageSHA256, LocalSize: j.StageSize,
		RemoteID: j.After[0].RemoteID, RemoteVersion: j.After[0].Version,
		RemoteMD5: j.After[0].MD5, RemoteSize: j.After[0].Size, RemoteRevisionID: j.After[0].HeadRevisionID,
		CloudRevisionID: first.RevisionID, CloudMD5: first.MD5, CloudSize: first.Size,
		LocalStagePath: j.StagePath, LocalStageIdentity: j.StageIdentity,
		CloudStagePath: first.StagePath, CloudStageIdentity: first.StageIdentity, CloudSHA256: first.SHA256,
	}
	conflict.ID = conflictID(conflict)
	next := e.snapshot()
	if j.Operation.Conflict != nil {
		next.Conflicts = withoutConflict(next.Conflicts, j.Operation.Conflict.ID)
	}
	if findConflict(next.Conflicts, conflict.ID) == nil {
		next.Conflicts = append(next.Conflicts, conflict)
	}
	if err := applyBaseline(&next, j.Operation.Before, j.After); err != nil {
		return err
	}
	j.Phase = "committed"
	next.Transaction = &j
	if err := e.persist(next); err != nil {
		return err
	}
	return e.cleanupRecoveredUpload(ctx, j)
}
