//go:build linux || darwin

package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/privatefs"
)

// A retired profile must still reject attempts to start it as a new profile.
type retirement struct {
	Retired string `json:"retired"`
}

type ResetLease struct {
	lock                                *privatefs.Lock
	profile, registry, destination, key string
	retired                             bool
}

func (l *ResetLease) Close() error {
	err := l.lock.Close()
	l.lock = nil
	return err
}

func (l *ResetLease) Retired() bool { return l.retired }

func (s Service) LockForReset(ctx context.Context, dir, registry string, expected Binding, key string, resume bool) (*ResetLease, error) {
	if key == "" || !filepath.IsAbs(dir) || !filepath.IsAbs(registry) || privatefs.NoSymlinks(dir) != nil || privatefs.NoSymlinks(registry) != nil {
		return nil, errors.New("cannot verify reset paths")
	}
	lock, err := s.LockForDisconnect(ctx, dir, expected)
	retired := false
	if err != nil && resume && ctx.Err() == nil {
		retry, leaseErr := privatefs.AcquireLease(filepath.Join(dir, "profile.lock"))
		if leaseErr != nil {
			return nil, leaseErr
		}
		var marker retirement
		if privatefs.ReadJSON(filepath.Join(dir, "state.json"), &marker) != nil || marker.Retired != key {
			return nil, errors.Join(err, retry.Close())
		}
		lock, err, retired = retry, nil, true
	}
	if err != nil {
		return nil, err
	}
	lease := &ResetLease{lock: lock, profile: dir, registry: registry, destination: expected.LocalDir, key: key, retired: retired}
	if _, _, err := lease.registration(); err != nil {
		return nil, errors.Join(err, lease.Close())
	}
	return lease, nil
}

func (l *ResetLease) registration() (registryRecord, int, error) {
	var r registryRecord
	invalid := errors.New("cannot verify the reset destination registration")
	if privatefs.ReadJSON(filepath.Join(l.registry, "registry.json"), &r) != nil || r.Version != 1 {
		return r, -1, invalid
	}
	index := -1
	for i, e := range r.Entries {
		if !filepath.IsAbs(e.Profile) || !filepath.IsAbs(e.Destination) || filepath.Clean(e.Destination) != e.Destination || filepath.Clean(e.Profile) != e.Profile {
			return r, -1, invalid
		}
		if e.Profile == l.profile {
			if e.Destination == sharedDir(Binding{LocalDir: l.destination}) && e.Destination != l.destination {
				continue
			}
			if index != -1 || e.Destination != l.destination {
				return r, -1, invalid
			}
			index = i
		} else if !l.retired && (within(e.Destination, l.destination) || within(l.destination, e.Destination)) {
			return r, -1, invalid
		}
	}
	if index < 0 && !l.retired {
		return r, -1, invalid
	}
	return r, index, nil
}

// Retire invalidates the baseline before releasing its reservation. An interrupted
// reset can recognize its own marker even if another profile now owns the path.
func (l *ResetLease) Retire() (err error) {
	if l.lock == nil {
		return errors.New("reset lease is closed")
	}
	guard, err := privatefs.AcquireLease(filepath.Join(l.registry, "registry.lock"))
	if err != nil {
		return err
	}
	defer closeResult(guard.Close, &err)
	r, index, err := l.registration()
	if err != nil {
		return err
	}
	if err = privatefs.WriteExistingJSON(filepath.Join(l.profile, "state.json"), retirement{Retired: l.key}); err != nil {
		return err
	}
	l.retired = true
	if index < 0 {
		// A previous rename may have succeeded before the directory sync failed.
		dir, err := os.Open(l.registry)
		if err != nil {
			return errors.New("cannot reopen the destination registry")
		}
		return errors.Join(dir.Sync(), dir.Close())
	}
	r.Entries = slices.DeleteFunc(r.Entries, func(e registration) bool { return e.Profile == l.profile })
	return privatefs.WriteExistingJSON(filepath.Join(l.registry, "registry.json"), r)
}
