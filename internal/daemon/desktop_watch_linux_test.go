package daemon

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/syncengine"
)

func TestDesktopWatchSchedule(t *testing.T) {
	path, profile, _ := daemonFixture(t, "two-way")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Desktop, cfg.RegistryDir, cfg.WatchLocal, cfg.Interval = true, t.TempDir(), true, 6*time.Second
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	start := time.Now().UTC()
	clock := &controlledClock{now: start}
	watcher := newFakeWatcher()
	var calls []time.Duration
	clock.wait = func(ctx context.Context, d time.Duration) error {
		clock.now = clock.now.Add(d)
		if clock.now.Sub(start) >= 7*time.Second {
			r, err := LoadRecord(profile)
			if err != nil || r == nil || !r.WatchLocal || r.Manual {
				t.Fatalf("watch status %+v %v", r, err)
			}
			cancel()
			return ctx.Err()
		}
		return nil
	}
	err = Run(ctx, path, Dependencies{Clock: clock, OpenWatcher: func(context.Context, string, Clock) (Watcher, error) { return watcher, nil }, RunExisting: func(_ context.Context, _ string, _ syncengine.Binding, twoWay bool) (syncengine.Result, error) {
		if !twoWay {
			t.Fatal("wrong direction")
		}
		calls = append(calls, clock.now.Sub(start))
		if len(calls) == 1 {
			watcher.box.hint(clock.Now())
		}
		return syncengine.Result{}, nil
	}})
	if err != nil || len(calls) != 3 || calls[0] != 0 || calls[1] != time.Second || calls[2] != 6*time.Second {
		t.Fatalf("attempts %v error %v", calls, err)
	}
	select {
	case <-watcher.closed:
	default:
		t.Fatal("watcher leaked")
	}
}

func TestDesktopWatchSetupFailure(t *testing.T) {
	path, _, _ := daemonFixture(t, "two-way")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Desktop, cfg.RegistryDir, cfg.WatchLocal = true, t.TempDir(), true
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	fault := errors.New("no watches")
	err = Run(t.Context(), path, Dependencies{OpenWatcher: func(context.Context, string, Clock) (Watcher, error) { return nil, fault }})
	if !errors.Is(err, fault) {
		t.Fatalf("watch failure lost: %v", err)
	}
}

func TestDesktopWatchControls(t *testing.T) {
	path, _, _ := daemonFixture(t, "two-way")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Desktop, cfg.RegistryDir, cfg.WatchLocal = true, t.TempDir(), true
	write := func() {
		t.Helper()
		if err := cfg.SaveDesktop(); err != nil {
			t.Fatal(err)
		}
	}
	write()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	clock := &controlledClock{now: time.Now().UTC()}
	var watcher *fakeWatcher
	calls, opens, waits := 0, 0, 0
	clock.wait = func(ctx context.Context, d time.Duration) error {
		waits++
		switch waits {
		case 1:
			select {
			case <-watcher.closed:
			default:
				t.Fatal("watcher open during pause")
			}
			cfg.Paused = false
		case 2:
			cfg.RequestID++
		case 3:
			cfg.WatchLocal = false
		case 4:
			select {
			case <-watcher.closed:
			default:
				t.Fatal("watcher open after disable")
			}
			cancel()
			return ctx.Err()
		default:
			t.Fatal("unexpected wait")
		}
		write()
		clock.now = clock.now.Add(d)
		return nil
	}
	err = Run(ctx, path, Dependencies{Clock: clock, OpenWatcher: func(context.Context, string, Clock) (Watcher, error) {
		opens++
		watcher = newFakeWatcher()
		return watcher, nil
	}, RunExisting: func(context.Context, string, syncengine.Binding, bool) (syncengine.Result, error) {
		calls++
		if calls == 1 {
			watcher.box.hint(clock.Now())
			cfg.Paused = true
			write()
		}
		return syncengine.Result{}, nil
	}})
	if err != nil || calls != 3 || opens != 2 {
		t.Fatalf("calls=%d opens=%d err=%v", calls, opens, err)
	}
}
