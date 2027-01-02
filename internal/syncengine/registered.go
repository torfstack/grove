//go:build linux || darwin

package syncengine

import (
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
)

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
