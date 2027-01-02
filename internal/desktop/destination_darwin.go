package desktop

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
	"golang.org/x/sys/unix"
)

func (s *Setup) ReviewDestination(path string) (string, error) {
	if !filepath.IsAbs(path) || privatefs.NoSymlinks(path) != nil {
		return "", errors.New("choose a local folder without symbolic links")
	}
	dir, err := privatefs.Canonical(path)
	if err != nil || privatefs.OutsideGit(dir) != nil {
		return "", errors.New("choose a folder outside version control")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() || unix.Access(dir, unix.R_OK|unix.W_OK|unix.X_OK) != nil {
		return "", errors.New("choose a readable, writable folder")
	}
	if unix.Access(filepath.Dir(dir), unix.R_OK|unix.W_OK|unix.X_OK) != nil {
		return "", errors.New("choose a destination with a writable parent folder")
	}
	if err := s.manager.ValidateDestination(dir); err != nil {
		return "", err
	}
	if err := s.engine.ReviewDestination(dir); err != nil {
		return "", err
	}
	return dir, nil
}
