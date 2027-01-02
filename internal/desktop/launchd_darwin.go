package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/torfstack/grove/internal/tray"
)

var ErrManualLoad = errors.New("load the Grove LaunchAgent manually, then retry setup")

func (m *launchManager) agent(profile, registry string, mode daemon.Mode) (tray.DesktopAgent, error) {
	return tray.OpenDesktopAgent(tray.Options{ProfileDir: profile, ServiceInstance: m.instance}, m.plist, m.login, m.binary, m.config, func() error {
		return m.checkFiles(profile, registry, mode, false)
	})
}

func (m *launchManager) Preflight(ctx context.Context, profile, registry string, mode daemon.Mode) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := m.checkFiles(profile, registry, mode, true); err != nil {
		return err
	}
	agent, err := m.agent(profile, registry, mode)
	if err != nil {
		return err
	}
	unloaded, err := agent.Unloaded(ctx)
	if err != nil {
		return err
	}
	if !unloaded {
		_, err := agent.Observe(ctx)
		return err
	}
	active, err := privatefs.ProbeLease(filepath.Join(profile, "daemon.lock"))
	if err != nil || active {
		return errors.New("cannot establish exclusive desktop ownership")
	}
	return nil
}

func (m *launchManager) Ensure(ctx context.Context, profile, registry string, mode daemon.Mode, atLogin bool) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := m.Preflight(ctx, profile, registry, mode); err != nil {
		return err
	}
	if err := m.install(profile, registry, mode, atLogin); err != nil {
		return err
	}
	agent, err := m.agent(profile, registry, mode)
	if err != nil {
		return err
	}
	state, err := agent.Observe(ctx)
	if err != nil {
		return err
	}
	if state.Phase == "inactive" {
		return ErrManualLoad
	}
	if state.CanStop {
		return nil
	}
	if !state.CanStart {
		return errors.New("desktop service is unavailable")
	}
	report, err := daemon.Inspect(ctx, profile, syncengine.Service{RegistryDir: registry})
	if err != nil {
		return err
	}
	if err := agent.Request(ctx, tray.ActionStart, tray.Sample{Status: report}); err != nil {
		return err
	}
	return waitForAgent(ctx, agent, true)
}

func waitForAgent(ctx context.Context, agent tray.Controller, running bool) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return errors.New("could not confirm desktop service transition")
		case <-ticker.C:
			state, err := agent.Observe(ctx)
			if err == nil && ((running && state.CanStop) || (!running && state.Phase == "inactive")) {
				return nil
			}
		}
	}
}

func (m *launchManager) State(ctx context.Context, profile, registry string, mode daemon.Mode) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := m.checkFiles(profile, registry, mode, false); err != nil {
		return "unavailable", err
	}
	agent, err := m.agent(profile, registry, mode)
	if err != nil {
		return "unavailable", err
	}
	state, err := agent.Observe(ctx)
	if err != nil {
		return "unavailable", err
	}
	if state.CanStop {
		return "active", nil
	}
	if state.CanStart || state.Phase == "inactive" {
		return "inactive", nil
	}
	return "unavailable", errors.New("desktop service is unavailable")
}

func (s *Setup) StopAgent(ctx context.Context) error {
	return s.stopAgent(ctx, "")
}

func (s *Setup) StopForConnection(ctx context.Context, key string) error {
	if key == "" {
		return errors.New("missing connection")
	}
	return s.stopAgent(ctx, key)
}

func (s *Setup) stopAgent(ctx context.Context, key string) (err error) {
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	m, ok := s.manager.(*launchManager)
	if err != nil || !ok || !saved.Prepared || saved.Disconnecting || (key != "" && connectionKey(saved) != key) {
		return errors.New("no prepared desktop service")
	}
	agent, err := m.agent(saved.ProfileDir, saved.RegistryDir, saved.Request.mode())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := agent.Request(ctx, tray.ActionStop, tray.Sample{}); err != nil {
		return err
	}
	return waitForAgent(ctx, agent, false)
}

func (m *launchManager) settings(ctx context.Context, saved record) (daemon.Config, bool, error) {
	if err := ctx.Err(); err != nil {
		return daemon.Config{}, false, err
	}
	if err := m.checkFiles(saved.ProfileDir, saved.RegistryDir, saved.Request.mode(), false); err != nil {
		return daemon.Config{}, false, err
	}
	login, err := m.agentFile(m.login)
	if err != nil || (!saved.Complete && login != saved.Request.AtLogin) {
		return daemon.Config{}, false, errors.New("desktop login preference changed")
	}
	cfg, err := daemon.LoadConfig(m.config)
	return cfg, login, err
}

type MacMenuStatus struct {
	Status
	CanUnload bool
}

// A hidden setup window must not prompt for Keychain access on every menu refresh.
func (s *Setup) MenuStatus(ctx context.Context) MacMenuStatus {
	saved, err := s.savedRecord()
	if err != nil {
		return MacMenuStatus{Status: Status{Stage: "error"}}
	}
	if !saved.Prepared {
		return MacMenuStatus{Status: Status{Stage: "setup"}}
	}
	view := MacMenuStatus{Status: s.Status(ctx)}
	m, ok := s.manager.(*launchManager)
	if !ok || view.Service != "inactive" || view.Sync.Owner != "inactive" || view.ConnectionKey != connectionKey(saved) {
		return view
	}
	agent, err := m.agent(saved.ProfileDir, saved.RegistryDir, saved.Request.mode())
	if err != nil {
		return view
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	state, err := agent.Observe(ctx)
	// Only a verified, loaded job can be started or finish an interrupted Stop.
	view.CanUnload = err == nil && state.CanStart
	return view
}

func (s *Setup) NeedsManualLoad(ctx context.Context, view Status) bool {
	if view.Service != "inactive" || view.ConnectionKey == "" {
		return false
	}
	m, ok := s.manager.(*launchManager)
	saved, err := s.readRecord()
	if !ok || err != nil || !saved.Prepared || saved.Disconnecting || connectionKey(saved) != view.ConnectionKey {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, _, err := m.settings(ctx, saved); err != nil {
		return false
	}
	agent, err := m.agent(saved.ProfileDir, saved.RegistryDir, saved.Request.mode())
	if err != nil {
		return false
	}
	unloaded, err := agent.Unloaded(ctx)
	if err != nil || !unloaded {
		return false
	}
	active, err := privatefs.ProbeLease(filepath.Join(saved.ProfileDir, "daemon.lock"))
	return err == nil && !active
}

func (*launchManager) supportsChange(action, state string, cfg daemon.Config) bool {
	if state != "active" {
		return state == "inactive" && (action == "login-off" || action == "watch-off" && cfg.WatchLocal)
	}
	switch action {
	case "download", "two-way":
		return false
	}
	return true
}
