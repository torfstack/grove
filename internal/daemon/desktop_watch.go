package daemon

import (
	"context"
	"errors"
)

// Drain the bounded mailbox on the desktop control tick. The reader keeps
// collecting events while an attempt owns the settings lease.
func (j *scheduledJob) updateWatcher(ctx context.Context) error {
	if !j.cfg.WatchLocal || j.cfg.Paused {
		return j.closeWatcher()
	}
	if j.watcher == nil {
		open := j.deps.OpenWatcher
		if open == nil {
			open = openWatcher
		}
		w, err := open(ctx, j.binding.LocalDir, j.deps.Clock)
		if err != nil {
			return failed("watch_setup_failed", err)
		}
		j.watcher = w
		// A new watch starts with a full scan to cover edits during registration.
		j.events.interval = j.cfg.Interval
	}
	if j.events.interval != j.cfg.Interval {
		j.events.interval = j.cfg.Interval
		if r := j.r; r.AttemptFinishedAt != nil {
			j.events.periodic = r.AttemptFinishedAt.Add(r.Interval)
			if r.Outcome == "failed" || r.Outcome == "busy" {
				j.events.retry = j.events.periodic
			}
		}
	}
	batch := j.watcher.Take()
	if batch.Err != nil {
		return failed("change_source_failed", batch.Err)
	}
	j.events.hint(batch.First, batch.Last)
	return nil
}

func (j *scheduledJob) closeWatcher() error {
	if j.watcher == nil {
		return nil
	}
	w := j.watcher
	j.watcher = nil
	j.events = schedule{}
	err := w.Close()
	if fault := w.Take().Err; fault != nil {
		err = errors.Join(err, failed("change_source_failed", fault))
	}
	return err
}

func (j *scheduledJob) repairWatcher(ctx context.Context) error {
	if j.watcher == nil || ctx.Err() != nil {
		return nil
	}
	if err := j.watcher.Reconcile(ctx); err != nil && !cancellationOnly(err, context.Cause(ctx)) {
		return failed("watch_coverage_failed", err)
	}
	return nil
}
