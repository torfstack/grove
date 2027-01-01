package syncengine

import (
	"errors"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
)

const sharedMarker = ".grove-shared-folder"

type SharedFolder struct {
	Direct      []string      `json:"direct,omitempty"`
	DirectType  string        `json:"direct_type,omitempty"`
	AliasOf     string        `json:"alias_of,omitempty"`
	Missing     bool          `json:"missing,omitempty"`
	Ready       bool          `json:"ready,omitempty"`
	TwoWay      bool          `json:"two_way,omitempty"`
	Conflicts   []Conflict    `json:"conflicts,omitempty"`
	StageID     string        `json:"stage_id"`
	Stage       *FileIdentity `json:"stage,omitempty"`
	Path        string        `json:"path"`
	ShortcutID  string        `json:"shortcut_id"`
	TargetID    string        `json:"target_id"`
	Enabled     bool          `json:"enabled"`
	Root        *FileIdentity `json:"root,omitempty"`
	Completed   []Completed   `json:"completed,omitempty"`
	Pending     *Pending      `json:"pending,omitempty"`
	Transaction *Journal      `json:"transaction,omitempty"`
}

func (f SharedFolder) stagePath() string {
	return filepath.Join(filepath.Dir(f.Path), ".grove-shared-init-"+f.StageID)
}

func (f SharedFolder) downloads() State {
	return State{Version: 3, PopulationComplete: true, Conflicts: f.Conflicts, Completed: f.Completed, Pending: f.Pending, Transaction: f.Transaction}
}

func folderShortcut(f drive.File) bool {
	return f.MIMEType == drive.ShortcutMIME && f.TargetMIME == drive.FolderMIME && documentID.MatchString(f.TargetID) && documentID.MatchString(f.ID) && (f.TargetKey == "" || documentID.MatchString(f.TargetKey))
}

func (f SharedFolder) matches(link Entry) bool {
	return link.Path == f.Path && link.Remote.ID == f.ShortcutID && link.Remote.TargetID == f.TargetID
}

var errSharedOverlap = errors.New("shared folder overlaps another synced item or reserved path")

func (s State) validateShared() error {
	for i, f := range s.Shared {
		if !s.validDirect(f) || f.AliasOf != "" && !s.validAlias(i) {
			return errSharedOverlap
		}
		if err := f.validate(); err != nil {
			return err
		}
		for _, other := range s.Shared[:i] {
			if other.ShortcutID == f.ShortcutID || other.TargetID == f.TargetID && f.AliasOf == "" || other.direct() == f.direct() && (containsPath(other.Path, f.Path) || containsPath(f.Path, other.Path)) {
				return errSharedOverlap
			}
		}
		if err := f.checkPersonal(s.Completed); err != nil {
			return err
		}
	}
	if s.Transaction != nil {
		return s.checkSharedOperation(s.Transaction.Operation)
	}
	return nil
}

func (f SharedFolder) reserved(path string) bool {
	return !f.direct() && (containsPath(f.Path, path) || f.Root == nil && containsPath(f.stagePath(), path))
}

func (s State) excludeShared(include func(string) bool) func(string) bool {
	if len(s.Shared) == 0 {
		return include
	}
	return func(path string) bool {
		for _, f := range s.Shared {
			if f.reserved(path) {
				return false
			}
		}
		return include == nil || include(path)
	}
}

func (s State) touchesShared(path string) bool {
	for _, f := range s.Shared {
		if !f.direct() && (f.reserved(path) || containsPath(path, f.Path)) {
			return true
		}
	}
	return false
}

func (s State) checkSharedOperation(op Operation) error {
	if op.Kind == OpSkip || op.Kind == OpMkdir {
		return nil
	}
	if s.touchesShared(op.Entry.Path) || s.touchesShared(op.Local.Path) {
		return errSharedOverlap
	}
	for _, before := range op.Before {
		if s.touchesShared(before.Path) {
			return errSharedOverlap
		}
	}
	return nil
}

func (s State) checkSharedPaths(snapshot Snapshot) error {
	for _, f := range s.Shared {
		if f.direct() {
			continue
		}
		for _, item := range snapshot.Entries {
			if f.reserved(item.Path) || f.Enabled && item.Remote.ID == f.TargetID || item.Remote.ID == f.ShortcutID {
				return errSharedOverlap
			}
		}
		for _, doc := range snapshot.documents {
			if f.reserved(doc.Path) {
				return errSharedOverlap
			}
		}
		for _, item := range snapshot.skipped {
			if f.reserved(item.Path) {
				return errSharedOverlap
			}
		}
	}
	return nil
}

func (f SharedFolder) validate() error {
	if !safeRelative(f.Path) || documentPath(f.Path) || !documentID.MatchString(f.ShortcutID) || !documentID.MatchString(f.TargetID) || f.ShortcutID == f.TargetID || !validHash(f.StageID, 16) || f.Stage != nil && f.Root != nil {
		return errors.New("invalid shared folder")
	}
	if f.TwoWay && (!f.Enabled || !f.Ready || f.Root == nil) {
		return errors.New("shared writes require offline sync")
	}
	if f.Transaction != nil && (f.Transaction.Operation.Kind != OpReplace && (!f.TwoWay || !f.uploadPending()) || f.Transaction.Operation.Conflict != nil) {
		return errors.New("invalid shared download recovery")
	}
	if f.Root == nil && (len(f.Completed) > 0 || f.Pending != nil || f.Transaction != nil) {
		return errors.New("missing shared folder identity")
	}
	_, err := validateState(f.downloads(), Binding{})
	return err
}

func (s State) sharedRecovery() bool {
	for _, f := range s.Shared {
		if f.Pending != nil || f.Transaction != nil {
			return true
		}
	}
	return false
}

func (f SharedFolder) checkPersonal(completed []Completed) error {
	if f.direct() {
		return nil
	}
	for _, c := range completed {
		if containsPath(f.Path, c.Path) || c.RemoteID == f.ShortcutID || f.Enabled && c.RemoteID == f.TargetID || c.Kind != "folder" && containsPath(c.Path, f.Path) {
			return errSharedOverlap
		}
	}
	return nil
}
