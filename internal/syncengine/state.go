package syncengine

import (
	"encoding/hex"
	"errors"
	"github.com/torfstack/grove/internal/privatefs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

func safeRelative(path string) bool {
	if !filepath.IsLocal(path) || path == "." || filepath.Clean(path) != path {
		return false
	}
	for _, part := range strings.Split(path, string(filepath.Separator)) {
		if !privatefs.SafeName(part) {
			return false
		}
	}
	return true
}
func loadState(profile string, binding Binding) (State, error) {
	path := filepath.Join(profile, "state.json")
	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return State{Version: 2, Binding: binding, ConflictPolicy: ConflictAsk}, nil
	}
	s, err := readState(profile)
	if err != nil {
		return State{}, err
	}
	return validateState(s, binding)
}

func (s State) selectionRevision() uint64 {
	if s.Selection == nil {
		return 0
	}
	return s.Selection.Revision
}

func validateState(s State, binding Binding) (State, error) {
	if s.Documents != "" && !validDocuments(s.Documents) {
		return State{}, errors.New("invalid document format")
	}
	for _, c := range s.Completed {
		if documentPath(c.Path) {
			return State{}, errDocumentCollision
		}
	}
	s.Conflicts = normalizeConflicts(s.Conflicts)
	if (s.Version != 1 && s.Version != 2 && s.Version != 3) || s.Binding != binding {
		return State{}, errors.New("unsupported state or changed profile binding")
	}
	if s.Selection != nil {
		if err := validateStoredSelection(s.Selection); err != nil {
			return State{}, err
		}
	}
	if s.ConflictPolicy == "" {
		s.ConflictPolicy = ConflictAsk
	}
	if err := validateConflictPolicy(s.ConflictPolicy); err != nil {
		return State{}, err
	}
	if err := validateStateEntries(s); err != nil {
		return State{}, err
	}
	if err := validateProbe(s); err != nil {
		return State{}, err
	}
	if s.Transaction != nil {
		if (s.Version != 2 && s.Version != 3) || s.Pending != nil {
			return State{}, errors.New("invalid journal version")
		}
		if s.Transaction.SelectionRevision != s.selectionRevision() {
			return State{}, errors.New("journal selection revision does not match profile")
		}
		if err := validateJournal(*s.Transaction, s.Completed); err != nil {
			return State{}, err
		}
	}
	return s, nil
}

func validateStoredSelection(selection *Selection) error {
	if _, err := compileIgnore(selection.Ignore); err != nil {
		return err
	}
	if selection.Revision == 0 || (selection.Mode != "all" && selection.Mode != "include") || (selection.Mode == "all" && len(selection.FolderIDs) != 0) {
		return errors.New("invalid selection state")
	}
	if selection.RestoreAllPending && selection.Mode != "all" {
		return errors.New("invalid full selection reconciliation state")
	}
	for _, path := range selection.RestorePaths {
		if !safeRelative(path) {
			return errors.New("invalid retained restoration path")
		}
	}
	ids := map[string]bool{}
	for _, id := range selection.FolderIDs {
		if id == "" || ids[id] {
			return errors.New("invalid selection identity")
		}
		if _, ok := selection.Subtrees[id]; !ok {
			return errors.New("missing selection subtree")
		}
		ids[id] = true
	}
	return validateStoredSubtrees(selection, ids)

}

func validateStoredSubtrees(selection *Selection, ids map[string]bool) error {
	for id, subtree := range selection.Subtrees {
		if id == "" || subtree.Revision == 0 || subtree.Revision > selection.Revision {
			return errors.New("invalid selection subtree revision")
		}
		switch subtree.Phase {
		case "pending", "active":
			if !ids[id] || subtree.Revision != selection.Revision {
				return errors.New("invalid included subtree")
			}
		case "dormant":
			if ids[id] {
				return errors.New("included subtree cannot be dormant")
			}
		default:
			return errors.New("invalid selection subtree phase")
		}
	}
	return nil

}

func validateStateEntries(s State) error {
	seen := map[string]bool{}
	ids := map[string]bool{}
	for _, c := range s.Completed {
		if !safeRelative(c.Path) || seen[c.Path] || ids[c.RemoteID] || (c.Kind != "file" && c.Kind != "folder") || c.RemoteID == "" {
			return errors.New("invalid completed state")
		}
		if c.Kind == "file" && (c.Size < 0 || c.Version == "" || !validHash(c.MD5, 16) || !validHash(c.SHA256, 32)) {
			return errors.New("invalid completed fingerprint")
		}
		seen[c.Path] = true
		ids[c.RemoteID] = true
	}
	if len(s.Conflicts) > 0 {
		if (s.Version != 2 && s.Version != 3) || !journalAllowsConflicts(s.Transaction, s.Conflicts) || !pendingAllowsConflicts(s.Pending, s.Conflicts) {
			return errors.New("invalid pending conflict state")
		}
		if err := validateConflicts(s.Conflicts, s.Completed, s.Version >= 3); err != nil {
			return err
		}
	}
	if s.Pending != nil {
		return validatePendingDownload(s, seen, ids)
	}
	return nil

}

