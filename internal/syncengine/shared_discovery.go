package syncengine

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
)

func (f SharedFolder) uploadPending() bool {
	return f.Transaction != nil && (f.Transaction.Operation.Kind == OpUpload || f.Transaction.Operation.Kind == OpCreate)
}

// Re-including a folder or removing an ignore rule must never upload edits
// made while the user expected those paths to stay private.
func (s *State) resetSharedWrites() {
	for i := range s.Shared {
		s.Shared[i].TwoWay = false
	}
}

func (s State) hasSharedWrites() bool {
	return slices.ContainsFunc(s.Shared, func(f SharedFolder) bool { return f.TwoWay })
}

func (s State) validAlias(i int) bool {
	f := s.Shared[i]
	if f.Enabled || f.Root != nil || f.Stage != nil || f.TwoWay {
		return false
	}
	return slices.ContainsFunc(s.Shared[:i], func(p SharedFolder) bool {
		return p.TargetID == f.TargetID && p.ShortcutID == f.AliasOf && p.AliasOf == ""
	})
}

func (s State) primary(f SharedFolder) SharedFolder {
	if f.AliasOf != "" {
		for _, p := range s.Shared {
			if p.ShortcutID == f.AliasOf {
				return p
			}
		}
	}
	return f
}

func (s State) shortcutChoices() []ShortcutChoice {
	var choices []ShortcutChoice
	for _, f := range s.Shared {
		p := s.primary(f)
		c := ShortcutChoice{Direct: f.direct(), Path: f.displayPath(), Single: f.single(), Key: p.key(), Enabled: p.Enabled, Ready: p.Ready, TwoWay: p.TwoWay, Unavailable: f.Missing || p.Missing}
		if f.AliasOf != "" {
			c.Primary = p.displayPath()
		} else if len(f.Conflicts) > 0 {
			c.ConflictKey = f.Conflicts[0].ID
			c.ConflictPath = f.Conflicts[0].Path
		}
		for _, warning := range s.SkippedFiles {
			if warning.Direct == p.direct() && warning.Path == p.displayPath() && warning.Reason == "shared-unavailable" {
				c.Unavailable = true
			}
		}
		c.Retained = !p.Enabled && len(p.Completed) > 0
		choices = append(choices, c)
	}
	return choices
}

func (s *State) discoverShortcuts(links []Entry) (bool, error) {
	seen := map[string]bool{}
	changed := false
	for _, link := range links {
		f := newSharedFolder(link)
		seen[f.ShortcutID] = true
		known := false
		for _, saved := range s.Shared {
			if saved.matches(link) {
				known = true
				break
			}
			if !saved.direct() && saved.Path == f.Path || saved.ShortcutID == f.ShortcutID {
				return false, errSharedOverlap
			}
			if saved.TargetID == f.TargetID && saved.AliasOf == "" {
				f.AliasOf = saved.ShortcutID
			}
		}
		if known {
			continue
		}
		if _, err := os.Lstat(filepath.Join(s.Binding.LocalDir, f.Path)); !errors.Is(err, os.ErrNotExist) {
			return false, errSharedOverlap
		}
		f.StageID = nonce()
		s.Shared = append(s.Shared, f)
		changed = true
	}
	for i, f := range s.Shared {
		if !f.direct() && f.Missing == seen[f.ShortcutID] {
			s.Shared[i].Missing = !seen[f.ShortcutID]
			changed = true
		}
	}
	return changed, s.validateShared()
}

func (e *executor) publishShortcut(index int) error {
	f := e.state.Shared[index]
	if f.AliasOf == "" {
		root, err := e.openShared(index)
		if err != nil {
			return err
		}
		return root.Close()
	}
	p := e.state.primary(f)
	if p.Missing || p.Root == nil || rootPath(e.root, filepath.Dir(f.Path)) != nil {
		return errSharedUnavailable
	}
	target, err := e.aliasTarget(f, p)
	if err != nil {
		return err
	}
	if existing, err := e.root.Readlink(f.Path); err == nil {
		if existing != target {
			return errSharedOverlap
		}
		return nil
	}
	if err = e.root.Symlink(target, f.Path); err != nil {
		return errSharedOverlap
	}
	return e.parentSync(f.Path)
}

func (e *executor) aliasTarget(f, p SharedFolder) (string, error) {
	base := e.root
	path := p.Path
	if p.direct() {
		sibling, err := e.state.openSibling()
		if err != nil {
			return "", err
		}
		defer func() { _ = sibling.Close() }()
		base = sibling
		path = filepath.Join("..", sharedDirectory, p.Path)
	}
	if rootPath(base, p.Path) != nil {
		return "", errSharedUnavailable
	}
	root, err := openIdentifiedRoot(base, p.Path, *p.Root)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if !markedSharedRoot(root) {
		return "", errSharedUnavailable
	}
	return filepath.Rel(filepath.Dir(f.Path), path)
}
