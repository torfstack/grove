package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/tray"
)

func (m *launchManager) configuration() string { return m.config }

func (m *launchManager) checkRemoval(saved record) error {
	if err := m.checkPaths(); err != nil {
		return err
	}
	profile := filepath.Join(m.root, "State", "profiles", m.instance+saved.suffix())
	if saved.ProfileDir != profile || privatefs.NoSymlinks(profile) != nil || saved.RegistryDir != filepath.Join(m.root, "State", "destinations") {
		return errors.New("cannot verify Mac account paths")
	}
	return nil
}

func (m *launchManager) stopAccount(ctx context.Context, saved record) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg, login, err := m.settings(ctx, saved)
	if err != nil {
		return err
	}
	agent, err := m.agent(cfg.ProfileDir, cfg.RegistryDir, cfg.Mode)
	if err != nil {
		return err
	}
	state, err := agent.Observe(ctx)
	if err != nil {
		return err
	}
	if state.Phase != "inactive" {
		if err := agent.Request(ctx, tray.ActionStop, tray.Sample{}); err != nil {
			return err
		}
		if err := waitForAgent(ctx, agent, false); err != nil {
			return err
		}
	}
	return m.setLogin(ctx, login, false)
}

// The caller holds daemon.lock here, so use launchd directly to check
// that no job has been loaded since the reviewed service stopped.
func (m *launchManager) verifyStopped(ctx context.Context, saved record) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := m.checkRemoval(saved); err != nil {
		return err
	}
	if login, err := m.agentFile(m.login); err != nil || login {
		return errors.New("cannot verify login is disabled")
	}
	agent, err := m.agent(saved.ProfileDir, saved.RegistryDir, saved.Request.mode())
	if err != nil {
		return err
	}
	if unloaded, err := agent.Unloaded(ctx); err != nil || !unloaded {
		return errors.New("cannot verify Mac service removal")
	}
	return nil
}

func (m *launchManager) removeConfig(saved record) error {
	runtime, err := m.agentFile(m.plist)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(m.config); errors.Is(err, os.ErrNotExist) && saved.Disconnecting && !runtime {
		return syncAccountDirectory(m.config)
	}
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir || cfg.Mode != saved.Request.mode() || (!runtime && !saved.Disconnecting) {
		return errors.New("cannot verify stopped Mac service configuration")
	}
	if err := removeAccountFile(m.plist); err != nil {
		return err
	}
	return removeAccountFile(m.config)
}

func (m *launchManager) removeResetUnit(ctx context.Context, saved record) error {
	if err := m.verifyStopped(ctx, saved); err != nil {
		return err
	}
	if runtime, err := m.agentFile(m.plist); err != nil || runtime {
		return errors.New("desktop service still configured")
	}
	return nil
}
