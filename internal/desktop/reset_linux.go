package desktop

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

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

func (m *Systemd) removeResetUnit(ctx context.Context, _ record) error {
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
