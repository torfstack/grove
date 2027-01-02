//go:build linux || darwin

package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/syncengine"
)

func verifyResetFiles(m detachManager, saved record) error {
	if err := m.checkRemoval(saved); err != nil {
		return err
	}
	if _, err := daemon.LoadRecord(saved.ProfileDir); err != nil {
		return err
	}
	if _, err := syncengine.RecentActivity(saved.ProfileDir); err != nil {
		return err
	}
	return nil
}

func (s *Setup) finishReset(ctx context.Context, m detachManager, saved record, profile *syncengine.ResetLease) error {
	for _, path := range []string{m.configuration(), s.token(saved)} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return errors.New("desktop account still configured")
		}
	}
	if !profile.Retired() {
		if err := verifyResetFiles(m, saved); err != nil {
			return err
		}
		for _, name := range []string{"activity.json", "daemon-status.json"} {
			if err := removeAccountFile(filepath.Join(saved.ProfileDir, name)); err != nil {
				return err
			}
		}
	}
	if err := profile.Retire(); err != nil {
		return err
	}
	return m.removeResetUnit(ctx, saved)
}
