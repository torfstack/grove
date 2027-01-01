package syncengine

import (
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
)

// FileIndex uses atomically published records without taking a writer lock.
type FileIndex struct {
	shared    map[string]ShortcutChoice
	root      string
	includes  func(string) bool
	rules     ignoreRules
	completed map[string]Completed
	conflicts map[string]bool
	ready     bool
}

func ReadFileIndex(profile, registry string, binding Binding) *FileIndex {
	state, ok := readRegisteredState(profile, registry, binding)
	if !ok {
		return nil
	}
	index := &FileIndex{root: binding.LocalDir, includes: state.localScope(), rules: state.rules(), completed: make(map[string]Completed), conflicts: make(map[string]bool), ready: state.PopulationComplete && !state.Selection.NeedsDownload() && state.Transaction == nil && state.Pending == nil}
	index.indexShared(state)
	for _, item := range state.Completed {
		index.completed[item.Path] = item
	}
	for _, c := range state.Conflicts {
		for path := c.Path; ; path = filepath.Dir(path) {
			index.conflicts[path] = true
			if path == "." {
				break
			}
		}
	}
	return index
}

func (index *FileIndex) indexShared(state State) {
	index.shared = map[string]ShortcutChoice{}
	for i, c := range state.shortcutChoices() {
		f := state.Shared[i]
		if f.direct() || f.Root == nil || c.Unavailable || c.Primary != "" {
			continue
		}
		path := filepath.Join(index.root, c.Path)
		if privatefs.NoSymlinks(path) != nil {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			continue
		}
		if id, err := fileIdentity(info); err != nil || id != *f.Root {
			continue
		}
		marker, err := os.Lstat(filepath.Join(path, sharedMarker))
		if err != nil || !marker.Mode().IsRegular() || marker.Size() != 0 {
			continue
		}
		for _, warning := range state.SkippedFiles {
			if containsPath(f.Path, warning.Path) {
				c.Ready = false
			}
		}
		c.Ready = c.Ready && index.ready && f.Transaction == nil && f.Pending == nil
		index.shared[path] = c
	}
}

func HasRegisteredBinding(profile, registry string, binding Binding) bool {
	_, ok := readRegisteredState(profile, registry, binding)
	return ok
}

func readRegisteredState(profile, registry string, binding Binding) (State, bool) {
	if !hasRegistration(profile, registry, binding.LocalDir) {
		return State{}, false
	}
	state, err := readState(profile)
	if err != nil {
		return State{}, false
	}
	if _, err := validateState(state, binding); err != nil {
		return State{}, false
	}
	return state, true
}

func hasRegistration(profile, registry, root string) bool {
	var registrations registryRecord
	if privatefs.ReadJSON(filepath.Join(registry, "registry.json"), &registrations) != nil || registrations.Version != 1 {
		return false
	}
	found := false
	for _, entry := range registrations.Entries {
		if within(entry.Destination, root) || within(root, entry.Destination) {
			if found || entry.Profile != profile || entry.Destination != root {
				return false
			}
			found = true
		}
	}
	return found
}

func (index *FileIndex) Shared(path string) ShortcutChoice { return index.shared[path] }

func (index *FileIndex) Status(path string, online bool, finished time.Time) string {
	rel, err := filepath.Rel(index.root, path)
	if err != nil || !filepath.IsLocal(rel) || filepath.Clean(path) != path || privatefs.NoSymlinks(path) != nil {
		return ""
	}
	info, err := os.Lstat(path)
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) || rel == "." && !info.IsDir() {
		return ""
	}
	if rel != "." {
		if documentPath(rel) || index.includes != nil && !index.includes(rel) || index.rules.matches(rel, info.IsDir()) {
			return "excluded"
		}
		for parent := filepath.Dir(rel); parent != "."; parent = filepath.Dir(parent) {
			if index.rules.matches(parent, true) {
				return "excluded"
			}
		}
	}
	if index.conflicts[rel] {
		return "conflict"
	}
	if !online {
		return "offline"
	}
	// A copy or editor may preserve mtime even when the contents change.
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !index.ready || finished.IsZero() || !ok || time.Unix(stat.Ctim.Unix()).After(finished) || info.ModTime().After(finished) {
		return "pending"
	}
	if rel == "." {
		return "synced"
	}
	item, ok := index.completed[rel]
	if !ok || info.IsDir() != (item.Kind == "folder") || !info.IsDir() && item.Size != info.Size() {
		return "pending"
	}
	return "synced"
}
func ShortcutURL(profile, registry string, binding Binding, key string) (string, error) {
	s, ok := readRegisteredState(profile, registry, binding)
	if !ok {
		return "", errSharedUnavailable
	}
	for _, f := range s.Shared {
		if f.key() == key && !f.Missing && documentID.MatchString(f.ShortcutID) {
			if f.direct() {
				return driveURL(f.TargetID), nil
			}
			return driveURL(f.ShortcutID), nil
		}
	}
	return "", errSharedUnavailable
}

func SharedLocalPath(profile, registry string, binding Binding, key string) (string, error) {
	state, ok := readRegisteredState(profile, registry, binding)
	if !ok {
		return "", errSharedUnavailable
	}
	for _, f := range state.Shared {
		if f.key() != key || f.Root == nil || f.AliasOf != "" {
			continue
		}
		base := binding.LocalDir
		if f.direct() {
			base = sharedDir(binding)
			if !hasRegistration(profile, registry, base) {
				return "", errSharedUnavailable
			}
			sibling, err := state.openSibling()
			if err != nil {
				return "", err
			}
			defer func() { _ = sibling.Close() }()
			if !markedSharedRoot(sibling) {
				return "", errSharedUnavailable
			}
		}
		path := filepath.Join(base, f.localRoot())
		if privatefs.NoSymlinks(path) != nil {
			return "", errSharedUnavailable
		}
		root, err := os.OpenRoot(base)
		if err != nil {
			return "", errSharedUnavailable
		}
		defer func() { _ = root.Close() }()
		dir, err := openIdentifiedRoot(root, f.localRoot(), *f.Root)
		if err != nil {
			return "", err
		}
		defer func() { _ = dir.Close() }()
		if !markedSharedRoot(dir) {
			return "", errSharedUnavailable
		}
		return path, nil
	}
	return "", errSharedUnavailable
}
