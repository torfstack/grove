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
	if !cfg.Limits.Valid() || !cfg.Desktop || cfg.RegistryDir == "" || cfg.Interval < time.Second || cfg.WatchLocal || cfg.RemotePollInterval != 0 || (cfg.Mode != ModeTwoWay && cfg.Mode != ModeDownload) {
		return configError("desktop")
	}
	return privatefs.WriteExistingJSON(cfg.ConfigPath, map[string]any{
		"upload_kib_s": cfg.Limits.UploadKiB, "download_kib_s": cfg.Limits.DownloadKiB,
		"version": 1, "desktop": true, "profile_dir": cfg.ProfileDir, "registry_dir": cfg.RegistryDir,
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
func awaitDesktop(ctx context.Context, cfg *Config, r *Record, clock Clock, save func(string) error) (io.Closer, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		delay := time.Second
		guard, err := cfg.LockSettings()
		if err == nil {
			var ready bool
			ready, delay, err = desktopSchedule(cfg, r, clock, save)
			if ready {
				return guard, nil
			}
			if err = errors.Join(err, guard.Close()); err != nil {
				return nil, err
			}
		} else if !errors.Is(err, privatefs.ErrLocked) {
			return nil, err
		}
		if err := clock.Wait(ctx, delay); err != nil {
			return nil, err
		}
	}
}

func desktopSchedule(cfg *Config, r *Record, clock Clock, save func(string) error) (bool, time.Duration, error) {
	next, readErr := LoadConfig(cfg.ConfigPath)
	if readErr != nil || !next.Desktop || next.ProfileDir != cfg.ProfileDir || next.RegistryDir != cfg.RegistryDir {
		return false, 0, configError("desktop binding")
	}
	var err error
	delay := time.Second
	changed := r.Interval != next.Interval || r.Mode != next.Mode
	*cfg = next
	r.Interval, r.Mode = cfg.Interval, cfg.Mode
	if cfg.Paused {
		if r.Phase != "paused" || changed {
			r.NextAttemptAt = nil
			err = save("paused")
		}
	} else {
		manual := cfg.RequestID != r.RequestID
		if manual || r.AttemptFinishedAt == nil || r.Phase == "paused" || !clock.Now().Before(r.AttemptFinishedAt.Add(cfg.Interval)) {
			r.Manual = manual
			r.RequestID = cfg.RequestID
			return true, 0, nil
		}
		due := r.AttemptFinishedAt.Add(cfg.Interval)
		delay = min(delay, due.Sub(clock.Now()))
		if changed {
			r.NextAttemptAt = &due
			err = save("waiting")
		}
	}
	return false, delay, err
}
