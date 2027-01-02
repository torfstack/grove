package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
)

func (m *Systemd) configuration() string { return m.configPath }
func (m *Systemd) checkRemoval(record) error {
	if privatefs.NoSymlinks(m.unitPath) != nil || privatefs.NoSymlinks(m.configPath) != nil {
		return errors.New("cannot verify desktop service files")
	}
	return nil
}
func (m *Systemd) removeConfig(saved record) error {
	if _, err := os.Lstat(m.configPath); !errors.Is(err, os.ErrNotExist) {
		cfg, loadErr := daemon.LoadConfig(m.configPath)
		if loadErr != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir || !m.matchesFiles(saved.ProfileDir, saved.RegistryDir, cfg.Mode) {
			return errors.New("cannot verify stopped service configuration")
		}
	}
	return removeAccountFile(m.configPath)
}

func (m *Systemd) stopAccount(ctx context.Context, saved record) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg, login, err := m.settings(ctx, saved)
	if err != nil {
		return err
	}
	state, err := m.State(ctx, saved.ProfileDir, saved.RegistryDir, cfg.Mode)
	if err != nil {
		return err
	}
	switch state {
	case "active":
		if _, err = m.command(ctx, "stop", filepath.Base(m.unitPath)); err != nil {
			return err
		}
	case "inactive", "failed":
	default:
		return errors.New("wait for the service to finish changing state")
	}
	return m.setLogin(ctx, login, false)
}

func (m *Systemd) verifyStopped(ctx context.Context, _ record) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	unit, err := m.properties(ctx)
	if err != nil || !m.stopped(unit) {
		return errors.New("cannot verify sync stopped and login disabled")
	}
	return nil
}

func (m *Systemd) stopped(unit map[string]string) bool {
	return m.matches(unit) && unit["UnitFileState"] == "disabled" && unit["MainPID"] == "0" &&
		(unit["ActiveState"] == "inactive" || unit["ActiveState"] == "failed")
}
