package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestMacNotifications(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, "Library/Application Support/Grove/daemons/desktop2.json")
	for _, path := range []string{"desktop2.json", filepath.Join(home, "private", "desktop.json"), config + ".private"} {
		if accountForConfig(home, path) != "" {
			t.Fatal("unrecognized config got a route")
		}
	}
	var sent []string
	n := macNotifications{account: accountForConfig(home, config), send: func(_ context.Context, id, op string) bool {
		sent = append(sent, id+" "+op)
		return true
	}}
	p := daemon.Problems{Failure: 12345678, Conflicts: 98765432}
	n.update(t.Context(), p)
	n.update(t.Context(), p)
	p.Authorization = true
	p.Failure++
	n.update(t.Context(), p)
	p.Conflicts++
	n.update(t.Context(), p)
	n.update(t.Context(), daemon.Problems{})
	n.update(t.Context(), daemon.Problems{})
	p.Conflicts = 0
	p.Failure++
	n.update(t.Context(), p)
	want := []string{"2.failure failure", "2.conflicts conflicts", "2.failure authorization", "2.conflicts conflicts", "2.failure clear", "2.conflicts clear", "2.failure authorization"}
	if !slices.Equal(sent, want) {
		t.Fatalf("unexpected or unredacted notifications: %q", sent)
	}
}

func TestMacDeniedNotifications(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	n := macNotifications{account: "1", send: func(ctx context.Context, id, op string) bool {
		if id == "1.failure" && op == "failure" {
			select {
			case started <- struct{}{}:
			case <-ctx.Done():
			}
			select {
			case <-release:
			case <-ctx.Done():
			}
			return false
		}
		if id == "1.conflicts" && op == "conflicts" {
			close(finished)
		}
		return true
	}}
	publish := n.start(ctx)
	publish(daemon.Problems{Failure: 1})
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("worker never started")
	}
	for i := range 1000 {
		publish(daemon.Problems{Failure: uint64(i + 2)})
	}
	publish(daemon.Problems{Conflicts: 1002})
	if ctx.Err() != nil {
		t.Fatal("blocked sync")
	}
	close(release)
	select {
	case <-finished:
	case <-ctx.Done():
		t.Fatal("lost latest snapshot after denial")
	}
}

func TestMacSyncAfterDeniedAlert(t *testing.T) {
	f := newProcessFixture(t)
	cfg, err := daemon.LoadConfig(f.config)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Desktop, cfg.RegistryDir = true, f.service.RegistryDir
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	denied := make(chan struct{}, 1)
	n := macNotifications{account: "1", send: func(_ context.Context, id, op string) bool {
		if id == "1.failure" && op == "authorization" {
			denied <- struct{}{}
		}
		return false
	}}
	f.remote.mu.Lock()
	f.remote.data, f.remote.version = "after denial", "2"
	f.remote.mu.Unlock()
	attempts := 0
	err = daemon.Run(ctx, f.config, daemon.Dependencies{
		InspectProfile: f.service.InspectProfile, Notify: n.start(ctx),
		RunExisting: func(ctx context.Context, profile string, b syncengine.Binding, twoWay bool) (syncengine.Result, error) {
			attempts++
			if attempts == 1 {
				return syncengine.Result{}, drive.ErrUnauthorized
			}
			select {
			case <-denied:
			case <-ctx.Done():
				return syncengine.Result{}, ctx.Err()
			}
			return f.service.RunExisting(ctx, profile, b, twoWay)
		},
		SaveRecord: func(path string, r daemon.Record) error {
			if r.Phase == "waiting" && r.Outcome == "completed" {
				cancel()
			}
			return daemon.SaveRecord(path, r)
		},
	})
	if err != nil || attempts != 2 || !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("sync did not recover", attempts, err)
	}
	if data, err := os.ReadFile(filepath.Join(f.opts.LocalDir, "a")); err != nil || string(data) != "after denial" {
		t.Fatal("download did not complete", err)
	}
}
