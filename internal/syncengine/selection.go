package syncengine

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"sort"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

type SelectionFolder struct {
	ID   string
	Path string
}

func (s Service) DiscoverFolders(ctx context.Context, rootID, token string) (folders []SelectionFolder, err error) {
	tree, err := s.browseFolders(ctx, rootID, token, false)
	return tree.Folders, err
}

type FolderTree struct {
	RootID  string
	Folders []SelectionFolder
}

func (s Service) BrowseMyDrive(ctx context.Context, token string) (FolderTree, error) {
	return s.browseFolders(ctx, "root", token, true)
}

func (s Service) browseFolders(ctx context.Context, rootID, token string, resolveAlias bool) (tree FolderTree, err error) {
	if rootID == "" || token == "" {
		return tree, errors.New("remote root and token file are required")
	}
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeSession, err := open(ctx, token, "read-only")
	if err != nil {
		return tree, err
	}
	defer closeResult(closeSession, &err)
	if resolveAlias {
		root, err := api.Get(ctx, rootID)
		if err != nil {
			return tree, err
		}
		if root.ID == "" || !ownedSelectionFolder(root) {
			return tree, errors.New("cannot resolve the My Drive root")
		}
		rootID = root.ID
	}
	tree.RootID = rootID
	tree.Folders, err = discoverSelectionFolders(ctx, api, rootID)
	return tree, err
}

func discoverSelectionFolders(ctx context.Context, api drive.API, rootID string) ([]SelectionFolder, error) {
	root, err := api.Get(ctx, rootID)
	if err != nil {
		return nil, err
	}
	if root.ID != rootID || !ownedSelectionFolder(root) {
		return nil, errors.New("remote root must be an owned My Drive folder")
	}
	d := folderDiscovery{api: api, seen: map[string]bool{rootID: true}}
	if err := d.walk(ctx, rootID, ""); err != nil {
		return nil, err
	}
	folders := d.folders
	sort.Slice(folders, func(i, j int) bool { return folders[i].Path < folders[j].Path })
	return folders, nil
}

type folderDiscovery struct {
	api     drive.API
	seen    map[string]bool
	folders []SelectionFolder
}

func (d *folderDiscovery) walk(ctx context.Context, parent, path string) error {
	files, err := drive.ListAll(ctx, d.api, drive.ChildrenQuery(parent))
	if err != nil {
		return err
	}
	names := make(map[string]int)
	for _, file := range files {
		names[file.Name]++
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !ownedSelectionFolder(file) {
			continue
		}
		if file.ID == "" || d.seen[file.ID] || !privatefs.SafeName(file.Name) || len(file.Parents) != 1 || file.Parents[0] != parent {
			return errors.New("invalid selectable folder identity, name, or ancestry")
		}
		d.seen[file.ID] = true
		if names[file.Name] != 1 {
			continue
		}
		child := filepath.Join(path, file.Name)
		d.folders = append(d.folders, SelectionFolder{ID: file.ID, Path: child})
		if err := d.walk(ctx, file.ID, child); err != nil {
			return err
		}
	}
	return nil

}

func ownedSelectionFolder(file drive.File) bool {
	return file.MIMEType == drive.FolderMIME && file.OwnedByMe && file.DriveID == "" && !file.Trashed && !file.ExplicitlyTrashed
}

func selectedLocalScope(snapshot Snapshot, ids []string) func(string) bool {
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	ancestors := make(map[string]bool)
	var roots []string
	for _, entry := range snapshot.Entries {
		if selected[entry.Remote.ID] {
			roots = append(roots, entry.Path)
			for path := filepath.Dir(entry.Path); path != "."; path = filepath.Dir(path) {
				ancestors[path] = true
			}
		}
	}
	return func(path string) bool {
		if ancestors[path] {
			return true
		}
		for _, root := range roots {
			if within(root, path) {
				return true
			}
		}
		return false
	}
}

func (s Service) ReplaceSelection(ctx context.Context, profile string, ids []string) (err error) {
	if profile == "" {
		return errors.New("profile directory is required")
	}
	profile, err = privatefs.Canonical(profile)
	if err != nil {
		return err
	}
	if err := privatefs.OutsideGit(profile); err != nil {
		return err
	}
	lease, err := privatefs.AcquireLease(filepath.Join(profile, "daemon.lock"))
	if err != nil {
		return err
	}
	defer closeResult(lease.Close, &err)
	return s.ReplaceManagedSelection(ctx, profile, nil, ids)
}

