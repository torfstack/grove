package daemon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type failure struct {
	reason string
	cause  error
}

func (e *failure) Error() string            { return "daemon failed: " + e.reason }
func (e *failure) Unwrap() error            { return e.cause }
func failed(reason string, err error) error { return &failure{reason: reason, cause: err} }

func cancellationOnly(err, cancellationCause error) bool {
	if err == context.Canceled || err == context.DeadlineExceeded {
		return true
	}
	if multiple, ok := err.(interface{ Unwrap() []error }); ok {
		causes := multiple.Unwrap()
		if len(causes) == 0 {
			return false
		}
		for _, cause := range causes {
			if !cancellationOnly(cause, cancellationCause) {
				return false
			}
		}
		return true
	}
	if wrapped, ok := err.(interface{ Unwrap() error }); ok {
		return cancellationOnly(wrapped.Unwrap(), cancellationCause)
	}
	return cancellationCause != nil && errors.Is(err, cancellationCause)
}

func Run(ctx context.Context, configPath string, deps Dependencies) (err error) {
	if ctx.Err() != nil {
		return nil
	}
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return nil
	}
	service := syncengine.Service{Transfers: transferHooks(cfg.ProfileDir), Bandwidth: cfg.Bandwidth(), RegistryDir: cfg.RegistryDir, RecordActivity: cfg.Desktop}
	deps.configure(service)
	info, err := os.Stat(cfg.ProfileDir)
	if err != nil || !info.IsDir() {
		return failed("profile_unavailable", err)
	}
	info, err = os.Lstat(filepath.Join(cfg.ProfileDir, "state.json"))
	if err != nil || !info.Mode().IsRegular() {
		return failed("profile_unavailable", err)
	}
	lease, err := deps.AcquireLease(filepath.Join(cfg.ProfileDir, "daemon.lock"))
	if err != nil {
		return failed("ownership_unavailable", err)
	}
	defer func() {
		if closeErr := lease.Close(); closeErr != nil {
			err = errors.Join(err, failed("lease_cleanup_failed", closeErr))
		}
	}()
	if ctx.Err() != nil {
		return nil
	}
	summary, err := deps.InspectProfile(ctx, cfg.ProfileDir)
	if err != nil {
		if ctx.Err() != nil && cancellationOnly(err, context.Cause(ctx)) {
			return nil
		}
		return failed("profile_unavailable", err)
	}
	if ctx.Err() != nil {
		return nil
	}
	if err := ValidateProfileConfig(cfg, summary); err != nil {
		return err
	}
	if cfg.Desktop {
		release, claimErr := claimDesktopOwner(cfg.ProfileDir)
		if claimErr != nil {
			return failed("ownership_unavailable", claimErr)
		}
		defer func() { err = errors.Join(err, release()) }()
	}
	return runSession(ctx, cfg, deps, summary.Binding, service)
}

func (deps *Dependencies) configure(service syncengine.Service) {
	if deps.InspectProfile == nil {
		deps.InspectProfile = service.InspectProfile
	}

	if deps.CheckRemoteChanges == nil {
		deps.CheckRemoteChanges = service.CheckRemoteChanges
	}
	if deps.Clock == nil {
		deps.Clock = realClock{}
	}
	if deps.SaveRecord == nil {
		deps.SaveRecord = SaveRecord
	}
	if deps.AcquireLease == nil {
		deps.AcquireLease = func(path string) (io.Closer, error) { return privatefs.AcquireLease(path) }
	}
}

