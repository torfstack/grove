package desktop

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func verifyResetFiles(m *Systemd, saved record) error {
	if privatefs.NoSymlinks(m.unitPath) != nil || privatefs.NoSymlinks(m.configPath) != nil {
		return errors.New("cannot verify desktop service files")
	}
	if _, err := daemon.LoadRecord(saved.ProfileDir); err != nil {
		return err
	}
	if _, err := syncengine.RecentActivity(saved.ProfileDir); err != nil {
		return err
	}
	return nil
}

func (s *Setup) finishReset(ctx context.Context, m *Systemd, saved record, profile *syncengine.ResetLease) error {
	for _, path := range []string{m.configPath, s.token(saved)} {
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
	return m.removeResetUnit(ctx)
}

func (m *Systemd) checkResetUnit(ctx context.Context) error {
	info, err := os.Lstat(m.unitPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("cannot verify desktop unit")
	}
	unit, err := m.properties(ctx)
	if err != nil || !m.stopped(unit) {
		return errors.New("cannot verify desktop service is stopped")
	}
	data, err := os.ReadFile(m.unitPath)
	if err != nil || !bytes.Equal(data, m.unitContent()) {
		return errors.New("desktop unit changed during reset")
	}
	// systemd retains failed instances even after their unit file disappears.
	if unit["ActiveState"] == "failed" {
		_, err = m.command(ctx, "reset-failed", filepath.Base(m.unitPath))
	}
	return err
}

func (m *Systemd) removeResetUnit(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := m.checkResetUnit(ctx); err != nil {
		return err
	}
	if err := removeAccountFile(m.unitPath); err != nil {
		return err
	}
	if _, err := m.command(ctx, "daemon-reload"); err != nil {
		return errors.New("could not reload the user service manager, finish reset to retry")
	}
	unit, err := m.properties(ctx)
	if err != nil || !m.canInstall(unit) || unit["FragmentPath"] == m.unitPath || unit["ActiveState"] != "inactive" || unit["MainPID"] != "0" {
		return errors.New("cannot verify desktop service removal")
	}
	return nil
}
