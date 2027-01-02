//go:build cgo

package daemon

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMacWatch(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "nested")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	w, err := openWatcher(t.Context(), root, realClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := os.WriteFile(filepath.Join(dir, ".grove-download-test"), []byte("stage"), 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.Ready():
		t.Fatal("own staging write requested sync")
	case <-time.After(time.Second):
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "/usr/bin/touch", filepath.Join(dir, "edit")).Run(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-w.Ready():
		if b := w.Take(); b.Err != nil || b.First.IsZero() || b.Last.Before(b.First) {
			t.Fatal(b)
		}
	case <-ctx.Done():
		t.Fatal("no external edit delivered")
	}
	if err := os.Rename(dir, dir+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, root+"-moved"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Rename(root+"-moved", root); err != nil {
			t.Error(err)
		}
	}()
	if err := os.Symlink(root+"-moved", root); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Remove(root); err != nil {
			t.Error(err)
		}
	}()
	if err := w.Reconcile(ctx); err == nil {
		t.Fatal("accepted redirected root")
	}
	if other, err := openWatcher(ctx, root, realClock{}); err == nil {
		_ = other.Close()
		t.Fatal("opened symlink")
	}
}

func TestMacWatchHints(t *testing.T) {
	const (
		mustScan      = 0x1
		userDropped   = 0x2
		kernelDropped = 0x4
		rootChanged   = 0x20
	)
	start := time.Now()
	w := macWatcher{mailbox: newWatchMailbox(), clock: realClock{}, lastTick: start}
	events := newSchedule(time.Minute)
	events.complete(start, start, true)
	for _, flags := range []uint32{mustScan, userDropped, kernelDropped} {
		w.receive(flags)
		b := w.Take()
		if b.Err != nil || b.First.IsZero() {
			t.Fatal("lost overflow recovery", flags)
		}
		events.hint(b.First, b.Last)
	}
	for range 500 {
		w.receive(0)
	}
	b := w.Take()
	events.hint(b.First, b.Last)
	if b.First.IsZero() || !w.Take().First.IsZero() || !events.next(start).Equal(b.Last.Add(time.Second)) {
		t.Fatal("burst not coalesced")
	}
	events.begin(start)
	events.complete(start, start.Add(2*time.Second), true)
	if !events.next(start).Equal(start.Add(time.Minute)) {
		t.Fatal("event scan displaced periodic scan")
	}
	wake := start.Add(35 * time.Second)
	if b := w.takeAt(wake, time.Second); !b.First.Equal(wake) || b.Err != nil {
		t.Fatal("missed wake")
	}
	if b := w.takeAt(wake.Add(20*time.Second), 20*time.Second); !b.First.IsZero() {
		t.Fatal("slow sync triggered wake hint")
	}
	w.receive(rootChanged | kernelDropped)
	if w.Take().Err == nil {
		t.Fatal("root change treated as recoverable")
	}
}