func runSession(ctx context.Context, cfg Config, deps Dependencies, binding syncengine.Binding, service syncengine.Service) error {
	session := make([]byte, 16)
	if _, err := rand.Read(session); err != nil {
		return failed("session_unavailable", err)
	}
	r := Record{RemotePollInterval: cfg.RemotePollInterval, WatchLocal: cfg.WatchLocal, Version: 1, SessionID: hex.EncodeToString(session), Mode: cfg.Mode, Interval: cfg.Interval, Outcome: "never"}
	if cfg.RemotePollInterval > 0 {
		r.RemoteOutcome = "never"
	}
	now := func() *time.Time { stamp := deps.Clock.Now().UTC(); return &stamp }
	save := func(phase string) error {
		if phase != "syncing" {
			r.Pending = nil
			r.Transfers = nil
		}
		r.Phase = phase
		r.UpdatedAt = *now()
		if err := deps.SaveRecord(cfg.ProfileDir, r); err != nil {
			return failed("status_write_failed", err)
		}
		return nil
	}
	stop := func() error {
		r.NextAttemptAt = nil
		if r.AttemptStartedAt != nil && r.AttemptFinishedAt == nil {
			r.AttemptFinishedAt = now()
			r.Outcome = "cancelled"
			r.Reason = "cancelled"
		}
		if err := save("stopping"); err != nil {
			return err
		}
		return save("stopped")
	}
	if !cfg.Desktop && (cfg.WatchLocal || cfg.RemotePollInterval > 0) {
		return runWatching(ctx, cfg, deps, binding, &r, save, stop)
	}
	if deps.RunExisting == nil && !cfg.Desktop {
		service.Progress = func(p syncengine.PendingTransfers) {
			r.Pending = &p
			_ = save("syncing")
		}
		deps.RunExisting = service.RunExisting
	}
	job := scheduledJob{cfg: &cfg, r: &r, deps: deps, binding: binding, service: service, now: now, save: save, stop: stop}
	return job.loop(ctx)
}

type scheduledJob struct {
	cfg     *Config
	r       *Record
	deps    Dependencies
	binding syncengine.Binding
	service syncengine.Service
	alerts  problemTracker
	watcher Watcher
	events  schedule
	now     func() *time.Time
	save    func(string) error
	stop    func() error
}

func (j *scheduledJob) loop(ctx context.Context) (err error) {
	defer func() { err = errors.Join(err, j.closeWatcher()) }()
	cfg, r := j.cfg, j.r
	if err := j.save("starting"); err != nil {
		return err
	}
	for {
		if ctx.Err() != nil {
			return j.stop()
		}
		guard, err := j.await(ctx)
		if err != nil {
			if ctx.Err() != nil && cancellationOnly(err, context.Cause(ctx)) {
				return j.stop()
			}
			return err
		}
		if err := j.attempt(ctx, guard); err != nil {
			return err
		}
		if r.Phase == "stopped" {
			return nil
		}
		if cfg.Desktop {
			if err := j.repairWatcher(ctx); err != nil {
				return err
			}
			continue
		}
		if err := j.deps.Clock.Wait(ctx, cfg.Interval); err != nil {
			if ctx.Err() != nil && cancellationOnly(err, context.Cause(ctx)) {
				return j.stop()
			}
			return failed("clock_wait_failed", err)
		}
	}
}

func (j *scheduledJob) attempt(ctx context.Context, guard io.Closer) (attemptErr error) {
	cfg, r := j.cfg, j.r
	if guard != nil {
		defer func() { attemptErr = errors.Join(attemptErr, guard.Close()) }()
	}
	r.AttemptStartedAt = j.now()
	r.AttemptFinishedAt = nil
	r.NextAttemptAt = nil
	r.Counts = syncengine.Result{}
	r.Outcome = "never"
	r.Reason = ""
	if err := j.save("syncing"); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return j.stop()
	}
	result, runErr := j.runSync(ctx)
	r.AttemptFinishedAt = j.now()
	recordAttempt(r, result, runErr, context.Cause(ctx))
	if cfg.Desktop && r.Outcome == "failed" {
		r.Reason = desktopFailureReason(runErr)
	}
	if ctx.Err() != nil {
		stopErr := j.stop()
		if runErr != nil && !cancellationOnly(runErr, context.Cause(ctx)) && !errors.Is(runErr, privatefs.ErrLocked) {
			return errors.Join(stopErr, failed("sync_failed", runErr))
		}
		return stopErr
	}
	if cfg.Desktop && j.deps.Notify != nil && r.Outcome != "busy" {
		profile, inspectErr := j.deps.InspectProfile(ctx, cfg.ProfileDir)
		j.deps.Notify(j.alerts.update(*r, profile, inspectErr))
	}
	next := r.AttemptFinishedAt.Add(cfg.Interval)
	if j.watcher != nil {
		j.events.complete(*r.AttemptStartedAt, *r.AttemptFinishedAt, runErr == nil)
		next = j.events.periodic
	}
	r.NextAttemptAt = &next
	if err := j.save("waiting"); err != nil {
		return err
	}
	return nil
}

func (j *scheduledJob) await(ctx context.Context) (io.Closer, error) {
	if !j.cfg.Desktop {
		return nil, nil
	}
	guard, err := j.awaitDesktop(ctx)
	if err == nil {
		j.service.Bandwidth.Set(j.cfg.Limits)
	}
	return guard, err
}
