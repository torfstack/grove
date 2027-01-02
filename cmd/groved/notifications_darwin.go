package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
)

func accountForConfig(home, path string) string {
	dir := filepath.Join(home, "Library/Application Support/Grove/daemons")
	switch path {
	case filepath.Join(dir, "desktop.json"):
		return "1"
	case filepath.Join(dir, "desktop2.json"):
		return "2"
	}
	return ""
}

func notificationSink(ctx context.Context, path string) func(daemon.Problems) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	account := accountForConfig(home, path)
	exe, err := os.Executable()
	if err != nil || account == "" || filepath.Base(filepath.Dir(exe)) != "Helpers" {
		return nil
	}
	helper := filepath.Join(filepath.Dir(exe), "Grove Alerts.app/Contents/MacOS/grove-alerts")
	n := macNotifications{account: account, send: func(parent context.Context, id, op string) bool {
		ctx, cancel := context.WithTimeout(parent, time.Minute)
		defer cancel()
		return exec.CommandContext(ctx, helper, id, op).Run() == nil
	}}
	return n.start(ctx)
}

type macNotifications struct {
	account            string
	send               func(context.Context, string, string) bool
	failure, conflicts macNotice
}

type macNotice struct {
	generation uint64
	known      bool
}

func (n *macNotifications) start(ctx context.Context) func(daemon.Problems) {
	updates := make(chan daemon.Problems, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case p := <-updates:
				if ctx.Err() != nil {
					return
				}
				n.update(ctx, p)
			}
		}
	}()
	return func(p daemon.Problems) {
		select {
		case <-updates:
		default:
		}
		select {
		case updates <- p:
		default:
		}
	}
}

func (n *macNotifications) update(ctx context.Context, p daemon.Problems) {
	op := "failure"
	if p.Authorization {
		op = "authorization"
	}
	n.deliver(ctx, &n.failure, p.Failure, "failure", op)
	n.deliver(ctx, &n.conflicts, p.Conflicts, "conflicts", "conflicts")
}

func (n *macNotifications) deliver(ctx context.Context, last *macNotice, generation uint64, slot, op string) {
	if last.known && last.generation == generation {
		return
	}
	// Clear any notice left by a previous daemon session on the first healthy snapshot.
	if generation == 0 {
		op = "clear"
	}
	if n.send(ctx, n.account+"."+slot, op) {
		*last = macNotice{generation: generation, known: true}
	}
}
