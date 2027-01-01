package syncengine

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/drive"
)

func (s State) partial() bool { return s.Selection != nil && s.Selection.Mode == "include" }

func (s *Selection) NeedsDownload() bool {
	if s == nil {
		return false
	}
	if s.RestoreAllPending || s.IgnorePending {
		return true
	}
	for _, id := range s.FolderIDs {
		sub := s.Subtrees[id]
		if sub.Phase != "active" || sub.Revision != s.Revision {
			return true
		}
	}
	return false
}

func (s State) scan(ctx context.Context, api drive.API, root string) (Snapshot, error) {
	return s.scanForRun(ctx, api, root, false)
}

func (s State) scanForRun(ctx context.Context, api drive.API, root string, skip bool) (Snapshot, error) {
	snapshot, err := s.scanTree(ctx, api, root, skip)
	if err == nil {
		err = errors.Join(snapshot.checkSkipped(s.Completed), s.checkSharedPaths(snapshot))
	}
	if err != nil || len(snapshot.documents) == 0 {
		return snapshot, err
	}
	paths, ids := map[string]bool{}, map[string]bool{}
	for _, doc := range snapshot.documents {
		paths[doc.Path] = true
		ids[doc.Remote.ID] = true
	}
	for _, c := range s.Completed {
		if paths[c.Path] || ids[c.RemoteID] {
			return Snapshot{}, errDocumentCollision
		}
	}
	return snapshot, nil
}

func (s State) scanTree(ctx context.Context, api drive.API, root string, skip bool) (Snapshot, error) {
	if !s.filtered() {
		return scanRemote(ctx, api, root, nil, scanPolicy{discover: s.DesktopLinks, shared: s.Shared, skipUnsupported: skip})
	}
	rules := s.rules()
	snapshot, err := s.scanWithFilter(ctx, api, root, scanPolicy{ignore: rules.matches, skipUnsupported: skip})
	if err != nil {
		return Snapshot{}, err
	}
	// A retained identity at a new path must not turn into a local move or
	// grant permission to upload from the previous location.
	paths := make(map[string]string, len(s.Completed))

	for _, c := range s.Completed {
		paths[c.RemoteID] = c.Path
		if c.Kind == "folder" && rules.matches(c.Path, true) {
			if snapshot.ignorePathKinds == nil {
				snapshot.ignorePathKinds = map[string]bool{}
			}
			snapshot.ignorePathKinds[c.Path] = true
		}
	}
	for _, entry := range snapshot.Entries {
		if entryKind(entry) == "file" && rules.matches(entry.Path, true) {
			if snapshot.ignorePathKinds[entry.Path] {
				return Snapshot{}, errors.New("remote file overlaps a retained folder")
			}
			if snapshot.ignorePathKinds == nil {
				snapshot.ignorePathKinds = map[string]bool{}
			}
			snapshot.ignorePathKinds[entry.Path] = false
		}
		if old, ok := paths[entry.Remote.ID]; ok && old != entry.Path {
			return Snapshot{}, errors.New("selected sync blocked by a moved Drive item")
		}
	}
	return snapshot, nil
}

func (s State) scanWithFilter(ctx context.Context, api drive.API, root string, policy scanPolicy) (Snapshot, error) {
	policy.discover = s.DesktopLinks
	policy.shared = s.Shared
	if !s.partial() {
		return scanRemote(ctx, api, root, nil, policy)
	}
	return scanFolders(ctx, api, root, s.Selection.FolderIDs, policy)
}
func (s State) folderScope(snapshot Snapshot) func(string) bool {
	if !s.partial() {
		return s.excludeShared(nil)
	}
	return s.excludeShared(selectedLocalScope(snapshot, s.Selection.FolderIDs))
}
func (s State) localScope() func(string) bool {
	if !s.partial() {
		return s.excludeShared(nil)
	}
	var snapshot Snapshot
	for _, c := range s.Completed {
		if c.Kind == "folder" {
			snapshot.Entries = append(snapshot.Entries, Entry{Path: c.Path, Remote: drive.File{ID: c.RemoteID}})
		}
	}
	return s.excludeShared(selectedLocalScope(snapshot, s.Selection.FolderIDs))
}

