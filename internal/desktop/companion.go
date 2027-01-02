//go:build linux || darwin

package desktop

import (
	"context"
	"errors"
	"os"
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

func (s *Setup) OpenShortcut(ctx context.Context, key, shortcut string, open func(context.Context, string) error) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.savedRecord()
	if err != nil || !saved.Complete || saved.Disconnecting || key == "" || connectionKey(saved) != key || !s.boundFolderPaths(saved) {
		return errors.New("desktop account changed")
	}
	binding := syncengine.Binding{LocalDir: saved.Request.Destination, TokenFile: s.token(saved), RemoteRoot: saved.Request.RootID}
	url, err := syncengine.ShortcutURL(saved.ProfileDir, saved.RegistryDir, binding, shortcut)
	if err != nil {
		return err
	}
	if err = open(ctx, url); err != nil {
		return errors.New("cannot open shared folder in Google Drive")
	}
	return nil
}

func (s *Setup) ActivityForConnection(key string) ([]syncengine.Activity, error) {
	saved, err := s.savedRecord()
	if err != nil || key == "" || !saved.Prepared || saved.Disconnecting || connectionKey(saved) != key {
		return nil, errors.New("desktop profile unavailable")
	}
	return syncengine.RecentActivity(saved.ProfileDir)
}

func (s *Setup) boundFolderPaths(saved record) bool {
	root := saved.Request.Destination
	var pin struct{ RegistryDir string }
	if privatefs.ReadJSON(filepath.Join(s.configRoot, "accounts.json"), &pin) != nil || pin.RegistryDir != saved.RegistryDir {
		return false
	}
	for _, dir := range []string{root, saved.RegistryDir, saved.ProfileDir} {
		if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || privatefs.NoSymlinks(dir) != nil {
			return false
		}
	}
	return true
}

func isFolder(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}
