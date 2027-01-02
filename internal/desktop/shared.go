//go:build linux || darwin

package desktop

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type sharedAccount struct {
	profile, registry string
	binding           syncengine.Binding
}

func (s *Setup) sharedAccount(key string) (sharedAccount, error) {
	saved, err := s.savedRecord()
	if err != nil || !saved.Complete || saved.Disconnecting || key == "" || connectionKey(saved) != key || !s.boundFolderPaths(saved) {
		return sharedAccount{}, errors.New("desktop account changed")
	}
	b := syncengine.Binding{LocalDir: saved.Request.Destination, TokenFile: s.token(saved), RemoteRoot: saved.Request.RootID}
	if !syncengine.HasRegisteredBinding(saved.ProfileDir, saved.RegistryDir, b) {
		return sharedAccount{}, errors.New("cannot verify shared items")
	}
	return sharedAccount{saved.ProfileDir, saved.RegistryDir, b}, nil
}

func (s *Setup) BrowseShared(ctx context.Context, key string, trail []string) ([]syncengine.SharedItem, error) {
	a, err := s.sharedAccount(key)
	if err != nil {
		return nil, err
	}
	items, err := s.engine.BrowseShared(ctx, a.profile, a.binding, trail)
	if err != nil {
		return nil, err
	}
	if again, err := s.sharedAccount(key); err != nil || again != a {
		return nil, errors.New("desktop account changed")
	}
	return items, nil
}

func (s *Setup) PreviewShared(ctx context.Context, key string, trail []string) (syncengine.SharedPreview, error) {
	a, err := s.sharedAccount(key)
	if err != nil {
		return syncengine.SharedPreview{}, err
	}
	return s.engine.PreviewShared(ctx, a.profile, a.binding, trail)
}

func (s *Setup) OpenShared(ctx context.Context, key string, trail []string, local string, open func(context.Context, string) error) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	a, err := s.sharedAccount(key)
	if err != nil {
		return err
	}
	var target string
	if local != "" {
		target, err = syncengine.SharedLocalPath(a.profile, a.registry, a.binding, local)
	} else {
		target, err = s.engine.SharedURL(ctx, a.profile, a.binding, trail)
	}
	if err != nil {
		return err
	}
	if err = open(ctx, target); err != nil {
		return errors.New("cannot open shared item")
	}
	return nil
}
