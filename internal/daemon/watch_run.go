package daemon

import (
	"context"
	"errors"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type watchResult struct {
	result            syncengine.Result
	err               error
	started, finished time.Time
}

func recordAttempt(r *Record, result syncengine.Result, err error, cancellationCause error) {
	r.Pending = nil
	r.Transfers = nil
	r.Counts = result
	switch {
	case err == nil:
		r.Outcome = "completed"
		r.Reason = ""
	case cancellationCause != nil && cancellationOnly(err, cancellationCause):
		r.Outcome = "cancelled"
		r.Reason = "cancelled"
	case errors.Is(err, privatefs.ErrLocked):
		r.Outcome = "busy"
		r.Reason = "resource_busy"
	default:
		r.Outcome = "failed"
		r.Reason = "sync_failed"
	}
}

func runWatching(ctx context.Context, cfg Config, deps Dependencies, binding syncengine.Binding, r *Record, save func(string) error, stop func() error) (err error) {
	clock, ok := deps.Clock.(TimerClock)
	if !ok {
		return failed("watch_clock_unavailable", nil)
	}
	life, cancel := context.WithCancelCause(ctx)
	defer cancel(context.Canceled)
	gate := newJobGate()
	loop := watchLoop{life: life, cancel: cancel, clock: clock, r: r, save: save, stop: stop, s: newSchedule(cfg.Interval), results: make(chan watchResult, 1), progress: make(chan syncengine.PendingTransfers)}
	if err := loop.openSources(cfg, deps, binding, gate); err != nil {
		return err
	}
	defer func() { err = loop.closeSources(err) }()
	if err := loop.persist("starting"); err != nil {
		return err
	}
	progress := loop.progress
	if deps.RunExisting == nil {
		service := syncengine.Service{Transfers: transferHooks(cfg.ProfileDir), RegistryDir: cfg.RegistryDir, Progress: func(p syncengine.PendingTransfers) {
			select {
			case progress <- p:
			case <-life.Done():
			}
		}}
		deps.RunExisting = service.RunExisting
	}
	loop.run = func() (syncengine.Result, error) {
		if waitErr := gate.acquire(life); waitErr != nil {
			return syncengine.Result{}, context.Cause(life)
		}
		defer gate.release()
		return deps.RunExisting(life, cfg.ProfileDir, binding, cfg.Mode == ModeTwoWay)
	}
	defer func() { err = loop.shutdown(err) }()
	return loop.listen(ctx)
}

type watchLoop struct {
	life                    context.Context
	cancel                  context.CancelCauseFunc
	clock                   TimerClock
	r                       *Record
	save                    func(string) error
	stop                    func() error
	s                       *schedule
	sources                 []ChangeSource
	watcher                 Watcher
	localReady, remoteReady <-chan struct{}
	results                 chan watchResult
	progress                chan syncengine.PendingTransfers
	run                     func() (syncengine.Result, error)
	remoteDirty, active     bool
	due                     time.Time
	timer                   Timer
}

func (l *watchLoop) openSources(cfg Config, deps Dependencies, binding syncengine.Binding, gate *jobGate) error {
	life, clock, cancel := l.life, l.clock, l.cancel
	if cfg.WatchLocal {
		open := deps.OpenWatcher
		if open == nil {
			open = openWatcher
		}
		w, err := open(life, binding.LocalDir, deps.Clock)
		if err != nil {
			return failed("watch_setup_failed", err)
		}
		l.sources = append(l.sources, w)
		l.watcher = w
		l.localReady = w.Ready()
	}
	if cfg.RemotePollInterval <= 0 {
		return nil
	}
	remote := openRemoteSource(life, cfg.RemotePollInterval, clock, func(checkCtx context.Context, cursor string) (syncengine.RemoteChangesResult, error) {
		if waitErr := gate.acquire(checkCtx); waitErr != nil {
			if life.Err() != nil {
				return syncengine.RemoteChangesResult{}, context.Cause(life)
			}
			if errors.Is(waitErr, context.DeadlineExceeded) {
				return syncengine.RemoteChangesResult{}, privatefs.ErrLocked
			}
			return syncengine.RemoteChangesResult{}, waitErr
		}
		defer gate.release()
		result, checkErr := deps.CheckRemoteChanges(checkCtx, cfg.ProfileDir, binding, cursor)
		if errors.Is(checkErr, syncengine.ErrRemoteCheckCleanup) {
			cancel(checkErr)
		}
		return result, checkErr
	})
	l.sources = append(l.sources, remote)
	l.remoteReady = remote.Ready()
	return nil
}

func (l *watchLoop) closeSources(err error) error {
	for i := len(l.sources) - 1; i >= 0; i-- {
		if closeErr := l.sources[i].Close(); closeErr != nil {
			err = errors.Join(err, failed("change_source_cleanup_failed", closeErr))
		}
	}
	for _, source := range l.sources {
		if fault := source.Take().Err; fault != nil && !errors.Is(err, fault) {
			err = errors.Join(err, failed("change_source_failed", fault))
		}
	}
	return err
}

func (l *watchLoop) persist(phase string) error {
	if err := l.save(phase); err != nil {
		return err
	}
	l.remoteDirty = false
	return nil
}

func (l *watchLoop) finish(out watchResult) {
	r, s, life := l.r, l.s, l.life
	stamp := out.finished.UTC()
	r.AttemptFinishedAt = &stamp
	recordAttempt(r, out.result, out.err, context.Cause(life))
	s.complete(out.started, out.finished, out.err == nil)
}

func (l *watchLoop) shutdown(err error) error {
	if l.timer != nil {
		l.timer.Stop()
	}
	life := l.life
	l.cancel(context.Canceled)
	if l.active {
		out := <-l.results
		l.finish(out)
		if out.err != nil && !cancellationOnly(out.err, context.Cause(life)) && !errors.Is(out.err, privatefs.ErrLocked) {
			err = errors.Join(err, failed("sync_failed", out.err))
		}
	}
	if err != nil {
		err = errors.Join(err, l.stop())
	}
	return err
}

func (l *watchLoop) take() error {
	r, s := l.r, l.s
	for _, source := range l.sources {
		batch := source.Take()
		if batch.Remote != nil && r.RemotePollInterval > 0 {
			r.RemoteCheckedAt = utcStamp(batch.Remote.CheckedAt)
			r.RemoteOutcome = batch.Remote.Outcome
			l.remoteDirty = true
		}
		if batch.Err != nil {
			return failed("change_source_failed", batch.Err)
		}
		s.hint(batch.First, batch.Last)
	}
	return nil
}

func (l *watchLoop) listen(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return l.cancelActive(ctx)
		}
		if err := l.take(); err != nil {
			return err
		}
		if !l.active {
			if err := l.scheduleNext(ctx); err != nil {
				return err
			}
			if ctx.Err() != nil && !l.active {
				continue
			}
		}
		if l.remoteDirty {
			if err := l.persist(l.r.Phase); err != nil {
				return err
			}
		}
		if done, err := l.wait(ctx); done {
			return err
		}
	}
}

