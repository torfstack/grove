package syncengine

import (
	"errors"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

func validateCompleted(entries []Completed) error {
	paths, ids := map[string]bool{}, map[string]bool{}
	for _, c := range entries {
		if !safeRelative(c.Path) || c.RemoteID == "" || paths[c.Path] || ids[c.RemoteID] || (c.Kind != "file" && c.Kind != "folder") {
			return errors.New("invalid journal membership")
		}
		if c.Kind == "file" && (c.Size < 0 || c.Version == "" || !validHash(c.MD5, 16) || !validHash(c.SHA256, 32)) {
			return errors.New("invalid journal fingerprint")
		}
		paths[c.Path] = true
		ids[c.RemoteID] = true
	}
	return nil
}
func validateJournal(j Journal, baseline []Completed) error {
	op := j.Operation
	if op.Kind != OpReplace && op.Kind != OpMove && op.Kind != OpUpload && op.Kind != OpCreate && op.Kind != OpTrash {
		return errors.New("invalid journal operation")
	}
	switch op.Kind {
	case OpUpload, OpCreate:
		if err := validateUploadJournal(j); err != nil {
			return err
		}
	case OpTrash:
		if err := validateTrashJournal(j, baseline); err != nil {
			return err
		}
	}
	if !safeRelative(op.Entry.Path) || (op.Kind != OpCreate && len(op.Before) == 0) {
		return errors.New("invalid journal target")
	}
	if err := validateCompleted(op.Before); err != nil {
		return err
	}
	if err := validateCompleted(j.After); err != nil {
		return err
	}
	switch op.Kind {
	case OpUpload, OpCreate:
		if j.TempPath != "" || j.BackupPath != "" || j.VerifiedSHA256 != "" {
			return errors.New("upload journal contains download artifacts")
		}
	case OpReplace:
		if err := validateReplacementJournal(j, baseline); err != nil {
			return err
		}
	case OpTrash:
		if j.Phase != "intent" && j.Phase != "trash-intent" && j.Phase != "committed" {
			return errors.New("invalid trash phase")
		}
	case OpMove:
		if err := validateMoveJournal(j); err != nil {
			return err
		}
	}
	return validateJournalBaseline(j, baseline)
}

func validateJournalBaseline(j Journal, baseline []Completed) error {
	op := j.Operation
	if j.Phase == "committed" {
		known := map[string]Completed{}
		for _, c := range baseline {
			known[c.RemoteID] = c
		}
		for _, c := range j.After {
			if !reflect.DeepEqual(known[c.RemoteID], c) {
				return errors.New("committed journal disagrees with baseline")
			}
		}
	} else {
		candidate := State{Completed: baseline}
		if err := applyBaseline(&candidate, op.Before, op.Before); err != nil {
			return err
		}
	}
	return nil
}

func validateTrashJournal(j Journal, baseline []Completed) error {
	op := j.Operation
	if !safeRelative(op.Entry.Path) || len(op.Before) == 0 || len(op.RemoteSubtree) == 0 || len(j.After) != 0 || j.TempPath != "" || j.BackupPath != "" || j.VerifiedSHA256 != "" || j.StagePath != "" || j.StageIdentity != nil {
		return errors.New("invalid trash journal")
	}
	if err := validateTrashRoot(op); err != nil {
		return err
	}
	if err := validateTrashSubtree(op); err != nil {
		return err
	}
	if op.Before[0].Kind == "folder" {
		beforeIDs := map[string]Completed{}
		for _, entry := range op.Before {
			beforeIDs[entry.RemoteID] = entry
		}
		for _, entry := range baseline {
			if containsPath(op.Before[0].Path, entry.Path) && !reflect.DeepEqual(beforeIDs[entry.RemoteID], entry) {
				return errors.New("trash journal omits tracked subtree baseline")
			}
		}
	}
	if op.Conflict != nil {
		c := op.Conflict
		if !c.Deletion || c.SelectedSide != SideLocal || op.ResolutionSide != SideLocal || !reflect.DeepEqual(c.DeletionSubtree, op.Before) || !sameDeletionRemoteSubtree(c.DeletionRemoteSubtree, op.RemoteSubtree) || c.RemoteID != op.Entry.Remote.ID {
			return errors.New("invalid trash conflict selection")
		}
		if err := validateConflicts([]Conflict{*c}, op.Before, true); err != nil {
			return err
		}
	}
	return nil

}

func validateTrashRoot(op Operation) error {
	rootFound := false
	for _, entry := range op.Before {
		if !containsPath(op.Before[0].Path, entry.Path) {
			return errors.New("trash journal contains unrelated baseline")
		}
		if entry.Path == op.Before[0].Path && entry.RemoteID == op.Entry.Remote.ID && (entry.Kind == entryKind(op.Entry) || op.Conflict != nil && op.Conflict.Deletion) {
			rootFound = true
		}
	}
	if !rootFound {
		return errors.New("trash journal root does not match baseline")
	}
	return nil

}

func validateTrashSubtree(op Operation) error {
	remoteRoot := Completed{}
	remoteIDs, remotePaths := map[string]bool{}, map[string]bool{}
	for i, entry := range op.RemoteSubtree {
		if !safeRelative(entry.Path) || entry.RemoteID == "" || (entry.Kind != "file" && entry.Kind != "folder") || entry.Version == "" || remoteIDs[entry.RemoteID] || remotePaths[entry.Path] || (i > 0 && op.RemoteSubtree[i-1].Path >= entry.Path) {
			return errors.New("invalid live trash subtree")
		}
		if err := validateTrashFingerprint(entry); err != nil {
			return err
		}
		remoteIDs[entry.RemoteID], remotePaths[entry.Path] = true, true
		if entry.RemoteID == op.Entry.Remote.ID {
			remoteRoot = entry
		}
	}
	if remoteRoot.RemoteID == "" || remoteRoot.Path != op.Entry.Path || remoteRoot.Version != op.Entry.Remote.Version || remoteRoot.ModifiedTime != op.Entry.Remote.ModifiedTime || remoteRoot.MD5 != op.Entry.Remote.MD5 || remoteRoot.Size != op.Entry.Remote.Size || remoteRoot.HeadRevisionID != op.Entry.Remote.HeadRevisionID {
		return errors.New("trash journal remote root fingerprint mismatch")
	}
	for _, entry := range op.RemoteSubtree {
		if !containsPath(remoteRoot.Path, entry.Path) {
			return errors.New("invalid live trash subtree membership")
		}
		parent := filepath.Dir(entry.Path)
		if entry.RemoteID != remoteRoot.RemoteID && parent != remoteRoot.Path && parent != "." && !remotePaths[parent] {
			return errors.New("live trash subtree has an untracked parent")
		}
	}
	return nil

}

func validateTrashFingerprint(entry Completed) error {
	if entry.Kind == "file" {
		if entry.ModifiedTime == "" || entry.HeadRevisionID == "" || !validHash(entry.MD5, 16) || entry.Size < 0 {
			return errors.New("invalid live trash file fingerprint")
		}
	} else if entry.ModifiedTime == "" || entry.MD5 != "" || entry.HeadRevisionID != "" || entry.Size != 0 {
		return errors.New("invalid live trash folder fingerprint")
	}
	return nil

}

func validateReplacementJournal(j Journal, baseline []Completed) error {
	op := j.Operation
	if len(op.Before) != 1 || op.Before[0].Kind != "file" || op.Before[0].Path != op.Entry.Path || op.Before[0].RemoteID != op.Entry.Remote.ID {
		return errors.New("invalid replacement identity")
	}
	if j.Phase != "intent" && j.Phase != "cancelled" && j.Phase != "verified" && j.Phase != "backed-up" && j.Phase != "committed" {
		return errors.New("invalid replacement phase")
	}
	for _, artifact := range []struct{ path, prefix string }{{j.TempPath, ".grove-download-"}, {j.BackupPath, ".grove-backup-"}} {
		if !safeRelative(artifact.path) || !strings.HasPrefix(filepath.Base(artifact.path), artifact.prefix) || filepath.Dir(artifact.path) != filepath.Dir(op.Entry.Path) || artifact.path == op.Entry.Path {
			return errors.New("invalid journal artifact")
		}
		for _, c := range baseline {
			if c.Path == artifact.path {
				return errors.New("artifact overlaps tracked content")
			}
		}
	}
	if j.TempPath == j.BackupPath {
		return errors.New("colliding journal paths")
	}
	if j.Phase == "intent" {
		if len(j.After) != 0 || j.VerifiedSHA256 != "" {
			return errors.New("unverified replacement has result")
		}
	} else if !validHash(j.VerifiedSHA256, 32) || len(j.After) != 1 || !reflect.DeepEqual(j.After[0], completedEntry(op.Entry, j.VerifiedSHA256)) {
		return errors.New("invalid verified replacement result")
	}
	return nil

}

func validateMoveJournal(j Journal) error {
	op := j.Operation
	if j.Phase != "intent" && j.Phase != "committed" {
		return errors.New("invalid move phase")
	}
	if j.TempPath != "" || j.BackupPath != "" || j.VerifiedSHA256 != "" {
		return errors.New("invalid move artifacts")
	}
	source, err := moveSource(op)
	if err != nil {
		return err
	}
	if source.Path == op.Entry.Path || (source.Kind == "folder" && containsPath(source.Path, op.Entry.Path)) {
		return errors.New("invalid move paths")
	}
	for _, c := range op.Before {
		if !containsPath(source.Path, c.Path) {
			return errors.New("move contains unrelated baseline")
		}
	}
	expected := remapBaseline(op.Before, source.Path, op.Entry.Path)
	sort.Slice(expected, func(i, j int) bool { return expected[i].Path < expected[j].Path })
	if !reflect.DeepEqual(expected, j.After) {
		return errors.New("invalid move result")
	}
	return nil

}

func validateUploadJournal(j Journal) error {
	if err := validateUploadIntent(j); err != nil {
		return err
	}
	if err := validateUploadStage(j); err != nil {
		return err
	}
	if err := validateCandidateCaptures(j); err != nil {
		return err
	}
	if err := validateUploadResult(j); err != nil {
		return err
	}
	return validateResolutionJournal(j)

}

func validateUploadIntent(j Journal) error {
	op := j.Operation
	switch op.Kind {
	case OpUpload:
		if j.Phase != "retired" && j.Phase != "staged" && j.Phase != "pin-intent" && j.Phase != "pinned" && j.Phase != "upload-intent" && j.Phase != "uploaded" && j.Phase != "capture-intent" && j.Phase != "conflict-captured" && j.Phase != "committed" {
			return errors.New("invalid upload phase")
		}
		if !safeRelative(op.Entry.Path) || op.Local.Path != op.Entry.Path || op.Local.Kind != "file" || len(op.Before) != 1 || op.Before[0].Kind != "file" || op.Before[0].Path != op.Entry.Path || op.Before[0].RemoteID != op.Entry.Remote.ID || j.PreflightRevisionID == "" || j.PreflightRevisionID != op.Entry.Remote.HeadRevisionID {
			return errors.New("invalid upload baseline")
		}
		if err := validateCompleted(op.Before); err != nil {
			return err
		}
	case OpCreate:
		if j.Phase != "retired" && j.Phase != "staged" && j.Phase != "create-intent" && j.Phase != "created" && j.Phase != "verified" && j.Phase != "committed" {
			return errors.New("invalid create phase")
		}
		if !safeRelative(op.Local.Path) || op.Local.Path != op.Entry.Path || (op.Local.Kind != "file" && op.Local.Kind != "folder") || len(op.Before) != 0 || j.AllocatedID == "" || op.Entry.Remote.ID != j.AllocatedID || j.OperationMarker == "" || j.PreflightRevisionID != "" || j.PinnedRevisionID != "" || j.PreflightPinWasKept != nil {
			return errors.New("invalid create intent")
		}
	default:
		return errors.New("invalid upload operation")
	}
	return nil

}

func validateUploadStage(j Journal) error {
	op := j.Operation
	if op.Local.Kind == "file" {
		if !safeRelative(j.StagePath) || !strings.HasPrefix(filepath.Base(j.StagePath), ".grove-upload-") || j.StageIdentity == nil || j.StageIdentity.Inode == 0 || !validHash(j.StageSHA256, 32) || !validHash(j.StageMD5, 16) || j.StageSize < 0 || j.StageSize != op.Local.Size || j.StageSHA256 != op.Local.SHA256 {
			return errors.New("invalid upload stage record")
		}
	} else if j.StagePath != "" || j.StageIdentity != nil || j.StageSHA256 != "" || j.StageMD5 != "" || j.StageSize != 0 {
		return errors.New("folder create has upload stage")
	}
	if op.Kind == OpUpload && j.Phase != "retired" && j.Phase != "staged" && j.Phase != "pin-intent" && j.PinnedRevisionID != j.PreflightRevisionID {
		return errors.New("preflight revision is not pinned")
	}
	return nil

}

func validateCandidateCaptures(j Journal) error {
	seen := map[string]bool{}
	for _, id := range j.CompetingRevisionIDs {
		if id == "" || seen[id] {
			return errors.New("invalid competing revision identity")
		}
		seen[id] = true
	}
	if len(j.CandidateCaptures) == 0 {
		return nil
	}
	if j.Operation.Kind != OpUpload || len(j.CandidateCaptures) > len(j.CompetingRevisionIDs) {
		return errors.New("invalid candidate capture collection")
	}
	capturedIDs, capturedStages := map[string]bool{}, map[string]bool{}
	for i, capture := range j.CandidateCaptures {
		candidate := capture.Candidate
		if !seen[candidate.RevisionID] || capturedIDs[candidate.RevisionID] || !validHash(candidate.MD5, 16) || candidate.Size < 0 || !safeRelative(candidate.StagePath) || !strings.HasPrefix(filepath.Base(candidate.StagePath), ".grove-cloud-conflict-") || capturedStages[candidate.StagePath] {
			return errors.New("invalid candidate capture identity")
		}
		if i > 0 && !cloudCandidateLess(j.CandidateCaptures[i-1].Candidate, candidate) {
			return errors.New("candidate captures are not in stable order")
		}
		if err := validateCandidateStage(capture); err != nil {
			return err
		}
		capturedIDs[candidate.RevisionID] = true
		capturedStages[candidate.StagePath] = true
	}
	return nil

}

func validateCandidateStage(capture CandidateCapture) error {
	candidate := capture.Candidate
	if candidate.ModifiedTime != "" {
		if _, err := time.Parse(time.RFC3339Nano, candidate.ModifiedTime); err != nil {
			return errors.New("invalid candidate capture timestamp")
		}
	}
	switch capture.Phase {
	case "pin-intent", "pinned":
		if candidate.StageIdentity != nil || candidate.SHA256 != "" {
			return errors.New("uncaptured candidate has stage ownership")
		}
	case "capture-intent":
		if candidate.StageIdentity == nil || candidate.StageIdentity.Inode == 0 || candidate.SHA256 != "" {
			return errors.New("candidate capture intent lacks stage identity")
		}
	case "captured":
		if candidate.StageIdentity == nil || candidate.StageIdentity.Inode == 0 || !validHash(candidate.SHA256, 32) {
			return errors.New("captured candidate lacks verified stage")
		}
	default:
		return errors.New("invalid candidate capture phase")
	}
	return nil

}

func validateUploadResult(j Journal) error {
	if j.Phase == "capture-intent" && (!safeRelative(j.CloudStagePath) || !strings.HasPrefix(filepath.Base(j.CloudStagePath), ".grove-cloud-conflict-") || j.CloudStageIdentity == nil || j.CloudStageIdentity.Inode == 0 || j.CloudRevisionID == "" || !validHash(j.CloudMD5, 16) || j.CloudSize < 0 || len(j.After) != 1) {
		return errors.New("invalid cloud conflict capture intent")
	}
	if j.Phase == "conflict-captured" && (j.CloudStagePath == "" || j.CloudStageIdentity == nil || !validHash(j.CloudSHA256, 32) || j.CloudRevisionID == "" || !validHash(j.CloudMD5, 16) || j.CloudSize < 0 || len(j.After) != 1) {
		return errors.New("conflict revision was not preserved")
	}
	if j.Phase == "conflict-captured" && len(j.CandidateCaptures) > 0 {
		if len(j.CandidateCaptures) != len(j.CompetingRevisionIDs) {
			return errors.New("conflict candidate set is incomplete")
		}
		for _, capture := range j.CandidateCaptures {
			if capture.Phase != "captured" {
				return errors.New("conflict candidate set contains an incomplete stage")
			}
		}
	}
	if j.Phase != "committed" && j.Phase != "verified" && j.Phase != "uploaded" && j.Phase != "capture-intent" && j.Phase != "conflict-captured" && len(j.After) != 0 {
		return errors.New("uncommitted upload has a result baseline")
	}
	if (j.Phase == "committed" || j.Phase == "uploaded" || j.Phase == "capture-intent" || j.Phase == "conflict-captured") && len(j.After) != 1 {
		return errors.New("committed upload has no result baseline")
	}
	return nil

}
