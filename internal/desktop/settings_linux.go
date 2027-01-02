package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
)

func (m *Systemd) settings(ctx context.Context, saved record) (daemon.Config, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir {
		return cfg, false, errors.New("cannot verify desktop configuration")
	}
	unit, err := m.properties(ctx)
	if err != nil || !m.matches(unit) || (unit["UnitFileState"] != "enabled" && unit["UnitFileState"] != "disabled") {
		return cfg, false, errors.New("cannot verify desktop login setting")
	}
	return cfg, unit["UnitFileState"] == "enabled", nil
}

func (m *Systemd) setLogin(ctx context.Context, old, next bool) error {
	if old == next {
		return nil
	}
	apply := func(ctx context.Context, enabled bool) error {
		action, want := "disable", "disabled"
		if enabled {
			action, want = "enable", "enabled"
		}
		if _, err := m.command(ctx, action, filepath.Base(m.unitPath)); err != nil {
			return err
		}
		unit, err := m.properties(ctx)
		if err != nil || !m.matches(unit) || unit["UnitFileState"] != want {
			return errors.New("cannot verify start at login")
		}
		return nil
	}
	if err := apply(ctx, next); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		return errors.Join(err, apply(cleanup, old))
	}
	return nil
}

func (*Systemd) supportsChange(action, state string, cfg daemon.Config) bool {
	return state == "active" || action == "watch-off" && cfg.WatchLocal && (state == "failed" || state == "inactive")
}