// Only descendants are writable. Ancestors and the selected folders
// themselves are structural, even when a local parent disappears.
func (s State) writablePath(path string) bool {
	if s.touchesShared(path) {
		return false
	}
	if !s.partial() {
		return true
	}
	for _, entry := range s.Completed {
		if entry.Kind == "folder" && slices.Contains(s.Selection.FolderIDs, entry.RemoteID) && containsPath(entry.Path, path) && entry.Path != path {
			return true
		}
	}
	return false
}

func (s State) verifyRoots(snapshot Snapshot, local []LocalEntry) error {
	if len(snapshot.skipped) > 0 {
		return errors.New("two-way sync requires a complete supported listing")
	}
	if !s.partial() {
		return nil
	}
	if s.Selection.NeedsDownload() || s.Selection.Revision == 0 {
		return errors.New("download selected folders before enabling uploads")
	}
	includes := selectedLocalScope(snapshot, s.Selection.FolderIDs)
	for _, e := range snapshot.Entries {
		if !includes(e.Path) {
			return errors.New("remote entry outside selected folders")
		}
	}
	dirs := map[string]bool{}
	for _, e := range local {
		if !includes(e.Path) {
			return errors.New("local entry outside selected folders")
		}
		if e.Kind == "folder" {
			dirs[e.Path] = true
		}
	}
	paths := map[string]string{}
	for _, e := range snapshot.Entries {
		if entryKind(e) == "folder" {
			paths[e.Remote.ID] = e.Path
		}
	}
	for _, id := range s.Selection.FolderIDs {
		path := paths[id]
		if path == "" || !dirs[path] || !slices.ContainsFunc(s.Completed, func(c Completed) bool { return c.Path == path && c.RemoteID == id && c.Kind == "folder" }) {
			return errors.New("restore the selected folder and its parents or remove its selection")
		}
	}
	return nil
}

// Recheck the parent chain before sending writes. The direct parent of a
// file can keep its identity while moving outside the selected tree.
func (e *executor) verifyWriteParent(ctx context.Context, entry Entry) error {
	if e.shared {
		return e.checkSharedParent(ctx, entry)
	}
	if e.state.touchesShared(entry.Path) {
		return errSharedOverlap
	}
	if !e.state.filtered() && len(e.state.Shared) == 0 {
		return nil
	}
	if e.state.rules().matches(entry.Path, entryKind(entry) == "folder") || !e.state.writablePath(entry.Path) || e.state.Selection.NeedsDownload() || len(entry.Remote.Parents) != 1 {
		return errors.New("write outside active selection")
	}
	return e.verifyAncestorChain(ctx, entry)
}

func (e *executor) verifyAncestorChain(ctx context.Context, entry Entry) error {
	if len(entry.Remote.Parents) != 1 {
		return errors.New("invalid write parent")
	}
	expected := entry.Remote.Parents[0]
	for path := filepath.Dir(entry.Path); path != "."; path = filepath.Dir(path) {
		if !slices.ContainsFunc(e.state.Completed, func(c Completed) bool { return c.Path == path && c.Kind == "folder" && c.RemoteID == expected }) {
			return errors.New("unverified selected parent")
		}
		parent, err := e.api.Get(ctx, expected)
		if err != nil {
			return err
		}
		if parent.ID != expected || parent.Name != filepath.Base(path) || !ownedSelectionFolder(parent) || len(parent.Parents) != 1 {
			return errors.New("selected parent changed")
		}
		expected = parent.Parents[0]
	}
	if expected != e.remoteRoot {
		return errors.New("selected ancestry changed")
	}
	return nil
}
