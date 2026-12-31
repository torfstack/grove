package desktop

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func (s *Setup) OpenFolder(ctx context.Context, key string, open func(context.Context, string) error) (err error) {
	if key == "" {
		return errors.New("missing connection")
	}
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return errors.New("cannot lock desktop setup")
	}
	defer func() {
		if closeErr := lock.Close(); closeErr != nil {
			err = errors.Join(err, errors.New("cannot unlock desktop setup"))
		}
	}()
	saved, err := s.savedRecord()
	if err != nil || !saved.Complete || saved.Disconnecting || connectionKey(saved) != key {
		return errors.New("desktop account changed")
	}
	destination := saved.Request.Destination
	binding := syncengine.Binding{LocalDir: destination, TokenFile: s.token(saved), RemoteRoot: saved.Request.RootID}
	if !s.boundFolderPaths(saved) || !syncengine.HasRegisteredBinding(saved.ProfileDir, saved.RegistryDir, binding) || privatefs.NoSymlinks(destination) != nil || !isFolder(destination) {
		return errors.New("cannot verify the local sync folder")
	}
	return open(ctx, destination)
}

func (s *Setup) ActivityForConnection(key string) ([]syncengine.Activity, error) {
	saved, err := s.savedRecord()
	if err != nil || key == "" || !saved.Prepared || saved.Disconnecting || connectionKey(saved) != key {
		return nil, errors.New("desktop profile unavailable")
	}
	return syncengine.RecentActivity(saved.ProfileDir)
}
