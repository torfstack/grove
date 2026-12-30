package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type rebuildService struct {
	manager *Systemd
	config  daemon.Config
	pid     string
}

// InstallDevelopmentDaemon publishes a staged build only after all matching
// accounts are idle. Never retry a partial publication.
func InstallDevelopmentDaemon(ctx context.Context, configHome, stateHome, staged, binary string) error {
	var accounts []*Setup
	for _, number := range []int{1, 2} {
		s, err := NewAccount(configHome, stateHome, binary, number, auth.Service{}, syncengine.Service{})
		if err != nil {
			return err
		}
		accounts = append(accounts, s)
	}
	return installWhenIdle(ctx, staged, binary, accounts)
}

func installWhenIdle(ctx context.Context, staged, binary string, accounts []*Setup) error {
	for waiting := false; ; waiting = true {
		err := installBuild(ctx, staged, binary, accounts)
		if err != privatefs.ErrLocked {
			return err
		}
		if !waiting {
			fmt.Fprintln(os.Stderr, "Waiting for Grove to finish syncing or applying settings before replacing groved…")
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for idle Grove accounts: %w", ctx.Err())
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func installBuild(ctx context.Context, staged, binary string, accounts []*Setup) (err error) {
	var services []rebuildService
	var locks []io.Closer
	defer func() {
		for i := len(locks) - 1; i >= 0; i-- {
			if closeErr := locks[i].Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}
	}()
	for _, s := range accounts {
		service, err := s.prepareRebuild(ctx, &locks)
		if err != nil {
			return err
		}
		if service != nil {
			services = append(services, *service)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(staged, binary); err != nil {
		return err
	}
	for _, service := range services {
		if restartErr := service.restart(); restartErr != nil {
			err = errors.Join(err, fmt.Errorf("groved replaced, check %s: %w", filepath.Base(service.manager.unitPath), restartErr))
		}
	}
	return err
}

func (s *Setup) prepareRebuild(ctx context.Context, locks *[]io.Closer) (*rebuildService, error) {
	m := s.manager.(*Systemd)
	data, err := os.ReadFile(m.unitPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(data, m.unitContent()) {
		if bytes.Contains(data, []byte(m.binary)) {
			return nil, errors.New("unexpected local Grove service definition")
		}
		return nil, nil
	}
	setup, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return nil, err
	}
	*locks = append(*locks, setup)
	unit, err := m.properties(ctx)
	if err != nil {
		return nil, err
	}
	if unit["ActiveState"] == "inactive" || unit["ActiveState"] == "failed" {
		return nil, nil
	}
	saved, err := s.savedRecord()
	if err != nil || !saved.Complete {
		return nil, errors.New("cannot verify desktop account before rebuild")
	}
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir {
		return nil, errors.New("cannot verify desktop configuration before rebuild")
	}
	if unit["ActiveState"] != "active" || !m.matches(unit) || !m.matchesFiles(cfg.ProfileDir, cfg.RegistryDir, cfg.Mode) || !m.owns(unit, cfg.ProfileDir) {
		return nil, errors.New("cannot verify running Grove service before replacing groved")
	}
	guard, err := cfg.LockSettings()
	if err != nil {
		return nil, err
	}
	*locks = append(*locks, guard)
	return &rebuildService{manager: m, config: cfg, pid: unit["MainPID"]}, nil
}

func (r rebuildService) restart() error {
	// Once the rename commits, finish the handoff even if the build deadline elapsed.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	m, cfg := r.manager, r.config
	unit, err := m.properties(ctx)
	if err != nil || !m.matches(unit) || !m.matchesFiles(cfg.ProfileDir, cfg.RegistryDir, cfg.Mode) {
		return errors.New("desktop service changed during build")
	}
	if unit["ActiveState"] == "inactive" || unit["ActiveState"] == "failed" {
		return nil
	}
	if unit["ActiveState"] != "active" || unit["MainPID"] != r.pid {
		return errors.New("desktop process changed during build")
	}
	fmt.Fprintln(os.Stderr, "Restarting", filepath.Base(m.unitPath))
	if _, err := m.command(ctx, "try-restart", filepath.Base(m.unitPath)); err != nil {
		return err
	}
	return m.waitForOwnership(ctx, cfg.ProfileDir)
}