func validatePendingDownload(s State, seen, ids map[string]bool) error {
	p := s.Pending
	if p.SelectionRevision != s.selectionRevision() {
		return errors.New("pending selection revision does not match profile")
	}
	if p.Phase != "intent" && p.Phase != "downloading" && p.Phase != "verified" {
		return errors.New("invalid pending phase")
	}
	if p.Phase == "verified" && !validHash(p.VerifiedSHA256, 32) {
		return errors.New("invalid pending hash")
	}
	if !safeRelative(p.Entry.Path) || p.Entry.Remote.ID == "" {
		return errors.New("invalid pending state")
	}
	if before := p.RestoreBaseline; before != nil {
		if s.Selection == nil || !s.PopulationComplete || before.Path != p.Entry.Path ||
			before.RemoteID != p.Entry.Remote.ID || before.Kind != "file" || entryKind(p.Entry) != "file" ||
			p.TempPath == "" || !slices.Contains(s.Selection.RestorePaths, before.Path) || !slices.Contains(s.Completed, *before) {
			return errors.New("invalid retained download baseline")
		}
	} else if seen[p.Entry.Path] || ids[p.Entry.Remote.ID] {
		return errors.New("pending download overlaps baseline")
	}
	if seen[p.TempPath] || p.TempPath == p.Entry.Path {
		return errors.New("temporary path overlaps baseline")
	}
	if p.TempPath != "" && (!safeRelative(p.TempPath) || filepath.Dir(p.TempPath) != filepath.Dir(p.Entry.Path) || !strings.HasPrefix(filepath.Base(p.TempPath), ".grove-download-")) {
		return errors.New("invalid temporary state")
	}
	return nil

}

func validateProbe(s State) error {
	if s.ProbePath != "" && (!privatefs.SafeName(s.ProbePath) || !strings.HasPrefix(s.ProbePath, ".grove-probe-")) {
		return errors.New("invalid probe state")
	}
	for _, c := range s.Completed {
		if s.ProbePath != "" && within(s.ProbePath, c.Path) {
			return errors.New("probe overlaps baseline")
		}
	}
	for _, e := range s.ProbeEntries {
		if !safeRelative(e.Path) {
			return errors.New("invalid probe entry")
		}
	}
	return nil

}

func saveState(profile string, state State) error {
	state.Conflicts = normalizeConflicts(state.Conflicts)
	if err := privatefs.WriteCompactJSON(filepath.Join(profile, "state.json"), state); err != nil {
		return err
	}
	state.source.retire(profile)
	return nil
}
func within(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}
func canonicalOptions(opts Options) (Options, error) {
	if opts.RemoteRoot == "" || opts.ProfileDir == "" || opts.LocalDir == "" || opts.TokenFile == "" {
		return Options{}, errors.New("profile, remote root, local directory, and token file are required")
	}
	if s, err := os.Lstat(opts.LocalDir); err == nil && s.Mode()&os.ModeSymlink != 0 {
		return Options{}, errors.New("destination cannot be a symlink")
	}
	var err error
	for _, p := range []*string{&opts.ProfileDir, &opts.LocalDir, &opts.TokenFile} {
		*p, err = privatefs.Canonical(*p)
		if err != nil {
			return Options{}, err
		}
	}
	if err := privatefs.OutsideGit(opts.ProfileDir); err != nil {
		return Options{}, err
	}
	if within(opts.LocalDir, opts.ProfileDir) || within(opts.ProfileDir, opts.LocalDir) || within(opts.LocalDir, opts.TokenFile) || within(opts.ProfileDir, opts.TokenFile) {
		return Options{}, errors.New("profile, token, and destination must be separate")
	}
	return opts, nil
}
func checkInitialDestination(path string) error {
	s, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !s.IsDir() || s.Mode()&os.ModeSymlink != 0 {
		return errors.New("destination must be a directory")
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return errors.New("cannot inspect destination")
	}
	if len(entries) != 0 {
		return errors.New("new destination must be empty")
	}
	return nil
}

func validHash(value string, size int) bool {
	b, err := hex.DecodeString(value)
	return err == nil && len(b) == size && strings.ToLower(value) == value
}
func migrateState(profile string, state State) (State, error) {
	if state.Version == 2 {
		if state.ConflictPolicy == "" {
			state.ConflictPolicy = ConflictAsk
		}
		return state, nil
	}
	if state.Version != 1 || state.Pending != nil || state.ProbePath != "" {
		return state, errors.New("legacy recovery required before migration")
	}
	next := state
	next.Version = 2
	if err := saveState(profile, next); err != nil {
		return state, err
	}
	return next, nil
}

func migrateUploadState(profile string, state State) (State, error) {
	if state.Version == 3 {
		return state, nil
	}
	if state.Version != 2 || state.Pending != nil || state.Transaction != nil || state.ProbePath != "" {
		return state, errors.New("legacy recovery required before upload migration")
	}
	if state.ConflictPolicy == "" {
		state.ConflictPolicy = ConflictAsk
	}
	if err := validateConflictPolicy(state.ConflictPolicy); err != nil {
		return state, err
	}
	next := state
	next.Version = 3
	if err := saveState(profile, next); err != nil {
		return state, err
	}
	return next, nil
}
func applyBaseline(state *State, before, after []Completed) error {
	entries := map[string]Completed{}
	for _, c := range state.Completed {
		if _, ok := entries[c.RemoteID]; ok {
			return errors.New("duplicate baseline identity")
		}
		entries[c.RemoteID] = c
	}
	for _, c := range before {
		if !reflect.DeepEqual(entries[c.RemoteID], c) {
			return errors.New("stale baseline")
		}
		delete(entries, c.RemoteID)
	}
	for _, c := range after {
		if _, ok := entries[c.RemoteID]; ok {
			return errors.New("duplicate updated identity")
		}
		entries[c.RemoteID] = c
	}
	paths := map[string]bool{}
	next := make([]Completed, 0, len(entries))
	for _, c := range entries {
		if paths[c.Path] {
			return errors.New("duplicate updated path")
		}
		paths[c.Path] = true
		next = append(next, c)
	}
	sort.Slice(next, func(i, j int) bool { return next[i].Path < next[j].Path })
	state.Completed = next
	return nil
}