// ReplaceManagedSelection requires the caller to exclude daemon attempts.
func (s Service) ReplaceManagedSelection(ctx context.Context, profile string, expected *Binding, ids []string) (err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if expected != nil && state.Binding != *expected {
		return errors.New("profile binding changed")
	}
	if !state.PopulationComplete || state.sharedRecovery() || state.Pending != nil || state.Transaction != nil || state.ProbePath != "" || len(state.Conflicts) != 0 {
		return errors.New("complete population and resolve pending recovery or conflicts before changing selection")
	}
	if state.selectionRevision() == ^uint64(0) {
		return errors.New("selection revision exhausted")
	}
	state.resetSharedWrites()
	state.Selection = nextSelection(state, ids)
	if _, err := validateState(state, state.Binding); err != nil {
		return err
	}
	if len(ids) != 0 {
		if err := s.verifySelection(ctx, opts, ids, state); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return saveState(profile, state)
}

func (s Service) verifySelection(ctx context.Context, opts Options, ids []string, state State) (err error) {
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeSession, err := open(ctx, opts.TokenFile, "read-only")
	if err != nil {
		return err
	}
	defer closeResult(closeSession, &err)
	_, err = scanFolders(ctx, api, opts.RemoteRoot, ids, scanPolicy{discover: state.DesktopLinks, shared: state.Shared, ignore: state.rules().matches, skipUnsupported: s.SkipUnsupportedDownloads})
	return err
}

func scopedBaseline(state State, snapshot Snapshot, includes func(string) bool) State {
	visible := make(map[string]bool, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		visible[entry.Remote.ID] = true
	}
	rules := state.rules()
	var completed []Completed
	for _, entry := range state.Completed {
		if visible[entry.RemoteID] || ((includes == nil || includes(entry.Path)) && !rules.matches(entry.Path, entry.Kind == "folder")) {
			completed = append(completed, entry)
		}
	}
	state.Completed = completed
	return state
}

func initialSelection(ids []string) *Selection {
	subtrees := make(map[string]SelectionSubtree, len(ids))
	for _, id := range ids {
		subtrees[id] = SelectionSubtree{Phase: "pending", Revision: 1}
	}
	return &Selection{Mode: "include", Revision: 1, FolderIDs: ids, Subtrees: subtrees}
}

func nextSelection(state State, ids []string) *Selection {
	previous := state.Selection
	revision := state.selectionRevision() + 1
	selection := &Selection{Mode: "all", Revision: revision, RestorePaths: retainedRestorePaths(state)}
	if previous != nil {
		selection.Ignore = previous.Ignore
		selection.IgnorePending = previous.IgnorePending
	}
	if ids == nil {
		selection.RestoreAllPending = previous != nil && (previous.Mode == "include" || previous.RestoreAllPending)
		return selection
	}
	selection.Mode = "include"
	selection.FolderIDs = ids
	selection.Subtrees = make(map[string]SelectionSubtree)
	if previous != nil {
		for id, subtree := range previous.Subtrees {
			subtree.Phase = "dormant"
			selection.Subtrees[id] = subtree
		}
		for _, id := range previous.FolderIDs {
			selection.Subtrees[id] = SelectionSubtree{Phase: "dormant", Revision: previous.Revision}
		}
	}
	for _, id := range ids {
		phase := "pending"
		if previous != nil && slices.Contains(previous.FolderIDs, id) && previous.Subtrees[id].Phase != "pending" {
			phase = "active"
		}
		selection.Subtrees[id] = SelectionSubtree{Phase: phase, Revision: revision}
	}
	return selection
}

// A newly selected parent may contain a formerly active child. Only files
// outside the previous active scope may be restored as retained content.
func retainedRestorePaths(state State) []string {
	previous := state.Selection
	if previous == nil || previous.Mode == "all" {
		if previous != nil {
			return previous.RestorePaths
		}
		return nil
	}
	var selectedRoots []string
	for _, entry := range state.Completed {
		if entry.Kind == "folder" && slices.Contains(previous.FolderIDs, entry.RemoteID) {
			selectedRoots = append(selectedRoots, entry.Path)
		}
	}
	previouslyRetained := restorePathSet(previous)
	var paths []string
	for _, entry := range state.Completed {
		if entry.Kind != "file" {
			continue
		}
		active := slices.ContainsFunc(selectedRoots, func(root string) bool { return containsPath(root, entry.Path) })
		if !active || previouslyRetained[entry.Path] {
			paths = append(paths, entry.Path)
		}
	}
	return paths
}

func restorePathSet(selection *Selection) map[string]bool {
	paths := make(map[string]bool, len(selection.RestorePaths))
	for _, path := range selection.RestorePaths {
		paths[path] = true
	}
	return paths
}

func restorationScope(selection *Selection, snapshot Snapshot) func(string) bool {
	if selection == nil {
		return nil
	}
	paths := restorePathSet(selection)
	if selection.RestoreAllPending || selection.IgnorePending {
		return func(path string) bool { return paths[path] }
	}
	var pending []string
	for _, id := range selection.FolderIDs {
		if selection.Subtrees[id].Phase == "pending" {
			pending = append(pending, id)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	includes := selectedLocalScope(snapshot, pending)
	return func(path string) bool { return paths[path] && includes(path) }
}

func completeSelection(selection *Selection) *Selection {
	next := *selection
	next.RestoreAllPending = false
	next.IgnorePending = false
	next.RestorePaths = nil
	next.Subtrees = maps.Clone(selection.Subtrees)
	for id, subtree := range next.Subtrees {
		if subtree.Phase == "pending" {
			subtree.Phase = "active"
			next.Subtrees[id] = subtree
		}
	}
	return &next
}
