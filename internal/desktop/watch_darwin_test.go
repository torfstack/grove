//go:build cgo

package desktop

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestMacWatchRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	s, m, req := preparedMacSync(t, ctx, true)
	key := s.Status(ctx).ConnectionKey
	change := func(action string) {
		t.Helper()
		if err := s.ChangeForConnection(ctx, key, Change{Action: action, Seconds: 900}); err != nil {
			t.Fatal(err)
		}
	}
	change("interval")
	change("watch-on")
	if !s.Status(ctx).WatchLocal {
		t.Fatal("missing watch setting")
	}
	unavailable := errors.New("stream unavailable")
	err := daemon.Run(ctx, m.config, daemon.Dependencies{OpenWatcher: func(context.Context, string, daemon.Clock) (daemon.Watcher, error) { return nil, unavailable }})
	if !errors.Is(err, unavailable) {
		t.Fatal("watch setup failure lost", err)
	}
	s.manager = m
	change("watch-off")
	if s.Status(ctx).WatchLocal {
		t.Fatal("could not disable watching on stopped service")
	}
	if s.ChangeForConnection(ctx, key, Change{Action: "watch-on"}) == nil {
		t.Fatal("enabled while stopped")
	}
	s.manager = loadedFixture{m}
	change("watch-on")
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil {
		t.Fatal(err)
	}
	checkMacEdit(t, ctx, cfg, req.Destination)
}

func checkMacEdit(t *testing.T, ctx context.Context, cfg daemon.Config, root string) {
	t.Helper()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, cfg.ConfigPath, daemon.Dependencies{RunExisting: func(_ context.Context, _ string, b syncengine.Binding, twoWay bool) (syncengine.Result, error) {
			if !twoWay || b.LocalDir != root {
				return syncengine.Result{}, errors.New("wrong watch binding")
			}
			return syncengine.Result{}, nil
		}})
	}()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	var before *daemon.Record
	for {
		last, err := daemon.LoadRecord(cfg.ProfileDir)
		if err != nil {
			t.Fatal(err)
		}
		if last != nil && last.Phase == "waiting" && last.AttemptFinishedAt != nil {
			if last.Outcome != "completed" || !last.WatchLocal || last.Manual {
				t.Fatal("wrong scan type or outcome")
			}
			if before == nil {
				before = last
				file := filepath.Join(root, "edited.txt")
				cmd := exec.CommandContext(ctx, "/usr/bin/tee", file)
				cmd.Stdin = strings.NewReader("local edit")
				if err := cmd.Run(); err != nil {
					t.Fatal(err)
				}
				if data, err := os.ReadFile(file); err != nil || string(data) != "local edit" {
					t.Fatal("edit failed")
				}
			} else if last.AttemptFinishedAt.After(*before.AttemptFinishedAt) {
				if !last.NextAttemptAt.Equal(*before.NextAttemptAt) {
					t.Fatal("event scan changed periodic deadline")
				}
				return
			}
		}
		select {
		case <-ctx.Done():
			t.Fatal("no scan after edit")
		case <-time.After(30 * time.Millisecond):
		}
	}
}
