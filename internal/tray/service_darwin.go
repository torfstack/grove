//go:build darwin

package tray

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/torfstack/grove/internal/daemon"
)

func OpenService(ctx context.Context, opts Options) (Controller, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validInstance(opts.ServiceInstance) {
		return nil, os.ErrInvalid
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, os.ErrPermission
	}
	uid := uint32(os.Geteuid())
	domain := "gui/" + strconv.FormatUint(uint64(uid), 10)
	label := "com.torfstack.groved." + opts.ServiceInstance
	plistPath := filepath.Join(home, "Library", "Application Support", "Grove", "LaunchAgents", label+".plist")
	loginPlistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
	return newLaunchdController(opts, systemLaunchctl{}, domain, plistPath, loginPlistPath, uid)
}

type DesktopAgent interface {
	Controller
	Unloaded(context.Context) (bool, error)
}

func OpenDesktopAgent(opts Options, runtimePath, loginPath, binary, config string, check func() error) (DesktopAgent, error) {
	uid := uint32(os.Geteuid())
	s, err := newLaunchdController(opts, systemLaunchctl{}, "gui/"+strconv.Itoa(os.Geteuid()), runtimePath, loginPath, uid)
	if err != nil {
		return nil, err
	}
	s.verify = func(job launchdJob, active bool) error {
		if job.Program != binary || job.Arguments[2] != config || active != (job.State == "running") || (active && !daemon.DesktopOwnedBy(s.profileDir, job.PID)) {
			return errors.New("cannot verify desktop launch agent ownership")
		}
		return check()
	}
	return &desktopAgent{launchdService: s, terminate: func(ctx context.Context, target string) error {
		return runLaunchctl(ctx, "kill", "SIGTERM", target)
	}}, nil
}

func (s *launchdService) Unloaded(ctx context.Context) (bool, error) {
	output, err := s.runner.Print(ctx, s.target)
	if err == nil {
		return false, nil
	}
	if launchdServiceNotFound(output, s.label, s.uid) {
		return true, nil
	}
	return false, errors.New("cannot inspect desktop launch agent")
}

type desktopAgent struct {
	*launchdService
	terminate func(context.Context, string) error
}

// Bootout alone can remove the job before groved records graceful shutdown.
func (a *desktopAgent) Request(ctx context.Context, action Action, current Sample) error {
	if action != ActionStop {
		return a.launchdService.Request(ctx, action, current)
	}
	state, err := a.Observe(ctx)
	if err != nil {
		return err
	}
	if state.CanStart {
		return a.runner.Bootout(ctx, a.target)
	}
	if !state.CanStop {
		return errors.New("cannot stop unverified desktop service")
	}
	if err := a.terminate(ctx, a.target); err != nil {
		return err
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			state, err := a.Observe(ctx)
			if err == nil && state.CanStart {
				return a.runner.Bootout(ctx, a.target)
			}
		}
	}
}
