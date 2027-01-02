package daemon

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

func (cfg Config) SaveDesktop() error {
	if !cfg.Limits.Valid() || !cfg.Desktop || cfg.RegistryDir == "" || cfg.Interval < time.Second || (cfg.WatchLocal && (!localWatchSupported(cfg.Desktop) || cfg.Mode != ModeTwoWay)) || cfg.RemotePollInterval != 0 || (cfg.Mode != ModeTwoWay && cfg.Mode != ModeDownload) {
		return configError("desktop")
	}
	return privatefs.WriteExistingJSON(cfg.ConfigPath, map[string]any{
		"upload_kib_s": cfg.Limits.UploadKiB, "download_kib_s": cfg.Limits.DownloadKiB,
		"version": 1, "desktop": true, "watch_local": cfg.WatchLocal, "profile_dir": cfg.ProfileDir, "registry_dir": cfg.RegistryDir,
		"mode": cfg.Mode, "interval": cfg.Interval.String(), "paused": cfg.Paused, "request_id": cfg.RequestID,
	})
}

func (cfg Config) Bandwidth() *drive.Bandwidth {
	if !cfg.Desktop {
		return nil
	}
	return drive.NewBandwidth(cfg.Limits, func() (drive.Limits, error) {
		next, err := LoadConfig(cfg.ConfigPath)
		if err != nil || !next.Desktop || next.ProfileDir != cfg.ProfileDir || next.RegistryDir != cfg.RegistryDir {
			return drive.Limits{}, configError("desktop binding")
		}
		return next.Limits, nil
	})
}

func (cfg Config) LockSettings() (io.Closer, error) {
	return privatefs.AcquireLease(filepath.Join(cfg.ProfileDir, "settings.lock"))
}

// An attempt holds the settings lease through its final status write. Pause
// and manual requests may arrive during a transfer and apply on the next pass.
func (j *scheduledJob) awaitDesktop(ctx context.Context) (io.Closer, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		delay := time.Second
		guard, err := j.cfg.LockSettings()
		if err == nil {
			var ready bool
			ready, delay, err = j.desktopSchedule(ctx)
			if ready {
				return guard, nil
			}
			if err = errors.Join(err, guard.Close()); err != nil {
				return nil, err
			}
		} else if !errors.Is(err, privatefs.ErrLocked) {
			return nil, err
		}
		if err := j.deps.Clock.Wait(ctx, delay); err != nil {
			return nil, err
		}
	}
}

func (j *scheduledJob) desktopSchedule(ctx context.Context) (bool, time.Duration, error) {
	cfg, r := j.cfg, j.r
	next, err := LoadConfig(cfg.ConfigPath)
	if err != nil || !next.Desktop || next.ProfileDir != cfg.ProfileDir || next.RegistryDir != cfg.RegistryDir {
		return false, 0, configError("desktop binding")
	}
	changed := r.Interval != next.Interval || r.Mode != next.Mode || r.WatchLocal != next.WatchLocal
	*cfg = next
	r.Interval, r.Mode, r.WatchLocal = cfg.Interval, cfg.Mode, cfg.WatchLocal
	if err := j.updateWatcher(ctx); err != nil {
		return false, 0, err
	}
	if cfg.Paused {
		if r.Phase != "paused" || changed {
			r.NextAttemptAt = nil
			err = j.save("paused")
		}
		return false, time.Second, err
	}
	return j.desktopDue(changed)
}

func (j *scheduledJob) desktopDue(changed bool) (bool, time.Duration, error) {
	cfg, r := j.cfg, j.r
	now := j.deps.Clock.Now()
	manual := cfg.RequestID != r.RequestID
	immediate := manual || r.AttemptFinishedAt == nil || r.Phase == "paused"
	if immediate {
		j.events.periodic = time.Time{}
	} else {
		due := r.AttemptFinishedAt.Add(cfg.Interval)
		if j.watcher != nil {
			due = j.events.next(now).UTC()
		}
		if due.After(now) {
			return j.waitUntil(due, now, changed)
		}
	}
	j.events.begin(now)
	r.Manual, r.RequestID = manual, cfg.RequestID
	return true, 0, nil
}

func (j *scheduledJob) waitUntil(due, now time.Time, changed bool) (bool, time.Duration, error) {
	var err error
	if changed || j.r.NextAttemptAt == nil || !due.Equal(*j.r.NextAttemptAt) {
		j.r.NextAttemptAt = &due
		err = j.save("waiting")
	}
	return false, min(time.Second, due.Sub(now)), err
}