func (l *watchLoop) wait(ctx context.Context) (bool, error) {
	var ticks <-chan time.Time
	if l.timer != nil {
		ticks = l.timer.C()
	}
	select {
	case <-ctx.Done():
	case p := <-l.progress:
		l.r.Pending = &p
		_ = l.persist("syncing")
	case <-l.localReady:
	case <-l.remoteReady:
	case <-ticks:
		l.timer = nil
		l.due = time.Time{}
	case out := <-l.results:
		l.active = false
		l.finish(out)
		return l.reconcile(ctx, out)
	}
	return false, nil
}

func (l *watchLoop) cancelActive(ctx context.Context) error {
	l.cancel(context.Cause(ctx))
	if l.active {
		out := <-l.results
		l.active = false
		l.finish(out)
		if out.err != nil && !cancellationOnly(out.err, context.Cause(ctx)) && !errors.Is(out.err, privatefs.ErrLocked) {
			return errors.Join(l.stop(), failed("sync_failed", out.err))
		}
	}
	return l.stop()
}

func (l *watchLoop) scheduleNext(ctx context.Context) error {
	now := l.clock.Now()
	next := l.s.next(now)
	if !next.After(now) {
		return l.start(ctx, now)
	}
	if next.Equal(l.due) {
		return nil
	}
	if l.timer != nil {
		l.timer.Stop()
	}
	l.due = next
	l.r.NextAttemptAt = utcStamp(next)
	if err := l.persist("waiting"); err != nil {
		return err
	}
	l.timer = l.clock.NewTimer(next.Sub(now))
	return nil
}

func (l *watchLoop) start(ctx context.Context, now time.Time) error {
	r := l.r
	// Take and consume pending hints before starting. Later hints belong to the follow-up.
	if err := l.take(); err != nil {
		return err
	}
	l.s.begin(now)
	r.AttemptStartedAt = utcStamp(now)
	r.AttemptFinishedAt = nil
	r.NextAttemptAt = nil
	r.Counts = syncengine.Result{}
	r.Outcome = "never"
	r.Reason = ""
	if err := l.persist("syncing"); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return nil
	}
	l.active = true
	l.due = time.Time{}
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	go func(started time.Time) {
		result, runErr := l.run()
		l.results <- watchResult{result, runErr, started, l.clock.Now()}
	}(now)
	return nil
}

func (l *watchLoop) reconcile(ctx context.Context, out watchResult) (bool, error) {
	w, life, stop := l.watcher, l.life, l.stop
	var repairErr error
	if w != nil && life.Err() == nil {
		repairErr = w.Reconcile(life)
	}
	if ctx.Err() != nil {
		var faults []error
		if out.err != nil && !cancellationOnly(out.err, context.Cause(ctx)) && !errors.Is(out.err, privatefs.ErrLocked) {
			faults = append(faults, failed("sync_failed", out.err))
		}
		if repairErr != nil && !cancellationOnly(repairErr, context.Cause(ctx)) {
			faults = append(faults, failed("watch_coverage_failed", repairErr))
		}
		faults = append(faults, stop())
		return true, errors.Join(faults...)
	}
	if repairErr != nil {
		return true, failed("watch_coverage_failed", repairErr)
	}
	return false, nil
}
func utcStamp(stamp time.Time) *time.Time { utc := stamp.UTC(); return &utc }
