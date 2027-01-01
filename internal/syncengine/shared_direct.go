package syncengine

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

func (f SharedFolder) direct() bool { return len(f.Direct) > 0 }
func (f SharedFolder) single() bool { return f.direct() && f.DirectType != drive.FolderMIME }
func (f SharedFolder) localRoot() string {
	if f.single() {
		return "."
	}
	return f.Path
}
func (f SharedFolder) displayPath() string {
	if f.direct() {
		return filepath.Join(sharedDirectory, f.Path)
	}
	return f.Path
}
func (f SharedFolder) include() func(string) bool {
	if !f.single() {
		return nil
	}
	return func(path string) bool { return path == f.Path }
}

func (s State) validDirect(f SharedFolder) bool {
	if !f.direct() {
		return f.DirectType == ""
	}
	if s.SharedRoot == nil || !privatefs.SafeName(f.Path) || f.Path == sharedMarker || f.Path == documentMarker || f.DirectType == "" || f.AliasOf != "" || len(f.Direct) > sharedDepthLimit+1 || f.Direct[len(f.Direct)-1] != f.TargetID {
		return false
	}
	if f.single() && (f.Root == nil || *f.Root != *s.SharedRoot || f.Stage != nil) {
		return false
	}
	for i, id := range f.Direct {
		if !documentID.MatchString(id) || slices.Contains(f.Direct[:i], id) {
			return false
		}
	}
	return true
}

func (f SharedFolder) verifyTarget(ctx context.Context, api drive.API) (drive.File, error) {
	var current drive.File
	for i, id := range f.Direct {
		item, err := api.Get(ctx, id)
		if err != nil || item.ID != id || item.Trashed || item.ExplicitlyTrashed || item.DriveID != "" {
			return drive.File{}, errSharedUnavailable
		}
		if i > 0 && (len(item.Parents) != 1 || item.Parents[0] != f.Direct[i-1]) {
			return drive.File{}, errSharedUnavailable
		}
		if i < len(f.Direct)-1 && item.MIMEType != drive.FolderMIME {
			return drive.File{}, errSharedUnavailable
		}
		current = item
	}
	if current.OwnedByMe || current.ID != f.TargetID || current.Name != f.Path || current.MIMEType != f.DirectType {
		return drive.File{}, errSharedUnavailable
	}
	if f.single() {
		if downloadIssue(current) != "" {
			return drive.File{}, errSharedUnavailable
		}
		if current.Size > sharedFileLimit {
			return drive.File{}, errSharedLimit
		}
		// The file itself is the entire scope. Drive can hide its real parent.
		current.Parents = []string{f.TargetID}
	}
	return current, nil
}

func scanDirect(ctx context.Context, api drive.API, f SharedFolder, rules ignoreRules) (*sharedScan, error) {
	if rules.matches(f.displayPath(), !f.single()) {
		return nil, errors.New("shared item excluded by ignore rules")
	}
	target, err := f.verifyTarget(ctx, api)
	if err != nil {
		return nil, err
	}
	link := Entry{Path: f.displayPath(), Remote: drive.File{TargetID: f.TargetID}}
	scan := &sharedScan{rules: rules, direct: &f, api: api, link: link, paths: map[string]drive.File{}, files: map[string]drive.File{target.ID: target}}
	if f.single() {
		scan.paths[f.Path] = target
		scan.snapshot.Entries = []Entry{{Path: f.Path, Remote: target}}
		return scan, nil
	}
	return scan, scan.walk(ctx, target.ID, "", 0)
}

func (s *sharedScan) checkOverlap(others []SharedFolder, current SharedFolder) error {
	for _, other := range others {
		if other.AliasOf != "" || other.TargetID == current.TargetID {
			continue
		}
		if _, ok := s.files[other.TargetID]; ok && (other.Enabled || len(other.Completed) > 0) {
			return errSharedOverlap
		}
		for _, c := range other.Completed {
			if _, ok := s.files[c.RemoteID]; ok {
				return errSharedOverlap
			}
		}
	}
	return nil
}

func (s *sharedScan) verifyTarget(ctx context.Context) error {
	if s.direct != nil {
		_, err := s.direct.verifyTarget(ctx, s.api)
		return err
	}
	return checkSharedTarget(ctx, s.api, s.link)
}

func listedRoots(ctx context.Context, api drive.API) (map[string]drive.File, error) {
	roots := map[string]drive.File{}
	files, err := (sharedListing{api: api}).children(ctx)
	if err != nil {
		return roots, err
	}
	for _, f := range files {
		roots[f.ID] = f
	}
	return roots, nil
}

func (f SharedFolder) checkPermission(ctx context.Context, api drive.API, write bool) error {
	roots, err := listedRoots(ctx, api)
	source, ok := roots[f.Direct[0]]
	if err != nil || !ok {
		return errSharedUnavailable
	}
	target, err := f.verifyTarget(sharedContext(ctx, source), api)
	if err != nil {
		return err
	}
	if write && (f.single() && !target.CanModifyContent || !f.single() && !target.CanAddChildren) {
		return errors.New("you do not have edit access to this shared item")
	}
	return nil
}
